package v3

import (
	"errors"
	"fmt"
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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ProtocolDataProviderSuite struct {
	suite.Suite

	RPCURL      string
	ProviderHex string

	client   rpc.Client
	ap       *PoolAddressesProvider
	p        *Pool
	dp       *ProtocolDataProvider
	erc      *erc20.ERC20
	scaled   *abi.Function
	provider *types.Address
	pool     *types.Address
	data     *types.Address
	head     uint64
	opts     *bind.CallOptions
	assets   []types.Address
	reserves map[string]*ReserveDataLegacy
}

func TestProtocolDataProviderSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Aave.V3.PoolAddressesProvider == "" {
		t.Skip("testenv: no Aave V3 PoolAddressesProvider configured for this network")
	}
	suite.Run(t, &ProtocolDataProviderSuite{
		RPCURL:      c.RPCURL,
		ProviderHex: c.Addresses.Protocol.Aave.V3.PoolAddressesProvider,
	})
}

func (s *ProtocolDataProviderSuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.ap = NewPoolAddressesProvider(s.client)
	s.p = NewPool(s.client)
	s.dp = NewProtocolDataProvider(s.client)
	s.erc = erc20.New(s.client)
	s.scaled = abi.NewFunction("scaledBalanceOf", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	s.provider = types.MustNewAddressFromHex(s.ProviderHex)

	var head string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHBlockNumber("1", &head)))
	n, err := strconv.ParseUint(head, 0, 64)
	s.Require().NoError(err)
	s.head = n
	s.opts = bind.NewCallOptions().WithBlock(head)

	s.pool, err = s.ap.GetPool(ctx, s.opts, NewAddressesProviderRequest(s.provider))
	s.Require().NoError(err)
	s.data, err = s.ap.GetPoolDataProvider(ctx, s.opts, NewAddressesProviderRequest(s.provider))
	s.Require().NoError(err)
	s.Require().False(s.data.IsZero())
	s.assets, err = s.p.GetReservesList(ctx, s.opts, NewGetReservesListRequest(s.pool))
	s.Require().NoError(err)
	s.Require().NotEmpty(s.assets)

	s.reserves = make(map[string]*ReserveDataLegacy, len(s.assets))
	for _, asset := range s.assets {
		reserve, err := s.p.GetReserveData(ctx, s.opts, NewGetReserveDataRequest(s.pool, asset.Copy()))
		s.Require().NoError(err, asset.String())
		s.reserves[asset.String()] = reserve
	}
	s.T().Logf("data provider %s, pool %s, %d reserves at block %d", s.data, s.pool, len(s.assets), s.head)
}

func (s *ProtocolDataProviderSuite) Test01PointsAtTheMarket() {
	ctx := s.T().Context()
	req := NewDataProviderRequest(s.data)

	provider, err := s.dp.GetAddressesProvider(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().True(provider.Equal(s.provider), "data provider reports provider %s", provider)

	pool, err := s.dp.GetPool(ctx, s.opts, req)
	if rpcErr, ok := errors.AsType[*rpc.ResponseError](err); ok && rpcErr.Reverted() {
		s.T().Logf("data provider has no POOL(): %v", err)
	} else {
		s.Require().NoError(err)
		s.Require().True(pool.Equal(s.pool), "data provider reports pool %s", pool)
	}

	decimals, err := s.dp.GetDebtCeilingDecimals(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().Equal("2", decimals.String())
}

func (s *ProtocolDataProviderSuite) Test02TokenListsFollowTheReservesList() {
	ctx := s.T().Context()
	req := NewDataProviderRequest(s.data)

	underlyings, err := s.dp.GetAllReservesTokens(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().Len(underlyings, len(s.assets))
	aTokens, err := s.dp.GetAllATokens(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().Len(aTokens, len(s.assets))

	for i, asset := range s.assets {
		s.Require().True(underlyings[i].TokenAddress.Equal(&asset), "index %d: %s, listed %s", i, underlyings[i].TokenAddress, asset)
		s.Require().NotEmpty(underlyings[i].Symbol, asset.String())
		aToken := s.reserves[asset.String()].ATokenAddress
		s.Require().True(aTokens[i].TokenAddress.Equal(aToken), "index %d: aToken %s, pool %s", i, aTokens[i].TokenAddress, aToken)
		s.Require().NotEmpty(aTokens[i].Symbol, asset.String())
		s.T().Logf("%-10s %-14s %s", underlyings[i].Symbol, aTokens[i].Symbol, asset)
	}
}

func (s *ProtocolDataProviderSuite) Test03ConfigurationMatchesThePoolBitmap() {
	ctx := s.T().Context()
	for _, asset := range s.assets {
		req := NewDataProviderAssetRequest(s.data, asset.Copy())
		reserve := s.reserves[asset.String()]
		raw := reserve.Configuration
		field := map[string]*big.Int{}
		for _, f := range []struct {
			name      string
			pos, size uint
		}{
			{"ltv", 0, 16}, {"threshold", 16, 16}, {"bonus", 32, 16}, {"decimals", 48, 8},
			{"active", 56, 1}, {"frozen", 57, 1}, {"borrowing", 58, 1}, {"stable", 59, 1}, {"paused", 60, 1}, {"flashloan", 63, 1},
			{"reserveFactor", 64, 16}, {"borrowCap", 80, 36}, {"supplyCap", 116, 36}, {"liquidationFee", 152, 16},
		} {
			mask := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), f.size), big.NewInt(1))
			field[f.name] = new(big.Int).And(new(big.Int).Rsh(raw, f.pos), mask)
		}
		s.Require().Zero(raw.Cmp(reserve.Configuration), "configuration word changed while reading fields")

		conf, err := s.dp.GetReserveConfigurationData(ctx, s.opts, req)
		s.Require().NoError(err, asset.String())
		s.Require().Zero(conf.LTV.Cmp(field["ltv"]), "%s ltv", asset)
		s.Require().Zero(conf.LiquidationThreshold.Cmp(field["threshold"]), "%s threshold", asset)
		s.Require().Zero(conf.LiquidationBonus.Cmp(field["bonus"]), "%s bonus", asset)
		s.Require().Zero(conf.Decimals.Cmp(field["decimals"]), "%s decimals", asset)
		s.Require().Zero(conf.ReserveFactor.Cmp(field["reserveFactor"]), "%s reserve factor", asset)
		s.Require().Equal(field["active"].Sign() == 1, conf.IsActive, "%s active", asset)
		s.Require().Equal(field["frozen"].Sign() == 1, conf.IsFrozen, "%s frozen", asset)
		s.Require().Equal(field["borrowing"].Sign() == 1, conf.BorrowingEnabled, "%s borrowing", asset)
		s.Require().Equal(field["threshold"].Sign() == 1, conf.UsageAsCollateralEnabled, "%s collateral", asset)
		s.Require().False(conf.StableBorrowRateEnabled && field["stable"].Sign() == 0, "%s stable borrowing without bit 59", asset)

		decimals, err := s.erc.Decimals(ctx, s.opts, erc20.NewDecimalsRequest(asset.Copy()))
		s.Require().NoError(err, asset.String())
		s.Require().Equal(uint64(decimals), conf.Decimals.Uint64(), "%s token decimals", asset)

		caps, err := s.dp.GetReserveCaps(ctx, s.opts, req)
		s.Require().NoError(err, asset.String())
		s.Require().Zero(caps.BorrowCap.Cmp(field["borrowCap"]), "%s borrow cap", asset)
		s.Require().Zero(caps.SupplyCap.Cmp(field["supplyCap"]), "%s supply cap", asset)

		paused, err := s.dp.GetPaused(ctx, s.opts, req)
		s.Require().NoError(err, asset.String())
		s.Require().Equal(field["paused"].Sign() == 1, paused, "%s paused", asset)
		flash, err := s.dp.GetFlashLoanEnabled(ctx, s.opts, req)
		s.Require().NoError(err, asset.String())
		s.Require().Equal(field["flashloan"].Sign() == 1, flash, "%s flash loan", asset)
		fee, err := s.dp.GetLiquidationProtocolFee(ctx, s.opts, req)
		s.Require().NoError(err, asset.String())
		s.Require().Zero(fee.Cmp(field["liquidationFee"]), "%s liquidation fee", asset)

		s.T().Logf("%s ltv %s lt %s bonus %s rf %s caps %s/%s active %t frozen %t paused %t", asset, conf.LTV, conf.LiquidationThreshold, conf.LiquidationBonus, conf.ReserveFactor, caps.BorrowCap, caps.SupplyCap, conf.IsActive, conf.IsFrozen, paused)
	}
}

func (s *ProtocolDataProviderSuite) Test04ReserveDataMatchesThePoolAndTokens() {
	ctx := s.T().Context()
	for _, asset := range s.assets {
		req := NewDataProviderAssetRequest(s.data, asset.Copy())
		reserve := s.reserves[asset.String()]

		data, err := s.dp.GetReserveData(ctx, s.opts, req)
		s.Require().NoError(err, asset.String())
		s.Require().Zero(data.LiquidityIndex.Cmp(reserve.LiquidityIndex), "%s liquidity index", asset)
		s.Require().Zero(data.VariableBorrowIndex.Cmp(reserve.VariableBorrowIndex), "%s borrow index", asset)
		s.Require().Zero(data.LiquidityRate.Cmp(reserve.CurrentLiquidityRate), "%s liquidity rate", asset)
		s.Require().Zero(data.VariableBorrowRate.Cmp(reserve.CurrentVariableBorrowRate), "%s borrow rate", asset)
		s.Require().Zero(data.AccruedToTreasuryScaled.Cmp(reserve.AccruedToTreasury), "%s accrued to treasury", asset)
		s.Require().Equal(reserve.LastUpdateTimestamp, data.LastUpdateTimestamp, "%s last update", asset)

		aSupply, err := s.erc.TotalSupply(ctx, s.opts, erc20.NewTotalSupplyRequest(reserve.ATokenAddress))
		s.Require().NoError(err, asset.String())
		s.Require().Zero(data.TotalAToken.Cmp(aSupply), "%s aToken supply", asset)
		dSupply, err := s.erc.TotalSupply(ctx, s.opts, erc20.NewTotalSupplyRequest(reserve.VariableDebtTokenAddress))
		s.Require().NoError(err, asset.String())
		s.Require().Zero(data.TotalVariableDebt.Cmp(dSupply), "%s variable debt supply", asset)

		total, err := s.dp.GetATokenTotalSupply(ctx, s.opts, req)
		s.Require().NoError(err, asset.String())
		s.Require().Zero(total.Cmp(aSupply), "%s getATokenTotalSupply", asset)
		stableSupply := new(big.Int)
		if !reserve.StableDebtTokenAddress.IsZero() {
			stableSupply, err = s.erc.TotalSupply(ctx, s.opts, erc20.NewTotalSupplyRequest(reserve.StableDebtTokenAddress))
			s.Require().NoError(err, asset.String())
		}
		debt, err := s.dp.GetTotalDebt(ctx, s.opts, req)
		s.Require().NoError(err, asset.String())
		s.Require().True(debt.Cmp(dSupply) == 0 || debt.Cmp(new(big.Int).Add(dSupply, stableSupply)) == 0, "%s getTotalDebt %s, variable %s, stable %s", asset, debt, dSupply, stableSupply)
		s.Require().True(data.TotalStableDebt.Sign() == 0 || data.TotalStableDebt.Cmp(stableSupply) == 0, "%s totalStableDebt %s, stable supply %s", asset, data.TotalStableDebt, stableSupply)

		tokens, err := s.dp.GetReserveTokensAddresses(ctx, s.opts, req)
		s.Require().NoError(err, asset.String())
		s.Require().True(tokens.ATokenAddress.Equal(reserve.ATokenAddress), "%s aToken", asset)
		s.Require().True(tokens.VariableDebtTokenAddress.Equal(reserve.VariableDebtTokenAddress), "%s debt token", asset)
		s.Require().True(tokens.StableDebtTokenAddress.IsZero() || tokens.StableDebtTokenAddress.Equal(reserve.StableDebtTokenAddress), "%s stable debt token %s, pool %s", asset, tokens.StableDebtTokenAddress, reserve.StableDebtTokenAddress)

		strategy, err := s.dp.GetInterestRateStrategyAddress(ctx, s.opts, req)
		s.Require().NoError(err, asset.String())
		s.Require().True(strategy.Equal(reserve.InterestRateStrategyAddress), "%s strategy %s, pool %s", asset, strategy, reserve.InterestRateStrategyAddress)

		s.T().Logf("%s aToken supply %s variable debt %s liquidity rate %s", asset, aSupply, dSupply, data.LiquidityRate)
	}
}

func (s *ProtocolDataProviderSuite) Test05LegacyAndVirtualGettersAnswer() {
	ctx := s.T().Context()
	for _, asset := range s.assets {
		req := NewDataProviderAssetRequest(s.data, asset.Copy())
		siloed, err := s.dp.GetSiloedBorrowing(ctx, s.opts, req)
		s.Require().NoError(err, asset.String())
		ceiling, err := s.dp.GetDebtCeiling(ctx, s.opts, req)
		s.Require().NoError(err, asset.String())
		unbacked, err := s.dp.GetUnbackedMintCap(ctx, s.opts, req)
		s.Require().NoError(err, asset.String())
		virtual, virtualErr := s.dp.GetIsVirtualAccActive(ctx, s.opts, req)
		balance, balanceErr := s.dp.GetVirtualUnderlyingBalance(ctx, s.opts, req)
		deficit, deficitErr := s.dp.GetReserveDeficit(ctx, s.opts, req)
		s.T().Logf("%s siloed %t ceiling %s unbackedCap %s | virtual %t %v | balance %v %v | deficit %v %v", asset, siloed, ceiling, unbacked, virtual, virtualErr, balance, balanceErr, deficit, deficitErr)
		for name, err := range map[string]error{"getIsVirtualAccActive": virtualErr, "getVirtualUnderlyingBalance": balanceErr, "getReserveDeficit": deficitErr} {
			if err == nil {
				continue
			}
			rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
			s.Require().True(ok && rpcErr.Reverted(), "%s %s failed without a revert: %v", asset, name, err)
		}
	}
}

func (s *ProtocolDataProviderSuite) Test06UserReserveDataMatchesTokenBalances() {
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
	users := map[string]*types.Address{}
	for key, user := range candidates {
		if len(users) >= 8 {
			break
		}
		account, err := s.p.GetUserAccountData(ctx, s.opts, NewGetUserAccountDataRequest(s.pool, user))
		s.Require().NoError(err, user.String())
		if account.TotalCollateralBase.Sign() > 0 || account.TotalDebtBase.Sign() > 0 {
			users[key] = user
		}
	}
	if len(users) == 0 {
		s.T().Skipf("no user with a position in %d log windows (%d candidates)", windows, len(candidates))
	}
	stranger := types.MustNewAddressFromHex("0x00000000000000000000000000000000000Dead1")
	users[stranger.String()] = stranger
	s.T().Logf("checking %d users with positions from %d log windows (%d candidates) and one stranger", len(users)-1, windows, len(candidates))

	checked := 0
	for _, user := range users {
		for _, asset := range s.assets {
			reserve := s.reserves[asset.String()]
			got, err := s.dp.GetUserReserveData(ctx, s.opts, NewGetUserReserveDataRequest(s.data, asset.Copy(), user))
			s.Require().NoError(err, "%s %s", user, asset)

			aBalance, err := s.erc.BalanceOf(ctx, s.opts, erc20.NewBalanceOfRequest(reserve.ATokenAddress, user))
			s.Require().NoError(err)
			dBalance, err := s.erc.BalanceOf(ctx, s.opts, erc20.NewBalanceOfRequest(reserve.VariableDebtTokenAddress, user))
			s.Require().NoError(err)
			calldata, err := s.scaled.EncodeCall(user)
			s.Require().NoError(err)
			raw, err := bind.Call(ctx, s.client, s.opts, reserve.VariableDebtTokenAddress, calldata)
			s.Require().NoError(err)
			scaled, err := s.scaled.DecodeSingleReturn[*big.Int](raw)
			s.Require().NoError(err)

			s.Require().Zero(got.CurrentATokenBalance.Cmp(aBalance), "%s %s aToken balance", user, asset)
			s.Require().Zero(got.CurrentVariableDebt.Cmp(dBalance), "%s %s variable debt", user, asset)
			s.Require().Zero(got.ScaledVariableDebt.Cmp(scaled), "%s %s scaled debt", user, asset)
			s.Require().Zero(got.LiquidityRate.Cmp(reserve.CurrentLiquidityRate), "%s %s liquidity rate", user, asset)
			if aBalance.Sign() > 0 || dBalance.Sign() > 0 {
				checked++
				s.T().Logf("%s %s supply %s debt %s collateral %t", user, asset, aBalance, dBalance, got.UsageAsCollateralEnabled)
			}
		}
	}
	s.T().Logf("%d non-empty positions matched", checked)
}

func (s *ProtocolDataProviderSuite) Test07UnlistedAssetAndWrongContract() {
	ctx := s.T().Context()
	unlisted := types.MustNewAddressFromHex("0x00000000000000000000000000000000000Dead1")

	_, err := s.dp.GetReserveData(ctx, s.opts, NewDataProviderAssetRequest(s.data, unlisted))
	s.Require().Error(err)
	s.T().Logf("unlisted getReserveData: %v", err)

	conf, err := s.dp.GetReserveConfigurationData(ctx, s.opts, NewDataProviderAssetRequest(s.data, unlisted))
	s.T().Logf("unlisted getReserveConfigurationData: %v %v", fmt.Sprint(conf), err)
	if err == nil {
		s.Require().False(conf.IsActive)
		s.Require().Zero(conf.Decimals.Sign())
	}

	for name, target := range map[string]*types.Address{"pool": s.pool, "codeless": unlisted} {
		tokens, err := s.dp.GetAllReservesTokens(ctx, s.opts, NewDataProviderRequest(target))
		s.Require().Error(err, "%s answered getAllReservesTokens with %d entries", name, len(tokens))
		s.Require().Nil(tokens)
		data, err := s.dp.GetUserReserveData(ctx, s.opts, NewGetUserReserveDataRequest(target, s.assets[0].Copy(), unlisted))
		s.Require().Error(err, "%s answered getUserReserveData", name)
		s.Require().Nil(data)
	}
}
