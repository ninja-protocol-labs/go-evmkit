package erc3448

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
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC3448Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	NicksFactoryHex     string
	TargetByteCode      string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration

	ctx    context.Context
	cancel context.CancelFunc

	client   rpc.Client
	erc3448  *ERC3448
	key      *types.PrivateKey
	from     *types.Address
	nicks    *types.Address
	target   *types.Address
	totalFee *big.Int
}

func TestERC3448Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory on this network")
	}

	suite.Run(t, &ERC3448Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		TargetByteCode:      testenv.MetaProxyTestByteCodeHex,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
	})
}

func (s *ERC3448Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc3448 = New(s.client)
	s.totalFee = big.NewInt(0)
	s.nicks = types.MustNewAddressFromHex(s.NicksFactoryHex)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())

	code, err := encoding.Hex.Decode(s.TargetByteCode)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	req := deploy.NewCreate2Request(s.nicks, deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(code, nil, nil), [32]byte(core.Keccak256(fmt.Appendf(nil, "evmkit-3448-%d", time.Now().UnixNano())).Bytes())))
	signed, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "MetaProxyTest deploy reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.target, err = deployer.DeployAddress(req)
	s.Require().NoError(err)

	s.T().Logf("SetupSuite: MetaProxyTest %s (deploy %s, gas %d), sender %s", s.target, hash, receipt.GasUsed, s.from)
}

func (s *ERC3448Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC3448Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC3448Suite) Test01ReferenceTestCasesPass() {
	calldata, err := abi.NewFunction("testAll", nil, nil).EncodeCall()
	s.Require().NoError(err)
	signed, err := bind.Transact(s.ctx, s.client, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), s.target, calldata)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "testAll reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	s.T().Logf("ERC3448 Test01ReferenceTestCasesPass Result")
	s.T().Logf("\tthe spec's testAll (no args, args, return values, revert bubbling, both factory paths) passed on chain")
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC3448Suite) Test02ReadsAProxyBuiltFromBytes() {
	c := []*big.Int{big.NewInt(1), big.NewInt(2), big.NewInt(3)}
	b := big.NewInt(0xc0ffe)
	metadata, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256, abi.Slice(abi.Uint256)), s.from, b, c)
	s.Require().NoError(err)
	createFn := abi.NewFunction("createFromBytes", abi.NewTypes(abi.Slice(abi.Uint256), abi.Uint256, abi.Address), abi.NewTypes(abi.Address))
	calldata, err := createFn.EncodeCall(c, b, s.from)
	s.Require().NoError(err)

	out, err := bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.target, calldata)
	s.Require().NoError(err)
	vals, err := createFn.DecodeReturn(out)
	s.Require().NoError(err)
	proxy := vals[0].(*types.Address)
	signed, err := bind.Transact(s.ctx, s.client, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), s.target, calldata)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "createFromBytes reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	got, err := s.erc3448.GetMetaProxy(s.ctx, nil, NewGetMetaProxyRequest(proxy))
	s.Require().NoError(err)
	s.Require().NotNil(got)
	s.Require().True(got.Target.Equal(s.target))
	s.Require().Equal(metadata, got.Metadata)

	var hexCode string
	s.Require().NoError(s.client.Call(s.ctx, rpc.NewElement("getCode", rpc.MethodETHGetCode, []any{proxy.String(), "latest"}, &hexCode)))
	runtime, err := EncodeRuntime(s.target, metadata)
	s.Require().NoError(err)
	s.Require().Equal(encoding.Hex.EncodePrefixed(runtime), hexCode)

	someValueFn := abi.NewFunction("someValue", nil, abi.NewTypes(abi.Uint256))
	someValue, err := someValueFn.EncodeCall()
	s.Require().NoError(err)
	data, err := bind.Call(s.ctx, s.client, nil, proxy, someValue)
	s.Require().NoError(err)
	vals, err = someValueFn.DecodeReturn(data)
	s.Require().NoError(err)
	s.Require().Zero(vals[0].(*big.Int).Cmp(b))

	s.T().Logf("ERC3448 Test02ReadsAProxyBuiltFromBytes Result")
	s.T().Logf("\tproxy %s targets %s with %d bytes of abi.encode(a, b, c) metadata; its code equals EncodeRuntime and init read b=%s from it", proxy, got.Target, len(got.Metadata), vals[0])
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC3448Suite) Test03ReadsAProxyBuiltFromCalldata() {
	createFn := abi.NewFunction("createFromCalldata", abi.NewTypes(abi.Address, abi.Uint256, abi.Slice(abi.Uint256)), abi.NewTypes(abi.Address))
	calldata, err := createFn.EncodeCall(s.from, big.NewInt(7), []*big.Int{big.NewInt(9)})
	s.Require().NoError(err)

	out, err := bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.target, calldata)
	s.Require().NoError(err)
	vals, err := createFn.DecodeReturn(out)
	s.Require().NoError(err)
	proxy := vals[0].(*types.Address)
	signed, err := bind.Transact(s.ctx, s.client, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), s.target, calldata)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "createFromCalldata reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	got, err := s.erc3448.GetMetaProxy(s.ctx, nil, NewGetMetaProxyRequest(proxy))
	s.Require().NoError(err)
	s.Require().NotNil(got)
	s.Require().True(got.Target.Equal(s.target))
	s.Require().Equal(calldata[4:], got.Metadata)

	s.T().Logf("ERC3448 Test03ReadsAProxyBuiltFromCalldata Result")
	s.T().Logf("\tproxy %s carries the factory call's arguments (%d bytes) as metadata", proxy, len(got.Metadata))
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC3448Suite) Test04DeployOwnMetaProxyWithCreate2() {
	metadata, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256, abi.Slice(abi.Uint256)), s.from, big.NewInt(3448), []*big.Int{big.NewInt(1)})
	s.Require().NoError(err)
	code, err := CreationCode(s.target, metadata)
	s.Require().NoError(err)
	salt := [32]byte(core.Keccak256(fmt.Appendf(nil, "evmkit-3448-proxy-%d", time.Now().UnixNano())).Bytes())
	predicted, err := PredictDeterministicAddress(s.target, metadata, salt, s.nicks)
	s.Require().NoError(err)

	deployer := deploy.NewNicksDeployer(s.client)
	req := deploy.NewCreate2Request(s.nicks, deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(code, nil, nil), salt))
	deployed, err := deployer.DeployAddress(req)
	s.Require().NoError(err)
	s.Require().True(deployed.Equal(predicted))
	signed, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "MetaProxy deploy reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	got, err := s.erc3448.GetMetaProxy(s.ctx, nil, NewGetMetaProxyRequest(predicted))
	s.Require().NoError(err)
	s.Require().NotNil(got)
	s.Require().True(got.Target.Equal(s.target))
	s.Require().Equal(metadata, got.Metadata)

	viaCall, err := abi.NewFunction("getMetadataViaCall", nil, nil).EncodeCall()
	s.Require().NoError(err)
	echoed, err := bind.Call(s.ctx, s.client, nil, predicted, viaCall)
	s.Require().NoError(err)
	s.Require().Equal(metadata, echoed)

	s.T().Logf("ERC3448 Test04DeployOwnMetaProxyWithCreate2 Result")
	s.T().Logf("\tCreationCode through Nick's factory landed at the predicted %s; the target reads the same %d metadata bytes back through the proxy", predicted, len(echoed))
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC3448Suite) Test05OtherCodeIsNotAMetaProxy() {
	got, err := s.erc3448.GetMetaProxy(s.ctx, nil, NewGetMetaProxyRequest(s.target))
	s.Require().NoError(err)
	s.Require().Nil(got)
	got, err = s.erc3448.GetMetaProxy(s.ctx, nil, NewGetMetaProxyRequest(s.from))
	s.Require().NoError(err)
	s.Require().Nil(got)

	s.T().Logf("ERC3448 Test05OtherCodeIsNotAMetaProxy Result")
	s.T().Logf("\tthe target contract and the sender read as no MetaProxy")
}
