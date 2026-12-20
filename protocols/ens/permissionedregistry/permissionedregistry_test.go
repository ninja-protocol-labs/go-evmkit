package permissionedregistry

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
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/ethregistrar"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1155"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type PermissionedRegistrySuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	ETHRegistrarHex     string
	RegistryByteCode    string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration

	ctx    context.Context
	cancel context.CancelFunc

	client        rpc.Client
	registry      *PermissionedRegistry
	key           *types.PrivateKey
	from          *types.Address
	ethRegistry   *types.Address
	labelStore    *types.Address
	contract      *types.Address
	deployReceipt *core.Receipt
	rootRoles     *big.Int
	registration  *big.Int
	resolver      *types.Address
	recipient     *types.Address
	delegate      *types.Address
	stranger      *types.Address
	prefix        string
	expiry        uint64
	tokenA        *big.Int
	resourceA     *big.Int
	tokenB        *big.Int
	totalFee      *big.Int
}

func TestPermissionedRegistrySuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.ENS.ETHRegistrar == "" {
		t.Skip("testenv: no ENSv2 ETHRegistrar configured for this network")
	}

	suite.Run(t, &PermissionedRegistrySuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		ETHRegistrarHex:     c.Addresses.Protocol.ENS.ETHRegistrar,
		RegistryByteCode:    testenv.PermissionedRegistryByteCodeHex,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             15 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
	})
}

func (s *PermissionedRegistrySuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.registry = New(s.client)
	s.totalFee = big.NewInt(0)
	s.stranger = types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	s.rootRoles = enhancedaccesscontrol.MustRoleBitmap(RoleRegistrar, RoleRegisterReserved, RoleSetParent, RoleUnregister, RoleUnregisterAdmin, RoleRenew, RoleSetURI, RoleCanName)
	s.registration = enhancedaccesscontrol.MustRoleBitmap(RoleSetSubregistry, RoleSetResolver, RoleSetSubregistryAdmin, RoleSetResolverAdmin, RoleCanTransferAdmin)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	s.ethRegistry, err = ethregistrar.New(s.client).ETHRegistry(s.ctx, nil, ethregistrar.NewContractRequest(types.MustNewAddressFromHex(s.ETHRegistrarHex)))
	s.Require().NoError(err)
	s.labelStore, err = s.registry.LabelStore(s.ctx, nil, NewContractRequest(s.ethRegistry))
	s.Require().NoError(err)

	random := make([]byte, 6)
	_, err = rand.Read(random)
	s.Require().NoError(err)
	s.prefix = fmt.Sprintf("evmkit-reg-%x", random)
	s.resolver = types.NewAddressFromBytes(core.Keccak256([]byte(s.prefix + "/resolver")).Bytes()[12:])
	s.recipient = types.NewAddressFromBytes(core.Keccak256([]byte(s.prefix + "/recipient")).Bytes()[12:])
	s.delegate = types.NewAddressFromBytes(core.Keccak256([]byte(s.prefix + "/delegate")).Bytes()[12:])

	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &latest)))
	now := latest.Timestamp
	s.expiry = now + 365*24*60*60

	code, err := encoding.Hex.Decode(s.RegistryByteCode)
	s.Require().NoError(err)
	deployment := deploy.NewContractDeployment(code, abi.NewTypes(abi.Address, abi.Address, abi.Uint256), []any{s.labelStore, s.from, s.rootRoles})
	signed, err := deploy.NewCreateDeployer(s.client).Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreateRequest(deployment))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	s.deployReceipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(s.deployReceipt.Status, "registry deploy reverted")
	s.Require().NotNil(s.deployReceipt.ContractAddress)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(s.deployReceipt.EffectiveGasPrice, new(big.Int).SetUint64(s.deployReceipt.GasUsed)))
	s.contract = s.deployReceipt.ContractAddress

	s.T().Logf("SetupSuite: registry %s (tx %s), label store %s, ETH registry %s, actor %s, labels %s-*", s.contract, hash, s.labelStore, s.ethRegistry, s.from, s.prefix)
}

func (s *PermissionedRegistrySuite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("PermissionedRegistrySuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *PermissionedRegistrySuite) Test01DeployedRegistryReportsItsSurface() {
	for _, id := range []erc165.InterfaceID{IRegistryID, IPermissionedRegistryID, IStandardRegistryID, IUnsafeTransferableID, IContractNamerID, ITokenizedRegistryID, ITemporalRegistryID, IOwnedRegistryID, IERC1155SingletonID, IERC1155MetadataURIID, enhancedaccesscontrol.IEnhancedAccessControlID, {0xd9, 0xb6, 0x7a, 0x26}, {0x01, 0xff, 0xc9, 0xa7}} {
		ok, err := s.registry.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, id))
		s.Require().NoError(err)
		s.Require().True(ok, "0x%x", id)
	}
	ok, err := s.registry.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, erc165.InterfaceID{0xff, 0xff, 0xff, 0xff}))
	s.Require().NoError(err)
	s.Require().False(ok)

	created, err := ExtractRegistriesCreated(s.deployReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(created, 1)
	s.Require().True(created[0].Contract.Equal(s.contract))
	changes, err := enhancedaccesscontrol.ExtractRolesChanged(s.deployReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(changes, 1)
	s.Require().Zero(changes[0].Resource.Sign())
	s.Require().True(changes[0].Account.Equal(s.from))
	s.Require().Zero(changes[0].NewRoleBitmap.Cmp(s.rootRoles))

	store, err := s.registry.LabelStore(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	s.Require().True(store.Equal(s.labelStore))
	root, err := s.registry.HasRootRoles(s.ctx, nil, enhancedaccesscontrol.NewRootRolesRequest(s.contract, s.rootRoles, s.from))
	s.Require().NoError(err)
	s.Require().True(root)
	emancipated, err := s.registry.IsEmancipated(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	s.Require().False(emancipated, "a root ROLE_UNREGISTER overrides token owners")
	namer, err := s.registry.IsContractNamer(s.ctx, nil, NewNamerRequest(s.contract, s.from))
	s.Require().NoError(err)
	s.Require().True(namer)
	namer, err = s.registry.IsContractNamer(s.ctx, nil, NewNamerRequest(s.contract, s.stranger))
	s.Require().NoError(err)
	s.Require().False(namer)
	parent, err := s.registry.GetParent(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	s.Require().True(parent.Registry.Equal(types.ZeroAddress()))
	s.Require().Empty(parent.Label)

	s.T().Logf("PermissionedRegistry Test01DeployedRegistryReportsItsSurface Result")
	s.T().Logf("\tregistry %s: 13 interfaces, root roles 0x%x, emancipated %v, label store %s", s.contract, s.rootRoles, emancipated, store)
}

func (s *PermissionedRegistrySuite) Test02RealETHRegistryReads() {
	emancipated, err := s.registry.IsEmancipated(s.ctx, nil, NewContractRequest(s.ethRegistry))
	s.Require().NoError(err)
	s.Require().True(emancipated)
	parent, err := s.registry.GetParent(s.ctx, nil, NewContractRequest(s.ethRegistry))
	s.Require().NoError(err)
	s.Require().Equal("eth", parent.Label)
	s.Require().False(parent.Registry.Equal(types.ZeroAddress()))
	uri, err := s.registry.GetURI(s.ctx, nil, NewContractRequest(s.ethRegistry))
	s.Require().NoError(err)
	s.Require().False(uri.Renderer.Equal(types.ZeroAddress()), "the ETH registry renders metadata URIs")
	rendered, err := s.registry.URI(s.ctx, nil, erc1155.NewURIRequest(s.ethRegistry, big.NewInt(1)))
	s.Require().NoError(err)
	s.Require().True(strings.HasPrefix(rendered, "https://"), rendered)

	label := s.prefix + "-unknown"
	status, err := s.registry.GetStatus(s.ctx, nil, NewIDRequest(s.ethRegistry, new(big.Int).SetBytes(core.Keccak256([]byte(label)).Bytes())))
	s.Require().NoError(err)
	s.Require().Equal(StatusAvailable, status)
	expiry, err := s.registry.FindExpiry(s.ctx, nil, NewLabelRequest(s.ethRegistry, label))
	s.Require().NoError(err)
	s.Require().Zero(expiry)
	owner, err := s.registry.FindOwner(s.ctx, nil, NewLabelRequest(s.ethRegistry, label))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(types.ZeroAddress()))

	s.T().Logf("PermissionedRegistry Test02RealETHRegistryReads Result")
	s.T().Logf("\tETH registry %s: parent %s %q, renderer %s, uri(1) %s, %s.eth %s", s.ethRegistry, parent.Registry, parent.Label, uri.Renderer, rendered, label, status)
}

func (s *PermissionedRegistrySuite) Test03RootSetsParentAndURI() {
	signed, err := s.registry.SetParent(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetParentRequest(s.contract, s.ethRegistry, s.prefix))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setParent reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	parents, err := ExtractParentsUpdated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(parents, 1)
	s.Require().True(parents[0].Parent.Equal(s.ethRegistry))
	s.Require().Equal(s.prefix, parents[0].Label)
	s.Require().True(parents[0].Sender.Equal(s.from))

	signed, err = s.registry.SetURI(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetURIRequest(s.contract, "https://evmkit.invalid/{id}.json", types.ZeroAddress()))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setURI reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	uris, err := ExtractURIsUpdated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(uris, 1)
	s.Require().Equal("https://evmkit.invalid/{id}.json", uris[0].URI)
	s.Require().True(uris[0].Renderer.Equal(types.ZeroAddress()))

	parent, err := s.registry.GetParent(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	s.Require().True(parent.Registry.Equal(s.ethRegistry))
	s.Require().Equal(s.prefix, parent.Label)
	config, err := s.registry.GetURI(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	s.Require().Equal("https://evmkit.invalid/{id}.json", config.URI)
	rendered, err := s.registry.URI(s.ctx, nil, erc1155.NewURIRequest(s.contract, big.NewInt(7)))
	s.Require().NoError(err)
	s.Require().Equal("https://evmkit.invalid/{id}.json", rendered)

	s.T().Logf("PermissionedRegistry Test03RootSetsParentAndURI Result")
	s.T().Logf("\tparent %s %q, uri %q (tx %s)", parent.Registry, parent.Label, config.URI, hash)
}

func (s *PermissionedRegistrySuite) Test04RegisterMintsATokenWithRoles() {
	label := s.prefix + "-a"
	req := NewRegisterRequest(s.contract, label, s.from, types.ZeroAddress(), s.resolver, s.registration, s.expiry)
	simulated, err := s.registry.CallRegister(s.ctx, bind.NewCallOptions().WithFrom(s.from), req)
	s.Require().NoError(err)

	signed, err := s.registry.Register(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "register reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	registered, err := ExtractLabelsRegistered(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(registered, 1)
	s.Require().True(registered[0].Contract.Equal(s.contract))
	s.Require().Zero(registered[0].TokenID.Cmp(simulated))
	s.Require().Equal(core.Keccak256([]byte(label)).String(), registered[0].LabelHash.String())
	s.Require().Equal(label, registered[0].Label)
	s.Require().True(registered[0].Owner.Equal(s.from))
	s.Require().Equal(s.expiry, registered[0].Expiry)
	s.Require().True(registered[0].Sender.Equal(s.from))
	resources, err := ExtractTokenResources(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(resources, 1)
	resolvers, err := ExtractResolversUpdated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(resolvers, 1)
	s.Require().True(resolvers[0].Resolver.Equal(s.resolver))
	subregistries, err := ExtractSubregistriesUpdated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(subregistries, "a zero subregistry emits nothing")
	transfers, err := erc1155.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.Equal(types.ZeroAddress()))
	s.Require().True(transfers[0].To.Equal(s.from))
	s.Require().Zero(transfers[0].Id.Cmp(simulated))
	changes, err := enhancedaccesscontrol.ExtractRolesChanged(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(changes, 1)
	s.Require().Zero(changes[0].Resource.Cmp(resources[0].Resource))
	s.Require().Zero(changes[0].NewRoleBitmap.Cmp(s.registration))
	s.tokenA = registered[0].TokenID
	s.resourceA = resources[0].Resource

	state, err := s.registry.GetState(s.ctx, nil, NewIDRequest(s.contract, s.tokenA))
	s.Require().NoError(err)
	s.Require().Equal(StatusRegistered, state.Status)
	s.Require().Equal(s.expiry, state.Expiry)
	s.Require().True(state.LatestOwner.Equal(s.from))
	s.Require().Zero(state.TokenID.Cmp(s.tokenA))
	s.Require().Zero(state.Resource.Cmp(s.resourceA))
	labelID := new(big.Int).SetBytes(core.Keccak256([]byte(label)).Bytes())
	for _, id := range []*big.Int{labelID, s.tokenA, s.resourceA} {
		tokenID, err := s.registry.GetTokenID(s.ctx, nil, NewIDRequest(s.contract, id))
		s.Require().NoError(err)
		s.Require().Zero(tokenID.Cmp(s.tokenA))
		resource, err := s.registry.GetResource(s.ctx, nil, NewIDRequest(s.contract, id))
		s.Require().NoError(err)
		s.Require().Zero(resource.Cmp(s.resourceA))
		expiry, err := s.registry.GetExpiry(s.ctx, nil, NewIDRequest(s.contract, id))
		s.Require().NoError(err)
		s.Require().Equal(s.expiry, expiry)
		owner, err := s.registry.GetOwner(s.ctx, nil, NewIDRequest(s.contract, id))
		s.Require().NoError(err)
		s.Require().True(owner.Equal(s.from))
	}
	found, err := s.registry.FindTokenID(s.ctx, nil, NewLabelRequest(s.contract, label))
	s.Require().NoError(err)
	s.Require().Zero(found.Cmp(s.tokenA))
	owner, err := s.registry.FindOwner(s.ctx, nil, NewLabelRequest(s.contract, label))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.from))
	expiry, err := s.registry.FindExpiry(s.ctx, nil, NewLabelRequest(s.contract, label))
	s.Require().NoError(err)
	s.Require().Equal(s.expiry, expiry)
	resolver, err := s.registry.GetResolver(s.ctx, nil, NewLabelRequest(s.contract, label))
	s.Require().NoError(err)
	s.Require().True(resolver.Equal(s.resolver))
	holder, err := s.registry.OwnerOf(s.ctx, nil, NewIDRequest(s.contract, s.tokenA))
	s.Require().NoError(err)
	s.Require().True(holder.Equal(s.from))
	balance, err := s.registry.BalanceOf(s.ctx, nil, erc1155.NewBalanceOfRequest(s.contract, s.from, s.tokenA))
	s.Require().NoError(err)
	s.Require().Equal(int64(1), balance.Int64())
	stored, err := s.registry.Roles(s.ctx, nil, enhancedaccesscontrol.NewAccountRequest(s.contract, s.tokenA, s.from))
	s.Require().NoError(err)
	s.Require().Zero(stored.Cmp(s.registration), "roles() resolves the token id to its resource")

	s.T().Logf("PermissionedRegistry Test04RegisterMintsATokenWithRoles Result")
	s.T().Logf("\t%s token %s resource %s, expiry %d, resolver %s (tx %s)", label, s.tokenA, s.resourceA, s.expiry, resolver, hash)
}

func (s *PermissionedRegistrySuite) Test05RegisterRejectsTakenAndInvalidLabels() {
	label := s.prefix + "-a"
	from := bind.NewCallOptions().WithFrom(s.from)

	_, takenErr := s.registry.CallRegister(s.ctx, from, NewRegisterRequest(s.contract, label, s.from, types.ZeroAddress(), types.ZeroAddress(), big.NewInt(0), s.expiry))
	s.Require().ErrorIs(takenErr, ErrLabelAlreadyRegistered)
	_, pastErr := s.registry.CallRegister(s.ctx, from, NewRegisterRequest(s.contract, s.prefix+"-past", s.from, types.ZeroAddress(), types.ZeroAddress(), big.NewInt(0), 1))
	past, ok := errors.AsType[*CannotSetPastExpiryError](pastErr)
	s.Require().True(ok, "%v", pastErr)
	s.Require().Equal(uint64(1), past.Expiry)
	_, reserveErr := s.registry.CallRegister(s.ctx, from, NewRegisterRequest(s.contract, s.prefix+"-past", types.ZeroAddress(), types.ZeroAddress(), types.ZeroAddress(), big.NewInt(0), 0))
	s.Require().ErrorIs(reserveErr, ErrCannotSetPastExpiry, "reserving needs a nonzero expiry")
	_, rolesErr := s.registry.CallRegister(s.ctx, from, NewRegisterRequest(s.contract, s.prefix+"-roles", types.ZeroAddress(), types.ZeroAddress(), types.ZeroAddress(), s.registration, s.expiry))
	s.Require().ErrorIs(rolesErr, enhancedaccesscontrol.ErrCannotGrantRoles, "a reservation cannot carry roles")
	_, longErr := s.registry.CallRegister(s.ctx, from, NewRegisterRequest(s.contract, strings.Repeat("a", 256), s.from, types.ZeroAddress(), types.ZeroAddress(), big.NewInt(0), s.expiry))
	s.Require().ErrorIs(longErr, ErrLabelIsTooLong)
	_, strangerErr := s.registry.CallRegister(s.ctx, bind.NewCallOptions().WithFrom(s.stranger), NewRegisterRequest(s.contract, s.prefix+"-stranger", s.stranger, types.ZeroAddress(), types.ZeroAddress(), big.NewInt(0), s.expiry))
	unauthorized, ok := errors.AsType[*enhancedaccesscontrol.AccountRolesError](strangerErr)
	s.Require().True(ok, "%v", strangerErr)
	s.Require().ErrorIs(unauthorized, enhancedaccesscontrol.ErrUnauthorizedAccountRoles)
	s.Require().Zero(unauthorized.Resource.Sign())
	s.Require().Zero(unauthorized.RoleBitmap.Cmp(enhancedaccesscontrol.MustRoleBitmap(RoleRegistrar)))
	s.Require().True(unauthorized.Account.Equal(s.stranger))

	s.T().Logf("PermissionedRegistry Test05RegisterRejectsTakenAndInvalidLabels Result")
	s.T().Logf("\ttaken: %v", takenErr)
	s.T().Logf("\tpast: %v", past)
	s.T().Logf("\treserve without expiry: %v", reserveErr)
	s.T().Logf("\treservation with roles: %v", rolesErr)
	s.T().Logf("\t256-byte label: %v", longErr)
	s.T().Logf("\tstranger: %v", unauthorized)
}

func (s *PermissionedRegistrySuite) Test06ReserveThenRegisterTheReservation() {
	label := s.prefix + "-b"
	signed, err := s.registry.Register(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRegisterRequest(s.contract, label, types.ZeroAddress(), types.ZeroAddress(), types.ZeroAddress(), big.NewInt(0), s.expiry))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "reserve reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	reserved, err := ExtractLabelsReserved(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(reserved, 1)
	s.Require().Equal(label, reserved[0].Label)
	s.Require().Equal(s.expiry, reserved[0].Expiry)
	transfers, err := erc1155.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(transfers, "a reservation mints nothing")

	status, err := s.registry.GetStatus(s.ctx, nil, NewIDRequest(s.contract, reserved[0].TokenID))
	s.Require().NoError(err)
	s.Require().Equal(StatusReserved, status)
	owner, err := s.registry.FindOwner(s.ctx, nil, NewLabelRequest(s.contract, label))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(types.ZeroAddress()))
	_, againErr := s.registry.CallRegister(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRegisterRequest(s.contract, label, types.ZeroAddress(), types.ZeroAddress(), types.ZeroAddress(), big.NewInt(0), s.expiry))
	s.Require().ErrorIs(againErr, ErrLabelAlreadyReserved)

	signed, err = s.registry.Register(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRegisterRequest(s.contract, label, s.from, types.ZeroAddress(), types.ZeroAddress(), s.registration, 0))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "register reserved reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	registered, err := ExtractLabelsRegistered(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(registered, 1)
	s.Require().Equal(s.expiry, registered[0].Expiry, "expiry 0 keeps the reserved expiry")
	s.Require().Zero(registered[0].TokenID.Cmp(reserved[0].TokenID))
	s.tokenB = registered[0].TokenID

	roles, err := s.registry.Roles(s.ctx, nil, enhancedaccesscontrol.NewAccountRequest(s.contract, s.tokenB, s.from))
	s.Require().NoError(err)
	s.Require().Zero(roles.Cmp(new(big.Int).Or(s.registration, enhancedaccesscontrol.MustRoleBitmap(RoleWasReserved))))
	status, err = s.registry.GetStatus(s.ctx, nil, NewIDRequest(s.contract, s.tokenB))
	s.Require().NoError(err)
	s.Require().Equal(StatusRegistered, status)

	s.T().Logf("PermissionedRegistry Test06ReserveThenRegisterTheReservation Result")
	s.T().Logf("\t%s reserved then registered as token %s with roles 0x%x (tx %s)", label, s.tokenB, roles, hash)
	s.T().Logf("\treserve again: %v", againErr)
}

func (s *PermissionedRegistrySuite) Test07OwnerSetsResolverAndSubregistry() {
	signed, err := s.registry.SetResolver(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetResolverRequest(s.contract, s.tokenA, s.delegate))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setResolver reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	resolvers, err := ExtractResolversUpdated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(resolvers, 1)
	s.Require().Zero(resolvers[0].TokenID.Cmp(s.tokenA))
	s.Require().True(resolvers[0].Resolver.Equal(s.delegate))

	signed, err = s.registry.SetSubregistry(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetSubregistryRequest(s.contract, s.tokenA, s.ethRegistry))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setSubregistry reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	subregistries, err := ExtractSubregistriesUpdated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(subregistries, 1)
	s.Require().True(subregistries[0].Subregistry.Equal(s.ethRegistry))
	s.Require().True(subregistries[0].Sender.Equal(s.from))

	resolver, err := s.registry.GetResolver(s.ctx, nil, NewLabelRequest(s.contract, s.prefix+"-a"))
	s.Require().NoError(err)
	s.Require().True(resolver.Equal(s.delegate))
	subregistry, err := s.registry.GetSubregistry(s.ctx, nil, NewLabelRequest(s.contract, s.prefix+"-a"))
	s.Require().NoError(err)
	s.Require().True(subregistry.Equal(s.ethRegistry))

	unknown := new(big.Int).SetBytes(core.Keccak256([]byte(s.prefix + "-unknown")).Bytes())
	_, expiredErr := s.registry.SetResolver(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetResolverRequest(s.contract, unknown, s.delegate))
	expired, ok := errors.AsType[*LabelExpiredError](expiredErr)
	s.Require().True(ok, "%v", expiredErr)
	s.Require().Zero(expired.TokenID.Cmp(new(big.Int).Xor(unknown, new(big.Int).And(unknown, big.NewInt(0xffffffff)))))

	s.T().Logf("PermissionedRegistry Test07OwnerSetsResolverAndSubregistry Result")
	s.T().Logf("\tresolver %s, subregistry %s (tx %s)", resolver, subregistry, hash)
	s.T().Logf("\tunregistered label: %v", expired)
}

func (s *PermissionedRegistrySuite) Test08RenewExtendsButNeverReduces() {
	newExpiry := s.expiry + 30*24*60*60
	signed, err := s.registry.Renew(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRenewRequest(s.contract, s.tokenA, newExpiry))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "renew reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	expiries, err := ExtractExpiriesUpdated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(expiries, 1)
	s.Require().Zero(expiries[0].TokenID.Cmp(s.tokenA))
	s.Require().Equal(newExpiry, expiries[0].NewExpiry)
	s.Require().True(expiries[0].Sender.Equal(s.from))
	expiry, err := s.registry.GetExpiry(s.ctx, nil, NewIDRequest(s.contract, s.tokenA))
	s.Require().NoError(err)
	s.Require().Equal(newExpiry, expiry)

	_, reduceErr := s.registry.Renew(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRenewRequest(s.contract, s.tokenA, s.expiry))
	reduce, ok := errors.AsType[*CannotReduceExpiryError](reduceErr)
	s.Require().True(ok, "%v", reduceErr)
	s.Require().Equal(newExpiry, reduce.OldExpiry)
	s.Require().Equal(s.expiry, reduce.NewExpiry)
	unknown := new(big.Int).SetBytes(core.Keccak256([]byte(s.prefix + "-unknown")).Bytes())
	_, neverErr := s.registry.Renew(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRenewRequest(s.contract, unknown, newExpiry))
	s.Require().ErrorIs(neverErr, ErrLabelExpired, "a never-registered name cannot be renewed")

	s.T().Logf("PermissionedRegistry Test08RenewExtendsButNeverReduces Result")
	s.T().Logf("\texpiry %d -> %d (tx %s)", s.expiry, newExpiry, hash)
	s.T().Logf("\treduce: %v", reduce)
	s.T().Logf("\tnever registered: %v", neverErr)
}

func (s *PermissionedRegistrySuite) Test09GrantingRolesRegeneratesTheToken() {
	signed, err := s.registry.GrantRoles(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), enhancedaccesscontrol.NewRolesRequest(s.contract, s.tokenA, enhancedaccesscontrol.MustRoleBitmap(RoleSetResolver), s.delegate))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "grantRoles reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	regenerated, err := ExtractTokensRegenerated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(regenerated, 1)
	s.Require().Zero(regenerated[0].OldTokenID.Cmp(s.tokenA))
	s.Require().Zero(new(big.Int).Sub(regenerated[0].NewTokenID, s.tokenA).Cmp(big.NewInt(1)))
	transfers, err := erc1155.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 2, "burn then mint")
	old := s.tokenA
	s.tokenA = regenerated[0].NewTokenID

	stale, err := s.registry.OwnerOf(s.ctx, nil, NewIDRequest(s.contract, old))
	s.Require().NoError(err)
	s.Require().True(stale.Equal(types.ZeroAddress()), "the old version is no longer owned")
	current, err := s.registry.OwnerOf(s.ctx, nil, NewIDRequest(s.contract, s.tokenA))
	s.Require().NoError(err)
	s.Require().True(current.Equal(s.from))
	tokenID, err := s.registry.GetTokenID(s.ctx, nil, NewIDRequest(s.contract, old))
	s.Require().NoError(err)
	s.Require().Zero(tokenID.Cmp(s.tokenA))
	resource, err := s.registry.GetResource(s.ctx, nil, NewIDRequest(s.contract, s.tokenA))
	s.Require().NoError(err)
	s.Require().Zero(resource.Cmp(s.resourceA), "the resource survives regeneration")
	only, err := s.registry.IsOnlyAssignee(s.ctx, nil, enhancedaccesscontrol.NewRolesRequest(s.contract, s.tokenA, enhancedaccesscontrol.MustRoleBitmap(RoleSetResolver), s.from))
	s.Require().NoError(err)
	s.Require().False(only)

	s.T().Logf("PermissionedRegistry Test09GrantingRolesRegeneratesTheToken Result")
	s.T().Logf("\ttoken %s -> %s, resource %s, delegate %s (tx %s)", old, s.tokenA, resource, s.delegate, hash)
}

func (s *PermissionedRegistrySuite) Test10SafeTransfersWaitForEmancipation() {
	_, safeErr := s.registry.SafeTransferFrom(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc1155.NewSafeTransferFromRequest(s.contract, s.from, s.recipient, s.tokenB, big.NewInt(1), nil))
	s.Require().ErrorIs(safeErr, ErrTransferUnsafeUntilRegistryIsEmancipated)
	_, batchErr := s.registry.SafeBatchTransferFrom(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc1155.NewSafeBatchTransferFromRequest(s.contract, s.from, s.recipient, []*big.Int{s.tokenB}, []*big.Int{big.NewInt(1)}, nil))
	s.Require().ErrorIs(batchErr, ErrTransferUnsafeUntilRegistryIsEmancipated)

	s.T().Logf("PermissionedRegistry Test10SafeTransfersWaitForEmancipation Result")
	s.T().Logf("\tsafeTransferFrom: %v", safeErr)
	s.T().Logf("\tsafeBatchTransferFrom: %v", batchErr)
}

func (s *PermissionedRegistrySuite) Test11UnsafeTransferMovesTheTokenAndItsRoles() {
	resource, err := s.registry.GetResource(s.ctx, nil, NewIDRequest(s.contract, s.tokenB))
	s.Require().NoError(err)
	roles, err := s.registry.Roles(s.ctx, nil, enhancedaccesscontrol.NewAccountRequest(s.contract, resource, s.from))
	s.Require().NoError(err)

	signed, err := s.registry.UnsafeTransfer(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewUnsafeTransferRequest(s.contract, s.recipient, s.tokenB, nil))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "unsafeTransfer reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	transfers, err := erc1155.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.Equal(s.from))
	s.Require().True(transfers[0].To.Equal(s.recipient))
	s.Require().Zero(transfers[0].Id.Cmp(s.tokenB))

	holder, err := s.registry.LatestOwnerOf(s.ctx, nil, NewIDRequest(s.contract, s.tokenB))
	s.Require().NoError(err)
	s.Require().True(holder.Equal(s.recipient))
	moved, err := s.registry.Roles(s.ctx, nil, enhancedaccesscontrol.NewAccountRequest(s.contract, resource, s.recipient))
	s.Require().NoError(err)
	s.Require().Zero(moved.Cmp(roles))
	left, err := s.registry.Roles(s.ctx, nil, enhancedaccesscontrol.NewAccountRequest(s.contract, resource, s.from))
	s.Require().NoError(err)
	s.Require().Zero(left.Sign())

	_, approvalErr := s.registry.UnsafeTransfer(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewUnsafeTransferRequest(s.contract, s.from, s.tokenB, nil))
	s.Require().ErrorIs(approvalErr, erc1155.ErrMissingApprovalForAll)
	_, receiverErr := s.registry.UnsafeTransfer(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewUnsafeTransferRequest(s.contract, types.ZeroAddress(), s.tokenA, nil))
	s.Require().ErrorIs(receiverErr, erc1155.ErrInvalidReceiver)

	s.T().Logf("PermissionedRegistry Test11UnsafeTransferMovesTheTokenAndItsRoles Result")
	s.T().Logf("\ttoken %s and roles 0x%x moved to %s (tx %s)", s.tokenB, moved, s.recipient, hash)
	s.T().Logf("\tnot the holder: %v", approvalErr)
	s.T().Logf("\tzero receiver: %v", receiverErr)
}

func (s *PermissionedRegistrySuite) Test12RootUnregistersAndRevivesAName() {
	label := s.prefix + "-c"
	signed, err := s.registry.Register(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRegisterRequest(s.contract, label, s.from, types.ZeroAddress(), types.ZeroAddress(), s.registration, s.expiry))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "register reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	registered, err := ExtractLabelsRegistered(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(registered, 1)
	tokenID := registered[0].TokenID
	resource, err := s.registry.GetResource(s.ctx, nil, NewIDRequest(s.contract, tokenID))
	s.Require().NoError(err)

	signed, err = s.registry.Unregister(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewIDRequest(s.contract, tokenID))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "unregister reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	unregistered, err := ExtractLabelsUnregistered(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(unregistered, 1)
	s.Require().Zero(unregistered[0].TokenID.Cmp(tokenID))
	s.Require().True(unregistered[0].Sender.Equal(s.from))
	transfers, err := erc1155.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].To.Equal(types.ZeroAddress()), "unregister burns the token")

	state, err := s.registry.GetState(s.ctx, nil, NewIDRequest(s.contract, tokenID))
	s.Require().NoError(err)
	s.Require().Equal(StatusAvailable, state.Status)
	s.Require().True(state.LatestOwner.Equal(types.ZeroAddress()))
	s.Require().NotZero(state.Resource.Cmp(resource), "an expired name gets a fresh resource")
	_, setErr := s.registry.SetResolver(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetResolverRequest(s.contract, tokenID, s.resolver))
	s.Require().ErrorIs(setErr, ErrLabelExpired)

	signed, err = s.registry.Renew(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRenewRequest(s.contract, tokenID, s.expiry))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "revive reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	revived, err := s.registry.GetStatus(s.ctx, nil, NewIDRequest(s.contract, tokenID))
	s.Require().NoError(err)
	s.Require().Equal(StatusReserved, revived, "a root renew revives the name without an owner")

	s.T().Logf("PermissionedRegistry Test12RootUnregistersAndRevivesAName Result")
	s.T().Logf("\t%s token %s unregistered (resource %s -> %s), revived as %s (tx %s)", label, tokenID, resource, state.Resource, revived, hash)
	s.T().Logf("\tsetResolver while expired: %v", setErr)
}

func (s *PermissionedRegistrySuite) Test13RevokingRootUnregisterEmancipates() {
	unregister := enhancedaccesscontrol.MustRoleBitmap(RoleUnregister, RoleUnregisterAdmin)
	signed, err := s.registry.RevokeRootRoles(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), enhancedaccesscontrol.NewRootRolesRequest(s.contract, unregister, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "revokeRootRoles reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	emancipated, err := s.registry.IsEmancipated(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	s.Require().True(emancipated)
	regenerated, err := ExtractTokensRegenerated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(regenerated, "root role changes regenerate no token")
	_, unregisterErr := s.registry.Unregister(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewIDRequest(s.contract, s.tokenA))
	s.Require().ErrorIs(unregisterErr, enhancedaccesscontrol.ErrUnauthorizedAccountRoles)

	s.T().Logf("PermissionedRegistry Test13RevokingRootUnregisterEmancipates Result")
	s.T().Logf("\trevoked 0x%x, emancipated %v (tx %s)", unregister, emancipated, hash)
	s.T().Logf("\tunregister now: %v", unregisterErr)
}

func (s *PermissionedRegistrySuite) Test14SafeTransferNeedsASoleAssignee() {
	_, multipleErr := s.registry.SafeTransferFrom(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc1155.NewSafeTransferFromRequest(s.contract, s.from, s.recipient, s.tokenA, big.NewInt(1), nil))
	multiple, ok := errors.AsType[*TransferError](multipleErr)
	s.Require().True(ok, "%v", multipleErr)
	s.Require().ErrorIs(multiple, ErrTransferUnsafeWithMultipleAssignees)
	s.Require().Zero(multiple.TokenID.Cmp(s.tokenA))
	s.Require().True(multiple.From.Equal(s.from))

	label := s.prefix + "-d"
	signed, err := s.registry.Register(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRegisterRequest(s.contract, label, s.from, types.ZeroAddress(), types.ZeroAddress(), s.registration, s.expiry))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "register reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	registered, err := ExtractLabelsRegistered(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(registered, 1)
	tokenID := registered[0].TokenID

	signed, err = s.registry.SafeBatchTransferFrom(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc1155.NewSafeBatchTransferFromRequest(s.contract, s.from, s.recipient, []*big.Int{tokenID}, []*big.Int{big.NewInt(1)}, nil))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "safeBatchTransferFrom reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	batches, err := erc1155.ExtractTransferBatches(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(batches, "a one-id batch emits TransferSingle")
	transfers, err := erc1155.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.Equal(s.from))
	s.Require().True(transfers[0].To.Equal(s.recipient))
	s.Require().Zero(transfers[0].Id.Cmp(tokenID))
	holder, err := s.registry.OwnerOf(s.ctx, nil, NewIDRequest(s.contract, tokenID))
	s.Require().NoError(err)
	s.Require().True(holder.Equal(s.recipient))
	roles, err := s.registry.Roles(s.ctx, nil, enhancedaccesscontrol.NewAccountRequest(s.contract, tokenID, s.recipient))
	s.Require().NoError(err)
	s.Require().Zero(roles.Cmp(s.registration))

	s.T().Logf("PermissionedRegistry Test14SafeTransferNeedsASoleAssignee Result")
	s.T().Logf("\twith a delegate: %v", multiple)
	s.T().Logf("\t%s token %s safely moved to %s with roles 0x%x (tx %s)", label, tokenID, holder, roles, hash)
}

func (s *PermissionedRegistrySuite) Test15TransfersNeedTransferAdmin() {
	label := s.prefix + "-e"
	roles := enhancedaccesscontrol.MustRoleBitmap(RoleSetResolver, RoleSetResolverAdmin)
	signed, err := s.registry.Register(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRegisterRequest(s.contract, label, s.from, types.ZeroAddress(), types.ZeroAddress(), roles, s.expiry))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "register reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	registered, err := ExtractLabelsRegistered(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(registered, 1)
	tokenID := registered[0].TokenID

	_, unsafeErr := s.registry.UnsafeBatchTransfer(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewUnsafeBatchTransferRequest(s.contract, s.recipient, []*big.Int{tokenID}, nil))
	disallowed, ok := errors.AsType[*TransferError](unsafeErr)
	s.Require().True(ok, "%v", unsafeErr)
	s.Require().ErrorIs(disallowed, ErrTransferDisallowed)
	s.Require().Zero(disallowed.TokenID.Cmp(tokenID))
	s.Require().True(disallowed.From.Equal(s.from))
	_, safeErr := s.registry.SafeTransferFrom(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc1155.NewSafeTransferFromRequest(s.contract, s.from, s.recipient, tokenID, big.NewInt(1), nil))
	s.Require().ErrorIs(safeErr, ErrTransferDisallowed)

	s.T().Logf("PermissionedRegistry Test15TransfersNeedTransferAdmin Result")
	s.T().Logf("\t%s token %s with roles 0x%x (tx %s)", label, tokenID, roles, hash)
	s.T().Logf("\tunsafeBatchTransfer: %v", disallowed)
	s.T().Logf("\tsafeTransferFrom: %v", safeErr)
}
