package eip1167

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
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type EIP1167Suite struct {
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

	ctx    context.Context
	cancel context.CancelFunc

	client         rpc.Client
	signer         core.Signer
	from           *types.Address
	nicks          *types.Address
	eip1167        *EIP1167
	creator        *deploy.CreateDeployer
	create2        *deploy.NicksDeployer
	implementation *types.Address
	clone          *types.Address
	cloneBlock     uint64
	runtime        []byte

	mu       *sync.Mutex
	totalFee *big.Int
}

func TestEIP1167Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &EIP1167Suite{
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
		ImplementationVersion:  1167,
	})
}

func (s *EIP1167Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.eip1167 = New(s.client)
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

	code, err := encoding.Hex.Decode(s.ImplementationByteCode)
	s.Require().NoError(err)
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	deployTx, err := s.creator.Deploy(s.ctx, bind.NewTransactOptions(s.signer, tmpl), deploy.NewCreateRequest(deploy.NewContractDeployment(code, abi.NewTypes(abi.Uint256), []any{big.NewInt(s.ImplementationVersion)})))
	s.Require().NoError(err)
	hash, err := deployTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, deployTx.MaxFee())
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "implementation deploy reverted")
	s.Require().NotNil(receipt.ContractAddress)
	s.implementation = receipt.ContractAddress
	s.T().Logf("SetupSuite: implementation %s (version %d, tx %s, block %d), Nick's factory %s", s.implementation, s.ImplementationVersion, hash, receipt.BlockNumber, s.nicks)

	creation, err := CreationCode(s.implementation)
	s.Require().NoError(err)
	cloneTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	cloneTx, err := s.creator.Deploy(s.ctx, bind.NewTransactOptions(s.signer, cloneTmpl), deploy.NewCreateRequest(deploy.NewContractDeployment(creation, nil, nil)))
	s.Require().NoError(err)
	cloneHash, err := cloneTx.Hash()
	s.Require().NoError(err)
	s.totalFee.Add(s.totalFee, cloneTx.MaxFee())
	cloneReceipt, err := tx.WaitForReceipt(s.ctx, s.client, cloneHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(cloneReceipt.Status, "setup clone deploy reverted")
	s.clone = cloneReceipt.ContractAddress
	s.cloneBlock = cloneReceipt.BlockNumber
	s.T().Logf("SetupSuite: clone %s of the implementation (tx %s, block %d)", s.clone, cloneHash, s.cloneBlock)
}

func (s *EIP1167Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("EIP1167Suite total fee spent (upper bound): %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *EIP1167Suite) Test01CreateCloneDelegatesToImplementation() {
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
	s.Require().Less(receipt.GasUsed, uint64(100_000), "a clone deploy is a tiny CREATE")
	clone := receipt.ContractAddress
	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	var codeHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetCode("code", clone.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &codeHex)))
	runtime, err := EncodeRuntime(s.implementation, nil)
	s.Require().NoError(err)
	s.Require().Equal(encoding.Hex.EncodePrefixed(runtime), strings.ToLower(codeHex))

	got, err := s.eip1167.GetClone(s.ctx, atBlock, NewGetCloneRequest(clone))
	s.Require().NoError(err)
	s.Require().NotNil(got)
	s.Require().True(got.Implementation.Equal(s.implementation))
	s.Require().Empty(got.Args)

	versionFn := abi.NewFunction("version", nil, abi.NewTypes(abi.Uint256))
	data, err := bind.Call(s.ctx, s.client, atBlock, clone, versionFn.SelectorBytes())
	s.Require().NoError(err)
	version, err := versionFn.DecodeSingleReturn[*big.Int](data)
	s.Require().NoError(err)
	s.Require().Equal(s.ImplementationVersion, version.Int64())

	s.T().Logf("EIP1167 Test01CreateCloneDelegatesToImplementation Result")
	s.T().Logf("\tclone %s (tx %s, gas %d) -> implementation %s, %d-byte code, version() %s", clone, hash, receipt.GasUsed, got.Implementation, len(runtime), version)
}

func (s *EIP1167Suite) Test02DeterministicCloneLandsAtPredictedAddress() {
	var salt [32]byte
	copy(salt[:], core.Keccak256(fmt.Appendf(nil, "%s-plain", s.runtime)).Bytes())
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
	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	got, err := s.eip1167.GetClone(s.ctx, atBlock, NewGetCloneRequest(predicted))
	s.Require().NoError(err)
	s.Require().NotNil(got, "the predicted address must hold the clone")
	s.Require().True(got.Implementation.Equal(s.implementation))
	s.Require().Empty(got.Args)

	before, err := s.eip1167.GetClone(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), NewGetCloneRequest(predicted))
	s.Require().NoError(err)
	s.Require().Nil(before, "nothing lives at the address before the deploy")

	s.T().Logf("EIP1167 Test02DeterministicCloneLandsAtPredictedAddress Result")
	s.T().Logf("\tsalt 0x%x via Nick's factory %s: predicted %s, deployed in tx %s (block %d) -> implementation %s", salt, s.nicks, predicted, hash, receipt.BlockNumber, got.Implementation)
}

func (s *EIP1167Suite) Test03CloneWithImmutableArgs() {
	args := append([]byte("go-evmkit"), s.from.Bytes()...)
	var salt [32]byte
	copy(salt[:], core.Keccak256(fmt.Appendf(nil, "%s-args", s.runtime)).Bytes())
	predicted, err := PredictDeterministicAddressWithImmutableArgs(s.implementation, args, salt, s.nicks)
	s.Require().NoError(err)
	plainAtSameSalt, err := PredictDeterministicAddress(s.implementation, salt, s.nicks)
	s.Require().NoError(err)
	s.Require().False(predicted.Equal(plainAtSameSalt))
	creation, err := CreationCodeWithImmutableArgs(s.implementation, args)
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	deployTx, err := s.create2.Deploy(s.ctx, bind.NewTransactOptions(s.signer, tmpl), deploy.NewCreate2Request(s.nicks, deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(creation, nil, nil), salt)))
	s.Require().NoError(err)
	hash, err := deployTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, deployTx.MaxFee())
	s.mu.Unlock()
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "immutable-args clone deploy reverted")
	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	got, err := s.eip1167.GetClone(s.ctx, atBlock, NewGetCloneRequest(predicted))
	s.Require().NoError(err)
	s.Require().NotNil(got)
	s.Require().True(got.Implementation.Equal(s.implementation))
	s.Require().Equal(args, got.Args)

	versionFn := abi.NewFunction("version", nil, abi.NewTypes(abi.Uint256))
	data, err := bind.Call(s.ctx, s.client, atBlock, predicted, versionFn.SelectorBytes())
	s.Require().NoError(err)
	version, err := versionFn.DecodeSingleReturn[*big.Int](data)
	s.Require().NoError(err)
	s.Require().Equal(s.ImplementationVersion, version.Int64(), "trailing args do not change how the clone delegates")

	s.T().Logf("EIP1167 Test03CloneWithImmutableArgs Result")
	s.T().Logf("\tclone %s (tx %s) carries %d bytes of args 0x%x -> implementation %s, version() %s", predicted, hash, len(got.Args), got.Args, got.Implementation, version)
	s.T().Logf("\ta plain clone at the same salt would be %s", plainAtSameSalt)
}

func (s *EIP1167Suite) Test04NonClonesAreNil() {
	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	eoa := core.PubkeyToAddress(key.PublicKey())

	fromEOA, err := s.eip1167.GetClone(s.ctx, nil, NewGetCloneRequest(eoa))
	s.Require().NoError(err)
	s.Require().Nil(fromEOA)
	fromImplementation, err := s.eip1167.GetClone(s.ctx, nil, NewGetCloneRequest(s.implementation))
	s.Require().NoError(err)
	s.Require().Nil(fromImplementation)
	fromFactory, err := s.eip1167.GetClone(s.ctx, nil, NewGetCloneRequest(s.nicks))
	s.Require().NoError(err)
	s.Require().Nil(fromFactory)

	s.T().Logf("EIP1167 Test04NonClonesAreNil Result")
	s.T().Logf("\tEOA %s, implementation %s, Nick's factory %s: not clones", eoa, s.implementation, s.nicks)
}

func (s *EIP1167Suite) Test05GetCloneElementBatch() {
	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	eoa := core.PubkeyToAddress(key.PublicKey())
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(s.cloneBlock))

	var clone, implementation, fresh Clone
	cloneElem, err := GetCloneElement("clone", opts, NewGetCloneRequest(s.clone), &clone)
	s.Require().NoError(err)
	implementationElem, err := GetCloneElement("implementation", opts, NewGetCloneRequest(s.implementation), &implementation)
	s.Require().NoError(err)
	freshElem, err := GetCloneElement("fresh", opts, NewGetCloneRequest(eoa), &fresh)
	s.Require().NoError(err)
	var nonceHex string
	elems := rpc.Elements{}
	elems.With(cloneElem)
	elems.With(implementationElem)
	elems.With(freshElem)
	elems.With(rpc.ETHGetTransactionCount("nonce", s.from.String(), rpc.BlockTagLatest, &nonceHex))
	s.Require().NoError(s.client.Batch(s.ctx, elems))

	s.Require().True(clone.Implementation.Equal(s.implementation))
	s.Require().Empty(clone.Args)
	s.Require().Nil(implementation.Implementation)
	s.Require().Nil(fresh.Implementation)
	s.Require().NotEmpty(nonceHex)

	s.T().Logf("EIP1167 Test05GetCloneElementBatch Result")
	s.T().Logf("\tone batch at block %d: clone %s -> %s, implementation %s -> %v, EOA %s -> %v, deployer nonce %s", s.cloneBlock, s.clone, clone.Implementation, s.implementation, implementation.Implementation, eoa, fresh.Implementation, nonceHex)
}
