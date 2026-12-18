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
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ATokenSuite struct {
	suite.Suite

	RPCURL      string
	ProviderHex string

	client   rpc.Client
	ap       *PoolAddressesProvider
	p        *Pool
	dp       *ProtocolDataProvider
	a        *AToken
	provider *types.Address
	pool     *types.Address
	data     *types.Address
	chainID  *big.Int
	head     uint64
	opts     *bind.CallOptions
	assets   []*types.Address
	reserves map[string]*ReserveDataLegacy
	incomes  map[string]*big.Int
}

func TestATokenSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Aave.V3.PoolAddressesProvider == "" {
		t.Skip("testenv: no Aave V3 PoolAddressesProvider configured for this network")
	}
	suite.Run(t, &ATokenSuite{
		RPCURL:      c.RPCURL,
		ProviderHex: c.Addresses.Protocol.Aave.V3.PoolAddressesProvider,
	})
}

func (s *ATokenSuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.ap = NewPoolAddressesProvider(s.client)
	s.p = NewPool(s.client)
	s.dp = NewProtocolDataProvider(s.client)
	s.a = NewAToken(s.client)
	s.provider = types.MustNewAddressFromHex(s.ProviderHex)

	var chainID string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHChainID("1", &chainID)))
	id, ok := new(big.Int).SetString(chainID, 0)
	s.Require().True(ok, chainID)
	s.chainID = id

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

	income := abi.NewFunction("getReserveNormalizedIncome", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	s.reserves = make(map[string]*ReserveDataLegacy, len(s.assets))
	s.incomes = make(map[string]*big.Int, len(s.assets))
	for _, asset := range s.assets {
		reserve, err := s.p.GetReserveData(ctx, s.opts, NewGetReserveDataRequest(s.pool, asset))
		s.Require().NoError(err, asset.String())
		s.reserves[asset.String()] = reserve
		calldata, err := income.EncodeCall(asset)
		s.Require().NoError(err)
		raw, err := bind.Call(ctx, s.client, s.opts, s.pool, calldata)
		s.Require().NoError(err, asset.String())
		normalized, err := income.DecodeSingleReturn[*big.Int](raw)
		s.Require().NoError(err, asset.String())
		s.incomes[asset.String()] = normalized
	}
	s.T().Logf("pool %s, %d reserves, chain %s at block %d", s.pool, len(s.assets), s.chainID, s.head)
}

func (s *ATokenSuite) Test01LinksAndMetadataMatchTheReserve() {
	ctx := s.T().Context()
	for _, asset := range s.assets {
		aToken := s.reserves[asset.String()].ATokenAddress
		req := NewATokenRequest(aToken)

		underlying, err := s.a.UnderlyingAssetAddress(ctx, s.opts, req)
		s.Require().NoError(err, aToken.String())
		s.Require().True(underlying.Equal(asset), "%s underlying %s, reserve %s", aToken, underlying, asset)
		pool, err := s.a.Pool(ctx, s.opts, req)
		s.Require().NoError(err, aToken.String())
		s.Require().True(pool.Equal(s.pool), "%s pool %s", aToken, pool)
		treasury, err := s.a.ReserveTreasuryAddress(ctx, s.opts, req)
		s.Require().NoError(err, aToken.String())
		s.Require().False(treasury.IsZero(), "%s has no treasury", aToken)
		incentives, err := s.a.GetIncentivesController(ctx, s.opts, req)
		s.Require().NoError(err, aToken.String())

		tokens, err := s.dp.GetReserveTokensAddresses(ctx, s.opts, NewDataProviderAssetRequest(s.data, asset))
		s.Require().NoError(err, asset.String())
		s.Require().True(tokens.ATokenAddress.Equal(aToken), "%s data provider aToken %s", asset, tokens.ATokenAddress)

		decimals, err := s.a.Decimals(ctx, s.opts, erc20.NewDecimalsRequest(aToken))
		s.Require().NoError(err, aToken.String())
		underlyingDecimals, err := s.a.Decimals(ctx, s.opts, erc20.NewDecimalsRequest(asset))
		s.Require().NoError(err, asset.String())
		s.Require().Equal(underlyingDecimals, decimals, "%s decimals", aToken)
		name, err := s.a.Name(ctx, s.opts, erc20.NewNameRequest(aToken))
		s.Require().NoError(err, aToken.String())
		s.Require().NotEmpty(name)
		symbol, err := s.a.Symbol(ctx, s.opts, erc20.NewSymbolRequest(aToken))
		s.Require().NoError(err, aToken.String())
		s.Require().NotEmpty(symbol)
		s.T().Logf("%s %q (%s) underlying %s treasury %s incentives %s", aToken, name, symbol, asset, treasury, incentives)
	}
}

func (s *ATokenSuite) Test02SupplyIsScaledSupplyTimesIncome() {
	ctx := s.T().Context()
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	halfRay := new(big.Int).Rsh(ray, 1)
	for _, asset := range s.assets {
		aToken := s.reserves[asset.String()].ATokenAddress
		income := s.incomes[asset.String()]
		s.Require().GreaterOrEqual(income.Cmp(ray), 0, "%s income %s below one RAY", asset, income)
		s.Require().GreaterOrEqual(income.Cmp(s.reserves[asset.String()].LiquidityIndex), 0, "%s income below the stored index", asset)

		scaled, err := s.a.ScaledTotalSupply(ctx, s.opts, NewATokenRequest(aToken))
		s.Require().NoError(err, aToken.String())
		supply, err := s.a.TotalSupply(ctx, s.opts, erc20.NewTotalSupplyRequest(aToken))
		s.Require().NoError(err, aToken.String())
		product := new(big.Int).Mul(scaled, income)
		floor := new(big.Int).Quo(product, ray)
		halfUp := new(big.Int).Quo(new(big.Int).Add(product, halfRay), ray)
		s.Require().True(supply.Cmp(floor) == 0 || supply.Cmp(halfUp) == 0, "%s total supply %s, scaled %s × income %s = %s or %s", aToken, supply, scaled, income, floor, halfUp)

		dpSupply, err := s.dp.GetATokenTotalSupply(ctx, s.opts, NewDataProviderAssetRequest(s.data, asset))
		s.Require().NoError(err, asset.String())
		s.Require().Zero(dpSupply.Cmp(supply), "%s data provider supply %s, token %s", asset, dpSupply, supply)
	}
}

func (s *ATokenSuite) Test03PermitDomainAndNonces() {
	ctx := s.T().Context()
	stranger := types.MustNewAddressFromHex("0x00000000000000000000000000000000000Dead1")
	for _, asset := range s.assets {
		aToken := s.reserves[asset.String()].ATokenAddress
		name, err := s.a.Name(ctx, s.opts, erc20.NewNameRequest(aToken))
		s.Require().NoError(err, aToken.String())
		separator, err := s.a.DomainSeparator(ctx, s.opts, erc2612.NewDomainSeparatorRequest(aToken))
		s.Require().NoError(err, aToken.String())
		want, err := eip712.DomainSeparator(eip712.NewDomain(name, erc2612.DefaultVersion, s.chainID, aToken, nil))
		s.Require().NoError(err)
		s.Require().True(separator.Equal(want), "%s %q domain separator %s, computed %s", aToken, name, separator, want)

		nonce, err := s.a.Nonces(ctx, s.opts, erc2612.NewNoncesRequest(aToken, stranger))
		s.Require().NoError(err, aToken.String())
		s.Require().Zero(nonce.Sign(), "%s stranger nonce %s", aToken, nonce)
	}
}

func (s *ATokenSuite) Test04UserBalancesAreScaledBalancesTimesIncome() {
	ctx := s.T().Context()
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	halfRay := new(big.Int).Rsh(ray, 1)

	candidates := map[string]*types.Address{}
	windows := 0
	for offset := uint64(0); windows < 200 && offset+10 <= s.head && len(candidates) < 40; offset = offset*9/8 + 10 {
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
		withdraws, err := ExtractWithdraws(logs)
		s.Require().NoError(err)
		for _, e := range withdraws {
			candidates[e.User.String()] = e.User
		}
		borrows, err := ExtractBorrows(logs)
		s.Require().NoError(err)
		for _, e := range borrows {
			candidates[e.OnBehalfOf.String()] = e.OnBehalfOf
		}
	}

	checked, positions := 0, 0
	for _, user := range candidates {
		if checked >= 6 {
			break
		}
		uc, err := s.p.GetUserConfiguration(ctx, s.opts, NewGetUserConfigurationRequest(s.pool, user))
		s.Require().NoError(err, user.String())
		if uc.IsEmpty() {
			continue
		}
		checked++
		for _, asset := range s.assets {
			aToken := s.reserves[asset.String()].ATokenAddress
			req := NewATokenUserRequest(aToken, user)
			scaled, err := s.a.ScaledBalanceOf(ctx, s.opts, req)
			s.Require().NoError(err, "%s %s", user, aToken)
			balance, err := s.a.BalanceOf(ctx, s.opts, erc20.NewBalanceOfRequest(aToken, user))
			s.Require().NoError(err, "%s %s", user, aToken)
			pair, err := s.a.GetScaledUserBalanceAndSupply(ctx, s.opts, req)
			s.Require().NoError(err, "%s %s", user, aToken)
			total, err := s.a.ScaledTotalSupply(ctx, s.opts, NewATokenRequest(aToken))
			s.Require().NoError(err, aToken.String())
			previous, err := s.a.GetPreviousIndex(ctx, s.opts, req)
			s.Require().NoError(err, "%s %s", user, aToken)

			s.Require().Zero(pair.ScaledBalance.Cmp(scaled), "%s %s pair balance", user, aToken)
			s.Require().Zero(pair.ScaledTotalSupply.Cmp(total), "%s %s pair supply", user, aToken)
			product := new(big.Int).Mul(scaled, s.incomes[asset.String()])
			floor := new(big.Int).Quo(product, ray)
			halfUp := new(big.Int).Quo(new(big.Int).Add(product, halfRay), ray)
			s.Require().True(balance.Cmp(floor) == 0 || balance.Cmp(halfUp) == 0, "%s %s balance %s, scaled %s → %s or %s", user, aToken, balance, scaled, floor, halfUp)
			if scaled.Sign() == 0 {
				continue
			}
			positions++
			s.Require().GreaterOrEqual(previous.Cmp(ray), 0, "%s %s previous index %s below one RAY", user, aToken, previous)
			s.Require().LessOrEqual(previous.Cmp(s.incomes[asset.String()]), 0, "%s %s previous index %s above income", user, aToken, previous)
			got, err := s.dp.GetUserReserveData(ctx, s.opts, NewGetUserReserveDataRequest(s.data, asset, user))
			s.Require().NoError(err)
			s.Require().Zero(got.CurrentATokenBalance.Cmp(balance), "%s %s data provider balance", user, aToken)
			s.T().Logf("%s %s scaled %s balance %s previous index %s", user, aToken, scaled, balance, previous)
		}
	}
	s.T().Logf("%d log windows, %d candidates, %d users, %d aToken positions", windows, len(candidates), checked, positions)
	if positions == 0 {
		s.T().Skipf("no aToken position in %d log windows (%d candidates)", windows, len(candidates))
	}
}

func (s *ATokenSuite) Test05RealEventsDecode() {
	ctx := s.T().Context()
	aTokens := make([]*types.Address, 0, len(s.assets))
	byToken := map[string]*types.Address{}
	for _, asset := range s.assets {
		aToken := s.reserves[asset.String()].ATokenAddress
		aTokens = append(aTokens, aToken)
		byToken[aToken.String()] = asset
	}

	transfers, mints, burns, windows := 0, 0, 0, 0
	for offset := uint64(0); windows < 200 && offset+10 <= s.head && mints+burns+transfers < 30; offset = offset*9/8 + 10 {
		windows++
		to := s.head - offset
		var logs []core.Log
		filter := rpc.NewLogFilter().WithFromBlock(encoding.Hex.EncodeUint64(to - 9)).WithToBlock(encoding.Hex.EncodeUint64(to)).WithAddresses(aTokens...)
		if err := s.client.Call(ctx, rpc.ETHGetLogs("1", filter, &logs)); err != nil {
			s.T().Logf("no older logs below block %d: %v", to, err)
			break
		}
		gotTransfers, err := ExtractBalanceTransfers(logs)
		s.Require().NoError(err)
		for _, e := range gotTransfers {
			s.Require().Contains(byToken, e.Contract.String())
			s.Require().GreaterOrEqual(e.Index.Cmp(new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)), 0, "transfer index %s", e.Index)
			s.Require().LessOrEqual(e.Index.Cmp(s.incomes[byToken[e.Contract.String()].String()]), 0, "transfer index %s above income", e.Index)
		}
		gotMints, err := ExtractScaledMints(logs)
		s.Require().NoError(err)
		for _, e := range gotMints {
			s.Require().Contains(byToken, e.Contract.String())
			s.Require().GreaterOrEqual(e.Index.Cmp(new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)), 0, "mint index %s", e.Index)
			if e.Value.Cmp(e.BalanceIncrease) < 0 {
				s.Require().True(e.Caller.Equal(e.OnBehalfOf), "net mint from a burn by %s for %s", e.Caller, e.OnBehalfOf)
			}
			s.Require().LessOrEqual(e.Index.Cmp(s.incomes[byToken[e.Contract.String()].String()]), 0, "mint index %s above income", e.Index)
		}
		gotBurns, err := ExtractScaledBurns(logs)
		s.Require().NoError(err)
		for _, e := range gotBurns {
			s.Require().Contains(byToken, e.Contract.String())
			s.Require().GreaterOrEqual(e.Index.Cmp(new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)), 0, "burn index %s", e.Index)
			s.Require().LessOrEqual(e.Index.Cmp(s.incomes[byToken[e.Contract.String()].String()]), 0, "burn index %s above income", e.Index)
		}
		transfers += len(gotTransfers)
		mints += len(gotMints)
		burns += len(gotBurns)
	}
	s.T().Logf("%d log windows: %d BalanceTransfer, %d Mint, %d Burn", windows, transfers, mints, burns)
	if transfers+mints+burns == 0 {
		s.T().Skipf("no aToken event in %d log windows", windows)
	}
}

func (s *ATokenSuite) Test06WrongContractsFail() {
	ctx := s.T().Context()
	codeless := types.MustNewAddressFromHex("0x00000000000000000000000000000000000Dead1")
	for name, target := range map[string]*types.Address{"pool": s.pool, "underlying": s.assets[0], "codeless": codeless} {
		underlying, err := s.a.UnderlyingAssetAddress(ctx, s.opts, NewATokenRequest(target))
		s.Require().Error(err, "%s answered UNDERLYING_ASSET_ADDRESS with %v", name, underlying)
		scaled, err := s.a.ScaledBalanceOf(ctx, s.opts, NewATokenUserRequest(target, codeless))
		s.Require().Error(err, "%s answered scaledBalanceOf with %v", name, scaled)
		var rpcErr *rpc.ResponseError
		s.T().Logf("%s scaledBalanceOf reverted: %t (%v)", name, errors.As(err, &rpcErr) && rpcErr.Reverted(), err)
	}
}
