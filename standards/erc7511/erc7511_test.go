package erc7511

import (
	"context"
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
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1167"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC7511Suite struct {
	suite.Suite

	RPCURL                 string
	PrivateKeyHex          string
	NicksFactoryHex        string
	NativeSymbol           string
	NativeDecimals         int
	Timeout                time.Duration
	ReceiptPollInterval    time.Duration
	ReceiptTimeout         time.Duration
	LimitBuffer            uint64
	ImplementationByteCode string
	ImplementationVersion  int64
	FactoryByteCode        string

	ctx    context.Context
	cancel context.CancelFunc

	client         rpc.Client
	signer         core.Signer
	from           *types.Address
	nicks          *types.Address
	erc7511        *ERC7511
	creator        *deploy.CreateDeployer
	create2        *deploy.NicksDeployer
	implementation *types.Address
	factory        *types.Address
	runtime        []byte

	mu       *sync.Mutex
	totalFee *big.Int
}

func TestERC7511Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &ERC7511Suite{
		RPCURL:                 c.RPCURL,
		PrivateKeyHex:          c.ActorPrivateKeyHex,
		NicksFactoryHex:        c.Addresses.Standard.NicksFactory,
		NativeSymbol:           c.Constant.NativeSymbol,
		NativeDecimals:         c.Constant.NativeDecimals,
		Timeout:                10 * time.Minute,
		ReceiptPollInterval:    c.Constant.ReceiptPollInterval,
		ReceiptTimeout:         c.Constant.ReceiptTimeout,
		LimitBuffer:            130,
		ImplementationByteCode: testenv.UUPSUpgradeableMockByteCodeHex,
		ImplementationVersion:  7511,
		FactoryByteCode:        testenv.Clone0FactoryByteCodeHex,
	})
}

func (s *ERC7511Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc7511 = New(s.client)
	s.creator = deploy.NewCreateDeployer(s.client)
	s.create2 = deploy.NewNicksDeployer(s.client)
	s.mu = &sync.Mutex{}
	s.totalFee = big.NewInt(0)
	s.runtime = fmt.Appendf(nil, "%d", time.Now().UnixNano())

	key, err := types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.signer = key
	s.from = core.PubkeyToAddress(key.PublicKey())
	s.nicks, err = types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)

	for _, name := range []string{"implementation", "factory"} {
		var hexCode string
		var constructor abi.Types
		var args []any
		switch name {
		case "implementation":
			hexCode, constructor, args = s.ImplementationByteCode, abi.NewTypes(abi.Uint256), []any{big.NewInt(s.ImplementationVersion)}
		case "factory":
			hexCode = s.FactoryByteCode
		}
		code, err := encoding.Hex.Decode(hexCode)
		s.Require().NoError(err)
		tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
		deployTx, err := s.creator.Deploy(s.ctx, bind.NewTransactOptions(s.signer, tmpl), deploy.NewCreateRequest(deploy.NewContractDeployment(code, constructor, args)))
		s.Require().NoError(err)
		hash, err := deployTx.Hash()
		s.Require().NoError(err)
		s.totalFee.Add(s.totalFee, deployTx.MaxFee())
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "%s deploy reverted", name)
		s.Require().NotNil(receipt.ContractAddress)
		switch name {
		case "implementation":
			s.implementation = receipt.ContractAddress
		case "factory":
			s.factory = receipt.ContractAddress
		}
		s.T().Logf("SetupSuite: %s %s (tx %s, block %d)", name, receipt.ContractAddress, hash, receipt.BlockNumber)
	}
}

func (s *ERC7511Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC7511Suite total fee spent (upper bound): %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC7511Suite) Test01SpecFactoryCloneMatchesCodec() {
	clone0Fn := abi.NewFunction("clone0", abi.NewTypes(abi.Address), abi.NewTypes(abi.Address))
	calldata, err := clone0Fn.EncodeCall(s.implementation)
	s.Require().NoError(err)
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := bind.Transact(s.ctx, s.client, bind.NewTransactOptions(s.signer, tmpl), s.factory, calldata)
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "clone0 reverted")
	clone, err := core.CreateAddress(s.factory, 1)
	s.Require().NoError(err, "a contract's first CREATE uses nonce 1 (EIP-161)")
	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	var codeHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetCode("code", clone.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &codeHex)))
	runtime, err := EncodeRuntime(s.implementation)
	s.Require().NoError(err)
	s.Require().Equal(encoding.Hex.EncodePrefixed(runtime), strings.ToLower(codeHex), "the ERC's own factory must deploy exactly the codec's runtime")

	got, err := s.erc7511.GetClone(s.ctx, atBlock, NewGetCloneRequest(clone))
	s.Require().NoError(err)
	s.Require().NotNil(got)
	s.Require().True(got.Implementation.Equal(s.implementation))

	versionFn := abi.NewFunction("version", nil, abi.NewTypes(abi.Uint256))
	data, err := bind.Call(s.ctx, s.client, atBlock, clone, versionFn.SelectorBytes())
	s.Require().NoError(err)
	version, err := versionFn.DecodeSingleReturn[*big.Int](data)
	s.Require().NoError(err)
	s.Require().Equal(s.ImplementationVersion, version.Int64())

	s.T().Logf("ERC7511 Test01SpecFactoryCloneMatchesCodec Result")
	s.T().Logf("\tClone0Factory %s clone0(%s) in tx %s -> clone %s, %d-byte code, version() %s", s.factory, s.implementation, hash, clone, len(runtime), version)
}

func (s *ERC7511Suite) Test02CreateCloneFromCreationCode() {
	creation, err := CreationCode(s.implementation)
	s.Require().NoError(err)
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	deployTx, err := s.creator.Deploy(s.ctx, bind.NewTransactOptions(s.signer, tmpl), deploy.NewCreateRequest(deploy.NewContractDeployment(creation, nil, nil)))
	s.Require().NoError(err)
	hash, err := deployTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, deployTx.MaxFee())
	s.mu.Unlock()
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "clone deploy reverted")
	s.Require().Less(receipt.GasUsed, uint64(100_000))
	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	got, err := s.erc7511.GetClone(s.ctx, atBlock, NewGetCloneRequest(receipt.ContractAddress))
	s.Require().NoError(err)
	s.Require().NotNil(got)
	s.Require().True(got.Implementation.Equal(s.implementation))

	s.T().Logf("ERC7511 Test02CreateCloneFromCreationCode Result")
	s.T().Logf("\tclone %s (tx %s, gas %d) -> implementation %s", receipt.ContractAddress, hash, receipt.GasUsed, got.Implementation)
}

func (s *ERC7511Suite) Test03DeterministicCloneLandsAtPredictedAddress() {
	var salt [32]byte
	copy(salt[:], core.Keccak256(fmt.Appendf(nil, "%s-erc7511", s.runtime)).Bytes())
	predicted, err := PredictDeterministicAddress(s.implementation, salt, s.nicks)
	s.Require().NoError(err)
	creation, err := CreationCode(s.implementation)
	s.Require().NoError(err)
	req := deploy.NewCreate2Request(s.nicks, deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(creation, nil, nil), salt))
	factoryPredicted, err := s.create2.DeployAddress(req)
	s.Require().NoError(err)
	s.Require().True(predicted.Equal(factoryPredicted))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	deployTx, err := s.create2.Deploy(s.ctx, bind.NewTransactOptions(s.signer, tmpl), req)
	s.Require().NoError(err)
	hash, err := deployTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, deployTx.MaxFee())
	s.mu.Unlock()
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "CREATE2 clone deploy reverted")

	got, err := s.erc7511.GetClone(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewGetCloneRequest(predicted))
	s.Require().NoError(err)
	s.Require().NotNil(got, "the predicted address must hold the clone")
	s.Require().True(got.Implementation.Equal(s.implementation))
	before, err := s.erc7511.GetClone(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), NewGetCloneRequest(predicted))
	s.Require().NoError(err)
	s.Require().Nil(before)

	s.T().Logf("ERC7511 Test03DeterministicCloneLandsAtPredictedAddress Result")
	s.T().Logf("\tsalt 0x%x via Nick's factory %s: predicted %s, deployed in tx %s (block %d)", salt, s.nicks, predicted, hash, receipt.BlockNumber)
}

func (s *ERC7511Suite) Test04EIP1167CloneIsNotERC7511() {
	creation, err := eip1167.CreationCode(s.implementation)
	s.Require().NoError(err)
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	deployTx, err := s.creator.Deploy(s.ctx, bind.NewTransactOptions(s.signer, tmpl), deploy.NewCreateRequest(deploy.NewContractDeployment(creation, nil, nil)))
	s.Require().NoError(err)
	hash, err := deployTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, deployTx.MaxFee())
	s.mu.Unlock()
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "EIP-1167 clone deploy reverted")
	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	asERC7511, err := s.erc7511.GetClone(s.ctx, atBlock, NewGetCloneRequest(receipt.ContractAddress))
	s.Require().NoError(err)
	s.Require().Nil(asERC7511)
	asEIP1167, err := eip1167.New(s.client).GetClone(s.ctx, atBlock, eip1167.NewGetCloneRequest(receipt.ContractAddress))
	s.Require().NoError(err)
	s.Require().NotNil(asEIP1167)
	s.Require().True(asEIP1167.Implementation.Equal(s.implementation))

	s.T().Logf("ERC7511 Test04EIP1167CloneIsNotERC7511 Result")
	s.T().Logf("\tEIP-1167 clone %s of %s: erc7511.GetClone %v, eip1167.GetClone -> %s", receipt.ContractAddress, s.implementation, asERC7511, asEIP1167.Implementation)
}

func (s *ERC7511Suite) Test05NonClonesAndBatch() {
	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	eoa := core.PubkeyToAddress(key.PublicKey())

	var implementation, factory, fresh Clone
	implementationElem, err := GetCloneElement("implementation", nil, NewGetCloneRequest(s.implementation), &implementation)
	s.Require().NoError(err)
	factoryElem, err := GetCloneElement("factory", nil, NewGetCloneRequest(s.factory), &factory)
	s.Require().NoError(err)
	freshElem, err := GetCloneElement("fresh", nil, NewGetCloneRequest(eoa), &fresh)
	s.Require().NoError(err)
	elems := rpc.Elements{}
	elems.With(implementationElem)
	elems.With(factoryElem)
	elems.With(freshElem)
	s.Require().NoError(s.client.Batch(s.ctx, elems))

	s.Require().Nil(implementation.Implementation)
	s.Require().Nil(factory.Implementation)
	s.Require().Nil(fresh.Implementation)

	s.T().Logf("ERC7511 Test05NonClonesAndBatch Result")
	s.T().Logf("\tone batch: implementation %s, Clone0Factory %s, EOA %s are not ERC-7511 clones", s.implementation, s.factory, eoa)
}
