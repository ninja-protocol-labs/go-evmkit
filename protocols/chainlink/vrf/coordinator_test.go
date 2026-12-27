package vrf

import (
	"context"
	"fmt"
	"math/big"
	"strconv"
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

type vrfTx struct {
	Step  string
	Hash  *types.Hash
	Block uint64
	Gas   uint64
	Price *big.Int
	Fee   *big.Int
}

type CoordinatorSuite struct {
	suite.Suite

	RPCURL              string
	ChainID             int
	Write               bool
	PrivateKeyHex       string
	LINKHex             string
	CoordinatorHex      string
	WrapperHex          string
	KeyHashHex          string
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
	NativeFund          *big.Int
	LinkFund            *big.Int
	HelperLabel         string

	client      rpc.Client
	coord       *Coordinator
	lt          *link.LinkToken
	opts        *bind.CallOptions
	head        uint64
	coordinator *types.Address
	wrapper     *types.Address
	token       *types.Address
	keyHash     *types.Hash
	wrapperSub  *big.Int
	stranger    *types.Address
	nd          uint8

	key       *types.PrivateKey
	actor     *types.Address
	helperKey *types.PrivateKey
	helper    *types.Address
	sub       *big.Int
	mock      *types.Address

	startNative *big.Int
	startLink   *big.Int
	funded      *big.Int
	swept       *big.Int
	fundedSub   [2]*big.Int
	paidSub     [2]*big.Int
	refunded    [2]*big.Int

	txs []vrfTx
}

func TestCoordinatorSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Chainlink.VRF.Coordinator == "" {
		t.Skip("testenv: no Chainlink VRF v2.5 configured for this network")
	}

	suite.Run(t, &CoordinatorSuite{
		RPCURL:              c.RPCURL,
		ChainID:             c.Constant.ChainID,
		Write:               c.Constant.ChainID == 421614 && c.ActorPrivateKeyHex != "",
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		LINKHex:             c.Addresses.Protocol.Chainlink.LINK,
		CoordinatorHex:      c.Addresses.Protocol.Chainlink.VRF.Coordinator,
		WrapperHex:          c.Addresses.Protocol.Chainlink.VRF.Wrapper,
		KeyHashHex:          c.Addresses.Protocol.Chainlink.VRF.KeyHash,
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
		NativeFund:          big.NewInt(500_000_000_000_000),
		LinkFund:            big.NewInt(500_000_000_000_000_000),
		HelperLabel:         "chainlink vrf subscription owner",
	})
}

func (s *CoordinatorSuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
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
	s.keyHash = types.MustNewHashFromHex(s.KeyHashHex)
	s.wrapperSub, err = NewWrapper(s.client).GetSubscriptionID(ctx, s.opts, NewWrapperRequest(s.wrapper))
	s.Require().NoError(err)
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.stranger = core.PubkeyToAddress(strangerKey.PublicKey())

	s.T().Logf("==================== Chainlink VRFCoordinatorV2_5: chain %d ====================", s.ChainID)
	s.T().Logf("Coordinator %s, LINK %s, gas lane %s at block %d", s.coordinator, s.token, s.keyHash, s.head)

	if !s.Write {
		s.T().Logf("Write flow off: it runs on Arbitrum Sepolia with an actor key only")
		return
	}
	if err := bind.CheckChainID(ctx, s.client, uint64(s.ChainID)); err != nil {
		s.T().Errorf("write plan for %s targets chain %d: %v; writes are skipped before any transaction", s.coordinator, s.ChainID, err)
		s.Write = false
		return
	}
	s.funded, s.swept = big.NewInt(0), big.NewInt(0)
	for i := range 2 {
		s.fundedSub[i], s.paidSub[i], s.refunded[i] = big.NewInt(0), big.NewInt(0), big.NewInt(0)
	}

	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actor = core.PubkeyToAddress(s.key.PublicKey())
	seed := append(append(s.key.Bytes(), []byte(s.HelperLabel)...), new(big.Int).SetUint64(s.head).FillBytes(make([]byte, 8))...)
	s.helperKey, err = types.NewPrivateKeyFromBytes(core.Keccak256(seed).Bytes())
	s.Require().NoError(err)
	s.helper = core.PubkeyToAddress(s.helperKey.PublicKey())

	cfg, err := s.coord.GetConfig(ctx, s.opts, NewCoordinatorRequest(s.coordinator))
	s.Require().NoError(err)
	s.Confirmations = max(s.Confirmations, cfg.MinimumRequestConfirmations)

	var priceHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGasPrice("price", &priceHex)))
	price, err := encoding.Hex.DecodeBig(priceHex)
	s.Require().NoError(err)
	feeCap := new(big.Int).Mul(price, big.NewInt(2))
	w := NewWrapper(s.client)
	nativePrice, err := w.EstimateRequestPriceNative(ctx, s.opts, NewEstimateRequestPriceRequest(s.wrapper, s.CallbackGasLimit, s.NumWords, feeCap))
	s.Require().NoError(err)
	linkPrice, err := w.EstimateRequestPrice(ctx, s.opts, NewEstimateRequestPriceRequest(s.wrapper, s.CallbackGasLimit, s.NumWords, feeCap))
	s.Require().NoError(err)
	lane, err := s.coord.GetProvingKey(ctx, s.opts, NewProvingKeyRequest(s.coordinator, s.keyHash))
	s.Require().NoError(err)
	worst := new(big.Int).Mul(new(big.Int).SetUint64(uint64(s.CallbackGasLimit)+uint64(cfg.GasAfterPaymentCalculation)+200_000), new(big.Int).SetUint64(lane.MaxGas))
	worst.Mul(worst, big.NewInt(int64(100+int(cfg.NativePremiumPercentage))*2))
	worst.Div(worst, big.NewInt(100))
	if v := ops.BigAdd(worst, new(big.Int).Mul(nativePrice, big.NewInt(20))); s.NativeFund.Cmp(v) < 0 {
		s.NativeFund = v
	}
	if v := new(big.Int).Div(new(big.Int).Mul(s.NativeFund, linkPrice), nativePrice); s.LinkFund.Cmp(v) < 0 {
		s.LinkFund = v
	}

	var nativeHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("native", s.actor.String(), rpc.BlockTagLatest, &nativeHex)))
	s.startNative, err = encoding.Hex.DecodeBig(nativeHex)
	s.Require().NoError(err)
	s.startLink, err = s.lt.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.token, s.actor))
	s.Require().NoError(err)
	needNative := new(big.Int).Add(s.NativeFund, new(big.Int).Mul(feeCap, big.NewInt(5_000_000)))
	s.Require().GreaterOrEqual(s.startNative.Cmp(needNative), 0, "actor holds %s native wei, needs %s", s.startNative, needNative)
	s.Require().GreaterOrEqual(s.startLink.Cmp(s.LinkFund), 0, "actor holds %s LINK wei, needs %s", s.startLink, s.LinkFund)

	var helperHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("helper", s.helper.String(), rpc.BlockTagLatest, &helperHex)))
	leftover, err := encoding.Hex.DecodeBig(helperHex)
	s.Require().NoError(err)
	helperBudget := new(big.Int).Mul(feeCap, big.NewInt(600_000))
	if leftover.Cmp(helperBudget) < 0 {
		fund := new(big.Int).Sub(helperBudget, leftover)
		hash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), tx.NewDynamicFeeTxConfigurator(s.actor, s.helper, fund, nil), s.key)
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "helper funding reverted")
		s.Require().NotNil(receipt.EffectiveGasPrice)
		s.txs = append(s.txs, vrfTx{Step: "fund helper", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
		s.funded.Add(s.funded, fund)
	}

	nativeText, _ := ops.FormatUnits(s.startNative, s.nd)
	linkText, _ := ops.FormatUnits(s.startLink, 18)
	nativeFundText, _ := ops.FormatUnits(s.NativeFund, s.nd)
	linkFundText, _ := ops.FormatUnits(s.LinkFund, 18)
	fundedText, _ := ops.FormatUnits(s.funded, s.nd)
	s.T().Logf("Write as actor %s, helper %s derived from the actor key with label %q at block %d, funded %s %s for gas", s.actor, s.helper, s.HelperLabel, s.head, fundedText, s.NativeSymbol)
	laneText, _ := ops.FormatGwei(new(big.Int).SetUint64(lane.MaxGas))
	s.T().Logf("Funding covers one request at the gas lane max price %s gwei, which nodes require before they fulfill", laneText)
	s.T().Logf("Plan: create a subscription, fund %s %s and %s LINK, deploy and add a consumer, request with native and LINK, hand the subscription to the helper and back, remove the consumer, cancel with refund", nativeFundText, s.NativeSymbol, linkFundText)
	s.T().Logf("Start balances")
	s.T().Logf("\t%-6s %s", s.NativeSymbol, nativeText)
	s.T().Logf("\t%-6s %s (%s)", "LINK", linkText, s.token)
}

func (s *CoordinatorSuite) Test01Config() {
	ctx := s.T().Context()
	req := NewCoordinatorRequest(s.coordinator)
	cfg, err := s.coord.GetConfig(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().False(cfg.ReentrancyLock)
	s.Require().LessOrEqual(cfg.MinimumRequestConfirmations, uint16(MaxRequestConfirmations))
	s.Require().GreaterOrEqual(cfg.MaxGasLimit, s.CallbackGasLimit)
	s.Require().LessOrEqual(cfg.FulfillmentFlatFeeLinkDiscountPPM, cfg.FulfillmentFlatFeeNativePPM)
	s.Require().LessOrEqual(cfg.NativePremiumPercentage, uint8(155))
	s.Require().LessOrEqual(cfg.LinkPremiumPercentage, uint8(155))

	token, err := s.coord.GetLink(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().True(token.Equal(s.token), "coordinator LINK %s, testenv %s", token, s.token)
	feed, err := s.coord.GetLinkNativeFeed(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().False(feed.IsZero())
	bhs, err := s.coord.GetBlockhashStore(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().False(bhs.IsZero())
	owner, err := s.coord.GetOwner(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().False(owner.IsZero())
	fallback, err := s.coord.GetFallbackWeiPerUnitLink(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().Positive(fallback.Sign())
	nonce, err := s.coord.GetCurrentSubNonce(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().Positive(nonce)
	total, err := s.coord.GetTotalBalance(ctx, s.opts, req)
	s.Require().NoError(err)
	totalNative, err := s.coord.GetTotalNativeBalance(ctx, s.opts, req)
	s.Require().NoError(err)
	held, err := s.lt.BalanceOf(ctx, s.opts, erc20.NewBalanceOfRequest(s.token, s.coordinator))
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(held.Cmp(total), 0, "coordinator holds %s LINK, owes %s", held, total)
	var nativeHex string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHGetBalance("native", s.coordinator.String(), s.opts.Block, &nativeHex)))
	nativeHeld, err := encoding.Hex.DecodeBig(nativeHex)
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(nativeHeld.Cmp(totalNative), 0, "coordinator holds %s native, owes %s", nativeHeld, totalNative)

	key, err := s.coord.GetProvingKey(ctx, s.opts, NewProvingKeyRequest(s.coordinator, s.keyHash))
	s.Require().NoError(err)
	s.Require().True(key.Exists, "gas lane %s is not registered", s.keyHash)
	s.Require().Positive(key.MaxGas)
	first, err := s.coord.GetProvingKeyHash(ctx, s.opts, NewProvingKeyHashRequest(s.coordinator, big.NewInt(0)))
	s.Require().NoError(err)
	firstKey, err := s.coord.GetProvingKey(ctx, s.opts, NewProvingKeyRequest(s.coordinator, first))
	s.Require().NoError(err)
	s.Require().True(firstKey.Exists)

	ids, err := s.coord.GetActiveSubscriptionIDs(ctx, s.opts, NewActiveSubscriptionIDsRequest(s.coordinator, big.NewInt(0), big.NewInt(3)))
	s.Require().NoError(err)
	s.Require().LessOrEqual(len(ids), 3)
	s.T().Logf("VRFCoordinatorV2_5 %s Test01Config Result", s.coordinator)
	s.T().Logf("\tconfig: min confirmations %d, max gas %d, staleness %ds, gas after payment %d, flat fee native %d ppm (LINK discount %d), premium native %d%% LINK %d%%", cfg.MinimumRequestConfirmations, cfg.MaxGasLimit, cfg.StalenessSeconds, cfg.GasAfterPaymentCalculation, cfg.FulfillmentFlatFeeNativePPM, cfg.FulfillmentFlatFeeLinkDiscountPPM, cfg.NativePremiumPercentage, cfg.LinkPremiumPercentage)
	s.T().Logf("\tLINK %s, LINK/native feed %s, blockhash store %s, owner %s, fallback %s wei per LINK, sub nonce %d", token, feed, bhs, owner, fallback, nonce)
	s.T().Logf("\towed %s LINK wei (holds %s), %s native wei (holds %s)", total, held, totalNative, nativeHeld)
	s.T().Logf("\tgas lane %s max gas %d, first registered lane %s max gas %d", s.keyHash, key.MaxGas, first, firstKey.MaxGas)
	for i := range ids {
		sub, err := s.coord.GetSubscription(ctx, s.opts, NewSubscriptionRequest(s.coordinator, ids[i]))
		s.Require().NoError(err)
		s.Require().False(sub.Owner.IsZero())
		s.Require().LessOrEqual(len(sub.Consumers), MaxConsumers)
		s.T().Logf("\tactive subscription %s: owner %s, %s LINK wei, %s native wei, %d requests, %d consumers", ids[i], sub.Owner, sub.Balance, sub.NativeBalance, sub.ReqCount, len(sub.Consumers))
	}
	s.T().Logf("summary: coordinator LINK matches testenv, the gas lane is registered and the coordinator holds what it owes")
}

func (s *CoordinatorSuite) Test02RevertSentinels() {
	ctx := s.T().Context()
	cfg, err := s.coord.GetConfig(ctx, s.opts, NewCoordinatorRequest(s.coordinator))
	s.Require().NoError(err)
	s.T().Logf("VRFCoordinatorV2_5 %s Test02RevertSentinels Result", s.coordinator)

	sub, err := s.coord.GetSubscription(ctx, s.opts, NewSubscriptionRequest(s.coordinator, big.NewInt(1)))
	s.Require().Nil(sub)
	s.Require().ErrorIs(err, ErrInvalidSubscription)
	s.T().Logf("\tgetSubscription(1): %v", err)

	id, err := s.coord.CallRequestRandomWords(ctx, bind.NewCallOptions().WithFrom(s.stranger).WithBlock(s.opts.Block), NewRandomWordsRequest(s.coordinator, s.keyHash, s.wrapperSub, max(s.Confirmations, cfg.MinimumRequestConfirmations), s.CallbackGasLimit, s.NumWords, true))
	s.Require().Nil(id)
	s.Require().ErrorIs(err, ErrInvalidConsumer)
	s.T().Logf("\trequestRandomWords from a stranger: %v", err)

	id, err = s.coord.CallRequestRandomWords(ctx, bind.NewCallOptions().WithFrom(s.wrapper).WithBlock(s.opts.Block), NewRandomWordsRequest(s.coordinator, s.keyHash, s.wrapperSub, max(s.Confirmations, cfg.MinimumRequestConfirmations), cfg.MaxGasLimit+1, s.NumWords, true))
	s.Require().Nil(id)
	s.Require().ErrorIs(err, ErrGasLimitTooBig)
	s.T().Logf("\trequestRandomWords from the wrapper with %d callback gas: %v", cfg.MaxGasLimit+1, err)

	addData, err := EncodeAddConsumer(s.wrapperSub, s.stranger)
	s.Require().NoError(err)
	_, err = bind.Call(ctx, s.client, bind.NewCallOptions().WithFrom(s.stranger).WithBlock(s.opts.Block), s.coordinator, addData)
	err = MapRevertError(err)
	s.Require().ErrorIs(err, ErrMustBeSubOwner)
	s.T().Logf("\taddConsumer on the wrapper subscription from a stranger: %v", err)

	acceptData, err := EncodeAcceptSubscriptionOwnerTransfer(s.wrapperSub)
	s.Require().NoError(err)
	_, err = bind.Call(ctx, s.client, bind.NewCallOptions().WithFrom(s.stranger).WithBlock(s.opts.Block), s.coordinator, acceptData)
	err = MapRevertError(err)
	s.Require().ErrorIs(err, ErrMustBeRequestedOwner)
	s.T().Logf("\tacceptSubscriptionOwnerTransfer from a stranger: %v", err)

	pending, err := s.coord.PendingRequestExists(ctx, s.opts, NewSubscriptionRequest(s.coordinator, s.wrapperSub))
	s.Require().NoError(err)
	s.T().Logf("\twrapper subscription %s has a pending request: %t", s.wrapperSub, pending)
	s.T().Logf("summary: coordinator custom errors map to their sentinels through eth_call")
}

func (s *CoordinatorSuite) Test03CreateSubscription() {
	if !s.Write {
		s.T().Skip("write flow is off")
	}
	ctx := s.T().Context()
	signed, err := s.coord.CreateSubscription(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewCoordinatorRequest(s.coordinator))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "createSubscription reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.txs = append(s.txs, vrfTx{Step: "createSubscription", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})

	created, err := ExtractSubscriptionsCreated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(created, 1)
	s.Require().True(created[0].Contract.Equal(s.coordinator))
	s.Require().True(created[0].Owner.Equal(s.actor))
	s.sub = created[0].SubID

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	sub, err := s.coord.GetSubscription(ctx, at, NewSubscriptionRequest(s.coordinator, s.sub))
	s.Require().NoError(err)
	s.Require().True(sub.Owner.Equal(s.actor))
	s.Require().Zero(sub.Balance.Sign())
	s.Require().Zero(sub.NativeBalance.Sign())
	s.Require().Zero(sub.ReqCount)
	s.Require().Empty(sub.Consumers)
	pending, err := s.coord.PendingRequestExists(ctx, at, NewSubscriptionRequest(s.coordinator, s.sub))
	s.Require().NoError(err)
	s.Require().False(pending)

	s.T().Logf("VRFCoordinatorV2_5 %s Test03CreateSubscription Result", s.coordinator)
	s.T().Logf("\tTx: %s (block %d, gas used %d)", hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tSubscriptionCreated: id %s owner %s", s.sub, created[0].Owner)
	s.T().Logf("summary: the new subscription is owned by the actor, empty and without consumers")
}

func (s *CoordinatorSuite) Test04FundSubscriptionWithNative() {
	if !s.Write || s.sub == nil {
		s.T().Skip("write flow is off or no subscription")
	}
	ctx := s.T().Context()
	signed, err := s.coord.FundSubscriptionWithNative(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewFundSubscriptionWithNativeRequest(s.coordinator, s.sub, s.NativeFund))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "fundSubscriptionWithNative reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.txs = append(s.txs, vrfTx{Step: "fundSubscriptionWithNative", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
	s.fundedSub[0].Add(s.fundedSub[0], s.NativeFund)

	funded, err := ExtractSubscriptionsFundedWithNative(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(funded, 1)
	s.Require().Zero(funded[0].SubID.Cmp(s.sub))
	s.Require().Zero(funded[0].OldBalance.Sign())
	s.Require().Zero(funded[0].NewBalance.Cmp(s.NativeFund))
	sub, err := s.coord.GetSubscription(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewSubscriptionRequest(s.coordinator, s.sub))
	s.Require().NoError(err)
	s.Require().Zero(sub.NativeBalance.Cmp(s.NativeFund))
	s.Require().Zero(sub.Balance.Sign())

	amountText, _ := ops.FormatUnits(s.NativeFund, s.nd)
	s.T().Logf("VRFCoordinatorV2_5 %s Test04FundSubscriptionWithNative Result", s.coordinator)
	s.T().Logf("\tTx: %s (block %d, gas used %d), value %s %s", hash, receipt.BlockNumber, receipt.GasUsed, amountText, s.NativeSymbol)
	s.T().Logf("\tSubscriptionFundedWithNative: id %s %s -> %s", funded[0].SubID, funded[0].OldBalance, funded[0].NewBalance)
	s.T().Logf("summary: the native balance holds exactly the sent value")
}

func (s *CoordinatorSuite) Test05FundSubscriptionWithLink() {
	if !s.Write || s.sub == nil {
		s.T().Skip("write flow is off or no subscription")
	}
	ctx := s.T().Context()
	signed, err := s.coord.FundSubscriptionWithLink(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewFundSubscriptionWithLinkRequest(s.coordinator, s.token, s.sub, s.LinkFund))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "LINK transferAndCall to the coordinator reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.txs = append(s.txs, vrfTx{Step: "fund subscription with LINK", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
	s.fundedSub[1].Add(s.fundedSub[1], s.LinkFund)

	funded, err := ExtractSubscriptionsFunded(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(funded, 1)
	s.Require().Zero(funded[0].SubID.Cmp(s.sub))
	s.Require().Zero(funded[0].OldBalance.Sign())
	s.Require().Zero(funded[0].NewBalance.Cmp(s.LinkFund))
	transfers, err := link.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].To.Equal(s.coordinator))
	data, err := EncodeSubscriptionFunding(s.sub)
	s.Require().NoError(err)
	s.Require().Equal(data, transfers[0].Data)
	sub, err := s.coord.GetSubscription(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewSubscriptionRequest(s.coordinator, s.sub))
	s.Require().NoError(err)
	s.Require().Zero(sub.Balance.Cmp(s.LinkFund))
	s.Require().Zero(sub.NativeBalance.Cmp(s.NativeFund))

	amountText, _ := ops.FormatUnits(s.LinkFund, 18)
	s.T().Logf("VRFCoordinatorV2_5 %s Test05FundSubscriptionWithLink Result", s.coordinator)
	s.T().Logf("\tTx: %s (block %d, gas used %d), %s LINK with data %s", hash, receipt.BlockNumber, receipt.GasUsed, amountText, encoding.Hex.EncodePrefixed(transfers[0].Data))
	s.T().Logf("\tSubscriptionFunded: id %s %s -> %s", funded[0].SubID, funded[0].OldBalance, funded[0].NewBalance)
	s.T().Logf("summary: transferAndCall with abi.encode(subId) credits the LINK balance and leaves the native balance alone")
}

func (s *CoordinatorSuite) Test06DeployAndAddConsumer() {
	if !s.Write || s.sub == nil {
		s.T().Skip("write flow is off or no subscription")
	}
	ctx := s.T().Context()
	factory := types.MustNewAddressFromHex(s.NicksFactoryHex)
	code, err := encoding.Hex.Decode(testenv.VRFConsumerMockByteCodeHex)
	s.Require().NoError(err)
	salt := core.Keccak256(fmt.Appendf(nil, "go-evmkit-vrf-coordinator-consumer-%d-%d", s.head, time.Now().UnixNano()))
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
	deployHash, deployBlock, deployGas := hash, receipt.BlockNumber, receipt.GasUsed

	signed, err = s.coord.AddConsumer(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewConsumerRequest(s.coordinator, s.sub, s.mock))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "addConsumer reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.txs = append(s.txs, vrfTx{Step: "addConsumer", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})

	added, err := ExtractSubscriptionConsumersAdded(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(added, 1)
	s.Require().Zero(added[0].SubID.Cmp(s.sub))
	s.Require().True(added[0].Consumer.Equal(s.mock))
	sub, err := s.coord.GetSubscription(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewSubscriptionRequest(s.coordinator, s.sub))
	s.Require().NoError(err)
	s.Require().Len(sub.Consumers, 1)
	s.Require().True(sub.Consumers[0].Equal(s.mock))

	s.T().Logf("VRFCoordinatorV2_5 %s Test06DeployAndAddConsumer Result", s.coordinator)
	s.T().Logf("\tdeploy: %s (block %d, gas used %d), VRFConsumerMock %s, salt %s", deployHash, deployBlock, deployGas, s.mock, salt)
	s.T().Logf("\taddConsumer: %s (block %d, gas used %d)", hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tSubscriptionConsumerAdded: id %s consumer %s", added[0].SubID, added[0].Consumer)
	s.T().Logf("summary: the consumer is the only consumer of the subscription")
}

func (s *CoordinatorSuite) Test07NativeRequest() {
	if !s.Write || s.mock == nil {
		s.T().Skip("write flow is off or no consumer")
	}
	ctx := s.T().Context()
	before, err := s.coord.GetSubscription(ctx, nil, NewSubscriptionRequest(s.coordinator, s.sub))
	s.Require().NoError(err)
	data, err := abi.NewFunction("requestFromSubscription", abi.NewTypes(abi.Bytes32, abi.Uint256, abi.Uint16, abi.Uint32, abi.Uint32, abi.Bool), nil).EncodeCall(s.keyHash.Bytes(), s.sub, s.Confirmations, s.CallbackGasLimit, s.NumWords, true)
	s.Require().NoError(err)
	hash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), tx.NewDynamicFeeTxConfigurator(s.actor, s.mock, big.NewInt(0), data).WithGasLimitBuffer(s.LimitBuffer), s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "requestFromSubscription(native) reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.txs = append(s.txs, vrfTx{Step: "request (native)", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})

	requested, err := ExtractRandomWordsRequests(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(requested, 1)
	s.Require().True(requested[0].KeyHash.Equal(s.keyHash))
	s.Require().Zero(requested[0].SubID.Cmp(s.sub))
	s.Require().Equal(s.Confirmations, requested[0].MinimumRequestConfirmations)
	s.Require().Equal(s.CallbackGasLimit, requested[0].CallbackGasLimit)
	s.Require().Equal(s.NumWords, requested[0].NumWords)
	s.Require().True(requested[0].Sender.Equal(s.mock))
	native, err := DecodeExtraArgsV1(requested[0].ExtraArgs)
	s.Require().NoError(err)
	s.Require().True(native)
	id := requested[0].RequestID
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	commitment, err := s.coord.GetRequestCommitment(ctx, at, NewRequestIDRequest(s.coordinator, id))
	s.Require().NoError(err)
	s.Require().False(commitment.IsZero())
	pending, err := s.coord.PendingRequestExists(ctx, at, NewSubscriptionRequest(s.coordinator, s.sub))
	s.Require().NoError(err)
	s.Require().True(pending)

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
	s.Require().Zero(fulfilled[0].SubID.Cmp(s.sub))
	s.Require().True(fulfilled[0].NativePayment)
	s.Require().True(fulfilled[0].Success)
	s.Require().False(fulfilled[0].OnlyPremium)
	s.Require().Positive(fulfilled[0].Payment.Sign())
	s.paidSub[0].Add(s.paidSub[0], fulfilled[0].Payment)

	done := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(logs[0].BlockNumber))
	after, err := s.coord.GetSubscription(ctx, done, NewSubscriptionRequest(s.coordinator, s.sub))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(before.NativeBalance, fulfilled[0].Payment).Cmp(after.NativeBalance), "native balance %s - payment %s != %s", before.NativeBalance, fulfilled[0].Payment, after.NativeBalance)
	s.Require().Zero(before.Balance.Cmp(after.Balance))
	s.Require().Equal(before.ReqCount+1, after.ReqCount)
	commitment, err = s.coord.GetRequestCommitment(ctx, done, NewRequestIDRequest(s.coordinator, id))
	s.Require().NoError(err)
	s.Require().True(commitment.IsZero())
	isFulfilled, err := abi.NewFunction("fulfilled", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Bool)).EncodeCall(id)
	s.Require().NoError(err)
	raw, err := bind.Call(ctx, s.client, done, s.mock, isFulfilled)
	s.Require().NoError(err)
	ok, err := DecodeBool(raw)
	s.Require().NoError(err)
	s.Require().True(ok)
	getWords := abi.NewFunction("getRandomWords", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Slice(abi.Uint256)))
	wordsData, err := getWords.EncodeCall(id)
	s.Require().NoError(err)
	raw, err = bind.Call(ctx, s.client, done, s.mock, wordsData)
	s.Require().NoError(err)
	vals, err := getWords.DecodeReturn(raw)
	s.Require().NoError(err)
	words := vals[0].([]any)
	s.Require().Len(words, int(s.NumWords))
	for i := range words {
		packed, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), fulfilled[0].OutputSeed, big.NewInt(int64(i)))
		s.Require().NoError(err)
		s.Require().Zero(new(big.Int).SetBytes(core.Keccak256(packed).Bytes()).Cmp(words[i].(*big.Int)), "word %d is not keccak256(outputSeed, %d)", i, i)
	}

	paymentText, _ := ops.FormatUnits(fulfilled[0].Payment, s.nd)
	s.T().Logf("VRFCoordinatorV2_5 %s Test07NativeRequest Result", s.coordinator)
	s.T().Logf("\tTx: %s (block %d, gas used %d)", hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tRandomWordsRequested: id %s preSeed %s", id, requested[0].PreSeed)
	s.T().Logf("\tRandomWordsFulfilled: tx %s (block %d, %d blocks later), payment %s %s, output seed %s", logs[0].TxHash, logs[0].BlockNumber, logs[0].BlockNumber-receipt.BlockNumber, paymentText, s.NativeSymbol, fulfilled[0].OutputSeed)
	for i := range words {
		s.T().Logf("\tword %d: %s", i, words[i])
	}
	s.T().Logf("summary: the consumer got keccak256(outputSeed, i) words and the native balance paid exactly the logged payment")
}

func (s *CoordinatorSuite) Test08LinkRequest() {
	if !s.Write || s.mock == nil {
		s.T().Skip("write flow is off or no consumer")
	}
	ctx := s.T().Context()
	before, err := s.coord.GetSubscription(ctx, nil, NewSubscriptionRequest(s.coordinator, s.sub))
	s.Require().NoError(err)
	data, err := abi.NewFunction("requestFromSubscription", abi.NewTypes(abi.Bytes32, abi.Uint256, abi.Uint16, abi.Uint32, abi.Uint32, abi.Bool), nil).EncodeCall(s.keyHash.Bytes(), s.sub, s.Confirmations, s.CallbackGasLimit, s.NumWords, false)
	s.Require().NoError(err)
	hash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), tx.NewDynamicFeeTxConfigurator(s.actor, s.mock, big.NewInt(0), data).WithGasLimitBuffer(s.LimitBuffer), s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "requestFromSubscription(LINK) reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.txs = append(s.txs, vrfTx{Step: "request (LINK)", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})

	requested, err := ExtractRandomWordsRequests(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(requested, 1)
	s.Require().Zero(requested[0].SubID.Cmp(s.sub))
	s.Require().True(requested[0].Sender.Equal(s.mock))
	native, err := DecodeExtraArgsV1(requested[0].ExtraArgs)
	s.Require().NoError(err)
	s.Require().False(native)
	id := requested[0].RequestID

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
	s.Require().Zero(fulfilled[0].SubID.Cmp(s.sub))
	s.Require().False(fulfilled[0].NativePayment)
	s.Require().True(fulfilled[0].Success)
	s.Require().Positive(fulfilled[0].Payment.Sign())
	s.paidSub[1].Add(s.paidSub[1], fulfilled[0].Payment)

	done := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(logs[0].BlockNumber))
	after, err := s.coord.GetSubscription(ctx, done, NewSubscriptionRequest(s.coordinator, s.sub))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(before.Balance, fulfilled[0].Payment).Cmp(after.Balance), "LINK balance %s - payment %s != %s", before.Balance, fulfilled[0].Payment, after.Balance)
	s.Require().Zero(before.NativeBalance.Cmp(after.NativeBalance))
	s.Require().Equal(before.ReqCount+1, after.ReqCount)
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

	paymentText, _ := ops.FormatUnits(fulfilled[0].Payment, 18)
	s.T().Logf("VRFCoordinatorV2_5 %s Test08LinkRequest Result", s.coordinator)
	s.T().Logf("\tTx: %s (block %d, gas used %d)", hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tRandomWordsRequested: id %s, extraArgs %s", id, encoding.Hex.EncodePrefixed(requested[0].ExtraArgs))
	s.T().Logf("\tRandomWordsFulfilled: tx %s (block %d, %d blocks later), payment %s LINK", logs[0].TxHash, logs[0].BlockNumber, logs[0].BlockNumber-receipt.BlockNumber, paymentText)
	s.T().Logf("summary: LINK extraArgs bill the LINK balance only")
}

func (s *CoordinatorSuite) Test09SubscriptionOwnerTransfer() {
	if !s.Write || s.sub == nil {
		s.T().Skip("write flow is off or no subscription")
	}
	ctx := s.T().Context()
	signed, err := s.coord.RequestSubscriptionOwnerTransfer(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSubscriptionOwnerTransferRequest(s.coordinator, s.sub, s.helper))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "requestSubscriptionOwnerTransfer to the helper reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.txs = append(s.txs, vrfTx{Step: "propose helper as owner", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
	proposed, err := ExtractSubscriptionOwnerTransferRequests(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(proposed, 1)
	s.Require().True(proposed[0].From.Equal(s.actor))
	s.Require().True(proposed[0].To.Equal(s.helper))

	acceptData, err := EncodeAcceptSubscriptionOwnerTransfer(s.sub)
	s.Require().NoError(err)
	_, err = bind.Call(ctx, s.client, bind.NewCallOptions().WithFrom(s.stranger).WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), s.coordinator, acceptData)
	err = MapRevertError(err)
	s.Require().ErrorIs(err, ErrMustBeRequestedOwner)

	signed, err = s.coord.AcceptSubscriptionOwnerTransfer(ctx, bind.NewTransactOptions(s.helperKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSubscriptionRequest(s.coordinator, s.sub))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "helper acceptSubscriptionOwnerTransfer reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.txs = append(s.txs, vrfTx{Step: "helper accepts ownership", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
	transferred, err := ExtractSubscriptionOwnerTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transferred, 1)
	s.Require().True(transferred[0].From.Equal(s.actor))
	s.Require().True(transferred[0].To.Equal(s.helper))
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	sub, err := s.coord.GetSubscription(ctx, at, NewSubscriptionRequest(s.coordinator, s.sub))
	s.Require().NoError(err)
	s.Require().True(sub.Owner.Equal(s.helper))
	addData, err := EncodeAddConsumer(s.sub, s.stranger)
	s.Require().NoError(err)
	_, err = bind.Call(ctx, s.client, bind.NewCallOptions().WithFrom(s.actor).WithBlock(at.Block), s.coordinator, addData)
	err = MapRevertError(err)
	s.Require().ErrorIs(err, ErrMustBeSubOwner)

	signed, err = s.coord.RequestSubscriptionOwnerTransfer(ctx, bind.NewTransactOptions(s.helperKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSubscriptionOwnerTransferRequest(s.coordinator, s.sub, s.actor))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "helper requestSubscriptionOwnerTransfer back reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.txs = append(s.txs, vrfTx{Step: "helper proposes actor back", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})

	signed, err = s.coord.AcceptSubscriptionOwnerTransfer(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSubscriptionRequest(s.coordinator, s.sub))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "actor acceptSubscriptionOwnerTransfer reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.txs = append(s.txs, vrfTx{Step: "actor accepts ownership", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
	transferred, err = ExtractSubscriptionOwnerTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transferred, 1)
	s.Require().True(transferred[0].From.Equal(s.helper))
	s.Require().True(transferred[0].To.Equal(s.actor))
	sub, err = s.coord.GetSubscription(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewSubscriptionRequest(s.coordinator, s.sub))
	s.Require().NoError(err)
	s.Require().True(sub.Owner.Equal(s.actor))

	s.T().Logf("VRFCoordinatorV2_5 %s Test09SubscriptionOwnerTransfer Result", s.coordinator)
	s.T().Logf("\tactor -> helper %s and back, last tx %s (block %d)", s.helper, hash, receipt.BlockNumber)
	s.T().Logf("\ta stranger accepting reverts MustBeRequestedOwner, the old owner adding a consumer reverts MustBeSubOwner")
	s.T().Logf("summary: ownership moves only when the proposed owner accepts, and the actor owns the subscription again")
}

func (s *CoordinatorSuite) Test10RemoveConsumer() {
	if !s.Write || s.mock == nil {
		s.T().Skip("write flow is off or no consumer")
	}
	ctx := s.T().Context()
	pending, err := s.coord.PendingRequestExists(ctx, nil, NewSubscriptionRequest(s.coordinator, s.sub))
	s.Require().NoError(err)
	s.Require().False(pending)
	strangerData, err := EncodeRemoveConsumer(s.sub, s.stranger)
	s.Require().NoError(err)
	_, err = bind.Call(ctx, s.client, bind.NewCallOptions().WithFrom(s.actor), s.coordinator, strangerData)
	err = MapRevertError(err)
	s.Require().ErrorIs(err, ErrInvalidConsumer)

	signed, err := s.coord.RemoveConsumer(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewConsumerRequest(s.coordinator, s.sub, s.mock))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "removeConsumer reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.txs = append(s.txs, vrfTx{Step: "removeConsumer", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
	removed, err := ExtractSubscriptionConsumersRemoved(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(removed, 1)
	s.Require().True(removed[0].Consumer.Equal(s.mock))
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	sub, err := s.coord.GetSubscription(ctx, at, NewSubscriptionRequest(s.coordinator, s.sub))
	s.Require().NoError(err)
	s.Require().Empty(sub.Consumers)
	requestData, err := EncodeRequestRandomWords(s.keyHash, s.sub, s.Confirmations, s.CallbackGasLimit, s.NumWords, EncodeExtraArgsV1(true))
	s.Require().NoError(err)
	_, err = bind.Call(ctx, s.client, bind.NewCallOptions().WithFrom(s.mock).WithBlock(at.Block), s.coordinator, requestData)
	err = MapRevertError(err)
	s.Require().ErrorIs(err, ErrInvalidConsumer)

	s.T().Logf("VRFCoordinatorV2_5 %s Test10RemoveConsumer Result", s.coordinator)
	s.T().Logf("\tTx: %s (block %d, gas used %d)", hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tSubscriptionConsumerRemoved: id %s consumer %s", removed[0].SubID, removed[0].Consumer)
	s.T().Logf("summary: removing an unknown consumer reverts InvalidConsumer and the removed consumer can no longer request")
}

func (s *CoordinatorSuite) Test11CancelSubscription() {
	if !s.Write || s.sub == nil {
		s.T().Skip("write flow is off or no subscription")
	}
	ctx := s.T().Context()
	before, err := s.coord.GetSubscription(ctx, nil, NewSubscriptionRequest(s.coordinator, s.sub))
	s.Require().NoError(err)
	signed, err := s.coord.CancelSubscription(ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewCancelSubscriptionRequest(s.coordinator, s.sub, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "cancelSubscription reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.txs = append(s.txs, vrfTx{Step: "cancelSubscription", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})

	canceled, err := ExtractSubscriptionsCanceled(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(canceled, 1)
	s.Require().Zero(canceled[0].SubID.Cmp(s.sub))
	s.Require().True(canceled[0].To.Equal(s.actor))
	s.Require().Zero(canceled[0].AmountLink.Cmp(before.Balance))
	s.Require().Zero(canceled[0].AmountNative.Cmp(before.NativeBalance))
	s.Require().Zero(new(big.Int).Sub(s.fundedSub[0], s.paidSub[0]).Cmp(canceled[0].AmountNative))
	s.Require().Zero(new(big.Int).Sub(s.fundedSub[1], s.paidSub[1]).Cmp(canceled[0].AmountLink))
	s.refunded[0].Add(s.refunded[0], canceled[0].AmountNative)
	s.refunded[1].Add(s.refunded[1], canceled[0].AmountLink)
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].To.Equal(s.actor))
	s.Require().Zero(transfers[0].Value.Cmp(canceled[0].AmountLink))
	sub, err := s.coord.GetSubscription(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewSubscriptionRequest(s.coordinator, s.sub))
	s.Require().Nil(sub)
	s.Require().ErrorIs(err, ErrInvalidSubscription)
	canceledID := s.sub
	s.sub = nil

	nativeText, _ := ops.FormatUnits(canceled[0].AmountNative, s.nd)
	linkText, _ := ops.FormatUnits(canceled[0].AmountLink, 18)
	s.T().Logf("VRFCoordinatorV2_5 %s Test11CancelSubscription Result", s.coordinator)
	s.T().Logf("\tTx: %s (block %d, gas used %d)", hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tSubscriptionCanceled: id %s refunded %s %s and %s LINK to %s", canceledID, nativeText, s.NativeSymbol, linkText, canceled[0].To)
	s.T().Logf("summary: the refund is funding minus the two logged payments and the subscription no longer exists")
}

func (s *CoordinatorSuite) TearDownSuite() {
	if !s.Write {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	s.T().Logf("==================== Cleanup: chain %d ====================", s.ChainID)
	if s.sub != nil {
		sub, err := s.coord.GetSubscription(ctx, nil, NewSubscriptionRequest(s.coordinator, s.sub))
		if err == nil {
			ownerKey := s.key
			if sub.Owner.Equal(s.helper) {
				ownerKey = s.helperKey
			}
			deadline := time.Now().Add(s.FulfillTimeout)
			pending, _ := s.coord.PendingRequestExists(ctx, nil, NewSubscriptionRequest(s.coordinator, s.sub))
			for pending && time.Now().Before(deadline) {
				time.Sleep(5 * time.Second)
				pending, _ = s.coord.PendingRequestExists(ctx, nil, NewSubscriptionRequest(s.coordinator, s.sub))
			}
			signed, err := s.coord.CancelSubscription(ctx, bind.NewTransactOptions(ownerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewCancelSubscriptionRequest(s.coordinator, s.sub, s.actor))
			if err == nil {
				hash, _ := signed.Hash()
				receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
				err = waitErr
				if waitErr == nil && receipt.EffectiveGasPrice != nil {
					canceled, _ := ExtractSubscriptionsCanceled(receipt.Logs)
					if len(canceled) == 1 {
						s.refunded[0].Add(s.refunded[0], canceled[0].AmountNative)
						s.refunded[1].Add(s.refunded[1], canceled[0].AmountLink)
					}
					s.txs = append(s.txs, vrfTx{Step: "cleanup cancelSubscription", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
				}
			}
			s.T().Logf("\tcancel leftover subscription %s owned by %s (pending %t): err %v", s.sub, sub.Owner, pending, err)
		}
	}

	var helperHex, priceHex string
	helperLeft := big.NewInt(0)
	if err := s.client.Call(ctx, rpc.ETHGetBalance("helper", s.helper.String(), rpc.BlockTagLatest, &helperHex)); err == nil {
		helperLeft, _ = encoding.Hex.DecodeBig(helperHex)
	}
	if err := s.client.Call(ctx, rpc.ETHGasPrice("price", &priceHex)); err == nil && helperLeft.Sign() > 0 {
		price, _ := encoding.Hex.DecodeBig(priceHex)
		price = new(big.Int).Div(new(big.Int).Mul(price, big.NewInt(3)), big.NewInt(2))
		var gasHex string
		gas := uint64(21_000)
		if err := s.client.Call(ctx, rpc.ETHEstimateGas("gas", rpc.NewCallArgs(s.helper.String(), "0x1", "0x").WithTo(s.actor.String()), rpc.BlockTagLatest, nil, &gasHex)); err == nil {
			gas, _ = strconv.ParseUint(gasHex, 0, 64)
			gas = gas * 3 / 2
		}
		reserve := new(big.Int).Mul(price, new(big.Int).SetUint64(gas))
		if helperLeft.Cmp(reserve) > 0 {
			value := new(big.Int).Sub(helperLeft, reserve)
			hash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), tx.NewDynamicFeeTxConfigurator(s.helper, s.actor, value, nil).WithGasLimit(gas).WithGasFeeCap(price).WithGasTipCap(price), s.helperKey)
			if err == nil {
				receipt, waitErr := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
				err = waitErr
				if waitErr == nil && receipt.EffectiveGasPrice != nil {
					s.swept.Add(s.swept, value)
					s.txs = append(s.txs, vrfTx{Step: "sweep helper", Hash: hash, Block: receipt.BlockNumber, Gas: receipt.GasUsed, Price: receipt.EffectiveGasPrice, Fee: new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))})
				}
			}
			valueText, _ := ops.FormatUnits(value, s.nd)
			s.T().Logf("\tsweep %s %s from the helper back to the actor: err %v", valueText, s.NativeSymbol, err)
		}
	}
	if err := s.client.Call(ctx, rpc.ETHGetBalance("helper", s.helper.String(), rpc.BlockTagLatest, &helperHex)); err == nil {
		helperLeft, _ = encoding.Hex.DecodeBig(helperHex)
	}

	var nativeHex string
	endNative := big.NewInt(0)
	if err := s.client.Call(ctx, rpc.ETHGetBalance("native", s.actor.String(), rpc.BlockTagLatest, &nativeHex)); err == nil {
		endNative, _ = encoding.Hex.DecodeBig(nativeHex)
	}
	endLink, err := s.lt.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.token, s.actor))
	if err != nil {
		endLink = big.NewInt(0)
	}
	feeTotal := big.NewInt(0)
	var gasTotal uint64

	s.T().Logf("==================== Summary: chain %d ====================", s.ChainID)
	s.T().Logf("Transactions (%d)", len(s.txs))
	s.T().Logf("\t%-3s %-30s %-10s %-14s %-24s %s", "#", "step", "gas", "gas price", "fee ("+s.NativeSymbol+")", "tx")
	for i := range s.txs {
		feeTotal.Add(feeTotal, s.txs[i].Fee)
		gasTotal += s.txs[i].Gas
		priceText, _ := ops.FormatGwei(s.txs[i].Price)
		feeText, _ := ops.FormatUnits(s.txs[i].Fee, s.nd)
		s.T().Logf("\t%-3d %-30s %-10d %-14s %-24s %s (block %d)", i+1, s.txs[i].Step, s.txs[i].Gas, priceText+" gwei", feeText, s.txs[i].Hash, s.txs[i].Block)
	}
	feeTotalText, _ := ops.FormatUnits(feeTotal, s.nd)
	s.T().Logf("\ttotal gas %d, L2 execution fees %s %s (actor and helper, L1 data fees not included)", gasTotal, feeTotalText, s.NativeSymbol)

	fundedText, _ := ops.FormatUnits(s.funded, s.nd)
	sweptText, _ := ops.FormatUnits(s.swept, s.nd)
	leftText, _ := ops.FormatUnits(helperLeft, s.nd)
	s.T().Logf("Helper %s: funded %s %s, swept back %s %s, left %s %s", s.helper, fundedText, s.NativeSymbol, sweptText, s.NativeSymbol, leftText, s.NativeSymbol)
	s.T().Logf("Subscription  %-6s %-24s %-24s %s", "", "funded", "paid", "refunded")
	for i, unit := range []string{s.NativeSymbol, "LINK"} {
		d := s.nd
		if i == 1 {
			d = 18
		}
		fundedSubText, _ := ops.FormatUnits(s.fundedSub[i], d)
		paidSubText, _ := ops.FormatUnits(s.paidSub[i], d)
		refundedText, _ := ops.FormatUnits(s.refunded[i], d)
		s.T().Logf("\t%-6s %-24s %-24s %s", unit, fundedSubText, paidSubText, refundedText)
	}

	startNativeText, _ := ops.FormatUnits(s.startNative, s.nd)
	endNativeText, _ := ops.FormatUnits(endNative, s.nd)
	nativeDeltaText, _ := ops.FormatUnits(new(big.Int).Sub(endNative, s.startNative), s.nd)
	startLinkText, _ := ops.FormatUnits(s.startLink, 18)
	endLinkText, _ := ops.FormatUnits(endLink, 18)
	linkDeltaText, _ := ops.FormatUnits(new(big.Int).Sub(endLink, s.startLink), 18)
	s.T().Logf("Balances  %-6s %-26s %-26s %s", "", "start", "end", "change")
	s.T().Logf("\t%-6s %-26s %-26s %s", s.NativeSymbol, startNativeText, endNativeText, nativeDeltaText)
	s.T().Logf("\t%-6s %-26s %-26s %s", "LINK", startLinkText, endLinkText, linkDeltaText)
	s.Assert().Zero(new(big.Int).Sub(s.startLink, endLink).Cmp(s.paidSub[1]), "LINK spent is not the subscription LINK payment")
	if s.mock != nil {
		s.T().Logf("VRFConsumerMock %s stays deployed with no consumer role and no balance", s.mock)
	}
}
