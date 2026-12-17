package eip205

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip137"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip181"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type EIP205Suite struct {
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
	RegistryCode        string
	ResolverCode        string
	MainnetRPCURL       string
	MainnetRegistryHex  string

	ctx    context.Context
	cancel context.CancelFunc

	client          rpc.Client
	key             *types.PrivateKey
	from            *types.Address
	stranger        *types.Address
	registry        *types.Address
	resolver        *types.Address
	eip137          *eip137.EIP137
	eip205          *EIP205
	mainnet         *EIP205
	mainnetRegistry *eip137.EIP137
	mainnetENS      *types.Address
	setABIFn        *abi.Function
	totalFee        *big.Int
}

func TestEIP205Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	m := testenv.MustLoad(t, testenv.Mainnet, testenv.Ethereum)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &EIP205Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		Salt:                "go-evmkit-eip205",
		RegistryCode:        testenv.EIP137RegistryMockByteCodeHex,
		ResolverCode:        testenv.EIP205ABIResolverMockByteCodeHex,
		MainnetRPCURL:       m.RPCURL,
		MainnetRegistryHex:  m.Addresses.Protocol.ENS.Registry,
	})
}

func (s *EIP205Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.eip137 = eip137.New(s.client)
	s.eip205 = New(s.client)
	mainnetClient := rpc.NewClient(s.MainnetRPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.mainnet = New(mainnetClient)
	s.mainnetRegistry = eip137.New(mainnetClient)
	s.setABIFn = abi.NewFunction("setABI", abi.NewTypes(abi.Bytes32, abi.Uint256, abi.Bytes), nil)
	s.totalFee = big.NewInt(0)

	var err error
	s.mainnetENS, err = types.NewAddressFromHex(s.MainnetRegistryHex)
	s.Require().NoError(err)
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.stranger = core.PubkeyToAddress(strangerKey.PublicKey())

	factory, err := types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	run := time.Now().UnixNano()

	registryCode, err := encoding.Hex.Decode(s.RegistryCode)
	s.Require().NoError(err)
	registryDeployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(registryCode, abi.NewTypes(abi.Address), []any{s.from}), [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-registry-%d", s.Salt, run)).Bytes()))
	registryTx, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, registryDeployment))
	s.Require().NoError(err)
	registryHash, err := registryTx.Hash()
	s.Require().NoError(err)
	registryReceipt, err := tx.WaitForReceipt(s.ctx, s.client, registryHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(registryReceipt.Status, "EIP137RegistryMock deploy reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(registryReceipt.EffectiveGasPrice, new(big.Int).SetUint64(registryReceipt.GasUsed)))
	s.registry, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, registryDeployment))
	s.Require().NoError(err)

	resolverCode, err := encoding.Hex.Decode(s.ResolverCode)
	s.Require().NoError(err)
	resolverDeployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(resolverCode, abi.NewTypes(abi.Address), []any{s.registry}), [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-resolver-%d", s.Salt, run)).Bytes()))
	resolverTx, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, resolverDeployment))
	s.Require().NoError(err)
	resolverHash, err := resolverTx.Hash()
	s.Require().NoError(err)
	resolverReceipt, err := tx.WaitForReceipt(s.ctx, s.client, resolverHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(resolverReceipt.Status, "EIP205ABIResolverMock deploy reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(resolverReceipt.EffectiveGasPrice, new(big.Int).SetUint64(resolverReceipt.GasUsed)))
	s.resolver, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, resolverDeployment))
	s.Require().NoError(err)

	for _, contract := range []*types.Address{s.registry, s.resolver} {
		s.Require().Eventually(func() bool {
			var codeHex string
			if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", contract.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
				return false
			}
			return codeHex != "0x"
		}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed mock %s", contract)
	}

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.eip137.SetSubnodeOwner(s.ctx, bind.NewTransactOptions(s.key, tmpl), eip137.NewSetSubnodeOwnerRequest(s.registry, eip137.Namehash(""), eip137.Labelhash("eth"), s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setSubnodeOwner reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	s.T().Logf("SetupSuite: registry %s with eth owned by %s, ABI resolver %s", s.registry, s.from, s.resolver)
}

func (s *EIP205Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("EIP205Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *EIP205Suite) Test01ResolverReportsABI() {
	abiProfile, err := s.eip205.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.resolver, ABIInterfaceID))
	s.Require().NoError(err)
	s.Require().True(abiProfile)
	self, err := s.eip205.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.resolver, [4]byte{0x01, 0xff, 0xc9, 0xa7}))
	s.Require().NoError(err)
	s.Require().True(self)
	addr, err := s.eip205.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.resolver, eip137.AddrInterfaceID))
	s.Require().NoError(err)
	s.Require().False(addr)
	invalid, err := s.eip205.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.resolver, [4]byte{0xff, 0xff, 0xff, 0xff}))
	s.Require().NoError(err)
	s.Require().False(invalid)

	s.T().Logf("EIP205 Test01ResolverReportsABI Result")
	s.T().Logf("\tABI %t, ERC-165 %t, addr %t, 0xffffffff %t", abiProfile, self, addr, invalid)
}

func (s *EIP205Suite) Test02UnsetABIIsEmpty() {
	record, err := s.eip205.ABI(s.ctx, nil, NewABIRequest(s.resolver, eip137.Namehash("eth"), ContentTypeJSON|ContentTypeZlibJSON|ContentTypeCBOR|ContentTypeURI))
	s.Require().NoError(err)
	s.Require().Zero(record.ContentType)
	s.Require().Empty(record.Data)
	everything, err := s.eip205.ABI(s.ctx, nil, NewABIRequest(s.resolver, eip137.Namehash("eth"), ^uint64(0)))
	s.Require().NoError(err)
	s.Require().Zero(everything.ContentType)

	s.T().Logf("EIP205 Test02UnsetABIIsEmpty Result")
	s.T().Logf("\tABI(eth, 0xf) and ABI(eth, 2^64-1) = (0, 0x)")
}

func (s *EIP205Suite) Test03SetStringrefCBORABI() {
	abiJSON := `[{"inputs":[{"internalType":"bytes4","name":"interfaceID","type":"bytes4"}],"name":"supportsInterface","outputs":[{"internalType":"bool","name":"","type":"bool"}],"stateMutability":"pure","type":"function"},{"inputs":[{"internalType":"bytes32","name":"node","type":"bytes32"},{"internalType":"uint256","name":"contentTypes","type":"uint256"}],"name":"ABI","outputs":[{"internalType":"uint256","name":"","type":"uint256"},{"internalType":"bytes","name":"","type":"bytes"}],"stateMutability":"view","type":"function"}]`
	packed, err := encoding.Hex.Decode("d9010082a5646e616d6571737570706f727473496e7465726661636564747970656866756e6374696f6e66696e7075747381a3d819006b696e746572666163654944d81902666279746573346c696e7465726e616c54797065d81906676f75747075747381a3d8190060d8190264626f6f6cd81907d819096f73746174654d75746162696c6974796470757265a5d8190063414249d81902d81903d8190482a3d81900646e6f6465d819026762797465733332d81907d8190ea3d819006c636f6e74656e745479706573d819026775696e74323536d81907d81910d8190882a3d8190060d81902d81910d81907d81910a3d8190060d81902656279746573d81907d81911d8190a6476696577")
	s.Require().NoError(err)
	plainCBOR, err := ABIFromJSON(ContentTypeCBOR, []byte(abiJSON))
	s.Require().NoError(err)
	s.Require().Less(len(packed), len(plainCBOR))
	setABI, err := s.setABIFn.EncodeCall(eip137.Namehash("eth").Bytes(), new(big.Int).SetUint64(ContentTypeCBOR), packed)
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.resolver, big.NewInt(0), setABI).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setABI reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	before, err := s.eip205.ABI(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), NewABIRequest(s.resolver, eip137.Namehash("eth"), ContentTypeCBOR))
	s.Require().NoError(err)
	s.Require().Zero(before.ContentType)
	record, err := s.eip205.ABI(s.ctx, nil, NewABIRequest(s.resolver, eip137.Namehash("eth"), ContentTypeCBOR))
	s.Require().NoError(err)
	s.Require().Equal(ContentTypeCBOR, record.ContentType)
	s.Require().Equal(packed, record.Data)
	decoded, err := ABIToJSON(record.ContentType, record.Data)
	s.Require().NoError(err)
	s.Require().Equal(abiJSON, string(decoded))
	jsonOnly, err := s.eip205.ABI(s.ctx, nil, NewABIRequest(s.resolver, eip137.Namehash("eth"), ContentTypeJSON|ContentTypeZlibJSON))
	s.Require().NoError(err)
	s.Require().Zero(jsonOnly.ContentType)
	other, err := s.eip205.ABI(s.ctx, nil, NewABIRequest(s.resolver, eip137.Namehash("foo.eth"), ContentTypeCBOR))
	s.Require().NoError(err)
	s.Require().Zero(other.ContentType)

	s.T().Logf("EIP205 Test03SetStringrefCBORABI Result")
	s.T().Logf("\tCBOR ABI with stringref %d bytes (plain CBOR %d, JSON %d); block %d had none", len(packed), len(plainCBOR), len(abiJSON), receipt.BlockNumber-1)
	s.T().Logf("\tJSON-only request and foo.eth = (0, 0x)")
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP205Suite) Test04ResolverPicksTheLowestRequestedEncoding() {
	abiJSON := `[{"name":"ABI","type":"function"},{"name":"ABI","type":"event"}]`
	compressed, err := ABIFromJSON(ContentTypeZlibJSON, []byte(abiJSON))
	s.Require().NoError(err)
	setJSON, err := s.setABIFn.EncodeCall(eip137.Namehash("eth").Bytes(), new(big.Int).SetUint64(ContentTypeJSON), []byte(abiJSON))
	s.Require().NoError(err)
	jsonCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.resolver, big.NewInt(0), setJSON).WithGasLimitBuffer(s.LimitBuffer)
	jsonHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), jsonCfg, s.key)
	s.Require().NoError(err)
	jsonReceipt, err := tx.WaitForReceipt(s.ctx, s.client, jsonHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(jsonReceipt.Status, "setABI(JSON) reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(jsonReceipt.EffectiveGasPrice, new(big.Int).SetUint64(jsonReceipt.GasUsed)))
	setZlib, err := s.setABIFn.EncodeCall(eip137.Namehash("eth").Bytes(), new(big.Int).SetUint64(ContentTypeZlibJSON), compressed)
	s.Require().NoError(err)
	zlibCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.resolver, big.NewInt(0), setZlib).WithGasLimitBuffer(s.LimitBuffer)
	zlibHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), zlibCfg, s.key)
	s.Require().NoError(err)
	zlibReceipt, err := tx.WaitForReceipt(s.ctx, s.client, zlibHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(zlibReceipt.Status, "setABI(zlib JSON) reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(zlibReceipt.EffectiveGasPrice, new(big.Int).SetUint64(zlibReceipt.GasUsed)))

	all, err := s.eip205.ABI(s.ctx, nil, NewABIRequest(s.resolver, eip137.Namehash("eth"), ContentTypeJSON|ContentTypeZlibJSON|ContentTypeCBOR|ContentTypeURI))
	s.Require().NoError(err)
	s.Require().Equal(ContentTypeJSON, all.ContentType)
	s.Require().Equal(abiJSON, string(all.Data))
	compact, err := s.eip205.ABI(s.ctx, nil, NewABIRequest(s.resolver, eip137.Namehash("eth"), ContentTypeZlibJSON|ContentTypeCBOR))
	s.Require().NoError(err)
	s.Require().Equal(ContentTypeZlibJSON, compact.ContentType)
	s.Require().Equal(compressed, compact.Data)
	inflated, err := ABIToJSON(compact.ContentType, compact.Data)
	s.Require().NoError(err)
	s.Require().Equal(abiJSON, string(inflated))
	cbor, err := s.eip205.ABI(s.ctx, nil, NewABIRequest(s.resolver, eip137.Namehash("eth"), ContentTypeCBOR|ContentTypeURI))
	s.Require().NoError(err)
	s.Require().Equal(ContentTypeCBOR, cbor.ContentType)
	uri, err := s.eip205.ABI(s.ctx, nil, NewABIRequest(s.resolver, eip137.Namehash("eth"), ContentTypeURI))
	s.Require().NoError(err)
	s.Require().Zero(uri.ContentType)
	s.Require().Empty(uri.Data)

	s.T().Logf("EIP205 Test04ResolverPicksTheLowestRequestedEncoding Result")
	s.T().Logf("\tJSON %d bytes and zlib JSON %d bytes beside CBOR: 0xf -> 1, 0x6 -> 2, 0xc -> 4, 0x8 -> none", len(abiJSON), len(compressed))
	s.T().Logf("\tTx: %s (gas %d), %s (gas %d)", jsonHash, jsonReceipt.GasUsed, zlibHash, zlibReceipt.GasUsed)
}

func (s *EIP205Suite) Test05URIIsStoredVerbatim() {
	uriABI := []byte("ipfs://QmRAQB6YaCyidP37UdDnjFY5vQuiBrcqdyoW1CuDgwxkD4")
	setABI, err := s.setABIFn.EncodeCall(eip137.Namehash("eth").Bytes(), new(big.Int).SetUint64(ContentTypeURI), uriABI)
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.resolver, big.NewInt(0), setABI).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setABI reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	record, err := s.eip205.ABI(s.ctx, nil, NewABIRequest(s.resolver, eip137.Namehash("eth"), ContentTypeURI))
	s.Require().NoError(err)
	s.Require().Equal(ContentTypeURI, record.ContentType)
	s.Require().Equal(uriABI, record.Data)
	decoded, err := ABIToJSON(record.ContentType, record.Data)
	s.Require().ErrorIs(err, ErrUnsupportedContentType)
	s.Require().Nil(decoded)

	s.T().Logf("EIP205 Test05URIIsStoredVerbatim Result")
	s.T().Logf("\tABI(eth, 8) = (8, %q); not decoded: %v", record.Data, err)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP205Suite) Test06OnlyTheOwnerSetsOneEncodingAtATime() {
	setABI, err := s.setABIFn.EncodeCall(eip137.Namehash("eth").Bytes(), new(big.Int).SetUint64(ContentTypeJSON), []byte("[]"))
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.stranger), s.resolver, setABI)
	s.Require().Error(err)
	_, ok := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(ok, "%v", err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.resolver, setABI)
	s.Require().NoError(err)
	unowned, err := s.setABIFn.EncodeCall(eip137.Namehash("foo.eth").Bytes(), new(big.Int).SetUint64(ContentTypeJSON), []byte("[]"))
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.resolver, unowned)
	s.Require().Error(err, "nobody owns foo.eth in the registry")
	twoBits, err := s.setABIFn.EncodeCall(eip137.Namehash("eth").Bytes(), new(big.Int).SetUint64(ContentTypeJSON|ContentTypeCBOR), []byte("[]"))
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.resolver, twoBits)
	s.Require().Error(err, "content type 5 is two encodings")
	zero, err := s.setABIFn.EncodeCall(eip137.Namehash("eth").Bytes(), big.NewInt(0), []byte("[]"))
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.resolver, zero)
	s.Require().Error(err, "content type 0 is no encoding")

	s.T().Logf("EIP205 Test06OnlyTheOwnerSetsOneEncodingAtATime Result")
	s.T().Logf("\tsetABI from stranger %s, on unowned foo.eth, and with content type 5 or 0 revert; the eth owner simulates 1 fine", s.stranger)
}

func (s *EIP205Suite) Test07EmptyDataClearsOneEncoding() {
	clearJSON, err := s.setABIFn.EncodeCall(eip137.Namehash("eth").Bytes(), new(big.Int).SetUint64(ContentTypeJSON), []byte{})
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.resolver, big.NewInt(0), clearJSON).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setABI reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	jsonOnly, err := s.eip205.ABI(s.ctx, at, NewABIRequest(s.resolver, eip137.Namehash("eth"), ContentTypeJSON))
	s.Require().NoError(err)
	s.Require().Zero(jsonOnly.ContentType)
	fallback, err := s.eip205.ABI(s.ctx, at, NewABIRequest(s.resolver, eip137.Namehash("eth"), ContentTypeJSON|ContentTypeZlibJSON))
	s.Require().NoError(err)
	s.Require().Equal(ContentTypeZlibJSON, fallback.ContentType)

	s.T().Logf("EIP205 Test07EmptyDataClearsOneEncoding Result")
	s.T().Logf("\tat block %d ABI(eth, 1) = (0, 0x) and ABI(eth, 3) falls to 2", receipt.BlockNumber)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP205Suite) Test08FallbackThrows() {
	addr, err := eip137.EncodeAddr(eip137.Namehash("eth"))
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, nil, s.resolver, addr)
	s.Require().Error(err)
	_, err = bind.Call(s.ctx, s.client, nil, s.resolver, nil)
	s.Require().Error(err)

	s.T().Logf("EIP205 Test08FallbackThrows Result")
	s.T().Logf("\taddr(bytes32) and empty calldata revert: %v", err)
}

func (s *EIP205Suite) Test09MainnetPublicResolverHasNoABIForVitalikEth() {
	node := eip137.Namehash("vitalik.eth")
	resolver, err := s.mainnetRegistry.Resolver(s.ctx, nil, eip137.NewNodeRequest(s.mainnetENS, node))
	s.Require().NoError(err)
	s.Require().False(resolver.IsZero())
	supported, err := s.mainnet.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(resolver, ABIInterfaceID))
	s.Require().NoError(err)
	s.Require().True(supported)
	record, err := s.mainnet.ABI(s.ctx, nil, NewABIRequest(resolver, node, ContentTypeJSON|ContentTypeZlibJSON|ContentTypeCBOR|ContentTypeURI))
	s.Require().NoError(err)
	s.Require().Zero(record.ContentType)
	s.Require().Empty(record.Data)

	s.T().Logf("EIP205 Test09MainnetPublicResolverHasNoABIForVitalikEth Result")
	s.T().Logf("\tresolver %s (ABI %t): ABI(vitalik.eth, 0xf) = (0, 0x)", resolver, supported)
}

func (s *EIP205Suite) Test10MainnetOldReverseResolverHasNoABIProfile() {
	vitalik := types.MustNewAddressFromHex("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045")
	node := eip181.ReverseNode(vitalik)
	resolver, err := s.mainnetRegistry.Resolver(s.ctx, nil, eip137.NewNodeRequest(s.mainnetENS, node))
	s.Require().NoError(err)
	s.Require().False(resolver.IsZero())
	_, err = s.mainnet.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(resolver, ABIInterfaceID))
	s.Require().Error(err, "the default reverse resolver predates ERC-165")
	record, err := s.mainnet.ABI(s.ctx, nil, NewABIRequest(resolver, node, ContentTypeJSON))
	s.Require().Error(err)
	_, ok := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(ok, "%v", err)
	s.Require().Nil(record)

	s.T().Logf("EIP205 Test10MainnetOldReverseResolverHasNoABIProfile Result")
	s.T().Logf("\treverse resolver %s of %s: ABI reverts: %v", resolver, vitalik, err)
}
