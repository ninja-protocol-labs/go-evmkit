package ccip

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type TokenPoolSuite struct {
	suite.Suite

	RPCURL      string
	RegistryHex string
	BnMHex      string
	USDCHex     string
	LINKHex     string
	Peers       []routerPeer

	client rpc.Client
	pool   *TokenPool
	reg    *TokenAdminRegistry
	opts   *bind.CallOptions
}

func TestTokenPoolSuite(t *testing.T) {
	nt, n := testenv.UnknownNetworkType, testenv.UnknownNetwork
	c := testenv.MustLoad(t, nt, n)
	book := c.Addresses.Protocol.Chainlink.CCIP
	if book.TokenAdminRegistry == "" {
		t.Skip("testenv: no Chainlink CCIP TokenAdminRegistry configured for this network")
	}
	var peers []routerPeer
	for p := testenv.Arbitrum; p <= testenv.Unichain; p++ {
		pc := testenv.MustLoad(t, nt, p)
		if p == n || pc.Addresses.Protocol.Chainlink.CCIP.Router == "" {
			continue
		}
		peers = append(peers, routerPeer{Network: p, Selector: pc.Addresses.Protocol.Chainlink.CCIP.ChainSelector})
	}
	suite.Run(t, &TokenPoolSuite{RPCURL: c.RPCURL, RegistryHex: book.TokenAdminRegistry, BnMHex: book.BnM, USDCHex: book.USDC, LINKHex: c.Addresses.Protocol.Chainlink.LINK, Peers: peers})
}

func (s *TokenPoolSuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(6, rpc.ExponentialBackoff(time.Second, 15*time.Second)))
	s.pool = NewTokenPool(s.client)
	s.reg = NewTokenAdminRegistry(s.client)
	var head string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHBlockNumber("head", &head)))
	s.opts = bind.NewCallOptions().WithBlock(head)
	s.T().Logf("==================== Chainlink CCIP token pools via registry %s at block %s ====================", s.RegistryHex, head)
}

func (s *TokenPoolSuite) Test01BnMPool() {
	if s.BnMHex == "" {
		s.T().Skip("no CCIP-BnM on this network")
	}
	ctx := s.T().Context()
	token := types.MustNewAddressFromHex(s.BnMHex)
	addr, err := s.reg.GetPool(ctx, s.opts, NewTokenRequest(types.MustNewAddressFromHex(s.RegistryHex), token))
	s.Require().NoError(err)
	version, err := s.pool.TypeAndVersion(ctx, s.opts, NewContractRequest(addr))
	s.Require().NoError(err)
	s.Require().True(strings.HasPrefix(version, "BurnMintTokenPool "), version)
	got, err := s.pool.GetToken(ctx, s.opts, NewContractRequest(addr))
	s.Require().NoError(err)
	s.Require().True(got.Equal(token))
	ok, err := s.pool.IsSupportedToken(ctx, s.opts, NewTokenRequest(addr, token))
	s.Require().NoError(err)
	s.Require().True(ok)
	decimals, err := s.pool.GetTokenDecimals(ctx, s.opts, NewContractRequest(addr))
	s.Require().NoError(err)
	s.Require().Equal(uint8(18), decimals)
	chains, err := s.pool.GetSupportedChains(ctx, s.opts, NewContractRequest(addr))
	s.Require().NoError(err)
	s.Require().NotEmpty(chains)
	v2 := strings.HasSuffix(version, " 2.0.0")
	s.T().Logf("TokenPool %s Test01BnMPool Result", addr)
	s.T().Logf("\t%s for %s, %d decimals, %d supported chains", version, token, decimals, len(chains))
	if v2 {
		finality, err := s.pool.GetAllowedFinalityConfig(ctx, s.opts, NewContractRequest(addr))
		s.Require().NoError(err)
		s.T().Logf("\tallowed finality %s", encoding.Hex.EncodePrefixed(finality[:]))
	}
	supported := 0
	for i := range s.Peers {
		ok, err := s.pool.IsSupportedChain(ctx, s.opts, NewChainRequest(addr, s.Peers[i].Selector))
		s.Require().NoError(err)
		if !ok {
			continue
		}
		supported++
		remote, err := s.pool.GetRemoteToken(ctx, s.opts, NewChainRequest(addr, s.Peers[i].Selector))
		s.Require().NoError(err)
		pools, err := s.pool.GetRemotePools(ctx, s.opts, NewChainRequest(addr, s.Peers[i].Selector))
		s.Require().NoError(err)
		s.Require().NotEmpty(pools)
		if v2 {
			state, err := s.pool.GetCurrentRateLimiterState(ctx, s.opts, NewRateLimiterStateRequest(addr, s.Peers[i].Selector, false))
			s.Require().NoError(err)
			fee, err := s.pool.GetTokenTransferFeeConfig(ctx, s.opts, NewTokenTransferFeeConfigRequest(addr, token, s.Peers[i].Selector, FinalityWaitForFinality(), nil))
			s.Require().NoError(err)
			s.T().Logf("\t%-10s remote token %s, %d remote pools, outbound %t cap %s rate %s, inbound %t cap %s rate %s, fee config %+v", s.Peers[i].Network, encoding.Hex.EncodePrefixed(remote), len(pools), state.Outbound.IsEnabled, state.Outbound.Capacity, state.Outbound.Rate, state.Inbound.IsEnabled, state.Inbound.Capacity, state.Inbound.Rate, *fee)
			continue
		}
		out, err := s.pool.GetCurrentOutboundRateLimiterState(ctx, s.opts, NewChainRequest(addr, s.Peers[i].Selector))
		s.Require().NoError(err)
		in, err := s.pool.GetCurrentInboundRateLimiterState(ctx, s.opts, NewChainRequest(addr, s.Peers[i].Selector))
		s.Require().NoError(err)
		s.T().Logf("\t%-10s remote token %s, %d remote pools, outbound %t cap %s, inbound %t cap %s (v1 pool)", s.Peers[i].Network, encoding.Hex.EncodePrefixed(remote), len(pools), out.IsEnabled, out.Capacity, in.IsEnabled, in.Capacity)
	}
	s.Require().Positive(supported)
	s.T().Logf("summary: the BnM pool supports %d testenv peers with remote token, pools and rate limits decoded through the %s path", supported, map[bool]string{true: "v2", false: "v1"}[v2])
}

func (s *TokenPoolSuite) Test02USDCPoolProxy() {
	if s.USDCHex == "" {
		s.T().Skip("no CCIP USDC on this network")
	}
	ctx := s.T().Context()
	token := types.MustNewAddressFromHex(s.USDCHex)
	addr, err := s.reg.GetPool(ctx, s.opts, NewTokenRequest(types.MustNewAddressFromHex(s.RegistryHex), token))
	s.Require().NoError(err)
	version, err := s.pool.TypeAndVersion(ctx, s.opts, NewContractRequest(addr))
	s.Require().NoError(err)
	s.Require().Equal("USDCTokenPoolProxy 2.0.0", version)
	got, err := s.pool.GetToken(ctx, s.opts, NewContractRequest(addr))
	s.Require().NoError(err)
	s.Require().True(got.Equal(token))
	ok, err := s.pool.IsSupportedToken(ctx, s.opts, NewTokenRequest(addr, token))
	s.Require().NoError(err)
	s.Require().True(ok)
	s.T().Logf("TokenPool %s Test02USDCPoolProxy Result", addr)
	supported := 0
	for i := range s.Peers {
		ok, err := s.pool.IsSupportedChain(ctx, s.opts, NewChainRequest(addr, s.Peers[i].Selector))
		s.Require().NoError(err)
		if !ok {
			continue
		}
		remote, err := s.pool.GetRemoteToken(ctx, s.opts, NewChainRequest(addr, s.Peers[i].Selector))
		s.Require().NoError(err)
		if len(remote) == 0 {
			s.T().Logf("\t%-10s supported but no remote token", s.Peers[i].Network)
			continue
		}
		supported++
		fee, err := s.pool.GetTokenTransferFeeConfig(ctx, s.opts, NewTokenTransferFeeConfigRequest(addr, token, s.Peers[i].Selector, FinalityWaitForFinality(), nil))
		s.Require().NoError(err)
		s.T().Logf("\t%-10s remote USDC %s, fee config %+v", s.Peers[i].Network, encoding.Hex.EncodePrefixed(remote), *fee)
	}
	s.Require().Positive(supported)
	s.T().Logf("summary: the USDC proxy (no decimals, chain list or finality views) answers token, chain, remote token and fee config for %d peers", supported)
}

func (s *TokenPoolSuite) Test03LINKPool() {
	ctx := s.T().Context()
	token := types.MustNewAddressFromHex(s.LINKHex)
	addr, err := s.reg.GetPool(ctx, s.opts, NewTokenRequest(types.MustNewAddressFromHex(s.RegistryHex), token))
	s.Require().NoError(err)
	s.T().Logf("TokenPool Test03LINKPool Result")
	if addr.IsZero() {
		s.T().Logf("\tLINK %s has no registered pool here", token)
		s.T().Logf("summary: LINK is a fee token only on this network")
		return
	}
	version, err := s.pool.TypeAndVersion(ctx, s.opts, NewContractRequest(addr))
	s.Require().NoError(err)
	got, err := s.pool.GetToken(ctx, s.opts, NewContractRequest(addr))
	s.Require().NoError(err)
	s.Require().True(got.Equal(token))
	var lanes []string
	for i := range s.Peers {
		ok, err := s.pool.IsSupportedChain(ctx, s.opts, NewChainRequest(addr, s.Peers[i].Selector))
		s.Require().NoError(err)
		if ok {
			lanes = append(lanes, s.Peers[i].Network.String())
		}
	}
	s.T().Logf("\tLINK %s pool %s: %s, testenv peers %v", token, addr, version, lanes)
	s.T().Logf("summary: the LINK pool reports its token and the testenv peers it bridges to")
}
