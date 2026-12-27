package v3

import (
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/chainlink/feeds"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type UiPoolDataProviderSuite struct {
	suite.Suite

	RPCURL      string
	ProviderHex string
	UiHex       string

	client   rpc.Client
	ui       *UiPoolDataProvider
	ap       *PoolAddressesProvider
	p        *Pool
	dp       *ProtocolDataProvider
	o        *Oracle
	erc      *erc20.ERC20
	provider *types.Address
	contract *types.Address
	pool     *types.Address
	data     *types.Address
	oracle   *types.Address
	head     uint64
	opts     *bind.CallOptions
	assets   []types.Address
	reserves *UiReservesData
	legacy   error
}

func TestUiPoolDataProviderSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Aave.V3.UiPoolDataProvider == "" {
		t.Skip("testenv: no Aave V3 UiPoolDataProvider configured for this network")
	}
	for _, m := range append([]testenv.AaveV3AddressBook{c.Addresses.Protocol.Aave.V3}, c.Addresses.Protocol.Aave.V3Markets...) {
		t.Run(m.Market, func(t *testing.T) {
			if m.UiPoolDataProvider == "" {
				t.Skip("testenv: no Aave V3 UiPoolDataProvider configured for this market")
			}
			suite.Run(t, &UiPoolDataProviderSuite{
				RPCURL:      c.RPCURL,
				ProviderHex: m.PoolAddressesProvider,
				UiHex:       m.UiPoolDataProvider,
			})
		})
	}
}

func (s *UiPoolDataProviderSuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.ui = NewUiPoolDataProvider(s.client)
	s.ap = NewPoolAddressesProvider(s.client)
	s.p = NewPool(s.client)
	s.dp = NewProtocolDataProvider(s.client)
	s.o = NewOracle(s.client)
	s.erc = erc20.New(s.client)
	s.provider = types.MustNewAddressFromHex(s.ProviderHex)
	s.contract = types.MustNewAddressFromHex(s.UiHex)

	var head string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHBlockNumber("1", &head)))
	n, err := strconv.ParseUint(head, 0, 64)
	s.Require().NoError(err)
	s.head = n
	s.opts = bind.NewCallOptions().WithBlock(head)

	req := NewAddressesProviderRequest(s.provider)
	s.pool, err = s.ap.GetPool(ctx, s.opts, req)
	s.Require().NoError(err)
	s.data, err = s.ap.GetPoolDataProvider(ctx, s.opts, req)
	s.Require().NoError(err)
	s.oracle, err = s.ap.GetPriceOracle(ctx, s.opts, req)
	s.Require().NoError(err)
	s.assets, err = s.p.GetReservesList(ctx, s.opts, NewGetReservesListRequest(s.pool))
	s.Require().NoError(err)
	s.Require().NotEmpty(s.assets)

	s.reserves, err = s.ui.GetReservesData(ctx, s.opts, NewUiMarketRequest(s.contract, s.provider))
	if err != nil && strings.Contains(err.Error(), "V3.8") {
		s.legacy = err
	} else {
		s.Require().NoError(err)
	}
	s.T().Logf("ui %s, pool %s, oracle %s, %d reserves at block %d, legacy layout: %v", s.contract, s.pool, s.oracle, len(s.assets), s.head, s.legacy)
}

func (s *UiPoolDataProviderSuite) Test01ReservesListMatchesPool() {
	got, err := s.ui.GetReservesList(s.T().Context(), s.opts, NewUiMarketRequest(s.contract, s.provider))
	s.Require().NoError(err)
	s.Require().Len(got, len(s.assets))
	for i := range got {
		s.Require().True(got[i].Equal(&s.assets[i]), "index %d: ui %s, pool %s", i, got[i], s.assets[i])
	}
	s.T().Logf("ui and pool list the same %d reserves in the same order", len(got))
}

func (s *UiPoolDataProviderSuite) Test02ReservesDataMatchesPoolReserveData() {
	if s.legacy != nil {
		s.T().Skipf("pre-V3.8 UI provider: %v", s.legacy)
	}
	ctx := s.T().Context()
	s.Require().Len(s.reserves.Reserves, len(s.assets))
	for i := range s.reserves.Reserves {
		r := &s.reserves.Reserves[i]
		s.Require().True(r.UnderlyingAsset.Equal(&s.assets[i]), "index %d", i)
		base, err := s.p.GetReserveData(ctx, s.opts, NewGetReserveDataRequest(s.pool, r.UnderlyingAsset))
		s.Require().NoError(err, r.UnderlyingAsset.String())

		s.Require().Zero(r.LiquidityIndex.Cmp(base.LiquidityIndex), "%s liquidityIndex", r.Symbol)
		s.Require().Zero(r.VariableBorrowIndex.Cmp(base.VariableBorrowIndex), "%s variableBorrowIndex", r.Symbol)
		s.Require().Zero(r.LiquidityRate.Cmp(base.CurrentLiquidityRate), "%s liquidityRate", r.Symbol)
		s.Require().Zero(r.VariableBorrowRate.Cmp(base.CurrentVariableBorrowRate), "%s variableBorrowRate", r.Symbol)
		s.Require().Equal(base.LastUpdateTimestamp, r.LastUpdateTimestamp, "%s lastUpdateTimestamp", r.Symbol)
		s.Require().True(r.ATokenAddress.Equal(base.ATokenAddress), "%s aToken", r.Symbol)
		s.Require().True(r.VariableDebtTokenAddress.Equal(base.VariableDebtTokenAddress), "%s variableDebtToken", r.Symbol)
		s.Require().True(r.InterestRateStrategyAddress.Equal(base.InterestRateStrategyAddress), "%s strategy", r.Symbol)
		s.Require().Zero(r.AccruedToTreasury.Cmp(base.AccruedToTreasury), "%s accruedToTreasury", r.Symbol)
		s.T().Logf("%s (%s) id %d index %s rate %s updated %d", r.Symbol, r.UnderlyingAsset, base.ID, r.LiquidityIndex, r.VariableBorrowRate, r.LastUpdateTimestamp)
	}
}

func (s *UiPoolDataProviderSuite) Test03ReservesDataMatchesPoolConfiguration() {
	if s.legacy != nil {
		s.T().Skipf("pre-V3.8 UI provider: %v", s.legacy)
	}
	ctx := s.T().Context()
	for i := range s.reserves.Reserves {
		r := &s.reserves.Reserves[i]
		cfg, err := s.p.GetConfiguration(ctx, s.opts, NewGetConfigurationRequest(s.pool, r.UnderlyingAsset))
		s.Require().NoError(err, r.UnderlyingAsset.String())

		s.Require().Zero(r.BaseLTVAsCollateral.Cmp(cfg.LTV()), "%s ltv", r.Symbol)
		s.Require().Zero(r.ReserveLiquidationThreshold.Cmp(cfg.LiquidationThreshold()), "%s threshold", r.Symbol)
		s.Require().Zero(r.ReserveLiquidationBonus.Cmp(cfg.LiquidationBonus()), "%s bonus", r.Symbol)
		s.Require().Zero(r.Decimals.Cmp(cfg.Decimals()), "%s decimals", r.Symbol)
		s.Require().Zero(r.ReserveFactor.Cmp(cfg.ReserveFactor()), "%s reserveFactor", r.Symbol)
		s.Require().Equal(cfg.LTV().Sign() != 0, r.UsageAsCollateralEnabled, "%s usageAsCollateralEnabled", r.Symbol)
		s.Require().Equal(cfg.IsActive(), r.IsActive, "%s active", r.Symbol)
		s.Require().Equal(cfg.IsFrozen(), r.IsFrozen, "%s frozen", r.Symbol)
		s.Require().Equal(cfg.IsBorrowingEnabled(), r.BorrowingEnabled, "%s borrowing", r.Symbol)
		s.Require().Equal(cfg.IsPaused(), r.IsPaused, "%s paused", r.Symbol)
		s.Require().Zero(r.BorrowCap.Cmp(cfg.BorrowCap()), "%s borrowCap", r.Symbol)
		s.Require().Zero(r.SupplyCap.Cmp(cfg.SupplyCap()), "%s supplyCap", r.Symbol)
		base, err := s.p.GetReserveData(ctx, s.opts, NewGetReserveDataRequest(s.pool, r.UnderlyingAsset))
		s.Require().NoError(err, r.UnderlyingAsset.String())
		s.Require().True(r.DebtCeiling.Sign() == 0 || r.DebtCeiling.Cmp(cfg.DebtCeiling()) == 0, "%s debtCeiling %s, config %s", r.Symbol, r.DebtCeiling, cfg.DebtCeiling())
		s.Require().True(r.DebtCeilingDecimals.Sign() == 0 || r.DebtCeilingDecimals.Cmp(big.NewInt(2)) == 0, "%s debtCeilingDecimals %s", r.Symbol, r.DebtCeilingDecimals)
		s.Require().True(!r.IsSiloedBorrowing || cfg.IsSiloedBorrowing(), "%s siloed without the config bit", r.Symbol)
		s.Require().True(r.IsolationModeTotalDebt.Sign() == 0 || r.IsolationModeTotalDebt.Cmp(base.IsolationModeTotalDebt) == 0, "%s isolationModeTotalDebt %s, pool %s", r.Symbol, r.IsolationModeTotalDebt, base.IsolationModeTotalDebt)
		s.Require().True(!r.BorrowableInIsolation || cfg.IsBorrowableInIsolation(), "%s borrowableInIsolation without the config bit", r.Symbol)
		s.T().Logf("%s ltv %s lt %s bonus %s factor %s caps %s/%s active %t frozen %t borrowing %t paused %t | ui ceiling %s/%s siloed %t isolationDebt %s isolationBorrowable %t | config ceiling %s siloed %t isolationBorrowable %t pool isolationDebt %s",
			r.Symbol, r.BaseLTVAsCollateral, r.ReserveLiquidationThreshold, r.ReserveLiquidationBonus, r.ReserveFactor, r.BorrowCap, r.SupplyCap,
			r.IsActive, r.IsFrozen, r.BorrowingEnabled, r.IsPaused, r.DebtCeiling, r.DebtCeilingDecimals, r.IsSiloedBorrowing, r.IsolationModeTotalDebt, r.BorrowableInIsolation,
			cfg.DebtCeiling(), cfg.IsSiloedBorrowing(), cfg.IsBorrowableInIsolation(), base.IsolationModeTotalDebt)
	}
}

func (s *UiPoolDataProviderSuite) Test04ReservesDataMatchesOracleTokensAndDataProvider() {
	if s.legacy != nil {
		s.T().Skipf("pre-V3.8 UI provider: %v", s.legacy)
	}
	ctx := s.T().Context()
	scaledTotalSupply := abi.NewFunction("scaledTotalSupply", nil, abi.NewTypes(abi.Uint256))
	for i := range s.reserves.Reserves {
		r := &s.reserves.Reserves[i]
		asset := NewOracleAssetRequest(s.oracle, r.UnderlyingAsset)
		price, err := s.o.GetAssetPrice(ctx, s.opts, asset)
		s.Require().NoError(err, r.Symbol)
		s.Require().Zero(r.PriceInMarketReferenceCurrency.Cmp(price), "%s price", r.Symbol)
		source, err := s.o.GetSourceOfAsset(ctx, s.opts, asset)
		s.Require().NoError(err, r.Symbol)
		s.Require().True(r.PriceOracle.Equal(source), "%s priceOracle", r.Symbol)

		liquidity, err := s.erc.BalanceOf(ctx, s.opts, erc20.NewBalanceOfRequest(r.UnderlyingAsset, r.ATokenAddress))
		s.Require().NoError(err, r.Symbol)
		s.Require().Zero(r.AvailableLiquidity.Cmp(liquidity), "%s availableLiquidity", r.Symbol)
		raw, err := bind.Call(ctx, s.client, s.opts, r.VariableDebtTokenAddress, scaledTotalSupply.SelectorBytes())
		s.Require().NoError(err, r.Symbol)
		scaledDebt, err := scaledTotalSupply.DecodeSingleReturn[*big.Int](raw)
		s.Require().NoError(err, r.Symbol)
		s.Require().Zero(r.TotalScaledVariableDebt.Cmp(scaledDebt), "%s totalScaledVariableDebt", r.Symbol)

		if r.UnderlyingAsset.Equal(types.MustNewAddressFromHex("0x9f8F72aA9304c8B593d555F12eF6589cC3A579A2")) {
			raw, err := bind.Call(ctx, s.client, s.opts, r.UnderlyingAsset, abi.NewFunction("symbol", nil, abi.NewTypes(abi.Bytes32)).SelectorBytes())
			s.Require().NoError(err, r.UnderlyingAsset.String())
			s.Require().Equal(strings.TrimRight(string(raw), "\x00"), r.Symbol)
			raw, err = bind.Call(ctx, s.client, s.opts, r.UnderlyingAsset, abi.NewFunction("name", nil, abi.NewTypes(abi.Bytes32)).SelectorBytes())
			s.Require().NoError(err, r.UnderlyingAsset.String())
			s.Require().Equal(strings.TrimRight(string(raw), "\x00"), r.Name)
		} else {
			symbol, err := s.erc.Symbol(ctx, s.opts, erc20.NewSymbolRequest(r.UnderlyingAsset))
			s.Require().NoError(err, r.UnderlyingAsset.String())
			s.Require().Equal(symbol, r.Symbol)
			name, err := s.erc.Name(ctx, s.opts, erc20.NewNameRequest(r.UnderlyingAsset))
			s.Require().NoError(err, r.UnderlyingAsset.String())
			s.Require().Equal(name, r.Name)
		}

		req := NewDataProviderAssetRequest(s.data, r.UnderlyingAsset)
		flash, err := s.dp.GetFlashLoanEnabled(ctx, s.opts, req)
		s.Require().NoError(err, r.Symbol)
		s.Require().Equal(flash, r.FlashLoanEnabled, "%s flashLoanEnabled", r.Symbol)
		virtual, err := s.dp.GetVirtualUnderlyingBalance(ctx, s.opts, req)
		s.Require().NoError(err, r.Symbol)
		s.Require().Zero(r.VirtualUnderlyingBalance.Cmp(virtual), "%s virtualUnderlyingBalance", r.Symbol)
		deficit, err := s.dp.GetReserveDeficit(ctx, s.opts, req)
		s.Require().NoError(err, r.Symbol)
		s.Require().Zero(r.Deficit.Cmp(deficit), "%s deficit", r.Symbol)
		s.T().Logf("%s price %s source %s liquidity %s virtual %s scaledDebt %s deficit %s flash %t", r.Symbol, r.PriceInMarketReferenceCurrency, r.PriceOracle, r.AvailableLiquidity, r.VirtualUnderlyingBalance, r.TotalScaledVariableDebt, r.Deficit, r.FlashLoanEnabled)
	}
}

func (s *UiPoolDataProviderSuite) Test05InterestRateParametersMatchStrategy() {
	if s.legacy != nil {
		s.T().Skipf("pre-V3.8 UI provider: %v", s.legacy)
	}
	ctx := s.T().Context()
	rateData := abi.NewFunction("getInterestRateData", abi.NewTypes(abi.Address), abi.NewTypes(abi.Tuple(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256)))
	for i := range s.reserves.Reserves {
		r := &s.reserves.Reserves[i]
		calldata, err := rateData.EncodeCall(r.UnderlyingAsset)
		s.Require().NoError(err)
		raw, err := bind.Call(ctx, s.client, s.opts, r.InterestRateStrategyAddress, calldata)
		if err != nil {
			s.Require().Zero(r.OptimalUsageRatio.Sign(), "%s optimal without strategy data", r.Symbol)
			s.Require().Zero(r.BaseVariableBorrowRate.Sign(), "%s base rate without strategy data", r.Symbol)
			s.Require().Zero(r.VariableRateSlope1.Sign(), "%s slope1 without strategy data", r.Symbol)
			s.Require().Zero(r.VariableRateSlope2.Sign(), "%s slope2 without strategy data", r.Symbol)
			s.T().Logf("%s strategy %s has no getInterestRateData: %v", r.Symbol, r.InterestRateStrategyAddress, err)
			continue
		}
		f, err := rateData.DecodeSingleReturn[[]any](raw)
		s.Require().NoError(err, r.Symbol)
		s.Require().Len(f, 4)
		s.Require().Zero(r.OptimalUsageRatio.Cmp(f[0].(*big.Int)), "%s optimalUsageRatio", r.Symbol)
		s.Require().Zero(r.BaseVariableBorrowRate.Cmp(f[1].(*big.Int)), "%s baseVariableBorrowRate", r.Symbol)
		s.Require().Zero(r.VariableRateSlope1.Cmp(f[2].(*big.Int)), "%s slope1", r.Symbol)
		s.Require().Zero(r.VariableRateSlope2.Cmp(f[3].(*big.Int)), "%s slope2", r.Symbol)
		s.T().Logf("%s optimal %s base %s slope1 %s slope2 %s", r.Symbol, r.OptimalUsageRatio, r.BaseVariableBorrowRate, r.VariableRateSlope1, r.VariableRateSlope2)
	}
}

func (s *UiPoolDataProviderSuite) Test06BaseCurrencyMatchesOracleAndChainlink() {
	if s.legacy != nil {
		s.T().Skipf("pre-V3.8 UI provider: %v", s.legacy)
	}
	ctx := s.T().Context()
	base := s.reserves.BaseCurrency
	unit, err := s.o.GetBaseCurrencyUnit(ctx, s.opts, NewOracleRequest(s.oracle))
	s.Require().NoError(err)
	s.Require().Zero(base.MarketReferenceCurrencyUnit.Cmp(unit), "marketReferenceCurrencyUnit")
	s.Require().Zero(base.MarketReferenceCurrencyPriceInUsd.Cmp(unit), "marketReferenceCurrencyPriceInUsd")

	native, err := s.ui.GetNetworkBaseTokenPriceInUsdProxyAggregator(ctx, s.opts, NewUiPoolDataProviderRequest(s.contract))
	s.Require().NoError(err)
	reference, err := s.ui.GetMarketReferenceCurrencyPriceInUsdProxyAggregator(ctx, s.opts, NewUiPoolDataProviderRequest(s.contract))
	s.Require().NoError(err)
	s.Require().False(native.IsZero())

	agg := feeds.NewAggregator(s.client)
	round, err := agg.LatestRoundData(ctx, s.opts, feeds.NewLatestRoundDataRequest(native))
	s.Require().NoError(err)
	s.Require().Zero(base.NetworkBaseTokenPriceInUsd.Cmp(round.Answer), "networkBaseTokenPriceInUsd")
	decimals, err := agg.Decimals(ctx, s.opts, feeds.NewDecimalsRequest(native))
	s.Require().NoError(err)
	s.Require().Equal(decimals, base.NetworkBaseTokenPriceDecimals)
	s.Require().Positive(base.NetworkBaseTokenPriceInUsd.Sign())
	s.T().Logf("unit %s referencePrice %s | native feed %s answer %s decimals %d updated %s | reference feed %s", base.MarketReferenceCurrencyUnit, base.MarketReferenceCurrencyPriceInUsd, native, round.Answer, decimals, round.UpdatedAt, reference)
}

func (s *UiPoolDataProviderSuite) Test07EModesMatchPoolGetters() {
	ctx := s.T().Context()
	modes, err := s.ui.GetEModes(ctx, s.opts, NewUiMarketRequest(s.contract, s.provider))
	if s.legacy != nil {
		rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
		s.Require().True(ok && rpcErr.Reverted(), "pre-V3.8 getEModes should revert, got %v", err)
		s.T().Skipf("pre-V3.8 UI provider has no getEModes: %v", err)
	}
	s.Require().NoError(err)
	last := uint8(0)
	for i := range modes {
		m := &modes[i]
		s.Require().Greater(m.ID, last, "ids ascend")
		last = m.ID
		req := NewGetEModeCategoryRequest(s.pool, m.ID)
		cfg, err := s.p.GetEModeCategoryCollateralConfig(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().Equal(cfg.LTV, m.EMode.LTV, "eMode %d ltv", m.ID)
		s.Require().Equal(cfg.LiquidationThreshold, m.EMode.LiquidationThreshold, "eMode %d threshold", m.ID)
		s.Require().Equal(cfg.LiquidationBonus, m.EMode.LiquidationBonus, "eMode %d bonus", m.ID)
		s.Require().NotZero(m.EMode.LiquidationThreshold, "eMode %d listed without threshold", m.ID)
		label, err := s.p.GetEModeCategoryLabel(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().Equal(label, m.EMode.Label)
		collateral, err := s.p.GetEModeCategoryCollateralBitmap(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().Equal(collateral.ReserveIDs(), m.EMode.CollateralBitmap.ReserveIDs(), "eMode %d collateral", m.ID)
		borrowable, err := s.p.GetEModeCategoryBorrowableBitmap(ctx, s.opts, req)
		s.Require().NoError(err)
		s.Require().Equal(borrowable.ReserveIDs(), m.EMode.BorrowableBitmap.ReserveIDs(), "eMode %d borrowable", m.ID)
		ltvzero, ltvzeroErr := s.p.GetEModeCategoryLtvzeroBitmap(ctx, s.opts, req)
		if ltvzeroErr == nil {
			s.Require().Equal(ltvzero.ReserveIDs(), m.EMode.LtvzeroBitmap.ReserveIDs(), "eMode %d ltvzero", m.ID)
		} else {
			s.Require().Empty(m.EMode.LtvzeroBitmap.ReserveIDs(), "eMode %d ltvzero without getter", m.ID)
		}
		isolated, isolatedErr := s.p.GetIsEModeCategoryIsolated(ctx, s.opts, req)
		if isolatedErr == nil {
			s.Require().Equal(isolated, m.EMode.Isolated, "eMode %d isolated", m.ID)
		} else {
			s.Require().False(m.EMode.Isolated, "eMode %d isolated without getter", m.ID)
		}
		s.T().Logf("eMode %d %q ltv %d lt %d bonus %d collateral %v borrowable %v ltvzero %v (%v) isolated %t (%v)", m.ID, m.EMode.Label, m.EMode.LTV, m.EMode.LiquidationThreshold, m.EMode.LiquidationBonus,
			m.EMode.CollateralBitmap.ReserveIDs(), m.EMode.BorrowableBitmap.ReserveIDs(), m.EMode.LtvzeroBitmap.ReserveIDs(), ltvzeroErr, m.EMode.Isolated, isolatedErr)
	}
	for id := int(last) + 1; id <= int(last)+3 && id < 256; id++ {
		cfg, err := s.p.GetEModeCategoryCollateralConfig(ctx, s.opts, NewGetEModeCategoryRequest(s.pool, uint8(id)))
		s.Require().NoError(err)
		s.Require().Zero(cfg.LiquidationThreshold, "eMode %d after the last listed id is configured", id)
	}
	s.T().Logf("%d eModes, last id %d, next three ids unconfigured", len(modes), last)
}

func (s *UiPoolDataProviderSuite) Test08UserReservesMatchTokensAndPool() {
	if s.legacy != nil {
		s.T().Skipf("pre-V3.8 UI provider: %v", s.legacy)
	}
	ctx := s.T().Context()
	candidates := map[string]*types.Address{}
	windows := 0
	for offset := uint64(0); windows < 200 && offset+10 <= s.head && len(candidates) < 60; offset = offset*9/8 + 10 {
		windows++
		to := s.head - offset
		var logs []core.Log
		filter := rpc.NewLogFilter().WithFromBlock(encoding.Hex.EncodeUint64(to - 9)).WithToBlock(encoding.Hex.EncodeUint64(to)).WithAddresses(s.pool)
		if err := s.client.Call(ctx, rpc.ETHGetLogs("1", filter, &logs)); err != nil {
			s.T().Logf("no older logs below block %d: %v", to, err)
			break
		}
		supplies, err := ExtractSupplies(logs)
		s.Require().NoError(err)
		for _, e := range supplies {
			candidates[e.OnBehalfOf.String()] = e.OnBehalfOf
		}
		borrows, err := ExtractBorrows(logs)
		s.Require().NoError(err)
		for _, e := range borrows {
			candidates[e.OnBehalfOf.String()] = e.OnBehalfOf
		}
		repays, err := ExtractRepays(logs)
		s.Require().NoError(err)
		for _, e := range repays {
			candidates[e.User.String()] = e.User
		}
		withdraws, err := ExtractWithdraws(logs)
		s.Require().NoError(err)
		for _, e := range withdraws {
			candidates[e.User.String()] = e.User
		}
	}
	var users []*types.Address
	for _, user := range candidates {
		if len(users) >= 8 {
			break
		}
		account, err := s.p.GetUserAccountData(ctx, s.opts, NewGetUserAccountDataRequest(s.pool, user))
		s.Require().NoError(err, user.String())
		if account.TotalCollateralBase.Sign() > 0 || account.TotalDebtBase.Sign() > 0 {
			users = append(users, user)
		}
	}
	if len(users) == 0 {
		s.T().Skipf("no user with a position in %d log windows (%d candidates)", windows, len(candidates))
	}
	s.T().Logf("checking %d users with positions from %d log windows (%d candidates)", len(users), windows, len(candidates))

	aToken := NewAToken(s.client)
	debtToken := NewVariableDebtToken(s.client)
	for _, user := range users {
		got, err := s.ui.GetUserReservesData(ctx, s.opts, NewUiUserReservesRequest(s.contract, s.provider, user))
		s.Require().NoError(err, user.String())
		s.Require().Len(got.Reserves, len(s.assets))
		mode, err := s.p.GetUserEMode(ctx, s.opts, NewGetUserEModeRequest(s.pool, user))
		s.Require().NoError(err)
		s.Require().Equal(mode.Uint64(), uint64(got.EModeCategory), "%s eMode", user)
		userCfg, err := s.p.GetUserConfiguration(ctx, s.opts, NewGetUserConfigurationRequest(s.pool, user))
		s.Require().NoError(err)

		positions, idMismatches := 0, 0
		for i := range got.Reserves {
			u := &got.Reserves[i]
			r := &s.reserves.Reserves[i]
			s.Require().True(u.UnderlyingAsset.Equal(&s.assets[i]), "%s index %d", user, i)
			scaled, err := aToken.ScaledBalanceOf(ctx, s.opts, NewATokenUserRequest(r.ATokenAddress, user))
			s.Require().NoError(err)
			s.Require().Zero(u.ScaledATokenBalance.Cmp(scaled), "%s %s scaled aToken", user, r.Symbol)
			debt, err := debtToken.ScaledBalanceOf(ctx, s.opts, NewDebtTokenUserRequest(r.VariableDebtTokenAddress, user))
			s.Require().NoError(err)
			borrowingByIndex, err := userCfg.IsBorrowing(uint16(i))
			s.Require().NoError(err)
			if borrowingByIndex {
				s.Require().Zero(u.ScaledVariableDebt.Cmp(debt), "%s %s scaled debt", user, r.Symbol)
			} else {
				s.Require().Zero(u.ScaledVariableDebt.Sign(), "%s %s debt is skipped when the borrow bit at list index %d is off", user, r.Symbol, i)
			}

			byIndex, err := userCfg.IsUsingAsCollateral(uint16(i))
			s.Require().NoError(err)
			s.Require().Equal(byIndex, u.UsageAsCollateralEnabledOnUser, "%s %s collateral flag at list index %d", user, r.Symbol, i)
			base, err := s.p.GetReserveData(ctx, s.opts, NewGetReserveDataRequest(s.pool, r.UnderlyingAsset))
			s.Require().NoError(err)
			byID, err := userCfg.IsUsingAsCollateral(base.ID)
			s.Require().NoError(err)
			if byID != byIndex {
				idMismatches++
				s.T().Logf("%s %s list index %d != reserve id %d: flag by index %t, by id %t", user, r.Symbol, i, base.ID, byIndex, byID)
			}
			if u.ScaledATokenBalance.Sign() > 0 || u.ScaledVariableDebt.Sign() > 0 {
				positions++
				s.T().Logf("%s %s scaled supply %s debt %s collateral %t", user, r.Symbol, u.ScaledATokenBalance, u.ScaledVariableDebt, u.UsageAsCollateralEnabledOnUser)
			}
		}
		s.Require().Positive(positions, "%s has an account position but no reserve balance", user)
		s.T().Logf("%s eMode %d, %d reserves with balance, %d index/id collateral mismatches", user, got.EModeCategory, positions, idMismatches)
	}
}

func (s *UiPoolDataProviderSuite) Test09ZeroUserPanicsOutOfBounds() {
	if s.legacy != nil {
		s.T().Skipf("pre-V3.8 UI provider: %v", s.legacy)
	}
	got, err := s.ui.GetUserReservesData(s.T().Context(), s.opts, NewUiUserReservesRequest(s.contract, s.provider, types.ZeroAddress()))
	s.Require().Nil(got)
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(ok && rpcErr.Reverted(), "zero user should revert, got %v", err)
	s.Require().ErrorContains(err, "panic code 0x32")
	s.T().Logf("zero user: %v", err)
}

func (s *UiPoolDataProviderSuite) Test10StrangerHasOnlyEmptyReserves() {
	if s.legacy != nil {
		s.T().Skipf("pre-V3.8 UI provider: %v", s.legacy)
	}
	stranger := types.MustNewAddressFromHex("0x00000000000000000000000000000000000Dead1")
	got, err := s.ui.GetUserReservesData(s.T().Context(), s.opts, NewUiUserReservesRequest(s.contract, s.provider, stranger))
	s.Require().NoError(err)
	s.Require().Len(got.Reserves, len(s.assets))
	s.Require().Zero(got.EModeCategory)
	for i := range got.Reserves {
		u := &got.Reserves[i]
		s.Require().True(u.UnderlyingAsset.Equal(&s.assets[i]))
		s.Require().Zero(u.ScaledATokenBalance.Sign(), u.UnderlyingAsset.String())
		s.Require().Zero(u.ScaledVariableDebt.Sign(), u.UnderlyingAsset.String())
		s.Require().False(u.UsageAsCollateralEnabledOnUser, u.UnderlyingAsset.String())
	}
	s.T().Logf("stranger %s: %d empty reserves", stranger, len(got.Reserves))
}

func (s *UiPoolDataProviderSuite) Test11NonProviderAddressReverts() {
	ctx := s.T().Context()
	stranger := types.MustNewAddressFromHex("0x00000000000000000000000000000000000Dead1")
	for name, call := range map[string]func() error{
		"getReservesList": func() error {
			_, err := s.ui.GetReservesList(ctx, s.opts, NewUiMarketRequest(s.contract, stranger))
			return err
		},
		"getReservesData": func() error {
			_, err := s.ui.GetReservesData(ctx, s.opts, NewUiMarketRequest(s.contract, stranger))
			return err
		},
		"getUserReservesData": func() error {
			_, err := s.ui.GetUserReservesData(ctx, s.opts, NewUiUserReservesRequest(s.contract, stranger, stranger))
			return err
		},
	} {
		err := call()
		rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
		s.Require().True(ok && rpcErr.Reverted(), "%s with a non-provider should revert, got %v", name, err)
		s.T().Logf("%s with %s: %v", name, stranger, err)
	}
}

func (s *UiPoolDataProviderSuite) Test12LegacyLayoutFailsCleanly() {
	if s.legacy == nil {
		s.T().Skip("UI provider uses the V3.8 layout")
	}
	ctx := s.T().Context()
	s.Require().Nil(s.reserves)
	s.Require().ErrorContains(s.legacy, "aavev3: uiGetReservesData: aavev3: decodeUiGetReservesData: reply of ")
	got, err := s.ui.GetUserReservesData(ctx, s.opts, NewUiUserReservesRequest(s.contract, s.provider, s.pool))
	s.Require().Nil(got)
	s.Require().ErrorContains(err, "aavev3: uiGetUserReservesData: aavev3: decodeUiGetUserReservesData: reply of ")
	s.Require().ErrorContains(err, "V3.8")
	s.T().Logf("legacy reserves: %v | legacy user reserves: %v", s.legacy, err)
}

func (s *UiPoolDataProviderSuite) Test13PositionsByReserveIDMatchAccountData() {
	if s.legacy != nil {
		s.T().Skipf("pre-V3.8 UI provider: %v", s.legacy)
	}
	ctx := s.T().Context()
	candidates := map[string]*types.Address{}
	windows := 0
	for offset := uint64(0); windows < 200 && offset+10 <= s.head && len(candidates) < 60; offset = offset*9/8 + 10 {
		windows++
		to := s.head - offset
		var logs []core.Log
		filter := rpc.NewLogFilter().WithFromBlock(encoding.Hex.EncodeUint64(to - 9)).WithToBlock(encoding.Hex.EncodeUint64(to)).WithAddresses(s.pool)
		if err := s.client.Call(ctx, rpc.ETHGetLogs("1", filter, &logs)); err != nil {
			s.T().Logf("no older logs below block %d: %v", to, err)
			break
		}
		supplies, err := ExtractSupplies(logs)
		s.Require().NoError(err)
		for _, e := range supplies {
			candidates[e.OnBehalfOf.String()] = e.OnBehalfOf
		}
		borrows, err := ExtractBorrows(logs)
		s.Require().NoError(err)
		for _, e := range borrows {
			candidates[e.OnBehalfOf.String()] = e.OnBehalfOf
		}
	}

	var block core.Block
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBlockByNumber("1", encoding.Hex.EncodeUint64(s.head), false, &block)))
	revision, err := s.p.GetRevision(ctx, s.opts, NewGetRevisionRequest(s.pool))
	s.Require().NoError(err)
	modes, err := s.ui.GetEModes(ctx, s.opts, NewUiMarketRequest(s.contract, s.provider))
	s.Require().NoError(err)
	listed := map[uint8]bool{}
	for i := range modes {
		listed[modes[i].ID] = true
	}

	reserves := make([]*ReserveDataLegacy, len(s.assets))
	prices := make([]*big.Int, len(s.assets))
	for i := range s.assets {
		reserves[i], err = s.p.GetReserveData(ctx, s.opts, NewGetReserveDataRequest(s.pool, &s.assets[i]))
		s.Require().NoError(err)
		prices[i], err = s.o.GetAssetPrice(ctx, s.opts, NewOracleAssetRequest(s.oracle, &s.assets[i]))
		s.Require().NoError(err)
		if uint16(i) != reserves[i].ID {
			s.T().Logf("%s list index %d has reserve id %d", &s.assets[i], i, reserves[i].ID)
		}
	}

	aToken := NewAToken(s.client)
	debtToken := NewVariableDebtToken(s.client)
	checked, borrowers, emodeUsers, unpriced := 0, 0, 0, 0
	for _, user := range candidates {
		if checked >= 8 {
			break
		}
		chain, err := s.p.GetUserAccountData(ctx, s.opts, NewGetUserAccountDataRequest(s.pool, user))
		s.Require().NoError(err, user.String())
		if chain.TotalCollateralBase.Sign() == 0 && chain.TotalDebtBase.Sign() == 0 {
			continue
		}
		checked++
		userCfg, err := s.p.GetUserConfiguration(ctx, s.opts, NewGetUserConfigurationRequest(s.pool, user))
		s.Require().NoError(err)
		mode, err := s.p.GetUserEMode(ctx, s.opts, NewGetUserEModeRequest(s.pool, user))
		s.Require().NoError(err)

		var emode *CollateralConfig
		var collateralBitmap, ltvzeroBitmap *EModeBitmap
		isolated := false
		if mode.Sign() > 0 {
			emodeUsers++
			req := NewGetEModeCategoryRequest(s.pool, uint8(mode.Uint64()))
			emode, err = s.p.GetEModeCategoryCollateralConfig(ctx, s.opts, req)
			s.Require().NoError(err)
			s.Require().NotZero(emode.LiquidationThreshold, "%s eMode %d has no threshold", user, mode)
			collateralBitmap, err = s.p.GetEModeCategoryCollateralBitmap(ctx, s.opts, req)
			s.Require().NoError(err)
			if v, err := s.p.GetEModeCategoryLtvzeroBitmap(ctx, s.opts, req); err == nil {
				ltvzeroBitmap = v
			}
			if v, err := s.p.GetIsEModeCategoryIsolated(ctx, s.opts, req); err == nil {
				isolated = v
			}
			if !listed[uint8(mode.Uint64())] {
				s.T().Logf("%s eMode %d is missing from the UI list, read directly", user, mode)
			}
		}

		var positions []AccountPosition
		for i := range s.assets {
			r := reserves[i]
			borrowing, err := userCfg.IsBorrowing(r.ID)
			s.Require().NoError(err)
			collateral, err := userCfg.IsUsingAsCollateral(r.ID)
			s.Require().NoError(err)
			if !borrowing && !collateral {
				continue
			}
			sa, err := aToken.ScaledBalanceOf(ctx, s.opts, NewATokenUserRequest(r.ATokenAddress, user))
			s.Require().NoError(err)
			sv, err := debtToken.ScaledBalanceOf(ctx, s.opts, NewDebtTokenUserRequest(r.VariableDebtTokenAddress, user))
			s.Require().NoError(err)
			income, err := NormalizedIncome(r, block.Timestamp)
			s.Require().NoError(err)
			debt, err := NormalizedVariableDebt(revision, r, block.Timestamp)
			s.Require().NoError(err)
			pos := AccountPosition{
				Asset:                  &s.assets[i],
				Configuration:          NewReserveConfiguration(r.Configuration),
				Price:                  prices[i],
				Collateral:             collateral,
				Borrowing:              borrowing,
				ScaledBalance:          sa,
				NormalizedIncome:       income,
				ScaledVariableDebt:     sv,
				NormalizedVariableDebt: debt,
			}
			if emode != nil {
				inCollateral, err := collateralBitmap.IsReserveEnabled(r.ID)
				s.Require().NoError(err)
				ltvzero, err := ltvzeroBitmap.IsReserveEnabled(r.ID)
				s.Require().NoError(err)
				pos.EMode = &AccountEMode{LTV: emode.LTV, LiquidationThreshold: emode.LiquidationThreshold, Collateral: inCollateral, LTVZero: ltvzero, Isolated: isolated}
			}
			if borrowing {
				borrowers++
			}
			positions = append(positions, pos)
		}
		got, err := CalculateUserAccountData(revision, positions)
		s.Require().NoError(err, user.String())
		s.Require().Equal(fmt.Sprintf("%+v", *chain), fmt.Sprintf("%+v", *got), "%s eMode %d, %d positions", user, mode, len(positions))
		for j := range positions {
			if !positions[j].Borrowing || positions[j].ScaledVariableDebt.Sign() == 0 {
				continue
			}
			zeroed := slices.Clone(positions)
			zeroed[j].Price = big.NewInt(0)
			_, err := CalculateUserAccountData(revision, zeroed)
			s.Require().ErrorIs(err, core.ErrInvalidRequest, "%s position %d priced at zero", user, j)
			s.Require().ErrorContains(err, "is priced at zero")
			unpriced++
			break
		}
		s.T().Logf("%s eMode %d, %d positions: collateral %s debt %s hf %s", user, mode, len(positions), got.TotalCollateralBase, got.TotalDebtBase, got.HealthFactor)
	}
	if checked == 0 {
		s.T().Skipf("no user with a position in %d log windows (%d candidates)", windows, len(candidates))
	}
	s.T().Logf("revision %d: %d users match getUserAccountData exactly (%d borrow rows, %d in eMode); %d borrowers with a debt price zeroed are rejected", revision, checked, borrowers, emodeUsers, unpriced)
}
