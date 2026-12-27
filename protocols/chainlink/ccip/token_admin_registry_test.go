package ccip

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

type TokenAdminRegistrySuite struct {
	suite.Suite

	RPCURL      string
	RegistryHex string
	LINKHex     string
	USDCHex     string

	client rpc.Client
	reg    *TokenAdminRegistry
	opts   *bind.CallOptions
	addr   *types.Address
}

func TestTokenAdminRegistrySuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.UnknownNetworkType, testenv.UnknownNetwork)
	book := c.Addresses.Protocol.Chainlink.CCIP
	if book.TokenAdminRegistry == "" {
		t.Skip("testenv: no Chainlink CCIP TokenAdminRegistry configured for this network")
	}
	suite.Run(t, &TokenAdminRegistrySuite{RPCURL: c.RPCURL, RegistryHex: book.TokenAdminRegistry, LINKHex: c.Addresses.Protocol.Chainlink.LINK, USDCHex: book.USDC})
}

func (s *TokenAdminRegistrySuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(6, rpc.ExponentialBackoff(time.Second, 15*time.Second)))
	s.reg = NewTokenAdminRegistry(s.client)
	var head string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHBlockNumber("head", &head)))
	s.opts = bind.NewCallOptions().WithBlock(head)
	s.addr = types.MustNewAddressFromHex(s.RegistryHex)
	s.T().Logf("==================== Chainlink CCIP TokenAdminRegistry %s at block %s ====================", s.addr, head)
}

func (s *TokenAdminRegistrySuite) Test01ConfiguredTokens() {
	ctx := s.T().Context()
	version, err := s.reg.TypeAndVersion(ctx, s.opts, NewContractRequest(s.addr))
	s.Require().NoError(err)
	s.Require().Contains(version, "TokenAdminRegistry ")
	first, err := s.reg.GetAllConfiguredTokens(ctx, s.opts, NewConfiguredTokensRequest(s.addr, 0, 5))
	s.Require().NoError(err)
	s.Require().NotEmpty(first)
	s.Require().LessOrEqual(len(first), 5)
	next, err := s.reg.GetAllConfiguredTokens(ctx, s.opts, NewConfiguredTokensRequest(s.addr, 1, 4))
	s.Require().NoError(err)
	if len(first) > 1 {
		s.Require().True((&next[0]).Equal(&first[1]), "page 2 starts at the second token")
	}
	pools, err := s.reg.GetPools(ctx, s.opts, NewTokensRequest(s.addr, first))
	s.Require().NoError(err)
	s.Require().Len(pools, len(first))
	s.T().Logf("TokenAdminRegistry %s Test01ConfiguredTokens Result", s.addr)
	s.T().Logf("\t%s, first %d tokens", version, len(first))
	for i := range first {
		one, err := s.reg.GetPool(ctx, s.opts, NewTokenRequest(s.addr, &first[i]))
		s.Require().NoError(err)
		s.Require().True(one.Equal(&pools[i]))
		s.T().Logf("\t%s -> pool %s", &first[i], &pools[i])
	}
	s.T().Logf("summary: the token list pages by start index and getPools agrees with getPool")
}

func (s *TokenAdminRegistrySuite) Test02TokenConfigs() {
	ctx := s.T().Context()
	s.T().Logf("TokenAdminRegistry %s Test02TokenConfigs Result", s.addr)
	first, err := s.reg.GetAllConfiguredTokens(ctx, s.opts, NewConfiguredTokensRequest(s.addr, 0, 1))
	s.Require().NoError(err)
	s.Require().Len(first, 1)
	checked := 0
	for _, hex := range []string{s.USDCHex, s.LINKHex, first[0].String()} {
		if hex == "" {
			continue
		}
		token := types.MustNewAddressFromHex(hex)
		cfg, err := s.reg.GetTokenConfig(ctx, s.opts, NewTokenRequest(s.addr, token))
		s.Require().NoError(err)
		if cfg.TokenPool.IsZero() {
			s.T().Logf("\t%s: not registered", token)
			continue
		}
		checked++
		s.Require().False(cfg.Administrator.IsZero())
		admin, err := s.reg.IsAdministrator(ctx, s.opts, NewIsAdministratorRequest(s.addr, token, &cfg.Administrator))
		s.Require().NoError(err)
		s.Require().True(admin)
		other, err := s.reg.IsAdministrator(ctx, s.opts, NewIsAdministratorRequest(s.addr, token, s.addr))
		s.Require().NoError(err)
		s.Require().False(other)
		s.T().Logf("\t%s: pool %s, administrator %s, pending %s", token, &cfg.TokenPool, &cfg.Administrator, &cfg.PendingAdministrator)
	}
	s.Require().Positive(checked)
	s.T().Logf("summary: %d tokens (testenv USDC and LINK when registered, plus the first configured token) are registered with an administrator that isAdministrator confirms", checked)
}
