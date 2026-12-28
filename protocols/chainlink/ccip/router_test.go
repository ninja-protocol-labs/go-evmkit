package ccip

import (
	"fmt"
	"math/big"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/weth"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type routerPeer struct {
	Network        testenv.Network
	Selector       uint64
	RPCURL         string
	RouterHex      string
	NicksFactory   string
	ReceiptPoll    time.Duration
	ReceiptTimeout time.Duration
}

type routerSend struct {
	Plan     testenv.ChainlinkCCIPSend
	Peer     routerPeer
	Receiver *types.Address
	Deploy   *deploy.Create2Request
	Message  *EVM2AnyMessage
	Amount   *big.Int

	Hash      *types.Hash
	Sent      bool
	SentAt    time.Time
	Quoted    *big.Int
	Paid      *big.Int
	Event     CCIPMessageSentEvent
	Decoded   *MessageV1
	DestFrom  uint64
	OffRamp   *types.Address
	Allowed   bool
	State     MessageExecutionState
	DoneBlock uint64
	Shifted   uint64
	DoneTx    types.Hash
	Elapsed   time.Duration
	Err       error
}

type RouterSuite struct {
	suite.Suite

	Network             testenv.Network
	RPCURL              string
	ChainID             int
	PrivateKeyHex       string
	RouterHex           string
	OnRampHex           string
	ChainSelector       uint64
	TokenAdminRegistry  string
	WrappedNativeHex    string
	LINKHex             string
	BnMHex              string
	USDCHex             string
	NicksFactoryHex     string
	NativeSymbol        string
	NativeDecimals      int
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	DeliveryTimeout     time.Duration
	PollInterval        time.Duration
	LimitBuffer         uint64
	ReceiverSalt        string
	Plan                []testenv.ChainlinkCCIPSend
	Peers               []routerPeer
	Write               bool

	client   rpc.Client
	router   *Router
	onRamp   *OnRamp
	tokens   *erc20.ERC20
	wrapped  *weth.WETH
	opts     *bind.CallOptions
	head     uint64
	addr     *types.Address
	ramp     *types.Address
	wrap     *types.Address
	dest     uint64
	key      *types.PrivateKey
	actor    *types.Address
	stranger *types.Address
	ready    bool
	rich     *rpc.StateOverride

	startNative *big.Int
	sends       []routerSend
}

func TestRouterSuite(t *testing.T) {
	nt, n := testenv.UnknownNetworkType, testenv.UnknownNetwork
	c := testenv.MustLoad(t, nt, n)
	book := c.Addresses.Protocol.Chainlink.CCIP
	if book.Router == "" {
		t.Skip("testenv: no Chainlink CCIP router configured for this network")
	}
	var peers []routerPeer
	for p := testenv.Arbitrum; p <= testenv.Unichain; p++ {
		if p == n {
			continue
		}
		pc := testenv.MustLoad(t, nt, p)
		if pc.Addresses.Protocol.Chainlink.CCIP.Router == "" {
			continue
		}
		peers = append(peers, routerPeer{Network: p, Selector: pc.Addresses.Protocol.Chainlink.CCIP.ChainSelector, RPCURL: pc.RPCURL, RouterHex: pc.Addresses.Protocol.Chainlink.CCIP.Router, NicksFactory: pc.Addresses.Standard.NicksFactory, ReceiptPoll: pc.Constant.ReceiptPollInterval, ReceiptTimeout: max(pc.Constant.ReceiptTimeout, 3*time.Minute)})
	}

	suite.Run(t, &RouterSuite{
		Network:             n,
		RPCURL:              c.RPCURL,
		ChainID:             c.Constant.ChainID,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		RouterHex:           book.Router,
		OnRampHex:           book.OnRamp,
		ChainSelector:       book.ChainSelector,
		TokenAdminRegistry:  book.TokenAdminRegistry,
		WrappedNativeHex:    book.WrappedNative,
		LINKHex:             c.Addresses.Protocol.Chainlink.LINK,
		BnMHex:              book.BnM,
		USDCHex:             book.USDC,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      max(c.Constant.ReceiptTimeout, 3*time.Minute),
		DeliveryTimeout:     40 * time.Minute,
		PollInterval:        20 * time.Second,
		LimitBuffer:         130,
		ReceiverSalt:        "go-evmkit-ccip-receiver-v1",
		Plan:                book.Sends,
		Peers:               peers,
		Write:               c.ActorPrivateKeyHex != "" && len(book.Sends) > 0,
	})
}

func (s *RouterSuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(6, rpc.ExponentialBackoff(time.Second, 15*time.Second)))
	s.router = NewRouter(s.client)
	s.onRamp = NewOnRamp(s.client)
	s.tokens = erc20.New(s.client)
	s.wrapped = weth.New(s.client)
	var head string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHBlockNumber("head", &head)))
	n, err := encoding.Hex.DecodeUint64(head)
	s.Require().NoError(err)
	s.head = n
	s.opts = bind.NewCallOptions().WithBlock(head)
	s.addr = types.MustNewAddressFromHex(s.RouterHex)
	s.ramp = types.MustNewAddressFromHex(s.OnRampHex)
	s.wrap = types.MustNewAddressFromHex(s.WrappedNativeHex)
	for i := range s.Peers {
		ok, err := s.router.IsChainSupported(ctx, s.opts, NewChainRequest(s.addr, s.Peers[i].Selector))
		s.Require().NoError(err)
		if ok && s.dest == 0 {
			s.dest = s.Peers[i].Selector
		}
	}
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.stranger = core.PubkeyToAddress(strangerKey.PublicKey())
	s.rich = rpc.NewStateOverride().WithBalance(s.stranger, new(big.Int).Exp(big.NewInt(10), big.NewInt(30), nil))

	s.T().Logf("==================== Chainlink CCIP Router: %s (chain %d, selector %d) ====================", s.Network, s.ChainID, s.ChainSelector)
	s.T().Logf("Router %s, OnRamp %s, wrapped native %s at block %d, %d testenv peers, %d planned sends", s.addr, s.ramp, s.wrap, s.head, len(s.Peers), len(s.Plan))
	if !s.Write {
		s.T().Logf("Write flow off: it needs an actor key and a send plan for this network")
		return
	}
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actor = core.PubkeyToAddress(s.key.PublicKey())
	var nativeHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("native", s.actor.String(), rpc.BlockTagLatest, &nativeHex)))
	s.startNative, err = encoding.Hex.DecodeBig(nativeHex)
	s.Require().NoError(err)
}

func (s *RouterSuite) TearDownSuite() {
	if !s.Write || s.actor == nil {
		return
	}
	ctx := s.T().Context()
	code, err := encoding.Hex.Decode(testenv.CCIPReceiverMockByteCodeHex)
	s.Require().NoError(err)
	mock, err := deploy.NewNicksDeployer(s.client).DeployAddress(deploy.NewCreate2Request(types.MustNewAddressFromHex(s.NicksFactoryHex), deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(code, abi.NewTypes(abi.Address, abi.Address), []any{s.addr, s.actor}), [32]byte(core.Keccak256([]byte(s.ReceiverSalt)).Bytes()))))
	s.Require().NoError(err)
	var codeHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetCode("code", mock.String(), rpc.BlockTagLatest, &codeHex)))
	withdraw := abi.NewFunction("withdraw", abi.NewTypes(abi.Address, abi.Address), nil)
	for _, hex := range []string{s.BnMHex, s.USDCHex} {
		if codeHex == "0x" || hex == "" {
			continue
		}
		token := types.MustNewAddressFromHex(hex)
		held, err := s.tokens.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(token, mock))
		s.Require().NoError(err)
		if held.Sign() == 0 {
			continue
		}
		data, err := withdraw.EncodeCall(token, s.actor)
		s.Require().NoError(err)
		hash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), tx.NewDynamicFeeTxConfigurator(s.actor, mock, nil, data).WithGasLimitBuffer(s.LimitBuffer), s.key)
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "receiver withdraw reverted")
		s.T().Logf("withdrew %s of %s from receiver %s to the actor: tx %s", held, token, mock, hash)
	}

	var nativeHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("native", s.actor.String(), rpc.BlockTagLatest, &nativeHex)))
	end, err := encoding.Hex.DecodeBig(nativeHex)
	s.Require().NoError(err)
	spent, _ := ops.FormatUnits(new(big.Int).Sub(s.startNative, end), uint8(s.NativeDecimals))
	endText, _ := ops.FormatUnits(end, uint8(s.NativeDecimals))
	s.T().Logf("Teardown: actor %s spent %s %s on %s (native fees, wraps, gas incl. L1 data), ends with %s %s", s.actor, spent, s.NativeSymbol, s.Network, endText, s.NativeSymbol)
	for i := range s.sends {
		m := &s.sends[i]
		if m.Hash == nil {
			continue
		}
		feeToken := "native"
		if !m.Message.PaysNative() {
			feeToken = m.Message.FeeToken.String()
		}
		s.T().Logf("\t#%d -> %s: id %s, %s after %s, quoted fee %s wei of %s, native value sent %v, source tx %s, dest tx %s", i, m.Peer.Network, &m.Event.MessageID, m.State, m.Elapsed.Round(time.Second), m.Quoted, feeToken, m.Paid, m.Hash, &m.DoneTx)
	}
}

func (s *RouterSuite) Test01Config() {
	ctx := s.T().Context()
	req := NewContractRequest(s.addr)
	version, err := s.router.TypeAndVersion(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().Equal("Router 1.2.0", version)
	wrapped, err := s.router.GetWrappedNative(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().True(wrapped.Equal(s.wrap), "router wrapped native %s", wrapped)
	arm, err := s.router.GetArmProxy(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().False(arm.IsZero())
	rampVersion, err := s.onRamp.TypeAndVersion(ctx, s.opts, NewContractRequest(s.ramp))
	s.Require().NoError(err)
	s.Require().Equal("OnRamp 2.0.0", rampVersion)
	static, err := s.onRamp.GetStaticConfig(ctx, s.opts, NewContractRequest(s.ramp))
	s.Require().NoError(err)
	s.Require().Equal(s.ChainSelector, static.ChainSelector)
	s.Require().True(static.TokenAdminRegistry.Equal(types.MustNewAddressFromHex(s.TokenAdminRegistry)), "registry %s", &static.TokenAdminRegistry)

	s.T().Logf("CCIP Router %s Test01Config Result", s.addr)
	s.T().Logf("\t%s, wrapped native %s, ARM proxy %s, %s %s for selector %d, registry %s, %d USD cents per message cap", version, wrapped, arm, rampVersion, s.ramp, static.ChainSelector, &static.TokenAdminRegistry, static.MaxUSDCentsPerMessage)
	s.T().Logf("summary: the router, its wrapped native and its OnRamp 2.0.0 match the testenv address book")
}

func (s *RouterSuite) Test02Lanes() {
	ctx := s.T().Context()
	offRamps, err := s.router.GetOffRamps(ctx, s.opts, NewContractRequest(s.addr))
	s.Require().NoError(err)
	s.T().Logf("CCIP Router %s Test02Lanes Result", s.addr)
	supported := 0
	for i := range s.Peers {
		ok, err := s.router.IsChainSupported(ctx, s.opts, NewChainRequest(s.addr, s.Peers[i].Selector))
		s.Require().NoError(err)
		ramp, err := s.router.GetOnRamp(ctx, s.opts, NewChainRequest(s.addr, s.Peers[i].Selector))
		s.Require().NoError(err)
		var off *types.Address
		for j := range offRamps {
			if offRamps[j].SourceChainSelector == s.Peers[i].Selector {
				off = &offRamps[j].OffRamp
			}
		}
		if !ok {
			s.Require().True(ramp.IsZero(), "%s has OnRamp %s but is not supported", s.Peers[i].Network, ramp)
			s.T().Logf("\t%-10s no lane", s.Peers[i].Network)
			continue
		}
		supported++
		s.Require().True(ramp.Equal(s.ramp), "%s OnRamp %s", s.Peers[i].Network, ramp)
		s.Require().NotNil(off, "no OffRamp for %s", s.Peers[i].Network)
		listed, err := s.router.IsOffRamp(ctx, s.opts, NewIsOffRampRequest(s.addr, s.Peers[i].Selector, off))
		s.Require().NoError(err)
		s.Require().True(listed)
		s.T().Logf("\t%-10s selector %d: OnRamp %s, inbound OffRamp %s", s.Peers[i].Network, s.Peers[i].Selector, ramp, off)
	}
	s.Require().Positive(supported)
	s.T().Logf("summary: %d of %d testenv peers have a lane, each uses the one OnRamp and has a registered inbound OffRamp (%d OffRamp entries)", supported, len(s.Peers), len(offRamps))
}

func (s *RouterSuite) Test03Fees() {
	ctx := s.T().Context()
	receiver, err := EncodeEVMAddress(s.stranger)
	s.Require().NoError(err)
	v3zero, err := EncodeGenericExtraArgsV3(NewBasicGenericExtraArgsV3(0, FinalityWaitForFinality()))
	s.Require().NoError(err)
	v3gas, err := EncodeGenericExtraArgsV3(NewBasicGenericExtraArgsV3(300_000, FinalityWaitForFinality()))
	s.Require().NoError(err)
	v2gas, err := EncodeGenericExtraArgsV2(big.NewInt(300_000), true)
	s.Require().NoError(err)
	v1gas, err := EncodeEVMExtraArgsV1(big.NewInt(300_000))
	s.Require().NoError(err)

	native, err := s.router.GetFee(ctx, s.opts, NewGetFeeRequest(s.addr, s.dest, NewEVM2AnyMessage(receiver, []byte("fee"), nil, nil, v3zero)))
	s.Require().NoError(err)
	nativeGas, err := s.router.GetFee(ctx, s.opts, NewGetFeeRequest(s.addr, s.dest, NewEVM2AnyMessage(receiver, []byte("fee"), nil, nil, v3gas)))
	s.Require().NoError(err)
	nativeV2, err := s.router.GetFee(ctx, s.opts, NewGetFeeRequest(s.addr, s.dest, NewEVM2AnyMessage(receiver, []byte("fee"), nil, nil, v2gas)))
	s.Require().NoError(err)
	nativeV1, err := s.router.GetFee(ctx, s.opts, NewGetFeeRequest(s.addr, s.dest, NewEVM2AnyMessage(receiver, []byte("fee"), nil, nil, v1gas)))
	s.Require().NoError(err)
	wrapped, err := s.router.GetFee(ctx, s.opts, NewGetFeeRequest(s.addr, s.dest, NewEVM2AnyMessage(receiver, []byte("fee"), nil, s.wrap, v3zero)))
	s.Require().NoError(err)
	s.Require().Positive(native.Sign())
	s.Require().GreaterOrEqual(nativeGas.Cmp(native), 0, "300k destination gas never costs less than 0")
	s.Require().Zero(wrapped.Cmp(native), "wrapped native is priced like native")

	nativeText, _ := ops.FormatUnits(native, uint8(s.NativeDecimals))
	gasText, _ := ops.FormatUnits(nativeGas, uint8(s.NativeDecimals))
	v2Text, _ := ops.FormatUnits(nativeV2, uint8(s.NativeDecimals))
	v1Text, _ := ops.FormatUnits(nativeV1, uint8(s.NativeDecimals))
	s.T().Logf("CCIP Router %s Test03Fees Result", s.addr)
	s.T().Logf("\tdata-only to selector %d in %s: V3 gas 0 %s, V3 gas 300k %s, V2 gas 300k %s, V1 gas 300k %s, wrapped native %s wei", s.dest, s.NativeSymbol, nativeText, gasText, v2Text, v1Text, wrapped)
	linkFee, err := s.router.GetFee(ctx, s.opts, NewGetFeeRequest(s.addr, s.dest, NewEVM2AnyMessage(receiver, []byte("fee"), nil, types.MustNewAddressFromHex(s.LINKHex), v3zero)))
	s.Require().NoError(err)
	s.Require().Positive(linkFee.Sign())
	linkText, _ := ops.FormatUnits(linkFee, 18)
	s.T().Logf("\tdata-only paid in LINK %s: %s LINK", s.LINKHex, linkText)
	s.T().Logf("summary: fees are positive, never fall with destination gas and price wrapped native like native")
}

func (s *RouterSuite) Test04RevertSentinels() {
	ctx := s.T().Context()
	receiver, err := EncodeEVMAddress(s.stranger)
	s.Require().NoError(err)
	s.T().Logf("CCIP Router %s Test04RevertSentinels Result", s.addr)

	_, err = s.router.GetFee(ctx, s.opts, NewGetFeeRequest(s.addr, 1, NewEVM2AnyMessage(receiver, nil, nil, nil, nil)))
	s.Require().ErrorIs(err, ErrUnsupportedDestinationChain)
	s.T().Logf("\tgetFee to selector 1: %v", err)
	_, err = s.router.GetFee(ctx, s.opts, NewGetFeeRequest(s.addr, s.dest, NewEVM2AnyMessage(receiver, nil, nil, s.stranger, nil)))
	s.Require().ErrorIs(err, ErrTokenNotSupported)
	s.T().Logf("\tgetFee paid in %s: %v", s.stranger, err)
	_, err = s.router.GetFee(ctx, s.opts, NewGetFeeRequest(s.addr, s.dest, NewEVM2AnyMessage(receiver, nil, nil, nil, []byte{0xde, 0xad, 0xbe, 0xef, 0})))
	s.Require().ErrorIs(err, ErrInvalidExtraArgsTag)
	s.T().Logf("\tgetFee with extraArgs tag 0xdeadbeef: %v", err)

	rich := bind.NewCallOptions().WithFrom(s.stranger).WithBlock(s.opts.Block).WithStateOverride(s.rich)
	_, err = s.router.CallCCIPSend(ctx, rich, NewCCIPSendRequest(s.addr, s.dest, NewEVM2AnyMessage(receiver, []byte("x"), nil, nil, nil), big.NewInt(1)))
	s.Require().ErrorIs(err, ErrInsufficientFeeTokenAmount)
	s.T().Logf("\tccipSend paying 1 wei: %v", err)
	fee, err := s.router.GetFee(ctx, s.opts, NewGetFeeRequest(s.addr, s.dest, NewEVM2AnyMessage(receiver, []byte("x"), nil, nil, nil)))
	s.Require().NoError(err)
	id, err := s.router.CallCCIPSend(ctx, rich, NewCCIPSendRequest(s.addr, s.dest, NewEVM2AnyMessage(receiver, []byte("x"), nil, nil, nil), fee))
	s.Require().NoError(err)
	s.Require().False(id.IsZero())
	s.T().Logf("\tccipSend paying the quoted %s wei simulates message id %s", fee, id)
	s.T().Logf("summary: router, OnRamp and FeeQuoter reverts map to their sentinels and a fully paid send simulates")
}

func (s *RouterSuite) Test05Preflight() {
	if !s.Write {
		s.T().Skip("write flow is off")
	}
	ctx := s.T().Context()
	s.Require().NoError(bind.CheckChainID(ctx, s.client, uint64(s.ChainID)))
	code, err := encoding.Hex.Decode(testenv.CCIPReceiverMockByteCodeHex)
	s.Require().NoError(err)
	var priceHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGasPrice("price", &priceHex)))
	price, err := encoding.Hex.DecodeBig(priceHex)
	s.Require().NoError(err)
	need := map[string]*big.Int{"native": new(big.Int).Mul(new(big.Int).Mul(price, big.NewInt(2)), big.NewInt(int64(800_000*len(s.Plan))))}
	s.T().Logf("CCIP Router %s Test05Preflight Result", s.addr)
	for i := range s.Plan {
		p := s.Plan[i]
		var peer routerPeer
		for j := range s.Peers {
			if s.Peers[j].Network == p.Dest {
				peer = s.Peers[j]
			}
		}
		s.Require().NotZero(peer.Selector, "send #%d: %s is not a testenv CCIP peer", i, p.Dest)
		m := routerSend{Plan: p, Peer: peer, Receiver: s.actor}
		if p.ToReceiver {
			m.Deploy = deploy.NewCreate2Request(types.MustNewAddressFromHex(peer.NicksFactory), deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(code, abi.NewTypes(abi.Address, abi.Address), []any{types.MustNewAddressFromHex(peer.RouterHex), s.actor}), [32]byte(core.Keccak256([]byte(s.ReceiverSalt)).Bytes())))
			m.Receiver, err = deploy.NewNicksDeployer(s.client).DeployAddress(m.Deploy)
			s.Require().NoError(err)
		}
		to, err := EncodeEVMAddress(m.Receiver)
		s.Require().NoError(err)
		var tokens []EVMTokenAmount
		if p.Token != "" {
			var ok bool
			m.Amount, ok = new(big.Int).SetString(p.Amount, 10)
			s.Require().True(ok, "send #%d amount %q", i, p.Amount)
			tokens = []EVMTokenAmount{*NewEVMTokenAmount(types.MustNewAddressFromHex(p.Token), m.Amount)}
		}
		var feeToken *types.Address
		if p.FeeToken != "" {
			feeToken = types.MustNewAddressFromHex(p.FeeToken)
		}
		var extra []byte
		switch p.ExtraArgs {
		case 1:
			extra, err = EncodeEVMExtraArgsV1(new(big.Int).SetUint64(uint64(p.GasLimit)))
		case 2:
			extra, err = EncodeGenericExtraArgsV2(new(big.Int).SetUint64(uint64(p.GasLimit)), true)
		default:
			extra, err = EncodeGenericExtraArgsV3(NewBasicGenericExtraArgsV3(p.GasLimit, FinalityWaitForFinality()))
		}
		s.Require().NoError(err)
		m.Message = NewEVM2AnyMessage(to, []byte(p.Data), tokens, feeToken, extra)
		fee, err := s.router.GetFee(ctx, nil, NewGetFeeRequest(s.addr, peer.Selector, m.Message))
		s.Require().NoError(err, "send #%d to %s", i, p.Dest)
		fee = new(big.Int).Div(new(big.Int).Mul(fee, big.NewInt(110)), big.NewInt(100))
		feeKey := "native"
		if !m.Message.PaysNative() {
			feeKey = strings.ToLower(feeToken.String())
		}
		if need[feeKey] == nil {
			need[feeKey] = new(big.Int)
		}
		need[feeKey].Add(need[feeKey], fee)
		if p.Token != "" && p.Acquire != "drip" {
			key := strings.ToLower(types.MustNewAddressFromHex(p.Token).String())
			if p.Acquire == "deposit" {
				key = "native"
			}
			if need[key] == nil {
				need[key] = new(big.Int)
			}
			need[key].Add(need[key], m.Amount)
		}
		s.sends = append(s.sends, m)
		s.T().Logf("\t#%d -> %s: token %q amount %s acquire %q, fee+10%% %s wei of %s, data %q, extraArgs V%d gas %d, receiver %s", i, p.Dest, p.Token, p.Amount, p.Acquire, fee, feeKey, p.Data, p.ExtraArgs, p.GasLimit, m.Receiver)
	}
	wrapKey := strings.ToLower(s.wrap.String())
	for key, amount := range need {
		if key == "native" {
			continue
		}
		have, err := s.tokens.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(types.MustNewAddressFromHex(key), s.actor))
		s.Require().NoError(err)
		if key == wrapKey && have.Cmp(amount) < 0 {
			need["native"].Add(need["native"], new(big.Int).Sub(amount, have))
			s.T().Logf("\t%s: have %s, need %s, the rest is wrapped from native", key, have, amount)
			continue
		}
		s.Require().GreaterOrEqual(have.Cmp(amount), 0, "actor %s on %s: have %s, need %s of %s", s.actor, s.Network, have, amount, key)
		s.T().Logf("\t%s: have %s, need %s", key, have, amount)
	}
	s.Require().GreaterOrEqual(s.startNative.Cmp(need["native"]), 0, "actor %s on %s: have %s, need %s native wei (fees, wraps, gas at twice %s wei)", s.actor, s.Network, s.startNative, need["native"], price)
	s.T().Logf("\tnative: have %s, need %s", s.startNative, need["native"])
	s.ready = true
	s.T().Logf("summary: chain id %d matches and the actor holds every balance the %d planned sends need", s.ChainID, len(s.Plan))
}

func (s *RouterSuite) Test06Send() {
	if !s.Write || !s.ready || len(s.sends) != len(s.Plan) {
		s.T().Skip("write flow is off or the preflight did not finish")
	}
	ctx := s.T().Context()
	opts := bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer))
	drip := abi.NewFunction("drip", abi.NewTypes(abi.Address), nil)
	s.T().Logf("CCIP Router %s Test06Send Result", s.addr)
	for i := range s.sends {
		m := &s.sends[i]
		dc := rpc.NewClient(m.Peer.RPCURL, rpc.WithRetry(6, rpc.ExponentialBackoff(time.Second, 15*time.Second)))
		if m.Deploy != nil {
			var codeHex string
			s.Require().NoError(dc.Call(ctx, rpc.ETHGetCode("code", m.Receiver.String(), rpc.BlockTagLatest, &codeHex)))
			if codeHex == "0x" {
				signed, err := deploy.NewNicksDeployer(dc).Deploy(ctx, opts, m.Deploy)
				s.Require().NoError(err)
				hash, err := signed.Hash()
				s.Require().NoError(err)
				receipt, err := tx.WaitForReceipt(ctx, dc, hash, m.Peer.ReceiptPoll, m.Peer.ReceiptTimeout)
				s.Require().NoError(err)
				s.Require().True(receipt.Status, "CCIPReceiverMock deploy on %s reverted", m.Peer.Network)
				s.Require().Eventually(func() bool {
					var h string
					return dc.Call(ctx, rpc.ETHGetCode("code", m.Receiver.String(), rpc.BlockTagLatest, &h)) == nil && h != "0x"
				}, time.Minute, m.Peer.ReceiptPoll, "no code at %s", m.Receiver)
				s.T().Logf("\tdeployed CCIPReceiverMock %s on %s: tx %s (gas %d)", m.Receiver, m.Peer.Network, hash, receipt.GasUsed)
			}
		}
		if m.Plan.Acquire == "drip" {
			data, err := drip.EncodeCall(s.actor)
			s.Require().NoError(err)
			hash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), tx.NewDynamicFeeTxConfigurator(s.actor, types.MustNewAddressFromHex(m.Plan.Token), nil, data).WithGasLimitBuffer(s.LimitBuffer), s.key)
			s.Require().NoError(err)
			receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(receipt.Status, "drip %s reverted: %s", m.Plan.Token, hash)
		}
		if m.Plan.Acquire == "deposit" {
			signed, err := s.wrapped.Deposit(ctx, opts, weth.NewDepositRequest(types.MustNewAddressFromHex(m.Plan.Token), m.Amount))
			s.Require().NoError(err)
			hash, err := signed.Hash()
			s.Require().NoError(err)
			receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(receipt.Status, "deposit %s reverted: %s", m.Plan.Token, hash)
		}

		fee, err := s.router.GetFee(ctx, nil, NewGetFeeRequest(s.addr, m.Peer.Selector, m.Message))
		s.Require().NoError(err)
		approvals := map[string]*big.Int{}
		if m.Amount != nil {
			approvals[strings.ToLower(types.MustNewAddressFromHex(m.Plan.Token).String())] = new(big.Int).Set(m.Amount)
		}
		if !m.Message.PaysNative() {
			key := strings.ToLower(m.Message.FeeToken.String())
			if approvals[key] == nil {
				approvals[key] = new(big.Int)
			}
			approvals[key].Add(approvals[key], new(big.Int).Div(new(big.Int).Mul(fee, big.NewInt(102)), big.NewInt(100)))
			if m.Message.FeeToken.Equal(s.wrap) {
				held, err := s.tokens.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.wrap, s.actor))
				s.Require().NoError(err)
				if held.Cmp(approvals[key]) < 0 {
					signed, err := s.wrapped.Deposit(ctx, opts, weth.NewDepositRequest(s.wrap, new(big.Int).Sub(approvals[key], held)))
					s.Require().NoError(err)
					hash, err := signed.Hash()
					s.Require().NoError(err)
					receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
					s.Require().NoError(err)
					s.Require().True(receipt.Status, "fee wrap reverted: %s", hash)
				}
			}
		}
		for key, value := range approvals {
			signed, err := s.tokens.Approve(ctx, opts, erc20.NewApproveRequest(types.MustNewAddressFromHex(key), s.addr, value))
			s.Require().NoError(err)
			hash, err := signed.Hash()
			s.Require().NoError(err)
			receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(receipt.Status, "approve %s reverted: %s", key, hash)
			s.Require().Eventually(func() bool {
				allowed, err := s.tokens.Allowance(ctx, nil, erc20.NewAllowanceRequest(types.MustNewAddressFromHex(key), s.actor, s.addr))
				return err == nil && allowed.Cmp(value) >= 0
			}, s.ReceiptTimeout, s.ReceiptPollInterval, "approve %s not visible: %s", key, hash)
		}

		var destHead string
		s.Require().NoError(dc.Call(ctx, rpc.ETHBlockNumber("head", &destHead)))
		m.DestFrom, err = encoding.Hex.DecodeUint64(destHead)
		s.Require().NoError(err)
		var pay *big.Int
		if m.Message.PaysNative() {
			pay = new(big.Int).Div(new(big.Int).Mul(fee, big.NewInt(101)), big.NewInt(100))
		}
		signed, err := s.router.CCIPSend(ctx, opts, NewCCIPSendRequest(s.addr, m.Peer.Selector, m.Message, pay))
		s.Require().NoError(err, "send #%d to %s", i, m.Peer.Network)
		m.Hash, err = signed.Hash()
		s.Require().NoError(err)
		m.SentAt = time.Now()
		m.Quoted, m.Paid = fee, pay
		receipt, err := tx.WaitForReceipt(ctx, s.client, m.Hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "ccipSend #%d reverted: %s", i, m.Hash)
		events, err := ExtractCCIPMessagesSent(receipt.Logs)
		s.Require().NoError(err)
		s.Require().Len(events, 1)
		m.Event = events[0]
		s.Require().Equal(m.Peer.Selector, m.Event.DestChainSelector)
		s.Require().True(m.Event.Sender.Equal(s.actor))
		s.Require().Equal(m.Event.MessageID.String(), MessageID(m.Event.EncodedMessage).String(), "messageId is keccak256 of the encoded message")
		m.Decoded, err = DecodeMessageV1(m.Event.EncodedMessage)
		s.Require().NoError(err)
		again, err := EncodeMessageV1(m.Decoded)
		s.Require().NoError(err)
		s.Require().Equal(m.Event.EncodedMessage, again)
		s.Require().Equal(s.ChainSelector, m.Decoded.SourceChainSelector)
		s.Require().Equal(m.Peer.Selector, m.Decoded.DestChainSelector)
		sender, err := EncodeEVMAddress(s.actor)
		s.Require().NoError(err)
		s.Require().Equal(sender, m.Decoded.Sender)
		s.Require().Equal(m.Receiver.Bytes(), m.Decoded.Receiver)
		s.Require().Equal([]byte(m.Plan.Data), m.Decoded.Data)
		if m.Amount != nil {
			s.Require().Len(m.Decoded.TokenTransfer, 1)
			source, err := EncodeEVMAddress(types.MustNewAddressFromHex(m.Plan.Token))
			s.Require().NoError(err)
			s.Require().Equal(source, m.Decoded.TokenTransfer[0].SourceTokenAddress)
			s.Require().Equal(m.Receiver.Bytes(), m.Decoded.TokenTransfer[0].TokenReceiver)
		} else {
			s.Require().Empty(m.Decoded.TokenTransfer)
		}
		m.Sent = true
		s.T().Logf("\t#%d -> %s: tx %s (block %d, gas %d), message %s number %d, quoted fee %s wei, native value sent %v, receiver %s, %d token transfers (amount %s), %d receipts", i, m.Peer.Network, m.Hash, receipt.BlockNumber, receipt.GasUsed, &m.Event.MessageID, m.Decoded.MessageNumber, m.Quoted, m.Paid, m.Receiver, len(m.Decoded.TokenTransfer), m.Amount, len(m.Event.Receipts))
	}
	s.T().Logf("summary: every planned message was sent, its id is keccak256(encodedMessage) and the encoding round-trips through MessageV1")
}

func (s *RouterSuite) Test07Delivery() {
	sent := 0
	for i := range s.sends {
		if s.sends[i].Sent {
			sent++
		}
	}
	if !s.Write || sent == 0 {
		s.T().Skip("write flow is off or no send was verified")
	}
	ctx := s.T().Context()
	received := abi.NewEvent("MessageReceived", []abi.EventParam{{Type: abi.Bytes32, Indexed: true}, {Type: abi.Uint64, Indexed: true}, {Type: abi.Address}, {Type: abi.Bytes}, {Type: abi.Address}, {Type: abi.Uint256}}, false)
	var wg sync.WaitGroup
	for i := range s.sends {
		if !s.sends[i].Sent {
			continue
		}
		wg.Go(func() {
			m := &s.sends[i]
			dc := rpc.NewClient(m.Peer.RPCURL, rpc.WithRetry(8, rpc.ExponentialBackoff(2*time.Second, 30*time.Second)))
			if len(m.Decoded.OffRampAddress) != types.AddressLength {
				m.Err = fmt.Errorf("message offRampAddress is %d bytes, not %d", len(m.Decoded.OffRampAddress), types.AddressLength)
				return
			}
			m.OffRamp = types.NewAddressFromBytes(m.Decoded.OffRampAddress)
			allowed, err := NewRouterReader(dc).IsOffRamp(ctx, nil, NewIsOffRampRequest(types.MustNewAddressFromHex(m.Peer.RouterHex), s.ChainSelector, m.OffRamp))
			if err != nil {
				m.Err = err
				return
			}
			m.Allowed = allowed
			deadline := m.SentAt.Add(s.DeliveryTimeout)
			wait := func() bool {
				select {
				case <-ctx.Done():
					return false
				case <-time.After(s.PollInterval):
					return time.Now().Before(deadline)
				}
			}
			reader := NewOffRampReader(dc)
			req := NewMessageIDRequest(m.OffRamp, &m.Event.MessageID)
			var lastErr error
			for m.State != ExecutionStateSuccess && m.State != ExecutionStateFailure && wait() {
				state, err := reader.GetExecutionState(ctx, nil, req)
				if err != nil {
					lastErr = err
					continue
				}
				m.State = state
			}
			m.Elapsed = time.Since(m.SentAt)
			if m.State != ExecutionStateSuccess {
				m.Err = fmt.Errorf("state %s after %s, last lookup error %v", m.State, m.Elapsed.Round(time.Second), lastErr)
				return
			}
			var hi uint64
			for seen := false; !seen; {
				if time.Now().After(deadline) || ctx.Err() != nil {
					m.Err = fmt.Errorf("SUCCESS seen at latest but no head read it before the delivery deadline, last head %d", hi)
					return
				}
				var headHex string
				if err := dc.Call(ctx, rpc.ETHBlockNumber("head", &headHex)); err != nil {
					m.Err = err
					return
				}
				head, err := encoding.Hex.DecodeUint64(headHex)
				if err != nil {
					m.Err = err
					return
				}
				state, err := reader.GetExecutionState(ctx, bind.NewCallOptions().WithBlock(headHex), req)
				if err != nil {
					m.Err = err
					return
				}
				hi, seen = head, state == ExecutionStateSuccess
				if !seen {
					wait()
				}
			}
			lo := m.DestFrom
			for lo < hi {
				mid := lo + (hi-lo)/2
				state, err := reader.GetExecutionState(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(mid)), req)
				if err != nil {
					m.Err = err
					return
				}
				if state == ExecutionStateSuccess {
					hi = mid
				} else {
					lo = mid + 1
				}
			}
			searched := lo
			found := false
			for rescan := time.Now().Add(5 * time.Minute); !found; {
				for from := searched; from <= hi && !found; from += 10 {
					var hits []core.Log
					if err := dc.Call(ctx, rpc.ETHGetLogs("logs", rpc.NewLogFilter().WithFromBlock(encoding.Hex.EncodeUint64(from)).WithToBlock(encoding.Hex.EncodeUint64(min(from+9, hi))).WithAddresses(m.OffRamp).WithTopic(3, &m.Event.MessageID), &hits)); err != nil {
						m.Err = err
						return
					}
					for k := range hits {
						changes, err := ExtractExecutionStateChanges(hits[k : k+1])
						if err != nil {
							m.Err = err
							return
						}
						if len(changes) == 1 && changes[0].MessageID == m.Event.MessageID && changes[0].State == ExecutionStateSuccess {
							lo, found = hits[k].BlockNumber, true
						}
					}
				}
				if found {
					break
				}
				if time.Now().After(rescan) {
					m.Err = fmt.Errorf("no SUCCESS ExecutionStateChanged log from block %d to %d although the state read SUCCESS from block %d", searched, hi, lo)
					return
				}
				select {
				case <-ctx.Done():
					m.Err = ctx.Err()
					return
				case <-time.After(s.PollInterval):
				}
			}
			m.Shifted = lo - searched
			m.DoneBlock = lo
			var logs []core.Log
			at := encoding.Hex.EncodeUint64(lo)
			if err := dc.Call(ctx, rpc.ETHGetLogs("logs", rpc.NewLogFilter().WithFromBlock(at).WithToBlock(at).WithAddresses(m.OffRamp, m.Receiver), &logs)); err != nil {
				m.Err = err
				return
			}
			changes, err := ExtractExecutionStateChanges(logs)
			if err != nil {
				m.Err = err
				return
			}
			found = false
			for j := range changes {
				if changes[j].MessageID == m.Event.MessageID {
					found = changes[j].State == ExecutionStateSuccess && changes[j].SourceChainSelector == s.ChainSelector && changes[j].MessageNumber == m.Decoded.MessageNumber
				}
			}
			for k := range logs {
				if logs[k].Address.Equal(m.OffRamp) && len(logs[k].Topics) == 4 && logs[k].Topics[3] == m.Event.MessageID {
					m.DoneTx = *logs[k].TxHash
				}
			}
			if !found {
				m.Err = fmt.Errorf("no matching SUCCESS ExecutionStateChanged in block %d", lo)
				return
			}
			if !m.Plan.ToReceiver {
				return
			}
			for k := range logs {
				if !logs[k].Address.Equal(m.Receiver) || len(logs[k].Topics) != 3 || !received.Matches(logs[k].Topics[0].Array()) || logs[k].Topics[1] != m.Event.MessageID {
					continue
				}
				vals, err := received.Decode(abi.TopicsFromHashes(logs[k].Topics), logs[k].Data)
				if err != nil {
					m.Err = err
					return
				}
				if vals[1].(uint64) != s.ChainSelector || !vals[2].(*types.Address).Equal(s.actor) || string(vals[3].([]byte)) != m.Plan.Data {
					m.Err = fmt.Errorf("MessageReceived %v does not match the sent message", vals)
					return
				}
				if m.Amount != nil && (vals[5].(*big.Int).Cmp(m.Amount) != 0 || vals[4].(*types.Address).IsZero()) {
					m.Err = fmt.Errorf("MessageReceived token %s amount %s, not %s", vals[4], vals[5], m.Amount)
				}
				return
			}
			m.Err = fmt.Errorf("no MessageReceived from %s in block %d", m.Receiver, lo)
		})
	}
	wg.Wait()

	s.T().Logf("CCIP Router %s Test07Delivery Result", s.addr)
	for i := range s.sends {
		m := &s.sends[i]
		if !m.Sent {
			s.T().Logf("\t#%d -> %s: not sent or not verified, tx %v", i, m.Peer.Network, m.Hash)
			continue
		}
		s.T().Logf("\t#%d -> %s: %s %s after %s, OffRamp %s (router allows it now: %t), block %d (%d after the first SUCCESS state read), tx %s, err %v", i, m.Peer.Network, &m.Event.MessageID, m.State, m.Elapsed.Round(time.Second), m.OffRamp, m.Allowed, m.DoneBlock, m.Shifted, &m.DoneTx, m.Err)
	}
	for i := range s.sends {
		if s.sends[i].Sent {
			s.Require().NoError(s.sends[i].Err, "message #%d to %s", i, s.sends[i].Peer.Network)
		}
	}
	s.T().Logf("summary: every message reached SUCCESS on its destination OffRamp, matched by id, source selector and message number; receiver contracts saw the sent sender, data and amount")
}
