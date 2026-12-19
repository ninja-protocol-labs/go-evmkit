package v3

import (
	"bytes"
	"context"
	"fmt"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/weth"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type EModeSuite struct {
	suite.Suite

	RPCURL              string
	ProviderHex         string
	PrivateKeyHex       string
	WrappedNativeHex    string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64

	ctx    context.Context
	cancel context.CancelFunc

	actorKey   core.Signer
	ownerKey   core.Signer
	managerKey core.Signer
	actor      *types.Address
	owner      *types.Address
	manager    *types.Address
	totalFee   *big.Int

	client   rpc.Client
	p        *Pool
	dp       *ProtocolDataProvider
	w        *weth.WETH
	erc      *erc20.ERC20
	pool     *types.Address
	data     *types.Address
	wrapped  *types.Address
	aWrapped *types.Address
	reserve  *ReserveDataLegacy
	chainID  *big.Int
	revision uint64
	amount   *big.Int

	split    bool
	ltvzero  bool
	isolated bool
	managers bool

	category    uint8
	categoryLTV uint16
	categoryLT  uint16
	wrappedIn   bool
	unused      uint8
	supplied    bool
}

func TestEModeSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Aave.V3.PoolAddressesProvider == "" || c.Addresses.Protocol.Aave.V3.WrappedNative == "" {
		t.Skip("testenv: no Aave V3 market with a wrapped native reserve configured for this network")
	}
	suite.Run(t, &EModeSuite{
		RPCURL:              c.RPCURL,
		ProviderHex:         c.Addresses.Protocol.Aave.V3.PoolAddressesProvider,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		WrappedNativeHex:    c.Addresses.Protocol.Aave.V3.WrappedNative,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             20 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
	})
}

func (s *EModeSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	ctx := s.ctx
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.p = NewPool(s.client)
	s.dp = NewProtocolDataProvider(s.client)
	s.w = weth.New(s.client)
	s.erc = erc20.New(s.client)
	s.totalFee = big.NewInt(0)

	var chainID string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHChainID("1", &chainID)))
	id, err := encoding.Hex.DecodeBig(chainID)
	s.Require().NoError(err)
	s.chainID = id

	provider := types.MustNewAddressFromHex(s.ProviderHex)
	ap := NewPoolAddressesProvider(s.client)
	s.pool, err = ap.GetPool(ctx, nil, NewAddressesProviderRequest(provider))
	s.Require().NoError(err)
	s.data, err = ap.GetPoolDataProvider(ctx, nil, NewAddressesProviderRequest(provider))
	s.Require().NoError(err)
	s.wrapped = types.MustNewAddressFromHex(s.WrappedNativeHex)
	s.reserve, err = s.p.GetReserveData(ctx, nil, NewGetReserveDataRequest(s.pool, s.wrapped))
	s.Require().NoError(err)
	s.aWrapped = s.reserve.ATokenAddress
	s.revision, err = s.p.GetRevision(ctx, nil, NewGetRevisionRequest(s.pool))
	s.Require().NoError(err)

	var implWord string
	s.Require().NoError(s.client.Call(ctx, rpc.NewElement("impl", "eth_getStorageAt", []any{s.pool.String(), "0x360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc", rpc.BlockTagLatest}, &implWord)))
	impl, err := encoding.Hex.Decode(implWord)
	s.Require().NoError(err)
	var implCode string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetCode("impl code", types.NewAddressFromBytes(impl).String(), rpc.BlockTagLatest, &implCode)))
	code, err := encoding.Hex.Decode(implCode)
	s.Require().NoError(err)
	s.Require().NotEmpty(code, "pool %s implementation %s has no code", s.pool, types.NewAddressFromBytes(impl))
	configSel := getEModeCategoryCollateralConfigFn.Selector()
	s.split = bytes.Contains(code, append([]byte{0x63}, configSel[:]...))
	ltvzeroSel := getEModeCategoryLtvzeroBitmapFn.Selector()
	s.ltvzero = bytes.Contains(code, append([]byte{0x63}, ltvzeroSel[:]...))
	isolatedSel := getIsEModeCategoryIsolatedFn.Selector()
	s.isolated = bytes.Contains(code, append([]byte{0x63}, isolatedSel[:]...))
	managerSel := setUserEModeOnBehalfOfFn.Selector()
	s.managers = bytes.Contains(code, append([]byte{0x63}, managerSel[:]...))

	cfg := NewReserveConfiguration(s.reserve.Configuration)
	for i := 1; i <= 32; i++ {
		c, err := s.p.GetEModeCategoryData(ctx, nil, NewGetEModeCategoryRequest(s.pool, uint8(i)))
		s.Require().NoError(err)
		if c.LiquidationThreshold == 0 {
			if s.unused == 0 {
				s.unused = uint8(i)
			}
			continue
		}
		in := cfg.EModeCategory().Cmp(big.NewInt(int64(i))) == 0
		if s.split {
			bitmap, err := s.p.GetEModeCategoryCollateralBitmap(ctx, nil, NewGetEModeCategoryRequest(s.pool, uint8(i)))
			s.Require().NoError(err)
			in, err = bitmap.IsReserveEnabled(s.reserve.ID)
			s.Require().NoError(err)
		}
		if s.ltvzero && in {
			zeros, err := s.p.GetEModeCategoryLtvzeroBitmap(ctx, nil, NewGetEModeCategoryRequest(s.pool, uint8(i)))
			s.Require().NoError(err)
			zero, err := zeros.IsReserveEnabled(s.reserve.ID)
			s.Require().NoError(err)
			in = !zero
		}
		s.T().Logf("\tcategory %d %q: ltv %d, threshold %d, bonus %d, wrapped collateral %t", i, c.Label, c.LTV, c.LiquidationThreshold, c.LiquidationBonus, in)
		if s.category == 0 || (in && !s.wrappedIn) {
			s.category, s.categoryLTV, s.categoryLT, s.wrappedIn = uint8(i), c.LTV, c.LiquidationThreshold, in
		}
	}
	s.Require().NotZero(s.unused, "no unused category among 1..32")

	unit := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
	s.amount = new(big.Int).Div(unit, big.NewInt(1_000))

	actorKey, err := types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actorKey = actorKey
	s.actor = core.PubkeyToAddress(actorKey.PublicKey())
	ownerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.ownerKey = ownerKey
	s.owner = core.PubkeyToAddress(ownerKey.PublicKey())
	managerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.managerKey = managerKey
	s.manager = core.PubkeyToAddress(managerKey.PublicKey())

	for _, fund := range []struct {
		to    *types.Address
		value *big.Int
	}{
		{s.owner, new(big.Int).Div(unit, big.NewInt(50))},
		{s.manager, new(big.Int).Div(unit, big.NewInt(200))},
	} {
		hash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), tx.NewDynamicFeeTxConfigurator(s.actor, fund.to, fund.value, nil), s.actorKey)
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "funding %s reverted", fund.to)
		if receipt.EffectiveGasPrice != nil {
			s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
		}
		s.T().Logf("\tfunded %s with %s by actor %s (tx %s)", fund.to, fund.value, s.actor, hash)
	}
	s.T().Logf("pool %s (revision %d, implementation %s), chain %s", s.pool, s.revision, types.NewAddressFromBytes(impl), s.chainID)
	s.T().Logf("\tsplit getters %t, ltvzero %t, isolated %t, position managers %t", s.split, s.ltvzero, s.isolated, s.managers)
	s.T().Logf("\twrapped %s (reserve id %d, ltv %s, threshold %s, legacy category %s)", s.wrapped, s.reserve.ID, cfg.LTV(), cfg.LiquidationThreshold(), cfg.EModeCategory())
	s.T().Logf("\tchosen category %d (ltv %d, threshold %d, wrapped collateral %t), unused category %d", s.category, s.categoryLTV, s.categoryLT, s.wrappedIn, s.unused)
	s.T().Logf("\towner %s, manager %s, supply %s", s.owner, s.manager, s.amount)
}

func (s *EModeSuite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()

	if s.owner != nil {
		user, err := s.dp.GetUserReserveData(ctx, nil, NewGetUserReserveDataRequest(s.data, s.wrapped, s.owner))
		s.Require().NoError(err)
		if user.CurrentATokenBalance.Sign() > 0 {
			withdrawTx, err := s.p.Withdraw(ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewWithdrawRequest(s.pool, s.wrapped, MaxAmount(), s.owner))
			s.Require().NoError(err)
			withdrawHash, err := withdrawTx.Hash()
			s.Require().NoError(err)
			withdrawReceipt, err := tx.WaitForReceipt(ctx, s.client, withdrawHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(withdrawReceipt.Status, "teardown withdraw reverted")
			if withdrawReceipt.EffectiveGasPrice != nil {
				s.totalFee.Add(s.totalFee, new(big.Int).Mul(withdrawReceipt.EffectiveGasPrice, new(big.Int).SetUint64(withdrawReceipt.GasUsed)))
			}
			s.T().Logf("TearDownSuite: owner withdrew %s aToken: %s", user.CurrentATokenBalance, withdrawHash)
		}
		wrapped, err := s.erc.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.wrapped, s.owner))
		s.Require().NoError(err)
		if wrapped.Sign() > 0 {
			unwrapTx, err := s.w.Withdraw(ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), weth.NewWithdrawRequest(s.wrapped, wrapped))
			s.Require().NoError(err)
			unwrapHash, err := unwrapTx.Hash()
			s.Require().NoError(err)
			unwrapReceipt, err := tx.WaitForReceipt(ctx, s.client, unwrapHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(unwrapReceipt.Status, "teardown unwrap reverted")
			if unwrapReceipt.EffectiveGasPrice != nil {
				s.totalFee.Add(s.totalFee, new(big.Int).Mul(unwrapReceipt.EffectiveGasPrice, new(big.Int).SetUint64(unwrapReceipt.GasUsed)))
			}
			s.T().Logf("TearDownSuite: owner unwrapped %s: %s", wrapped, unwrapHash)
		}
	}

	for _, holder := range []struct {
		addr *types.Address
		key  core.Signer
	}{
		{s.owner, s.ownerKey},
		{s.manager, s.managerKey},
	} {
		if holder.addr == nil {
			continue
		}
		var balanceHex string
		s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("balance", holder.addr.String(), rpc.BlockTagLatest, &balanceHex)))
		balance, err := encoding.Hex.DecodeBig(balanceHex)
		s.Require().NoError(err)
		if balance.Sign() == 0 {
			continue
		}
		probe, err := tx.NewDynamicFeeTxBuilder().Build(ctx, tx.NewDynamicFeeTxConfigurator(holder.addr, s.actor, big.NewInt(1), nil), s.client)
		s.Require().NoError(err)
		probeFees, ok := probe.(*core.DynamicFeeTx)
		s.Require().True(ok)
		reserve := new(big.Int).Add(probe.MaxFee(), new(big.Int).Div(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil), big.NewInt(100_000)))
		back := new(big.Int).Sub(balance, reserve)
		if back.Sign() <= 0 {
			s.T().Logf("TearDownSuite: %s keeps %s, below the %s a return costs", holder.addr, balance, reserve)
			continue
		}
		hash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), tx.NewDynamicFeeTxConfigurator(holder.addr, s.actor, back, nil).WithGasLimit(probe.Gas()).WithGasFeeCap(probeFees.GasFeeCap).WithGasTipCap(probeFees.GasTipCap), holder.key)
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "teardown return transfer reverted")
		if receipt.EffectiveGasPrice != nil {
			s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
		}
		s.T().Logf("TearDownSuite: %s returned %s of %s to actor %s: %s", holder.addr, back, balance, s.actor, hash)
	}

	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("EModeSuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *EModeSuite) Test01CategoryGettersAgree() {
	ctx := s.ctx
	if s.category == 0 {
		s.T().Skipf("pool %s has no configured eMode category among 1..32", s.pool)
	}
	req := NewGetEModeCategoryRequest(s.pool, s.category)
	legacy, err := s.p.GetEModeCategoryData(ctx, nil, req)
	s.Require().NoError(err)
	s.Require().Equal(s.categoryLTV, legacy.LTV)
	s.Require().Equal(s.categoryLT, legacy.LiquidationThreshold)
	s.Require().GreaterOrEqual(legacy.LiquidationThreshold, legacy.LTV)
	s.Require().Greater(legacy.LiquidationBonus, uint16(10_000))
	s.Require().NotEmpty(legacy.Label)

	if !s.split {
		_, err = s.p.GetEModeCategoryCollateralConfig(ctx, nil, req)
		s.Require().ErrorContains(err, "aavev3: getEModeCategoryCollateralConfig: ")
		_, err = s.p.GetEModeCategoryLabel(ctx, nil, req)
		s.Require().ErrorContains(err, "aavev3: getEModeCategoryLabel: ")
		s.T().Logf("Pool %s Test01CategoryGettersAgree Result", s.pool)
		s.T().Logf("\trevision %d has only getEModeCategoryData: %+v; split getters fail as expected", s.revision, legacy)
		return
	}
	config, err := s.p.GetEModeCategoryCollateralConfig(ctx, nil, req)
	s.Require().NoError(err)
	s.Require().Equal(fmt.Sprint(NewCollateralConfig(legacy.LTV, legacy.LiquidationThreshold, legacy.LiquidationBonus)), fmt.Sprint(config))
	s.Require().True(legacy.PriceSource.IsZero(), "price source %s since v3.2", legacy.PriceSource)
	label, err := s.p.GetEModeCategoryLabel(ctx, nil, req)
	s.Require().NoError(err)
	s.Require().Equal(legacy.Label, label)
	collateral, err := s.p.GetEModeCategoryCollateralBitmap(ctx, nil, req)
	s.Require().NoError(err)
	s.Require().NoError(collateral.Validate())
	s.Require().NotEmpty(collateral.ReserveIDs())
	borrowable, err := s.p.GetEModeCategoryBorrowableBitmap(ctx, nil, req)
	s.Require().NoError(err)
	s.Require().NoError(borrowable.Validate())
	list, err := s.p.GetReservesList(ctx, nil, NewGetReservesListRequest(s.pool))
	s.Require().NoError(err)
	for _, id := range append(collateral.ReserveIDs(), borrowable.ReserveIDs()...) {
		asset, err := s.p.GetReserveAddressByID(ctx, nil, NewGetReserveAddressByIDRequest(s.pool, id))
		s.Require().NoError(err)
		s.Require().False(asset.IsZero(), "category %d lists unused reserve id %d", s.category, id)
		s.Require().Contains(fmt.Sprint(list), asset.String())
	}

	var zeros []uint16
	if s.ltvzero {
		ltvzero, err := s.p.GetEModeCategoryLtvzeroBitmap(ctx, nil, req)
		s.Require().NoError(err)
		zeros = ltvzero.ReserveIDs()
	} else {
		_, err = s.p.GetEModeCategoryLtvzeroBitmap(ctx, nil, req)
		s.Require().ErrorContains(err, "aavev3: getEModeCategoryLtvzeroBitmap: ")
	}
	var isolated bool
	if s.isolated {
		isolated, err = s.p.GetIsEModeCategoryIsolated(ctx, nil, req)
		s.Require().NoError(err)
	} else {
		_, err = s.p.GetIsEModeCategoryIsolated(ctx, nil, req)
		s.Require().ErrorContains(err, "aavev3: getIsEModeCategoryIsolated: ")
	}

	s.T().Logf("Pool %s Test01CategoryGettersAgree Result", s.pool)
	s.T().Logf("\tcategory %d %q: %+v", s.category, label, config)
	s.T().Logf("\tcollateral ids %v, borrowable ids %v, ltvzero ids %v (supported %t), isolated %t (supported %t)", collateral.ReserveIDs(), borrowable.ReserveIDs(), zeros, s.ltvzero, isolated, s.isolated)
}

func (s *EModeSuite) Test02UnusedCategoryReadsZero() {
	ctx := s.ctx
	req := NewGetEModeCategoryRequest(s.pool, s.unused)
	legacy, err := s.p.GetEModeCategoryData(ctx, nil, req)
	s.Require().NoError(err)
	s.Require().Equal(fmt.Sprint(NewEModeCategoryLegacy(0, 0, 0, types.ZeroAddress(), "")), fmt.Sprint(legacy))
	if s.split {
		collateral, err := s.p.GetEModeCategoryCollateralBitmap(ctx, nil, req)
		s.Require().NoError(err)
		s.Require().Empty(collateral.ReserveIDs())
		borrowable, err := s.p.GetEModeCategoryBorrowableBitmap(ctx, nil, req)
		s.Require().NoError(err)
		s.Require().Empty(borrowable.ReserveIDs())
		label, err := s.p.GetEModeCategoryLabel(ctx, nil, req)
		s.Require().NoError(err)
		s.Require().Empty(label)
	}
	none, err := s.p.GetEModeCategoryData(ctx, nil, NewGetEModeCategoryRequest(s.pool, 0))
	s.Require().NoError(err)
	s.Require().Zero(none.LiquidationThreshold)
	mode, err := s.p.GetUserEMode(ctx, nil, NewGetUserEModeRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(mode.Sign())

	s.T().Logf("Pool %s Test02UnusedCategoryReadsZero Result", s.pool)
	s.T().Logf("\tcategory %d: %+v, category 0: %+v, owner category %s", s.unused, legacy, none, mode)
}

func (s *EModeSuite) Test03UnusedCategoryRevertsBeforeSending() {
	signed, err := s.p.SetUserEMode(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSetUserEModeRequest(s.pool, s.unused))
	s.Require().ErrorIs(err, ErrInconsistentEModeCategory)
	s.Require().Nil(signed)
	var rpcErr *rpc.ResponseError
	s.Require().ErrorAs(err, &rpcErr)

	s.T().Logf("Pool %s Test03UnusedCategoryRevertsBeforeSending Result", s.pool)
	s.T().Logf("\tsetUserEMode(%d): %v", s.unused, err)
}

func (s *EModeSuite) Test04EnterCategoryWithoutPosition() {
	if s.category == 0 {
		s.T().Skipf("pool %s has no configured eMode category among 1..32", s.pool)
	}
	setTx, err := s.p.SetUserEMode(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSetUserEModeRequest(s.pool, s.category))
	s.Require().NoError(err)
	hash, err := setTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setUserEMode reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractUserEModeSets(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().Equal(fmt.Sprint(*NewUserEModeSetEvent(s.pool, s.owner, s.category)), fmt.Sprint(events[0]))
	mode, err := s.p.GetUserEMode(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewGetUserEModeRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Equal(uint64(s.category), mode.Uint64())
	before, err := s.p.GetUserEMode(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), NewGetUserEModeRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(before.Sign())
	account, err := s.p.GetUserAccountData(s.ctx, nil, NewGetUserAccountDataRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(account.TotalCollateralBase.Sign())

	s.T().Logf("Pool %s Test04EnterCategoryWithoutPosition Result", s.pool)
	s.T().Logf("\towner category %s -> %s at block %d (gas %d): %s", before, mode, receipt.BlockNumber, receipt.GasUsed, hash)
}

func (s *EModeSuite) Test05SameCategoryAgainKeepsMode() {
	if s.category == 0 {
		s.T().Skipf("pool %s has no configured eMode category among 1..32", s.pool)
	}
	setTx, err := s.p.SetUserEMode(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSetUserEModeRequest(s.pool, s.category))
	s.Require().NoError(err)
	hash, err := setTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "repeated setUserEMode reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractUserEModeSets(receipt.Logs)
	s.Require().NoError(err)
	s.Require().LessOrEqual(len(events), 1)
	mode, err := s.p.GetUserEMode(s.ctx, nil, NewGetUserEModeRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Equal(uint64(s.category), mode.Uint64())

	s.T().Logf("Pool %s Test05SameCategoryAgainKeepsMode Result", s.pool)
	s.T().Logf("\trevision %d emitted %d UserEModeSet events for an unchanged category (gas %d): %s", s.revision, len(events), receipt.GasUsed, hash)
}

func (s *EModeSuite) Test06SupplyInCategoryUsesCategoryLTV() {
	if !s.wrappedIn {
		s.T().Skipf("no category on pool %s boosts wrapped native %s (reserve id %d)", s.pool, s.wrapped, s.reserve.ID)
	}
	opts := bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer))
	depositTx, err := s.w.Deposit(s.ctx, opts, weth.NewDepositRequest(s.wrapped, s.amount))
	s.Require().NoError(err)
	depositHash, err := depositTx.Hash()
	s.Require().NoError(err)
	depositReceipt, err := tx.WaitForReceipt(s.ctx, s.client, depositHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(depositReceipt.Status, "wrap reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(depositReceipt.EffectiveGasPrice, new(big.Int).SetUint64(depositReceipt.GasUsed)))

	approveTx, err := s.erc.Approve(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(s.wrapped, s.pool, s.amount))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(approveReceipt.EffectiveGasPrice, new(big.Int).SetUint64(approveReceipt.GasUsed)))

	supplyTx, err := s.p.Supply(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSupplyRequest(s.pool, s.wrapped, s.amount, s.owner, 0))
	s.Require().NoError(err)
	supplyHash, err := supplyTx.Hash()
	s.Require().NoError(err)
	supplyReceipt, err := tx.WaitForReceipt(s.ctx, s.client, supplyHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(supplyReceipt.Status, "supply reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(supplyReceipt.EffectiveGasPrice, new(big.Int).SetUint64(supplyReceipt.GasUsed)))
	s.supplied = true

	user, err := s.p.GetUserConfiguration(s.ctx, nil, NewGetUserConfigurationRequest(s.pool, s.owner))
	s.Require().NoError(err)
	collateral, err := user.IsUsingAsCollateral(s.reserve.ID)
	s.Require().NoError(err)
	s.Require().True(collateral, "first supply did not enable collateral")
	account, err := s.p.GetUserAccountData(s.ctx, nil, NewGetUserAccountDataRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Positive(account.TotalCollateralBase.Sign())
	s.Require().Equal(uint64(s.categoryLTV), account.LTV.Uint64())
	s.Require().Equal(uint64(s.categoryLT), account.CurrentLiquidationThreshold.Uint64())
	s.Require().Positive(account.AvailableBorrowsBase.Sign())

	s.T().Logf("Pool %s Test06SupplyInCategoryUsesCategoryLTV Result", s.pool)
	s.T().Logf("\tsupplied %s: %s", s.amount, supplyHash)
	s.T().Logf("\taccount %+v", account)
}

func (s *EModeSuite) Test07LeaveCategoryRestoresReserveLTV() {
	if !s.supplied {
		s.T().Skipf("owner has no collateral in a category on pool %s", s.pool)
	}
	setTx, err := s.p.SetUserEMode(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSetUserEModeRequest(s.pool, 0))
	s.Require().NoError(err)
	hash, err := setTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "leaving eMode reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractUserEModeSets(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().Equal(fmt.Sprint(*NewUserEModeSetEvent(s.pool, s.owner, 0)), fmt.Sprint(events[0]))
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	cfg, err := s.p.GetConfiguration(s.ctx, at, NewGetConfigurationRequest(s.pool, s.wrapped))
	s.Require().NoError(err)
	account, err := s.p.GetUserAccountData(s.ctx, at, NewGetUserAccountDataRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(cfg.LTV().Cmp(account.LTV), "account ltv %s, reserve ltv %s", account.LTV, cfg.LTV())
	s.Require().Zero(cfg.LiquidationThreshold().Cmp(account.CurrentLiquidationThreshold), "account threshold %s, reserve threshold %s", account.CurrentLiquidationThreshold, cfg.LiquidationThreshold())
	s.Require().Less(account.LTV.Uint64(), uint64(s.categoryLTV))

	s.T().Logf("Pool %s Test07LeaveCategoryRestoresReserveLTV Result", s.pool)
	s.T().Logf("\taccount ltv %d -> %s, threshold %d -> %s: %s", s.categoryLTV, account.LTV, s.categoryLT, account.CurrentLiquidationThreshold, hash)
}

func (s *EModeSuite) Test08ReenterCategoryWithCollateral() {
	if !s.supplied {
		s.T().Skipf("owner has no collateral in a category on pool %s", s.pool)
	}
	setTx, err := s.p.SetUserEMode(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSetUserEModeRequest(s.pool, s.category))
	s.Require().NoError(err)
	hash, err := setTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "reentering eMode reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	account, err := s.p.GetUserAccountData(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewGetUserAccountDataRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Equal(uint64(s.categoryLTV), account.LTV.Uint64())

	s.T().Logf("Pool %s Test08ReenterCategoryWithCollateral Result", s.pool)
	s.T().Logf("\taccount ltv back to %s with collateral %s: %s", account.LTV, account.TotalCollateralBase, hash)
}

func (s *EModeSuite) Test09UnapprovedManagerRevertsBeforeSending() {
	if !s.managers {
		_, err := s.p.IsApprovedPositionManager(s.ctx, nil, NewIsApprovedPositionManagerRequest(s.pool, s.owner, s.manager))
		s.Require().ErrorContains(err, "aavev3: isApprovedPositionManager: ")
		s.T().Skipf("pool %s revision %d has no position managers", s.pool, s.revision)
	}
	approved, err := s.p.IsApprovedPositionManager(s.ctx, nil, NewIsApprovedPositionManagerRequest(s.pool, s.owner, s.manager))
	s.Require().NoError(err)
	s.Require().False(approved)

	managerOpts := bind.NewTransactOptions(s.managerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer))
	signed, modeErr := s.p.SetUserEModeOnBehalfOf(s.ctx, managerOpts, NewSetUserEModeOnBehalfOfRequest(s.pool, 0, s.owner))
	s.Require().ErrorIs(modeErr, ErrCallerNotPositionManager)
	s.Require().Nil(signed)
	signed, collateralErr := s.p.SetUserUseReserveAsCollateralOnBehalfOf(s.ctx, managerOpts, NewSetUserUseReserveAsCollateralOnBehalfOfRequest(s.pool, s.wrapped, false, s.owner))
	s.Require().ErrorIs(collateralErr, ErrCallerNotPositionManager)
	s.Require().Nil(signed)

	s.T().Logf("Pool %s Test09UnapprovedManagerRevertsBeforeSending Result", s.pool)
	s.T().Logf("\tmanager %s for owner %s: approved %t", s.manager, s.owner, approved)
	s.T().Logf("\tsetUserEModeOnBehalfOf: %v", modeErr)
	s.T().Logf("\tsetUserUseReserveAsCollateralOnBehalfOf: %v", collateralErr)
}

func (s *EModeSuite) Test10ApprovePositionManager() {
	if !s.managers {
		s.T().Skipf("pool %s revision %d has no position managers", s.pool, s.revision)
	}
	approveTx, err := s.p.ApprovePositionManager(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewApprovePositionManagerRequest(s.pool, s.manager, true))
	s.Require().NoError(err)
	hash, err := approveTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approvePositionManager reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	approvals, err := ExtractPositionManagerApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(approvals, 1)
	s.Require().Equal(fmt.Sprint(*NewPositionManagerEvent(s.pool, s.owner, s.manager)), fmt.Sprint(approvals[0]))
	revocations, err := ExtractPositionManagerRevocations(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(revocations)
	approved, err := s.p.IsApprovedPositionManager(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewIsApprovedPositionManagerRequest(s.pool, s.owner, s.manager))
	s.Require().NoError(err)
	s.Require().True(approved)
	reverse, err := s.p.IsApprovedPositionManager(s.ctx, nil, NewIsApprovedPositionManagerRequest(s.pool, s.manager, s.owner))
	s.Require().NoError(err)
	s.Require().False(reverse)

	s.T().Logf("Pool %s Test10ApprovePositionManager Result", s.pool)
	s.T().Logf("\towner %s approved manager %s (gas %d): %s", s.owner, s.manager, receipt.GasUsed, hash)
}

func (s *EModeSuite) Test11ManagerSetsEModeOnBehalf() {
	if !s.managers {
		s.T().Skipf("pool %s revision %d has no position managers", s.pool, s.revision)
	}
	setTx, err := s.p.SetUserEModeOnBehalfOf(s.ctx, bind.NewTransactOptions(s.managerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSetUserEModeOnBehalfOfRequest(s.pool, 0, s.owner))
	s.Require().NoError(err)
	hash, err := setTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setUserEModeOnBehalfOf reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractUserEModeSets(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().Equal(fmt.Sprint(*NewUserEModeSetEvent(s.pool, s.owner, 0)), fmt.Sprint(events[0]))
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	ownerMode, err := s.p.GetUserEMode(s.ctx, at, NewGetUserEModeRequest(s.pool, s.owner))
	s.Require().NoError(err)
	s.Require().Zero(ownerMode.Sign())
	managerMode, err := s.p.GetUserEMode(s.ctx, at, NewGetUserEModeRequest(s.pool, s.manager))
	s.Require().NoError(err)
	s.Require().Zero(managerMode.Sign())

	s.T().Logf("Pool %s Test11ManagerSetsEModeOnBehalf Result", s.pool)
	s.T().Logf("\tmanager %s moved owner %s to category %s (gas %d): %s", s.manager, s.owner, ownerMode, receipt.GasUsed, hash)
}

func (s *EModeSuite) Test12ManagerTogglesCollateralOnBehalf() {
	if !s.managers {
		s.T().Skipf("pool %s revision %d has no position managers", s.pool, s.revision)
	}
	if !s.supplied {
		s.T().Skipf("owner has no supplied collateral on pool %s", s.pool)
	}
	var hashes []string
	for _, use := range []bool{false, true} {
		toggleTx, err := s.p.SetUserUseReserveAsCollateralOnBehalfOf(s.ctx, bind.NewTransactOptions(s.managerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSetUserUseReserveAsCollateralOnBehalfOfRequest(s.pool, s.wrapped, use, s.owner))
		s.Require().NoError(err)
		hash, err := toggleTx.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "setUserUseReserveAsCollateralOnBehalfOf(%t) reverted", use)
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

		enabled, err := ExtractReserveUsedAsCollateralEnabled(receipt.Logs)
		s.Require().NoError(err)
		disabled, err := ExtractReserveUsedAsCollateralDisabled(receipt.Logs)
		s.Require().NoError(err)
		if use {
			s.Require().Len(enabled, 1)
			s.Require().Empty(disabled)
			s.Require().True(enabled[0].User.Equal(s.owner))
			s.Require().True(enabled[0].Reserve.Equal(s.wrapped))
		} else {
			s.Require().Len(disabled, 1)
			s.Require().Empty(enabled)
			s.Require().True(disabled[0].User.Equal(s.owner))
			s.Require().True(disabled[0].Reserve.Equal(s.wrapped))
		}
		user, err := s.p.GetUserConfiguration(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewGetUserConfigurationRequest(s.pool, s.owner))
		s.Require().NoError(err)
		collateral, err := user.IsUsingAsCollateral(s.reserve.ID)
		s.Require().NoError(err)
		s.Require().Equal(use, collateral)
		hashes = append(hashes, hash.String())
	}

	s.T().Logf("Pool %s Test12ManagerTogglesCollateralOnBehalf Result", s.pool)
	s.T().Logf("\tmanager %s disabled then re-enabled owner %s collateral %s: %v", s.manager, s.owner, s.wrapped, hashes)
}

func (s *EModeSuite) Test13ManagerRenouncesRole() {
	if !s.managers {
		s.T().Skipf("pool %s revision %d has no position managers", s.pool, s.revision)
	}
	renounceTx, err := s.p.RenouncePositionManagerRole(s.ctx, bind.NewTransactOptions(s.managerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewRenouncePositionManagerRoleRequest(s.pool, s.owner))
	s.Require().NoError(err)
	hash, err := renounceTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "renouncePositionManagerRole reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	revocations, err := ExtractPositionManagerRevocations(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(revocations, 1)
	s.Require().Equal(fmt.Sprint(*NewPositionManagerEvent(s.pool, s.owner, s.manager)), fmt.Sprint(revocations[0]))
	approved, err := s.p.IsApprovedPositionManager(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewIsApprovedPositionManagerRequest(s.pool, s.owner, s.manager))
	s.Require().NoError(err)
	s.Require().False(approved)
	signed, err := s.p.SetUserEModeOnBehalfOf(s.ctx, bind.NewTransactOptions(s.managerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSetUserEModeOnBehalfOfRequest(s.pool, 0, s.owner))
	s.Require().ErrorIs(err, ErrCallerNotPositionManager)
	s.Require().Nil(signed)

	s.T().Logf("Pool %s Test13ManagerRenouncesRole Result", s.pool)
	s.T().Logf("\tmanager %s renounced owner %s (gas %d): %s", s.manager, s.owner, receipt.GasUsed, hash)
}

func (s *EModeSuite) Test14OwnerApprovesThenRevokes() {
	if !s.managers {
		s.T().Skipf("pool %s revision %d has no position managers", s.pool, s.revision)
	}
	var hashes []string
	for _, approve := range []bool{true, false} {
		approveTx, err := s.p.ApprovePositionManager(s.ctx, bind.NewTransactOptions(s.ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewApprovePositionManagerRequest(s.pool, s.manager, approve))
		s.Require().NoError(err)
		hash, err := approveTx.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "approvePositionManager(%t) reverted", approve)
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

		approvals, err := ExtractPositionManagerApprovals(receipt.Logs)
		s.Require().NoError(err)
		revocations, err := ExtractPositionManagerRevocations(receipt.Logs)
		s.Require().NoError(err)
		want := fmt.Sprint(*NewPositionManagerEvent(s.pool, s.owner, s.manager))
		if approve {
			s.Require().Len(approvals, 1)
			s.Require().Empty(revocations)
			s.Require().Equal(want, fmt.Sprint(approvals[0]))
		} else {
			s.Require().Len(revocations, 1)
			s.Require().Empty(approvals)
			s.Require().Equal(want, fmt.Sprint(revocations[0]))
		}
		approved, err := s.p.IsApprovedPositionManager(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewIsApprovedPositionManagerRequest(s.pool, s.owner, s.manager))
		s.Require().NoError(err)
		s.Require().Equal(approve, approved)
		hashes = append(hashes, hash.String())
	}

	s.T().Logf("Pool %s Test14OwnerApprovesThenRevokes Result", s.pool)
	s.T().Logf("\towner %s approved then revoked manager %s: %v", s.owner, s.manager, hashes)
}
