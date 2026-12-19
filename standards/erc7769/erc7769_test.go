package erc7769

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
	"github.com/ninja-protocol-labs/go-evmkit/protocols/arbitrum/nodeinterface"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip7702"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4337"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC7769Suite struct {
	suite.Suite

	PrivateKeyHex       string
	RPCURL              string
	ChainID             *big.Int
	EntryPointHex       string
	Simple7702Hex       string
	FactoryHex          string
	NodeInterfaceHex    string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	OpPollInterval      time.Duration
	OpTimeout           time.Duration
	LimitBuffer         uint64

	client        rpc.Client
	bundler       *Bundler
	key           *types.PrivateKey
	from          *types.Address
	entryPoint    *types.Address
	delegate      *types.Address
	factory       *types.Address
	nodeInterface *types.Address
	recipient     *types.Address
	salt          *big.Int
	accountKey    *types.PrivateKey
	account       *types.Address

	mu          *sync.Mutex
	totalFee    *big.Int
	authorities []*types.PrivateKey
}

func TestERC7769Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.EntryPointV08 == "" {
		t.Skip("testenv: no EntryPoint v0.8 configured for this network")
	}

	suite.Run(t, &ERC7769Suite{
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		RPCURL:              c.RPCURL,
		ChainID:             big.NewInt(int64(c.Constant.ChainID)),
		EntryPointHex:       c.Addresses.Standard.EntryPointV08,
		Simple7702Hex:       c.Addresses.Standard.Simple7702Account,
		FactoryHex:          c.Addresses.Standard.SimpleAccountFactoryV08,
		NodeInterfaceHex:    c.Addresses.Protocol.Arbitrum.NodeInterface,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		OpPollInterval:      2 * time.Second,
		OpTimeout:           3 * time.Minute,
		LimitBuffer:         150,
	})
}

func (s *ERC7769Suite) SetupSuite() {
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.bundler = New(s.client)
	s.mu = &sync.Mutex{}
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	s.entryPoint, err = types.NewAddressFromHex(s.EntryPointHex)
	s.Require().NoError(err)
	if s.Simple7702Hex != "" {
		s.delegate, err = types.NewAddressFromHex(s.Simple7702Hex)
		s.Require().NoError(err)
	}
	if s.FactoryHex != "" {
		s.factory, err = types.NewAddressFromHex(s.FactoryHex)
		s.Require().NoError(err)
	}
	if s.NodeInterfaceHex != "" {
		s.nodeInterface, err = types.NewAddressFromHex(s.NodeInterfaceHex)
		s.Require().NoError(err)
	}

	runtime := fmt.Appendf(nil, "go-evmkit-erc7769-%d", time.Now().UnixNano())
	s.recipient = types.NewAddressFromBytes(core.Keccak256(fmt.Appendf(nil, "%s-recipient", runtime)).Bytes()[12:])
	s.salt = new(big.Int).SetBytes(core.Keccak256(fmt.Appendf(nil, "%s-salt", runtime)).Bytes())

	var nativeHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("balance", s.from.String(), rpc.BlockTagLatest, &nativeHex)))
	s.T().Logf("SetupSuite: chain %s, actor %s holds %s wei", s.ChainID, s.from, nativeHex)
	s.T().Logf("SetupSuite: EntryPoint %s, Simple7702Account %s, SimpleAccountFactory %s, NodeInterface %s", s.entryPoint, s.delegate, s.factory, s.nodeInterface)
	s.T().Logf("SetupSuite: recipient %s, factory salt %s; op poll %s up to %s", s.recipient, s.salt, s.OpPollInterval, s.OpTimeout)
}

func (s *ERC7769Suite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()

	if len(s.authorities) > 0 {
		revocations := make([]core.Authorization, len(s.authorities))
		for i, authorityKey := range s.authorities {
			authority := core.PubkeyToAddress(authorityKey.PublicKey())
			var nonceHex string
			s.Require().NoError(s.client.Call(ctx, rpc.ETHGetTransactionCount("nonce", authority.String(), rpc.BlockTagLatest, &nonceHex)))
			nonce, err := encoding.Hex.DecodeBig(nonceHex)
			s.Require().NoError(err)
			revocation, err := eip7702.NewRevocation(s.ChainID, nonce.Uint64())
			s.Require().NoError(err)
			s.Require().NoError(revocation.Sign(authorityKey))
			revocations[i] = *revocation
		}

		revokeCfg := tx.NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, revocations).WithGasLimitBuffer(s.LimitBuffer)
		var revokeBuilder tx.Builder = tx.NewSetCodeTxBuilder()
		if s.nodeInterface != nil {
			revokeBuilder = nodeinterface.NewSetCodeTxBuilder(s.nodeInterface)
		}
		revokeHash, err := tx.Submit(ctx, s.client, revokeBuilder, revokeCfg, s.key)
		s.Require().NoError(err)
		revokeReceipt, err := tx.WaitForReceipt(ctx, s.client, revokeHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(revokeReceipt.Status, "revocation transaction reverted")
		s.mu.Lock()
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(revokeReceipt.EffectiveGasPrice, new(big.Int).SetUint64(revokeReceipt.GasUsed)))
		s.mu.Unlock()
		s.T().Logf("TearDownSuite: revoked %d delegations (tx %s)", len(s.authorities), revokeHash)
	}

	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC7769Suite total spent (gas and account funding): %s %s", decimal, s.NativeSymbol)
	}
}

func (s *ERC7769Suite) Test01ChainAndEntryPoints() {
	chainID, err := s.bundler.ChainID(s.T().Context())
	s.Require().NoError(err)
	s.Require().Zero(chainID.Cmp(s.ChainID))

	entryPoints, err := s.bundler.SupportedEntryPoints(s.T().Context())
	s.Require().NoError(err)
	s.Require().NotEmpty(entryPoints)
	supported := false
	for _, entryPoint := range entryPoints {
		supported = supported || entryPoint.Equal(s.entryPoint)
	}
	s.Require().True(supported, "bundler does not list EntryPoint v0.8")

	s.T().Logf("ERC7769 Test01ChainAndEntryPoints Result")
	s.T().Logf("\teth_chainId %s", chainID)
	s.T().Logf("\teth_supportedEntryPoints %v (preferred %s)", entryPoints, entryPoints[0])
}

func (s *ERC7769Suite) Test02UnknownHash() {
	hash := types.NewHashFromBytes(core.Keccak256(fmt.Appendf(nil, "go-evmkit-erc7769-unknown-%d", time.Now().UnixNano())).Bytes())

	byHash, err := s.bundler.GetUserOperationByHash(s.T().Context(), NewUserOperationHashRequest(hash))
	s.Require().NoError(err)
	s.Require().Nil(byHash)
	receipt, err := s.bundler.GetUserOperationReceipt(s.T().Context(), NewUserOperationHashRequest(hash))
	s.Require().NoError(err)
	s.Require().Nil(receipt)

	s.T().Logf("ERC7769 Test02UnknownHash Result")
	s.T().Logf("\thash %s: getUserOperationByHash null, getUserOperationReceipt null", hash)
}

func (s *ERC7769Suite) Test03FirstDelegationLifecycle() {
	if s.delegate == nil {
		s.T().Skip("testenv: no Simple7702Account configured for this network")
	}
	accountKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(accountKey.PublicKey())

	var gasPriceHex, priorityHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGasPrice("gasPrice", &gasPriceHex)))
	gasPrice, err := encoding.Hex.DecodeBig(gasPriceHex)
	s.Require().NoError(err)
	priority := big.NewInt(1_000_000)
	priorityMethod := "rundler_maxPriorityFeePerGas"
	if s.client.Call(s.T().Context(), rpc.NewElement("priority", priorityMethod, []any{}, &priorityHex)) != nil {
		priorityMethod = rpc.MethodETHMaxPriorityFeePerGas
		s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHMaxPriorityFeePerGas("priority", &priorityHex)))
	}
	suggested, err := encoding.Hex.DecodeBig(priorityHex)
	s.Require().NoError(err)
	if suggested.Cmp(priority) > 0 {
		priority = new(big.Int).Div(new(big.Int).Mul(suggested, big.NewInt(5)), big.NewInt(4))
	}
	executeData, err := erc4337.EncodeAccountExecute(s.recipient, big.NewInt(0), []byte{})
	s.Require().NoError(err)
	stub, err := accountKey.Sign(erc4337.PackedUserOperationTypehash)
	s.Require().NoError(err)
	auth, err := eip7702.NewAuthorization(s.ChainID, s.delegate, 0)
	s.Require().NoError(err)
	s.Require().NoError(auth.Sign(accountKey))

	op := erc4337.UserOperation{
		Sender:               account,
		Nonce:                big.NewInt(0),
		Factory:              erc4337.EIP7702Marker.Copy(),
		CallData:             executeData,
		MaxFeePerGas:         new(big.Int).Add(new(big.Int).Mul(gasPrice, big.NewInt(2)), priority),
		MaxPriorityFeePerGas: priority,
		Signature:            stub.LegacyBytes(),
	}
	estimate, err := s.bundler.EstimateUserOperationGas(s.T().Context(), NewEstimateUserOperationGasRequest(s.entryPoint, &op, auth, nil))
	s.Require().NoError(err)
	s.Require().Positive(estimate.PreVerificationGas.Sign())
	s.Require().Positive(estimate.VerificationGasLimit.Sign())
	s.Require().Positive(estimate.CallGasLimit.Sign())
	s.Require().Nil(estimate.PaymasterVerificationGasLimit)

	op.PreVerificationGas = estimate.PreVerificationGas
	op.VerificationGasLimit = estimate.VerificationGasLimit
	op.CallGasLimit = estimate.CallGasLimit
	signature, err := op.SignV08(s.entryPoint, s.ChainID, s.delegate, accountKey)
	s.Require().NoError(err)
	op.Signature = signature.LegacyBytes()
	userOpHash, err := op.HashV08(s.entryPoint, s.ChainID, s.delegate)
	s.Require().NoError(err)

	limit := new(big.Int).Add(new(big.Int).Add(op.PreVerificationGas, op.VerificationGasLimit), op.CallGasLimit)
	funding := new(big.Int).Mul(new(big.Int).Mul(limit, op.MaxFeePerGas), big.NewInt(2))
	fundCfg := tx.NewDynamicFeeTxConfigurator(s.from, account, funding, nil).WithGasLimitBuffer(s.LimitBuffer)
	fundHash, err := tx.Submit(s.T().Context(), s.client, tx.NewDynamicFeeTxBuilder(), fundCfg, s.key)
	s.Require().NoError(err)
	fundReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, fundHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(fundReceipt.Status, "funding reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(fundReceipt.EffectiveGasPrice, new(big.Int).SetUint64(fundReceipt.GasUsed)))
	s.totalFee.Add(s.totalFee, funding)
	s.mu.Unlock()

	sent, err := s.bundler.SendUserOperation(s.T().Context(), NewSendUserOperationRequest(s.entryPoint, &op, auth))
	s.Require().NoError(err)
	s.Require().True(sent.Equal(userOpHash), "bundler userOpHash differs from HashV08")
	s.mu.Lock()
	s.authorities = append(s.authorities, accountKey)
	s.mu.Unlock()
	pending, err := s.bundler.GetUserOperationByHash(s.T().Context(), NewUserOperationHashRequest(userOpHash))
	s.Require().NoError(err)
	pendingState := "null"
	if pending != nil {
		pendingState = fmt.Sprintf("pending %t", pending.Pending())
	}

	var receipt *UserOperationReceipt
	polls := 0
	deadline := time.Now().Add(s.OpTimeout)
	for receipt == nil && time.Now().Before(deadline) {
		time.Sleep(s.OpPollInterval)
		polls++
		receipt, err = s.bundler.GetUserOperationReceipt(s.T().Context(), NewUserOperationHashRequest(userOpHash))
		s.Require().NoError(err)
	}
	s.Require().NotNil(receipt, "user operation not included within %s", s.OpTimeout)
	s.accountKey, s.account = accountKey, account

	s.Require().True(receipt.UserOpHash.Equal(userOpHash))
	s.Require().True(receipt.EntryPoint.Equal(s.entryPoint))
	s.Require().True(receipt.Sender.Equal(account))
	s.Require().Zero(receipt.Nonce.Sign())
	s.Require().Nil(receipt.Paymaster)
	s.Require().True(receipt.Success, "inner call failed: %x", receipt.Reason)
	s.Require().True(receipt.Receipt.Status)
	s.Require().LessOrEqual(receipt.ActualGasUsed.Cmp(limit), 0)
	events, err := erc4337.ExtractUserOperationEvents(receipt.Receipt.Logs)
	s.Require().NoError(err)
	found := false
	for _, event := range events {
		if event.UserOpHash.Equal(userOpHash) {
			found = true
			s.Require().True(event.Success)
			s.Require().Zero(event.ActualGasCost.Cmp(receipt.ActualGasCost))
			s.Require().Zero(event.ActualGasUsed.Cmp(receipt.ActualGasUsed))
		}
	}
	s.Require().True(found, "bundle receipt has no UserOperationEvent for the op")

	byHash, err := s.bundler.GetUserOperationByHash(s.T().Context(), NewUserOperationHashRequest(userOpHash))
	s.Require().NoError(err)
	s.Require().NotNil(byHash)
	s.Require().False(byHash.Pending())
	s.Require().True(byHash.TransactionHash.Equal(receipt.Receipt.TxHash))
	s.Require().True(byHash.BlockHash.Equal(receipt.Receipt.BlockHash))
	s.Require().Equal(receipt.Receipt.BlockNumber, byHash.BlockNumber)
	s.Require().True(byHash.EntryPoint.Equal(s.entryPoint))
	s.Require().True(byHash.Op.Sender.Equal(account))
	s.Require().Equal(op.CallData, byHash.Op.CallData)
	s.Require().Equal(op.Signature, byHash.Op.Signature)
	s.Require().True(byHash.Op.IsEIP7702())
	authState := "omitted"
	if byHash.Authorization != nil {
		authState = fmt.Sprintf("delegate %s nonce %d", byHash.Authorization.Address, byHash.Authorization.Nonce)
	}

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.Receipt.BlockNumber))
	code, err := eip7702.NewEIP7702(s.client).GetDelegation(s.T().Context(), at, eip7702.NewGetDelegationRequest(account))
	s.Require().NoError(err)
	s.Require().Equal(eip7702.DelegatedCode, code.Kind)
	s.Require().True(s.delegate.Equal(code.Delegate))

	s.T().Logf("ERC7769 Test03FirstDelegationLifecycle Result")
	s.T().Logf("\taccount %s (fresh key), signed eip7702Auth to %s nonce 0, execute(%s, 0, 0x)", account, s.delegate, s.recipient)
	s.T().Logf("\tfees: gasPrice %s, priority %s (%s suggested %s, x1.25), maxFee %s", gasPrice, priority, priorityMethod, suggested, op.MaxFeePerGas)
	s.T().Logf("\teth_estimateUserOperationGas: preVerification %s, verification %s, call %s", estimate.PreVerificationGas, estimate.VerificationGasLimit, estimate.CallGasLimit)
	s.T().Logf("\tfunded %s wei = 2 x %s gas x maxFee (tx %s)", funding, limit, fundHash)
	s.T().Logf("\teth_sendUserOperation -> %s (== HashV08); right after send getUserOperationByHash: %s", sent, pendingState)
	s.T().Logf("\treceipt after %d polls: success %t, actualGasCost %s, actualGasUsed %s of %s, %d op logs", polls, receipt.Success, receipt.ActualGasCost, receipt.ActualGasUsed, limit, len(receipt.Logs))
	s.T().Logf("\t\tbundle tx %s (block %d, status %t, gas %d, %d logs)", receipt.Receipt.TxHash, receipt.Receipt.BlockNumber, receipt.Receipt.Status, receipt.Receipt.GasUsed, len(receipt.Receipt.Logs))
	s.T().Logf("\tgetUserOperationByHash: included in %s at block %d, factory %s, eip7702Auth %s", byHash.TransactionHash, byHash.BlockNumber, byHash.Op.Factory, authState)
	s.T().Logf("\ton-chain: %s -> %s", code.Kind, code.Delegate)
}

func (s *ERC7769Suite) Test04DelegatedMarkerRejected() {
	if s.accountKey == nil {
		s.T().Skip("Test03 did not delegate an account")
	}

	var gasPriceHex, priorityHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGasPrice("gasPrice", &gasPriceHex)))
	gasPrice, err := encoding.Hex.DecodeBig(gasPriceHex)
	s.Require().NoError(err)
	priority := big.NewInt(1_000_000)
	if s.client.Call(s.T().Context(), rpc.NewElement("priority", "rundler_maxPriorityFeePerGas", []any{}, &priorityHex)) != nil {
		s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHMaxPriorityFeePerGas("priority", &priorityHex)))
	}
	suggested, err := encoding.Hex.DecodeBig(priorityHex)
	s.Require().NoError(err)
	if suggested.Cmp(priority) > 0 {
		priority = new(big.Int).Div(new(big.Int).Mul(suggested, big.NewInt(5)), big.NewInt(4))
	}
	executeData, err := erc4337.EncodeAccountExecute(s.recipient, big.NewInt(0), []byte{})
	s.Require().NoError(err)
	stub, err := s.accountKey.Sign(erc4337.PackedUserOperationTypehash)
	s.Require().NoError(err)

	op := erc4337.UserOperation{
		Sender:               s.account,
		Nonce:                big.NewInt(1),
		Factory:              erc4337.EIP7702Marker.Copy(),
		CallData:             executeData,
		MaxFeePerGas:         new(big.Int).Add(new(big.Int).Mul(gasPrice, big.NewInt(2)), priority),
		MaxPriorityFeePerGas: priority,
		Signature:            stub.LegacyBytes(),
	}
	estimate, err := s.bundler.EstimateUserOperationGas(s.T().Context(), NewEstimateUserOperationGasRequest(s.entryPoint, &op, nil, nil))
	s.Require().NoError(err)
	op.PreVerificationGas = estimate.PreVerificationGas
	op.VerificationGasLimit = estimate.VerificationGasLimit
	op.CallGasLimit = estimate.CallGasLimit
	signature, err := op.SignV08(s.entryPoint, s.ChainID, s.delegate, s.accountKey)
	s.Require().NoError(err)
	op.Signature = signature.LegacyBytes()
	userOpHash, err := op.HashV08(s.entryPoint, s.ChainID, s.delegate)
	s.Require().NoError(err)

	sent, sendErr := s.bundler.SendUserOperation(s.T().Context(), NewSendUserOperationRequest(s.entryPoint, &op, nil))
	s.Require().Nil(sent)
	rpcErr, ok := errors.AsType[*rpc.ResponseError](sendErr)
	s.Require().True(ok)
	s.Require().Equal(-32000, rpcErr.Code)
	s.Require().Contains(rpcErr.Message, "initCode is nonempty")
	for _, sentinel := range []error{ErrInvalidFields, ErrRejectedByEntryPoint, ErrSignatureCheckFailed} {
		s.Require().NotErrorIs(sendErr, sentinel)
	}
	receipt, err := s.bundler.GetUserOperationReceipt(s.T().Context(), NewUserOperationHashRequest(userOpHash))
	s.Require().NoError(err)
	s.Require().Nil(receipt)

	s.T().Logf("ERC7769 Test04DelegatedMarkerRejected Result")
	s.T().Logf("	account %s already delegated, nonce 1, factory %s, no eip7702Auth", s.account, erc4337.EIP7702Marker)
	s.T().Logf("	estimate accepted the marker: preVerification %s, verification %s, call %s", estimate.PreVerificationGas, estimate.VerificationGasLimit, estimate.CallGasLimit)
	s.T().Logf("	send rejected before simulation (no ERC-7769 code): %v", sendErr)
	s.T().Logf("	op %s never queued: getUserOperationReceipt null; a delegated sender must drop the marker (Test05)", userOpHash)
}

func (s *ERC7769Suite) Test05DelegatedPlainOp() {
	if s.accountKey == nil {
		s.T().Skip("Test03 did not delegate an account")
	}

	var gasPriceHex, priorityHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGasPrice("gasPrice", &gasPriceHex)))
	gasPrice, err := encoding.Hex.DecodeBig(gasPriceHex)
	s.Require().NoError(err)
	priority := big.NewInt(1_000_000)
	if s.client.Call(s.T().Context(), rpc.NewElement("priority", "rundler_maxPriorityFeePerGas", []any{}, &priorityHex)) != nil {
		s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHMaxPriorityFeePerGas("priority", &priorityHex)))
	}
	suggested, err := encoding.Hex.DecodeBig(priorityHex)
	s.Require().NoError(err)
	if suggested.Cmp(priority) > 0 {
		priority = new(big.Int).Div(new(big.Int).Mul(suggested, big.NewInt(5)), big.NewInt(4))
	}
	nonce, err := erc4337.New(s.client).GetNonce(s.T().Context(), nil, erc4337.NewGetNonceRequest(s.entryPoint, s.account, big.NewInt(0)))
	s.Require().NoError(err)
	executeData, err := erc4337.EncodeAccountExecute(s.recipient, big.NewInt(0), []byte{})
	s.Require().NoError(err)
	stub, err := s.accountKey.Sign(erc4337.PackedUserOperationTypehash)
	s.Require().NoError(err)

	op := erc4337.UserOperation{
		Sender:               s.account,
		Nonce:                nonce,
		CallData:             executeData,
		MaxFeePerGas:         new(big.Int).Add(new(big.Int).Mul(gasPrice, big.NewInt(2)), priority),
		MaxPriorityFeePerGas: priority,
		Signature:            stub.LegacyBytes(),
	}
	estimate, err := s.bundler.EstimateUserOperationGas(s.T().Context(), NewEstimateUserOperationGasRequest(s.entryPoint, &op, nil, nil))
	s.Require().NoError(err)
	op.PreVerificationGas = estimate.PreVerificationGas
	op.VerificationGasLimit = estimate.VerificationGasLimit
	op.CallGasLimit = estimate.CallGasLimit
	signature, err := op.SignV08(s.entryPoint, s.ChainID, nil, s.accountKey)
	s.Require().NoError(err)
	op.Signature = signature.LegacyBytes()
	userOpHash, err := op.HashV08(s.entryPoint, s.ChainID, nil)
	s.Require().NoError(err)

	sent, err := s.bundler.SendUserOperation(s.T().Context(), NewSendUserOperationRequest(s.entryPoint, &op, nil))
	s.Require().NoError(err)
	s.Require().True(sent.Equal(userOpHash))

	var receipt *UserOperationReceipt
	polls := 0
	deadline := time.Now().Add(s.OpTimeout)
	for receipt == nil && time.Now().Before(deadline) {
		time.Sleep(s.OpPollInterval)
		polls++
		receipt, err = s.bundler.GetUserOperationReceipt(s.T().Context(), NewUserOperationHashRequest(userOpHash))
		s.Require().NoError(err)
	}
	s.Require().NotNil(receipt, "user operation not included within %s", s.OpTimeout)
	s.Require().True(receipt.Success, "inner call failed: %x", receipt.Reason)
	s.Require().Zero(receipt.Nonce.Cmp(nonce))
	byHash, err := s.bundler.GetUserOperationByHash(s.T().Context(), NewUserOperationHashRequest(userOpHash))
	s.Require().NoError(err)
	s.Require().NotNil(byHash)
	s.Require().Nil(byHash.Op.Factory)
	s.Require().Nil(byHash.Authorization)

	s.T().Logf("ERC7769 Test05DelegatedPlainOp Result")
	s.T().Logf("\taccount %s, nonce %s, no factory, signed without delegate in the hash", s.account, nonce)
	s.T().Logf("\testimate: preVerification %s, verification %s, call %s", estimate.PreVerificationGas, estimate.VerificationGasLimit, estimate.CallGasLimit)
	s.T().Logf("\top %s; receipt after %d polls: success %t, actualGasCost %s, actualGasUsed %s, bundle tx %s", sent, polls, receipt.Success, receipt.ActualGasCost, receipt.ActualGasUsed, receipt.Receipt.TxHash)
}

func (s *ERC7769Suite) Test06RejectedOperations() {
	if s.delegate == nil {
		s.T().Skip("testenv: no Simple7702Account configured for this network")
	}
	accountKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(accountKey.PublicKey())
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	auth, err := eip7702.NewAuthorization(s.ChainID, s.delegate, 0)
	s.Require().NoError(err)
	s.Require().NoError(auth.Sign(accountKey))

	var gasPriceHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGasPrice("gasPrice", &gasPriceHex)))
	gasPrice, err := encoding.Hex.DecodeBig(gasPriceHex)
	s.Require().NoError(err)
	okData, err := erc4337.EncodeAccountExecute(s.recipient, big.NewInt(0), []byte{})
	s.Require().NoError(err)
	revertData, err := erc4337.EncodeAccountExecute(s.entryPoint, big.NewInt(0), []byte{0xde, 0xad, 0xbe, 0xef})
	s.Require().NoError(err)
	op := erc4337.UserOperation{
		Sender:               account,
		Nonce:                big.NewInt(0),
		Factory:              erc4337.EIP7702Marker.Copy(),
		CallData:             revertData,
		MaxFeePerGas:         new(big.Int).Mul(gasPrice, big.NewInt(2)),
		MaxPriorityFeePerGas: big.NewInt(1_000_000),
	}
	stub, err := accountKey.Sign(erc4337.PackedUserOperationTypehash)
	s.Require().NoError(err)
	op.Signature = stub.LegacyBytes()

	_, revertErr := s.bundler.EstimateUserOperationGas(s.T().Context(), NewEstimateUserOperationGasRequest(s.entryPoint, &op, auth, nil))
	s.Require().ErrorIs(revertErr, ErrExecutionReverted)

	op.CallData = okData
	estimate, err := s.bundler.EstimateUserOperationGas(s.T().Context(), NewEstimateUserOperationGasRequest(s.entryPoint, &op, auth, nil))
	s.Require().NoError(err)
	op.PreVerificationGas = estimate.PreVerificationGas
	op.VerificationGasLimit = estimate.VerificationGasLimit
	op.CallGasLimit = estimate.CallGasLimit

	_, unsupportedErr := s.bundler.EstimateUserOperationGas(s.T().Context(), NewEstimateUserOperationGasRequest(s.recipient, &op, auth, nil))
	s.Require().ErrorIs(unsupportedErr, ErrInvalidFields)

	unfunded := op
	signature, err := unfunded.SignV08(s.entryPoint, s.ChainID, s.delegate, accountKey)
	s.Require().NoError(err)
	unfunded.Signature = signature.LegacyBytes()
	_, prefundErr := s.bundler.SendUserOperation(s.T().Context(), NewSendUserOperationRequest(s.entryPoint, &unfunded, auth))
	prefundRPCErr, ok := errors.AsType[*rpc.ResponseError](prefundErr)
	s.Require().True(ok)
	s.Require().Equal(-32000, prefundRPCErr.Code)
	s.Require().Contains(prefundRPCErr.Message, "sender balance and deposit together is 0")
	s.Require().NotErrorIs(prefundErr, ErrRejectedByEntryPoint)

	limit := new(big.Int).Add(new(big.Int).Add(op.PreVerificationGas, op.VerificationGasLimit), op.CallGasLimit)
	funding := new(big.Int).Mul(new(big.Int).Mul(limit, op.MaxFeePerGas), big.NewInt(2))
	fundCfg := tx.NewDynamicFeeTxConfigurator(s.from, account, funding, nil).WithGasLimitBuffer(s.LimitBuffer)
	fundHash, err := tx.Submit(s.T().Context(), s.client, tx.NewDynamicFeeTxBuilder(), fundCfg, s.key)
	s.Require().NoError(err)
	fundReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, fundHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(fundReceipt.Status, "funding reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(fundReceipt.EffectiveGasPrice, new(big.Int).SetUint64(fundReceipt.GasUsed)))
	s.totalFee.Add(s.totalFee, funding)
	s.mu.Unlock()

	wrongSigner := op
	signature, err = wrongSigner.SignV08(s.entryPoint, s.ChainID, s.delegate, strangerKey)
	s.Require().NoError(err)
	wrongSigner.Signature = signature.LegacyBytes()
	_, signatureErr := s.bundler.SendUserOperation(s.T().Context(), NewSendUserOperationRequest(s.entryPoint, &wrongSigner, auth))
	s.Require().ErrorIs(signatureErr, ErrSignatureCheckFailed)

	badNonce := op
	badNonce.Nonce = big.NewInt(99)
	signature, err = badNonce.SignV08(s.entryPoint, s.ChainID, s.delegate, accountKey)
	s.Require().NoError(err)
	badNonce.Signature = signature.LegacyBytes()
	_, nonceErr := s.bundler.SendUserOperation(s.T().Context(), NewSendUserOperationRequest(s.entryPoint, &badNonce, auth))
	s.Require().ErrorIs(nonceErr, ErrRejectedByEntryPoint)
	s.Require().ErrorIs(nonceErr, erc4337.ErrFailedOp)
	s.Require().ErrorIs(nonceErr, erc4337.ErrInvalidAccountNonce)

	s.T().Logf("ERC7769 Test06RejectedOperations Result")
	s.T().Logf("\tfirst-delegation account %s, signed eip7702Auth; only the funding tx %s (%s wei) reaches the chain", account, fundHash, funding)
	s.T().Logf("\testimate execute(EntryPoint, 0, 0xdeadbeef): %v", revertErr)
	s.T().Logf("\testimate through unsupported EntryPoint %s: %v", s.recipient, unsupportedErr)
	s.T().Logf("\tsend before funding (precheck, no ERC-7769 code): %v", prefundErr)
	s.T().Logf("\tsend signed by a stranger: %v", signatureErr)
	s.T().Logf("\tsend with nonce 99: %v", nonceErr)
}

func (s *ERC7769Suite) Test07CounterfactualAccount() {
	if s.factory == nil {
		s.T().Skip("testenv: no SimpleAccountFactory v0.8 configured for this network")
	}
	ownerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	owner := core.PubkeyToAddress(ownerKey.PublicKey())
	createData, err := abi.NewFunction("createAccount", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Address)).EncodeCall(owner, s.salt)
	s.Require().NoError(err)
	sender, err := erc4337.New(s.client).GetSenderAddress(s.T().Context(), nil, erc4337.NewGetSenderAddressRequest(s.entryPoint, append(s.factory.Bytes(), createData...)))
	s.Require().NoError(err)

	var gasPriceHex, priorityHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGasPrice("gasPrice", &gasPriceHex)))
	gasPrice, err := encoding.Hex.DecodeBig(gasPriceHex)
	s.Require().NoError(err)
	priority := big.NewInt(1_000_000)
	if s.client.Call(s.T().Context(), rpc.NewElement("priority", "rundler_maxPriorityFeePerGas", []any{}, &priorityHex)) != nil {
		s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHMaxPriorityFeePerGas("priority", &priorityHex)))
	}
	suggested, err := encoding.Hex.DecodeBig(priorityHex)
	s.Require().NoError(err)
	if suggested.Cmp(priority) > 0 {
		priority = new(big.Int).Div(new(big.Int).Mul(suggested, big.NewInt(5)), big.NewInt(4))
	}
	executeData, err := erc4337.EncodeAccountExecute(s.recipient, big.NewInt(0), []byte{})
	s.Require().NoError(err)
	stub, err := ownerKey.Sign(erc4337.PackedUserOperationTypehash)
	s.Require().NoError(err)
	op := erc4337.UserOperation{
		Sender:               sender,
		Nonce:                big.NewInt(0),
		Factory:              s.factory.Copy(),
		FactoryData:          createData,
		CallData:             executeData,
		MaxFeePerGas:         new(big.Int).Add(new(big.Int).Mul(gasPrice, big.NewInt(2)), priority),
		MaxPriorityFeePerGas: priority,
		Signature:            stub.LegacyBytes(),
	}
	estimate, err := s.bundler.EstimateUserOperationGas(s.T().Context(), NewEstimateUserOperationGasRequest(s.entryPoint, &op, nil, nil))
	s.Require().NoError(err)
	op.PreVerificationGas = estimate.PreVerificationGas
	op.VerificationGasLimit = estimate.VerificationGasLimit
	op.CallGasLimit = estimate.CallGasLimit
	signature, err := op.SignV08(s.entryPoint, s.ChainID, nil, ownerKey)
	s.Require().NoError(err)
	op.Signature = signature.LegacyBytes()
	userOpHash, err := op.HashV08(s.entryPoint, s.ChainID, nil)
	s.Require().NoError(err)

	limit := new(big.Int).Add(new(big.Int).Add(op.PreVerificationGas, op.VerificationGasLimit), op.CallGasLimit)
	funding := new(big.Int).Mul(new(big.Int).Mul(limit, op.MaxFeePerGas), big.NewInt(2))
	fundCfg := tx.NewDynamicFeeTxConfigurator(s.from, sender, funding, nil).WithGasLimitBuffer(s.LimitBuffer)
	fundHash, err := tx.Submit(s.T().Context(), s.client, tx.NewDynamicFeeTxBuilder(), fundCfg, s.key)
	s.Require().NoError(err)
	fundReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, fundHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(fundReceipt.Status, "funding reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(fundReceipt.EffectiveGasPrice, new(big.Int).SetUint64(fundReceipt.GasUsed)))
	s.totalFee.Add(s.totalFee, funding)
	s.mu.Unlock()

	sent, err := s.bundler.SendUserOperation(s.T().Context(), NewSendUserOperationRequest(s.entryPoint, &op, nil))
	s.Require().NoError(err)
	s.Require().True(sent.Equal(userOpHash))

	var receipt *UserOperationReceipt
	polls := 0
	deadline := time.Now().Add(s.OpTimeout)
	for receipt == nil && time.Now().Before(deadline) {
		time.Sleep(s.OpPollInterval)
		polls++
		receipt, err = s.bundler.GetUserOperationReceipt(s.T().Context(), NewUserOperationHashRequest(userOpHash))
		s.Require().NoError(err)
	}
	s.Require().NotNil(receipt, "user operation not included within %s", s.OpTimeout)
	s.Require().True(receipt.Success, "inner call failed: %x", receipt.Reason)
	opDeployments, err := erc4337.ExtractAccountDeployments(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(opDeployments)
	deployments, err := erc4337.ExtractAccountDeployments(receipt.Receipt.Logs)
	s.Require().NoError(err)
	var deployment *erc4337.AccountDeployedEvent
	for i := range deployments {
		if deployments[i].Sender.Equal(sender) {
			s.Require().Nil(deployment, "sender deployed twice")
			deployment = &deployments[i]
		}
	}
	s.Require().NotNil(deployment, "bundle receipt has no AccountDeployed for the sender")
	s.Require().True(deployment.Factory.Equal(s.factory))
	s.Require().True(deployment.UserOpHash.Equal(userOpHash))
	var codeHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetCode("code", sender.String(), encoding.Hex.EncodeUint64(receipt.Receipt.BlockNumber), &codeHex)))
	s.Require().NotEqual("0x", codeHex)

	s.T().Logf("ERC7769 Test07CounterfactualAccount Result")
	s.T().Logf("\towner %s (fresh key), salt %s -> sender %s via factory %s", owner, s.salt, sender, s.factory)
	s.T().Logf("\testimate: preVerification %s, verification %s, call %s; funded %s (tx %s)", estimate.PreVerificationGas, estimate.VerificationGasLimit, estimate.CallGasLimit, funding, fundHash)
	s.T().Logf("\top %s; receipt after %d polls: success %t, actualGasCost %s, actualGasUsed %s of %s", sent, polls, receipt.Success, receipt.ActualGasCost, receipt.ActualGasUsed, limit)
	s.T().Logf("\tAccountDeployed{sender %s, factory %s} in the bundle receipt, not in the %d op logs (validation-phase logs are left out); bundle tx %s", deployment.Sender, deployment.Factory, len(receipt.Logs), receipt.Receipt.TxHash)
}

func (s *ERC7769Suite) Test08RevertedCallIncluded() {
	if s.accountKey == nil {
		s.T().Skip("Test03 did not delegate an account")
	}

	var gasPriceHex, priorityHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGasPrice("gasPrice", &gasPriceHex)))
	gasPrice, err := encoding.Hex.DecodeBig(gasPriceHex)
	s.Require().NoError(err)
	priority := big.NewInt(1_000_000)
	if s.client.Call(s.T().Context(), rpc.NewElement("priority", "rundler_maxPriorityFeePerGas", []any{}, &priorityHex)) != nil {
		s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHMaxPriorityFeePerGas("priority", &priorityHex)))
	}
	suggested, err := encoding.Hex.DecodeBig(priorityHex)
	s.Require().NoError(err)
	if suggested.Cmp(priority) > 0 {
		priority = new(big.Int).Div(new(big.Int).Mul(suggested, big.NewInt(5)), big.NewInt(4))
	}
	nonce, err := erc4337.New(s.client).GetNonce(s.T().Context(), nil, erc4337.NewGetNonceRequest(s.entryPoint, s.account, big.NewInt(0)))
	s.Require().NoError(err)
	withdrawNothing, err := erc4337.EncodeWithdrawTo(s.recipient, big.NewInt(0))
	s.Require().NoError(err)
	tooMuch := new(big.Int).Lsh(big.NewInt(1), 200)
	withdrawTooMuch, err := erc4337.EncodeWithdrawTo(s.recipient, tooMuch)
	s.Require().NoError(err)
	okData, err := erc4337.EncodeAccountExecute(s.entryPoint, big.NewInt(0), withdrawNothing)
	s.Require().NoError(err)
	revertData, err := erc4337.EncodeAccountExecute(s.entryPoint, big.NewInt(0), withdrawTooMuch)
	s.Require().NoError(err)
	stub, err := s.accountKey.Sign(erc4337.PackedUserOperationTypehash)
	s.Require().NoError(err)

	op := erc4337.UserOperation{
		Sender:               s.account,
		Nonce:                nonce,
		CallData:             revertData,
		MaxFeePerGas:         new(big.Int).Add(new(big.Int).Mul(gasPrice, big.NewInt(2)), priority),
		MaxPriorityFeePerGas: priority,
		Signature:            stub.LegacyBytes(),
	}
	_, revertErr := s.bundler.EstimateUserOperationGas(s.T().Context(), NewEstimateUserOperationGasRequest(s.entryPoint, &op, nil, nil))
	s.Require().ErrorIs(revertErr, ErrExecutionReverted)

	op.CallData = okData
	estimate, err := s.bundler.EstimateUserOperationGas(s.T().Context(), NewEstimateUserOperationGasRequest(s.entryPoint, &op, nil, nil))
	s.Require().NoError(err)
	op.CallData = revertData
	op.PreVerificationGas = new(big.Int).Div(new(big.Int).Mul(estimate.PreVerificationGas, big.NewInt(11)), big.NewInt(10))
	op.VerificationGasLimit = estimate.VerificationGasLimit
	op.CallGasLimit = new(big.Int).Mul(estimate.CallGasLimit, big.NewInt(2))
	signature, err := op.SignV08(s.entryPoint, s.ChainID, nil, s.accountKey)
	s.Require().NoError(err)
	op.Signature = signature.LegacyBytes()
	userOpHash, err := op.HashV08(s.entryPoint, s.ChainID, nil)
	s.Require().NoError(err)

	sent, err := s.bundler.SendUserOperation(s.T().Context(), NewSendUserOperationRequest(s.entryPoint, &op, nil))
	s.Require().NoError(err)
	s.Require().True(sent.Equal(userOpHash))

	var receipt *UserOperationReceipt
	polls := 0
	deadline := time.Now().Add(s.OpTimeout)
	for receipt == nil && time.Now().Before(deadline) {
		time.Sleep(s.OpPollInterval)
		polls++
		receipt, err = s.bundler.GetUserOperationReceipt(s.T().Context(), NewUserOperationHashRequest(userOpHash))
		s.Require().NoError(err)
	}
	s.Require().NotNil(receipt, "user operation not included within %s", s.OpTimeout)
	s.Require().False(receipt.Success)
	s.Require().True(receipt.Receipt.Status, "bundle reverted")
	s.Require().Zero(receipt.Nonce.Cmp(nonce))
	s.Require().NotEmpty(receipt.Reason)
	reasonErr := erc4337.DecodeError(receipt.Reason)
	s.Require().ErrorIs(reasonErr, erc4337.ErrWithdrawAmountTooLarge)
	reverts, err := erc4337.ExtractUserOperationRevertReasons(receipt.Receipt.Logs)
	s.Require().NoError(err)
	found := false
	for _, revert := range reverts {
		if revert.UserOpHash.Equal(userOpHash) {
			found = true
			s.Require().Equal(receipt.Reason, revert.RevertReason)
		}
	}
	s.Require().True(found, "bundle receipt has no UserOperationRevertReason for the op")
	events, err := erc4337.ExtractUserOperationEvents(receipt.Receipt.Logs)
	s.Require().NoError(err)
	var event *erc4337.UserOperationEvent
	for i := range events {
		if events[i].Contract.Equal(s.entryPoint) && events[i].UserOpHash.Equal(userOpHash) {
			s.Require().Nil(event, "two UserOperationEvents for the op")
			event = &events[i]
		}
	}
	s.Require().NotNil(event, "bundle receipt has no UserOperationEvent for the op")
	s.Require().False(event.Success)
	s.Require().Zero(event.ActualGasCost.Cmp(receipt.ActualGasCost))
	s.Require().Zero(event.ActualGasUsed.Cmp(receipt.ActualGasUsed))
	next, err := erc4337.New(s.client).GetNonce(s.T().Context(), bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.Receipt.BlockNumber)), erc4337.NewGetNonceRequest(s.entryPoint, s.account, big.NewInt(0)))
	s.Require().NoError(err)
	s.Require().Zero(next.Cmp(new(big.Int).Add(nonce, big.NewInt(1))))

	s.T().Logf("ERC7769 Test08RevertedCallIncluded Result")
	s.T().Logf("\taccount %s, nonce %s, execute(EntryPoint, 0, withdrawTo(%s, 2^200))", s.account, nonce, s.recipient)
	s.T().Logf("\testimate of the reverting call: %v", revertErr)
	s.T().Logf("\tgas from withdrawTo(0) estimate: preVerification %s (+10%% -> %s), verification %s, call %s (x2 -> %s)", estimate.PreVerificationGas, op.PreVerificationGas, op.VerificationGasLimit, estimate.CallGasLimit, op.CallGasLimit)
	s.T().Logf("\top %s accepted (validation only); receipt after %d polls: success %t, actualGasCost %s, actualGasUsed %s", sent, polls, receipt.Success, receipt.ActualGasCost, receipt.ActualGasUsed)
	s.T().Logf("\t\treason %x -> %v (== UserOperationRevertReason in the bundle)", receipt.Reason, reasonErr)
	s.T().Logf("\t\tbundle tx %s succeeded, nonce advanced to %s", receipt.Receipt.TxHash, next)
	s.T().Logf("\t\tUserOperationEvent in the bundle: success %t, sender %s, nonce %s, actualGasCost %s, actualGasUsed %s (agrees with the receipt)", event.Success, event.Sender, event.Nonce, event.ActualGasCost, event.ActualGasUsed)
}

func (s *ERC7769Suite) Test09EstimateWithStateOverride() {
	if s.delegate == nil {
		s.T().Skip("testenv: no Simple7702Account configured for this network")
	}
	accountKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(accountKey.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.delegate)
	s.Require().NoError(err)
	executeData, err := erc4337.EncodeAccountExecute(s.recipient, big.NewInt(0), []byte{})
	s.Require().NoError(err)
	stub, err := accountKey.Sign(erc4337.PackedUserOperationTypehash)
	s.Require().NoError(err)
	auth, err := eip7702.NewAuthorization(s.ChainID, s.delegate, 0)
	s.Require().NoError(err)
	s.Require().NoError(auth.Sign(accountKey))

	plain := erc4337.UserOperation{
		Sender:    account,
		Nonce:     big.NewInt(0),
		CallData:  executeData,
		Signature: stub.LegacyBytes(),
	}
	_, undeployedErr := s.bundler.EstimateUserOperationGas(s.T().Context(), NewEstimateUserOperationGasRequest(s.entryPoint, &plain, nil, nil))
	s.Require().ErrorIs(undeployedErr, ErrRejectedByEntryPoint)
	s.Require().ErrorIs(undeployedErr, erc4337.ErrAccountNotDeployed)

	override := rpc.NewStateOverride().WithCode(account, designator).WithBalance(account, big.NewInt(1_000_000_000_000_000_000))
	overridden, err := s.bundler.EstimateUserOperationGas(s.T().Context(), NewEstimateUserOperationGasRequest(s.entryPoint, &plain, nil, override))
	s.Require().NoError(err)
	s.Require().Positive(overridden.PreVerificationGas.Sign())
	s.Require().Positive(overridden.VerificationGasLimit.Sign())
	s.Require().Positive(overridden.CallGasLimit.Sign())

	marked := plain
	marked.Factory = erc4337.EIP7702Marker.Copy()
	authorized, err := s.bundler.EstimateUserOperationGas(s.T().Context(), NewEstimateUserOperationGasRequest(s.entryPoint, &marked, auth, nil))
	s.Require().NoError(err)
	s.Require().Greater(authorized.PreVerificationGas.Cmp(overridden.PreVerificationGas), 0, "authorization should cost preVerificationGas")

	var codeHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetCode("code", account.String(), rpc.BlockTagLatest, &codeHex)))
	s.Require().Equal("0x", codeHex)

	s.T().Logf("ERC7769 Test09EstimateWithStateOverride Result")
	s.T().Logf("\taccount %s (fresh key, never delegated), no fee fields sent", account)
	s.T().Logf("\tno factory, no override: %v", undeployedErr)
	s.T().Logf("\tno factory, override {code 0xef0100||%s, balance 1 ether}: preVerification %s, verification %s, call %s", s.delegate, overridden.PreVerificationGas, overridden.VerificationGasLimit, overridden.CallGasLimit)
	s.T().Logf("\tfactory 0x7702 + signed eip7702Auth: preVerification %s, verification %s, call %s", authorized.PreVerificationGas, authorized.VerificationGasLimit, authorized.CallGasLimit)
	s.T().Logf("\taccount code stays %s", codeHex)
}
