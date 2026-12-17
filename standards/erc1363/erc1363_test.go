package erc1363

import (
	"context"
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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC1363Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	NicksFactoryHex     string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	Salt                string
	TokenByteCode       string
	TokenConstructor    *abi.Function
	ReceiverByteCode    string
	SpenderByteCode     string
	MintValue           *big.Int
	Value               *big.Int
	Data                []byte

	ctx    context.Context
	cancel context.CancelFunc

	client   rpc.Client
	key      *types.PrivateKey
	from     *types.Address
	operator *types.Address
	eoa      *types.Address
	token    *types.Address
	receiver *types.Address
	spender  *types.Address
	erc1363  *ERC1363
	totalFee *big.Int
}

func TestERC1363Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &ERC1363Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		Salt:                "go-evmkit-erc1363",
		TokenByteCode:       testenv.ERC1363TokenMockByteCodeHex,
		TokenConstructor:    abi.NewFunction("constructor", abi.NewTypes(abi.String, abi.String), nil),
		ReceiverByteCode:    testenv.ERC1363ReceiverMockByteCodeHex,
		SpenderByteCode:     testenv.ERC1363SpenderMockByteCodeHex,
		MintValue:           new(big.Int).Exp(big.NewInt(10), big.NewInt(21), nil),
		Value:               new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil),
		Data:                []byte("go-evmkit erc1363 payload"),
	})
}

func (s *ERC1363Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc1363 = New(s.client)
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	operatorKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.operator = core.PubkeyToAddress(operatorKey.PublicKey())
	eoaKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.eoa = core.PubkeyToAddress(eoaKey.PublicKey())
	factory, err := types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	runtime := fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())

	for _, contract := range []struct {
		name     string
		byteCode string
		inputs   []abi.Type
		args     []any
		target   **types.Address
	}{
		{"ERC1363TokenMock", s.TokenByteCode, s.TokenConstructor.Inputs, []any{"evmkit 1363", "EV1363"}, &s.token},
		{"ERC1363ReceiverMock", s.ReceiverByteCode, nil, nil, &s.receiver},
		{"ERC1363SpenderMock", s.SpenderByteCode, nil, nil, &s.spender},
	} {
		code, err := encoding.Hex.Decode(contract.byteCode)
		s.Require().NoError(err)
		deployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(code, contract.inputs, contract.args), [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-%s", runtime, contract.name)).Bytes()))
		signed, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, deployment))
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "%s deploy reverted", contract.name)
		s.Require().NotNil(receipt.EffectiveGasPrice)
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
		*contract.target, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, deployment))
		s.Require().NoError(err)
		deployed := *contract.target
		s.Require().Eventually(func() bool {
			var codeHex string
			if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", deployed.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
				return false
			}
			return codeHex != "0x"
		}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed %s %s", contract.name, deployed)
		s.T().Logf("SetupSuite: deployed %s %s (tx %s, block %d, gas %d)", contract.name, deployed, hash, receipt.BlockNumber, receipt.GasUsed)
	}

	mintData, err := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil).EncodeCall(s.from, s.MintValue)
	s.Require().NoError(err)
	mintCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), mintData).WithGasLimitBuffer(s.LimitBuffer)
	mintHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), mintCfg, s.key)
	s.Require().NoError(err)
	mintReceipt, err := tx.WaitForReceipt(s.ctx, s.client, mintHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(mintReceipt.Status, "mint reverted")
	s.Require().NotNil(mintReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(mintReceipt.EffectiveGasPrice, new(big.Int).SetUint64(mintReceipt.GasUsed)))
	s.T().Logf("SetupSuite: minted %s to actor %s (tx %s); operator %s and EOA %s are fresh keys used only in eth_call", s.MintValue, s.from, mintHash, s.operator, s.eoa)
}

func (s *ERC1363Suite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()

	burnFn := abi.NewFunction("burn", abi.NewTypes(abi.Address, abi.Uint256), nil)
	for _, holder := range []*types.Address{s.from, s.receiver, s.spender} {
		if s.token == nil || holder == nil {
			continue
		}
		balance, err := s.erc1363.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.token, holder))
		if !s.Assert().NoError(err) || balance.Sign() == 0 {
			continue
		}
		burnData, err := burnFn.EncodeCall(holder, balance)
		if !s.Assert().NoError(err) {
			continue
		}
		burnCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), burnData).WithGasLimitBuffer(s.LimitBuffer)
		burnHash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), burnCfg, s.key)
		if !s.Assert().NoError(err) {
			continue
		}
		burnReceipt, err := tx.WaitForReceipt(ctx, s.client, burnHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		if !s.Assert().NoError(err) {
			continue
		}
		if burnReceipt.EffectiveGasPrice != nil {
			s.totalFee.Add(s.totalFee, new(big.Int).Mul(burnReceipt.EffectiveGasPrice, new(big.Int).SetUint64(burnReceipt.GasUsed)))
		}
		if !s.Assert().True(burnReceipt.Status, "burn of token held by %s reverted (tx %s)", holder, burnHash) {
			continue
		}
		s.T().Logf("TearDownSuite: burned %s held by %s (tx %s)", balance, holder, burnHash)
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
		s.T().Logf("ERC1363Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC1363Suite) Test01ReportsERC1363ThroughERC165() {
	payable, err := s.erc1363.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.token, InterfaceID))
	s.Require().NoError(err)
	s.Require().True(payable)
	base, err := s.erc1363.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.token, [4]byte{0x01, 0xff, 0xc9, 0xa7}))
	s.Require().NoError(err)
	s.Require().True(base)
	receiverID, err := s.erc1363.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.token, ReceiverInterfaceID))
	s.Require().NoError(err)
	s.Require().False(receiverID, "the token is not itself a receiver")
	invalid, err := s.erc1363.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.token, [4]byte{0xff, 0xff, 0xff, 0xff}))
	s.Require().NoError(err)
	s.Require().False(invalid)

	s.T().Logf("ERC1363 Test01ReportsERC1363ThroughERC165 Result")
	s.T().Logf("\ttoken %s: 0xb0202a11 %t, erc165 %t, receiver id %t, 0xffffffff %t", s.token, payable, base, receiverID, invalid)
}

func (s *ERC1363Suite) Test02TransferAndCallInvokesTheReceiver() {
	simulated, err := s.erc1363.CallTransferAndCall(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewTransferAndCallRequest(s.token, s.receiver, s.Value))
	s.Require().NoError(err)
	s.Require().True(simulated)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc1363.TransferAndCall(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewTransferAndCallRequest(s.token, s.receiver, s.Value))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "transferAndCall reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.Equal(s.from))
	s.Require().True(transfers[0].To.Equal(s.receiver))
	s.Require().Zero(s.Value.Cmp(transfers[0].Value))

	receivedEvent := abi.NewEvent("Received", []abi.EventParam{{Type: abi.Address}, {Type: abi.Address}, {Type: abi.Uint256}, {Type: abi.Bytes}}, false)
	var received []any
	for _, log := range receipt.Logs {
		if !log.Address.Equal(s.receiver) {
			continue
		}
		topics, err := abi.TopicsFromHashes(log.Topics)
		s.Require().NoError(err)
		received, err = receivedEvent.Decode(topics, log.Data)
		s.Require().NoError(err)
	}
	s.Require().Len(received, 4, "the receiver's onTransferReceived ran in the same transaction")
	s.Require().True(received[0].(*types.Address).Equal(s.from), "operator is the caller")
	s.Require().True(received[1].(*types.Address).Equal(s.from), "from is the holder")
	s.Require().Zero(s.Value.Cmp(received[2].(*big.Int)))
	s.Require().Empty(received[3].([]byte), "the data-less overload passes empty data")

	balance, err := s.erc1363.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewBalanceOfRequest(s.token, s.receiver))
	s.Require().NoError(err)
	s.Require().Zero(s.Value.Cmp(balance))

	s.T().Logf("ERC1363 Test02TransferAndCallInvokesTheReceiver Result")
	s.T().Logf("\tReceived(operator %s, from %s, value %s, data %x); receiver balance %s", received[0], received[1], received[2], received[3], balance)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC1363Suite) Test03TransferAndCallWithDataForwardsTheData() {
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc1363.TransferAndCallWithData(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewTransferAndCallWithDataRequest(s.token, s.receiver, s.Value, s.Data))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "transferAndCall with data reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	receivedEvent := abi.NewEvent("Received", []abi.EventParam{{Type: abi.Address}, {Type: abi.Address}, {Type: abi.Uint256}, {Type: abi.Bytes}}, false)
	var received []any
	for _, log := range receipt.Logs {
		if !log.Address.Equal(s.receiver) {
			continue
		}
		topics, err := abi.TopicsFromHashes(log.Topics)
		s.Require().NoError(err)
		received, err = receivedEvent.Decode(topics, log.Data)
		s.Require().NoError(err)
	}
	s.Require().Len(received, 4)
	s.Require().Equal(s.Data, received[3].([]byte))

	balance, err := s.erc1363.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewBalanceOfRequest(s.token, s.receiver))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Mul(s.Value, big.NewInt(2)).Cmp(balance))

	s.T().Logf("ERC1363 Test03TransferAndCallWithDataForwardsTheData Result")
	s.T().Logf("\tReceived data %q; receiver balance %s", received[3], balance)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC1363Suite) Test04ApproveAndCallInvokesTheSpender() {
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc1363.ApproveAndCall(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewApproveAndCallRequest(s.token, s.spender, s.Value))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approveAndCall reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	approvals, err := erc20.ExtractApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(approvals, 1)
	s.Require().True(approvals[0].Owner.Equal(s.from))
	s.Require().True(approvals[0].Spender.Equal(s.spender))
	s.Require().Zero(s.Value.Cmp(approvals[0].Value))

	approvedEvent := abi.NewEvent("Approved", []abi.EventParam{{Type: abi.Address}, {Type: abi.Uint256}, {Type: abi.Bytes}}, false)
	var approved []any
	for _, log := range receipt.Logs {
		if !log.Address.Equal(s.spender) {
			continue
		}
		topics, err := abi.TopicsFromHashes(log.Topics)
		s.Require().NoError(err)
		approved, err = approvedEvent.Decode(topics, log.Data)
		s.Require().NoError(err)
	}
	s.Require().Len(approved, 3, "the spender's onApprovalReceived ran in the same transaction")
	s.Require().True(approved[0].(*types.Address).Equal(s.from))
	s.Require().Zero(s.Value.Cmp(approved[1].(*big.Int)))
	s.Require().Empty(approved[2].([]byte))

	allowance, err := s.erc1363.Allowance(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewAllowanceRequest(s.token, s.from, s.spender))
	s.Require().NoError(err)
	s.Require().Zero(s.Value.Cmp(allowance))

	s.T().Logf("ERC1363 Test04ApproveAndCallInvokesTheSpender Result")
	s.T().Logf("\tApproved(owner %s, value %s, data %x); allowance %s", approved[0], approved[1], approved[2], allowance)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC1363Suite) Test05ApproveAndCallWithDataOverwritesTheAllowance() {
	doubled := new(big.Int).Mul(s.Value, big.NewInt(2))
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc1363.ApproveAndCallWithData(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewApproveAndCallWithDataRequest(s.token, s.spender, doubled, s.Data))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approveAndCall with data reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	approvedEvent := abi.NewEvent("Approved", []abi.EventParam{{Type: abi.Address}, {Type: abi.Uint256}, {Type: abi.Bytes}}, false)
	var approved []any
	for _, log := range receipt.Logs {
		if !log.Address.Equal(s.spender) {
			continue
		}
		topics, err := abi.TopicsFromHashes(log.Topics)
		s.Require().NoError(err)
		approved, err = approvedEvent.Decode(topics, log.Data)
		s.Require().NoError(err)
	}
	s.Require().Len(approved, 3)
	s.Require().Equal(s.Data, approved[2].([]byte))

	allowance, err := s.erc1363.Allowance(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewAllowanceRequest(s.token, s.from, s.spender))
	s.Require().NoError(err)
	s.Require().Zero(doubled.Cmp(allowance), "approve overwrites rather than adds")

	s.T().Logf("ERC1363 Test05ApproveAndCallWithDataOverwritesTheAllowance Result")
	s.T().Logf("\tApproved data %q; allowance %s", approved[2], allowance)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC1363Suite) Test06TransferFromAndCallSpendsTheAllowance() {
	approveTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.erc1363.Approve(s.ctx, bind.NewTransactOptions(s.key, approveTmpl), erc20.NewApproveRequest(s.token, s.from, s.Value))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve reverted")
	s.Require().NotNil(approveReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(approveReceipt.EffectiveGasPrice, new(big.Int).SetUint64(approveReceipt.GasUsed)))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc1363.TransferFromAndCallWithData(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewTransferFromAndCallWithDataRequest(s.token, s.from, s.receiver, s.Value, s.Data))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "transferFromAndCall reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	receivedEvent := abi.NewEvent("Received", []abi.EventParam{{Type: abi.Address}, {Type: abi.Address}, {Type: abi.Uint256}, {Type: abi.Bytes}}, false)
	var received []any
	for _, log := range receipt.Logs {
		if !log.Address.Equal(s.receiver) {
			continue
		}
		topics, err := abi.TopicsFromHashes(log.Topics)
		s.Require().NoError(err)
		received, err = receivedEvent.Decode(topics, log.Data)
		s.Require().NoError(err)
	}
	s.Require().Len(received, 4)
	s.Require().True(received[0].(*types.Address).Equal(s.from))
	s.Require().True(received[1].(*types.Address).Equal(s.from))
	s.Require().Equal(s.Data, received[3].([]byte))

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	allowance, err := s.erc1363.Allowance(s.ctx, atReceipt, erc20.NewAllowanceRequest(s.token, s.from, s.from))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign(), "transferFrom spent the allowance")
	balance, err := s.erc1363.BalanceOf(s.ctx, atReceipt, erc20.NewBalanceOfRequest(s.token, s.receiver))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Mul(s.Value, big.NewInt(3)).Cmp(balance))

	s.T().Logf("ERC1363 Test06TransferFromAndCallSpendsTheAllowance Result")
	s.T().Logf("\tReceived(operator %s, from %s, value %s, data %q); allowance left %s, receiver balance %s", received[0], received[1], received[2], received[3], allowance, balance)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC1363Suite) Test07ThirdPartyOperatorNeedsAnAllowance() {
	asOperator := bind.NewCallOptions().WithFrom(s.operator)
	ok, err := s.erc1363.CallTransferFromAndCall(s.ctx, asOperator, NewTransferFromAndCallRequest(s.token, s.from, s.receiver, s.Value))
	s.Require().ErrorIs(err, erc20.ErrInsufficientAllowance)
	s.Require().False(ok)
	noAllowanceErr := err

	ownerWord := make([]byte, 32)
	copy(ownerWord[12:], s.from.Bytes())
	spenderWord := make([]byte, 32)
	copy(spenderWord[12:], s.operator.Bytes())
	allowancesSlot := make([]byte, 32)
	allowancesSlot[31] = 1
	inner := core.Keccak256(append(append([]byte{}, ownerWord...), allowancesSlot...)).Bytes()
	slot := [32]byte(core.Keccak256(append(append([]byte{}, spenderWord...), inner...)).Bytes())
	var value [32]byte
	s.Value.FillBytes(value[:])
	withAllowance := bind.NewCallOptions().WithFrom(s.operator).WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.token, slot, value))

	allowance, err := s.erc1363.Allowance(s.ctx, withAllowance, erc20.NewAllowanceRequest(s.token, s.from, s.operator))
	s.Require().NoError(err)
	s.Require().Zero(s.Value.Cmp(allowance), "the override lands on OpenZeppelin ERC20's _allowances slot")
	ok, err = s.erc1363.CallTransferFromAndCallWithData(s.ctx, withAllowance, NewTransferFromAndCallWithDataRequest(s.token, s.from, s.receiver, s.Value, s.Data))
	s.Require().NoError(err)
	s.Require().True(ok)

	s.T().Logf("ERC1363 Test07ThirdPartyOperatorNeedsAnAllowance Result")
	s.T().Logf("\twithout allowance: %v", noAllowanceErr)
	s.T().Logf("\twith overridden allowance %s for operator %s: %t", allowance, s.operator, ok)
}

func (s *ERC1363Suite) Test08ReceiverReturningTheWrongValueReverts() {
	var slot0 [32]byte
	copy(slot0[28:], []byte{0xde, 0xad, 0xbe, 0xef})
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.receiver, [32]byte{}, slot0))

	ok, err := s.erc1363.CallTransferAndCall(s.ctx, opts, NewTransferAndCallRequest(s.token, s.receiver, s.Value))
	s.Require().ErrorIs(err, ErrInvalidReceiver, "anything but the magic value MUST revert")
	s.Require().False(ok)

	s.T().Logf("ERC1363 Test08ReceiverReturningTheWrongValueReverts Result")
	s.T().Logf("\t%v", err)
}

func (s *ERC1363Suite) Test09ReceiverRevertingWithoutDataReverts() {
	var slot0 [32]byte
	slot0[27] = 1
	copy(slot0[28:], ReceiverInterfaceID[:])
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.receiver, [32]byte{}, slot0))

	ok, err := s.erc1363.CallTransferAndCallWithData(s.ctx, opts, NewTransferAndCallWithDataRequest(s.token, s.receiver, s.Value, s.Data))
	s.Require().ErrorIs(err, ErrInvalidReceiver, "an empty revert is reported as the receiver's fault")
	s.Require().False(ok)

	s.T().Logf("ERC1363 Test09ReceiverRevertingWithoutDataReverts Result")
	s.T().Logf("\t%v", err)
}

func (s *ERC1363Suite) Test10ReceiverRevertReasonBubblesUp() {
	var slot0 [32]byte
	slot0[27] = 2
	copy(slot0[28:], ReceiverInterfaceID[:])
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.receiver, [32]byte{}, slot0))

	ok, err := s.erc1363.CallTransferAndCall(s.ctx, opts, NewTransferAndCallRequest(s.token, s.receiver, s.Value))
	s.Require().ErrorIs(err, ErrUnknown, "the receiver's own reason is passed through, not mapped")
	s.Require().NotErrorIs(err, ErrInvalidReceiver)
	s.Require().False(ok)
	var rpcErr *rpc.ResponseError
	s.Require().ErrorAs(err, &rpcErr)
	s.Require().Contains(string(rpcErr.Data), "08c379a0")

	s.T().Logf("ERC1363 Test10ReceiverRevertReasonBubblesUp Result")
	s.T().Logf("\t%v", err)
}

func (s *ERC1363Suite) Test11ReceiverCustomErrorBubblesUp() {
	var slot0 [32]byte
	slot0[27] = 3
	copy(slot0[28:], ReceiverInterfaceID[:])
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.receiver, [32]byte{}, slot0))

	ok, err := s.erc1363.CallTransferAndCall(s.ctx, opts, NewTransferAndCallRequest(s.token, s.receiver, s.Value))
	s.Require().ErrorIs(err, ErrUnknown)
	s.Require().False(ok)
	var rpcErr *rpc.ResponseError
	s.Require().ErrorAs(err, &rpcErr)
	s.Require().Contains(string(rpcErr.Data), "66435bc088a7ca5c", "CustomError(bytes4) from the receiver, carrying its retval")

	s.T().Logf("ERC1363 Test11ReceiverCustomErrorBubblesUp Result")
	s.T().Logf("\t%v", err)
}

func (s *ERC1363Suite) Test12ReceiverPanicBubblesUp() {
	var slot0 [32]byte
	slot0[27] = 4
	copy(slot0[28:], ReceiverInterfaceID[:])
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.receiver, [32]byte{}, slot0))

	ok, err := s.erc1363.CallTransferAndCall(s.ctx, opts, NewTransferAndCallRequest(s.token, s.receiver, s.Value))
	s.Require().ErrorIs(err, ErrUnknown)
	s.Require().False(ok)
	var rpcErr *rpc.ResponseError
	s.Require().ErrorAs(err, &rpcErr)
	s.Require().Contains(string(rpcErr.Data), "4e487b71", "Panic(0x12) from the receiver's division by zero")

	s.T().Logf("ERC1363 Test12ReceiverPanicBubblesUp Result")
	s.T().Logf("\t%v", err)
}

func (s *ERC1363Suite) Test13SpenderRejectionsRevert() {
	var wrongMagic [32]byte
	copy(wrongMagic[28:], ReceiverInterfaceID[:])
	wrongOpts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.spender, [32]byte{}, wrongMagic))
	ok, err := s.erc1363.CallApproveAndCall(s.ctx, wrongOpts, NewApproveAndCallRequest(s.token, s.spender, s.Value))
	s.Require().ErrorIs(err, ErrInvalidSpender, "the receiver's magic value is not the spender's")
	s.Require().False(ok)

	var emptyRevert [32]byte
	emptyRevert[27] = 1
	copy(emptyRevert[28:], SpenderInterfaceID[:])
	emptyOpts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.spender, [32]byte{}, emptyRevert))
	ok, err = s.erc1363.CallApproveAndCallWithData(s.ctx, emptyOpts, NewApproveAndCallWithDataRequest(s.token, s.spender, s.Value, s.Data))
	s.Require().ErrorIs(err, ErrInvalidSpender)
	s.Require().False(ok)

	var customError [32]byte
	customError[27] = 3
	copy(customError[28:], SpenderInterfaceID[:])
	customOpts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.spender, [32]byte{}, customError))
	ok, err = s.erc1363.CallApproveAndCall(s.ctx, customOpts, NewApproveAndCallRequest(s.token, s.spender, s.Value))
	s.Require().ErrorIs(err, ErrUnknown)
	s.Require().False(ok)

	s.T().Logf("ERC1363 Test13SpenderRejectionsRevert Result")
	s.T().Logf("\tcustom error: %v", err)
}

func (s *ERC1363Suite) Test14AccountsWithoutTheCallbackAreRejected() {
	toEOA, err := s.erc1363.CallTransferAndCall(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewTransferAndCallRequest(s.token, s.eoa, s.Value))
	s.Require().ErrorIs(err, ErrInvalidReceiver, "an account without code cannot receive")
	s.Require().False(toEOA)
	eoaErr := err

	approveEOA, err := s.erc1363.CallApproveAndCall(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewApproveAndCallRequest(s.token, s.eoa, s.Value))
	s.Require().ErrorIs(err, ErrInvalidSpender)
	s.Require().False(approveEOA)

	toToken, err := s.erc1363.CallTransferAndCall(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewTransferAndCallRequest(s.token, s.token, s.Value))
	s.Require().ErrorIs(err, ErrInvalidReceiver, "a contract without onTransferReceived reverts empty")
	s.Require().False(toToken)
	tokenErr := err

	plain, err := s.erc1363.CallTransfer(s.ctx, bind.NewCallOptions().WithFrom(s.from), erc20.NewTransferRequest(s.token, s.eoa, s.Value))
	s.Require().NoError(err)
	s.Require().True(plain, "plain ERC-20 transfer to the same EOA still works")

	s.T().Logf("ERC1363 Test14AccountsWithoutTheCallbackAreRejected Result")
	s.T().Logf("\tEOA %s: %v", s.eoa, eoaErr)
	s.T().Logf("\ttoken as receiver: %v", tokenErr)
}

func (s *ERC1363Suite) Test15InsufficientBalanceRevertsBeforeTheCallback() {
	balance, err := s.erc1363.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token, s.from))
	s.Require().NoError(err)
	ok, err := s.erc1363.CallTransferAndCall(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewTransferAndCallRequest(s.token, s.receiver, new(big.Int).Add(balance, big.NewInt(1))))
	s.Require().ErrorIs(err, erc20.ErrInsufficientBalance)
	s.Require().False(ok)

	s.T().Logf("ERC1363 Test15InsufficientBalanceRevertsBeforeTheCallback Result")
	s.T().Logf("\tbalance %s: %v", balance, err)
}

func (s *ERC1363Suite) Test16RejectedTransferIsCaughtBeforeSending() {
	setUpFn := abi.NewFunction("setUp", abi.NewTypes(abi.Bytes4, abi.Uint8), nil)
	rejectData, err := setUpFn.EncodeCall([]byte{0xde, 0xad, 0xbe, 0xef}, uint8(0))
	s.Require().NoError(err)
	rejectCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.receiver, big.NewInt(0), rejectData).WithGasLimitBuffer(s.LimitBuffer)
	rejectHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), rejectCfg, s.key)
	s.Require().NoError(err)
	rejectReceipt, err := tx.WaitForReceipt(s.ctx, s.client, rejectHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(rejectReceipt.Status, "setUp reverted")
	s.Require().NotNil(rejectReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(rejectReceipt.EffectiveGasPrice, new(big.Int).SetUint64(rejectReceipt.GasUsed)))

	before, err := s.erc1363.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token, s.receiver))
	s.Require().NoError(err)
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc1363.TransferAndCall(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewTransferAndCallRequest(s.token, s.receiver, s.Value))
	s.Require().ErrorIs(err, ErrInvalidReceiver, "gas estimation surfaces the mapped revert")
	s.Require().Nil(signed)
	rejectErr := err
	after, err := s.erc1363.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token, s.receiver))
	s.Require().NoError(err)
	s.Require().Zero(before.Cmp(after))

	restoreData, err := setUpFn.EncodeCall(ReceiverInterfaceID[:], uint8(0))
	s.Require().NoError(err)
	restoreCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.receiver, big.NewInt(0), restoreData).WithGasLimitBuffer(s.LimitBuffer)
	restoreHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), restoreCfg, s.key)
	s.Require().NoError(err)
	restoreReceipt, err := tx.WaitForReceipt(s.ctx, s.client, restoreHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(restoreReceipt.Status, "setUp restore reverted")
	s.Require().NotNil(restoreReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(restoreReceipt.EffectiveGasPrice, new(big.Int).SetUint64(restoreReceipt.GasUsed)))
	restored, err := s.erc1363.CallTransferAndCall(s.ctx, bind.NewCallOptions().WithFrom(s.from).WithBlock(encoding.Hex.EncodeUint64(restoreReceipt.BlockNumber)), NewTransferAndCallRequest(s.token, s.receiver, s.Value))
	s.Require().NoError(err)
	s.Require().True(restored)

	s.T().Logf("ERC1363 Test16RejectedTransferIsCaughtBeforeSending Result")
	s.T().Logf("\treceiver set to return 0xdeadbeef (tx %s): %v; receiver balance %s unchanged", rejectHash, rejectErr, after)
	s.T().Logf("\trestored (tx %s): transferAndCall simulates %t", restoreHash, restored)
}
