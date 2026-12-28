package permissionedresolver

import (
	"context"
	"crypto/rand"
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
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/enhancedaccesscontrol"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/universalresolver"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1577"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip181"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip205"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip634"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1967"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type PermissionedResolverSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	ImplementationHex   string
	ProxyByteCode       string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration

	ctx    context.Context
	cancel context.CancelFunc

	client         rpc.Client
	resolver       *PermissionedResolver
	key            *types.PrivateKey
	from           *types.Address
	implementation *types.Address
	contract       *types.Address
	deployReceipt  *core.Receipt
	initReceipt    *core.Receipt
	rootRoles      *big.Int
	delegate       *types.Address
	stranger       *types.Address
	prefix         string
	name           []byte
	node           *types.Hash
	linkName       []byte
	linkNode       *types.Hash
	totalFee       *big.Int
}

func TestPermissionedResolverSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.ENS.PermissionedResolver == "" {
		t.Skip("testenv: no ENSv2 PermissionedResolver implementation configured for this network")
	}

	suite.Run(t, &PermissionedResolverSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		ImplementationHex:   c.Addresses.Protocol.ENS.PermissionedResolver,
		ProxyByteCode:       testenv.ERC1967ProxyByteCodeHex,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             15 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
	})
}

func (s *PermissionedResolverSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.resolver = New(s.client)
	s.totalFee = big.NewInt(0)
	s.implementation = types.MustNewAddressFromHex(s.ImplementationHex)
	s.stranger = types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	s.rootRoles = enhancedaccesscontrol.MustRoleBitmap(RoleSetAddress, RoleSetText, RoleSetContenthash, RoleSetABI, RoleSetInterface, RoleSetName, RoleSetData, RoleLink, RoleUpgrade,
		RoleSetAddressAdmin, RoleSetTextAdmin, RoleSetContenthashAdmin, RoleSetABIAdmin, RoleSetInterfaceAdmin, RoleSetNameAdmin, RoleSetDataAdmin, RoleLinkAdmin, RoleUpgradeAdmin)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())

	random := make([]byte, 6)
	_, err = rand.Read(random)
	s.Require().NoError(err)
	s.prefix = fmt.Sprintf("evmkit-res-%x", random)
	s.delegate = types.NewAddressFromBytes(core.Keccak256([]byte(s.prefix + "/delegate")).Bytes()[12:])
	s.name, err = universalresolver.EncodeName(s.prefix + ".eth")
	s.Require().NoError(err)
	s.node, err = Namehash(s.name)
	s.Require().NoError(err)
	s.linkName, err = universalresolver.EncodeName(s.prefix + "-link.eth")
	s.Require().NoError(err)
	s.linkNode, err = Namehash(s.linkName)
	s.Require().NoError(err)

	setText, err := EncodeSetText(s.name, "url", "https://evmkit.dev")
	s.Require().NoError(err)
	code, err := encoding.Hex.Decode(s.ProxyByteCode)
	s.Require().NoError(err)
	deployment := deploy.NewContractDeployment(code, abi.NewTypes(abi.Address, abi.Bytes), []any{s.implementation, EncodeGetRecordCount()})
	signed, err := deploy.NewCreateDeployer(s.client).Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreateRequest(deployment))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	s.deployReceipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(s.deployReceipt.Status, "proxy deploy reverted")
	s.Require().NotNil(s.deployReceipt.ContractAddress)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(s.deployReceipt.EffectiveGasPrice, new(big.Int).SetUint64(s.deployReceipt.GasUsed)))
	s.contract = s.deployReceipt.ContractAddress

	initTx, err := s.resolver.Initialize(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewInitializeRequest(s.contract, []Grant{*NewGrant(s.from, s.rootRoles)}, [][]byte{setText}))
	s.Require().NoError(err)
	initHash, err := initTx.Hash()
	s.Require().NoError(err)
	s.initReceipt, err = tx.WaitForReceipt(s.ctx, s.client, initHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(s.initReceipt.Status, "initialize reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(s.initReceipt.EffectiveGasPrice, new(big.Int).SetUint64(s.initReceipt.GasUsed)))

	s.T().Logf("SetupSuite: resolver proxy %s over %s (deploy %s, initialize %s), actor %s, name %s.eth", s.contract, s.implementation, hash, initHash, s.from, s.prefix)
}

func (s *PermissionedResolverSuite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("PermissionedResolverSuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *PermissionedResolverSuite) Test01DeployedProxyReportsItsSurface() {
	for _, id := range []erc165.InterfaceID{IPermissionedResolverID, IPermissionedResolverInitializableID, IABISetterID, IAddressSetterID, IContenthashSetterID, IDataSetterID, IInterfaceSetterID, INameSetterID, ITextSetterID, IExtendedResolverID, IERC7996ID, IMulticallableID, UUPSUpgradeableID, IProxyAuthorizationID, IContractNamerID, enhancedaccesscontrol.IEnhancedAccessControlID, {0x01, 0xff, 0xc9, 0xa7}} {
		ok, err := s.resolver.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, id))
		s.Require().NoError(err)
		s.Require().True(ok, "0x%x", id)
	}
	ok, err := s.resolver.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, erc165.InterfaceID{0xff, 0xff, 0xff, 0xff}))
	s.Require().NoError(err)
	s.Require().False(ok)

	upgraded, err := erc1967.ExtractUpgraded(s.deployReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(upgraded, 1)
	s.Require().True(upgraded[0].Implementation.Equal(s.implementation))
	created, err := ExtractResolversCreated(s.initReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(created, 1)
	s.Require().True(created[0].Contract.Equal(s.contract))
	changes, err := enhancedaccesscontrol.ExtractRolesChanged(s.initReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(changes, 1)
	s.Require().Zero(changes[0].Resource.Sign())
	s.Require().True(changes[0].Account.Equal(s.from))
	s.Require().Zero(changes[0].NewRoleBitmap.Cmp(s.rootRoles))
	links, err := ExtractLinks(s.initReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(links, 1)
	s.Require().Equal(int64(1), links[0].RecordID.Int64())
	s.Require().True(links[0].Node.Equal(s.node))
	s.Require().Equal(s.name, links[0].Name)
	texts, err := ExtractTextsUpdated(s.initReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(texts, 1)
	s.Require().Equal("url", texts[0].Key)
	s.Require().Equal(core.Keccak256([]byte("url")).String(), texts[0].KeyHash.String())
	s.Require().Equal("https://evmkit.dev", texts[0].Value)

	implementation, err := erc1967.New(s.client).GetImplementation(s.ctx, nil, erc1967.NewGetImplementationRequest(s.contract))
	s.Require().NoError(err)
	s.Require().True(implementation.Equal(s.implementation))
	root, err := s.resolver.HasRootRoles(s.ctx, nil, enhancedaccesscontrol.NewRootRolesRequest(s.contract, s.rootRoles, s.from))
	s.Require().NoError(err)
	s.Require().True(root)
	namer, err := s.resolver.IsContractNamer(s.ctx, nil, NewNamerRequest(s.contract, s.from))
	s.Require().NoError(err)
	s.Require().False(namer, "initialize did not grant ROLE_CAN_NAME")
	feature, err := s.resolver.SupportsFeature(s.ctx, nil, NewFeatureRequest(s.contract, ResolveMulticallFeature()))
	s.Require().NoError(err)
	s.Require().True(feature)
	feature, err = s.resolver.SupportsFeature(s.ctx, nil, NewFeatureRequest(s.contract, [4]byte{0x86, 0xfb, 0x8d, 0xa8}))
	s.Require().NoError(err)
	s.Require().False(feature)
	upgradable, err := s.resolver.CanUpgradeFrom(s.ctx, nil, NewUpgradeFromRequest(s.contract, s.stranger))
	s.Require().NoError(err)
	s.Require().True(upgradable)
	version, err := s.resolver.UpgradeInterfaceVersion(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	s.Require().Equal("5.0.0", version)
	uuid, err := s.resolver.ProxiableUUID(s.ctx, nil, NewContractRequest(s.implementation))
	s.Require().NoError(err)
	s.Require().Equal("0x360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc", uuid.String())
	_, err = s.resolver.ProxiableUUID(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().ErrorIs(err, erc1967.ErrUUPSUnauthorizedCallContext)

	count, err := s.resolver.GetRecordCount(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	s.Require().Equal(int64(1), count.Int64())
	record, err := s.resolver.GetRecordID(s.ctx, nil, NewNodeRequest(s.contract, s.node))
	s.Require().NoError(err)
	s.Require().Equal(int64(1), record.Int64())
	text, err := s.resolver.Text(s.ctx, nil, NewKeyRequest(s.contract, s.name, "url"))
	s.Require().NoError(err)
	s.Require().Equal("https://evmkit.dev", text)

	s.T().Logf("PermissionedResolver Test01DeployedProxyReportsItsSurface Result")
	s.T().Logf("\tproxy %s -> %s: 17 interfaces, root roles 0x%x, record %s for %s, url %q", s.contract, implementation, s.rootRoles, record, s.node, text)
}

func (s *PermissionedResolverSuite) Test02AddressesFallBackToTheDefaultEVMAddress() {
	signed, err := s.resolver.SetAddress(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetAddressRequest(s.contract, s.name, 60, s.from.Bytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setAddress reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	updated, err := ExtractAddressesUpdated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(updated, 1)
	s.Require().Equal(int64(1), updated[0].RecordID.Int64())
	s.Require().Equal(int64(60), updated[0].CoinType.Int64())
	s.Require().Equal(s.from.Bytes(), updated[0].Address)

	addr, err := s.resolver.Addr(s.ctx, nil, NewNameRequest(s.contract, s.name))
	s.Require().NoError(err)
	s.Require().True(addr.Equal(s.from))
	address, err := s.resolver.Address(s.ctx, nil, NewCoinRequest(s.contract, s.name, 60))
	s.Require().NoError(err)
	s.Require().Equal(s.from.Bytes(), address)
	has, err := s.resolver.HasAddr(s.ctx, nil, NewCoinRequest(s.contract, s.name, 60))
	s.Require().NoError(err)
	s.Require().True(has)
	optimism, err := s.resolver.Address(s.ctx, nil, NewCoinRequest(s.contract, s.name, 0x8000000a))
	s.Require().NoError(err)
	s.Require().Empty(optimism)

	signed, err = s.resolver.SetAddress(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetAddressRequest(s.contract, s.name, 0x80000000, s.delegate.Bytes()))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setAddress default reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	optimism, err = s.resolver.Address(s.ctx, nil, NewCoinRequest(s.contract, s.name, 0x8000000a))
	s.Require().NoError(err)
	s.Require().Equal(s.delegate.Bytes(), optimism)
	has, err = s.resolver.HasAddr(s.ctx, nil, NewCoinRequest(s.contract, s.name, 0x8000000a))
	s.Require().NoError(err)
	s.Require().False(has, "hasAddr ignores the default")
	bitcoin, err := s.resolver.Address(s.ctx, nil, NewCoinRequest(s.contract, s.name, 0))
	s.Require().NoError(err)
	s.Require().Empty(bitcoin, "non-EVM coin types never fall back")
	addr, err = s.resolver.Addr(s.ctx, nil, NewNameRequest(s.contract, s.name))
	s.Require().NoError(err)
	s.Require().True(addr.Equal(s.from), "an explicit coin 60 beats the default")

	s.T().Logf("PermissionedResolver Test02AddressesFallBackToTheDefaultEVMAddress Result")
	s.T().Logf("\taddr %s, optimism falls back to default %s (tx %s)", addr, types.NewAddressFromBytes(optimism), hash)
}

func (s *PermissionedResolverSuite) Test03MulticallWritesEveryProfile() {
	setText, err := EncodeSetText(s.name, "description", "go-evmkit live suite")
	s.Require().NoError(err)
	setData, err := EncodeSetData(s.name, "avatar", []byte{0xca, 0xfe})
	s.Require().NoError(err)
	setContenthash, err := EncodeSetContenthash(s.name, []byte{0xe3, 0x01, 0x01, 0x70, 0x12, 0x20})
	s.Require().NoError(err)
	setName, err := EncodeSetName(s.name, s.prefix+".eth")
	s.Require().NoError(err)
	setABI, err := EncodeSetABI(s.name, 4, []byte(`[{"type":"function","name":"f"}]`))
	s.Require().NoError(err)
	setInterface, err := EncodeSetInterface(s.name, erc165.InterfaceID{0x12, 0x34, 0x56, 0x78}, s.delegate)
	s.Require().NoError(err)
	calls := [][]byte{setText, setData, setContenthash, setName, setABI, setInterface}

	simulated, err := s.resolver.CallMulticall(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewMulticallRequest(s.contract, calls))
	s.Require().NoError(err)
	s.Require().Len(simulated, 6)
	for _, result := range simulated {
		s.Require().Empty(result)
	}

	signed, err := s.resolver.Multicall(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewMulticallRequest(s.contract, calls))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "multicall reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	texts, err := ExtractTextsUpdated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(texts, 1)
	s.Require().Equal("description", texts[0].Key)
	data, err := ExtractDataUpdated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(data, 1)
	s.Require().Equal(core.Keccak256([]byte("avatar")).String(), data[0].KeyHash.String())
	s.Require().Equal([]byte{0xca, 0xfe}, data[0].Value)
	hashes, err := ExtractContenthashesUpdated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(hashes, 1)
	names, err := ExtractNamesUpdated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(names, 1)
	s.Require().Equal(s.prefix+".eth", names[0].PrimaryName)
	abis, err := ExtractABIsUpdated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(abis, 1)
	s.Require().Equal(int64(4), abis[0].ContentType.Int64())
	interfaces, err := ExtractInterfacesUpdated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(interfaces, 1)
	s.Require().Equal(erc165.InterfaceID{0x12, 0x34, 0x56, 0x78}, interfaces[0].InterfaceID)
	s.Require().True(interfaces[0].Implementer.Equal(s.delegate))
	for _, recordID := range []*big.Int{texts[0].RecordID, data[0].RecordID, hashes[0].RecordID, names[0].RecordID, abis[0].RecordID, interfaces[0].RecordID} {
		s.Require().Equal(int64(1), recordID.Int64())
	}

	textCall, err := eip634.EncodeText(s.node, "description")
	s.Require().NoError(err)
	nameCall, err := eip181.EncodeName(s.node)
	s.Require().NoError(err)
	contenthashCall, err := eip1577.EncodeContenthash(s.node)
	s.Require().NoError(err)
	abiCall, err := eip205.EncodeABI(s.node, 7)
	s.Require().NoError(err)
	results, err := s.resolver.ResolveMulticall(s.ctx, nil, NewResolveMulticallRequest(s.contract, s.name, [][]byte{textCall, nameCall, contenthashCall, abiCall}))
	s.Require().NoError(err)
	s.Require().Len(results, 4)
	description, err := eip634.DecodeText(results[0])
	s.Require().NoError(err)
	s.Require().Equal("go-evmkit live suite", description)
	primary, err := eip181.DecodeName(results[1])
	s.Require().NoError(err)
	s.Require().Equal(s.prefix+".eth", primary)
	contenthash, err := eip1577.DecodeContenthash(results[2])
	s.Require().NoError(err)
	s.Require().Equal([]byte{0xe3, 0x01, 0x01, 0x70, 0x12, 0x20}, contenthash)
	contentType, abiData, err := eip205.DecodeABI(results[3])
	s.Require().NoError(err)
	s.Require().Equal(int64(4), contentType.Int64())
	s.Require().Equal(`[{"type":"function","name":"f"}]`, string(abiData))

	avatar, err := s.resolver.Data(s.ctx, nil, NewKeyRequest(s.contract, s.name, "avatar"))
	s.Require().NoError(err)
	s.Require().Equal([]byte{0xca, 0xfe}, avatar)
	name, err := s.resolver.Name(s.ctx, nil, NewNameRequest(s.contract, s.name))
	s.Require().NoError(err)
	s.Require().Equal(s.prefix+".eth", name)
	record, err := s.resolver.ABI(s.ctx, nil, NewContentTypesRequest(s.contract, s.name, 3))
	s.Require().NoError(err)
	s.Require().Zero(record.ContentType.Sign(), "no ABI under content types 1|2")
	s.Require().Empty(record.Data)
	implementer, err := s.resolver.InterfaceImplementer(s.ctx, nil, NewInterfaceRequest(s.contract, s.name, erc165.InterfaceID{0x12, 0x34, 0x56, 0x78}))
	s.Require().NoError(err)
	s.Require().True(implementer.Equal(s.delegate))

	s.T().Logf("PermissionedResolver Test03MulticallWritesEveryProfile Result")
	s.T().Logf("\t6 setters in one multicall (tx %s): name %q, abi type %s, contenthash 0x%x", hash, primary, contentType, contenthash)
}

func (s *PermissionedResolverSuite) Test04InterfaceImplementerFallsBackToAnERC165Addr() {
	name, err := universalresolver.EncodeName(s.prefix + "-erc165.eth")
	s.Require().NoError(err)

	signed, err := s.resolver.SetAddress(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetAddressRequest(s.contract, name, 60, s.contract.Bytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setAddress reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	links, err := ExtractLinks(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(links, 1, "a new name gets a new record")
	s.Require().Equal(int64(2), links[0].RecordID.Int64())

	implementer, err := s.resolver.InterfaceImplementer(s.ctx, nil, NewInterfaceRequest(s.contract, name, IPermissionedResolverID))
	s.Require().NoError(err)
	s.Require().True(implementer.Equal(s.contract))
	implementer, err = s.resolver.InterfaceImplementer(s.ctx, nil, NewInterfaceRequest(s.contract, name, erc165.InterfaceID{0xff, 0xff, 0xff, 0xff}))
	s.Require().NoError(err)
	s.Require().True(implementer.Equal(types.ZeroAddress()))
	implementer, err = s.resolver.InterfaceImplementer(s.ctx, nil, NewInterfaceRequest(s.contract, s.name, IPermissionedResolverID))
	s.Require().NoError(err)
	s.Require().True(implementer.Equal(types.ZeroAddress()), "an EOA addr never implements")

	s.T().Logf("PermissionedResolver Test04InterfaceImplementerFallsBackToAnERC165Addr Result")
	s.T().Logf("\trecord %s addr %s implements IPermissionedResolver via ERC-165 (tx %s)", links[0].RecordID, s.contract, hash)
}

func (s *PermissionedResolverSuite) Test05SettersRejectInvalidInputs() {
	signed, err := s.resolver.SetABI(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetABIRequest(s.contract, s.name, 3, []byte("{}")))
	s.Require().ErrorIs(err, ErrInvalidContentType)
	s.Require().Nil(signed)
	contentType, ok := errors.AsType[*InvalidContentTypeError](err)
	s.Require().True(ok)
	s.Require().Equal(int64(3), contentType.ContentType.Int64())

	_, err = s.resolver.SetABI(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetABIRequest(s.contract, s.name, 0, []byte("{}")))
	s.Require().ErrorIs(err, ErrInvalidContentType)

	_, err = s.resolver.SetAddress(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetAddressRequest(s.contract, s.name, 60, []byte{0x11}))
	s.Require().ErrorIs(err, ErrInvalidEVMAddress)
	evm, ok := errors.AsType[*BytesError](err)
	s.Require().True(ok)
	s.Require().Equal([]byte{0x11}, evm.Value)

	bitcoin, err := EncodeSetAddress(s.name, 0, []byte{0x11})
	s.Require().NoError(err)
	_, err = s.resolver.CallMulticall(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewMulticallRequest(s.contract, [][]byte{bitcoin}))
	s.Require().NoError(err, "non-EVM coin types take any length")

	_, err = s.resolver.SetText(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetTextRequest(s.contract, []byte{0x03, 'e', 't', 'h'}, "url", "x"))
	s.Require().ErrorIs(err, ErrDNSDecodingFailed)

	_, err = s.resolver.LinkToRecord(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewLinkToRecordRequest(s.contract, s.linkName, big.NewInt(99)))
	s.Require().ErrorIs(err, ErrInvalidRecord)
	_, err = s.resolver.LinkToNode(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewLinkToNodeRequest(s.contract, s.name, s.linkNode))
	s.Require().ErrorIs(err, ErrInvalidRecord, "an unknown target node has no record")

	setText, err := EncodeSetText(s.name, "url", "x")
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.stranger), s.contract, setText)
	s.Require().ErrorIs(MapRevertError(err), enhancedaccesscontrol.ErrUnauthorizedAccountRoles)

	s.T().Logf("PermissionedResolver Test05SettersRejectInvalidInputs Result")
	s.T().Logf("\tcontent types 3 and 0, 1-byte EVM address, malformed name, record 99, unknown node and a stranger setter all revert")
}

func (s *PermissionedResolverSuite) Test06LinksShareAndUnlinkFallsBackToTheDefault() {
	signed, err := s.resolver.LinkToNode(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewLinkToNodeRequest(s.contract, s.linkName, s.node))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "linkToNode reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	links, err := ExtractLinks(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(links, 1)
	s.Require().Equal(int64(1), links[0].RecordID.Int64())
	s.Require().True(links[0].Node.Equal(s.linkNode))
	s.Require().Equal(s.linkName, links[0].Name)

	record, err := s.resolver.GetRecordID(s.ctx, nil, NewNodeRequest(s.contract, s.linkNode))
	s.Require().NoError(err)
	s.Require().Equal(int64(1), record.Int64())
	text, err := s.resolver.Text(s.ctx, nil, NewKeyRequest(s.contract, s.linkName, "url"))
	s.Require().NoError(err)
	s.Require().Equal("https://evmkit.dev", text)

	signed, err = s.resolver.SetText(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetTextRequest(s.contract, []byte{0}, "url", "https://default.evmkit.dev"))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setText on the root reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	links, err = ExtractLinks(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(links, 1)
	s.Require().Zero(links[0].Node.Big().Sign(), "the root node holds the default record")
	defaultRecord := links[0].RecordID

	signed, err = s.resolver.LinkToRecord(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewLinkToRecordRequest(s.contract, s.linkName, big.NewInt(0)))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "linkToRecord reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	links, err = ExtractLinks(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(links, 1)
	s.Require().Zero(links[0].RecordID.Sign())

	record, err = s.resolver.GetRecordID(s.ctx, nil, NewNodeRequest(s.contract, s.linkNode))
	s.Require().NoError(err)
	s.Require().Zero(record.Sign())
	text, err = s.resolver.Text(s.ctx, nil, NewKeyRequest(s.contract, s.linkName, "url"))
	s.Require().NoError(err)
	s.Require().Equal("https://default.evmkit.dev", text)
	text, err = s.resolver.Text(s.ctx, nil, NewKeyRequest(s.contract, s.name, "url"))
	s.Require().NoError(err)
	s.Require().Equal("https://evmkit.dev", text)

	s.T().Logf("PermissionedResolver Test06LinksShareAndUnlinkFallsBackToTheDefault Result")
	s.T().Logf("\t%s.link shared record 1, then unlinked onto default record %s %q (tx %s)", s.prefix, defaultRecord, text, hash)
}

func (s *PermissionedResolverSuite) Test07GrantSetterRolesScopesToOneKey() {
	setter, err := EncodeSetText(s.name, "url", "")
	s.Require().NoError(err)
	roles, err := s.resolver.DecodeSetter(s.ctx, nil, NewSetterRequest(s.contract, setter))
	s.Require().NoError(err)
	s.Require().Equal([]byte("url"), roles.Arg)
	s.Require().Zero(roles.Resource.Cmp(KeyResource("url")))
	s.Require().Zero(roles.RoleBitmap.Cmp(enhancedaccesscontrol.MustRoleBitmap(RoleSetText)))
	nameSetter, err := EncodeSetName(s.name, "x")
	s.Require().NoError(err)
	_, err = s.resolver.DecodeSetter(s.ctx, nil, NewSetterRequest(s.contract, nameSetter))
	s.Require().ErrorIs(err, ErrUnsupportedResolverProfile)
	_, err = s.resolver.CallGrantRoles(s.ctx, bind.NewCallOptions().WithFrom(s.from), enhancedaccesscontrol.NewRolesRequest(s.contract, roles.Resource, roles.RoleBitmap, s.delegate))
	s.Require().ErrorIs(err, enhancedaccesscontrol.ErrCannotGrantRoles)

	changed, err := s.resolver.CallGrantSetterRoles(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewGrantSetterRolesRequest(s.contract, setter, s.delegate))
	s.Require().NoError(err)
	s.Require().True(changed)
	signed, err := s.resolver.GrantSetterRoles(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewGrantSetterRolesRequest(s.contract, setter, s.delegate))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "grantSetterRoles reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	arguments, err := ExtractResourceArguments(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(arguments, 1)
	s.Require().Zero(arguments[0].Resource.Cmp(roles.Resource))
	s.Require().Equal([]byte("url"), arguments[0].Arg)
	changes, err := enhancedaccesscontrol.ExtractRolesChanged(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(changes, 1)
	s.Require().Zero(changes[0].Resource.Cmp(roles.Resource))
	s.Require().True(changes[0].Account.Equal(s.delegate))
	s.Require().Zero(changes[0].OldRoleBitmap.Sign())
	s.Require().Zero(changes[0].NewRoleBitmap.Cmp(roles.RoleBitmap))

	granted, err := s.resolver.Roles(s.ctx, nil, enhancedaccesscontrol.NewAccountRequest(s.contract, roles.Resource, s.delegate))
	s.Require().NoError(err)
	s.Require().Zero(granted.Cmp(roles.RoleBitmap))
	changed, err = s.resolver.CallGrantSetterRoles(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewGrantSetterRolesRequest(s.contract, setter, s.delegate))
	s.Require().NoError(err)
	s.Require().False(changed, "a repeated grant changes nothing")

	setURL, err := EncodeSetText(s.name, "url", "https://delegate.evmkit.dev")
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.delegate), s.contract, setURL)
	s.Require().NoError(err, "the delegate may set the url key")
	setDescription, err := EncodeSetText(s.name, "description", "x")
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.delegate), s.contract, setDescription)
	unauthorized := MapRevertError(err)
	s.Require().ErrorIs(unauthorized, enhancedaccesscontrol.ErrUnauthorizedAccountRoles)
	denied, ok := errors.AsType[*enhancedaccesscontrol.AccountRolesError](unauthorized)
	s.Require().True(ok)
	s.Require().Zero(denied.Resource.Cmp(KeyResource("description")))

	s.T().Logf("PermissionedResolver Test07GrantSetterRolesScopesToOneKey Result")
	s.T().Logf("\tdelegate %s holds 0x%x on resource 0x%x (url) only (tx %s)", s.delegate, granted, roles.Resource, hash)
}

func (s *PermissionedResolverSuite) Test08ResolveReportsPerCallErrors() {
	textCall, err := eip634.EncodeText(s.node, "url")
	s.Require().NoError(err)
	unsupported := append([]byte{0x12, 0x34, 0x56, 0x78}, s.node.Bytes()...)
	results, err := s.resolver.ResolveMulticall(s.ctx, nil, NewResolveMulticallRequest(s.contract, s.name, [][]byte{textCall, unsupported}))
	s.Require().NoError(err)
	s.Require().Len(results, 2)
	url, err := eip634.DecodeText(results[0])
	s.Require().NoError(err)
	s.Require().Equal("https://evmkit.dev", url)
	profile, ok := errors.AsType[*UnsupportedProfileError](DecodeError(results[1]))
	s.Require().True(ok)
	s.Require().Equal([4]byte{0x12, 0x34, 0x56, 0x78}, profile.Selector)

	_, err = s.resolver.Resolve(s.ctx, nil, NewResolveRequest(s.contract, s.name, unsupported))
	s.Require().ErrorIs(err, ErrUnsupportedResolverProfile)
	_, err = s.resolver.Resolve(s.ctx, nil, NewResolveRequest(s.contract, []byte{0x01}, textCall))
	s.Require().ErrorIs(err, ErrDNSDecodingFailed)
	raw, err := s.resolver.Resolve(s.ctx, nil, NewResolveRequest(s.contract, s.name, textCall))
	s.Require().NoError(err)
	s.Require().Equal(results[0], raw)

	setNote, err := EncodeSetText(s.name, "note", "multicallWithNodeCheck ignores its node")
	s.Require().NoError(err)
	signed, err := s.resolver.MulticallWithNodeCheck(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewMulticallWithNodeCheckRequest(s.contract, s.linkNode, [][]byte{setNote}))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "multicallWithNodeCheck reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	texts, err := ExtractTextsUpdated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(texts, 1)
	s.Require().Equal(int64(1), texts[0].RecordID.Int64())
	note, err := s.resolver.Text(s.ctx, nil, NewKeyRequest(s.contract, s.name, "note"))
	s.Require().NoError(err)
	s.Require().Equal("multicallWithNodeCheck ignores its node", note)

	s.T().Logf("PermissionedResolver Test08ResolveReportsPerCallErrors Result")
	s.T().Logf("\tresolve(multicall) returned %q and UnsupportedResolverProfile(0x%x); note %q (tx %s)", url, profile.Selector, note, hash)
}

func (s *PermissionedResolverSuite) Test09UpgradeKeepsRecords() {
	_, err := s.resolver.UpgradeToAndCall(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc1967.NewUpgradeToAndCallRequest(s.contract, s.contract, nil))
	s.Require().ErrorIs(err, erc1967.ErrInvalidImplementation, "the proxy's own proxiableUUID reverts, so it is no UUPS implementation")
	upgrade, err := erc1967.EncodeUpgradeToAndCall(s.implementation, nil)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.stranger), s.contract, upgrade)
	s.Require().ErrorIs(MapRevertError(err), enhancedaccesscontrol.ErrUnauthorizedAccountRoles)

	signed, err := s.resolver.UpgradeToAndCall(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc1967.NewUpgradeToAndCallRequest(s.contract, s.implementation, nil))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "upgradeToAndCall reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	upgraded, err := erc1967.ExtractUpgraded(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(upgraded, 1)
	s.Require().True(upgraded[0].Implementation.Equal(s.implementation))

	batched, err := s.resolver.CallMulticall(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewMulticallRequest(s.contract, [][]byte{upgrade}))
	s.Require().NoError(err, "multicall delegatecalls back through the proxy, so an upgrade inside it passes onlyProxy")
	s.Require().Len(batched, 1)
	_, err = s.resolver.Initialize(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewInitializeRequest(s.contract, nil, nil))
	s.Require().ErrorIs(err, ErrInvalidInitialization)

	count, err := s.resolver.GetRecordCount(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	s.Require().Equal(int64(3), count.Int64())
	addr, err := s.resolver.Addr(s.ctx, nil, NewNameRequest(s.contract, s.name))
	s.Require().NoError(err)
	s.Require().True(addr.Equal(s.from))
	text, err := s.resolver.Text(s.ctx, nil, NewKeyRequest(s.contract, s.name, "url"))
	s.Require().NoError(err)
	s.Require().Equal("https://evmkit.dev", text)

	s.T().Logf("PermissionedResolver Test09UpgradeKeepsRecords Result")
	s.T().Logf("\tre-upgraded to %s (tx %s); %s records, addr %s, url %q survive", s.implementation, hash, count, addr, text)
}
