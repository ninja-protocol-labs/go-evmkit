package erc7579

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"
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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4337"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC7579Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	ChainID             *big.Int
	EntryPointHex       string
	NicksFactoryHex     string
	AccountByteCode     string
	ValidatorByteCode   string
	ExecutorByteCode    string
	HookByteCode        string
	FallbackByteCode    string
	TargetByteCode      string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	VerificationGas     *big.Int
	CallGas             *big.Int
	PreVerificationGas  *big.Int
	DepositValue        *big.Int

	ctx    context.Context
	cancel context.CancelFunc

	client     rpc.Client
	erc7579    *ERC7579
	entryPoint *erc4337.EntryPoint
	key        *types.PrivateKey
	from       *types.Address
	owner      *types.PrivateKey
	ownerAddr  *types.Address
	ep         *types.Address
	account    *types.Address
	validator  *types.Address
	executor   *types.Address
	hook       *types.Address
	fallback   *types.Address
	target     *types.Address
	nonceKey   *big.Int
	maxFee     *big.Int
	priority   *big.Int
	totalFee   *big.Int
}

func TestERC7579Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.EntryPointV08 == "" || c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no EntryPoint v0.8 or Nick's factory configured for this network")
	}

	suite.Run(t, &ERC7579Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		ChainID:             big.NewInt(int64(c.Constant.ChainID)),
		EntryPointHex:       c.Addresses.Standard.EntryPointV08,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		AccountByteCode:     testenv.ERC7579AccountMockByteCodeHex,
		ValidatorByteCode:   testenv.ERC7579ValidatorMockByteCodeHex,
		ExecutorByteCode:    testenv.ERC7579ExecutorMockByteCodeHex,
		HookByteCode:        testenv.ERC7579HookMockByteCodeHex,
		FallbackByteCode:    testenv.ERC7579FallbackMockByteCodeHex,
		TargetByteCode:      testenv.ERC7579TargetMockByteCodeHex,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             15 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         150,
		VerificationGas:     big.NewInt(300_000),
		CallGas:             big.NewInt(1_500_000),
		PreVerificationGas:  big.NewInt(80_000),
		DepositValue:        big.NewInt(100_000_000_000_000),
	})
}

func (s *ERC7579Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc7579 = New(s.client)
	s.entryPoint = erc4337.New(s.client)
	s.totalFee = big.NewInt(0)
	s.ep = types.MustNewAddressFromHex(s.EntryPointHex)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	s.owner, err = types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.ownerAddr = core.PubkeyToAddress(s.owner.PublicKey())

	var gasPriceHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGasPrice("gasPrice", &gasPriceHex)))
	gasPrice, err := encoding.Hex.DecodeBig(gasPriceHex)
	s.Require().NoError(err)
	s.priority = big.NewInt(1_000_000)
	var priorityHex string
	if s.client.Call(s.ctx, rpc.ETHMaxPriorityFeePerGas("priority", &priorityHex)) == nil {
		s.priority, err = encoding.Hex.DecodeBig(priorityHex)
		s.Require().NoError(err)
	}
	s.maxFee = new(big.Int).Add(new(big.Int).Mul(gasPrice, big.NewInt(2)), s.priority)

	factory := types.MustNewAddressFromHex(s.NicksFactoryHex)
	deployer := deploy.NewNicksDeployer(s.client)
	run := time.Now().UnixNano()
	for _, d := range []struct {
		label string
		code  string
		out   **types.Address
	}{
		{"ERC7579ValidatorMock", s.ValidatorByteCode, &s.validator},
		{"ERC7579ExecutorMock", s.ExecutorByteCode, &s.executor},
		{"ERC7579HookMock", s.HookByteCode, &s.hook},
		{"ERC7579FallbackMock", s.FallbackByteCode, &s.fallback},
		{"ERC7579TargetMock", s.TargetByteCode, &s.target},
	} {
		code, err := encoding.Hex.Decode(d.code)
		s.Require().NoError(err)
		req := deploy.NewCreate2Request(factory, deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(code, nil, nil), [32]byte(core.Keccak256(fmt.Appendf(nil, "evmkit-7579-%s-%d", d.label, run)).Bytes())))
		signed, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "%s deploy reverted", d.label)
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
		*d.out, err = deployer.DeployAddress(req)
		s.Require().NoError(err)
		s.T().Logf("SetupSuite: deployed %s %s (tx %s, gas %d)", d.label, *d.out, hash, receipt.GasUsed)
	}

	code, err := encoding.Hex.Decode(s.AccountByteCode)
	s.Require().NoError(err)
	req := deploy.NewCreate2Request(factory, deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(code, abi.NewTypes(abi.Address, abi.Bytes), []any{s.validator, s.ownerAddr.Bytes()}), [32]byte(core.Keccak256(fmt.Appendf(nil, "evmkit-7579-account-%d", run)).Bytes())))
	signed, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "account deploy reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.account, err = deployer.DeployAddress(req)
	s.Require().NoError(err)
	installed, err := ExtractModulesInstalled(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(installed, 1)
	s.Require().True(installed[0].Contract.Equal(s.account))
	s.Require().Zero(installed[0].ModuleTypeID.Cmp(big.NewInt(ModuleTypeValidator)))
	s.Require().True(installed[0].Module.Equal(s.validator))
	s.nonceKey = new(big.Int).Lsh(new(big.Int).SetBytes(s.validator.Bytes()), 32)

	depositTx, err := s.entryPoint.DepositTo(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(s.DepositValue), erc4337.NewDepositToRequest(s.ep, s.account))
	s.Require().NoError(err)
	depositHash, err := depositTx.Hash()
	s.Require().NoError(err)
	deposit, err := tx.WaitForReceipt(s.ctx, s.client, depositHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(deposit.Status, "depositTo reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(deposit.EffectiveGasPrice, new(big.Int).SetUint64(deposit.GasUsed)))

	fundTx, err := bind.Transact(s.ctx, s.client, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(1_000)), s.account, []byte{})
	s.Require().NoError(err)
	fundHash, err := fundTx.Hash()
	s.Require().NoError(err)
	fund, err := tx.WaitForReceipt(s.ctx, s.client, fundHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(fund.Status, "funding the account reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(fund.EffectiveGasPrice, new(big.Int).SetUint64(fund.GasUsed)))

	s.T().Logf("SetupSuite: account %s (deploy %s, gas %d) validated by %s for fresh owner %s, EntryPoint deposit %s wei, balance 1000 wei", s.account, hash, receipt.GasUsed, s.validator, s.ownerAddr, s.DepositValue)
}

func (s *ERC7579Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC7579Suite total fee spent (excluding the %s wei EntryPoint deposit): %s %s", s.DepositValue, decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC7579Suite) Test01AccountReportsItsSurface() {
	id, err := s.erc7579.AccountID(s.ctx, nil, NewContractRequest(s.account))
	s.Require().NoError(err)
	s.Require().Equal("@openzeppelin/contracts.AccountERC7579Hooked.v1.0.0", id)

	for _, m := range []Mode{ModeSingle, ModeBatch, ModeDelegatecall, ModeTrySingle, ModeTryBatch, ModeTryDelegatecall, NewMode(CallTypeBatch, ExecTypeTry, [4]byte{0x12, 0x34, 0x56, 0x78}, [22]byte{0xff})} {
		ok, err := s.erc7579.SupportsExecutionMode(s.ctx, nil, NewSupportsExecutionModeRequest(s.account, m))
		s.Require().NoError(err)
		s.Require().True(ok, "mode %x", m)
	}
	for _, m := range []Mode{NewMode(CallTypeStatic, ExecTypeDefault, [4]byte{}, [22]byte{}), NewMode(CallTypeSingle, 0x02, [4]byte{}, [22]byte{}), {0x02}} {
		ok, err := s.erc7579.SupportsExecutionMode(s.ctx, nil, NewSupportsExecutionModeRequest(s.account, m))
		s.Require().NoError(err)
		s.Require().False(ok, "mode %x", m)
	}

	for id, want := range map[int64]bool{0: false, ModuleTypeValidator: true, ModuleTypeExecutor: true, ModuleTypeFallback: true, ModuleTypeHook: true, 5: false} {
		ok, err := s.erc7579.SupportsModule(s.ctx, nil, NewModuleTypeRequest(s.account, big.NewInt(id)))
		s.Require().NoError(err)
		s.Require().Equal(want, ok, "module type %d", id)
	}

	ok, err := s.erc7579.IsModuleInstalled(s.ctx, nil, NewModuleRequest(s.account, big.NewInt(ModuleTypeValidator), s.validator, nil))
	s.Require().NoError(err)
	s.Require().True(ok)
	ok, err = s.erc7579.IsModuleInstalled(s.ctx, nil, NewModuleRequest(s.account, big.NewInt(ModuleTypeExecutor), s.executor, nil))
	s.Require().NoError(err)
	s.Require().False(ok)

	for module, typeID := range map[*types.Address]int64{s.validator: ModuleTypeValidator, s.executor: ModuleTypeExecutor, s.fallback: ModuleTypeFallback, s.hook: ModuleTypeHook} {
		for other := int64(1); other <= 4; other++ {
			ok, err := s.erc7579.IsModuleType(s.ctx, nil, NewModuleTypeRequest(module, big.NewInt(other)))
			s.Require().NoError(err)
			s.Require().Equal(other == typeID, ok, "module %s type %d", module, other)
		}
	}

	s.T().Logf("ERC7579 Test01AccountReportsItsSurface Result")
	s.T().Logf("\taccountId %q; single/batch/delegatecall x default/try supported, staticcall and exec type 0x02 not; module types 1-4 supported", id)
}

func (s *ERC7579Suite) Test02ExecuteSingleThroughAUserOperation() {
	hit, err := abi.NewFunction("hit", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256)).EncodeCall(big.NewInt(1))
	s.Require().NoError(err)
	execution, err := EncodeSingleExecution(s.target, big.NewInt(7), hit)
	s.Require().NoError(err)
	callData, err := EncodeExecute(ModeSingle, execution)
	s.Require().NoError(err)
	s.Require().NoError(s.erc7579.CallExecute(s.ctx, bind.NewCallOptions().WithFrom(s.ep), NewExecuteRequest(s.account, ModeSingle, execution)))

	nonce, err := s.entryPoint.GetNonce(s.ctx, nil, erc4337.NewGetNonceRequest(s.ep, s.account, s.nonceKey))
	s.Require().NoError(err)
	op := erc4337.UserOperation{Sender: s.account, Nonce: nonce, CallData: callData, CallGasLimit: s.CallGas, VerificationGasLimit: s.VerificationGas, PreVerificationGas: s.PreVerificationGas, MaxFeePerGas: s.maxFee, MaxPriorityFeePerGas: s.priority}
	sig, err := op.SignV08(s.ep, s.ChainID, nil, s.owner)
	s.Require().NoError(err)
	op.Signature = sig.LegacyBytes()
	signed, err := s.entryPoint.HandleOps(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithChainID(s.ChainID).WithGasLimitBuffer(s.LimitBuffer)), erc4337.NewHandleOpsRequest(s.ep, []erc4337.UserOperation{op}, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "handleOps reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	events, err := erc4337.ExtractUserOperationEvents(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Success)

	hitEvent := abi.NewEvent("Hit", []abi.EventParam{{Type: abi.Address, Indexed: true}, {Type: abi.Address, Indexed: true}, {Type: abi.Uint256}, {Type: abi.Uint256}}, false)
	var hits [][]any
	for _, log := range receipt.Logs {
		topics, err := abi.TopicsFromHashes(log.Topics)
		s.Require().NoError(err)
		if log.Address.Equal(s.target) && hitEvent.Matches(topics[0]) {
			vals, err := hitEvent.Decode(topics, log.Data)
			s.Require().NoError(err)
			hits = append(hits, vals)
		}
	}
	s.Require().Len(hits, 1)
	s.Require().True(hits[0][0].(*types.Address).Equal(s.account))
	s.Require().Zero(hits[0][2].(*big.Int).Cmp(big.NewInt(7)))
	s.Require().Zero(hits[0][3].(*big.Int).Cmp(big.NewInt(1)))

	s.T().Logf("ERC7579 Test02ExecuteSingleThroughAUserOperation Result")
	s.T().Logf("\tvalidator-keyed nonce %s; target hit by %s with 7 wei, tag 1", nonce, s.account)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC7579Suite) Test03ExecuteBatchAndTryBatch() {
	hitFn := abi.NewFunction("hit", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	failFn := abi.NewFunction("fail", abi.NewTypes(abi.Uint256), nil)
	hit2, err := hitFn.EncodeCall(big.NewInt(2))
	s.Require().NoError(err)
	fail3, err := failFn.EncodeCall(big.NewInt(3))
	s.Require().NoError(err)
	hit4, err := hitFn.EncodeCall(big.NewInt(4))
	s.Require().NoError(err)
	batch, err := EncodeBatchExecution([]Execution{*NewExecution(s.target, nil, hit2), *NewExecution(s.target, nil, fail3), *NewExecution(s.target, big.NewInt(1), hit4)})
	s.Require().NoError(err)

	strict := s.erc7579.CallExecute(s.ctx, bind.NewCallOptions().WithFrom(s.ep), NewExecuteRequest(s.account, ModeBatch, batch))
	s.Require().Error(strict)
	s.Require().NotErrorIs(strict, ErrUnknown, "the target's revert bubbles up unmapped")
	s.Require().ErrorContains(strict, "erc7579: callExecute: ")
	s.Require().NoError(s.erc7579.CallExecute(s.ctx, bind.NewCallOptions().WithFrom(s.ep), NewExecuteRequest(s.account, ModeTryBatch, batch)))

	callData, err := EncodeExecute(ModeTryBatch, batch)
	s.Require().NoError(err)
	nonce, err := s.entryPoint.GetNonce(s.ctx, nil, erc4337.NewGetNonceRequest(s.ep, s.account, s.nonceKey))
	s.Require().NoError(err)
	op := erc4337.UserOperation{Sender: s.account, Nonce: nonce, CallData: callData, CallGasLimit: s.CallGas, VerificationGasLimit: s.VerificationGas, PreVerificationGas: s.PreVerificationGas, MaxFeePerGas: s.maxFee, MaxPriorityFeePerGas: s.priority}
	sig, err := op.SignV08(s.ep, s.ChainID, nil, s.owner)
	s.Require().NoError(err)
	op.Signature = sig.LegacyBytes()
	signed, err := s.entryPoint.HandleOps(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithChainID(s.ChainID).WithGasLimitBuffer(s.LimitBuffer)), erc4337.NewHandleOpsRequest(s.ep, []erc4337.UserOperation{op}, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "handleOps reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	events, err := erc4337.ExtractUserOperationEvents(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Success)

	fails, err := ExtractTryExecuteFails(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(fails, 1)
	s.Require().True(fails[0].Contract.Equal(s.account))
	s.Require().Zero(fails[0].Index.Cmp(big.NewInt(1)))
	tag, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(3))
	s.Require().NoError(err)
	sel := abi.NewError("ERC7579TargetMockFailed", abi.NewTypes(abi.Uint256)).Selector()
	s.Require().Equal(append(sel[:], tag...), fails[0].ReturnData)
	hits := 0
	for _, log := range receipt.Logs {
		if log.Address.Equal(s.target) {
			hits++
		}
	}
	s.Require().Equal(2, hits)

	s.T().Logf("ERC7579 Test03ExecuteBatchAndTryBatch Result")
	s.T().Logf("\tdefault batch -> %v", strict)
	s.T().Logf("\ttry batch: entry %s failed with %x, 2 hits landed", fails[0].Index, fails[0].ReturnData)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC7579Suite) Test04DelegatecallRunsInTheAccount() {
	hit, err := abi.NewFunction("hit", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256)).EncodeCall(big.NewInt(5))
	s.Require().NoError(err)
	callData, err := EncodeExecute(ModeDelegatecall, EncodeDelegatecallExecution(s.target, hit))
	s.Require().NoError(err)

	nonce, err := s.entryPoint.GetNonce(s.ctx, nil, erc4337.NewGetNonceRequest(s.ep, s.account, s.nonceKey))
	s.Require().NoError(err)
	op := erc4337.UserOperation{Sender: s.account, Nonce: nonce, CallData: callData, CallGasLimit: s.CallGas, VerificationGasLimit: s.VerificationGas, PreVerificationGas: s.PreVerificationGas, MaxFeePerGas: s.maxFee, MaxPriorityFeePerGas: s.priority}
	sig, err := op.SignV08(s.ep, s.ChainID, nil, s.owner)
	s.Require().NoError(err)
	op.Signature = sig.LegacyBytes()
	signed, err := s.entryPoint.HandleOps(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithChainID(s.ChainID).WithGasLimitBuffer(s.LimitBuffer)), erc4337.NewHandleOpsRequest(s.ep, []erc4337.UserOperation{op}, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "handleOps reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	events, err := erc4337.ExtractUserOperationEvents(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Success)

	hitEvent := abi.NewEvent("Hit", []abi.EventParam{{Type: abi.Address, Indexed: true}, {Type: abi.Address, Indexed: true}, {Type: abi.Uint256}, {Type: abi.Uint256}}, false)
	var hits [][]any
	for _, log := range receipt.Logs {
		topics, err := abi.TopicsFromHashes(log.Topics)
		s.Require().NoError(err)
		if hitEvent.Matches(topics[0]) {
			s.Require().True(log.Address.Equal(s.account), "a delegatecall logs from the account")
			vals, err := hitEvent.Decode(topics, log.Data)
			s.Require().NoError(err)
			hits = append(hits, vals)
		}
	}
	s.Require().Len(hits, 1)
	s.Require().True(hits[0][0].(*types.Address).Equal(s.ep), "msg.sender stays the EntryPoint")
	s.Require().True(hits[0][1].(*types.Address).Equal(s.account), "address(this) is the account")

	s.T().Logf("ERC7579 Test04DelegatecallRunsInTheAccount Result")
	s.T().Logf("\tHit logged by %s with sender %s and self %s", s.account, hits[0][0], hits[0][1])
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC7579Suite) Test05InstalledExecutorRunsExecutions() {
	install, err := EncodeInstallModule(big.NewInt(ModuleTypeExecutor), s.executor, s.from.Bytes())
	s.Require().NoError(err)
	s.Require().NoError(s.erc7579.CallInstallModule(s.ctx, bind.NewCallOptions().WithFrom(s.account), NewModuleRequest(s.account, big.NewInt(ModuleTypeExecutor), s.executor, s.from.Bytes())))

	nonce, err := s.entryPoint.GetNonce(s.ctx, nil, erc4337.NewGetNonceRequest(s.ep, s.account, s.nonceKey))
	s.Require().NoError(err)
	op := erc4337.UserOperation{Sender: s.account, Nonce: nonce, CallData: install, CallGasLimit: s.CallGas, VerificationGasLimit: s.VerificationGas, PreVerificationGas: s.PreVerificationGas, MaxFeePerGas: s.maxFee, MaxPriorityFeePerGas: s.priority}
	sig, err := op.SignV08(s.ep, s.ChainID, nil, s.owner)
	s.Require().NoError(err)
	op.Signature = sig.LegacyBytes()
	signed, err := s.entryPoint.HandleOps(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithChainID(s.ChainID).WithGasLimitBuffer(s.LimitBuffer)), erc4337.NewHandleOpsRequest(s.ep, []erc4337.UserOperation{op}, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "handleOps reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	events, err := erc4337.ExtractUserOperationEvents(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Success)
	installed, err := ExtractModulesInstalled(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(installed, 1)
	s.Require().Zero(installed[0].ModuleTypeID.Cmp(big.NewInt(ModuleTypeExecutor)))
	s.Require().True(installed[0].Module.Equal(s.executor))
	ok, err := s.erc7579.IsModuleInstalled(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewModuleRequest(s.account, big.NewInt(ModuleTypeExecutor), s.executor, nil))
	s.Require().NoError(err)
	s.Require().True(ok)

	hit, err := abi.NewFunction("hit", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256)).EncodeCall(big.NewInt(6))
	s.Require().NoError(err)
	execution, err := EncodeSingleExecution(s.target, nil, hit)
	s.Require().NoError(err)
	returnData, err := s.erc7579.CallExecuteFromExecutor(s.ctx, bind.NewCallOptions().WithFrom(s.executor), NewExecuteRequest(s.account, ModeSingle, execution))
	s.Require().NoError(err)
	s.Require().Len(returnData, 1)
	s.Require().Zero(new(big.Int).SetBytes(returnData[0]).Cmp(big.NewInt(12)))
	_, notExecutor := s.erc7579.CallExecuteFromExecutor(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.account, ModeSingle, execution))
	s.Require().ErrorIs(notExecutor, ErrUninstalledModule)

	run, err := abi.NewFunction("execute", abi.NewTypes(abi.Address, abi.Bytes32, abi.Bytes), abi.NewTypes(abi.Slice(abi.Bytes))).EncodeCall(s.account, ModeSingle[:], execution)
	s.Require().NoError(err)
	runTx, err := bind.Transact(s.ctx, s.client, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), s.executor, run)
	s.Require().NoError(err)
	runHash, err := runTx.Hash()
	s.Require().NoError(err)
	runReceipt, err := tx.WaitForReceipt(s.ctx, s.client, runHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(runReceipt.Status, "executor run reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(runReceipt.EffectiveGasPrice, new(big.Int).SetUint64(runReceipt.GasUsed)))
	hitTopic, ok := abi.NewEvent("Hit", []abi.EventParam{{Type: abi.Address, Indexed: true}, {Type: abi.Address, Indexed: true}, {Type: abi.Uint256}, {Type: abi.Uint256}}, false).Topic0()
	s.Require().True(ok)
	hits := 0
	for _, log := range runReceipt.Logs {
		if log.Address.Equal(s.target) && log.Topics[0].Equal(types.NewHashFromBytes(hitTopic[:])) {
			s.Require().Equal(s.account.Bytes(), log.Topics[1].Bytes()[12:])
			hits++
		}
	}
	s.Require().Equal(1, hits)

	s.T().Logf("ERC7579 Test05InstalledExecutorRunsExecutions Result")
	s.T().Logf("\tinstalled executor %s (operator %s) -> returnData %x; caller %s -> %v", s.executor, s.from, returnData[0], s.from, notExecutor)
	s.T().Logf("\tTx: install %s (gas %d), executor run %s (gas %d)", hash, receipt.GasUsed, runHash, runReceipt.GasUsed)
}

func (s *ERC7579Suite) Test06HookWrapsExecutions() {
	install, err := EncodeInstallModule(big.NewInt(ModuleTypeHook), s.hook, nil)
	s.Require().NoError(err)
	hit, err := abi.NewFunction("hit", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256)).EncodeCall(big.NewInt(7))
	s.Require().NoError(err)
	execution, err := EncodeSingleExecution(s.target, nil, hit)
	s.Require().NoError(err)
	execute, err := EncodeExecute(ModeSingle, execution)
	s.Require().NoError(err)
	batch, err := EncodeBatchExecution([]Execution{*NewExecution(s.account, nil, install), *NewExecution(s.account, nil, execute)})
	s.Require().NoError(err)
	callData, err := EncodeExecute(ModeBatch, batch)
	s.Require().NoError(err)

	nonce, err := s.entryPoint.GetNonce(s.ctx, nil, erc4337.NewGetNonceRequest(s.ep, s.account, s.nonceKey))
	s.Require().NoError(err)
	op := erc4337.UserOperation{Sender: s.account, Nonce: nonce, CallData: callData, CallGasLimit: s.CallGas, VerificationGasLimit: s.VerificationGas, PreVerificationGas: s.PreVerificationGas, MaxFeePerGas: s.maxFee, MaxPriorityFeePerGas: s.priority}
	sig, err := op.SignV08(s.ep, s.ChainID, nil, s.owner)
	s.Require().NoError(err)
	op.Signature = sig.LegacyBytes()
	signed, err := s.entryPoint.HandleOps(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithChainID(s.ChainID).WithGasLimitBuffer(s.LimitBuffer)), erc4337.NewHandleOpsRequest(s.ep, []erc4337.UserOperation{op}, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "handleOps reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	events, err := erc4337.ExtractUserOperationEvents(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Success)
	installed, err := ExtractModulesInstalled(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(installed, 1)
	s.Require().True(installed[0].Module.Equal(s.hook))

	preCheck := abi.NewEvent("PreCheck", []abi.EventParam{{Type: abi.Address, Indexed: true}, {Type: abi.Address}, {Type: abi.Uint256}, {Type: abi.Bytes4}}, false)
	postCheck := abi.NewEvent("PostCheck", []abi.EventParam{{Type: abi.Address, Indexed: true}, {Type: abi.Bytes}}, false)
	var pre, post [][]any
	for _, log := range receipt.Logs {
		if !log.Address.Equal(s.hook) {
			continue
		}
		topics, err := abi.TopicsFromHashes(log.Topics)
		s.Require().NoError(err)
		if preCheck.Matches(topics[0]) {
			vals, err := preCheck.Decode(topics, log.Data)
			s.Require().NoError(err)
			pre = append(pre, vals)
		}
		if postCheck.Matches(topics[0]) {
			vals, err := postCheck.Decode(topics, log.Data)
			s.Require().NoError(err)
			post = append(post, vals)
		}
	}
	s.Require().Len(pre, 1, "the hook only wraps the nested execute, not the batch that installed it")
	s.Require().Len(post, 1)
	s.Require().True(pre[0][0].(*types.Address).Equal(s.account))
	s.Require().True(pre[0][1].(*types.Address).Equal(s.account), "the nested execute is a self-call")
	s.Require().Equal(executeFn.SelectorBytes(), pre[0][3].([]byte))

	second := s.erc7579.CallInstallModule(s.ctx, bind.NewCallOptions().WithFrom(s.account), NewModuleRequest(s.account, big.NewInt(ModuleTypeHook), s.target, nil))
	s.Require().ErrorIs(second, ErrHookModuleAlreadyPresent)
	hookData, err := s.erc7579.CallPreCheck(s.ctx, bind.NewCallOptions().WithFrom(s.account), NewPreCheckRequest(s.hook, s.from, big.NewInt(1), execute))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).SetBytes(hookData).Cmp(big.NewInt(2)))
	s.Require().NoError(s.erc7579.CallPostCheck(s.ctx, bind.NewCallOptions().WithFrom(s.account), NewModuleDataRequest(s.hook, hookData)))

	s.T().Logf("ERC7579 Test06HookWrapsExecutions Result")
	s.T().Logf("\thook %s logged preCheck(sender %s, selector %x) and postCheck(%x); second hook -> %v", s.hook, pre[0][1], pre[0][3], post[0][1], second)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC7579Suite) Test07FallbackRoutesBySelector() {
	whoCalled := abi.NewFunction("whoCalled", nil, abi.NewTypes(abi.Address, abi.Address))
	fail := abi.NewFunction("fail", nil, nil)
	var executions []Execution
	for _, sel := range [][]byte{whoCalled.SelectorBytes(), fail.SelectorBytes(), {0x01, 0xff, 0xc9, 0xa7}} {
		install, err := EncodeInstallModule(big.NewInt(ModuleTypeFallback), s.fallback, sel)
		s.Require().NoError(err)
		executions = append(executions, *NewExecution(s.account, nil, install))
	}
	batch, err := EncodeBatchExecution(executions)
	s.Require().NoError(err)
	callData, err := EncodeExecute(ModeBatch, batch)
	s.Require().NoError(err)

	nonce, err := s.entryPoint.GetNonce(s.ctx, nil, erc4337.NewGetNonceRequest(s.ep, s.account, s.nonceKey))
	s.Require().NoError(err)
	op := erc4337.UserOperation{Sender: s.account, Nonce: nonce, CallData: callData, CallGasLimit: s.CallGas, VerificationGasLimit: s.VerificationGas, PreVerificationGas: s.PreVerificationGas, MaxFeePerGas: s.maxFee, MaxPriorityFeePerGas: s.priority}
	sig, err := op.SignV08(s.ep, s.ChainID, nil, s.owner)
	s.Require().NoError(err)
	op.Signature = sig.LegacyBytes()
	signed, err := s.entryPoint.HandleOps(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithChainID(s.ChainID).WithGasLimitBuffer(s.LimitBuffer)), erc4337.NewHandleOpsRequest(s.ep, []erc4337.UserOperation{op}, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "handleOps reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	events, err := erc4337.ExtractUserOperationEvents(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Success)
	installed, err := ExtractModulesInstalled(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(installed, 3)
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	ok, err := s.erc7579.IsModuleInstalled(s.ctx, at, NewModuleRequest(s.account, big.NewInt(ModuleTypeFallback), s.fallback, whoCalled.SelectorBytes()))
	s.Require().NoError(err)
	s.Require().True(ok)
	ok, err = s.erc7579.IsModuleInstalled(s.ctx, at, NewModuleRequest(s.account, big.NewInt(ModuleTypeFallback), s.fallback, []byte{0xde, 0xad, 0xbe, 0xef}))
	s.Require().NoError(err)
	s.Require().False(ok)

	data, err := bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from).WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), s.account, whoCalled.SelectorBytes())
	s.Require().NoError(err)
	who, err := whoCalled.DecodeReturn(data)
	s.Require().NoError(err)
	s.Require().True(who[0].(*types.Address).Equal(s.account))
	s.Require().True(who[1].(*types.Address).Equal(s.from), "ERC-2771 appends the original sender")

	ok, err = s.erc7579.SupportsInterface(s.ctx, at, erc165.NewSupportsInterfaceRequest(s.account, IERC7579ExecutionID))
	s.Require().NoError(err)
	s.Require().True(ok)
	ok, err = s.erc7579.SupportsInterface(s.ctx, at, erc165.NewSupportsInterfaceRequest(s.account, IERC7579ModuleConfigID))
	s.Require().NoError(err)
	s.Require().True(ok)
	ok, err = s.erc7579.SupportsInterface(s.ctx, at, erc165.NewSupportsInterfaceRequest(s.account, IERC7579HookID))
	s.Require().NoError(err)
	s.Require().False(ok)

	_, failErr := bind.Call(s.ctx, s.client, at, s.account, fail.SelectorBytes())
	s.Require().Error(failErr)
	s.Require().ErrorIs(MapRevertError(failErr), failErr, "a handler's revert bubbles up unmapped")
	_, missing := bind.Call(s.ctx, s.client, at, s.account, []byte{0xde, 0xad, 0xbe, 0xef})
	s.Require().ErrorIs(MapRevertError(missing), ErrMissingFallbackHandler)

	s.T().Logf("ERC7579 Test07FallbackRoutesBySelector Result")
	s.T().Logf("\twhoCalled() -> (%s, %s); ERC-165 via fallback: execution true, hook false", who[0], who[1])
	s.T().Logf("\tfail() -> %v; 0xdeadbeef -> %v", failErr, MapRevertError(missing))
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC7579Suite) Test08ERC1271ForwardsToTheValidator() {
	hash := core.Keccak256([]byte("evmkit erc7579 1271"))
	sig, err := s.owner.Sign(hash)
	s.Require().NoError(err)
	stranger, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	strangerSig, err := stranger.Sign(hash)
	s.Require().NoError(err)

	ok, err := s.erc7579.IsValidSignature(s.ctx, nil, erc1271.NewIsValidSignatureRequest(s.account, [32]byte(hash.Bytes()), append(append([]byte{}, s.validator.Bytes()...), sig.LegacyBytes()...)))
	s.Require().NoError(err)
	s.Require().True(ok)
	ok, err = s.erc7579.IsValidSignature(s.ctx, nil, erc1271.NewIsValidSignatureRequest(s.account, [32]byte(hash.Bytes()), sig.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().False(ok, "without the validator prefix no module is selected")
	ok, err = s.erc7579.IsValidSignature(s.ctx, nil, erc1271.NewIsValidSignatureRequest(s.account, [32]byte(hash.Bytes()), append(append([]byte{}, s.validator.Bytes()...), strangerSig.LegacyBytes()...)))
	s.Require().NoError(err)
	s.Require().False(ok)
	ok, err = s.erc7579.IsValidSignature(s.ctx, nil, erc1271.NewIsValidSignatureRequest(s.account, [32]byte(hash.Bytes()), append(append([]byte{}, s.executor.Bytes()...), sig.LegacyBytes()...)))
	s.Require().NoError(err)
	s.Require().False(ok, "the executor is not an installed validator")

	ok, err = s.erc7579.IsValidSignatureWithSender(s.ctx, bind.NewCallOptions().WithFrom(s.account), NewIsValidSignatureWithSenderRequest(s.validator, s.from, [32]byte(hash.Bytes()), sig.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().True(ok)
	ok, err = s.erc7579.IsValidSignatureWithSender(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewIsValidSignatureWithSenderRequest(s.validator, s.from, [32]byte(hash.Bytes()), sig.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().False(ok, "the validator keys its signer by the calling account")

	s.T().Logf("ERC7579 Test08ERC1271ForwardsToTheValidator Result")
	s.T().Logf("\tisValidSignature(%s) accepts validator ‖ owner signature, rejects a bare signature, a stranger and a non-validator prefix", hash)
}

func (s *ERC7579Suite) Test09ValidatorChecksUserOperations() {
	nonce, err := s.entryPoint.GetNonce(s.ctx, nil, erc4337.NewGetNonceRequest(s.ep, s.account, s.nonceKey))
	s.Require().NoError(err)
	execution, err := EncodeSingleExecution(s.target, nil, nil)
	s.Require().NoError(err)
	callData, err := EncodeExecute(ModeSingle, execution)
	s.Require().NoError(err)
	op := erc4337.UserOperation{Sender: s.account, Nonce: nonce, CallData: callData, CallGasLimit: s.CallGas, VerificationGasLimit: s.VerificationGas, PreVerificationGas: s.PreVerificationGas, MaxFeePerGas: s.maxFee, MaxPriorityFeePerGas: s.priority}
	opHash, err := op.HashV08(s.ep, s.ChainID, nil)
	s.Require().NoError(err)
	sig, err := s.owner.Sign(opHash)
	s.Require().NoError(err)
	op.Signature = sig.LegacyBytes()

	valid, err := s.erc7579.CallValidateUserOp(s.ctx, bind.NewCallOptions().WithFrom(s.account), NewValidateUserOpRequest(s.validator, &op, [32]byte(opHash.Bytes())))
	s.Require().NoError(err)
	s.Require().Zero(valid.Cmp(big.NewInt(ValidationSuccess)))

	stranger, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	strangerSig, err := stranger.Sign(opHash)
	s.Require().NoError(err)
	forged := op
	forged.Signature = strangerSig.LegacyBytes()
	invalid, err := s.erc7579.CallValidateUserOp(s.ctx, bind.NewCallOptions().WithFrom(s.account), NewValidateUserOpRequest(s.validator, &forged, [32]byte(opHash.Bytes())))
	s.Require().NoError(err)
	s.Require().Zero(invalid.Cmp(big.NewInt(ValidationFailed)))

	plainNonce, err := s.entryPoint.GetNonce(s.ctx, nil, erc4337.NewGetNonceRequest(s.ep, s.account, big.NewInt(0)))
	s.Require().NoError(err)
	unkeyed := op
	unkeyed.Nonce = plainNonce
	unkeyedSig, err := unkeyed.SignV08(s.ep, s.ChainID, nil, s.owner)
	s.Require().NoError(err)
	unkeyed.Signature = unkeyedSig.LegacyBytes()
	signed, err := s.entryPoint.HandleOps(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithChainID(s.ChainID).WithGasLimitBuffer(s.LimitBuffer)), erc4337.NewHandleOpsRequest(s.ep, []erc4337.UserOperation{unkeyed}, s.from))
	s.Require().ErrorIs(err, erc4337.ErrSignatureError, "a nonce key without a validator falls back to raw signatures, which AccountERC7579 refuses")
	s.Require().Nil(signed)

	s.T().Logf("ERC7579 Test09ValidatorChecksUserOperations Result")
	s.T().Logf("\tvalidateUserOp: owner -> %s, stranger -> %s; nonce key 0 -> %v", valid, invalid, err)
}

func (s *ERC7579Suite) Test10AccountRevertsMapToSentinels() {
	fromEP := bind.NewCallOptions().WithFrom(s.ep)
	single, err := EncodeSingleExecution(s.target, nil, nil)
	s.Require().NoError(err)

	unauthorized := s.erc7579.CallExecute(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.account, ModeSingle, single))
	s.Require().ErrorIs(unauthorized, ErrUnauthorized)
	static := s.erc7579.CallExecute(s.ctx, fromEP, NewExecuteRequest(s.account, NewMode(CallTypeStatic, ExecTypeDefault, [4]byte{}, [22]byte{}), single))
	s.Require().ErrorIs(static, ErrUnsupportedCallType)
	execType := s.erc7579.CallExecute(s.ctx, fromEP, NewExecuteRequest(s.account, NewMode(CallTypeSingle, 0x02, [4]byte{}, [22]byte{}), single))
	s.Require().ErrorIs(execType, ErrUnsupportedExecType)
	decoding := s.erc7579.CallExecute(s.ctx, fromEP, NewExecuteRequest(s.account, ModeBatch, []byte{0x01}))
	s.Require().ErrorIs(decoding, ErrDecoding)

	moduleType := s.erc7579.CallInstallModule(s.ctx, fromEP, NewModuleRequest(s.account, big.NewInt(5), s.validator, nil))
	s.Require().ErrorIs(moduleType, ErrUnsupportedModuleType)
	again := s.erc7579.CallInstallModule(s.ctx, fromEP, NewModuleRequest(s.account, big.NewInt(ModuleTypeValidator), s.validator, s.from.Bytes()))
	s.Require().ErrorIs(again, ErrAlreadyInstalledModule)
	moduleErr, ok := errors.AsType[*ModuleError](again)
	s.Require().True(ok)
	s.Require().True(moduleErr.Module.Equal(s.validator))
	mismatched := s.erc7579.CallInstallModule(s.ctx, fromEP, NewModuleRequest(s.account, big.NewInt(ModuleTypeValidator), s.executor, s.from.Bytes()))
	s.Require().ErrorIs(mismatched, ErrMismatchedModuleTypeID)
	notInstalled := s.erc7579.CallUninstallModule(s.ctx, fromEP, NewModuleRequest(s.account, big.NewInt(ModuleTypeExecutor), s.hook, nil))
	s.Require().ErrorIs(notInstalled, ErrUninstalledModule)
	shortFallback := s.erc7579.CallInstallModule(s.ctx, fromEP, NewModuleRequest(s.account, big.NewInt(ModuleTypeFallback), s.fallback, []byte{0x01, 0x02}))
	s.Require().ErrorIs(shortFallback, ErrCannotDecodeFallbackData)
	moduleRejects := s.erc7579.CallOnInstall(s.ctx, bind.NewCallOptions().WithFrom(s.account), NewModuleDataRequest(s.validator, s.from.Bytes()))
	s.Require().Error(moduleRejects, "the validator refuses a second install for the same account")

	s.T().Logf("ERC7579 Test10AccountRevertsMapToSentinels Result")
	s.T().Logf("\t%v", unauthorized)
	s.T().Logf("\t%v | %v | %v", static, execType, decoding)
	s.T().Logf("\t%v | %v | %v", moduleType, again, mismatched)
	s.T().Logf("\t%v | %v | %v", notInstalled, shortFallback, moduleRejects)
}

func (s *ERC7579Suite) Test11UninstallModulesInOneBatch() {
	whoCalled := abi.NewFunction("whoCalled", nil, abi.NewTypes(abi.Address, abi.Address))
	var executions []Execution
	for _, m := range []struct {
		typeID int64
		module *types.Address
		data   []byte
	}{
		{ModuleTypeExecutor, s.executor, nil},
		{ModuleTypeFallback, s.fallback, whoCalled.SelectorBytes()},
		{ModuleTypeHook, s.hook, nil},
	} {
		uninstall, err := EncodeUninstallModule(big.NewInt(m.typeID), m.module, m.data)
		s.Require().NoError(err)
		executions = append(executions, *NewExecution(s.account, nil, uninstall))
	}
	batch, err := EncodeBatchExecution(executions)
	s.Require().NoError(err)
	callData, err := EncodeExecute(ModeBatch, batch)
	s.Require().NoError(err)

	nonce, err := s.entryPoint.GetNonce(s.ctx, nil, erc4337.NewGetNonceRequest(s.ep, s.account, s.nonceKey))
	s.Require().NoError(err)
	op := erc4337.UserOperation{Sender: s.account, Nonce: nonce, CallData: callData, CallGasLimit: s.CallGas, VerificationGasLimit: s.VerificationGas, PreVerificationGas: s.PreVerificationGas, MaxFeePerGas: s.maxFee, MaxPriorityFeePerGas: s.priority}
	sig, err := op.SignV08(s.ep, s.ChainID, nil, s.owner)
	s.Require().NoError(err)
	op.Signature = sig.LegacyBytes()
	signed, err := s.entryPoint.HandleOps(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithChainID(s.ChainID).WithGasLimitBuffer(s.LimitBuffer)), erc4337.NewHandleOpsRequest(s.ep, []erc4337.UserOperation{op}, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "handleOps reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	events, err := erc4337.ExtractUserOperationEvents(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Success)

	uninstalled, err := ExtractModulesUninstalled(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(uninstalled, 3)
	s.Require().True(uninstalled[0].Module.Equal(s.executor))
	s.Require().True(uninstalled[1].Module.Equal(s.fallback))
	s.Require().True(uninstalled[2].Module.Equal(s.hook))
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	for _, m := range []struct {
		typeID int64
		module *types.Address
		data   []byte
	}{
		{ModuleTypeExecutor, s.executor, nil},
		{ModuleTypeFallback, s.fallback, whoCalled.SelectorBytes()},
		{ModuleTypeHook, s.hook, nil},
	} {
		ok, err := s.erc7579.IsModuleInstalled(s.ctx, at, NewModuleRequest(s.account, big.NewInt(m.typeID), m.module, m.data))
		s.Require().NoError(err)
		s.Require().False(ok, "module type %d", m.typeID)
	}
	ok, err := s.erc7579.IsModuleInstalled(s.ctx, at, NewModuleRequest(s.account, big.NewInt(ModuleTypeValidator), s.validator, nil))
	s.Require().NoError(err)
	s.Require().True(ok)

	s.T().Logf("ERC7579 Test11UninstallModulesInOneBatch Result")
	s.T().Logf("\tuninstalled executor, whoCalled fallback and hook in one self-call batch; validator stays")
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}
