package userregistry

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
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/enhancedaccesscontrol"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/permissionedregistry"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/permissionedresolver"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/verifiablefactory"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1967"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
)

type UserRegistrySuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	ImplementationHex   string
	FactoryHex          string
	ForeignHex          string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration

	ctx    context.Context
	cancel context.CancelFunc

	client         rpc.Client
	registry       *UserRegistry
	factory        *verifiablefactory.VerifiableFactory
	key            *types.PrivateKey
	from           *types.Address
	implementation *types.Address
	factoryAddr    *types.Address
	foreign        *types.Address
	stranger       *types.Address
	zero           *types.Address
	roles          *big.Int
	salt           *big.Int
	proxy          *types.Address
	label          string
	totalFee       *big.Int
}

func TestUserRegistrySuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.ENS.UserRegistry == "" || c.Addresses.Protocol.ENS.UserRegistryFactory == "" || c.Addresses.Protocol.ENS.PermissionedResolver == "" {
		t.Skip("testenv: no ENSv2 UserRegistry with its factory and a PermissionedResolver implementation configured for this network")
	}

	suite.Run(t, &UserRegistrySuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		ImplementationHex:   c.Addresses.Protocol.ENS.UserRegistry,
		FactoryHex:          c.Addresses.Protocol.ENS.UserRegistryFactory,
		ForeignHex:          c.Addresses.Protocol.ENS.PermissionedResolver,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             15 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
	})
}

func (s *UserRegistrySuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.registry = New(s.client)
	s.factory = verifiablefactory.New(s.client)
	s.totalFee = big.NewInt(0)
	s.implementation = types.MustNewAddressFromHex(s.ImplementationHex)
	s.factoryAddr = types.MustNewAddressFromHex(s.FactoryHex)
	s.foreign = types.MustNewAddressFromHex(s.ForeignHex)
	s.zero = types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	s.roles = enhancedaccesscontrol.MustRoleBitmap(permissionedregistry.RoleRegistrar, permissionedregistry.RoleSetURI, permissionedregistry.RoleUpgrade)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.stranger = core.PubkeyToAddress(strangerKey.PublicKey())

	random := make([]byte, 32)
	_, err = rand.Read(random)
	s.Require().NoError(err)
	s.salt = new(big.Int).SetBytes(random)
	s.label = fmt.Sprintf("evmkit-ur-%x", random[:6])

	s.T().Logf("SetupSuite: UserRegistry implementation %s, factory %s, foreign UUPS implementation %s, actor %s, salt 0x%064x", s.implementation, s.factoryAddr, s.foreign, s.from, s.salt)
}

func (s *UserRegistrySuite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("UserRegistrySuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *UserRegistrySuite) Test01ImplementationReportsItsSurface() {
	req := permissionedregistry.NewContractRequest(s.implementation)
	renderer, err := s.registry.URIRenderer(s.ctx, nil, req)
	s.Require().NoError(err)
	s.Require().False(renderer.Equal(s.zero))
	upgradeSet, err := s.registry.UpgradeSet(s.ctx, nil, req)
	s.Require().NoError(err)
	s.Require().False(upgradeSet.Equal(s.zero))
	labelStore, err := s.registry.LabelStore(s.ctx, nil, req)
	s.Require().NoError(err)

	for _, id := range []erc165.InterfaceID{IEACGrantInitializableID, IProxyAuthorizationID, UUPSUpgradeableID, permissionedregistry.IPermissionedRegistryID, enhancedaccesscontrol.IEnhancedAccessControlID} {
		ok, err := s.registry.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.implementation, id))
		s.Require().NoError(err)
		s.Require().True(ok, "%x", id)
	}
	ok, err := s.registry.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.implementation, erc165.InterfaceID{0xff, 0xff, 0xff, 0xff}))
	s.Require().NoError(err)
	s.Require().False(ok)

	uuid, err := s.registry.ProxiableUUID(s.ctx, nil, req)
	s.Require().NoError(err)
	s.Require().Equal("0x360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc", uuid.String())
	version, err := s.registry.UpgradeInterfaceVersion(s.ctx, nil, req)
	s.Require().NoError(err)
	self, err := s.registry.CanUpgradeFrom(s.ctx, nil, NewUpgradeFromRequest(s.implementation, s.implementation))
	s.Require().NoError(err)
	s.Require().False(self, "a proxy already on this implementation cannot re-target it")
	emancipated, err := s.registry.IsEmancipated(s.ctx, nil, req)
	s.Require().NoError(err)
	s.Require().True(emancipated, "the implementation holds no roles")
	initialize := s.registry.CallInitialize(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewInitializeRequest(s.implementation, []permissionedresolver.Grant{*permissionedresolver.NewGrant(s.from, s.roles)}))
	s.Require().ErrorIs(initialize, ErrInvalidInitialization)

	s.T().Logf("UserRegistry Test01ImplementationReportsItsSurface Result")
	s.T().Logf("\tURI_RENDERER %s, UPGRADE_SET %s, LABEL_STORE %s, UPGRADE_INTERFACE_VERSION %s", renderer, upgradeSet, labelStore, version)
	s.T().Logf("\tcanUpgradeFrom(self) %t, isEmancipated %t, initialize on the implementation -> %v", self, emancipated, initialize)
}

func (s *UserRegistrySuite) Test02DeployNeedsAtLeastOneRoleHolder() {
	empty, err := EncodeInitialize(nil)
	s.Require().NoError(err)
	calldata, err := verifiablefactory.EncodeDeployProxy(s.implementation, s.salt, empty)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.factoryAddr, calldata)
	noOwner := MapRevertError(err)
	s.Require().ErrorIs(noOwner, ErrInvalidOwner)

	zeroRoles, err := EncodeInitialize([]permissionedresolver.Grant{*permissionedresolver.NewGrant(s.from, big.NewInt(0))})
	s.Require().NoError(err)
	calldata, err = verifiablefactory.EncodeDeployProxy(s.implementation, s.salt, zeroRoles)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.factoryAddr, calldata)
	s.Require().ErrorIs(MapRevertError(err), ErrInvalidOwner)

	s.T().Logf("UserRegistry Test02DeployNeedsAtLeastOneRoleHolder Result")
	s.T().Logf("\tdeployProxy with no grants or an empty bitmap -> %v", noOwner)
}

func (s *UserRegistrySuite) Test03DeployCreatesAnEmancipatedRegistry() {
	data, err := EncodeInitialize([]permissionedresolver.Grant{*permissionedresolver.NewGrant(s.from, s.roles)})
	s.Require().NoError(err)
	signed, err := s.factory.DeployProxy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), verifiablefactory.NewDeployProxyRequest(s.factoryAddr, s.implementation, s.salt, data))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "deployProxy reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	deployed, err := verifiablefactory.ExtractProxyDeployed(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deployed, 1)
	s.proxy = deployed[0].Proxy
	created, err := permissionedregistry.ExtractRegistriesCreated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(created, 1)
	s.Require().True(created[0].Contract.Equal(s.proxy))
	renderer, err := s.registry.URIRenderer(s.ctx, nil, permissionedregistry.NewContractRequest(s.implementation))
	s.Require().NoError(err)
	uris, err := permissionedregistry.ExtractURIsUpdated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(uris, 1)
	s.Require().True(uris[0].Contract.Equal(s.proxy))
	s.Require().True(uris[0].Renderer.Equal(renderer))

	verified, err := s.factory.VerifyContract(s.ctx, nil, verifiablefactory.NewVerifyContractRequest(s.factoryAddr, s.proxy))
	s.Require().NoError(err)
	s.Require().True(verified.Equal(s.implementation))
	hasRoles, err := s.registry.HasRootRoles(s.ctx, nil, enhancedaccesscontrol.NewRootRolesRequest(s.proxy, s.roles, s.from))
	s.Require().NoError(err)
	s.Require().True(hasRoles)
	emancipated, err := s.registry.IsEmancipated(s.ctx, nil, permissionedregistry.NewContractRequest(s.proxy))
	s.Require().NoError(err)
	s.Require().True(emancipated, "registrar, URI and upgrade roles do not block emancipation")
	proxyRenderer, err := s.registry.URIRenderer(s.ctx, nil, permissionedregistry.NewContractRequest(s.proxy))
	s.Require().NoError(err)
	s.Require().True(proxyRenderer.Equal(renderer))
	_, err = s.registry.ProxiableUUID(s.ctx, nil, permissionedregistry.NewContractRequest(s.proxy))
	s.Require().ErrorIs(err, erc1967.ErrUUPSUnauthorizedCallContext)

	s.T().Logf("UserRegistry Test03DeployCreatesAnEmancipatedRegistry Result")
	s.T().Logf("\tregistry %s (tx %s, gas %d) verified on %s", s.proxy, hash, receipt.GasUsed, verified)
	s.T().Logf("\tactor holds roles 0x%x, emancipated %t, renderer %s", s.roles, emancipated, uris[0].Renderer)
}

func (s *UserRegistrySuite) Test04RegistryInitializesOnlyOnce() {
	if s.proxy == nil {
		s.T().Skip("Test03 did not deploy a registry")
	}

	err := s.registry.CallInitialize(s.ctx, bind.NewCallOptions().WithFrom(s.stranger), NewInitializeRequest(s.proxy, []permissionedresolver.Grant{*permissionedresolver.NewGrant(s.stranger, s.roles)}))
	s.Require().ErrorIs(err, ErrInvalidInitialization)
	signed, sent := s.registry.Initialize(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewInitializeRequest(s.proxy, []permissionedresolver.Grant{*permissionedresolver.NewGrant(s.from, s.roles)}))
	s.Require().ErrorIs(sent, ErrInvalidInitialization)
	s.Require().Nil(signed)

	s.T().Logf("UserRegistry Test04RegistryInitializesOnlyOnce Result")
	s.T().Logf("\tstranger initialize on %s -> %v", s.proxy, err)
}

func (s *UserRegistrySuite) Test05RegistrarRegistersASubname() {
	if s.proxy == nil {
		s.T().Skip("Test03 did not deploy a registry")
	}
	expiry := uint64(time.Now().Add(365 * 24 * time.Hour).Unix())
	req := permissionedregistry.NewRegisterRequest(s.proxy, s.label, s.from, s.zero, s.zero, big.NewInt(0), expiry)

	_, err := s.registry.CallRegister(s.ctx, bind.NewCallOptions().WithFrom(s.stranger), req)
	s.Require().ErrorIs(err, enhancedaccesscontrol.ErrUnauthorizedAccountRoles)
	signed, err := s.registry.Register(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "register reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	registered, err := permissionedregistry.ExtractLabelsRegistered(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(registered, 1)
	s.Require().True(registered[0].Contract.Equal(s.proxy))
	s.Require().Equal(s.label, registered[0].Label)
	owner, err := s.registry.FindOwner(s.ctx, nil, permissionedregistry.NewLabelRequest(s.proxy, s.label))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.from))
	_, err = s.registry.CallRegister(s.ctx, bind.NewCallOptions().WithFrom(s.from), req)
	s.Require().ErrorIs(err, permissionedregistry.ErrLabelAlreadyRegistered)

	s.T().Logf("UserRegistry Test05RegistrarRegistersASubname Result")
	s.T().Logf("\t%s registered on %s to %s (tx %s, gas %d)", s.label, s.proxy, owner, hash, receipt.GasUsed)
}

func (s *UserRegistrySuite) Test06EmancipatedRegistryUpgradesOnlyIntoTheSet() {
	if s.proxy == nil {
		s.T().Skip("Test03 did not deploy a registry")
	}
	opts := bind.NewCallOptions().WithFrom(s.from)

	accepts, err := s.factory.CanUpgradeFrom(s.ctx, nil, verifiablefactory.NewCanUpgradeFromRequest(s.foreign, s.implementation))
	s.Require().NoError(err)
	s.Require().True(accepts, "the foreign implementation passes the verifiable proxy gate")
	unapproved := s.registry.CallUpgradeToAndCall(s.ctx, opts, erc1967.NewUpgradeToAndCallRequest(s.proxy, s.foreign, nil))
	s.Require().ErrorIs(unapproved, ErrUpgradeTargetNotApproved)
	typed, ok := errors.AsType[*UpgradeTargetNotApprovedError](unapproved)
	s.Require().True(ok)
	s.Require().True(typed.Implementation.Equal(s.foreign))

	same := s.registry.CallUpgradeToAndCall(s.ctx, opts, erc1967.NewUpgradeToAndCallRequest(s.proxy, s.implementation, nil))
	s.Require().ErrorIs(same, verifiablefactory.ErrInvalidUpgradeTarget)
	zero := s.registry.CallUpgradeToAndCall(s.ctx, opts, erc1967.NewUpgradeToAndCallRequest(s.proxy, s.zero, nil))
	s.Require().ErrorIs(zero, verifiablefactory.ErrImplementationCannotBeZeroAddress)
	stranger := s.registry.CallUpgradeToAndCall(s.ctx, bind.NewCallOptions().WithFrom(s.stranger), erc1967.NewUpgradeToAndCallRequest(s.proxy, s.foreign, nil))
	s.Require().ErrorIs(stranger, enhancedaccesscontrol.ErrUnauthorizedAccountRoles)

	signed, sent := s.registry.UpgradeToAndCall(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc1967.NewUpgradeToAndCallRequest(s.proxy, s.foreign, nil))
	s.Require().ErrorIs(sent, ErrUpgradeTargetNotApproved)
	s.Require().Nil(signed)

	s.T().Logf("UserRegistry Test06EmancipatedRegistryUpgradesOnlyIntoTheSet Result")
	s.T().Logf("\tforeign target %s -> %v", s.foreign, unapproved)
	s.T().Logf("\tsame implementation -> %v", same)
	s.T().Logf("\tzero target -> %v", zero)
	s.T().Logf("\tstranger -> %v", stranger)
}

func (s *UserRegistrySuite) Test07UnemancipatedRegistryUpgradesAnywhere() {
	random := make([]byte, 32)
	_, err := rand.Read(random)
	s.Require().NoError(err)
	salt := new(big.Int).SetBytes(random)
	roles := enhancedaccesscontrol.MustRoleBitmap(permissionedregistry.RoleRegistrar, permissionedregistry.RoleSetResolver, permissionedregistry.RoleUpgrade)
	proxyLogic, err := s.factory.ProxyLogic(s.ctx, nil, verifiablefactory.NewContractRequest(s.factoryAddr))
	s.Require().NoError(err)
	proxy, err := verifiablefactory.ComputeProxyAddress(s.factoryAddr, proxyLogic, s.from, salt)
	s.Require().NoError(err)

	data, err := EncodeInitialize([]permissionedresolver.Grant{*permissionedresolver.NewGrant(s.from, roles)})
	s.Require().NoError(err)
	deploy, err := verifiablefactory.EncodeDeployProxy(s.implementation, salt, data)
	s.Require().NoError(err)
	upgrade, err := erc1967.EncodeUpgradeToAndCall(s.foreign, nil)
	s.Require().NoError(err)
	results, err := bind.Simulate(s.ctx, s.client, nil, []bind.SimulateCall{
		bind.NewSimulateCall(s.from, s.factoryAddr, nil, deploy),
		bind.NewSimulateCall(s.from, proxy, nil, permissionedregistry.EncodeIsEmancipated()),
		bind.NewSimulateCall(s.from, proxy, nil, upgrade),
	})
	s.Require().NoError(err)
	s.Require().True(results[0].Success, "deployProxy reverted: %v", MapRevertError(results[0].Error))
	emancipated, err := permissionedregistry.DecodeBool(results[1].ReturnData)
	s.Require().NoError(err)
	s.Require().False(emancipated, "ROLE_SET_RESOLVER on root keeps the registry unemancipated")
	s.Require().True(results[2].Success, "upgradeToAndCall reverted: %v", MapRevertError(results[2].Error))
	upgraded, err := erc1967.ExtractUpgraded(results[2].Logs)
	s.Require().NoError(err)
	s.Require().Len(upgraded, 1)
	s.Require().True(upgraded[0].Contract.Equal(proxy))
	s.Require().True(upgraded[0].Implementation.Equal(s.foreign))

	s.T().Logf("UserRegistry Test07UnemancipatedRegistryUpgradesAnywhere Result")
	s.T().Logf("\tsimulated registry %s with roles 0x%x (emancipated %t) upgraded to %s outside UPGRADE_SET (gas %d)", proxy, roles, emancipated, s.foreign, results[2].GasUsed)
}
