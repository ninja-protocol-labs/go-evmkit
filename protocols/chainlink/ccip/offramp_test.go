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
)

type OffRampSuite struct {
	suite.Suite

	RPCURL             string
	ChainSelector      uint64
	RouterHex          string
	TokenAdminRegistry string
	Peers              map[uint64]string
	PeerNames          map[uint64]testenv.Network

	client rpc.Client
	off    *OffRamp
	opts   *bind.CallOptions
	router *types.Address
	ramps  []OffRampEntry
}

func TestOffRampSuite(t *testing.T) {
	nt, n := testenv.UnknownNetworkType, testenv.UnknownNetwork
	c := testenv.MustLoad(t, nt, n)
	book := c.Addresses.Protocol.Chainlink.CCIP
	if book.Router == "" {
		t.Skip("testenv: no Chainlink CCIP router configured for this network")
	}
	peers := map[uint64]string{}
	names := map[uint64]testenv.Network{}
	for p := testenv.Arbitrum; p <= testenv.Unichain; p++ {
		pc := testenv.MustLoad(t, nt, p)
		if p == n || pc.Addresses.Protocol.Chainlink.CCIP.OnRamp == "" {
			continue
		}
		peers[pc.Addresses.Protocol.Chainlink.CCIP.ChainSelector] = pc.Addresses.Protocol.Chainlink.CCIP.OnRamp
		names[pc.Addresses.Protocol.Chainlink.CCIP.ChainSelector] = p
	}
	suite.Run(t, &OffRampSuite{RPCURL: c.RPCURL, ChainSelector: book.ChainSelector, RouterHex: book.Router, TokenAdminRegistry: book.TokenAdminRegistry, Peers: peers, PeerNames: names})
}

func (s *OffRampSuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(6, rpc.ExponentialBackoff(time.Second, 15*time.Second)))
	s.off = NewOffRamp(s.client)
	var head string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHBlockNumber("head", &head)))
	s.opts = bind.NewCallOptions().WithBlock(head)
	s.router = types.MustNewAddressFromHex(s.RouterHex)
	var err error
	s.ramps, err = NewRouterReader(s.client).GetOffRamps(ctx, s.opts, NewContractRequest(s.router))
	s.Require().NoError(err)
	s.Require().NotEmpty(s.ramps)
	s.T().Logf("==================== Chainlink CCIP OffRamps of router %s (selector %d) at block %s: %d entries ====================", s.router, s.ChainSelector, head, len(s.ramps))
}

func (s *OffRampSuite) Test01Config() {
	ctx := s.T().Context()
	s.T().Logf("OffRamp Test01Config Result")
	seen := map[types.Address]bool{}
	for i := range s.ramps {
		if seen[s.ramps[i].OffRamp] {
			continue
		}
		seen[s.ramps[i].OffRamp] = true
		addr := &s.ramps[i].OffRamp
		version, err := s.off.TypeAndVersion(ctx, s.opts, NewContractRequest(addr))
		s.Require().NoError(err)
		if version != "OffRamp 2.0.0" {
			s.T().Logf("\t%s: %s (legacy, not decoded)", addr, version)
			continue
		}
		static, err := s.off.GetStaticConfig(ctx, s.opts, NewContractRequest(addr))
		s.Require().NoError(err)
		s.Require().Equal(s.ChainSelector, static.LocalChainSelector)
		s.Require().True(static.TokenAdminRegistry.Equal(types.MustNewAddressFromHex(s.TokenAdminRegistry)))
		s.Require().Positive(static.GasForCallExactCheck)
		s.T().Logf("\t%s: %s, local selector %d, gas for call exact check %d, RMN remote %s, registry %s, max gas buffer %d", addr, version, static.LocalChainSelector, static.GasForCallExactCheck, &static.RMNRemote, &static.TokenAdminRegistry, static.MaxGasBufferToUpdateState)
	}
	s.T().Logf("summary: every 2.0.0 OffRamp the router lists is configured for this chain and its registry")
}

func (s *OffRampSuite) Test02SourceChains() {
	ctx := s.T().Context()
	s.T().Logf("OffRamp Test02SourceChains Result")
	matched := 0
	for i := range s.ramps {
		onRampHex, ok := s.Peers[s.ramps[i].SourceChainSelector]
		if !ok {
			continue
		}
		version, err := s.off.TypeAndVersion(ctx, s.opts, NewContractRequest(&s.ramps[i].OffRamp))
		s.Require().NoError(err)
		if version != "OffRamp 2.0.0" {
			s.T().Logf("\tfrom %-10s via %s: %s, the 2.0 source config does not apply", s.PeerNames[s.ramps[i].SourceChainSelector], &s.ramps[i].OffRamp, version)
			continue
		}
		cfg, err := s.off.GetSourceChainConfig(ctx, s.opts, NewChainRequest(&s.ramps[i].OffRamp, s.ramps[i].SourceChainSelector))
		s.Require().NoError(err)
		s.Require().True(cfg.Router.Equal(s.router), "router %s", &cfg.Router)
		s.Require().True(cfg.IsEnabled)
		onRamp := types.MustNewAddressFromHex(onRampHex)
		listed := false
		for j := range cfg.OnRamps {
			listed = listed || bytes.Equal(cfg.OnRamps[j][len(cfg.OnRamps[j])-20:], onRamp.Bytes())
		}
		s.Require().True(listed, "%s OnRamp %s not accepted", s.PeerNames[s.ramps[i].SourceChainSelector], onRamp)
		s.Require().NotEmpty(cfg.DefaultCCVs)
		matched++
		s.T().Logf("\tfrom %-10s via %s: enabled, %d OnRamps (testenv %s listed), %d default + %d mandated CCVs", s.PeerNames[s.ramps[i].SourceChainSelector], &s.ramps[i].OffRamp, len(cfg.OnRamps), onRamp, len(cfg.DefaultCCVs), len(cfg.LaneMandatedCCVs))
	}
	s.Require().Positive(matched)
	s.T().Logf("summary: %d testenv source chains are enabled on their OffRamp, routed by this router and accept the peer's testenv OnRamp", matched)
}

func (s *OffRampSuite) Test03ExecutionState() {
	ctx := s.T().Context()
	id := types.MustNewHashFromHex("0x6bcaeeed69846ce4df17f60a10f72e950696d630902d5499fabc8e58caaa808e")
	var ramp *types.Address
	for i := range s.ramps {
		version, err := s.off.TypeAndVersion(ctx, s.opts, NewContractRequest(&s.ramps[i].OffRamp))
		s.Require().NoError(err)
		if version == "OffRamp 2.0.0" {
			ramp = &s.ramps[i].OffRamp
			break
		}
	}
	s.Require().NotNil(ramp, "no OffRamp 2.0.0 registered")
	state, err := s.off.GetExecutionState(ctx, s.opts, NewMessageIDRequest(ramp, id))
	s.Require().NoError(err)
	s.Require().Equal(ExecutionStateUntouched, state)
	s.T().Logf("OffRamp Test03ExecutionState Result")
	s.T().Logf("\tunknown message %s on %s: %s", id, ramp, state)
	s.T().Logf("summary: an unseen message id reads UNTOUCHED; delivered states are checked by the Router suite write flow")
}
