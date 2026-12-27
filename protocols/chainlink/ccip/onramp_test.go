package ccip

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type OnRampSuite struct {
	suite.Suite

	RPCURL        string
	ChainSelector uint64
	RouterHex     string
	OnRampHex     string
	USDCHex       string
	Peers         []routerPeer

	client rpc.Client
	ramp   *OnRamp
	opts   *bind.CallOptions
	addr   *types.Address
	router *types.Address
}

func TestOnRampSuite(t *testing.T) {
	nt, n := testenv.UnknownNetworkType, testenv.UnknownNetwork
	c := testenv.MustLoad(t, nt, n)
	book := c.Addresses.Protocol.Chainlink.CCIP
	if book.OnRamp == "" {
		t.Skip("testenv: no Chainlink CCIP OnRamp configured for this network")
	}
	var peers []routerPeer
	for p := testenv.Arbitrum; p <= testenv.Unichain; p++ {
		pc := testenv.MustLoad(t, nt, p)
		if p == n || pc.Addresses.Protocol.Chainlink.CCIP.Router == "" {
			continue
		}
		peers = append(peers, routerPeer{Network: p, Selector: pc.Addresses.Protocol.Chainlink.CCIP.ChainSelector, RPCURL: pc.RPCURL, RouterHex: pc.Addresses.Protocol.Chainlink.CCIP.Router})
	}
	suite.Run(t, &OnRampSuite{RPCURL: c.RPCURL, ChainSelector: book.ChainSelector, RouterHex: book.Router, OnRampHex: book.OnRamp, USDCHex: book.USDC, Peers: peers})
}

func (s *OnRampSuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(6, rpc.ExponentialBackoff(time.Second, 15*time.Second)))
	s.ramp = NewOnRamp(s.client)
	var head string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHBlockNumber("head", &head)))
	s.opts = bind.NewCallOptions().WithBlock(head)
	s.addr = types.MustNewAddressFromHex(s.OnRampHex)
	s.router = types.MustNewAddressFromHex(s.RouterHex)
	s.T().Logf("==================== Chainlink CCIP OnRamp %s (selector %d) at block %s ====================", s.addr, s.ChainSelector, head)
}

func (s *OnRampSuite) Test01Config() {
	ctx := s.T().Context()
	version, err := s.ramp.TypeAndVersion(ctx, s.opts, NewContractRequest(s.addr))
	s.Require().NoError(err)
	s.Require().Equal("OnRamp 2.0.0", version)
	static, err := s.ramp.GetStaticConfig(ctx, s.opts, NewContractRequest(s.addr))
	s.Require().NoError(err)
	s.Require().Equal(s.ChainSelector, static.ChainSelector)
	s.Require().False(static.RMNRemote.IsZero())
	s.Require().Positive(static.MaxUSDCentsPerMessage)
	dynamic, err := s.ramp.GetDynamicConfig(ctx, s.opts, NewContractRequest(s.addr))
	s.Require().NoError(err)
	s.Require().False(dynamic.FeeQuoter.IsZero())
	s.Require().False(dynamic.ReentrancyGuardEntered)
	s.T().Logf("OnRamp %s Test01Config Result", s.addr)
	s.T().Logf("\t%s: selector %d, RMN remote %s, %d USD cents per message, registry %s", version, static.ChainSelector, &static.RMNRemote, static.MaxUSDCentsPerMessage, &static.TokenAdminRegistry)
	s.T().Logf("\tFeeQuoter %s, fee aggregator %s, reentrancy guard entered %t", &dynamic.FeeQuoter, &dynamic.FeeAggregator, dynamic.ReentrancyGuardEntered)
	s.T().Logf("summary: static and dynamic config decode and match the testenv selector")
}

func (s *OnRampSuite) Test02DestChainConfigs() {
	ctx := s.T().Context()
	selectors, configs, err := s.ramp.GetAllDestChainConfigs(ctx, s.opts, NewContractRequest(s.addr))
	s.Require().NoError(err)
	s.Require().Len(configs, len(selectors))
	s.Require().NotEmpty(selectors)
	s.T().Logf("OnRamp %s Test02DestChainConfigs Result", s.addr)
	matched := 0
	for i := range s.Peers {
		idx := -1
		for j := range selectors {
			if selectors[j] == s.Peers[i].Selector {
				idx = j
			}
		}
		if idx < 0 {
			s.T().Logf("\t%-10s not configured", s.Peers[i].Network)
			continue
		}
		cfg := &configs[idx]
		one, err := s.ramp.GetDestChainConfig(ctx, s.opts, NewChainRequest(s.addr, s.Peers[i].Selector))
		s.Require().NoError(err)
		s.Require().Equal(cfg.MessageNumber, one.MessageNumber)
		s.Require().Equal(cfg.OffRamp, one.OffRamp)
		next, err := s.ramp.GetExpectedNextMessageNumber(ctx, s.opts, NewChainRequest(s.addr, s.Peers[i].Selector))
		s.Require().NoError(err)
		s.Require().Equal(cfg.MessageNumber+1, next)
		if !cfg.Router.IsZero() {
			matched++
			s.Require().True(cfg.Router.Equal(s.router), "%s router %s", s.Peers[i].Network, &cfg.Router)
			s.Require().Equal(uint8(20), cfg.AddressBytesLength)
			s.Require().NotEmpty(cfg.DefaultCCVs)
			dc := rpc.NewClient(s.Peers[i].RPCURL, rpc.WithRetry(6, rpc.ExponentialBackoff(time.Second, 15*time.Second)))
			offRamps, err := NewRouterReader(dc).GetOffRamps(ctx, nil, NewContractRequest(types.MustNewAddressFromHex(s.Peers[i].RouterHex)))
			s.Require().NoError(err)
			found := false
			for k := range offRamps {
				found = found || (offRamps[k].SourceChainSelector == s.ChainSelector && bytes.Equal(offRamps[k].OffRamp.Bytes(), cfg.OffRamp))
			}
			s.Require().True(found, "%s OffRamp %s is not registered for selector %d on the destination router", s.Peers[i].Network, encoding.Hex.EncodePrefixed(cfg.OffRamp), s.ChainSelector)
		}
		s.T().Logf("\t%-10s router %s, %d sent, tokenReceiver %t, network fee %d/%d cents, base exec gas %d, executor %s, %d mandated + %d default CCVs, OffRamp %s", s.Peers[i].Network, &cfg.Router, cfg.MessageNumber, cfg.TokenReceiverAllowed, cfg.MessageNetworkFeeUSDCents, cfg.TokenNetworkFeeUSDCents, cfg.BaseExecutionGasCost, &cfg.DefaultExecutor, len(cfg.LaneMandatedCCVs), len(cfg.DefaultCCVs), encoding.Hex.EncodePrefixed(cfg.OffRamp))
	}
	s.Require().Positive(matched)
	s.T().Logf("summary: %d destinations configured (%d testenv peers routed through this router); each OffRamp address is registered on the peer router and messageNumber+1 is the next number", len(selectors), matched)
}

func (s *OnRampSuite) Test03PoolBySourceToken() {
	if s.USDCHex == "" {
		s.T().Skip("no CCIP USDC on this network")
	}
	ctx := s.T().Context()
	usdc := types.MustNewAddressFromHex(s.USDCHex)
	s.T().Logf("OnRamp %s Test03PoolBySourceToken Result", s.addr)
	for i := range s.Peers {
		pool, err := s.ramp.GetPoolBySourceToken(ctx, s.opts, NewPoolBySourceTokenRequest(s.addr, s.Peers[i].Selector, usdc))
		s.Require().NoError(err)
		s.T().Logf("\t%-10s USDC pool %s", s.Peers[i].Network, pool)
	}
	s.T().Logf("summary: getPoolBySourceToken resolves the USDC pool for every peer selector")
}
