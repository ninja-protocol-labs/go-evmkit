package erc7821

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1014"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip7702"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC7821Suite struct {
	suite.Suite

	PrivateKeyHex       string
	RPCURL              string
	ChainID             *big.Int
	NicksFactoryHex     string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	NodeInterfaceHex    string

	nodeInterface    *types.Address
	ExecutorByteCode string
	ExecutorSalt     *types.Hash
	TokenByteCode    string
	TokenConstructor *abi.Function
	MintValue        *big.Int

	client    rpc.Client
	key       *types.PrivateKey
	from      *types.Address
	nicks     *types.Address
	executor  *types.Address
	token     *types.Address
	spender   *types.Address
	recipient *types.Address

	mu          *sync.Mutex
	totalFee    *big.Int
	authorities []*types.PrivateKey
}

func TestERC7821Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &ERC7821Suite{
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		RPCURL:              c.RPCURL,
		ChainID:             big.NewInt(int64(c.Constant.ChainID)),
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		NodeInterfaceHex:    c.Addresses.Protocol.Arbitrum.NodeInterface,
		ExecutorByteCode:    testenv.ERC7821ByteCodeHex,
		ExecutorSalt:        core.Keccak256([]byte("go-evmkit-erc7821-solady-v0.1.26")),
		TokenByteCode:       testenv.ERC20ByteCodeHex,
		TokenConstructor:    abi.NewFunction("constructor", abi.NewTypes(abi.String, abi.String, abi.Uint8), nil),
		MintValue:           new(big.Int).Exp(big.NewInt(10), big.NewInt(21), nil),
	})
}

func (s *ERC7821Suite) SetupSuite() {
	if s.NodeInterfaceHex != "" {
		nodeInterface, err := types.NewAddressFromHex(s.NodeInterfaceHex)
		s.Require().NoError(err)
		s.nodeInterface = nodeInterface
	}

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.mu = &sync.Mutex{}
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	s.nicks, err = types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)

	runtime := fmt.Appendf(nil, "go-evmkit-erc7821-%d", time.Now().UnixNano())
	s.spender = types.NewAddressFromBytes(core.Keccak256(fmt.Appendf(nil, "%s-spender", runtime)).Bytes()[12:])
	s.recipient = types.NewAddressFromBytes(core.Keccak256(fmt.Appendf(nil, "%s-recipient", runtime)).Bytes()[12:])

	executorCode, err := encoding.Hex.Decode(s.ExecutorByteCode)
	s.Require().NoError(err)
	var executorSalt [32]byte
	copy(executorSalt[:], s.ExecutorSalt.Bytes())
	s.executor = eip1014.Address(s.nicks, executorSalt, executorCode)

	existing, err := eip7702.NewEIP7702(s.client).GetDelegation(s.T().Context(), nil, eip7702.NewGetDelegationRequest(s.executor))
	s.Require().NoError(err)
	if existing.Kind != eip7702.ContractCode {
		deployCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.nicks, big.NewInt(0), append(append([]byte{}, executorSalt[:]...), executorCode...)).
			WithGasLimitBuffer(s.LimitBuffer)
		deployHash, err := tx.Submit(s.T().Context(), s.client, tx.NewDynamicFeeTxBuilder(), deployCfg, s.key)
		s.Require().NoError(err)
		deployReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, deployHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(deployReceipt.Status, "executor deploy reverted")
		deployPrice := deployReceipt.EffectiveGasPrice
		s.Require().NotNil(deployPrice)
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(deployPrice, new(big.Int).SetUint64(deployReceipt.GasUsed)))
		s.Require().Eventually(func() bool {
			code, err := eip7702.NewEIP7702(s.client).GetDelegation(s.T().Context(), nil, eip7702.NewGetDelegationRequest(s.executor))
			return err == nil && code.Kind == eip7702.ContractCode
		}, 20*time.Second, s.ReceiptPollInterval, "no code visible at executor %s", s.executor)
		s.T().Logf("SetupSuite: deployed Solady ERC7821 at %s (tx %s)", s.executor, deployHash)
	} else {
		s.T().Logf("SetupSuite: reusing Solady ERC7821 at %s", s.executor)
	}

	tokenCode, err := encoding.Hex.Decode(s.TokenByteCode)
	s.Require().NoError(err)
	args, err := abi.Pack(s.TokenConstructor.Inputs(), "evmkit erc7821 test token", "EV7821", uint8(18))
	s.Require().NoError(err)
	initCode := append(append([]byte{}, tokenCode...), args...)
	var tokenSalt [32]byte
	copy(tokenSalt[:], core.Keccak256(runtime).Bytes())
	tokenCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.nicks, big.NewInt(0), append(append([]byte{}, tokenSalt[:]...), initCode...)).
		WithGasLimitBuffer(s.LimitBuffer)
	tokenHash, err := tx.Submit(s.T().Context(), s.client, tx.NewDynamicFeeTxBuilder(), tokenCfg, s.key)
	s.Require().NoError(err)
	tokenReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, tokenHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(tokenReceipt.Status, "token deploy reverted")
	tokenPrice := tokenReceipt.EffectiveGasPrice
	s.Require().NotNil(tokenPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(tokenPrice, new(big.Int).SetUint64(tokenReceipt.GasUsed)))
	s.token = eip1014.Address(s.nicks, tokenSalt, initCode)
	s.Require().Eventually(func() bool {
		code, err := eip7702.NewEIP7702(s.client).GetDelegation(s.T().Context(), nil, eip7702.NewGetDelegationRequest(s.token))
		return err == nil && code.Kind == eip7702.ContractCode
	}, 20*time.Second, s.ReceiptPollInterval, "no code visible at token %s", s.token)
	s.T().Logf("SetupSuite: signing as %s, executor %s, token %s", s.from, s.executor, s.token)
}

func (s *ERC7821Suite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()

	if len(s.authorities) > 0 {
		revocations := make([]core.Authorization, len(s.authorities))
		authorities := make([]*types.Address, len(s.authorities))
		for i, authorityKey := range s.authorities {
			authorities[i] = core.PubkeyToAddress(authorityKey.PublicKey())
			var nonceHex string
			s.Require().NoError(s.client.Call(ctx, rpc.ETHGetTransactionCount("nonce", authorities[i].String(), rpc.BlockTagLatest, &nonceHex)))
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
		revokePrice := revokeReceipt.EffectiveGasPrice
		s.Require().NotNil(revokePrice)
		s.mu.Lock()
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(revokePrice, new(big.Int).SetUint64(revokeReceipt.GasUsed)))
		s.mu.Unlock()
		s.T().Logf("TearDownSuite: revoked %d delegations (tx %s)", len(authorities), revokeHash)
	}

	if s.token != nil {
		holders := []*types.Address{s.from, s.recipient}
		for _, authorityKey := range s.authorities {
			holders = append(holders, core.PubkeyToAddress(authorityKey.PublicKey()))
		}
		burnFn := abi.NewFunction("burn", abi.NewTypes(abi.Address, abi.Uint256), nil)
		for _, holder := range holders {
			balance, err := erc20.New(s.client).BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.token, holder))
			s.Require().NoError(err)
			if balance.Sign() == 0 {
				continue
			}
			burnData, err := burnFn.EncodeCall(holder, balance)
			s.Require().NoError(err)
			burnCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), burnData).WithGasLimitBuffer(s.LimitBuffer)
			burnHash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), burnCfg, s.key)
			s.Require().NoError(err)
			burnReceipt, err := tx.WaitForReceipt(ctx, s.client, burnHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(burnReceipt.Status, "burn transaction reverted")
			burnPrice := burnReceipt.EffectiveGasPrice
			s.Require().NotNil(burnPrice)
			s.mu.Lock()
			s.totalFee.Add(s.totalFee, new(big.Int).Mul(burnPrice, new(big.Int).SetUint64(burnReceipt.GasUsed)))
			s.mu.Unlock()
		}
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
		s.T().Logf("ERC7821Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}
}

func (s *ERC7821Suite) Test01SupportsExecutionMode() {
	client := New(s.client)

	for _, mode := range []Mode{ModeBatch(), ModeBatchWithOpData(), ModeBatchOfBatches()} {
		ok, err := client.SupportsExecutionMode(s.T().Context(), nil, NewSupportsExecutionModeRequest(s.executor, mode))
		s.Require().NoError(err)
		s.Require().True(ok, "mode %x", mode)
	}
	for _, mode := range []Mode{{}, {0x00, 0x01}, {0x01, 0x01}, {0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x78, 0x21, 0x00, 0x03}} {
		ok, err := client.SupportsExecutionMode(s.T().Context(), nil, NewSupportsExecutionModeRequest(s.executor, mode))
		s.Require().NoError(err)
		s.Require().False(ok, "mode %x", mode)
	}

	s.T().Logf("ERC7821 Test01SupportsExecutionMode Result")
	s.T().Logf("\tExecutor %s accepts batch, batch+opData and batch of batches", s.executor)
}

func (s *ERC7821Suite) Test02CallExecuteUnsupportedMode() {
	executionData, err := EncodeExecutionData([]Call{{}})
	s.Require().NoError(err)

	err = New(s.client).CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.executor), NewExecuteRequest(s.executor, Mode{0x00, 0x01}, executionData))
	s.Require().ErrorIs(err, ErrUnsupportedExecutionMode)

	s.T().Logf("ERC7821 Test02CallExecuteUnsupportedMode Result")
	s.T().Logf("\t%v", err)
}

func (s *ERC7821Suite) Test03OverrideSelfBatchPreview() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.executor)
	s.Require().NoError(err)

	first, err := erc20.EncodeApprove(s.spender, big.NewInt(5))
	s.Require().NoError(err)
	second, err := erc20.EncodeApprove(s.recipient, big.NewInt(6))
	s.Require().NoError(err)
	executionData, err := EncodeExecutionData([]Call{*NewCall(s.token, nil, first), *NewCall(s.token, nil, second)})
	s.Require().NoError(err)
	calldata, err := EncodeExecute(ModeBatch(), executionData)
	s.Require().NoError(err)

	override := rpc.NewStateOverride().WithCode(authority, designator)
	s.Require().NoError(New(s.client).CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(authority).WithStateOverride(override), NewExecuteRequest(authority, ModeBatch(), executionData)))

	results, err := bind.Simulate(s.T().Context(), s.client, bind.NewSimulateOptions().WithStateOverride(override), []bind.SimulateCall{bind.NewSimulateCall(authority, authority, nil, calldata)})
	if err != nil {
		s.T().Skipf("eth_simulateV1 unavailable on this network: %v", err)
	}
	s.Require().Len(results, 1)
	s.Require().True(results[0].Success, "simulated batch failed: %v", results[0].Error)
	approvals, err := erc20.ExtractApprovals(results[0].Logs)
	s.Require().NoError(err)
	s.Require().Len(approvals, 2)
	s.Require().True(approvals[0].Owner.Equal(authority))
	s.Require().True(approvals[0].Spender.Equal(s.spender))
	s.Require().Zero(approvals[0].Value.Cmp(big.NewInt(5)))
	s.Require().True(approvals[1].Spender.Equal(s.recipient))
	s.Require().Zero(approvals[1].Value.Cmp(big.NewInt(6)))

	code, err := eip7702.NewEIP7702(s.client).GetDelegation(s.T().Context(), nil, eip7702.NewGetDelegationRequest(authority))
	s.Require().NoError(err)
	s.Require().Equal(eip7702.EmptyCode, code.Kind, "an override must not persist")

	s.T().Logf("ERC7821 Test03OverrideSelfBatchPreview Result")
	s.T().Logf("\tAuthority %s with override: 2 approvals in one execute, gasUsed %d", authority, results[0].GasUsed)
}

func (s *ERC7821Suite) Test04RejectsForeignCaller() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.executor)
	s.Require().NoError(err)
	approveData, err := erc20.EncodeApprove(s.spender, big.NewInt(1))
	s.Require().NoError(err)
	executionData, err := EncodeExecutionData([]Call{*NewCall(s.token, nil, approveData)})
	s.Require().NoError(err)

	err = New(s.client).CallExecute(s.T().Context(), bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithCode(authority, designator)), NewExecuteRequest(authority, ModeBatch(), executionData))
	s.Require().Error(err)
	s.Require().NotErrorIs(err, ErrUnsupportedExecutionMode)
	_, ok := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(ok, "a foreign caller must hit the executor's self-call check: %v", err)

	s.T().Logf("ERC7821 Test04RejectsForeignCaller Result")
	s.T().Logf("\t%s calling %s's batch: %v", s.from, authority, err)
}

func (s *ERC7821Suite) Test05SelfSponsoredDelegateAndExecute() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())

	mintData, err := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil).EncodeCall(authority, s.MintValue)
	s.Require().NoError(err)
	mintCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), mintData).WithGasLimitBuffer(s.LimitBuffer)
	mintHash, err := tx.Submit(s.T().Context(), s.client, tx.NewDynamicFeeTxBuilder(), mintCfg, s.key)
	s.Require().NoError(err)
	mintReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, mintHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(mintReceipt.Status, "mint reverted")
	mintPrice := mintReceipt.EffectiveGasPrice
	s.Require().NotNil(mintPrice)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(mintPrice, new(big.Int).SetUint64(mintReceipt.GasUsed)))
	s.mu.Unlock()

	authNonce, err := eip7702.SelfAuthorizationNonce(0)
	s.Require().NoError(err)
	auth, err := eip7702.NewAuthorization(s.ChainID, s.executor, authNonce)
	s.Require().NoError(err)
	s.Require().NoError(auth.Sign(authorityKey))
	s.Require().NoError(eip7702.CheckAuthorization(auth, authority, s.ChainID, s.executor))

	approveValue := big.NewInt(7_000)
	transferValue := big.NewInt(3_000)
	approveData, err := erc20.EncodeApprove(s.spender, approveValue)
	s.Require().NoError(err)
	transferData, err := erc20.EncodeTransfer(s.recipient, transferValue)
	s.Require().NoError(err)
	executionData, err := EncodeExecutionData([]Call{*NewCall(s.token, nil, approveData), *NewCall(s.token, nil, transferData)})
	s.Require().NoError(err)
	calldata, err := EncodeExecute(ModeBatch(), executionData)
	s.Require().NoError(err)

	cfg := tx.NewSetCodeTxConfigurator(authority, authority, big.NewInt(0), calldata, []core.Authorization{*auth}).
		WithChainID(s.ChainID).
		WithNonce(0).
		WithGasLimitBuffer(s.LimitBuffer)
	var tmpl tx.Template = cfg
	if s.nodeInterface != nil {
		tmpl = nodeinterface.NewSetCodeTemplate(s.nodeInterface, cfg)
	}
	preview, err := tmpl.Builder().Build(s.T().Context(), cfg, s.client)
	s.Require().NoError(err)

	funding := new(big.Int).Mul(preview.MaxFee(), big.NewInt(2))
	fundCfg := tx.NewDynamicFeeTxConfigurator(s.from, authority, funding, nil).WithGasLimitBuffer(s.LimitBuffer)
	fundHash, err := tx.Submit(s.T().Context(), s.client, tx.NewDynamicFeeTxBuilder(), fundCfg, s.key)
	s.Require().NoError(err)
	fundReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, fundHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(fundReceipt.Status, "funding reverted")
	fundPrice := fundReceipt.EffectiveGasPrice
	s.Require().NotNil(fundPrice)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(fundPrice, new(big.Int).SetUint64(fundReceipt.GasUsed)))
	s.totalFee.Add(s.totalFee, funding)
	s.mu.Unlock()

	var hash *types.Hash
	deadline := time.Now().Add(20 * time.Second)
	for {
		var sentTx core.Transaction
		sentTx, err = New(s.client).Execute(s.T().Context(), bind.NewTransactOptions(authorityKey, tmpl), NewExecuteRequest(authority, ModeBatch(), executionData))
		if err == nil {
			hash, err = sentTx.Hash()
		}
		if err == nil || time.Now().After(deadline) {
			break
		}
		time.Sleep(s.ReceiptPollInterval)
	}
	s.Require().NoError(err, "self-sponsored delegate+execute not accepted after funding")
	s.T().Logf("Test05SelfSponsoredDelegateAndExecute: sent type-4 delegate+execute, tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "delegate+execute reverted")
	s.mu.Lock()
	s.authorities = append(s.authorities, authorityKey)
	s.mu.Unlock()

	approvals, err := erc20.ExtractApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(approvals, 1)
	s.Require().True(approvals[0].Owner.Equal(authority))
	s.Require().True(approvals[0].Spender.Equal(s.spender))
	s.Require().Zero(approvals[0].Value.Cmp(approveValue))
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.Equal(authority))
	s.Require().True(transfers[0].To.Equal(s.recipient))
	s.Require().Zero(transfers[0].Value.Cmp(transferValue))

	code, err := eip7702.NewEIP7702(s.client).GetDelegation(s.T().Context(), bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), eip7702.NewGetDelegationRequest(authority))
	s.Require().NoError(err)
	s.Require().Equal(eip7702.DelegatedCode, code.Kind)
	s.Require().True(s.executor.Equal(code.Delegate))

	var nonceHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetTransactionCount("nonce", authority.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &nonceHex)))
	s.Require().Equal("0x2", nonceHex)

	s.T().Logf("ERC7821 Test05SelfSponsoredDelegateAndExecute Result")
	s.T().Logf("\tAuthority %s: delegated to %s and ran approve(%s) + transfer(%s) in one tx", authority, code.Delegate, approveValue, transferValue)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC7821Suite) Test06DelegatedBatchOfBatches() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())

	auth, err := eip7702.NewAuthorization(s.ChainID, s.executor, 0)
	s.Require().NoError(err)
	s.Require().NoError(auth.Sign(authorityKey))
	delegateCfg := tx.NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, []core.Authorization{*auth}).WithGasLimitBuffer(s.LimitBuffer)
	var delegateBuilder tx.Builder = tx.NewSetCodeTxBuilder()
	if s.nodeInterface != nil {
		delegateBuilder = nodeinterface.NewSetCodeTxBuilder(s.nodeInterface)
	}
	delegateHash, err := tx.Submit(s.T().Context(), s.client, delegateBuilder, delegateCfg, s.key)
	s.Require().NoError(err)
	delegateReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, delegateHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(delegateReceipt.Status, "sponsored delegation reverted")
	delegatePrice := delegateReceipt.EffectiveGasPrice
	s.Require().NotNil(delegatePrice)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(delegatePrice, new(big.Int).SetUint64(delegateReceipt.GasUsed)))
	s.authorities = append(s.authorities, authorityKey)
	s.mu.Unlock()

	first, err := erc20.EncodeApprove(s.spender, big.NewInt(11))
	s.Require().NoError(err)
	second, err := erc20.EncodeApprove(s.recipient, big.NewInt(22))
	s.Require().NoError(err)
	batchA, err := EncodeExecutionData([]Call{*NewCall(s.token, nil, first)})
	s.Require().NoError(err)
	batchB, err := EncodeExecutionDataWithOpData([]Call{*NewCall(s.token, nil, second)}, nil)
	s.Require().NoError(err)
	executionData, err := EncodeBatchOfBatches([][]byte{batchA, batchB})
	s.Require().NoError(err)
	calldata, err := EncodeExecute(ModeBatchOfBatches(), executionData)
	s.Require().NoError(err)

	cfg := tx.NewDynamicFeeTxConfigurator(authority, authority, big.NewInt(0), calldata).
		WithChainID(s.ChainID).
		WithGasLimitBuffer(s.LimitBuffer)
	var preview core.Transaction
	s.Require().Eventually(func() bool {
		preview, err = tx.NewDynamicFeeTxBuilder().Build(s.T().Context(), cfg, s.client)
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "batch of batches not estimable after delegation")

	funding := new(big.Int).Mul(preview.MaxFee(), big.NewInt(2))
	fundCfg := tx.NewDynamicFeeTxConfigurator(s.from, authority, funding, nil).WithGasLimitBuffer(s.LimitBuffer)
	fundHash, err := tx.Submit(s.T().Context(), s.client, tx.NewDynamicFeeTxBuilder(), fundCfg, s.key)
	s.Require().NoError(err)
	fundReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, fundHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(fundReceipt.Status, "funding reverted")
	fundPrice := fundReceipt.EffectiveGasPrice
	s.Require().NotNil(fundPrice)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(fundPrice, new(big.Int).SetUint64(fundReceipt.GasUsed)))
	s.totalFee.Add(s.totalFee, funding)
	s.mu.Unlock()

	var hash *types.Hash
	deadline := time.Now().Add(20 * time.Second)
	for {
		var sentTx core.Transaction
		sentTx, err = New(s.client).Execute(s.T().Context(), bind.NewTransactOptions(authorityKey, cfg), NewExecuteRequest(authority, ModeBatchOfBatches(), executionData))
		if err == nil {
			hash, err = sentTx.Hash()
		}
		if err == nil || time.Now().After(deadline) {
			break
		}
		time.Sleep(s.ReceiptPollInterval)
	}
	s.Require().NoError(err, "batch of batches not accepted after funding")

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "batch of batches reverted")

	approvals, err := erc20.ExtractApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(approvals, 2)
	s.Require().True(approvals[0].Owner.Equal(authority))
	s.Require().True(approvals[0].Spender.Equal(s.spender))
	s.Require().Zero(approvals[0].Value.Cmp(big.NewInt(11)))
	s.Require().True(approvals[1].Spender.Equal(s.recipient))
	s.Require().Zero(approvals[1].Value.Cmp(big.NewInt(22)))

	s.T().Logf("ERC7821 Test06DelegatedBatchOfBatches Result")
	s.T().Logf("\tAuthority %s (sponsored delegation %s) ran 2 batches via type-2 execute", authority, delegateHash)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}
