package erc7674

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC7674Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	NicksFactoryHex     string
	TokenByteCode       string
	ProbeByteCode       string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration

	ctx    context.Context
	cancel context.CancelFunc

	client   rpc.Client
	erc7674  *ERC7674
	key      *types.PrivateKey
	from     *types.Address
	token    *types.Address
	probe    *types.Address
	totalFee *big.Int
}

func TestERC7674Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory on this network")
	}

	suite.Run(t, &ERC7674Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		TokenByteCode:       testenv.ERC7674TokenMockByteCodeHex,
		ProbeByteCode:       testenv.ERC7674ProbeMockByteCodeHex,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
	})
}

func (s *ERC7674Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc7674 = New(s.client)
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	salt := [32]byte(core.Keccak256(fmt.Appendf(nil, "evmkit-7674-%d", time.Now().UnixNano())).Bytes())
	deployer := deploy.NewNicksDeployer(s.client)

	tokenCode, err := encoding.Hex.Decode(s.TokenByteCode)
	s.Require().NoError(err)
	tokenReq := deploy.NewCreate2Request(types.MustNewAddressFromHex(s.NicksFactoryHex), deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(tokenCode, abi.NewTypes(abi.String, abi.String), []any{"Temporary", "TMP"}), salt))
	signed, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), tokenReq)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "token deploy reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.token, err = deployer.DeployAddress(tokenReq)
	s.Require().NoError(err)

	probeCode, err := encoding.Hex.Decode(s.ProbeByteCode)
	s.Require().NoError(err)
	probeReq := deploy.NewCreate2Request(types.MustNewAddressFromHex(s.NicksFactoryHex), deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(probeCode, nil, nil), salt))
	signed, err = deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), probeReq)
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "probe deploy reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.probe, err = deployer.DeployAddress(probeReq)
	s.Require().NoError(err)

	mint, err := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil).EncodeCall(s.probe, big.NewInt(1_000_000))
	s.Require().NoError(err)
	signed, err = bind.Transact(s.ctx, s.client, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), s.token, mint)
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "mint reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	s.T().Logf("SetupSuite: token %s, probe %s holding 1000000, sender %s", s.token, s.probe, s.from)
}

func (s *ERC7674Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC7674Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC7674Suite) Test01TemporaryApproveFromAnEOAIsGoneAfterTheTransaction() {
	spender, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	to := core.PubkeyToAddress(spender.PublicKey())
	req := NewTemporaryApproveRequest(s.token, to, big.NewInt(500))

	ok, err := s.erc7674.CallTemporaryApprove(s.ctx, bind.NewCallOptions().WithFrom(s.from), req)
	s.Require().NoError(err)
	s.Require().True(ok)
	_, err = s.erc7674.CallTemporaryApprove(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewTemporaryApproveRequest(s.token, new(types.Address), big.NewInt(500)))
	s.Require().ErrorIs(err, erc20.ErrInvalidSpender)

	signed, err := s.erc7674.TemporaryApprove(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "temporaryApprove reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractTransientApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(events)
	approvals, err := erc20.ExtractApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(approvals)
	allowance, err := s.erc7674.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.token, s.from, to))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign())

	s.T().Logf("ERC7674 Test01TemporaryApproveFromAnEOAIsGoneAfterTheTransaction Result")
	s.T().Logf("\t%s temporarily approved %s for 500 (gas %d, no Approval or TransientApproval log); allowance afterwards is %s; a zero spender maps to erc20.ErrInvalidSpender", s.from, to, receipt.GasUsed, allowance)
	s.T().Logf("\tTx: %s (block %d)", hash, receipt.BlockNumber)
}

func (s *ERC7674Suite) Test02SpendInTheSameTransaction() {
	payee, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	to := core.PubkeyToAddress(payee.PublicKey())
	run, err := abi.NewFunction("run", abi.NewTypes(abi.Address, abi.Address, abi.Uint256, abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256)).EncodeCall(s.token, to, big.NewInt(100), big.NewInt(60))
	s.Require().NoError(err)
	signed, err := bind.Transact(s.ctx, s.client, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), s.probe, run)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "probe run reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	probed := abi.NewEvent("Probed", []abi.EventParam{{Type: abi.Uint256}, {Type: abi.Uint256}}, false)
	topic, ok := probed.Topic0()
	s.Require().True(ok)
	s.Require().Len(receipt.Logs, 2)
	s.Require().True(receipt.Logs[1].Address.Equal(s.probe))
	s.Require().Equal(topic[:], receipt.Logs[1].Topics[0].Bytes())
	topics, err := abi.TopicsFromHashes(receipt.Logs[1].Topics)
	s.Require().NoError(err)
	vals, err := probed.Decode(topics, receipt.Logs[1].Data)
	s.Require().NoError(err)
	s.Require().Zero(vals[0].(*big.Int).Cmp(big.NewInt(100)))
	s.Require().Zero(vals[1].(*big.Int).Cmp(big.NewInt(40)))

	left, err := s.erc7674.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.token, s.probe, s.probe))
	s.Require().NoError(err)
	s.Require().Zero(left.Sign())
	balance, err := s.erc7674.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token, to))
	s.Require().NoError(err)
	s.Require().Zero(balance.Cmp(big.NewInt(60)))

	s.T().Logf("ERC7674 Test02SpendInTheSameTransaction Result")
	s.T().Logf("\tinside one tx allowance went %s -> %s after spending 60; after the tx it is %s and %s holds %s", vals[0], vals[1], left, to, balance)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC7674Suite) Test03TemporaryAllowanceIsSpentFirst() {
	approve, err := abi.NewFunction("approve", abi.NewTypes(abi.Address, abi.Uint256), nil).EncodeCall(s.token, big.NewInt(50))
	s.Require().NoError(err)
	approveTx, err := bind.Transact(s.ctx, s.client, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), s.probe, approve)
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "probe approve reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(approveReceipt.EffectiveGasPrice, new(big.Int).SetUint64(approveReceipt.GasUsed)))
	payee, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	run, err := abi.NewFunction("run", abi.NewTypes(abi.Address, abi.Address, abi.Uint256, abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256)).EncodeCall(s.token, core.PubkeyToAddress(payee.PublicKey()), big.NewInt(100), big.NewInt(120))
	s.Require().NoError(err)
	signed, err := bind.Transact(s.ctx, s.client, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), s.probe, run)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "probe run reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	probed := abi.NewEvent("Probed", []abi.EventParam{{Type: abi.Uint256}, {Type: abi.Uint256}}, false)
	topic, ok := probed.Topic0()
	s.Require().True(ok)
	s.Require().Len(receipt.Logs, 2)
	s.Require().True(receipt.Logs[1].Address.Equal(s.probe))
	s.Require().Equal(topic[:], receipt.Logs[1].Topics[0].Bytes())
	topics, err := abi.TopicsFromHashes(receipt.Logs[1].Topics)
	s.Require().NoError(err)
	vals, err := probed.Decode(topics, receipt.Logs[1].Data)
	s.Require().NoError(err)
	s.Require().Zero(vals[0].(*big.Int).Cmp(big.NewInt(150)))
	s.Require().Zero(vals[1].(*big.Int).Cmp(big.NewInt(30)))

	left, err := s.erc7674.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.token, s.probe, s.probe))
	s.Require().NoError(err)
	s.Require().Zero(left.Cmp(big.NewInt(30)))

	s.T().Logf("ERC7674 Test03TemporaryAllowanceIsSpentFirst Result")
	s.T().Logf("\tpersistent 50 + temporary 100 read as %s; spending 120 used the temporary 100 first and 20 of the persistent, leaving %s after the tx", vals[0], left)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC7674Suite) Test04AllowanceSaturatesAtMax() {
	limit := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	approve, err := abi.NewFunction("approve", abi.NewTypes(abi.Address, abi.Uint256), nil).EncodeCall(s.token, limit)
	s.Require().NoError(err)
	approveTx, err := bind.Transact(s.ctx, s.client, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), s.probe, approve)
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "probe approve reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(approveReceipt.EffectiveGasPrice, new(big.Int).SetUint64(approveReceipt.GasUsed)))
	payee, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	run, err := abi.NewFunction("run", abi.NewTypes(abi.Address, abi.Address, abi.Uint256, abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256)).EncodeCall(s.token, core.PubkeyToAddress(payee.PublicKey()), big.NewInt(1), big.NewInt(1))
	s.Require().NoError(err)
	signed, err := bind.Transact(s.ctx, s.client, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), s.probe, run)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "probe run reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	probed := abi.NewEvent("Probed", []abi.EventParam{{Type: abi.Uint256}, {Type: abi.Uint256}}, false)
	topic, ok := probed.Topic0()
	s.Require().True(ok)
	s.Require().Len(receipt.Logs, 2)
	s.Require().True(receipt.Logs[1].Address.Equal(s.probe))
	s.Require().Equal(topic[:], receipt.Logs[1].Topics[0].Bytes())
	topics, err := abi.TopicsFromHashes(receipt.Logs[1].Topics)
	s.Require().NoError(err)
	vals, err := probed.Decode(topics, receipt.Logs[1].Data)
	s.Require().NoError(err)
	s.Require().Zero(vals[0].(*big.Int).Cmp(limit))
	s.Require().Zero(vals[1].(*big.Int).Cmp(limit))

	s.T().Logf("ERC7674 Test04AllowanceSaturatesAtMax Result")
	s.T().Logf("\tpersistent max + temporary 1 reads as type(uint256).max instead of overflowing")
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC7674Suite) Test05SpendingPastBothAllowancesReverts() {
	approve, err := abi.NewFunction("approve", abi.NewTypes(abi.Address, abi.Uint256), nil).EncodeCall(s.token, big.NewInt(30))
	s.Require().NoError(err)
	approveTx, err := bind.Transact(s.ctx, s.client, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), s.probe, approve)
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "probe approve reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(approveReceipt.EffectiveGasPrice, new(big.Int).SetUint64(approveReceipt.GasUsed)))
	runFn := abi.NewFunction("run", abi.NewTypes(abi.Address, abi.Address, abi.Uint256, abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256))
	calldata, err := runFn.EncodeCall(s.token, s.from, big.NewInt(10), big.NewInt(41))
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.probe, calldata)
	s.Require().ErrorIs(erc20.MapRevertError(err), erc20.ErrInsufficientAllowance)

	calldata, err = runFn.EncodeCall(s.token, s.from, big.NewInt(10), big.NewInt(40))
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.probe, calldata)
	s.Require().NoError(err)

	s.T().Logf("ERC7674 Test05SpendingPastBothAllowancesReverts Result")
	s.T().Logf("\twith persistent 30 and temporary 10, spending 40 simulates and 41 reverts ERC20InsufficientAllowance")
}
