package erc2771

import (
	"context"
	"errors"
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
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC2771Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	NicksFactoryHex     string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	ForwarderByteCode   string
	RecipientByteCode   string
	ForwarderName       string
	Salt                *types.Hash
	RequestGas          *big.Int

	ctx    context.Context
	cancel context.CancelFunc

	client     rpc.Client
	erc2771    *ERC2771
	relayerKey *types.PrivateKey
	relayer    *types.Address
	userKey    *types.PrivateKey
	user       *types.Address
	forwarder  *types.Address
	recipient  *types.Address
	chainID    *big.Int
	domain     *eip712.Domain

	recordFn     *abi.Function
	rejectFn     *abi.Function
	lastSenderFn *abi.Function
	lastDataFn   *abi.Function
	countsFn     *abi.Function
	recordedEvt  *abi.Event

	mu       *sync.Mutex
	totalFee *big.Int
}

func TestERC2771Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &ERC2771Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		ForwarderByteCode:   testenv.ERC2771ForwarderByteCodeHex,
		RecipientByteCode:   testenv.ERC2771RecipientMockByteCodeHex,
		ForwarderName:       "evmkit test ERC2771Forwarder",
		Salt:                core.Keccak256([]byte("go-evmkit-erc2771")),
		RequestGas:          big.NewInt(150_000),
	})
}

func (s *ERC2771Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc2771 = New(s.client)
	s.mu = &sync.Mutex{}
	s.totalFee = big.NewInt(0)
	s.recordFn = abi.NewFunction("record", abi.NewTypes(abi.Bytes), abi.NewTypes(abi.Address))
	s.rejectFn = abi.NewFunction("reject", nil, nil)
	s.lastSenderFn = abi.NewFunction("lastSender", nil, abi.NewTypes(abi.Address))
	s.lastDataFn = abi.NewFunction("lastData", nil, abi.NewTypes(abi.Bytes))
	s.countsFn = abi.NewFunction("counts", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	s.recordedEvt = abi.NewEvent("Recorded", []abi.EventParam{{Type: abi.Address, Indexed: true}, {Type: abi.Address, Indexed: true}, {Type: abi.Uint256}, {Type: abi.Bytes}}, false)

	relayerKey, err := types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.relayerKey = relayerKey
	s.relayer = core.PubkeyToAddress(relayerKey.PublicKey())
	userKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.userKey = userKey
	s.user = core.PubkeyToAddress(userKey.PublicKey())

	var chainIDHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHChainID("chainId", &chainIDHex)))
	s.chainID, err = encoding.Hex.DecodeBig(chainIDHex)
	s.Require().NoError(err)
	var relayerNativeHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("native", s.relayer.String(), rpc.BlockTagLatest, &relayerNativeHex)))
	s.T().Logf("SetupSuite: chainId %s, relayer %s holds %s wei", s.chainID, s.relayer, relayerNativeHex)
	s.T().Logf("SetupSuite: user %s (fresh key, never funded)", s.user)

	factory, err := types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)

	forwarderCode, err := encoding.Hex.Decode(s.ForwarderByteCode)
	s.Require().NoError(err)
	var forwarderSalt [32]byte
	copy(forwarderSalt[:], core.Keccak256(fmt.Appendf(nil, "%s-forwarder-%d", s.Salt, time.Now().UnixNano())).Bytes())
	forwarderDeployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(forwarderCode, abi.NewTypes(abi.String), []any{s.ForwarderName}), forwarderSalt)
	forwarderTx, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, forwarderDeployment))
	s.Require().NoError(err)
	forwarderHash, err := forwarderTx.Hash()
	s.Require().NoError(err)
	forwarderReceipt, err := tx.WaitForReceipt(s.ctx, s.client, forwarderHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(forwarderReceipt.Status, "forwarder deploy reverted")
	s.Require().NotNil(forwarderReceipt.EffectiveGasPrice)
	forwarderFee := new(big.Int).Mul(forwarderReceipt.EffectiveGasPrice, new(big.Int).SetUint64(forwarderReceipt.GasUsed))
	s.totalFee.Add(s.totalFee, forwarderFee)
	s.forwarder, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, forwarderDeployment))
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: deployed forwarder %s via Nick's factory %s, salt %s, init code %d bytes", s.forwarder, factory, encoding.Hex.EncodePrefixed(forwarderSalt[:]), len(forwarderCode))
	s.T().Logf("SetupSuite: forwarder deploy tx %s, block %d, gas used %d, fee %s wei", forwarderHash, forwarderReceipt.BlockNumber, forwarderReceipt.GasUsed, forwarderFee)

	recipientCode, err := encoding.Hex.Decode(s.RecipientByteCode)
	s.Require().NoError(err)
	var recipientSalt [32]byte
	copy(recipientSalt[:], core.Keccak256(fmt.Appendf(nil, "%s-recipient-%d", s.Salt, time.Now().UnixNano())).Bytes())
	recipientDeployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(recipientCode, abi.NewTypes(abi.Address), []any{s.forwarder}), recipientSalt)
	recipientTx, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, recipientDeployment))
	s.Require().NoError(err)
	recipientHash, err := recipientTx.Hash()
	s.Require().NoError(err)
	recipientReceipt, err := tx.WaitForReceipt(s.ctx, s.client, recipientHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(recipientReceipt.Status, "recipient deploy reverted")
	s.Require().NotNil(recipientReceipt.EffectiveGasPrice)
	recipientFee := new(big.Int).Mul(recipientReceipt.EffectiveGasPrice, new(big.Int).SetUint64(recipientReceipt.GasUsed))
	s.totalFee.Add(s.totalFee, recipientFee)
	s.recipient, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, recipientDeployment))
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: deployed recipient mock %s (trusts %s), salt %s, init code %d bytes", s.recipient, s.forwarder, encoding.Hex.EncodePrefixed(recipientSalt[:]), len(recipientCode))
	s.T().Logf("SetupSuite: recipient deploy tx %s, block %d, gas used %d, fee %s wei", recipientHash, recipientReceipt.BlockNumber, recipientReceipt.GasUsed, recipientFee)

	for _, deployed := range []*types.Address{s.forwarder, s.recipient} {
		s.Require().Eventually(func() bool {
			var codeHex string
			if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", deployed.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
				return false
			}
			code, err := encoding.Hex.Decode(codeHex)
			return err == nil && len(code) > 0
		}, 10*time.Second, s.ReceiptPollInterval, "no code visible at %s", deployed)
	}

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(recipientReceipt.BlockNumber))
	reported, err := s.erc2771.EIP712Domain(s.ctx, atBlock, erc5267.NewEIP712DomainRequest(s.forwarder))
	s.Require().NoError(err)
	s.domain, err = reported.Domain()
	s.Require().NoError(err)
	separator, err := eip712.DomainSeparator(s.domain)
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: eip712Domain fields 0x%02x, name %q, version %q, chainId %s, verifyingContract %s", reported.Fields, reported.Name, reported.Version, reported.ChainID, reported.VerifyingContract)
	s.T().Logf("SetupSuite: domain separator %s", separator)
}

func (s *ERC2771Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC2771Suite total fee spent by the relayer: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC2771Suite) Test01RecipientAndForwarderDiscovery() {
	var client IERC2771 = s.erc2771

	trusted, err := client.IsTrustedForwarder(s.ctx, nil, NewIsTrustedForwarderRequest(s.recipient, s.forwarder))
	s.Require().NoError(err)
	s.Require().True(trusted)
	untrusted, err := client.IsTrustedForwarder(s.ctx, nil, NewIsTrustedForwarderRequest(s.recipient, s.relayer))
	s.Require().NoError(err)
	s.Require().False(untrusted)
	got, err := client.TrustedForwarder(s.ctx, nil, NewContractRequest(s.recipient))
	s.Require().NoError(err)
	s.Require().True(got.Equal(s.forwarder))
	selfTrusted, selfErr := client.IsTrustedForwarder(s.ctx, nil, NewIsTrustedForwarderRequest(s.forwarder, s.forwarder))
	s.Require().Error(selfErr)
	s.Require().False(selfTrusted)

	reported, err := client.EIP712Domain(s.ctx, nil, erc5267.NewEIP712DomainRequest(s.forwarder))
	s.Require().NoError(err)
	s.Require().Equal(byte(0x0f), reported.Fields)
	s.Require().Equal(s.ForwarderName, s.domain.Name)
	s.Require().Equal("1", s.domain.Version)
	s.Require().Zero(s.chainID.Cmp(s.domain.ChainID))
	s.Require().True(s.forwarder.Equal(s.domain.VerifyingContract))
	s.Require().Nil(s.domain.Salt)
	nonce, err := client.Nonces(s.ctx, nil, NewNoncesRequest(s.forwarder, s.relayer))
	s.Require().NoError(err)
	s.Require().Zero(nonce.Sign())

	s.T().Logf("ERC2771 Test01RecipientAndForwarderDiscovery Result")
	s.T().Logf("\tRecipient %s trusts %s: %t, trusts relayer %s: %t, trustedForwarder() %s", s.recipient, s.forwarder, trusted, s.relayer, untrusted, got)
	s.T().Logf("\tForwarder %s has no isTrustedForwarder: %v", s.forwarder, selfErr)
	s.T().Logf("\tForwarder domain: fields 0x%02x, name %q, version %q, chainId %s; relayer forward nonce %s; typehash %s", reported.Fields, s.domain.Name, s.domain.Version, s.domain.ChainID, nonce, ForwardRequestTypehash)
}

func (s *ERC2771Suite) Test02ExecuteRelaysSenderAndValue() {
	nonce, err := s.erc2771.Nonces(s.ctx, nil, NewNoncesRequest(s.forwarder, s.user))
	s.Require().NoError(err)
	note := []byte("go-evmkit erc2771 Test02")
	recordCall, err := s.recordFn.EncodeCall(note)
	s.Require().NoError(err)
	request := NewForwardRequest(s.user, s.recipient, big.NewInt(7), s.RequestGas, nonce, uint64(time.Now().Add(time.Hour).Unix()), recordCall)
	sig, err := request.Sign(s.domain, s.userKey)
	s.Require().NoError(err)
	digest, err := request.Hash(s.domain)
	s.Require().NoError(err)
	signed := NewForwardRequestData(request, sig)
	s.T().Logf("Test02: request from %s to %s value %s gas %s nonce %s deadline %d data %d bytes", request.From, request.To, request.Value, request.Gas, request.Nonce, request.Deadline, len(request.Data))
	s.T().Logf("Test02: digest %s, signature v %d r 0x%064x s 0x%064x", digest, sig.LegacyV(), sig.R(), sig.S())

	valid, err := s.erc2771.Verify(s.ctx, nil, NewVerifyRequest(s.forwarder, signed))
	s.Require().NoError(err)
	s.Require().True(valid)
	s.Require().NoError(s.erc2771.CallExecute(s.ctx, bind.NewCallOptions().WithFrom(s.relayer), NewExecuteRequest(s.forwarder, signed)))

	sentTx, err := s.erc2771.Execute(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewExecuteRequest(s.forwarder, signed))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fee)
	s.mu.Unlock()
	s.T().Logf("Test02: relayer tx %s, block %d, gas used %d, fee %s wei, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, fee, len(receipt.Logs))

	events, err := ExtractExecutedForwardRequests(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Equal([]ExecutedForwardRequestEvent{*NewExecutedForwardRequestEvent(s.forwarder, s.user, nonce, true)}, events)
	var recorded []any
	for _, log := range receipt.Logs {
		topics, err := abi.TopicsFromHashes(log.Topics)
		s.Require().NoError(err)
		if len(topics) == 0 || !s.recordedEvt.Matches(topics[0]) {
			continue
		}
		s.Require().True(log.Address.Equal(s.recipient))
		recorded, err = s.recordedEvt.Decode(topics, log.Data)
		s.Require().NoError(err)
	}
	s.Require().NotNil(recorded)
	s.Require().True(recorded[0].(*types.Address).Equal(s.user))
	s.Require().True(recorded[1].(*types.Address).Equal(s.forwarder))
	s.Require().Equal(int64(7), recorded[2].(*big.Int).Int64())
	s.Require().Equal(recordCall, recorded[3].([]byte))

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	after, err := s.erc2771.Nonces(s.ctx, atBlock, NewNoncesRequest(s.forwarder, s.user))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(after))
	lastSenderData, err := bind.Call(s.ctx, s.client, atBlock, s.recipient, s.lastSenderFn.SelectorBytes())
	s.Require().NoError(err)
	lastSender, err := DecodeAddress(lastSenderData)
	s.Require().NoError(err)
	s.Require().True(lastSender.Equal(s.user))
	var recipientNativeHex, userNativeHex, userTxCountHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("recipient", s.recipient.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &recipientNativeHex)))
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("user", s.user.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &userNativeHex)))
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetTransactionCount("nonce", s.user.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &userTxCountHex)))
	s.Require().Equal("0x0", userNativeHex, "the user must not pay gas or value")
	s.Require().Equal("0x0", userTxCountHex, "the user never sends a transaction")
	recipientNative, err := encoding.Hex.DecodeBig(recipientNativeHex)
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(recipientNative.Int64(), int64(7))
	stale, err := s.erc2771.Verify(s.ctx, atBlock, NewVerifyRequest(s.forwarder, signed))
	s.Require().NoError(err)
	s.Require().False(stale)

	s.T().Logf("ERC2771 Test02ExecuteRelaysSenderAndValue Result")
	s.T().Logf("\tUser %s (0 native, 0 txs) called record via forwarder %s; relayer %s paid tx %s (block %d, gas %d, value 7)", s.user, s.forwarder, s.relayer, hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tExecutedForwardRequest signer %s nonce %s success %t; Recorded sender %s caller %s value %s data %d bytes", events[0].Signer, events[0].Nonce, events[0].Success, recorded[0], recorded[1], recorded[2], len(recorded[3].([]byte)))
	s.T().Logf("\tNonce %s -> %s, recipient lastSender %s, recipient balance %s wei, verify after execution %t", nonce, after, lastSender, recipientNative, stale)
}

func (s *ERC2771Suite) Test03ReplayIsRejected() {
	nonce, err := s.erc2771.Nonces(s.ctx, nil, NewNoncesRequest(s.forwarder, s.user))
	s.Require().NoError(err)
	recordCall, err := s.recordFn.EncodeCall([]byte("go-evmkit erc2771 Test03"))
	s.Require().NoError(err)
	request := NewForwardRequest(s.user, s.recipient, big.NewInt(0), s.RequestGas, nonce, uint64(time.Now().Add(time.Hour).Unix()), recordCall)
	sig, err := request.Sign(s.domain, s.userKey)
	s.Require().NoError(err)
	signed := NewForwardRequestData(request, sig)

	sentTx, err := s.erc2771.Execute(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewExecuteRequest(s.forwarder, signed))
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "first execute reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fee)
	s.mu.Unlock()
	s.T().Logf("Test03: first execute tx %s, block %d, gas used %d, fee %s wei", hash, receipt.BlockNumber, receipt.GasUsed, fee)

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)).WithFrom(s.relayer)
	valid, err := s.erc2771.Verify(s.ctx, atBlock, NewVerifyRequest(s.forwarder, signed))
	s.Require().NoError(err)
	s.Require().False(valid)
	callErr := s.erc2771.CallExecute(s.ctx, atBlock, NewExecuteRequest(s.forwarder, signed))
	s.Require().ErrorIs(callErr, ErrInvalidSigner)
	signerErr, ok := errors.AsType[*InvalidSignerError](callErr)
	s.Require().True(ok)
	s.Require().True(signerErr.From.Equal(s.user))
	s.Require().False(signerErr.Signer.Equal(s.user))
	signedTx, replayErr := s.erc2771.Execute(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewExecuteRequest(s.forwarder, signed))
	s.Require().ErrorIs(replayErr, ErrInvalidSigner)
	s.Require().Nil(signedTx)

	s.T().Logf("ERC2771 Test03ReplayIsRejected Result")
	s.T().Logf("\tRequest nonce %s executed in tx %s; replay verify %t", nonce, hash, valid)
	s.T().Logf("\tReplay eth_call: %v", callErr)
	s.T().Logf("\tReplay execute (estimate): %v", replayErr)
}

func (s *ERC2771Suite) Test04ExpiredRequestIsRejected() {
	nonce, err := s.erc2771.Nonces(s.ctx, nil, NewNoncesRequest(s.forwarder, s.user))
	s.Require().NoError(err)
	recordCall, err := s.recordFn.EncodeCall([]byte("go-evmkit erc2771 Test04"))
	s.Require().NoError(err)
	deadline := uint64(time.Now().Add(-time.Hour).Unix())
	request := NewForwardRequest(s.user, s.recipient, big.NewInt(0), s.RequestGas, nonce, deadline, recordCall)
	sig, err := request.Sign(s.domain, s.userKey)
	s.Require().NoError(err)
	signed := NewForwardRequestData(request, sig)

	valid, err := s.erc2771.Verify(s.ctx, nil, NewVerifyRequest(s.forwarder, signed))
	s.Require().NoError(err)
	s.Require().False(valid)
	callErr := s.erc2771.CallExecute(s.ctx, bind.NewCallOptions().WithFrom(s.relayer), NewExecuteRequest(s.forwarder, signed))
	s.Require().ErrorIs(callErr, ErrExpiredRequest)
	expiredErr, ok := errors.AsType[*ExpiredRequestError](callErr)
	s.Require().True(ok)
	s.Require().Equal(deadline, expiredErr.Deadline)
	signedTx, execErr := s.erc2771.Execute(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewExecuteRequest(s.forwarder, signed))
	s.Require().ErrorIs(execErr, ErrExpiredRequest)
	s.Require().Nil(signedTx)
	after, err := s.erc2771.Nonces(s.ctx, nil, NewNoncesRequest(s.forwarder, s.user))
	s.Require().NoError(err)
	s.Require().Zero(nonce.Cmp(after))

	s.T().Logf("ERC2771 Test04ExpiredRequestIsRejected Result")
	s.T().Logf("\tDeadline %d (an hour ago), nonce %s unchanged, verify %t", deadline, after, valid)
	s.T().Logf("\teth_call: %v", callErr)
	s.T().Logf("\texecute (estimate): %v", execErr)
}

func (s *ERC2771Suite) Test05ForgedSignerIsRejected() {
	nonce, err := s.erc2771.Nonces(s.ctx, nil, NewNoncesRequest(s.forwarder, s.user))
	s.Require().NoError(err)
	recordCall, err := s.recordFn.EncodeCall([]byte("go-evmkit erc2771 Test05"))
	s.Require().NoError(err)
	forgerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	forger := core.PubkeyToAddress(forgerKey.PublicKey())
	request := NewForwardRequest(s.user, s.recipient, big.NewInt(0), s.RequestGas, nonce, uint64(time.Now().Add(time.Hour).Unix()), recordCall)
	sig, err := request.Sign(s.domain, forgerKey)
	s.Require().NoError(err)
	signed := NewForwardRequestData(request, sig)

	valid, err := s.erc2771.Verify(s.ctx, nil, NewVerifyRequest(s.forwarder, signed))
	s.Require().NoError(err)
	s.Require().False(valid)
	callErr := s.erc2771.CallExecute(s.ctx, bind.NewCallOptions().WithFrom(s.relayer), NewExecuteRequest(s.forwarder, signed))
	s.Require().ErrorIs(callErr, ErrInvalidSigner)
	signerErr, ok := errors.AsType[*InvalidSignerError](callErr)
	s.Require().True(ok)
	s.Require().Equal(NewInvalidSignerError(forger, s.user), signerErr)

	otherDomain := eip712.NewDomain(s.domain.Name, s.domain.Version, new(big.Int).Add(s.chainID, big.NewInt(1)), s.forwarder, nil)
	crossSig, err := request.Sign(otherDomain, s.userKey)
	s.Require().NoError(err)
	crossErr := s.erc2771.CallExecute(s.ctx, bind.NewCallOptions().WithFrom(s.relayer), NewExecuteRequest(s.forwarder, NewForwardRequestData(request, crossSig)))
	s.Require().ErrorIs(crossErr, ErrInvalidSigner)
	crossSignerErr, ok := errors.AsType[*InvalidSignerError](crossErr)
	s.Require().True(ok)
	s.Require().True(crossSignerErr.From.Equal(s.user))
	s.Require().False(crossSignerErr.Signer.Equal(s.user))

	s.T().Logf("ERC2771 Test05ForgedSignerIsRejected Result")
	s.T().Logf("\tRequest from %s signed by forger %s: verify %t, %v", s.user, forger, valid, callErr)
	s.T().Logf("\tSigned by the user for chainId %s: %v", otherDomain.ChainID, crossErr)
}

func (s *ERC2771Suite) Test06UntrustfulTargetIsRejected() {
	nonce, err := s.erc2771.Nonces(s.ctx, nil, NewNoncesRequest(s.forwarder, s.user))
	s.Require().NoError(err)
	deadline := uint64(time.Now().Add(time.Hour).Unix())

	selfRequest := NewForwardRequest(s.user, s.forwarder, big.NewInt(0), s.RequestGas, nonce, deadline, EncodeTrustedForwarder())
	selfSig, err := selfRequest.Sign(s.domain, s.userKey)
	s.Require().NoError(err)
	selfSigned := NewForwardRequestData(selfRequest, selfSig)
	selfValid, err := s.erc2771.Verify(s.ctx, nil, NewVerifyRequest(s.forwarder, selfSigned))
	s.Require().NoError(err)
	s.Require().False(selfValid)
	selfErr := s.erc2771.CallExecute(s.ctx, bind.NewCallOptions().WithFrom(s.relayer), NewExecuteRequest(s.forwarder, selfSigned))
	s.Require().ErrorIs(selfErr, ErrUntrustfulTarget)
	selfTarget, ok := errors.AsType[*UntrustfulTargetError](selfErr)
	s.Require().True(ok)
	s.Require().Equal(NewUntrustfulTargetError(s.forwarder, s.forwarder), selfTarget)

	eoaRequest := NewForwardRequest(s.user, s.relayer, big.NewInt(0), s.RequestGas, nonce, deadline, nil)
	eoaSig, err := eoaRequest.Sign(s.domain, s.userKey)
	s.Require().NoError(err)
	eoaSigned := NewForwardRequestData(eoaRequest, eoaSig)
	eoaErr := s.erc2771.CallExecute(s.ctx, bind.NewCallOptions().WithFrom(s.relayer), NewExecuteRequest(s.forwarder, eoaSigned))
	s.Require().ErrorIs(eoaErr, ErrUntrustfulTarget)
	eoaTarget, ok := errors.AsType[*UntrustfulTargetError](eoaErr)
	s.Require().True(ok)
	s.Require().Equal(NewUntrustfulTargetError(s.relayer, s.forwarder), eoaTarget)
	signedTx, execErr := s.erc2771.Execute(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewExecuteRequest(s.forwarder, eoaSigned))
	s.Require().ErrorIs(execErr, ErrUntrustfulTarget)
	s.Require().Nil(signedTx)

	s.T().Logf("ERC2771 Test06UntrustfulTargetIsRejected Result")
	s.T().Logf("\tTarget = forwarder: verify %t, %v", selfValid, selfErr)
	s.T().Logf("\tTarget = EOA %s: %v", s.relayer, eoaErr)
	s.T().Logf("\texecute (estimate): %v", execErr)
}

func (s *ERC2771Suite) Test07FailedCallAndMismatchedValue() {
	nonce, err := s.erc2771.Nonces(s.ctx, nil, NewNoncesRequest(s.forwarder, s.user))
	s.Require().NoError(err)
	deadline := uint64(time.Now().Add(time.Hour).Unix())

	rejectRequest := NewForwardRequest(s.user, s.recipient, big.NewInt(0), s.RequestGas, nonce, deadline, s.rejectFn.SelectorBytes())
	rejectSig, err := rejectRequest.Sign(s.domain, s.userKey)
	s.Require().NoError(err)
	rejectSigned := NewForwardRequestData(rejectRequest, rejectSig)
	rejectValid, err := s.erc2771.Verify(s.ctx, nil, NewVerifyRequest(s.forwarder, rejectSigned))
	s.Require().NoError(err)
	s.Require().True(rejectValid)
	failedErr := s.erc2771.CallExecute(s.ctx, bind.NewCallOptions().WithFrom(s.relayer), NewExecuteRequest(s.forwarder, rejectSigned))
	s.Require().ErrorIs(failedErr, ErrFailedCall)
	signedTx, execErr := s.erc2771.Execute(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewExecuteRequest(s.forwarder, rejectSigned))
	s.Require().ErrorIs(execErr, ErrFailedCall)
	s.Require().Nil(signedTx)

	recordCall, err := s.recordFn.EncodeCall([]byte("go-evmkit erc2771 Test07"))
	s.Require().NoError(err)
	valueRequest := NewForwardRequest(s.user, s.recipient, big.NewInt(7), s.RequestGas, nonce, deadline, recordCall)
	valueSig, err := valueRequest.Sign(s.domain, s.userKey)
	s.Require().NoError(err)
	executeCall, err := EncodeExecute(NewForwardRequestData(valueRequest, valueSig))
	s.Require().NoError(err)
	_, lowErr := bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.relayer), s.forwarder, executeCall)
	lowErr = MapRevertError(lowErr)
	s.Require().ErrorIs(lowErr, ErrMismatchedValue)
	lowValue, ok := errors.AsType[*MismatchedValueError](lowErr)
	s.Require().True(ok)
	s.Require().Equal(int64(7), lowValue.RequestedValue.Int64())
	s.Require().Equal(int64(0), lowValue.MsgValue.Int64())
	_, highErr := bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.relayer).WithValue(big.NewInt(8)), s.forwarder, executeCall)
	highErr = MapRevertError(highErr)
	highValue, ok := errors.AsType[*MismatchedValueError](highErr)
	s.Require().True(ok)
	s.Require().Equal(int64(7), highValue.RequestedValue.Int64())
	s.Require().Equal(int64(8), highValue.MsgValue.Int64())
	s.Require().NoError(s.erc2771.CallExecute(s.ctx, bind.NewCallOptions().WithFrom(s.relayer), NewExecuteRequest(s.forwarder, NewForwardRequestData(valueRequest, valueSig))))
	optsErr := s.erc2771.CallExecute(s.ctx, bind.NewCallOptions().WithFrom(s.relayer).WithValue(big.NewInt(7)), NewExecuteRequest(s.forwarder, NewForwardRequestData(valueRequest, valueSig)))
	s.Require().ErrorIs(optsErr, bind.ErrInvalidOptions)

	s.T().Logf("ERC2771 Test07FailedCallAndMismatchedValue Result")
	s.T().Logf("\treject(): verify %t (signature is fine), eth_call %v, execute %v", rejectValid, failedErr, execErr)
	s.T().Logf("\tRaw execute with msg.value 0: %v", lowErr)
	s.T().Logf("\tRaw execute with msg.value 8: %v", highErr)
	s.T().Logf("\tCallExecute sets msg.value 7 itself; opts.Value rejected: %v", optsErr)
}

func (s *ERC2771Suite) Test08ExecuteBatchWithoutRefundReceiver() {
	nonce, err := s.erc2771.Nonces(s.ctx, nil, NewNoncesRequest(s.forwarder, s.user))
	s.Require().NoError(err)
	deadline := uint64(time.Now().Add(time.Hour).Unix())
	countData, err := s.countsFn.EncodeCall(s.user)
	s.Require().NoError(err)
	countBefore, err := bind.Call(s.ctx, s.client, nil, s.recipient, countData)
	s.Require().NoError(err)
	before, err := DecodeNonces(countBefore)
	s.Require().NoError(err)

	requests := make([]ForwardRequestData, 3)
	for i := range requests {
		recordCall, err := s.recordFn.EncodeCall(fmt.Appendf(nil, "go-evmkit erc2771 Test08 #%d", i))
		s.Require().NoError(err)
		request := NewForwardRequest(s.user, s.recipient, big.NewInt(int64(i+1)), s.RequestGas, new(big.Int).Add(nonce, big.NewInt(int64(i))), deadline, recordCall)
		sig, err := request.Sign(s.domain, s.userKey)
		s.Require().NoError(err)
		requests[i] = *NewForwardRequestData(request, sig)
	}
	batch := NewExecuteBatchRequest(s.forwarder, requests, nil)
	s.Require().Equal(int64(6), batch.TotalValue().Int64())

	expired := NewForwardRequest(s.user, s.recipient, big.NewInt(0), s.RequestGas, new(big.Int).Add(nonce, big.NewInt(3)), uint64(time.Now().Add(-time.Hour).Unix()), nil)
	expiredSig, err := expired.Sign(s.domain, s.userKey)
	s.Require().NoError(err)
	atomicErr := s.erc2771.CallExecuteBatch(s.ctx, bind.NewCallOptions().WithFrom(s.relayer), NewExecuteBatchRequest(s.forwarder, append(append([]ForwardRequestData{}, requests...), *NewForwardRequestData(expired, expiredSig)), nil))
	s.Require().ErrorIs(atomicErr, ErrExpiredRequest)
	s.Require().NoError(s.erc2771.CallExecuteBatch(s.ctx, bind.NewCallOptions().WithFrom(s.relayer), batch))

	signed, err := s.erc2771.ExecuteBatch(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), batch)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "executeBatch reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fee)
	s.mu.Unlock()

	events, err := ExtractExecutedForwardRequests(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Equal([]ExecutedForwardRequestEvent{
		*NewExecutedForwardRequestEvent(s.forwarder, s.user, nonce, true),
		*NewExecutedForwardRequestEvent(s.forwarder, s.user, new(big.Int).Add(nonce, big.NewInt(1)), true),
		*NewExecutedForwardRequestEvent(s.forwarder, s.user, new(big.Int).Add(nonce, big.NewInt(2)), true),
	}, events)
	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	after, err := s.erc2771.Nonces(s.ctx, atBlock, NewNoncesRequest(s.forwarder, s.user))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(3)).Cmp(after))
	countAfter, err := bind.Call(s.ctx, s.client, atBlock, s.recipient, countData)
	s.Require().NoError(err)
	counted, err := DecodeNonces(countAfter)
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(before, big.NewInt(3)).Cmp(counted))

	s.T().Logf("ERC2771 Test08ExecuteBatchWithoutRefundReceiver Result")
	s.T().Logf("\tAtomic batch with an expired 4th request: %v", atomicErr)
	s.T().Logf("\tBatch of 3 (nonces %s..%s, total value %s) tx %s, block %d, gas %d, fee %s wei", nonce, new(big.Int).Sub(after, big.NewInt(1)), batch.TotalValue(), hash, receipt.BlockNumber, receipt.GasUsed, fee)
	s.T().Logf("\tEvents %d, nonce %s -> %s, recipient counts[user] %s -> %s", len(events), nonce, after, before, counted)
}

func (s *ERC2771Suite) Test09ExecuteBatchRefundsSkippedRequests() {
	nonce, err := s.erc2771.Nonces(s.ctx, nil, NewNoncesRequest(s.forwarder, s.user))
	s.Require().NoError(err)
	deadline := uint64(time.Now().Add(time.Hour).Unix())
	refundKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	refund := core.PubkeyToAddress(refundKey.PublicKey())

	recordCall, err := s.recordFn.EncodeCall([]byte("go-evmkit erc2771 Test09"))
	s.Require().NoError(err)
	valid := NewForwardRequest(s.user, s.recipient, big.NewInt(3), s.RequestGas, nonce, deadline, recordCall)
	validSig, err := valid.Sign(s.domain, s.userKey)
	s.Require().NoError(err)
	expired := NewForwardRequest(s.user, s.recipient, big.NewInt(5), s.RequestGas, new(big.Int).Add(nonce, big.NewInt(1)), uint64(time.Now().Add(-time.Hour).Unix()), recordCall)
	expiredSig, err := expired.Sign(s.domain, s.userKey)
	s.Require().NoError(err)
	failing := NewForwardRequest(s.user, s.recipient, big.NewInt(0), s.RequestGas, new(big.Int).Add(nonce, big.NewInt(1)), deadline, s.rejectFn.SelectorBytes())
	failingSig, err := failing.Sign(s.domain, s.userKey)
	s.Require().NoError(err)
	forgerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	forged := NewForwardRequest(s.user, s.recipient, big.NewInt(11), s.RequestGas, new(big.Int).Add(nonce, big.NewInt(2)), deadline, recordCall)
	forgedSig, err := forged.Sign(s.domain, forgerKey)
	s.Require().NoError(err)
	batch := NewExecuteBatchRequest(s.forwarder, []ForwardRequestData{
		*NewForwardRequestData(valid, validSig),
		*NewForwardRequestData(expired, expiredSig),
		*NewForwardRequestData(failing, failingSig),
		*NewForwardRequestData(forged, forgedSig),
	}, refund)
	s.Require().Equal(int64(19), batch.TotalValue().Int64())
	s.Require().NoError(s.erc2771.CallExecuteBatch(s.ctx, bind.NewCallOptions().WithFrom(s.relayer), batch))

	signed, err := s.erc2771.ExecuteBatch(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), batch)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "executeBatch reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fee)
	s.mu.Unlock()

	events, err := ExtractExecutedForwardRequests(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Equal([]ExecutedForwardRequestEvent{
		*NewExecutedForwardRequestEvent(s.forwarder, s.user, nonce, true),
		*NewExecutedForwardRequestEvent(s.forwarder, s.user, new(big.Int).Add(nonce, big.NewInt(1)), false),
	}, events)
	atBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber)
	after, err := s.erc2771.Nonces(s.ctx, bind.NewCallOptions().WithBlock(atBlock), NewNoncesRequest(s.forwarder, s.user))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(2)).Cmp(after))
	var refundHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("refund", refund.String(), atBlock, &refundHex)))
	s.Require().Equal("0x10", refundHex, "expired 5 + forged 11 are refunded, executed 3 is not")

	s.T().Logf("ERC2771 Test09ExecuteBatchRefundsSkippedRequests Result")
	s.T().Logf("\tBatch: valid (3 wei), expired (5 wei, skipped), reject() (0 wei, executed and failed), forged (11 wei, skipped); msg.value %s", batch.TotalValue())
	s.T().Logf("\tTx %s, block %d, gas %d, fee %s wei; events %d (success %t, %t)", hash, receipt.BlockNumber, receipt.GasUsed, fee, len(events), events[0].Success, events[1].Success)
	s.T().Logf("\tNonce %s -> %s, refund receiver %s got %s wei", nonce, after, refund, refundHex)
}

func (s *ERC2771Suite) Test10DirectCallIgnoresAppendedSender() {
	recordCall, err := s.recordFn.EncodeCall([]byte("go-evmkit erc2771 Test10"))
	s.Require().NoError(err)
	spoofed, err := AppendSender(recordCall, s.user)
	s.Require().NoError(err)

	cfg := tx.NewDynamicFeeTxConfigurator(s.relayer, s.recipient, big.NewInt(0), spoofed)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.relayerKey)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "direct record reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fee)
	s.mu.Unlock()

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	lastSenderData, err := bind.Call(s.ctx, s.client, atBlock, s.recipient, s.lastSenderFn.SelectorBytes())
	s.Require().NoError(err)
	lastSender, err := DecodeAddress(lastSenderData)
	s.Require().NoError(err)
	s.Require().True(lastSender.Equal(s.relayer))
	lastDataRaw, err := bind.Call(s.ctx, s.client, atBlock, s.recipient, s.lastDataFn.SelectorBytes())
	s.Require().NoError(err)
	lastData, err := s.lastDataFn.DecodeSingleReturn[[]byte](lastDataRaw)
	s.Require().NoError(err)
	s.Require().Equal(spoofed, lastData)
	original, claimed, err := SplitSender(lastData)
	s.Require().NoError(err)
	s.Require().Equal(recordCall, original)
	s.Require().True(claimed.Equal(s.user))
	events, err := ExtractExecutedForwardRequests(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(events)

	s.T().Logf("ERC2771 Test10DirectCallIgnoresAppendedSender Result")
	s.T().Logf("\tRelayer %s called recipient directly with %s appended (tx %s, block %d, gas %d, fee %s wei)", s.relayer, claimed, hash, receipt.BlockNumber, receipt.GasUsed, fee)
	s.T().Logf("\tRecipient resolved sender %s (msg.sender), kept the full %d-byte calldata; no ExecutedForwardRequest events", lastSender, len(lastData))
}
