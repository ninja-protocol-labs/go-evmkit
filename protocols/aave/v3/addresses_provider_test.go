package v3

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

type AddressesProviderSuite struct {
	suite.Suite

	RPCURL      string
	ProviderHex string
	PoolHex     string
	GatewayHex  string
	WrappedHex  string
	UiHex       string

	client   rpc.Client
	ap       *PoolAddressesProvider
	p        *Pool
	provider *types.Address
	head     string
	opts     *bind.CallOptions
}

func TestAddressesProviderSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Aave.V3.PoolAddressesProvider == "" {
		t.Skip("testenv: no Aave V3 PoolAddressesProvider configured for this network")
	}
	for _, m := range append([]testenv.AaveV3AddressBook{c.Addresses.Protocol.Aave.V3}, c.Addresses.Protocol.Aave.V3Markets...) {
		t.Run(m.Market, func(t *testing.T) {
			suite.Run(t, &AddressesProviderSuite{
				RPCURL:      c.RPCURL,
				ProviderHex: m.PoolAddressesProvider,
				PoolHex:     m.Pool,
				GatewayHex:  m.WrappedTokenGateway,
				WrappedHex:  m.WrappedNative,
				UiHex:       m.UiPoolDataProvider,
			})
		})
	}
}

func (s *AddressesProviderSuite) SetupSuite() {
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.ap = NewPoolAddressesProvider(s.client)
	s.p = NewPool(s.client)
	s.provider = types.MustNewAddressFromHex(s.ProviderHex)

	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHBlockNumber("1", &s.head)))
	s.opts = bind.NewCallOptions().WithBlock(s.head)
	s.T().Logf("AddressesProvider %s at block %s", s.provider, s.head)
}

func (s *AddressesProviderSuite) Test01MarketIDIsSet() {
	id, err := s.ap.GetMarketID(s.T().Context(), s.opts, NewAddressesProviderRequest(s.provider))
	s.Require().NoError(err)
	s.Require().NotEmpty(id)
	s.T().Logf("market ID %q", id)
}

func (s *AddressesProviderSuite) Test02PoolPointsBackToTheProvider() {
	pool, err := s.ap.GetPool(s.T().Context(), s.opts, NewAddressesProviderRequest(s.provider))
	s.Require().NoError(err)
	s.Require().False(pool.IsZero())
	if s.PoolHex != "" {
		s.Require().True(pool.Equal(types.MustNewAddressFromHex(s.PoolHex)), "provider pool %s, configured %s", pool, s.PoolHex)
	}

	back, err := s.p.GetAddressesProvider(s.T().Context(), s.opts, NewGetAddressesProviderRequest(pool))
	s.Require().NoError(err)
	s.Require().True(back.Equal(s.provider), "pool %s reports provider %s", pool, back)

	assets, err := s.p.GetReservesList(s.T().Context(), s.opts, NewGetReservesListRequest(pool))
	s.Require().NoError(err)
	s.Require().NotEmpty(assets)
	s.T().Logf("pool %s lists %d reserves", pool, len(assets))
}

func (s *AddressesProviderSuite) Test03NamedGettersMatchGetAddress() {
	req := NewAddressesProviderRequest(s.provider)
	for _, tc := range []struct {
		key    string
		getter func() (*types.Address, error)
		zeroOK bool
	}{
		{"POOL", func() (*types.Address, error) { return s.ap.GetPool(s.T().Context(), s.opts, req) }, false},
		{"POOL_CONFIGURATOR", func() (*types.Address, error) { return s.ap.GetPoolConfigurator(s.T().Context(), s.opts, req) }, false},
		{"PRICE_ORACLE", func() (*types.Address, error) { return s.ap.GetPriceOracle(s.T().Context(), s.opts, req) }, false},
		{"ACL_MANAGER", func() (*types.Address, error) { return s.ap.GetACLManager(s.T().Context(), s.opts, req) }, false},
		{"ACL_ADMIN", func() (*types.Address, error) { return s.ap.GetACLAdmin(s.T().Context(), s.opts, req) }, false},
		{"PRICE_ORACLE_SENTINEL", func() (*types.Address, error) { return s.ap.GetPriceOracleSentinel(s.T().Context(), s.opts, req) }, true},
		{"DATA_PROVIDER", func() (*types.Address, error) { return s.ap.GetPoolDataProvider(s.T().Context(), s.opts, req) }, false},
	} {
		named, err := tc.getter()
		s.Require().NoError(err, tc.key)
		if !tc.zeroOK {
			s.Require().False(named.IsZero(), tc.key)
		}

		id, err := AddressID(tc.key)
		s.Require().NoError(err, tc.key)
		byID, err := s.ap.GetAddress(s.T().Context(), s.opts, NewGetAddressRequest(s.provider, id))
		s.Require().NoError(err, tc.key)
		s.Require().True(byID.Equal(named), "%s: getAddress %s, named getter %s", tc.key, byID, named)
		s.T().Logf("%s %s", tc.key, named)
	}
}

func (s *AddressesProviderSuite) Test04UnknownKeyIsTheZeroAddress() {
	id, err := AddressID("GO_EVMKIT_UNSET_KEY")
	s.Require().NoError(err)

	addr, err := s.ap.GetAddress(s.T().Context(), s.opts, NewGetAddressRequest(s.provider, id))
	s.Require().NoError(err)
	s.Require().True(addr.IsZero())
}

func (s *AddressesProviderSuite) Test05EveryReserveRoundTripsThroughItsID() {
	pool, err := s.ap.GetPool(s.T().Context(), s.opts, NewAddressesProviderRequest(s.provider))
	s.Require().NoError(err)
	assets, err := s.p.GetReservesList(s.T().Context(), s.opts, NewGetReservesListRequest(pool))
	s.Require().NoError(err)

	seen := make(map[uint16]bool, len(assets))
	for _, asset := range assets {
		reserve, err := s.p.GetReserveData(s.T().Context(), s.opts, NewGetReserveDataRequest(pool, asset.Copy()))
		s.Require().NoError(err, asset.String())
		s.Require().False(seen[reserve.ID], "asset %s repeats reserve ID %d", asset, reserve.ID)
		seen[reserve.ID] = true
		s.Require().False(reserve.ATokenAddress.IsZero(), asset.String())
		s.Require().False(reserve.VariableDebtTokenAddress.IsZero(), asset.String())

		back, err := s.p.GetReserveAddressByID(s.T().Context(), s.opts, NewGetReserveAddressByIDRequest(pool, reserve.ID))
		s.Require().NoError(err, asset.String())
		s.Require().True(back.Equal(&asset), "reserve ID %d: getReserveAddressById %s, listed %s", reserve.ID, back, asset)
	}
	s.T().Logf("%d reserves round-trip through their IDs", len(assets))
}

func (s *AddressesProviderSuite) Test06DiscoveredContractsHaveCode() {
	req := NewAddressesProviderRequest(s.provider)
	for name, getter := range map[string]func() (*types.Address, error){
		"provider":         func() (*types.Address, error) { return s.provider, nil },
		"pool":             func() (*types.Address, error) { return s.ap.GetPool(s.T().Context(), s.opts, req) },
		"poolConfigurator": func() (*types.Address, error) { return s.ap.GetPoolConfigurator(s.T().Context(), s.opts, req) },
		"priceOracle":      func() (*types.Address, error) { return s.ap.GetPriceOracle(s.T().Context(), s.opts, req) },
		"aclManager":       func() (*types.Address, error) { return s.ap.GetACLManager(s.T().Context(), s.opts, req) },
		"poolDataProvider": func() (*types.Address, error) { return s.ap.GetPoolDataProvider(s.T().Context(), s.opts, req) },
	} {
		addr, err := getter()
		s.Require().NoError(err, name)
		var code string
		s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetCode("1", addr.String(), s.head, &code)), name)
		s.Require().Greater(len(code), len("0x"), "%s %s has no code", name, addr)
	}
}

func (s *AddressesProviderSuite) Test07NonProviderAddressesFailInsteadOfDecodingEmpty() {
	pool, err := s.ap.GetPool(s.T().Context(), s.opts, NewAddressesProviderRequest(s.provider))
	s.Require().NoError(err)
	empty := types.MustNewAddressFromHex("0x00000000000000000000000000000000000Dead1")

	for name, target := range map[string]*types.Address{"pool": pool, "codeless": empty} {
		req := NewAddressesProviderRequest(target)
		market, err := s.ap.GetMarketID(s.T().Context(), s.opts, req)
		s.Require().Error(err, "%s: getMarketId returned %q", name, market)
		s.Require().Empty(market, name)

		got, err := s.ap.GetPoolDataProvider(s.T().Context(), s.opts, req)
		s.Require().Error(err, "%s: getPoolDataProvider returned %s", name, got)
		s.Require().Nil(got, name)

		id, err := AddressID("POOL")
		s.Require().NoError(err)
		got, err = s.ap.GetAddress(s.T().Context(), s.opts, NewGetAddressRequest(target, id))
		s.Require().Error(err, "%s: getAddress returned %s", name, got)
		s.Require().Nil(got, name)
		s.T().Logf("%s: %v", name, err)
	}

	back, err := s.p.GetAddressesProvider(s.T().Context(), s.opts, NewGetAddressesProviderRequest(s.provider))
	s.Require().Error(err, "provider answered ADDRESSES_PROVIDER with %s", back)
	s.Require().Nil(back)
}

func (s *AddressesProviderSuite) Test08ConfiguredGatewayAndUiServeThisMarket() {
	pool, err := s.ap.GetPool(s.T().Context(), s.opts, NewAddressesProviderRequest(s.provider))
	s.Require().NoError(err)

	if s.GatewayHex != "" {
		gw := NewWrappedTokenGateway(s.client)
		req := NewGatewayRequest(types.MustNewAddressFromHex(s.GatewayHex))
		gp, err := gw.Pool(s.T().Context(), s.opts, req)
		s.Require().NoError(err)
		s.Require().True(gp.Equal(pool), "gateway %s serves pool %s, market pool %s", s.GatewayHex, gp, pool)
		weth, err := gw.WETH(s.T().Context(), s.opts, req)
		s.Require().NoError(err)
		if s.WrappedHex != "" {
			s.Require().True(weth.Equal(types.MustNewAddressFromHex(s.WrappedHex)), "gateway WETH %s, configured %s", weth, s.WrappedHex)
		}
		s.T().Logf("gateway %s: pool %s, WETH %s", s.GatewayHex, gp, weth)
	}

	if s.UiHex != "" {
		assets, err := s.p.GetReservesList(s.T().Context(), s.opts, NewGetReservesListRequest(pool))
		s.Require().NoError(err)
		listed, err := NewUiPoolDataProvider(s.client).GetReservesList(s.T().Context(), s.opts, NewUiMarketRequest(types.MustNewAddressFromHex(s.UiHex), s.provider))
		s.Require().NoError(err)
		s.Require().Equal(fmt.Sprint(assets), fmt.Sprint(listed))
		s.T().Logf("ui %s lists the same %d reserves", s.UiHex, len(listed))
	}
}
