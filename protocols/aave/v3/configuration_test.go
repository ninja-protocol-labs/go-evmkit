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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ConfigurationSuite struct {
	suite.Suite

	RPCURL      string
	ProviderHex string

	client   rpc.Client
	ap       *PoolAddressesProvider
	p        *Pool
	dp       *ProtocolDataProvider
	erc      *erc20.ERC20
	provider *types.Address
	pool     *types.Address
	data     *types.Address
	head     uint64
	opts     *bind.CallOptions
	assets   []types.Address
	reserves map[string]*ReserveDataLegacy
}

func TestConfigurationSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Aave.V3.PoolAddressesProvider == "" {
		t.Skip("testenv: no Aave V3 PoolAddressesProvider configured for this network")
	}
	suite.Run(t, &ConfigurationSuite{
		RPCURL:      c.RPCURL,
		ProviderHex: c.Addresses.Protocol.Aave.V3.PoolAddressesProvider,
	})
}

func (s *ConfigurationSuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.ap = NewPoolAddressesProvider(s.client)
	s.p = NewPool(s.client)
	s.dp = NewProtocolDataProvider(s.client)
	s.erc = erc20.New(s.client)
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
	s.assets, err = s.p.GetReservesList(ctx, s.opts, NewGetReservesListRequest(s.pool))
	s.Require().NoError(err)
	s.Require().NotEmpty(s.assets)
	s.reserves = make(map[string]*ReserveDataLegacy, len(s.assets))
	for _, asset := range s.assets {
		reserve, err := s.p.GetReserveData(ctx, s.opts, NewGetReserveDataRequest(s.pool, asset.Copy()))
		s.Require().NoError(err, asset.String())
		s.reserves[asset.String()] = reserve
	}
	s.T().Logf("pool %s, %d reserves at block %d", s.pool, len(s.assets), s.head)
}

func (s *ConfigurationSuite) Test01ConfigurationMatchesReserveData() {
	ctx := s.T().Context()
	for _, asset := range s.assets {
		conf, err := s.p.GetConfiguration(ctx, s.opts, NewGetConfigurationRequest(s.pool, asset.Copy()))
		s.Require().NoError(err, asset.String())
		s.Require().Zero(conf.Data.Cmp(s.reserves[asset.String()].Configuration), "%s getConfiguration %x, getReserveData %x", asset, conf.Data, s.reserves[asset.String()].Configuration)
		s.Require().Zero(new(big.Int).Rsh(conf.Data, 253).Sign(), "%s sets unused bits 253-255", asset)
		s.Require().NoError(conf.Validate(), asset.String())
		s.Require().NoError(NewReserveConfiguration(s.reserves[asset.String()].Configuration).Validate(), asset.String())
	}

	s.T().Logf("Pool %s Test01ConfigurationMatchesReserveData Result", s.pool)
	s.T().Logf("\t%d reserves: getConfiguration equals getReserveData, bits 253-255 clear, Validate passes", len(s.assets))
}

func (s *ConfigurationSuite) Test02FieldsMatchTheDataProviderAndToken() {
	ctx := s.T().Context()
	for _, asset := range s.assets {
		conf, err := s.p.GetConfiguration(ctx, s.opts, NewGetConfigurationRequest(s.pool, asset.Copy()))
		s.Require().NoError(err, asset.String())
		req := NewDataProviderAssetRequest(s.data, asset.Copy())

		dp, err := s.dp.GetReserveConfigurationData(ctx, s.opts, req)
		s.Require().NoError(err, asset.String())
		s.Require().Zero(conf.Decimals().Cmp(dp.Decimals), "%s decimals", asset)
		s.Require().Zero(conf.LTV().Cmp(dp.LTV), "%s ltv", asset)
		s.Require().Zero(conf.LiquidationThreshold().Cmp(dp.LiquidationThreshold), "%s liquidation threshold", asset)
		s.Require().Zero(conf.LiquidationBonus().Cmp(dp.LiquidationBonus), "%s liquidation bonus", asset)
		s.Require().Zero(conf.ReserveFactor().Cmp(dp.ReserveFactor), "%s reserve factor", asset)
		s.Require().Equal(conf.IsBorrowingEnabled(), dp.BorrowingEnabled, "%s borrowing", asset)
		s.Require().Equal(conf.IsActive(), dp.IsActive, "%s active", asset)
		s.Require().Equal(conf.IsFrozen(), dp.IsFrozen, "%s frozen", asset)
		s.Require().True(!dp.StableBorrowRateEnabled || conf.IsStableRateBorrowingEnabled(), "%s stable borrowing", asset)

		caps, err := s.dp.GetReserveCaps(ctx, s.opts, req)
		s.Require().NoError(err, asset.String())
		s.Require().Zero(conf.BorrowCap().Cmp(caps.BorrowCap), "%s borrow cap", asset)
		s.Require().Zero(conf.SupplyCap().Cmp(caps.SupplyCap), "%s supply cap", asset)
		paused, err := s.dp.GetPaused(ctx, s.opts, req)
		s.Require().NoError(err, asset.String())
		s.Require().Equal(conf.IsPaused(), paused, "%s paused", asset)
		flash, err := s.dp.GetFlashLoanEnabled(ctx, s.opts, req)
		s.Require().NoError(err, asset.String())
		s.Require().Equal(conf.IsFlashLoanEnabled(), flash, "%s flash loan", asset)
		fee, err := s.dp.GetLiquidationProtocolFee(ctx, s.opts, req)
		s.Require().NoError(err, asset.String())
		s.Require().Zero(conf.LiquidationProtocolFee().Cmp(fee), "%s liquidation protocol fee", asset)

		decimals, err := s.erc.Decimals(ctx, s.opts, erc20.NewDecimalsRequest(asset.Copy()))
		s.Require().NoError(err, asset.String())
		s.Require().Equal(uint64(decimals), conf.Decimals().Uint64(), "%s token decimals", asset)
		if conf.IsActive() && conf.LiquidationThreshold().Sign() > 0 {
			s.Require().GreaterOrEqual(conf.LiquidationThreshold().Cmp(conf.LTV()), 0, "%s threshold below ltv", asset)
			s.Require().Positive(conf.LiquidationBonus().Cmp(big.NewInt(10_000)), "%s bonus %s is not above 100%%", asset, conf.LiquidationBonus())
		}

		s.T().Logf("%s id %d ltv %s lt %s bonus %s rf %s caps %s/%s fee %s active %t frozen %t paused %t borrow %t flash %t | legacy stable %t isolation %t siloed %t emode %s unbacked %s ceiling %s virtual %t",
			asset, s.reserves[asset.String()].ID, conf.LTV(), conf.LiquidationThreshold(), conf.LiquidationBonus(), conf.ReserveFactor(), conf.BorrowCap(), conf.SupplyCap(), conf.LiquidationProtocolFee(),
			conf.IsActive(), conf.IsFrozen(), conf.IsPaused(), conf.IsBorrowingEnabled(), conf.IsFlashLoanEnabled(),
			conf.IsStableRateBorrowingEnabled(), conf.IsBorrowableInIsolation(), conf.IsSiloedBorrowing(), conf.EModeCategory(), conf.UnbackedMintCap(), conf.DebtCeiling(), conf.IsVirtualAccActive())
	}
}

func (s *ConfigurationSuite) Test03UserConfigurationMatchesPositions() {
	ctx := s.T().Context()
	getEModeCategoryData := abi.NewFunction("getEModeCategoryData", abi.NewTypes(abi.Uint8), nil)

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
		disabled, err := ExtractReserveUsedAsCollateralDisabled(logs)
		s.Require().NoError(err)
		for _, e := range disabled {
			candidates[e.User.String()] = e.User
		}
	}
	stranger := types.MustNewAddressFromHex("0x00000000000000000000000000000000000Dead1")
	candidates[stranger.String()] = stranger

	checked, empty, borrowers, emode := 0, 0, 0, 0
	for _, user := range candidates {
		if checked >= 10 {
			break
		}
		uc, err := s.p.GetUserConfiguration(ctx, s.opts, NewGetUserConfigurationRequest(s.pool, user))
		s.Require().NoError(err, user.String())
		s.Require().NoError(uc.Validate(), user.String())
		category, err := s.p.GetUserEMode(ctx, s.opts, NewGetUserEModeRequest(s.pool, user))
		s.Require().NoError(err, user.String())
		account, err := s.p.GetUserAccountData(ctx, s.opts, NewGetUserAccountDataRequest(s.pool, user))
		s.Require().NoError(err, user.String())
		s.Require().LessOrEqual(uc.Data.BitLen(), 2*len(s.assets), "%s sets bits past reserve %d", user, len(s.assets)-1)

		if uc.IsEmpty() {
			empty++
			s.Require().Zero(account.TotalCollateralBase.Sign(), user.String())
			s.Require().Zero(account.TotalDebtBase.Sign(), user.String())
			if user.Equal(stranger) {
				s.Require().Zero(category.Sign(), "stranger e-mode")
			}
			continue
		}
		checked++

		for _, asset := range s.assets {
			id := s.reserves[asset.String()].ID
			got, err := s.dp.GetUserReserveData(ctx, s.opts, NewGetUserReserveDataRequest(s.data, asset.Copy(), user))
			s.Require().NoError(err, "%s %s", user, asset)
			collateral, err := uc.IsUsingAsCollateral(id)
			s.Require().NoError(err)
			borrowing, err := uc.IsBorrowing(id)
			s.Require().NoError(err)

			s.Require().Equal(got.UsageAsCollateralEnabled, collateral, "%s %s collateral bit", user, asset)
			owed := new(big.Int).Add(got.CurrentVariableDebt, got.CurrentStableDebt)
			s.Require().Equal(owed.Sign() > 0, borrowing, "%s %s borrowing bit with debt %s", user, asset, owed)
			if collateral {
				s.Require().Positive(got.CurrentATokenBalance.Sign(), "%s %s collateral bit with no supply", user, asset)
			}
		}

		if len(uc.BorrowedReserveIDs()) > 0 {
			borrowers++
		}
		if account.TotalDebtBase.Sign() > 0 {
			s.Require().NotEmpty(uc.BorrowedReserveIDs(), "%s has debt %s and no borrowing bit", user, account.TotalDebtBase)
		}
		if category.Sign() != 0 {
			emode++
			raw, err := bind.Call(ctx, s.client, s.opts, s.pool, append(getEModeCategoryData.SelectorBytes(), category.FillBytes(make([]byte, 32))...))
			s.Require().NoError(err, "%s e-mode %s", user, category)
			s.Require().GreaterOrEqual(len(raw), 96, user.String())
			s.Require().Positive(new(big.Int).SetBytes(raw[64:96]).Sign(), "%s e-mode %s has no liquidation threshold", user, category)
		}
		s.T().Logf("%s borrows %v collateral %v e-mode %s", user, uc.BorrowedReserveIDs(), uc.CollateralReserveIDs(), category)
	}

	s.T().Logf("%d log windows, %d candidates, %d users with bits (%d borrowing, %d in e-mode), %d empty", windows, len(candidates), checked, borrowers, emode, empty)
	if checked == 0 {
		s.T().Skipf("no user with a position in %d log windows (%d candidates)", windows, len(candidates))
	}
}

func (s *ConfigurationSuite) Test04UnlistedAssetAndWrongContracts() {
	ctx := s.T().Context()
	codeless := types.MustNewAddressFromHex("0x00000000000000000000000000000000000Dead1")

	conf, err := s.p.GetConfiguration(ctx, s.opts, NewGetConfigurationRequest(s.pool, codeless))
	s.Require().NoError(err)
	s.Require().Zero(conf.Data.Sign(), "unlisted asset configuration %x", conf.Data)
	s.Require().False(conf.IsActive())

	for name, target := range map[string]*types.Address{"provider": s.provider, "data provider": s.data, "codeless": codeless} {
		conf, err := s.p.GetConfiguration(ctx, s.opts, NewGetConfigurationRequest(target, s.assets[0].Copy()))
		s.Require().Error(err, "%s answered getConfiguration with %v", name, conf)
		uc, err := s.p.GetUserConfiguration(ctx, s.opts, NewGetUserConfigurationRequest(target, codeless))
		s.Require().Error(err, "%s answered getUserConfiguration with %v", name, uc)
		category, err := s.p.GetUserEMode(ctx, s.opts, NewGetUserEModeRequest(target, codeless))
		s.Require().Error(err, "%s answered getUserEMode with %v", name, category)
		if rpcErr, ok := errors.AsType[*rpc.ResponseError](err); ok {
			s.T().Logf("%s getUserEMode reverted: %v", name, rpcErr.Reverted())
		}
	}
}
