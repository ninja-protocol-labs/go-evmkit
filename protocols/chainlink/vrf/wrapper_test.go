package vrf

import (
	"context"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/chainlink/link"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type WrapperSuite struct {
	suite.Suite

	RPCURL              string
	ChainID             int
	Write               bool
	EOAFailures         bool
	PrivateKeyHex       string
	LINKHex             string
	CoordinatorHex      string
	WrapperHex          string
	NicksFactoryHex     string
	NativeSymbol        string
	NativeDecimals      int
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	FulfillTimeout      time.Duration
	LimitBuffer         uint64
	CallbackGasLimit    uint32
	NumWords            uint32
	Confirmations       uint16

	client      rpc.Client
	wrap        *Wrapper
	coord       *Coordinator
	lt          *link.LinkToken
	opts        *bind.CallOptions
	head        uint64
	coordinator *types.Address
	wrapper     *types.Address
	token       *types.Address
	wrapperSub  *big.Int
	stranger    *types.Address
	rich        *rpc.StateOverride
	nd          uint8

	key    *types.PrivateKey
	actor  *types.Address
	mock   *types.Address
	feeCap *big.Int
	tipCap *big.Int

	startNative *big.Int
	startLink   *big.Int
	paid        [2]*big.Int
	charged     [2]*big.Int

	txs []vrfTx
}

func TestWrapperSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Chainlink.VRF.Wrapper == "" {
		t.Skip("testenv: no Chainlink VRF v2.5 wrapper configured for this network")
	}

	suite.Run(t, &WrapperSuite{
		RPCURL:              c.RPCURL,
		ChainID:             c.Constant.ChainID,
		Write:               c.Constant.ChainID == 421614 && c.ActorPrivateKeyHex != "",
		EOAFailures:         false,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		LINKHex:             c.Addresses.Protocol.Chainlink.LINK,
		CoordinatorHex:      c.Addresses.Protocol.Chainlink.VRF.Coordinator,
		WrapperHex:          c.Addresses.Protocol.Chainlink.VRF.Wrapper,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      max(c.Constant.ReceiptTimeout, 3*time.Minute),
		FulfillTimeout:      5 * time.Minute,
		LimitBuffer:         130,
		CallbackGasLimit:    200_000,
		NumWords:            2,
		Confirmations:       1,
	})
}

func (s *WrapperSuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.wrap = NewWrapper(s.client)
	s.coord = NewCoordinator(s.client)
	s.lt = link.New(s.client)
	s.nd = uint8(s.NativeDecimals)

	var head string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHBlockNumber("head", &head)))
	n, err := strconv.ParseUint(head, 0, 64)
	s.Require().NoError(err)
	s.head = n
	s.opts = bind.NewCallOptions().WithBlock(head)
	s.coordinator = types.MustNewAddressFromHex(s.CoordinatorHex)
	s.wrapper = types.MustNewAddressFromHex(s.WrapperHex)
	s.token = types.MustNewAddressFromHex(s.LINKHex)
	s.wrapperSub, err = s.wrap.GetSubscriptionID(ctx, s.opts, NewWrapperRequest(s.wrapper))
	s.Require().NoError(err)
	cfg, err := s.coord.GetConfig(ctx, s.opts, NewCoordinatorRequest(s.coordinator))
	s.Require().NoError(err)
	s.Confirmations = max(s.Confirmations, cfg.MinimumRequestConfirmations)
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.stranger = core.PubkeyToAddress(strangerKey.PublicKey())
	s.rich = rpc.NewStateOverride().WithBalance(s.stranger, new(big.Int).Exp(big.NewInt(10), big.NewInt(24), nil))

	s.T().Logf("==================== Chainlink VRFV2PlusWrapper: chain %d ====================", s.ChainID)
	s.T().Logf("Wrapper %s (subscription %s) on coordinator %s, LINK %s at block %d", s.wrapper, s.wrapperSub, s.coordinator, s.token, s.head)

	if !s.Write {
		s.T().Logf("Write flow off: it runs on Arbitrum Sepolia with an actor key only")
		return
	}
	if err := bind.CheckChainID(ctx, s.client, uint64(s.ChainID)); err != nil {
		s.T().Errorf("write plan for %s targets chain %d: %v; writes are skipped before any transaction", s.wrapper, s.ChainID, err)
		s.Write = false
		return
	}
	for i := range 2 {
		s.paid[i], s.charged[i] = big.NewInt(0), big.NewInt(0)
	}
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actor = core.PubkeyToAddress(s.key.PublicKey())

	var priceHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGasPrice("price", &priceHex)))
	price, err := encoding.Hex.DecodeBig(priceHex)
	s.Require().NoError(err)
	s.feeCap = new(big.Int).Add(new(big.Int).Mul(price, big.NewInt(2)), big.NewInt(1))
	s.tipCap = new(big.Int).Div(price, big.NewInt(4))
	nativePrice, err := s.wrap.EstimateRequestPriceNative(ctx, s.opts, NewEstimateRequestPriceRequest(s.wrapper, s.CallbackGasLimit, s.NumWords, s.feeCap))
	s.Require().NoError(err)
	linkPrice, err := s.wrap.EstimateRequestPrice(ctx, s.opts, NewEstimateRequestPriceRequest(s.wrapper, s.CallbackGasLimit, s.NumWords, s.feeCap))
	s.Require().NoError(err)

	var nativeHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("native", s.actor.String(), rpc.BlockTagLatest, &nativeHex)))
	s.startNative, err = encoding.Hex.DecodeBig(nativeHex)
	s.Require().NoError(err)
	s.startLink, err = s.lt.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.token, s.actor))
	s.Require().NoError(err)
	requests := int64(2)
	if s.EOAFailures {
		requests = 4
	}
	needNative := new(big.Int).Add(new(big.Int).Mul(nativePrice, big.NewInt(requests)), new(big.Int).Mul(s.feeCap, big.NewInt(3_000_000)))
	needLink := new(big.Int).Mul(linkPrice, big.NewInt(requests))
	s.Require().GreaterOrEqual(s.startNative.Cmp(needNative), 0, "actor holds %s native wei, needs %s", s.startNative, needNative)
	s.Require().GreaterOrEqual(s.startLink.Cmp(needLink), 0, "actor holds %s LINK wei, needs %s", s.startLink, needLink)

	nativeText, _ := ops.FormatUnits(s.startNative, s.nd)
	linkText, _ := ops.FormatUnits(s.startLink, 18)
	nativePriceText, _ := ops.FormatUnits(nativePrice, s.nd)
	linkPriceText, _ := ops.FormatUnits(linkPrice, 18)
	feeCapText, _ := ops.FormatGwei(s.feeCap)
	s.T().Logf("Write as actor %s, direct funding price at fee cap %s gwei: %s %s or %s LINK per request", s.actor, feeCapText, nativePriceText, s.NativeSymbol, linkPriceText)
	if s.EOAFailures {
		s.T().Logf("Plan: deploy a consumer, request through the wrapper from the consumer and from the actor EOA with native and LINK; the 2 EOA requests are paid (about %s %s and %s LINK) and their callbacks fail on purpose", nativePriceText, s.NativeSymbol, linkPriceText)
	} else {
		s.T().Logf("Plan: deploy a consumer and request through the wrapper from it with native and LINK; the paid EOA failure cases are off (EOAFailures)")
	}
	s.T().Logf("Start balances")
	s.T().Logf("\t%-6s %s", s.NativeSymbol, nativeText)
	s.T().Logf("\t%-6s %s (%s)", "LINK", linkText, s.token)
}

func (s *WrapperSuite) Test01Config() {
	ctx := s.T().Context()
	req := NewWrapperRequest(s.wrapper)
	version, err := s.wrap.TypeAndVersion(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().True(strings.HasPrefix(version, "VRFV2PlusWrapper "), version)
	coordinator, err := s.wrap.GetCoordinator(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().True(coordinator.Equal(s.coordinator), "wrapper coordinator %s", coordinator)
	token, err := s.wrap.GetLink(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().True(token.Equal(s.token), "wrapper LINK %s", token)
	feed, err := s.wrap.GetLinkNativeFeed(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().False(feed.IsZero())
	configured, err := s.wrap.IsConfigured(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().True(configured)
	disabled, err := s.wrap.IsDisabled(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().False(disabled)
	owner, err := s.wrap.GetOwner(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().False(owner.IsZero())
	size, err := s.wrap.GetFulfillmentTxSize(ctx, s.opts, req)
	s.Require().NoError(err)
	last, err := s.wrap.GetLastRequestID(ctx, s.opts, req)
	s.Require().NoError(err)

	cfg, err := s.wrap.GetConfig(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().Positive(cfg.FallbackWeiPerUnitLink.Sign())
	s.Require().Positive(cfg.MaxNumWords)
	s.Require().GreaterOrEqual(uint32(cfg.MaxNumWords), s.NumWords)
	key, err := s.coord.GetProvingKey(ctx, s.opts, NewProvingKeyRequest(s.coordinator, cfg.KeyHash))
	s.Require().NoError(err)
	s.Require().True(key.Exists, "wrapper gas lane %s is not registered", cfg.KeyHash)

	sub, err := s.coord.GetSubscription(ctx, s.opts, NewSubscriptionRequest(s.coordinator, s.wrapperSub))
	s.Require().NoError(err)
	listed := false
	for i := range sub.Consumers {
		listed = listed || sub.Consumers[i].Equal(s.wrapper)
	}
	s.Require().True(listed, "wrapper is not a consumer of its subscription %s", s.wrapperSub)
	callback, err := s.wrap.GetCallback(ctx, s.opts, NewRequestIDRequest(s.wrapper, big.NewInt(1)))
	s.Require().NoError(err)
	s.Require().True(callback.CallbackAddress.IsZero())

	s.T().Logf("VRFV2PlusWrapper %s Test01Config Result", s.wrapper)
	s.T().Logf("\t%s, coordinator %s, LINK %s, feed %s, owner %s, configured %t, disabled %t", version, coordinator, token, feed, owner, configured, disabled)
	s.T().Logf("\tconfig: fallback %s wei per LINK, staleness %ds, flat fee native %d ppm (LINK discount %d), wrapper overhead %d, coordinator overhead native %d LINK %d per word %d, premium native %d%% LINK %d%%, max words %d", cfg.FallbackWeiPerUnitLink, cfg.StalenessSeconds, cfg.FulfillmentFlatFeeNativePPM, cfg.FulfillmentFlatFeeLinkDiscountPPM, cfg.WrapperGasOverhead, cfg.CoordinatorGasOverheadNative, cfg.CoordinatorGasOverheadLink, cfg.CoordinatorGasOverheadPerWord, cfg.WrapperNativePremiumPercentage, cfg.WrapperLinkPremiumPercentage, cfg.MaxNumWords)
	s.T().Logf("\tgas lane %s max gas %d, fulfillment tx size %d bytes, last LINK request %s", cfg.KeyHash, key.MaxGas, size, last)
	s.T().Logf("\tsubscription %s: owner %s, %s LINK wei, %s native wei, %d requests, %d consumers", s.wrapperSub, sub.Owner, sub.Balance, sub.NativeBalance, sub.ReqCount, len(sub.Consumers))
	s.T().Logf("summary: the wrapper points at the testenv coordinator and LINK, is configured and enabled and consumes its own subscription")
}

func (s *WrapperSuite) Test02RequestPrices() {
	ctx := s.T().Context()
	var priceHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGasPrice("price", &priceHex)))
	price, err := encoding.Hex.DecodeBig(priceHex)
	s.Require().NoError(err)
	double := new(big.Int).Mul(price, big.NewInt(2))

	native, err := s.wrap.EstimateRequestPriceNative(ctx, s.opts, NewEstimateRequestPriceRequest(s.wrapper, s.CallbackGasLimit, s.NumWords, price))
	s.Require().NoError(err)
	nativeDouble, err := s.wrap.EstimateRequestPriceNative(ctx, s.opts, NewEstimateRequestPriceRequest(s.wrapper, s.CallbackGasLimit, s.NumWords, double))
	s.Require().NoError(err)
	nativeMore, err := s.wrap.EstimateRequestPriceNative(ctx, s.opts, NewEstimateRequestPriceRequest(s.wrapper, 2*s.CallbackGasLimit, s.NumWords, price))
	s.Require().NoError(err)
	nativeZero, err := s.wrap.CalculateRequestPriceNative(ctx, s.opts, NewRequestPriceRequest(s.wrapper, s.CallbackGasLimit, s.NumWords))
	s.Require().NoError(err)
	linkPrice, err := s.wrap.EstimateRequestPrice(ctx, s.opts, NewEstimateRequestPriceRequest(s.wrapper, s.CallbackGasLimit, s.NumWords, price))
	s.Require().NoError(err)
	linkDouble, err := s.wrap.EstimateRequestPrice(ctx, s.opts, NewEstimateRequestPriceRequest(s.wrapper, s.CallbackGasLimit, s.NumWords, double))
	s.Require().NoError(err)
	linkZero, err := s.wrap.CalculateRequestPrice(ctx, s.opts, NewRequestPriceRequest(s.wrapper, s.CallbackGasLimit, s.NumWords))
	s.Require().NoError(err)

	s.Require().Positive(native.Sign())
	s.Require().Positive(linkPrice.Sign())
	s.Require().GreaterOrEqual(nativeDouble.Cmp(native), 0)
	s.Require().GreaterOrEqual(nativeMore.Cmp(native), 0)
	s.Require().LessOrEqual(nativeZero.Cmp(native), 0, "eth_call runs at gas price 0, so calculate never exceeds the estimate")
	s.Require().GreaterOrEqual(linkDouble.Cmp(linkPrice), 0)
	s.Require().LessOrEqual(linkZero.Cmp(linkPrice), 0)

	priceText, _ := ops.FormatGwei(price)
	nativeText, _ := ops.FormatUnits(native, s.nd)
	nativeDoubleText, _ := ops.FormatUnits(nativeDouble, s.nd)
	nativeMoreText, _ := ops.FormatUnits(nativeMore, s.nd)
	nativeZeroText, _ := ops.FormatUnits(nativeZero, s.nd)
	linkText, _ := ops.FormatUnits(linkPrice, 18)
	linkDoubleText, _ := ops.FormatUnits(linkDouble, 18)
	linkZeroText, _ := ops.FormatUnits(linkZero, 18)
	s.T().Logf("VRFV2PlusWrapper %s Test02RequestPrices Result", s.wrapper)
	s.T().Logf("\tgas price %s gwei, callback gas %d, %d words", priceText, s.CallbackGasLimit, s.NumWords)
	s.T().Logf("\t%-6s at gas price %-24s at twice %-24s twice the callback gas %-24s at 0 %s", s.NativeSymbol, nativeText, nativeDoubleText, nativeMoreText, nativeZeroText)
	s.T().Logf("\t%-6s at gas price %-24s at twice %-24s at 0 %s", "LINK", linkText, linkDoubleText, linkZeroText)
	s.T().Logf("summary: prices are positive and never fall when the gas price or callback gas rises")
}

func (s *WrapperSuite) Test03RevertSentinels() {
	ctx := s.T().Context()
	cfg, err := s.wrap.GetConfig(ctx, s.opts, NewWrapperRequest(s.wrapper))
	s.Require().NoError(err)
	s.T().Logf("VRFV2PlusWrapper %s Test03RevertSentinels Result", s.wrapper)

	err = s.wrap.CheckPaymentMode(ctx, s.opts, NewCheckPaymentModeRequest(s.wrapper, EncodeExtraArgsV1(true), true))
	s.Require().ErrorIs(err, ErrNativePaymentInOnTokenTransfer)
	s.T().Logf("\tcheckPaymentMode(native, LINK mode): %v", err)
	err = s.wrap.CheckPaymentMode(ctx, s.opts, NewCheckPaymentModeRequest(s.wrapper, EncodeExtraArgsV1(false), false))
	s.Require().ErrorIs(err, ErrLinkPaymentInRequestRandomWordsInNative)
	s.T().Logf("\tcheckPaymentMode(LINK, native mode): %v", err)
	s.Require().NoError(s.wrap.CheckPaymentMode(ctx, s.opts, NewCheckPaymentModeRequest(s.wrapper, nil, true)))
	s.Require().NoError(s.wrap.CheckPaymentMode(ctx, s.opts, NewCheckPaymentModeRequest(s.wrapper, EncodeExtraArgsV1(true), false)))

	rich := bind.NewCallOptions().WithFrom(s.stranger).WithBlock(s.opts.Block).WithStateOverride(s.rich)
	id, err := s.wrap.CallRequestRandomWordsInNative(ctx, rich, NewRequestRandomWordsInNativeRequest(s.wrapper, s.CallbackGasLimit, s.Confirmations, uint32(cfg.MaxNumWords)+1, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)))
	s.Require().Nil(id)
	s.Require().ErrorIs(err, ErrNumWordsTooHigh)
	s.T().Logf("\trequestRandomWordsInNative with %d words: %v", uint32(cfg.MaxNumWords)+1, err)

	free, err := s.wrap.CalculateRequestPriceNative(ctx, s.opts, NewRequestPriceRequest(s.wrapper, s.CallbackGasLimit, s.NumWords))
	s.Require().NoError(err)
	if free.Sign() > 0 {
		id, err = s.wrap.CallRequestRandomWordsInNative(ctx, rich, NewRequestRandomWordsInNativeRequest(s.wrapper, s.CallbackGasLimit, s.Confirmations, s.NumWords, new(big.Int).Sub(free, big.NewInt(1))))
		s.Require().Nil(id)
		s.Require().ErrorIs(err, ErrFeeTooLow)
		s.T().Logf("\trequestRandomWordsInNative paying 1 wei under the gas price 0 price %s: %v", free, err)
	} else {
		s.T().Logf("\trequestRandomWordsInNative fee check skipped: the price at gas price 0 is 0")
	}

	id, err = s.wrap.CallRequestRandomWordsInNative(ctx, rich, NewRequestRandomWordsInNativeRequest(s.wrapper, s.CallbackGasLimit, s.Confirmations, s.NumWords, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)))
	s.Require().NoError(err)
	s.Require().Positive(id.Sign())
	s.T().Logf("\trequestRandomWordsInNative paying 1 %s simulates request id %s", s.NativeSymbol, id)
	s.T().Logf("summary: wrapper payment mode errors and require strings map to their sentinels and an overpaid request simulates")
}

func (s *WrapperSuite) Test04DeployConsumer() {
	if !s.Write {
		s.T().Skip("write flow is off")
	}
	ctx := s.T().Context()
	factory := types.MustNewAddressFromHex(s.NicksFactoryHex)
	code, err := encoding.Hex.Decode(testenv.VRFConsumerMockByteCodeHex)
	s.Require().NoError(err)
	salt := core.Keccak256(fmt.Appendf(nil, "go-evmkit-vrf-wrapper-consumer-%d-%d", s.head, time.Now().UnixNano()))
	deployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(code, abi.NewTypes(abi.Address, abi.Address), []any{s.coordinator, s.wrapper}), [32]byte(salt.Bytes()))
	deployer := deploy.NewNicksDeployer(s.client)
	signed, err := deployer.Deploy(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), deploy.NewCreate2Request(factory, deployment))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "VRFConsumerMock deploy reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.txs = append(s.txs, vrfTx{Step: "deploy VRFConsumerMock", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
	s.mock, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, deployment))
	s.Require().NoError(err)
	s.Require().Eventually(func() bool {
		var codeHex string
		if err := s.client.Call(ctx, rpc.ETHGetCode("code", s.mock.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
			return false
		}
		return codeHex != "0x"
	}, 20*time.Second, s.ReceiptPollInterval, "no code at %s", s.mock)
	linkData, err := abi.NewFunction("link", nil, abi.NewTypes(abi.Address)).EncodeCall()
	s.Require().NoError(err)
	raw, err := bind.Call(ctx, s.client, nil, s.mock, linkData)
	s.Require().NoError(err)
	token, err := DecodeAddress(raw)
	s.Require().NoError(err)
	s.Require().True(token.Equal(s.token), "consumer LINK %s", token)

	s.T().Logf("VRFV2PlusWrapper %s Test04DeployConsumer Result", s.wrapper)
	s.T().Logf("\tTx: %s (block %d, gas used %d), VRFConsumerMock %s, salt %s", hash, receipt.BlockNumber, receipt.GasUsed, s.mock, salt)
	s.T().Logf("summary: the consumer reads LINK from the wrapper")
}

func (s *WrapperSuite) Test05NativeRequestFromConsumer() {
	if !s.Write || s.mock == nil {
		s.T().Skip("write flow is off or no consumer")
	}
	ctx := s.T().Context()
	value, err := s.wrap.EstimateRequestPriceNative(ctx, nil, NewEstimateRequestPriceRequest(s.wrapper, s.CallbackGasLimit, s.NumWords, s.feeCap))
	s.Require().NoError(err)
	data, err := abi.NewFunction("requestDirectNative", abi.NewTypes(abi.Uint32, abi.Uint16, abi.Uint32), nil).EncodeCall(s.CallbackGasLimit, s.Confirmations, s.NumWords)
	s.Require().NoError(err)
	hash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), tx.NewDynamicFeeTxConfigurator(s.actor, s.mock, value, data).WithGasLimitBuffer(s.LimitBuffer).WithGasFeeCap(s.feeCap).WithGasTipCap(s.tipCap), s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "requestDirectNative reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.txs = append(s.txs, vrfTx{Step: "consumer request (native)", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
	s.paid[0].Add(s.paid[0], value)

	requested, err := ExtractRandomWordsRequests(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(requested, 1)
	s.Require().Zero(requested[0].SubID.Cmp(s.wrapperSub))
	s.Require().True(requested[0].Sender.Equal(s.wrapper))
	s.Require().Greater(requested[0].CallbackGasLimit, s.CallbackGasLimit)
	native, err := DecodeExtraArgsV1(requested[0].ExtraArgs)
	s.Require().NoError(err)
	s.Require().True(native)
	id := requested[0].RequestID
	callback, err := s.wrap.GetCallback(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewRequestIDRequest(s.wrapper, id))
	s.Require().NoError(err)
	s.Require().True(callback.CallbackAddress.Equal(s.mock))
	s.Require().Equal(s.CallbackGasLimit, callback.CallbackGasLimit)
	s.Require().Equal(receipt.EffectiveGasPrice.Uint64(), callback.RequestGasPrice)

	fulfilledTopic := core.Keccak256([]byte(randomWordsFulfilledEvent.Signature()))
	idTopic := types.NewHashFromBytes(id.FillBytes(make([]byte, 32)))
	var fulfilled []RandomWordsFulfilledEvent
	var logs []core.Log
	from := receipt.BlockNumber
	s.Require().Eventually(func() bool {
		open, e := s.coord.GetRequestCommitment(ctx, bind.NewCallOptions(), NewRequestIDRequest(s.coordinator, id))
		if e != nil || !open.IsZero() {
			return false
		}
		var headHex string
		if err := s.client.Call(ctx, rpc.ETHBlockNumber("head", &headHex)); err != nil {
			return false
		}
		head, e := encoding.Hex.DecodeUint64(headHex)
		if e != nil {
			return false
		}
		for n := 0; n < 4 && from <= head; n++ {
			filter := rpc.NewLogFilter().WithFromBlock(encoding.Hex.EncodeUint64(from)).WithToBlock(encoding.Hex.EncodeUint64(min(from+9, head))).WithAddresses(s.coordinator).WithTopic(0, fulfilledTopic).WithTopic(1, idTopic)
			if err := s.client.Call(ctx, rpc.ETHGetLogs("logs", filter, &logs)); err != nil {
				return false
			}
			if len(logs) > 0 {
				fulfilled, err = ExtractRandomWordsFulfillments(logs)
				return err == nil && len(fulfilled) == 1
			}
			from += 10
		}
		if from > head {
			from = receipt.BlockNumber
		}
		return false
	}, s.FulfillTimeout, 3*time.Second, "request %s not fulfilled", id)
	s.Require().Zero(fulfilled[0].SubID.Cmp(s.wrapperSub))
	s.Require().True(fulfilled[0].NativePayment)
	s.Require().True(fulfilled[0].Success)
	s.charged[0].Add(s.charged[0], fulfilled[0].Payment)

	done := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(logs[0].BlockNumber))
	callback, err = s.wrap.GetCallback(ctx, done, NewRequestIDRequest(s.wrapper, id))
	s.Require().NoError(err)
	s.Require().True(callback.CallbackAddress.IsZero())
	getWords := abi.NewFunction("getRandomWords", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Slice(abi.Uint256)))
	wordsData, err := getWords.EncodeCall(id)
	s.Require().NoError(err)
	raw, err := bind.Call(ctx, s.client, done, s.mock, wordsData)
	s.Require().NoError(err)
	vals, err := getWords.DecodeReturn(raw)
	s.Require().NoError(err)
	words := vals[0].([]any)
	s.Require().Len(words, int(s.NumWords))
	for i := range words {
		packed, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), fulfilled[0].OutputSeed, big.NewInt(int64(i)))
		s.Require().NoError(err)
		s.Require().Zero(new(big.Int).SetBytes(core.Keccak256(packed).Bytes()).Cmp(words[i].(*big.Int)))
	}
	var fulfillReceipt core.Receipt
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetTransactionReceipt("receipt", logs[0].TxHash.String(), &fulfillReceipt)))
	failures, err := ExtractWrapperFulfillmentFailures(fulfillReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(failures)

	valueText, _ := ops.FormatUnits(value, s.nd)
	paymentText, _ := ops.FormatUnits(fulfilled[0].Payment, s.nd)
	s.T().Logf("VRFV2PlusWrapper %s Test05NativeRequestFromConsumer Result", s.wrapper)
	s.T().Logf("\tTx: %s (block %d, gas used %d), paid %s %s to the wrapper", hash, receipt.BlockNumber, receipt.GasUsed, valueText, s.NativeSymbol)
	s.T().Logf("\tRandomWordsRequested: id %s on wrapper subscription %s with %d callback gas (wrapper overhead added)", id, requested[0].SubID, requested[0].CallbackGasLimit)
	s.T().Logf("\tRandomWordsFulfilled: tx %s (block %d), wrapper subscription charged %s %s", logs[0].TxHash, logs[0].BlockNumber, paymentText, s.NativeSymbol)
	for i := range words {
		s.T().Logf("\tword %d: %s", i, words[i])
	}
	s.T().Logf("summary: the wrapper billed its own subscription and called the consumer back with keccak256(outputSeed, i) words")
}

func (s *WrapperSuite) Test06LinkRequestFromConsumer() {
	if !s.Write || s.mock == nil {
		s.T().Skip("write flow is off or no consumer")
	}
	ctx := s.T().Context()
	amount, err := s.wrap.EstimateRequestPrice(ctx, nil, NewEstimateRequestPriceRequest(s.wrapper, s.CallbackGasLimit, s.NumWords, s.feeCap))
	s.Require().NoError(err)
	data, err := EncodeWrapperLinkRequest(s.CallbackGasLimit, s.Confirmations, s.NumWords, EncodeExtraArgsV1(false))
	s.Require().NoError(err)
	signed, err := s.lt.TransferAndCall(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer).WithGasFeeCap(s.feeCap).WithGasTipCap(s.tipCap)), link.NewTransferAndCallRequest(s.token, s.mock, amount, data))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "LINK transferAndCall to the consumer reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.txs = append(s.txs, vrfTx{Step: "consumer request (LINK)", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
	s.paid[1].Add(s.paid[1], amount)

	transfers, err := link.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 2)
	s.Require().True(transfers[0].To.Equal(s.mock))
	s.Require().True(transfers[1].From.Equal(s.mock))
	s.Require().True(transfers[1].To.Equal(s.wrapper))
	s.Require().Equal(data, transfers[1].Data)
	requested, err := ExtractRandomWordsRequests(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(requested, 1)
	s.Require().Zero(requested[0].SubID.Cmp(s.wrapperSub))
	s.Require().True(requested[0].Sender.Equal(s.wrapper))
	native, err := DecodeExtraArgsV1(requested[0].ExtraArgs)
	s.Require().NoError(err)
	s.Require().False(native)
	id := requested[0].RequestID
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	last, err := s.wrap.GetLastRequestID(ctx, at, NewWrapperRequest(s.wrapper))
	s.Require().NoError(err)
	s.Require().Zero(last.Cmp(id))
	callback, err := s.wrap.GetCallback(ctx, at, NewRequestIDRequest(s.wrapper, id))
	s.Require().NoError(err)
	s.Require().True(callback.CallbackAddress.Equal(s.mock))

	fulfilledTopic := core.Keccak256([]byte(randomWordsFulfilledEvent.Signature()))
	idTopic := types.NewHashFromBytes(id.FillBytes(make([]byte, 32)))
	var fulfilled []RandomWordsFulfilledEvent
	var logs []core.Log
	from := receipt.BlockNumber
	s.Require().Eventually(func() bool {
		open, e := s.coord.GetRequestCommitment(ctx, bind.NewCallOptions(), NewRequestIDRequest(s.coordinator, id))
		if e != nil || !open.IsZero() {
			return false
		}
		var headHex string
		if err := s.client.Call(ctx, rpc.ETHBlockNumber("head", &headHex)); err != nil {
			return false
		}
		head, e := encoding.Hex.DecodeUint64(headHex)
		if e != nil {
			return false
		}
		for n := 0; n < 4 && from <= head; n++ {
			filter := rpc.NewLogFilter().WithFromBlock(encoding.Hex.EncodeUint64(from)).WithToBlock(encoding.Hex.EncodeUint64(min(from+9, head))).WithAddresses(s.coordinator).WithTopic(0, fulfilledTopic).WithTopic(1, idTopic)
			if err := s.client.Call(ctx, rpc.ETHGetLogs("logs", filter, &logs)); err != nil {
				return false
			}
			if len(logs) > 0 {
				fulfilled, err = ExtractRandomWordsFulfillments(logs)
				return err == nil && len(fulfilled) == 1
			}
			from += 10
		}
		if from > head {
			from = receipt.BlockNumber
		}
		return false
	}, s.FulfillTimeout, 3*time.Second, "request %s not fulfilled", id)
	s.Require().Zero(fulfilled[0].SubID.Cmp(s.wrapperSub))
	s.Require().False(fulfilled[0].NativePayment)
	s.Require().True(fulfilled[0].Success)
	s.charged[1].Add(s.charged[1], fulfilled[0].Payment)

	done := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(logs[0].BlockNumber))
	isFulfilled, err := abi.NewFunction("fulfilled", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Bool)).EncodeCall(id)
	s.Require().NoError(err)
	raw, err := bind.Call(ctx, s.client, done, s.mock, isFulfilled)
	s.Require().NoError(err)
	ok, err := DecodeBool(raw)
	s.Require().NoError(err)
	s.Require().True(ok)
	held, err := s.lt.BalanceOf(ctx, done, erc20.NewBalanceOfRequest(s.token, s.mock))
	s.Require().NoError(err)
	s.Require().Zero(held.Sign())

	amountText, _ := ops.FormatUnits(amount, 18)
	paymentText, _ := ops.FormatUnits(fulfilled[0].Payment, 18)
	s.T().Logf("VRFV2PlusWrapper %s Test06LinkRequestFromConsumer Result", s.wrapper)
	s.T().Logf("\tTx: %s (block %d, gas used %d), %s LINK through the consumer to the wrapper with data %s", hash, receipt.BlockNumber, receipt.GasUsed, amountText, encoding.Hex.EncodePrefixed(data))
	s.T().Logf("\tRandomWordsRequested: id %s = wrapper lastRequestId", id)
	s.T().Logf("\tRandomWordsFulfilled: tx %s (block %d), wrapper subscription charged %s LINK", logs[0].TxHash, logs[0].BlockNumber, paymentText)
	s.T().Logf("summary: the wrapper LINK request data decodes on chain and the consumer keeps no LINK")
}

func (s *WrapperSuite) Test07NativeRequestFromEOA() {
	if !s.Write || !s.EOAFailures {
		s.T().Skip("write flow or the paid EOA failure cases are off")
	}
	ctx := s.T().Context()
	value, err := s.wrap.EstimateRequestPriceNative(ctx, nil, NewEstimateRequestPriceRequest(s.wrapper, s.CallbackGasLimit, s.NumWords, s.feeCap))
	s.Require().NoError(err)
	signed, err := s.wrap.RequestRandomWordsInNative(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer).WithGasFeeCap(s.feeCap).WithGasTipCap(s.tipCap)), NewRequestRandomWordsInNativeRequest(s.wrapper, s.CallbackGasLimit, s.Confirmations, s.NumWords, value))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "requestRandomWordsInNative reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.txs = append(s.txs, vrfTx{Step: "EOA request (native)", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
	s.paid[0].Add(s.paid[0], value)

	requested, err := ExtractRandomWordsRequests(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(requested, 1)
	id := requested[0].RequestID
	callback, err := s.wrap.GetCallback(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewRequestIDRequest(s.wrapper, id))
	s.Require().NoError(err)
	s.Require().True(callback.CallbackAddress.Equal(s.actor))

	fulfilledTopic := core.Keccak256([]byte(randomWordsFulfilledEvent.Signature()))
	idTopic := types.NewHashFromBytes(id.FillBytes(make([]byte, 32)))
	var fulfilled []RandomWordsFulfilledEvent
	var logs []core.Log
	from := receipt.BlockNumber
	s.Require().Eventually(func() bool {
		open, e := s.coord.GetRequestCommitment(ctx, bind.NewCallOptions(), NewRequestIDRequest(s.coordinator, id))
		if e != nil || !open.IsZero() {
			return false
		}
		var headHex string
		if err := s.client.Call(ctx, rpc.ETHBlockNumber("head", &headHex)); err != nil {
			return false
		}
		head, e := encoding.Hex.DecodeUint64(headHex)
		if e != nil {
			return false
		}
		for n := 0; n < 4 && from <= head; n++ {
			filter := rpc.NewLogFilter().WithFromBlock(encoding.Hex.EncodeUint64(from)).WithToBlock(encoding.Hex.EncodeUint64(min(from+9, head))).WithAddresses(s.coordinator).WithTopic(0, fulfilledTopic).WithTopic(1, idTopic)
			if err := s.client.Call(ctx, rpc.ETHGetLogs("logs", filter, &logs)); err != nil {
				return false
			}
			if len(logs) > 0 {
				fulfilled, err = ExtractRandomWordsFulfillments(logs)
				return err == nil && len(fulfilled) == 1
			}
			from += 10
		}
		if from > head {
			from = receipt.BlockNumber
		}
		return false
	}, s.FulfillTimeout, 3*time.Second, "request %s not fulfilled", id)
	s.Require().Zero(fulfilled[0].SubID.Cmp(s.wrapperSub))
	s.Require().True(fulfilled[0].NativePayment)
	s.Require().False(fulfilled[0].Success, "the wrapper cannot call an EOA back")
	s.Require().Positive(fulfilled[0].Payment.Sign())
	s.charged[0].Add(s.charged[0], fulfilled[0].Payment)

	valueText, _ := ops.FormatUnits(value, s.nd)
	s.T().Logf("VRFV2PlusWrapper %s Test07NativeRequestFromEOA Result", s.wrapper)
	s.T().Logf("\tTx: %s (block %d, gas used %d), paid %s %s", hash, receipt.BlockNumber, receipt.GasUsed, valueText, s.NativeSymbol)
	s.T().Logf("\tRandomWordsFulfilled: id %s tx %s (block %d), success %t, charged %s", id, logs[0].TxHash, logs[0].BlockNumber, fulfilled[0].Success, fulfilled[0].Payment)
	s.T().Logf("summary: an EOA request is paid and fulfilled but the callback fails, so only contracts get words")
}

func (s *WrapperSuite) Test08LinkRequestFromEOA() {
	if !s.Write || !s.EOAFailures {
		s.T().Skip("write flow or the paid EOA failure cases are off")
	}
	ctx := s.T().Context()
	amount, err := s.wrap.EstimateRequestPrice(ctx, nil, NewEstimateRequestPriceRequest(s.wrapper, s.CallbackGasLimit, s.NumWords, s.feeCap))
	s.Require().NoError(err)
	signed, err := s.wrap.RequestRandomWordsWithLink(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer).WithGasFeeCap(s.feeCap).WithGasTipCap(s.tipCap)), NewRequestRandomWordsWithLinkRequest(s.wrapper, s.token, s.CallbackGasLimit, s.Confirmations, s.NumWords, amount))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "LINK transferAndCall to the wrapper reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.txs = append(s.txs, vrfTx{Step: "EOA request (LINK)", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
	s.paid[1].Add(s.paid[1], amount)

	requested, err := ExtractRandomWordsRequests(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(requested, 1)
	id := requested[0].RequestID
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	callback, err := s.wrap.GetCallback(ctx, at, NewRequestIDRequest(s.wrapper, id))
	s.Require().NoError(err)
	s.Require().True(callback.CallbackAddress.Equal(s.actor))
	last, err := s.wrap.GetLastRequestID(ctx, at, NewWrapperRequest(s.wrapper))
	s.Require().NoError(err)
	s.Require().Zero(last.Cmp(id))

	fulfilledTopic := core.Keccak256([]byte(randomWordsFulfilledEvent.Signature()))
	idTopic := types.NewHashFromBytes(id.FillBytes(make([]byte, 32)))
	var fulfilled []RandomWordsFulfilledEvent
	var logs []core.Log
	from := receipt.BlockNumber
	s.Require().Eventually(func() bool {
		open, e := s.coord.GetRequestCommitment(ctx, bind.NewCallOptions(), NewRequestIDRequest(s.coordinator, id))
		if e != nil || !open.IsZero() {
			return false
		}
		var headHex string
		if err := s.client.Call(ctx, rpc.ETHBlockNumber("head", &headHex)); err != nil {
			return false
		}
		head, e := encoding.Hex.DecodeUint64(headHex)
		if e != nil {
			return false
		}
		for n := 0; n < 4 && from <= head; n++ {
			filter := rpc.NewLogFilter().WithFromBlock(encoding.Hex.EncodeUint64(from)).WithToBlock(encoding.Hex.EncodeUint64(min(from+9, head))).WithAddresses(s.coordinator).WithTopic(0, fulfilledTopic).WithTopic(1, idTopic)
			if err := s.client.Call(ctx, rpc.ETHGetLogs("logs", filter, &logs)); err != nil {
				return false
			}
			if len(logs) > 0 {
				fulfilled, err = ExtractRandomWordsFulfillments(logs)
				return err == nil && len(fulfilled) == 1
			}
			from += 10
		}
		if from > head {
			from = receipt.BlockNumber
		}
		return false
	}, s.FulfillTimeout, 3*time.Second, "request %s not fulfilled", id)
	s.Require().Zero(fulfilled[0].SubID.Cmp(s.wrapperSub))
	s.Require().False(fulfilled[0].NativePayment)
	s.Require().False(fulfilled[0].Success, "the wrapper cannot call an EOA back")
	s.charged[1].Add(s.charged[1], fulfilled[0].Payment)

	amountText, _ := ops.FormatUnits(amount, 18)
	s.T().Logf("VRFV2PlusWrapper %s Test08LinkRequestFromEOA Result", s.wrapper)
	s.T().Logf("\tTx: %s (block %d, gas used %d), paid %s LINK", hash, receipt.BlockNumber, receipt.GasUsed, amountText)
	s.T().Logf("\tRandomWordsFulfilled: id %s tx %s (block %d), success %t, charged %s", id, logs[0].TxHash, logs[0].BlockNumber, fulfilled[0].Success, fulfilled[0].Payment)
	s.T().Logf("summary: the LINK request from an EOA is paid and fulfilled with a failed callback")
}

func (s *WrapperSuite) TearDownSuite() {
	if !s.Write {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	var nativeHex string
	var endNative *big.Int
	nativeErr := s.client.Call(ctx, rpc.ETHGetBalance("native", s.actor.String(), rpc.BlockTagLatest, &nativeHex))
	if nativeErr == nil {
		endNative, nativeErr = encoding.Hex.DecodeBig(nativeHex)
	}
	endLink, linkErr := s.lt.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.token, s.actor))
	feeTotal := big.NewInt(0)
	var gasTotal uint64

	s.T().Logf("==================== Summary: chain %d ====================", s.ChainID)
	s.T().Logf("Transactions (%d)", len(s.txs))
	s.T().Logf("\t%-3s %-28s %-10s %-14s %-24s %s", "#", "step", "gas", "gas price", "fee ("+s.NativeSymbol+")", "tx")
	for i := range s.txs {
		feeTotal.Add(feeTotal, s.txs[i].Fee)
		gasTotal += s.txs[i].Gas
		priceText, _ := ops.FormatGwei(s.txs[i].Price)
		feeText, _ := ops.FormatUnits(s.txs[i].Fee, s.nd)
		s.T().Logf("\t%-3d %-28s %-10d %-14s %-24s %s (block %d)", i+1, s.txs[i].Step, s.txs[i].Gas, priceText+" gwei", feeText, s.txs[i].Hash, s.txs[i].Block)
	}
	feeTotalText, _ := ops.FormatUnits(feeTotal, s.nd)
	s.T().Logf("\ttotal gas %d, L2 execution fees %s %s (L1 data fees not included)", gasTotal, feeTotalText, s.NativeSymbol)
	s.T().Logf("Direct funding  %-6s %-24s %s", "", "paid to the wrapper", "charged to the wrapper subscription")
	for i, unit := range []string{s.NativeSymbol, "LINK"} {
		d := s.nd
		if i == 1 {
			d = 18
		}
		paidText, _ := ops.FormatUnits(s.paid[i], d)
		chargedText, _ := ops.FormatUnits(s.charged[i], d)
		s.T().Logf("\t%-6s %-24s %s", unit, paidText, chargedText)
	}

	s.T().Logf("Balances  %-6s %-26s %-26s %s", "", "start", "end", "change")
	startNativeText, _ := ops.FormatUnits(s.startNative, s.nd)
	if nativeErr != nil {
		s.T().Logf("\t%-6s %-26s %-26s %s", s.NativeSymbol, startNativeText, "unknown", "unknown")
		s.T().Logf("\tend %s balance read failed: %v", s.NativeSymbol, nativeErr)
	} else {
		endNativeText, _ := ops.FormatUnits(endNative, s.nd)
		nativeDeltaText, _ := ops.FormatUnits(new(big.Int).Sub(endNative, s.startNative), s.nd)
		s.T().Logf("\t%-6s %-26s %-26s %s", s.NativeSymbol, startNativeText, endNativeText, nativeDeltaText)
	}
	startLinkText, _ := ops.FormatUnits(s.startLink, 18)
	if linkErr != nil {
		s.T().Logf("\t%-6s %-26s %-26s %s", "LINK", startLinkText, "unknown", "unknown")
		s.T().Logf("\tend LINK balance read failed: %v", linkErr)
	} else {
		endLinkText, _ := ops.FormatUnits(endLink, 18)
		linkDeltaText, _ := ops.FormatUnits(new(big.Int).Sub(endLink, s.startLink), 18)
		s.T().Logf("\t%-6s %-26s %-26s %s", "LINK", startLinkText, endLinkText, linkDeltaText)
		s.Assert().Zero(new(big.Int).Sub(s.startLink, endLink).Cmp(s.paid[1]), "LINK spent is not the direct LINK payments")
	}
	if s.mock != nil {
		s.T().Logf("VRFConsumerMock %s stays deployed with no balance", s.mock)
	}
}
