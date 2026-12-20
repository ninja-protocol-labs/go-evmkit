package v3

import (
	"errors"
	"math/big"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type OracleSuite struct {
	suite.Suite

	RPCURL      string
	ProviderHex string

	client   rpc.Client
	ap       *PoolAddressesProvider
	p        *Pool
	dp       *ProtocolDataProvider
	o        *Oracle
	provider *types.Address
	pool     *types.Address
	data     *types.Address
	oracle   *types.Address
	head     uint64
	opts     *bind.CallOptions
	assets   []types.Address
	prices   map[string]*big.Int
}

func TestOracleSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Aave.V3.PoolAddressesProvider == "" {
		t.Skip("testenv: no Aave V3 PoolAddressesProvider configured for this network")
	}
	suite.Run(t, &OracleSuite{
		RPCURL:      c.RPCURL,
		ProviderHex: c.Addresses.Protocol.Aave.V3.PoolAddressesProvider,
	})
}

func (s *OracleSuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.ap = NewPoolAddressesProvider(s.client)
	s.p = NewPool(s.client)
	s.dp = NewProtocolDataProvider(s.client)
	s.o = NewOracle(s.client)
	s.provider = types.MustNewAddressFromHex(s.ProviderHex)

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
	s.Require().False(s.oracle.IsZero())
	s.assets, err = s.p.GetReservesList(ctx, s.opts, NewGetReservesListRequest(s.pool))
	s.Require().NoError(err)
	s.Require().NotEmpty(s.assets)

	s.prices = make(map[string]*big.Int, len(s.assets))
	for _, asset := range s.assets {
		price, err := s.o.GetAssetPrice(ctx, s.opts, NewOracleAssetRequest(s.oracle, asset.Copy()))
		s.Require().NoError(err, asset.String())
		s.prices[asset.String()] = price
	}
	s.T().Logf("oracle %s, %d reserves at block %d", s.oracle, len(s.assets), s.head)
}

func (s *OracleSuite) Test01BaseCurrencyAndProvider() {
	ctx := s.T().Context()
	req := NewOracleRequest(s.oracle)

	provider, err := s.o.GetAddressesProvider(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().True(provider.Equal(s.provider), "oracle reports provider %s", provider)

	base, err := s.o.GetBaseCurrency(ctx, s.opts, req)
	s.Require().NoError(err)
	unit, err := s.o.GetBaseCurrencyUnit(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().Positive(unit.Sign())
	power := new(big.Int).Set(unit)
	for power.Cmp(big.NewInt(1)) > 0 {
		quotient, remainder := new(big.Int).QuoRem(power, big.NewInt(10), new(big.Int))
		s.Require().Zero(remainder.Sign(), "unit %s is not a power of ten", unit)
		power = quotient
	}
	if base.IsZero() {
		s.Require().Equal("100000000", unit.String(), "USD base currency unit")
	}

	basePrice, err := s.o.GetAssetPrice(ctx, s.opts, NewOracleAssetRequest(s.oracle, base))
	s.Require().NoError(err)
	s.Require().Zero(basePrice.Cmp(unit), "price of the base currency %s is %s, unit %s", base, basePrice, unit)

	fallback, err := s.o.GetFallbackOracle(ctx, s.opts, req)
	s.Require().NoError(err)
	s.T().Logf("base currency %s unit %s fallback %s", base, unit, fallback)
}

func (s *OracleSuite) Test02BatchPricesMatchSinglePrices() {
	ctx := s.T().Context()

	prices, err := s.o.GetAssetsPrices(ctx, s.opts, NewGetAssetsPricesRequest(s.oracle, s.assets))
	s.Require().NoError(err)
	s.Require().Len(prices, len(s.assets))
	for i, asset := range s.assets {
		s.Require().Positive(prices[i].Sign(), "%s has no price", asset)
		s.Require().Zero(prices[i].Cmp(s.prices[asset.String()]), "%s batch %s, single %s", asset, prices[i], s.prices[asset.String()])
	}

	none, err := s.o.GetAssetsPrices(ctx, s.opts, NewGetAssetsPricesRequest(s.oracle, nil))
	s.Require().NoError(err)
	s.Require().Empty(none)

	if s.head > 1_000 {
		past := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(s.head - 1_000))
		pastAssets, err := s.p.GetReservesList(ctx, past, NewGetReservesListRequest(s.pool))
		s.Require().NoError(err)
		pastPrices, err := s.o.GetAssetsPrices(ctx, past, NewGetAssetsPricesRequest(s.oracle, pastAssets))
		s.Require().NoError(err)
		for i, asset := range pastAssets {
			single, err := s.o.GetAssetPrice(ctx, past, NewOracleAssetRequest(s.oracle, asset.Copy()))
			s.Require().NoError(err, asset.String())
			s.Require().Zero(pastPrices[i].Cmp(single), "%s at block %d: batch %s, single %s", asset, s.head-1_000, pastPrices[i], single)
		}
	}

	first := s.assets[0]
	twice, err := s.o.GetAssetsPrices(ctx, s.opts, NewGetAssetsPricesRequest(s.oracle, []types.Address{*first.Copy(), *s.assets[len(s.assets)-1].Copy(), *first.Copy()}))
	s.Require().NoError(err)
	s.Require().Zero(twice[0].Cmp(s.prices[first.String()]))
	s.Require().Zero(twice[1].Cmp(s.prices[s.assets[len(s.assets)-1].String()]))
	s.Require().Zero(twice[2].Cmp(s.prices[first.String()]))
}

func (s *OracleSuite) Test03SourcesAnswerTheOraclePrice() {
	ctx := s.T().Context()
	latestAnswer := abi.NewFunction("latestAnswer", nil, abi.NewTypes(abi.Int256))
	decimalsFn := abi.NewFunction("decimals", nil, abi.NewTypes(abi.Uint8))
	unit, err := s.o.GetBaseCurrencyUnit(ctx, s.opts, NewOracleRequest(s.oracle))
	s.Require().NoError(err)
	unitDigits := len(unit.String()) - 1
	fallback, err := s.o.GetFallbackOracle(ctx, s.opts, NewOracleRequest(s.oracle))
	s.Require().NoError(err)

	matched := 0
	for _, asset := range s.assets {
		source, err := s.o.GetSourceOfAsset(ctx, s.opts, NewOracleAssetRequest(s.oracle, asset.Copy()))
		s.Require().NoError(err, asset.String())
		price := s.prices[asset.String()]
		if source.IsZero() {
			s.Require().False(fallback.IsZero(), "%s has no source and the oracle has no fallback", asset)
			s.T().Logf("%s priced by the fallback oracle: %s", asset, price)
			continue
		}

		raw, err := bind.Call(ctx, s.client, s.opts, source, latestAnswer.SelectorBytes())
		s.Require().NoError(err, "%s source %s latestAnswer", asset, source)
		answer, err := latestAnswer.DecodeSingleReturn[*big.Int](raw)
		s.Require().NoError(err, asset.String())
		if answer.Sign() > 0 {
			s.Require().Zero(answer.Cmp(price), "%s source %s answers %s, oracle %s", asset, source, answer, price)
			matched++
			raw, err := bind.Call(ctx, s.client, s.opts, source, decimalsFn.SelectorBytes())
			var rpcErr *rpc.ResponseError
			if errors.As(err, &rpcErr) && rpcErr.Reverted() {
				s.T().Logf("%s source %s has no decimals()", asset, source)
			} else {
				s.Require().NoError(err, "%s source %s decimals", asset, source)
				digits, err := decimalsFn.DecodeSingleReturn[uint8](raw)
				s.Require().NoError(err, asset.String())
				s.Require().Equal(unitDigits, int(digits), "%s source %s has %d decimals, base unit %s", asset, source, digits, unit)
			}
		} else {
			s.Require().False(fallback.IsZero(), "%s source answers %s and the oracle has no fallback", asset, answer)
		}
		s.T().Logf("%s source %s price %s", asset, source, price)
	}
	s.T().Logf("%d of %d sources answer the oracle price", matched, len(s.assets))
}

func (s *OracleSuite) Test04AccountDataMatchesOraclePricedPositions() {
	ctx := s.T().Context()
	unit, err := s.o.GetBaseCurrencyUnit(ctx, s.opts, NewOracleRequest(s.oracle))
	s.Require().NoError(err)
	getUserEMode := abi.NewFunction("getUserEMode", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	maxUint := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	wad := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
	bps := big.NewInt(10_000)

	configs := make(map[string]*ReserveConfigurationData, len(s.assets))
	marketDebt := new(big.Int)
	for _, asset := range s.assets {
		conf, err := s.dp.GetReserveConfigurationData(ctx, s.opts, NewDataProviderAssetRequest(s.data, asset.Copy()))
		s.Require().NoError(err, asset.String())
		configs[asset.String()] = conf
		debt, err := s.dp.GetTotalDebt(ctx, s.opts, NewDataProviderAssetRequest(s.data, asset.Copy()))
		s.Require().NoError(err, asset.String())
		marketDebt.Add(marketDebt, debt)
	}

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
		enabled, err := ExtractReserveUsedAsCollateralEnabled(logs)
		s.Require().NoError(err)
		for _, e := range enabled {
			candidates[e.User.String()] = e.User
		}
	}

	checked, borrowers, emode := 0, 0, 0
	slack := big.NewInt(int64(len(s.assets)))
	for _, user := range candidates {
		if checked >= 12 {
			break
		}
		account, err := s.p.GetUserAccountData(ctx, s.opts, NewGetUserAccountDataRequest(s.pool, user))
		s.Require().NoError(err, user.String())
		if account.TotalCollateralBase.Sign() == 0 && account.TotalDebtBase.Sign() == 0 {
			s.Require().Zero(account.CurrentLiquidationThreshold.Sign(), user.String())
			s.Require().Zero(account.LTV.Sign(), user.String())
			s.Require().Zero(account.HealthFactor.Cmp(maxUint), user.String())
			continue
		}
		checked++

		collateral, flagged, debt := new(big.Int), new(big.Int), new(big.Int)
		weightedLT, weightedLTV := new(big.Int), new(big.Int)
		for _, asset := range s.assets {
			got, err := s.dp.GetUserReserveData(ctx, s.opts, NewGetUserReserveDataRequest(s.data, asset.Copy(), user))
			s.Require().NoError(err, "%s %s", user, asset)
			conf := configs[asset.String()]
			price := s.prices[asset.String()]
			scale := new(big.Int).Exp(big.NewInt(10), conf.Decimals, nil)
			if got.UsageAsCollateralEnabled {
				flagged.Add(flagged, new(big.Int).Quo(new(big.Int).Mul(got.CurrentATokenBalance, price), scale))
			}
			if got.UsageAsCollateralEnabled && conf.LiquidationThreshold.Sign() > 0 {
				value := new(big.Int).Quo(new(big.Int).Mul(got.CurrentATokenBalance, price), scale)
				collateral.Add(collateral, value)
				weightedLT.Add(weightedLT, new(big.Int).Mul(value, conf.LiquidationThreshold))
				weightedLTV.Add(weightedLTV, new(big.Int).Mul(value, conf.LTV))
			}
			owed := new(big.Int).Add(got.CurrentVariableDebt, got.CurrentStableDebt)
			debt.Add(debt, new(big.Int).Quo(new(big.Int).Mul(owed, price), scale))
		}

		if new(big.Int).Abs(new(big.Int).Sub(account.TotalCollateralBase, collateral)).Cmp(slack) > 0 {
			s.Require().LessOrEqual(new(big.Int).Abs(new(big.Int).Sub(account.TotalCollateralBase, flagged)).Cmp(slack), 0, "%s collateral %s (or %s counting zero-threshold reserves), pool %s", user, collateral, flagged, account.TotalCollateralBase)
			s.T().Logf("%s collateral includes zero-threshold reserves: %s, pool %s", user, flagged, account.TotalCollateralBase)
			collateral = flagged
		}
		s.Require().LessOrEqual(new(big.Int).Abs(new(big.Int).Sub(account.TotalDebtBase, debt)).Cmp(slack), 0, "%s debt %s, pool %s", user, debt, account.TotalDebtBase)

		floor := new(big.Int).Quo(new(big.Int).Mul(account.TotalCollateralBase, account.LTV), bps)
		halfUp := new(big.Int).Quo(new(big.Int).Add(new(big.Int).Mul(account.TotalCollateralBase, account.LTV), big.NewInt(5_000)), bps)
		available := []*big.Int{new(big.Int), new(big.Int)}
		if floor.Cmp(account.TotalDebtBase) > 0 {
			available[0].Sub(floor, account.TotalDebtBase)
		}
		if halfUp.Cmp(account.TotalDebtBase) > 0 {
			available[1].Sub(halfUp, account.TotalDebtBase)
		}
		s.Require().True(account.AvailableBorrowsBase.Cmp(available[0]) == 0 || account.AvailableBorrowsBase.Cmp(available[1]) == 0, "%s available borrows %s, want %s or %s", user, account.AvailableBorrowsBase, available[0], available[1])

		if account.TotalDebtBase.Sign() == 0 {
			s.Require().Zero(account.HealthFactor.Cmp(maxUint), "%s has no debt and health factor %s", user, account.HealthFactor)
		} else {
			borrowers++
			s.Require().Negative(account.HealthFactor.Cmp(maxUint), user.String())
		}

		calldata, err := getUserEMode.EncodeCall(user)
		s.Require().NoError(err)
		raw, err := bind.Call(ctx, s.client, s.opts, s.pool, calldata)
		s.Require().NoError(err)
		category, err := getUserEMode.DecodeSingleReturn[*big.Int](raw)
		s.Require().NoError(err)
		if category.Sign() != 0 {
			emode++
			s.T().Logf("%s e-mode %s collateral %s debt %s hf %s", user, category, account.TotalCollateralBase, account.TotalDebtBase, account.HealthFactor)
			continue
		}

		avgLT, avgLTV := new(big.Int), new(big.Int)
		if collateral.Sign() > 0 {
			avgLT.Quo(weightedLT, collateral)
			avgLTV.Quo(weightedLTV, collateral)
		}
		s.Require().LessOrEqual(new(big.Int).Abs(new(big.Int).Sub(account.CurrentLiquidationThreshold, avgLT)).Int64(), int64(1), "%s liquidation threshold %s, recomputed %s", user, account.CurrentLiquidationThreshold, avgLT)
		s.Require().LessOrEqual(new(big.Int).Abs(new(big.Int).Sub(account.LTV, avgLTV)).Int64(), int64(1), "%s ltv %s, recomputed %s", user, account.LTV, avgLTV)
		if account.TotalDebtBase.Cmp(new(big.Int).Quo(unit, big.NewInt(100))) >= 0 {
			hf := new(big.Int).Quo(new(big.Int).Quo(new(big.Int).Mul(weightedLT, wad), debt), bps)
			gap := new(big.Int).Abs(new(big.Int).Sub(account.HealthFactor, hf))
			s.Require().LessOrEqual(new(big.Int).Mul(gap, big.NewInt(5_000)).Cmp(hf), 0, "%s health factor %s, recomputed %s", user, account.HealthFactor, hf)
		}
		s.T().Logf("%s collateral %s (pool %s) debt %s (pool %s) lt %s ltv %s hf %s", user, collateral, account.TotalCollateralBase, debt, account.TotalDebtBase, account.CurrentLiquidationThreshold, account.LTV, account.HealthFactor)
	}

	s.T().Logf("%d log windows, %d candidates, %d users with positions (%d borrowing, %d in e-mode), market debt %s, base unit %s", windows, len(candidates), checked, borrowers, emode, marketDebt, unit)
	if checked == 0 {
		s.T().Skipf("no user with a position in %d log windows (%d candidates)", windows, len(candidates))
	}
	if borrowers == 0 && marketDebt.Sign() > 0 {
		s.T().Logf("the market has debt but no sampled user borrows")
	}
}

func (s *OracleSuite) Test05WrongContractsFail() {
	ctx := s.T().Context()
	codeless := types.MustNewAddressFromHex("0x00000000000000000000000000000000000Dead1")

	for name, target := range map[string]*types.Address{"pool": s.pool, "codeless": codeless} {
		price, err := s.o.GetAssetPrice(ctx, s.opts, NewOracleAssetRequest(target, s.assets[0].Copy()))
		s.Require().Error(err, "%s answered getAssetPrice with %s", name, price)
		s.Require().Nil(price)
		prices, err := s.o.GetAssetsPrices(ctx, s.opts, NewGetAssetsPricesRequest(target, s.assets))
		s.Require().Error(err, "%s answered getAssetsPrices with %d prices", name, len(prices))
		s.Require().Nil(prices)
		unit, err := s.o.GetBaseCurrencyUnit(ctx, s.opts, NewOracleRequest(target))
		s.Require().Error(err, "%s answered BASE_CURRENCY_UNIT with %s", name, unit)
	}

	price, err := s.o.GetAssetPrice(ctx, s.opts, NewOracleAssetRequest(s.oracle, codeless))
	s.T().Logf("unlisted asset: price %v err %v", price, err)
}
