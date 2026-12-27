package v4

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/weth"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type spokeTx struct {
	Step  string
	Hash  *types.Hash
	Block uint64
	Gas   uint64
	Price *big.Int
	Fee   *big.Int
}

type SpokeSuite struct {
	suite.Suite

	RPCURL           string
	SpokeHex         string
	OracleHex        string
	LiquidationHex   string
	PositionManagers []string

	Write               bool
	Label               string
	ChainID             int
	PrivateKeyHex       string
	NativeSymbol        string
	NativeDecimals      int
	PositionManagerHex  string
	CollateralID        int64
	CollateralAmount    string
	BorrowID            int64
	BorrowAmount        string
	Wrap                bool
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration

	client   rpc.Client
	s        *Spoke
	erc      *erc20.ERC20
	spoke    *types.Address
	opts     *bind.CallOptions
	stranger *types.Address
	count    int64
	reserves []*Reserve

	w          *weth.WETH
	key        core.Signer
	actor      *types.Address
	collateral *Reserve
	borrow     *Reserve
	cAmount    *big.Int
	bAmount    *big.Int
	cSymbol    string
	bSymbol    string
	cDecimals  uint8
	bDecimals  uint8
	nd         uint8

	startNative *big.Int
	startC      *big.Int
	startB      *big.Int
	wrapBefore  *big.Int
	borrowStart *big.Int

	txs       []spokeTx
	wrapped   *big.Int
	unwrapped *big.Int
	supplied  *big.Int
	withdrawn *big.Int
	borrowed  *big.Int
	repaid    *big.Int
}

func TestSpokeSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	if len(c.Addresses.Protocol.Aave.V4) == 0 {
		t.Skip("testenv: no Aave V4 deployment configured for this network")
	}
	plans := map[string]struct {
		collateral, borrow int64
		cAmount, bAmount   string
		wrap               bool
	}{
		"AaveV4Ethereum/MAIN_SPOKE":  {collateral: 0, cAmount: "2000000000000000", borrow: 7, bAmount: "1000000", wrap: true},
		"AaveV4Avalanche/MAIN_SPOKE": {collateral: 0, cAmount: "1000000000000000000", borrow: 2, bAmount: "1000000", wrap: true},
		"AaveV4Arc/FOREX_SPOKE":      {collateral: 1, cAmount: "2000000", borrow: 0, bAmount: "1000000"},
		"AaveV4Base/MAG7_SPOKE":      {collateral: 7, cAmount: "1000000", borrow: -1},
	}
	for _, d := range c.Addresses.Protocol.Aave.V4 {
		var managers []string
		for _, pm := range []string{d.GiverPositionManager, d.TakerPositionManager, d.ConfigPositionManager, d.SignatureGateway} {
			if pm != "" {
				managers = append(managers, pm)
			}
		}
		for _, sp := range d.Spokes {
			p, planned := plans[d.Deployment+"/"+sp.Name]
			t.Run(d.Deployment+"/"+sp.Name, func(t *testing.T) {
				suite.Run(t, &SpokeSuite{
					RPCURL:              c.RPCURL,
					SpokeHex:            sp.Spoke,
					OracleHex:           sp.Oracle,
					LiquidationHex:      d.LiquidationLogic,
					PositionManagers:    managers,
					Write:               planned && c.ActorPrivateKeyHex != "",
					Label:               d.Deployment + "/" + sp.Name,
					ChainID:             c.Constant.ChainID,
					PrivateKeyHex:       c.ActorPrivateKeyHex,
					NativeSymbol:        c.Constant.NativeSymbol,
					NativeDecimals:      c.Constant.NativeDecimals,
					PositionManagerHex:  d.GiverPositionManager,
					CollateralID:        p.collateral,
					CollateralAmount:    p.cAmount,
					BorrowID:            p.borrow,
					BorrowAmount:        p.bAmount,
					Wrap:                p.wrap,
					ReceiptPollInterval: c.Constant.ReceiptPollInterval,
					ReceiptTimeout:      max(c.Constant.ReceiptTimeout, 3*time.Minute),
				})
			})
		}
	}
}

func (s *SpokeSuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.s = NewSpoke(s.client)
	s.erc = erc20.New(s.client)
	s.spoke = types.MustNewAddressFromHex(s.SpokeHex)

	var head string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHBlockNumber("1", &head)))
	s.opts = bind.NewCallOptions().WithBlock(head)

	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.stranger = core.PubkeyToAddress(key.PublicKey())

	count, err := s.s.GetReserveCount(ctx, s.opts, NewSpokeRequest(s.spoke))
	s.Require().NoError(err)
	s.Require().Positive(count.Sign())
	s.count = count.Int64()
	for i := range s.count {
		r, err := s.s.GetReserve(ctx, s.opts, NewSpokeReserveRequest(s.spoke, big.NewInt(i)))
		s.Require().NoError(err, "reserve %d", i)
		s.reserves = append(s.reserves, r)
	}
	n, err := strconv.ParseUint(head, 0, 64)
	s.Require().NoError(err)
	s.T().Logf("spoke %s, %d reserves at block %d", s.spoke, s.count, n)

	if !s.Write {
		return
	}
	s.w = weth.New(s.client)
	if err := bind.CheckChainID(ctx, s.client, uint64(s.ChainID)); err != nil {
		s.T().Errorf("write plan for %s targets chain %d: %v; writes are skipped before any transaction", s.Label, s.ChainID, err)
		s.Write = false
		return
	}
	s.w = weth.New(s.client)
	s.nd = uint8(s.NativeDecimals)
	s.wrapped, s.unwrapped = big.NewInt(0), big.NewInt(0)
	s.supplied, s.withdrawn = big.NewInt(0), big.NewInt(0)
	s.borrowed, s.repaid = big.NewInt(0), big.NewInt(0)

	key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.key = key
	s.actor = core.PubkeyToAddress(key.PublicKey())

	var ok bool
	s.cAmount, ok = new(big.Int).SetString(s.CollateralAmount, 10)
	s.Require().True(ok)
	s.collateral, err = s.s.GetReserve(ctx, nil, NewSpokeReserveRequest(s.spoke, big.NewInt(s.CollateralID)))
	s.Require().NoError(err)
	s.cSymbol, err = s.erc.Symbol(ctx, nil, erc20.NewSymbolRequest(s.collateral.Underlying))
	s.Require().NoError(err)
	s.cDecimals, err = s.erc.Decimals(ctx, nil, erc20.NewDecimalsRequest(s.collateral.Underlying))
	s.Require().NoError(err)
	if s.BorrowID >= 0 {
		s.bAmount, ok = new(big.Int).SetString(s.BorrowAmount, 10)
		s.Require().True(ok)
		s.borrow, err = s.s.GetReserve(ctx, nil, NewSpokeReserveRequest(s.spoke, big.NewInt(s.BorrowID)))
		s.Require().NoError(err)
		s.bSymbol, err = s.erc.Symbol(ctx, nil, erc20.NewSymbolRequest(s.borrow.Underlying))
		s.Require().NoError(err)
		s.bDecimals, err = s.erc.Decimals(ctx, nil, erc20.NewDecimalsRequest(s.borrow.Underlying))
		s.Require().NoError(err)
	}

	supplied, err := s.s.GetUserSuppliedAssets(ctx, nil, NewSpokeUserReserveRequest(s.spoke, big.NewInt(s.CollateralID), s.actor))
	s.Require().NoError(err)
	s.Require().Zero(supplied.Sign(), "actor already supplies reserve %d", s.CollateralID)

	var nativeHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("native", s.actor.String(), rpc.BlockTagLatest, &nativeHex)))
	s.startNative, err = encoding.Hex.DecodeBig(nativeHex)
	s.Require().NoError(err)
	s.startC, err = s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.collateral.Underlying, s.actor))
	s.Require().NoError(err)
	s.wrapBefore = s.startC
	if s.borrow != nil {
		s.startB, err = s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.borrow.Underlying, s.actor))
		s.Require().NoError(err)
		s.Require().Positive(s.startB.Sign(), "actor holds no %s to pay the interest on repay", s.bSymbol)
	}

	cAmountText, _ := ops.FormatUnits(s.cAmount, s.cDecimals)
	nativeText, _ := ops.FormatUnits(s.startNative, s.nd)
	startCText, _ := ops.FormatUnits(s.startC, s.cDecimals)
	s.T().Logf("==================== Aave V4 Spoke write: %s ====================", s.Label)
	s.T().Logf("Chain %d, spoke %s, actor %s", s.ChainID, s.spoke, s.actor)
	if s.borrow != nil {
		bAmountText, _ := ops.FormatUnits(s.bAmount, s.bDecimals)
		s.T().Logf("Plan: supply %s %s (reserve %d) as collateral, borrow %s %s (reserve %d), repay all, withdraw all", cAmountText, s.cSymbol, s.CollateralID, bAmountText, s.bSymbol, s.BorrowID)
	} else {
		s.T().Logf("Plan: supply %s %s (reserve %d) and withdraw all. No borrow: no reserve on this spoke has a collateral factor for it", cAmountText, s.cSymbol, s.CollateralID)
	}
	if s.Wrap {
		s.T().Logf("Plan: wrap %s %s into %s first and unwrap everything at the end", cAmountText, s.NativeSymbol, s.cSymbol)
	}
	ids := []int64{s.CollateralID}
	if s.BorrowID >= 0 && s.BorrowID != s.CollateralID {
		ids = append(ids, s.BorrowID)
	}
	for _, id := range ids {
		r, err := s.s.GetReserve(ctx, nil, NewSpokeReserveRequest(s.spoke, big.NewInt(id)))
		s.Require().NoError(err)
		cfg, err := s.s.GetReserveConfig(ctx, nil, NewSpokeReserveRequest(s.spoke, big.NewInt(id)))
		s.Require().NoError(err)
		dyn, err := s.s.GetDynamicReserveConfig(ctx, nil, NewGetDynamicReserveConfigRequest(s.spoke, big.NewInt(id), r.DynamicConfigKey))
		s.Require().NoError(err)
		total, err := s.s.GetReserveSuppliedAssets(ctx, nil, NewSpokeReserveRequest(s.spoke, big.NewInt(id)))
		s.Require().NoError(err)
		debt, err := s.s.GetReserveTotalDebt(ctx, nil, NewSpokeReserveRequest(s.spoke, big.NewInt(id)))
		s.Require().NoError(err)
		totalText, _ := ops.FormatUnits(total, r.Decimals)
		debtText, _ := ops.FormatUnits(debt, r.Decimals)
		s.T().Logf("Reserve %d: underlying %s decimals %d hub %s asset %d", id, r.Underlying, r.Decimals, r.Hub, r.AssetID)
		s.T().Logf("\tcollateral factor %.2f%%, borrowable %t, paused %t, frozen %t, collateral risk %s, liquidation bonus %d, liquidation fee %d", float64(dyn.CollateralFactor)/100, cfg.Borrowable, cfg.Paused, cfg.Frozen, cfg.CollateralRisk, dyn.MaxLiquidationBonus, dyn.LiquidationFee)
		s.T().Logf("\tspoke totals: supplied %s, debt %s", totalText, debtText)
	}
	s.T().Logf("Start balances")
	s.T().Logf("\t%-8s %s (native)", s.NativeSymbol, nativeText)
	s.T().Logf("\t%-8s %s (%s)", s.cSymbol, startCText, s.collateral.Underlying)
	if s.borrow != nil && !s.borrow.Underlying.Equal(s.collateral.Underlying) {
		startBText, _ := ops.FormatUnits(s.startB, s.bDecimals)
		s.T().Logf("\t%-8s %s (%s)", s.bSymbol, startBText, s.borrow.Underlying)
	}
}

func (s *SpokeSuite) Test01ImmutablesMatchTestenv() {
	ctx := s.T().Context()
	req := NewSpokeRequest(s.spoke)

	oracle, err := s.s.GetOracle(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().True(oracle.Equal(types.MustNewAddressFromHex(s.OracleHex)), "oracle %s", oracle)
	logic, err := s.s.GetLiquidationLogic(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().True(logic.Equal(types.MustNewAddressFromHex(s.LiquidationHex)), "liquidation logic %s", logic)
	limit, err := s.s.GetMaxUserReservesLimit(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().Positive(limit)

	s.T().Logf("Spoke %s Test01ImmutablesMatchTestenv Result", s.spoke)
	s.T().Logf("\toracle %s liquidation logic %s max user reserves %d", oracle, logic, limit)
}

func (s *SpokeSuite) Test02ReservesMatchConfigAndToken() {
	ctx := s.T().Context()

	s.T().Logf("Spoke %s Test02ReservesMatchConfigAndToken Result", s.spoke)
	for i, r := range s.reserves {
		id := big.NewInt(int64(i))
		s.Require().False(r.Underlying.IsZero(), "reserve %d underlying", i)
		s.Require().False(r.Hub.IsZero(), "reserve %d hub", i)

		config, err := s.s.GetReserveConfig(ctx, s.opts, NewSpokeReserveRequest(s.spoke, id))
		s.Require().NoError(err)
		s.Require().Zero(config.CollateralRisk.Cmp(r.CollateralRisk), "reserve %d collateral risk", i)
		s.Require().Equal(r.Paused(), config.Paused, "reserve %d paused", i)
		s.Require().Equal(r.Frozen(), config.Frozen, "reserve %d frozen", i)
		s.Require().Equal(r.Borrowable(), config.Borrowable, "reserve %d borrowable", i)
		s.Require().Equal(r.ReceiveSharesEnabled(), config.ReceiveSharesEnabled, "reserve %d receive shares", i)
		s.Require().LessOrEqual(config.CollateralRisk.Int64(), int64(100_000))

		back, err := s.s.GetReserveID(ctx, s.opts, NewGetReserveIDRequest(s.spoke, r.Hub, big.NewInt(int64(r.AssetID))))
		s.Require().NoError(err)
		s.Require().Equal(int64(i), back.Int64(), "reserve %d round trip through hub %s asset %d", i, r.Hub, r.AssetID)

		decimals, err := s.erc.Decimals(ctx, s.opts, erc20.NewDecimalsRequest(r.Underlying))
		s.Require().NoError(err)
		s.Require().Equal(r.Decimals, decimals, "reserve %d decimals", i)

		dynamic, err := s.s.GetDynamicReserveConfig(ctx, s.opts, NewGetDynamicReserveConfigRequest(s.spoke, id, r.DynamicConfigKey))
		s.Require().NoError(err)
		s.Require().LessOrEqual(dynamic.CollateralFactor, uint16(10_000), "reserve %d collateral factor", i)
		s.Require().LessOrEqual(dynamic.LiquidationFee, uint16(10_000), "reserve %d liquidation fee", i)
		if dynamic.CollateralFactor > 0 {
			s.Require().GreaterOrEqual(dynamic.MaxLiquidationBonus, uint32(10_000), "reserve %d max bonus", i)
		}
		s.T().Logf("\t[%d] %s hub %s asset %d decimals %d flags %#x risk %s cf %d bonus %d key %d", i, r.Underlying, r.Hub, r.AssetID, r.Decimals, r.Flags, r.CollateralRisk, dynamic.CollateralFactor, dynamic.MaxLiquidationBonus, r.DynamicConfigKey)
	}
}

func (s *SpokeSuite) Test03ReserveTotalsAddUp() {
	ctx := s.T().Context()

	s.T().Logf("Spoke %s Test03ReserveTotalsAddUp Result", s.spoke)
	for i := range s.reserves {
		req := NewSpokeReserveRequest(s.spoke, big.NewInt(int64(i)))
		debt, err := s.s.GetReserveDebt(ctx, s.opts, req)
		s.Require().NoError(err)
		total, err := s.s.GetReserveTotalDebt(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().Zero(new(big.Int).Add(debt.Drawn, debt.Premium).Cmp(total), "reserve %d drawn %s + premium %s != total %s", i, debt.Drawn, debt.Premium, total)
		assets, err := s.s.GetReserveSuppliedAssets(ctx, s.opts, req)
		s.Require().NoError(err)
		shares, err := s.s.GetReserveSuppliedShares(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().GreaterOrEqual(assets.Cmp(shares), 0, "reserve %d supplied assets %s below shares %s", i, assets, shares)
		s.T().Logf("\t[%d] supplied %s (%s shares) debt %s drawn + %s premium", i, assets, shares, debt.Drawn, debt.Premium)
	}
}

func (s *SpokeSuite) Test04StrangerHasNoPosition() {
	ctx := s.T().Context()

	data, err := s.s.GetUserAccountData(ctx, s.opts, NewSpokeUserRequest(s.spoke, s.stranger))
	s.Require().NoError(err)
	s.Require().Zero(ops.MaxUint(256).Cmp(data.HealthFactor))
	for _, v := range []*big.Int{data.RiskPremium, data.AvgCollateralFactor, data.TotalCollateralValue, data.TotalDebtValueRay, data.ActiveCollateralCount, data.BorrowCount} {
		s.Require().Zero(v.Sign())
	}
	premium, err := s.s.GetUserLastRiskPremium(ctx, s.opts, NewSpokeUserRequest(s.spoke, s.stranger))
	s.Require().NoError(err)
	s.Require().Zero(premium.Sign())

	for i := range s.reserves {
		req := NewSpokeUserReserveRequest(s.spoke, big.NewInt(int64(i)), s.stranger)
		supplied, err := s.s.GetUserSuppliedAssets(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().Zero(supplied.Sign())
		shares, err := s.s.GetUserSuppliedShares(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().Zero(shares.Sign())
		debt, err := s.s.GetUserDebt(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().Zero(debt.Drawn.Sign())
		s.Require().Zero(debt.Premium.Sign())
		total, err := s.s.GetUserTotalDebt(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().Zero(total.Sign())
		ray, err := s.s.GetUserPremiumDebtRay(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().Zero(ray.Sign())
		position, err := s.s.GetUserPosition(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().Equal("&{0 0 0 0 0}", fmt.Sprint(position))
		status, err := s.s.GetUserReserveStatus(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().Equal(NewUserReserveStatus(false, false), status)
	}

	s.T().Logf("Spoke %s Test04StrangerHasNoPosition Result", s.spoke)
	s.T().Logf("\t%s: health factor max, %d reserves empty", s.stranger, s.count)
}

func (s *SpokeSuite) Test05PositionManagers() {
	ctx := s.T().Context()

	self, err := s.s.IsPositionManager(ctx, s.opts, NewIsPositionManagerRequest(s.spoke, s.stranger, s.stranger))
	s.Require().NoError(err)
	s.Require().True(self)

	s.T().Logf("Spoke %s Test05PositionManagers Result", s.spoke)
	for _, hex := range s.PositionManagers {
		pm := types.MustNewAddressFromHex(hex)
		active, err := s.s.IsPositionManagerActive(ctx, s.opts, NewIsPositionManagerActiveRequest(s.spoke, pm))
		s.Require().NoError(err)
		s.Require().True(active, "position manager %s inactive", pm)
		approved, err := s.s.IsPositionManager(ctx, s.opts, NewIsPositionManagerRequest(s.spoke, s.stranger, pm))
		s.Require().NoError(err)
		s.Require().False(approved, "%s approved %s", s.stranger, pm)
		s.T().Logf("\t%s active, not approved by %s", pm, s.stranger)
	}
	random, err := s.s.IsPositionManagerActive(ctx, s.opts, NewIsPositionManagerActiveRequest(s.spoke, s.stranger))
	s.Require().NoError(err)
	s.Require().False(random)
}

func (s *SpokeSuite) Test06LiquidationConfigAndBonus() {
	ctx := s.T().Context()
	wad := big.NewInt(1_000_000_000_000_000_000)

	config, err := s.s.GetLiquidationConfig(ctx, s.opts, NewSpokeRequest(s.spoke))
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(config.TargetHealthFactor.Cmp(wad), 0)
	s.Require().Less(config.HealthFactorForMaxBonus, wad.Uint64())
	s.Require().LessOrEqual(config.LiquidationBonusFactor, uint16(10_000))

	s.T().Logf("Spoke %s Test06LiquidationConfigAndBonus Result", s.spoke)
	s.T().Logf("\ttarget hf %s max-bonus hf %d bonus factor %d", config.TargetHealthFactor, config.HealthFactorForMaxBonus, config.LiquidationBonusFactor)
	for i, r := range s.reserves {
		id := big.NewInt(int64(i))
		dynamic, err := s.s.GetDynamicReserveConfig(ctx, s.opts, NewGetDynamicReserveConfigRequest(s.spoke, id, r.DynamicConfigKey))
		s.Require().NoError(err)
		if dynamic.CollateralFactor == 0 {
			continue
		}
		low, err := s.s.GetLiquidationBonus(ctx, s.opts, NewGetLiquidationBonusRequest(s.spoke, id, s.stranger, new(big.Int).SetUint64(config.HealthFactorForMaxBonus)))
		s.Require().NoError(err)
		edge, err := s.s.GetLiquidationBonus(ctx, s.opts, NewGetLiquidationBonusRequest(s.spoke, id, s.stranger, new(big.Int).Sub(wad, big.NewInt(1))))
		s.Require().NoError(err)
		s.Require().LessOrEqual(edge.Cmp(low), 0, "reserve %d bonus rises with health factor", i)
		s.Require().GreaterOrEqual(edge.Int64(), int64(10_000), "reserve %d bonus %s below par", i, edge)
		s.T().Logf("\t[%d] bonus %s at hf %d, %s just under 1", i, low, config.HealthFactorForMaxBonus, edge)
	}
}

func (s *SpokeSuite) Test07RevertsMapToSentinels() {
	ctx := s.T().Context()
	end := big.NewInt(s.count)

	_, err := s.s.GetReserve(ctx, s.opts, NewSpokeReserveRequest(s.spoke, end))
	s.Require().ErrorIs(err, ErrReserveNotListed)
	_, err = s.s.GetReserveConfig(ctx, s.opts, NewSpokeReserveRequest(s.spoke, end))
	s.Require().ErrorIs(err, ErrReserveNotListed)
	_, err = s.s.GetUserDebt(ctx, s.opts, NewSpokeUserReserveRequest(s.spoke, end, s.stranger))
	s.Require().ErrorIs(err, ErrReserveNotListed)
	_, err = s.s.GetReserveID(ctx, s.opts, NewGetReserveIDRequest(s.spoke, s.reserves[0].Hub, big.NewInt(65_535)))
	s.Require().ErrorIs(err, ErrReserveNotListed)

	from := bind.NewCallOptions().WithFrom(s.stranger).WithBlock(s.opts.Block)
	one := big.NewInt(1)
	zero := big.NewInt(0)
	_, err = s.s.CallWithdraw(ctx, from, NewWithdrawRequest(s.spoke, zero, one, s.stranger))
	s.Require().ErrorIs(err, ErrInvalidAmount)
	_, err = s.s.CallRepay(ctx, from, NewRepayRequest(s.spoke, zero, one, s.stranger))
	s.Require().True(errors.Is(err, ErrInvalidAmount) || errors.Is(err, ErrUnknown), "repay without debt: %v", err)
	_, err = s.s.CallWithdraw(ctx, from, NewWithdrawRequest(s.spoke, zero, one, s.spoke))
	s.Require().ErrorIs(err, ErrUnauthorized)
	_, err = s.s.CallSupply(ctx, from, NewSupplyRequest(s.spoke, zero, one, s.stranger))
	rpcErr, isRPC := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(isRPC && rpcErr.Reverted(), "unfunded supply: %v", err)

	s.T().Logf("Spoke %s Test07RevertsMapToSentinels Result", s.spoke)
	s.T().Logf("\treserve %d not listed, empty withdraw invalid amount, repay without debt rejected, foreign withdraw unauthorized, unfunded supply reverted", s.count)
}

func (s *SpokeSuite) Test08DomainTypehashAndNonces() {
	ctx := s.T().Context()
	sep, err := s.s.GetDomainSeparator(ctx, s.opts, NewSpokeRequest(s.spoke))
	s.Require().NoError(err)
	local, err := eip712.DomainSeparator(NewSpokeDomain(big.NewInt(int64(s.ChainID)), s.spoke))
	s.Require().NoError(err)
	s.Require().True(local.Equal(sep), "domain separator %s, Go computes %s", sep, local)
	onchain, err := s.s.EIP712Domain(ctx, s.opts, erc5267.NewEIP712DomainRequest(s.spoke))
	s.Require().NoError(err)
	s.Require().Equal(byte(0x0f), onchain.Fields)
	s.Require().Equal("Spoke", onchain.Name)
	s.Require().Equal("1", onchain.Version)
	s.Require().True(onchain.VerifyingContract.Equal(s.spoke))
	typehash, err := s.s.GetSetUserPositionManagersTypehash(ctx, s.opts, NewSpokeRequest(s.spoke))
	s.Require().NoError(err)
	s.Require().True(setUserPositionManagersTypes.TypeHash("SetUserPositionManagers").Equal(typehash))
	n, err := s.s.GetNonces(ctx, s.opts, NewKeyedNonceRequest(s.spoke, s.stranger, big.NewInt(3)))
	s.Require().NoError(err)
	want, err := PackKeyNonce(big.NewInt(3), 0)
	s.Require().NoError(err)
	s.Require().Zero(want.Cmp(n))

	s.T().Logf("Spoke %s Test08DomainTypehashAndNonces Result", s.spoke)
	s.T().Logf("\tDOMAIN_SEPARATOR %s = Go (\"%s\", \"%s\", chain %s, %s), eip712Domain fields 0x%02x", sep, onchain.Name, onchain.Version, onchain.ChainID, onchain.VerifyingContract, onchain.Fields)
	s.T().Logf("\tSET_USER_POSITION_MANAGERS_TYPEHASH %s = Go", typehash)
	s.T().Logf("\tnonces(random %s, key 3) = %s", s.stranger, n)
}

func (s *SpokeSuite) TearDownSuite() {
	if !s.Write {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	s.T().Logf("==================== Cleanup: %s ====================", s.Label)
	for _, hex := range s.PositionManagers {
		pm := types.MustNewAddressFromHex(hex)
		approved, err := s.s.IsPositionManager(ctx, nil, NewIsPositionManagerRequest(s.spoke, s.actor, pm))
		if err != nil || !approved {
			continue
		}
		signed, err := s.s.SetUserPositionManager(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetUserPositionManagerRequest(s.spoke, pm, false))
		if err == nil {
			hash, _ := signed.Hash()
			receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			err = waitErr
			if waitErr == nil {
				s.txs = append(s.txs, spokeTx{Step: "cleanup revoke position manager", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
			}
		}
		s.T().Logf("\trevoke position manager %s: err %v", pm, err)
	}
	if s.borrow != nil {
		debt, err := s.s.GetUserTotalDebt(ctx, nil, NewSpokeUserReserveRequest(s.spoke, big.NewInt(s.BorrowID), s.actor))
		if err == nil && debt.Sign() > 0 {
			signed, err := s.s.Repay(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewRepayRequest(s.spoke, big.NewInt(s.BorrowID), MaxAmount(), s.actor))
			if err == nil {
				hash, _ := signed.Hash()
				receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
				err = waitErr
				if waitErr == nil {
					s.txs = append(s.txs, spokeTx{Step: "cleanup repay", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
				}
			}
			s.T().Logf("\trepay max: open debt %s, err %v", debt, err)
		}
	}

	supplied, err := s.s.GetUserSuppliedAssets(ctx, nil, NewSpokeUserReserveRequest(s.spoke, big.NewInt(s.CollateralID), s.actor))
	if err == nil && supplied.Sign() > 0 {
		signed, err := s.s.Withdraw(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewWithdrawRequest(s.spoke, big.NewInt(s.CollateralID), MaxAmount(), s.actor))
		if err == nil {
			hash, _ := signed.Hash()
			receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			err = waitErr
			if waitErr == nil {
				s.txs = append(s.txs, spokeTx{Step: "cleanup withdraw", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
			}
		}
		s.T().Logf("\twithdraw max: open supply %s, err %v", supplied, err)
	}

	tokens := []*types.Address{s.collateral.Underlying}
	if s.borrow != nil && !s.borrow.Underlying.Equal(s.collateral.Underlying) {
		tokens = append(tokens, s.borrow.Underlying)
	}
	for _, t := range tokens {
		allowance, err := s.erc.Allowance(ctx, nil, erc20.NewAllowanceRequest(t, s.actor, s.spoke))
		if err != nil || allowance.Sign() == 0 {
			continue
		}
		signed, err := s.erc.Approve(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), erc20.NewApproveRequest(t, s.spoke, big.NewInt(0)))
		if err == nil {
			hash, _ := signed.Hash()
			receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			err = waitErr
			if waitErr == nil {
				s.txs = append(s.txs, spokeTx{Step: "cleanup reset allowance", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
			}
		}
		s.T().Logf("\treset allowance of %s (was %s): err %v", t, allowance, err)
	}

	if s.Wrap {
		balance, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.collateral.Underlying, s.actor))
		if err == nil && balance.Cmp(s.wrapBefore) > 0 {
			extra := new(big.Int).Sub(balance, s.wrapBefore)
			signed, err := s.w.Withdraw(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), weth.NewWithdrawRequest(s.collateral.Underlying, extra))
			if err == nil {
				hash, _ := signed.Hash()
				receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
				err = waitErr
				if waitErr == nil {
					s.unwrapped.Add(s.unwrapped, extra)
					s.txs = append(s.txs, spokeTx{Step: "unwrap " + s.cSymbol, Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
				}
			}
			extraText, _ := ops.FormatUnits(extra, s.cDecimals)
			s.T().Logf("\tunwrap %s %s back to %s: err %v", extraText, s.cSymbol, s.NativeSymbol, err)
		}
	}

	var nativeHex string
	endNative := big.NewInt(0)
	if err := s.client.Call(ctx, rpc.ETHGetBalance("native", s.actor.String(), rpc.BlockTagLatest, &nativeHex)); err == nil {
		endNative, _ = encoding.Hex.DecodeBig(nativeHex)
	}
	endC, _ := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.collateral.Underlying, s.actor))
	feeTotal := big.NewInt(0)
	var gasTotal uint64

	s.T().Logf("==================== Summary: %s ====================", s.Label)
	s.T().Logf("Transactions (%d)", len(s.txs))
	s.T().Logf("\t%-3s %-26s %-10s %-12s %-24s %s", "#", "step", "gas", "gas price", "fee ("+s.NativeSymbol+")", "tx")
	for i := range s.txs {
		feeTotal.Add(feeTotal, s.txs[i].Fee)
		gasTotal += s.txs[i].Gas
		priceText, _ := ops.FormatGwei(s.txs[i].Price)
		feeText, _ := ops.FormatUnits(s.txs[i].Fee, s.nd)
		s.T().Logf("\t%-3d %-26s %-10d %-12s %-24s %s (block %d)", i+1, s.txs[i].Step, s.txs[i].Gas, priceText+" gwei", feeText, s.txs[i].Hash, s.txs[i].Block)
	}
	feeTotalText, _ := ops.FormatUnits(feeTotal, s.nd)
	s.T().Logf("\ttotal gas %d, execution fees %s %s", gasTotal, feeTotalText, s.NativeSymbol)

	startNativeText, _ := ops.FormatUnits(s.startNative, s.nd)
	endNativeText, _ := ops.FormatUnits(endNative, s.nd)
	nativeDelta := new(big.Int).Sub(endNative, s.startNative)
	nativeDeltaText, _ := ops.FormatUnits(nativeDelta, s.nd)
	startCText, _ := ops.FormatUnits(s.startC, s.cDecimals)
	endCText, _ := ops.FormatUnits(endC, s.cDecimals)
	cDeltaText, _ := ops.FormatUnits(new(big.Int).Sub(endC, s.startC), s.cDecimals)
	s.T().Logf("Balances  %-10s %-26s %-26s %s", "", "start", "end", "change")
	s.T().Logf("\t%-10s %-26s %-26s %s", s.NativeSymbol, startNativeText, endNativeText, nativeDeltaText)
	s.T().Logf("\t%-10s %-26s %-26s %s", s.cSymbol, startCText, endCText, cDeltaText)
	if s.borrow != nil && !s.borrow.Underlying.Equal(s.collateral.Underlying) {
		endB, _ := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.borrow.Underlying, s.actor))
		startBText, _ := ops.FormatUnits(s.startB, s.bDecimals)
		endBText, _ := ops.FormatUnits(endB, s.bDecimals)
		bDeltaText, _ := ops.FormatUnits(new(big.Int).Sub(endB, s.startB), s.bDecimals)
		s.T().Logf("\t%-10s %-26s %-26s %s", s.bSymbol, startBText, endBText, bDeltaText)
	}

	suppliedText, _ := ops.FormatUnits(s.supplied, s.cDecimals)
	withdrawnText, _ := ops.FormatUnits(s.withdrawn, s.cDecimals)
	yieldText, _ := ops.FormatUnits(new(big.Int).Sub(s.withdrawn, s.supplied), s.cDecimals)
	s.T().Logf("Flow")
	s.T().Logf("\tsupplied %s %s, withdrew %s %s, difference %s %s (supply interest minus share rounding)", suppliedText, s.cSymbol, withdrawnText, s.cSymbol, yieldText, s.cSymbol)
	if s.borrow != nil {
		borrowedText, _ := ops.FormatUnits(s.borrowed, s.bDecimals)
		repaidText, _ := ops.FormatUnits(s.repaid, s.bDecimals)
		interestText, _ := ops.FormatUnits(new(big.Int).Sub(s.repaid, s.borrowed), s.bDecimals)
		s.T().Logf("\tborrowed %s %s, repaid %s %s, interest paid %s %s", borrowedText, s.bSymbol, repaidText, s.bSymbol, interestText, s.bSymbol)
	}
	if s.Wrap {
		wrappedText, _ := ops.FormatUnits(s.wrapped, s.nd)
		unwrappedText, _ := ops.FormatUnits(s.unwrapped, s.nd)
		other := new(big.Int).Add(nativeDelta, feeTotal)
		other.Add(other, s.wrapped).Sub(other, s.unwrapped)
		otherText, _ := ops.FormatUnits(new(big.Int).Neg(other), s.nd)
		s.T().Logf("\twrapped %s %s, unwrapped %s %s", wrappedText, s.NativeSymbol, unwrappedText, s.NativeSymbol)
		s.T().Logf("\tnative change %s = -fees %s + unwrapped %s - wrapped %s - other %s (L1 data fee on OP Stack, 0 elsewhere)", nativeDeltaText, feeTotalText, unwrappedText, wrappedText, otherText)
	} else if s.borrow != nil && s.bSymbol == s.NativeSymbol {
		s.T().Logf("\tnative change %s includes the %s token moves: the native coin and the %s token share one balance on this chain (fees %s)", nativeDeltaText, s.bSymbol, s.bSymbol, feeTotalText)
	} else {
		otherText, _ := ops.FormatUnits(new(big.Int).Neg(new(big.Int).Add(nativeDelta, feeTotal)), s.nd)
		s.T().Logf("\tnative change %s = -fees %s - other %s (L1 data fee on OP Stack, 0 elsewhere)", nativeDeltaText, feeTotalText, otherText)
	}
}

func (s *SpokeSuite) Test09WrapAndApprove() {
	if !s.Write {
		s.T().Skip("no write plan for this spoke")
	}
	ctx := s.T().Context()
	s.T().Logf("[Step 1] Wrap and approve")
	if s.Wrap {
		signed, err := s.w.Deposit(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), weth.NewDepositRequest(s.collateral.Underlying, s.cAmount))
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "deposit reverted")
		fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
		s.txs = append(s.txs, spokeTx{Step: "wrap " + s.NativeSymbol, Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})
		s.wrapped.Add(s.wrapped, s.cAmount)

		deposits, err := weth.ExtractDeposits(receipt.Logs)
		s.Require().NoError(err)
		s.Require().Len(deposits, 1)
		s.Require().Zero(s.cAmount.Cmp(deposits[0].Wad))
		balance, err := s.erc.BalanceOf(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewBalanceOfRequest(s.collateral.Underlying, s.actor))
		s.Require().NoError(err)

		amountText, _ := ops.FormatUnits(s.cAmount, s.cDecimals)
		balanceText, _ := ops.FormatUnits(balance, s.cDecimals)
		priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
		feeText, _ := ops.FormatUnits(fee, s.nd)
		s.T().Logf("\twrapped %s %s -> %s, %s balance now %s", amountText, s.NativeSymbol, s.cSymbol, s.cSymbol, balanceText)
		s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s, Deposit(dst %s, wad %s)", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol, deposits[0].Dst, deposits[0].Wad)
	}

	approvals := map[string]*big.Int{s.collateral.Underlying.String(): new(big.Int).Set(s.cAmount)}
	if s.borrow != nil {
		k := s.borrow.Underlying.String()
		if approvals[k] == nil {
			approvals[k] = big.NewInt(0)
		}
		approvals[k].Add(approvals[k], new(big.Int).Mul(s.bAmount, big.NewInt(2)))
	}
	for token, amount := range approvals {
		t := types.MustNewAddressFromHex(token)
		symbol, err := s.erc.Symbol(ctx, nil, erc20.NewSymbolRequest(t))
		s.Require().NoError(err)
		decimals, err := s.erc.Decimals(ctx, nil, erc20.NewDecimalsRequest(t))
		s.Require().NoError(err)
		balance, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(t, s.actor))
		s.Require().NoError(err)
		if t.Equal(s.collateral.Underlying) {
			s.Require().GreaterOrEqual(balance.Cmp(s.cAmount), 0, "actor holds %s of %s, needs %s", balance, t, s.cAmount)
		}

		signed, err := s.erc.Approve(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), erc20.NewApproveRequest(t, s.spoke, amount))
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "approve reverted")
		fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
		s.txs = append(s.txs, spokeTx{Step: "approve " + symbol, Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

		allowance, err := s.erc.Allowance(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewAllowanceRequest(t, s.actor, s.spoke))
		s.Require().NoError(err)
		s.Require().Zero(amount.Cmp(allowance))

		amountText, _ := ops.FormatUnits(amount, decimals)
		balanceText, _ := ops.FormatUnits(balance, decimals)
		priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
		feeText, _ := ops.FormatUnits(fee, s.nd)
		s.T().Logf("\tapproved spoke for %s %s (balance %s %s)", amountText, symbol, balanceText, symbol)
		s.T().Logf("\t\ttoken %s, allowance read back %s, tx %s block %d gas %d x %s gwei = %s %s", t, allowance, hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
	}
}

func (s *SpokeSuite) Test10Supply() {
	if !s.Write {
		s.T().Skip("no write plan for this spoke")
	}
	ctx := s.T().Context()
	before, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.collateral.Underlying, s.actor))
	s.Require().NoError(err)

	signed, err := s.s.Supply(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSupplyRequest(s.spoke, big.NewInt(s.CollateralID), s.cAmount, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "supply reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "supply " + s.cSymbol, Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	events, err := ExtractSupplies(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Contract.Equal(s.spoke))
	s.Require().Equal(s.CollateralID, events[0].ReserveID.Int64())
	s.Require().True(events[0].Caller.Equal(s.actor))
	s.Require().True(events[0].User.Equal(s.actor))
	s.Require().Zero(s.cAmount.Cmp(events[0].SuppliedAmount))
	s.Require().Positive(events[0].SuppliedShares.Sign())
	s.supplied.Add(s.supplied, events[0].SuppliedAmount)

	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	supplied, err := s.s.GetUserSuppliedAssets(ctx, opts, NewSpokeUserReserveRequest(s.spoke, big.NewInt(s.CollateralID), s.actor))
	s.Require().NoError(err)
	s.Require().LessOrEqual(new(big.Int).Sub(s.cAmount, supplied).CmpAbs(big.NewInt(1)), 0, "supplied %s, want %s", supplied, s.cAmount)
	shares, err := s.s.GetUserSuppliedShares(ctx, opts, NewSpokeUserReserveRequest(s.spoke, big.NewInt(s.CollateralID), s.actor))
	s.Require().NoError(err)
	status, err := s.s.GetUserReserveStatus(ctx, opts, NewSpokeUserReserveRequest(s.spoke, big.NewInt(s.CollateralID), s.actor))
	s.Require().NoError(err)
	s.Require().False(status.UsingAsCollateral)
	after, err := s.erc.BalanceOf(ctx, opts, erc20.NewBalanceOfRequest(s.collateral.Underlying, s.actor))
	s.Require().NoError(err)

	amountText, _ := ops.FormatUnits(s.cAmount, s.cDecimals)
	suppliedText, _ := ops.FormatUnits(supplied, s.cDecimals)
	beforeText, _ := ops.FormatUnits(before, s.cDecimals)
	afterText, _ := ops.FormatUnits(after, s.cDecimals)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 2] Supply %s %s into reserve %d", amountText, s.cSymbol, s.CollateralID)
	s.T().Logf("\tposition: supplied %s %s (%s shares), collateral off (V4 does not turn it on at supply)", suppliedText, s.cSymbol, shares)
	s.T().Logf("\twallet %s: %s -> %s", s.cSymbol, beforeText, afterText)
	s.T().Logf("\t\tSupply(caller %s, user %s, shares %s, amount %s)", events[0].Caller, events[0].User, events[0].SuppliedShares, events[0].SuppliedAmount)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol, len(receipt.Logs))
}

func (s *SpokeSuite) Test11EnableCollateral() {
	if !s.Write {
		s.T().Skip("no write plan for this spoke")
	}
	if s.borrow == nil {
		s.T().Skip("no borrow plan: collateral factor is 0 on this spoke")
	}
	ctx := s.T().Context()
	signed, err := s.s.SetUsingAsCollateral(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetUsingAsCollateralRequest(s.spoke, big.NewInt(s.CollateralID), true, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setUsingAsCollateral reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "collateral on", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	events, err := ExtractSetUsingAsCollaterals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].User.Equal(s.actor))
	s.Require().True(events[0].UsingAsCollateral)

	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	status, err := s.s.GetUserReserveStatus(ctx, opts, NewSpokeUserReserveRequest(s.spoke, big.NewInt(s.CollateralID), s.actor))
	s.Require().NoError(err)
	s.Require().True(status.UsingAsCollateral)
	data, err := s.s.GetUserAccountData(ctx, opts, NewSpokeUserRequest(s.spoke, s.actor))
	s.Require().NoError(err)
	s.Require().Equal(int64(1), data.ActiveCollateralCount.Int64())
	s.Require().Positive(data.TotalCollateralValue.Sign())

	valueText, _ := ops.FormatUnits(data.TotalCollateralValue, 26)
	cfText, _ := ops.FormatUnits(data.AvgCollateralFactor, 18)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 3] Use %s as collateral", s.cSymbol)
	s.T().Logf("\taccount: collateral worth %s USD, average collateral factor %s, %s active collateral", valueText, cfText, data.ActiveCollateralCount)
	s.T().Logf("\t\tSetUsingAsCollateral(reserve %s, user %s, using %t)", events[0].ReserveID, events[0].User, events[0].UsingAsCollateral)
	s.T().Logf("\t\traw account data: collateral value %s (1e26 = 1 USD), avg cf %s (wad), health factor %s", data.TotalCollateralValue, data.AvgCollateralFactor, data.HealthFactor)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *SpokeSuite) Test12Borrow() {
	if !s.Write {
		s.T().Skip("no write plan for this spoke")
	}
	if s.borrow == nil {
		s.T().Skip("no borrow plan: collateral factor is 0 on this spoke")
	}
	ctx := s.T().Context()
	before, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.borrow.Underlying, s.actor))
	s.Require().NoError(err)

	signed, err := s.s.Borrow(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewBorrowRequest(s.spoke, big.NewInt(s.BorrowID), s.bAmount, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "borrow reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "borrow " + s.bSymbol, Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	events, err := ExtractBorrows(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().Equal(s.BorrowID, events[0].ReserveID.Int64())
	s.Require().True(events[0].User.Equal(s.actor))
	s.Require().Zero(s.bAmount.Cmp(events[0].DrawnAmount))
	s.borrowed.Add(s.borrowed, events[0].DrawnAmount)
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	received := big.NewInt(0)
	for i := range transfers {
		if transfers[i].Contract.Equal(s.borrow.Underlying) && transfers[i].To.Equal(s.actor) {
			received.Add(received, transfers[i].Value)
		}
	}
	s.Require().Zero(received.Cmp(s.bAmount), "actor received %s of %s", received, s.borrow.Underlying)

	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	debt, err := s.s.GetUserTotalDebt(ctx, opts, NewSpokeUserReserveRequest(s.spoke, big.NewInt(s.BorrowID), s.actor))
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(debt.Cmp(s.bAmount), 0)
	status, err := s.s.GetUserReserveStatus(ctx, opts, NewSpokeUserReserveRequest(s.spoke, big.NewInt(s.BorrowID), s.actor))
	s.Require().NoError(err)
	s.Require().True(status.Borrowing)
	data, err := s.s.GetUserAccountData(ctx, opts, NewSpokeUserRequest(s.spoke, s.actor))
	s.Require().NoError(err)
	s.Require().Equal(int64(1), data.BorrowCount.Int64())
	s.Require().Positive(data.HealthFactor.Cmp(big.NewInt(1_000_000_000_000_000_000)))
	after, err := s.erc.BalanceOf(ctx, opts, erc20.NewBalanceOfRequest(s.borrow.Underlying, s.actor))
	s.Require().NoError(err)
	s.borrowStart = debt

	amountText, _ := ops.FormatUnits(s.bAmount, s.bDecimals)
	debtText, _ := ops.FormatUnits(debt, s.bDecimals)
	hfText, _ := ops.FormatUnits(data.HealthFactor, 18)
	collText, _ := ops.FormatUnits(data.TotalCollateralValue, 26)
	debtValueText, _ := ops.FormatUnits(data.TotalDebtValueRay, 53)
	beforeText, _ := ops.FormatUnits(before, s.bDecimals)
	afterText, _ := ops.FormatUnits(after, s.bDecimals)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 4] Borrow %s %s from reserve %d", amountText, s.bSymbol, s.BorrowID)
	s.T().Logf("\taccount: debt %s %s, health factor %s, collateral %s USD vs debt %s USD", debtText, s.bSymbol, hfText, collText, debtValueText)
	s.T().Logf("\twallet %s: %s -> %s (the token received is checked through its Transfer log, the balance can also move by gas on chains paying gas in it)", s.bSymbol, beforeText, afterText)
	s.T().Logf("\t\tBorrow(caller %s, user %s, drawn shares %s, drawn amount %s), risk premium %s", events[0].Caller, events[0].User, events[0].DrawnShares, events[0].DrawnAmount, data.RiskPremium)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol, len(receipt.Logs))
}

func (s *SpokeSuite) Test13RepayMax() {
	if !s.Write {
		s.T().Skip("no write plan for this spoke")
	}
	if s.borrow == nil {
		s.T().Skip("no borrow plan: collateral factor is 0 on this spoke")
	}
	ctx := s.T().Context()
	open, err := s.s.GetUserTotalDebt(ctx, nil, NewSpokeUserReserveRequest(s.spoke, big.NewInt(s.BorrowID), s.actor))
	s.Require().NoError(err)

	signed, err := s.s.Repay(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewRepayRequest(s.spoke, big.NewInt(s.BorrowID), MaxAmount(), s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "repay reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "repay all " + s.bSymbol, Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	events, err := ExtractRepays(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].User.Equal(s.actor))
	s.Require().GreaterOrEqual(events[0].TotalAmountRepaid.Cmp(s.bAmount), 0)
	s.repaid.Add(s.repaid, events[0].TotalAmountRepaid)

	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	debt, err := s.s.GetUserTotalDebt(ctx, opts, NewSpokeUserReserveRequest(s.spoke, big.NewInt(s.BorrowID), s.actor))
	s.Require().NoError(err)
	s.Require().Zero(debt.Sign())
	status, err := s.s.GetUserReserveStatus(ctx, opts, NewSpokeUserReserveRequest(s.spoke, big.NewInt(s.BorrowID), s.actor))
	s.Require().NoError(err)
	s.Require().False(status.Borrowing)

	repaidText, _ := ops.FormatUnits(events[0].TotalAmountRepaid, s.bDecimals)
	openText, _ := ops.FormatUnits(open, s.bDecimals)
	interestText, _ := ops.FormatUnits(new(big.Int).Sub(events[0].TotalAmountRepaid, s.bAmount), s.bDecimals)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 5] Repay all %s debt", s.bSymbol)
	s.T().Logf("\trepaid %s %s (debt just before %s, interest %s %s), debt now 0", repaidText, s.bSymbol, openText, interestText, s.bSymbol)
	s.T().Logf("\t\tRepay(caller %s, user %s, drawn shares %s, total repaid %s, premium delta %+v)", events[0].Caller, events[0].User, events[0].DrawnShares, events[0].TotalAmountRepaid, events[0].PremiumDelta)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol, len(receipt.Logs))
}

func (s *SpokeSuite) Test14DisableCollateral() {
	if !s.Write {
		s.T().Skip("no write plan for this spoke")
	}
	if s.borrow == nil {
		s.T().Skip("no borrow plan: collateral factor is 0 on this spoke")
	}
	ctx := s.T().Context()
	signed, err := s.s.SetUsingAsCollateral(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetUsingAsCollateralRequest(s.spoke, big.NewInt(s.CollateralID), false, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setUsingAsCollateral reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "collateral off", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	events, err := ExtractSetUsingAsCollaterals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().False(events[0].UsingAsCollateral)

	status, err := s.s.GetUserReserveStatus(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewSpokeUserReserveRequest(s.spoke, big.NewInt(s.CollateralID), s.actor))
	s.Require().NoError(err)
	s.Require().False(status.UsingAsCollateral)

	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 6] Stop using %s as collateral", s.cSymbol)
	s.T().Logf("\t\tSetUsingAsCollateral(reserve %s, user %s, using %t)", events[0].ReserveID, events[0].User, events[0].UsingAsCollateral)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
}

func (s *SpokeSuite) Test15WithdrawMax() {
	if !s.Write {
		s.T().Skip("no write plan for this spoke")
	}
	ctx := s.T().Context()
	before, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.collateral.Underlying, s.actor))
	s.Require().NoError(err)
	open, err := s.s.GetUserSuppliedAssets(ctx, nil, NewSpokeUserReserveRequest(s.spoke, big.NewInt(s.CollateralID), s.actor))
	s.Require().NoError(err)

	signed, err := s.s.Withdraw(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewWithdrawRequest(s.spoke, big.NewInt(s.CollateralID), MaxAmount(), s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "withdraw reverted")
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.txs = append(s.txs, spokeTx{Step: "withdraw all " + s.cSymbol, Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

	events, err := ExtractWithdraws(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].User.Equal(s.actor))
	s.Require().GreaterOrEqual(new(big.Int).Add(events[0].WithdrawnAmount, big.NewInt(1)).Cmp(s.cAmount), 0)
	s.withdrawn.Add(s.withdrawn, events[0].WithdrawnAmount)

	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	supplied, err := s.s.GetUserSuppliedAssets(ctx, opts, NewSpokeUserReserveRequest(s.spoke, big.NewInt(s.CollateralID), s.actor))
	s.Require().NoError(err)
	s.Require().Zero(supplied.Sign())
	after, err := s.erc.BalanceOf(ctx, opts, erc20.NewBalanceOfRequest(s.collateral.Underlying, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(after, before).Cmp(events[0].WithdrawnAmount))

	withdrawnText, _ := ops.FormatUnits(events[0].WithdrawnAmount, s.cDecimals)
	openText, _ := ops.FormatUnits(open, s.cDecimals)
	beforeText, _ := ops.FormatUnits(before, s.cDecimals)
	afterText, _ := ops.FormatUnits(after, s.cDecimals)
	priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
	feeText, _ := ops.FormatUnits(fee, s.nd)
	s.T().Logf("[Step 7] Withdraw all %s", s.cSymbol)
	s.T().Logf("\twithdrew %s %s (position just before %s), position now 0", withdrawnText, s.cSymbol, openText)
	s.T().Logf("\twallet %s: %s -> %s", s.cSymbol, beforeText, afterText)
	s.T().Logf("\t\tWithdraw(caller %s, user %s, shares %s, amount %s)", events[0].Caller, events[0].User, events[0].WithdrawnShares, events[0].WithdrawnAmount)
	s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol, len(receipt.Logs))
}

func (s *SpokeSuite) Test16PositionManagerApproveAndRevoke() {
	if !s.Write {
		s.T().Skip("no write plan for this spoke")
	}
	if s.PositionManagerHex == "" {
		s.T().Skip("no position manager on this deployment")
	}
	ctx := s.T().Context()
	pm := types.MustNewAddressFromHex(s.PositionManagerHex)
	active, err := s.s.IsPositionManagerActive(ctx, nil, NewIsPositionManagerActiveRequest(s.spoke, pm))
	s.Require().NoError(err)
	if !active {
		s.T().Skipf("position manager %s is not active on this spoke", pm)
	}

	s.T().Logf("[Step 8] Approve and revoke the Giver position manager %s", pm)
	for _, approve := range []bool{true, false} {
		signed, err := s.s.SetUserPositionManager(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetUserPositionManagerRequest(s.spoke, pm, approve))
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "setUserPositionManager reverted")
		fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
		s.txs = append(s.txs, spokeTx{Step: fmt.Sprintf("position manager %t", approve), Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

		events, err := ExtractSetUserPositionManagers(receipt.Logs)
		s.Require().NoError(err)
		s.Require().Len(events, 1)
		s.Require().True(events[0].User.Equal(s.actor))
		s.Require().True(events[0].PositionManager.Equal(pm))
		s.Require().Equal(approve, events[0].Approve)

		is, err := s.s.IsPositionManager(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewIsPositionManagerRequest(s.spoke, s.actor, pm))
		s.Require().NoError(err)
		s.Require().Equal(approve, is)

		priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
		feeText, _ := ops.FormatUnits(fee, s.nd)
		s.T().Logf("\tapprove %t -> isPositionManager %t", approve, is)
		s.T().Logf("\t\tSetUserPositionManager(user %s, manager %s, approve %t)", events[0].User, events[0].PositionManager, events[0].Approve)
		s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
	}
}

func (s *SpokeSuite) Test17PositionManagersWithSig() {
	if !s.Write {
		s.T().Skip("no write plan for this spoke")
	}
	ctx := s.T().Context()
	var managers []*types.Address
	for _, hex := range s.PositionManagers {
		pm := types.MustNewAddressFromHex(hex)
		active, err := s.s.IsPositionManagerActive(ctx, nil, NewIsPositionManagerActiveRequest(s.spoke, pm))
		s.Require().NoError(err)
		if active && len(managers) < 2 {
			managers = append(managers, pm)
		}
	}
	if len(managers) == 0 {
		s.T().Skip("no active position manager on this spoke")
	}
	domain := NewSpokeDomain(big.NewInt(int64(s.ChainID)), s.spoke)

	s.T().Logf("[Step 9] Approve and revoke %d position managers in one signed SetUserPositionManagers intent each", len(managers))
	for _, approve := range []bool{true, false} {
		nonce, err := s.s.GetNonces(ctx, nil, NewKeyedNonceRequest(s.spoke, s.actor, big.NewInt(0)))
		s.Require().NoError(err)
		var updates []*PositionManagerUpdate
		for _, pm := range managers {
			updates = append(updates, NewPositionManagerUpdate(pm, approve))
		}
		expired := NewSetUserPositionManagersIntent(s.actor, updates, nonce, big.NewInt(time.Now().Add(-time.Minute).Unix()))
		stale, err := expired.Sign(domain, s.key)
		s.Require().NoError(err)
		calldata, err := EncodeSetUserPositionManagersWithSig(expired, stale.LegacyBytes())
		s.Require().NoError(err)
		_, expiredErr := bind.Call(ctx, s.client, bind.NewCallOptions().WithFrom(s.actor), s.spoke, calldata)
		s.Require().ErrorIs(MapRevertError(expiredErr), ErrInvalidSignature)

		intent := NewSetUserPositionManagersIntent(s.actor, updates, nonce, big.NewInt(time.Now().Add(time.Hour).Unix()))
		sig, err := intent.Sign(domain, s.key)
		s.Require().NoError(err)
		signed, err := s.s.SetUserPositionManagersWithSig(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(130)), NewSetUserPositionManagersWithSigRequest(s.spoke, intent, sig.LegacyBytes()))
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "setUserPositionManagersWithSig reverted")
		fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
		s.txs = append(s.txs, spokeTx{Step: fmt.Sprintf("position managers by signature %t", approve), Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: fee})

		events, err := ExtractSetUserPositionManagers(receipt.Logs)
		s.Require().NoError(err)
		s.Require().Len(events, len(managers))
		opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
		for i, pm := range managers {
			s.Require().True(events[i].User.Equal(s.actor))
			s.Require().True(events[i].PositionManager.Equal(pm))
			s.Require().Equal(approve, events[i].Approve)
			is, err := s.s.IsPositionManager(ctx, opts, NewIsPositionManagerRequest(s.spoke, s.actor, pm))
			s.Require().NoError(err)
			s.Require().Equal(approve, is)
		}
		next, err := s.s.GetNonces(ctx, opts, NewKeyedNonceRequest(s.spoke, s.actor, big.NewInt(0)))
		s.Require().NoError(err)
		s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(next))
		calldata, err = EncodeSetUserPositionManagersWithSig(intent, sig.LegacyBytes())
		s.Require().NoError(err)
		_, replayErr := bind.Call(ctx, s.client, opts.WithFrom(s.stranger), s.spoke, calldata)
		s.Require().ErrorIs(MapRevertError(replayErr), ErrInvalidAccountNonce)

		priceText, _ := ops.FormatGwei(receipt.EffectiveGasPrice)
		feeText, _ := ops.FormatUnits(fee, s.nd)
		s.T().Logf("\tapprove %t for %d managers, spoke nonce %s -> %s", approve, len(managers), nonce, next)
		for i := range events {
			s.T().Logf("\t\tSetUserPositionManager(user %s, manager %s, approve %t)", events[i].User, events[i].PositionManager, events[i].Approve)
		}
		s.T().Logf("\t\texpired intent before the send -> %v, replay after it -> %v", MapRevertError(expiredErr), MapRevertError(replayErr))
		s.T().Logf("\t\ttx %s block %d gas %d x %s gwei = %s %s", hash, receipt.BlockNumber, receipt.GasUsed, priceText, feeText, s.NativeSymbol)
	}
}
