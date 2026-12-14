package lockedmigrationcontroller

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/permissionedregistry"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/unlockedmigrationcontroller"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip137"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
)

type LockedMigrationControllerSuite struct {
	suite.Suite

	RPCURL        string
	PrivateKeyHex string
	ControllerHex string
	UnlockedHex   string
	Timeout       time.Duration
	GraceMargin   time.Duration
	getDataFn     *abi.Function
	includesFn    *abi.Function
	v1ResolverFn  *abi.Function
	onERC1155Fn   *abi.Function
	finishFn      *abi.Function

	ctx    context.Context
	cancel context.CancelFunc

	client         rpc.Client
	controller     *LockedMigrationController
	nft            *erc721.ERC721
	key            *types.PrivateKey
	from           *types.Address
	contract       *types.Address
	nameWrapper    *types.Address
	ethRegistry    *types.Address
	graveyard      *types.Address
	publicResolver *types.Address
	resolverSet    *types.Address
	v1Registry     *types.Address
	newOwner       *types.Address
	zero           *types.Address
}

func TestLockedMigrationControllerSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.ENS.LockedMigrationController == "" {
		t.Skip("testenv: no ENSv2 LockedMigrationController configured for this network")
	}

	suite.Run(t, &LockedMigrationControllerSuite{
		RPCURL:        c.RPCURL,
		PrivateKeyHex: c.ActorPrivateKeyHex,
		ControllerHex: c.Addresses.Protocol.ENS.LockedMigrationController,
		UnlockedHex:   c.Addresses.Protocol.ENS.UnlockedMigrationController,
		Timeout:       10 * time.Minute,
		GraceMargin:   91 * 24 * time.Hour,
	})
}

func (s *LockedMigrationControllerSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.controller = New(s.client)
	s.nft = erc721.New(s.client)
	s.contract = types.MustNewAddressFromHex(s.ControllerHex)
	s.zero = types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	s.getDataFn = abi.NewFunction("getData", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Address, abi.Uint32, abi.Uint64))
	s.includesFn = abi.NewFunction("includes", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	s.v1ResolverFn = abi.NewFunction("resolver", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Address))
	s.onERC1155Fn = abi.NewFunction("onERC1155Received", abi.NewTypes(abi.Address, abi.Address, abi.Uint256, abi.Uint256, abi.Bytes), abi.NewTypes(abi.Bytes4))
	s.finishFn = abi.NewFunction("finishERC1155Migration", abi.NewTypes(abi.Slice(abi.Uint256), abi.Slice(abi.Tuple(abi.String, abi.Address, abi.Address, abi.Address))), nil)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	ownerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.newOwner = core.PubkeyToAddress(ownerKey.PublicKey())

	req := unlockedmigrationcontroller.NewContractRequest(s.contract)
	s.nameWrapper, err = s.controller.NameWrapper(s.ctx, nil, req)
	s.Require().NoError(err)
	s.ethRegistry, err = s.controller.ETHRegistry(s.ctx, nil, req)
	s.Require().NoError(err)
	s.graveyard, err = s.controller.Graveyard(s.ctx, nil, req)
	s.Require().NoError(err)
	s.publicResolver, err = s.controller.PublicResolver(s.ctx, nil, req)
	s.Require().NoError(err)
	s.resolverSet, err = s.controller.PublicResolverSet(s.ctx, nil, req)
	s.Require().NoError(err)
	ensFn := abi.NewFunction("ens", nil, abi.NewTypes(abi.Address))
	raw, err := bind.Call(s.ctx, s.client, nil, s.nameWrapper, ensFn.SelectorBytes())
	s.Require().NoError(err)
	s.v1Registry, err = ensFn.DecodeSingleReturn[*types.Address](raw)
	s.Require().NoError(err)

	s.T().Logf("SetupSuite: controller %s, NameWrapper %s, v1 registry %s, v2 .eth registry %s, graveyard %s, PublicResolver %s; v2 owner for simulated migrations %s", s.contract, s.nameWrapper, s.v1Registry, s.ethRegistry, s.graveyard, s.publicResolver, s.newOwner)
}

func (s *LockedMigrationControllerSuite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *LockedMigrationControllerSuite) Test01ControllerReportsItsSurface() {
	for _, id := range [][4]byte{unlockedmigrationcontroller.IERC1155ReceiverID, unlockedmigrationcontroller.IContractNamerID, {0x01, 0xff, 0xc9, 0xa7}} {
		ok, err := s.controller.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, id))
		s.Require().NoError(err)
		s.Require().True(ok, "0x%x", id)
	}
	for _, id := range [][4]byte{unlockedmigrationcontroller.IERC721ReceiverID, {0xff, 0xff, 0xff, 0xff}} {
		ok, err := s.controller.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, id))
		s.Require().NoError(err)
		s.Require().False(ok, "0x%x: locked names only arrive as NameWrapper tokens", id)
	}

	req := unlockedmigrationcontroller.NewContractRequest(s.contract)
	factory, err := s.controller.VerifiableFactory(s.ctx, nil, req)
	s.Require().NoError(err)
	impl, err := s.controller.WrapperRegistryImpl(s.ctx, nil, req)
	s.Require().NoError(err)
	namer, err := s.controller.ContractNamer(s.ctx, nil, req)
	s.Require().NoError(err)
	for _, addr := range []*types.Address{s.nameWrapper, s.ethRegistry, factory, impl, s.resolverSet, s.publicResolver, namer, s.v1Registry} {
		var code string
		s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetCode("code", addr.String(), rpc.BlockTagLatest, &code)))
		s.Require().NotEqual("0x", code, "%s must be a contract", addr)
	}

	node, err := s.controller.WrappedNode(s.ctx, nil, req)
	s.Require().NoError(err)
	s.Require().True(node.Equal(eip137.Namehash("eth")))
	name, err := s.controller.WrappedName(s.ctx, nil, req)
	s.Require().NoError(err)
	s.Require().Equal([]byte("\x03eth\x00"), name)

	viaController, err := s.controller.IsContractNamer(s.ctx, nil, unlockedmigrationcontroller.NewNamerRequest(s.contract, s.from))
	s.Require().NoError(err)
	direct, err := s.controller.IsContractNamer(s.ctx, nil, unlockedmigrationcontroller.NewNamerRequest(namer, s.from))
	s.Require().NoError(err)
	s.Require().Equal(direct, viaController, "isContractNamer delegates to CONTRACT_NAMER")

	if s.UnlockedHex != "" {
		unlocked := unlockedmigrationcontroller.New(s.client)
		unlockedReq := unlockedmigrationcontroller.NewContractRequest(types.MustNewAddressFromHex(s.UnlockedHex))
		wrapper, err := unlocked.NameWrapper(s.ctx, nil, unlockedReq)
		s.Require().NoError(err)
		s.Require().True(wrapper.Equal(s.nameWrapper))
		registry, err := unlocked.ETHRegistry(s.ctx, nil, unlockedReq)
		s.Require().NoError(err)
		s.Require().True(registry.Equal(s.ethRegistry))
		graveyard, err := unlocked.Graveyard(s.ctx, nil, unlockedReq)
		s.Require().NoError(err)
		s.Require().True(graveyard.Equal(s.graveyard), "both controllers park v1 tokens at one graveyard")
	}

	s.T().Logf("LockedMigrationController Test01ControllerReportsItsSurface Result")
	s.T().Logf("\tNAME_WRAPPER %s, ETH_REGISTRY %s, GRAVEYARD %s, CONTRACT_NAMER %s", s.nameWrapper, s.ethRegistry, s.graveyard, namer)
	s.T().Logf("\tVERIFIABLE_FACTORY %s, WRAPPER_REGISTRY_IMPL %s, PUBLIC_RESOLVER_SET %s, PUBLIC_RESOLVER %s", factory, impl, s.resolverSet, s.publicResolver)
	s.T().Logf("\tgetWrappedNode %s, getWrappedName %x, isContractNamer(%s) %t", node, name, s.from, viaController)
}

func (s *LockedMigrationControllerSuite) Test02LockedNameMigratesWithAWrapperRegistry() {
	var label string
	var holder *types.Address
	var fuses uint32
	for _, candidate := range []string{"widget", "vincent", "thenamespace", "axieinfinity", "agitest", "0trust", "resolver", "namespaces"} {
		data, err := s.getDataFn.EncodeCall(unlockedmigrationcontroller.WrappedTokenID(candidate))
		s.Require().NoError(err)
		raw, err := bind.Call(s.ctx, s.client, nil, s.nameWrapper, data)
		s.Require().NoError(err)
		vals, err := s.getDataFn.DecodeReturn(raw)
		s.Require().NoError(err)
		owner, f, expiry := vals[0].(*types.Address), vals[1].(uint32), vals[2].(uint64)
		if f&0x1 == 0 || f&0x4 != 0 || f&0x8 != 0 || owner.Equal(s.zero) || time.Unix(int64(expiry), 0).Before(time.Now().Add(s.GraceMargin)) {
			continue
		}
		statusData, err := permissionedregistry.EncodeGetStatus(unlockedmigrationcontroller.UnwrappedTokenID(candidate))
		s.Require().NoError(err)
		raw, err = bind.Call(s.ctx, s.client, nil, s.ethRegistry, statusData)
		s.Require().NoError(err)
		st, err := permissionedregistry.DecodeGetStatus(raw)
		s.Require().NoError(err)
		if st == permissionedregistry.StatusReserved {
			label, holder, fuses = candidate, owner, f
			break
		}
	}
	if label == "" {
		s.T().Skip("no locked, transferable, unmigrated v1 name among the candidates")
	}

	resolver := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	md := unlockedmigrationcontroller.NewMigrationData(label, s.newOwner, s.newOwner, resolver)
	s.Require().NoError(s.controller.CallMigrate(s.ctx, bind.NewCallOptions().WithFrom(holder), unlockedmigrationcontroller.NewMigrateRequest(s.nameWrapper, s.contract, holder, md)))

	migrate, err := unlockedmigrationcontroller.EncodeMigrateWrapped(holder, s.contract, md)
	s.Require().NoError(err)
	findOwner, err := permissionedregistry.EncodeFindOwner(label)
	s.Require().NoError(err)
	getSubregistry, err := permissionedregistry.EncodeGetSubregistry(label)
	s.Require().NoError(err)
	getResolver, err := permissionedregistry.EncodeGetResolver(label)
	s.Require().NoError(err)
	ownerOf, err := erc721.EncodeOwnerOf(unlockedmigrationcontroller.WrappedTokenID(label))
	s.Require().NoError(err)
	results, err := bind.Simulate(s.ctx, s.client, nil, []bind.SimulateCall{
		bind.NewSimulateCall(holder, s.nameWrapper, nil, migrate),
		bind.NewSimulateCall(holder, s.ethRegistry, nil, findOwner),
		bind.NewSimulateCall(holder, s.ethRegistry, nil, getSubregistry),
		bind.NewSimulateCall(holder, s.ethRegistry, nil, getResolver),
		bind.NewSimulateCall(holder, s.nameWrapper, nil, ownerOf),
	})
	s.Require().NoError(err)
	s.Require().True(results[0].Success, "migration reverted: %v", MapRevertError(results[0].Error))
	registered, err := permissionedregistry.ExtractLabelsRegistered(results[0].Logs)
	s.Require().NoError(err)
	s.Require().Len(registered, 1)
	s.Require().True(registered[0].Contract.Equal(s.ethRegistry))
	s.Require().Equal(label, registered[0].Label)
	s.Require().True(registered[0].Owner.Equal(s.newOwner))
	s.Require().True(registered[0].Sender.Equal(s.contract))
	v2Owner, err := permissionedregistry.DecodeAddress(results[1].ReturnData)
	s.Require().NoError(err)
	s.Require().True(v2Owner.Equal(s.newOwner))
	subregistry, err := permissionedregistry.DecodeAddress(results[2].ReturnData)
	s.Require().NoError(err)
	s.Require().False(subregistry.Equal(s.zero))
	s.Require().False(subregistry.Equal(s.newOwner), "md.subregistry is ignored for locked names")
	v2Resolver, err := permissionedregistry.DecodeAddress(results[3].ReturnData)
	s.Require().NoError(err)
	s.Require().True(v2Resolver.Equal(resolver), "a settable resolver comes from md.resolver")
	wrappedOwner, err := erc721.DecodeOwnerOf(results[4].ReturnData)
	s.Require().NoError(err)
	s.Require().True(wrappedOwner.Equal(s.graveyard), "the NameWrapper token is parked at the graveyard")

	gas := results[0].GasUsed
	results, err = bind.Simulate(s.ctx, s.client, nil, []bind.SimulateCall{
		bind.NewSimulateCall(holder, s.nameWrapper, nil, migrate),
		bind.NewSimulateCall(holder, subregistry, nil, permissionedregistry.EncodeGetParent()),
	})
	s.Require().NoError(err)
	s.Require().True(results[1].Success, "WrapperRegistry getParent reverted: %v", results[1].Error)
	parent, err := permissionedregistry.DecodeGetParent(results[1].ReturnData)
	s.Require().NoError(err)
	s.Require().True(parent.Registry.Equal(s.ethRegistry), "the WrapperRegistry is canonical under the .eth registry")
	s.Require().Equal(label, parent.Label)

	s.T().Logf("LockedMigrationController Test02LockedNameMigratesWithAWrapperRegistry Result")
	s.T().Logf("\t%s.eth (fuses 0x%x) held by %s, simulated NameWrapper.safeTransferFrom (gas %d)", label, fuses, holder, gas)
	s.T().Logf("\tv2 owner %s, resolver %s, WrapperRegistry %s (parent %s, label %q); NameWrapper token now at %s", v2Owner, v2Resolver, subregistry, parent.Registry, parent.Label, wrappedOwner)
}

func (s *LockedMigrationControllerSuite) Test03FrozenResolverIsCarriedOrReplaced() {
	resolver := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	checked := map[bool]string{}
	for _, candidate := range []string{"bnmig-0443-3w-fuse-owner-resolver-0-r04", "bnmig-0635-fe-primary-003-r04", "bnmig-0497-3w-route-caller-reservat-r04", "mishraji874", "cb-wallet", "bnmig-0036-leg-lk-003-r04"} {
		data, err := s.getDataFn.EncodeCall(unlockedmigrationcontroller.WrappedTokenID(candidate))
		s.Require().NoError(err)
		raw, err := bind.Call(s.ctx, s.client, nil, s.nameWrapper, data)
		s.Require().NoError(err)
		vals, err := s.getDataFn.DecodeReturn(raw)
		s.Require().NoError(err)
		holder, fuses, expiry := vals[0].(*types.Address), vals[1].(uint32), vals[2].(uint64)
		if fuses&0x1 == 0 || fuses&0x4 != 0 || fuses&0x8 == 0 || holder.Equal(s.zero) || time.Unix(int64(expiry), 0).Before(time.Now().Add(s.GraceMargin)) {
			continue
		}
		data, err = s.v1ResolverFn.EncodeCall(eip137.Namehash(candidate + ".eth").Bytes())
		s.Require().NoError(err)
		raw, err = bind.Call(s.ctx, s.client, nil, s.v1Registry, data)
		s.Require().NoError(err)
		v1Resolver, err := s.v1ResolverFn.DecodeSingleReturn[*types.Address](raw)
		s.Require().NoError(err)
		data, err = s.includesFn.EncodeCall(v1Resolver)
		s.Require().NoError(err)
		raw, err = bind.Call(s.ctx, s.client, nil, s.resolverSet, data)
		s.Require().NoError(err)
		inSet, err := s.includesFn.DecodeSingleReturn[bool](raw)
		s.Require().NoError(err)
		if _, done := checked[inSet]; done {
			continue
		}

		md := unlockedmigrationcontroller.NewMigrationData(candidate, s.newOwner, s.zero, resolver)
		migrate, err := unlockedmigrationcontroller.EncodeMigrateWrapped(holder, s.contract, md)
		s.Require().NoError(err)
		getResolver, err := permissionedregistry.EncodeGetResolver(candidate)
		s.Require().NoError(err)
		results, err := bind.Simulate(s.ctx, s.client, nil, []bind.SimulateCall{
			bind.NewSimulateCall(holder, s.nameWrapper, nil, migrate),
			bind.NewSimulateCall(holder, s.ethRegistry, nil, getResolver),
		})
		s.Require().NoError(err)
		if !results[0].Success {
			s.Require().ErrorIs(MapRevertError(results[0].Error), permissionedregistry.ErrLabelAlreadyRegistered, "%s.eth", candidate)
			continue
		}
		v2Resolver, err := permissionedregistry.DecodeAddress(results[1].ReturnData)
		s.Require().NoError(err)
		s.Require().False(v2Resolver.Equal(resolver), "CANNOT_SET_RESOLVER ignores md.resolver")
		if inSet {
			s.Require().True(v2Resolver.Equal(s.publicResolver), "a v1 PublicResolver is swapped for PUBLIC_RESOLVER")
		} else {
			s.Require().True(v2Resolver.Equal(v1Resolver), "any other v1 resolver is carried over")
		}
		checked[inSet] = candidate + ".eth: v1 " + v1Resolver.String() + " -> v2 " + v2Resolver.String()
	}
	if len(checked) == 0 {
		s.T().Skip("no locked name with CANNOT_SET_RESOLVER left among the candidates")
	}

	s.T().Logf("LockedMigrationController Test03FrozenResolverIsCarriedOrReplaced Result")
	for inSet, line := range checked {
		s.T().Logf("\tin PUBLIC_RESOLVER_SET %t: %s", inSet, line)
	}
}

func (s *LockedMigrationControllerSuite) Test04BatchMigratesEveryLockedName() {
	labels := []string{"bnmig-0905-bat-08-01-r04", "bnmig-0906-bat-08-02-r04", "bnmig-0907-bat-08-03-r04", "bnmig-0908-bat-08-04-r04"}
	var holder *types.Address
	for _, label := range labels {
		data, err := s.getDataFn.EncodeCall(unlockedmigrationcontroller.WrappedTokenID(label))
		s.Require().NoError(err)
		raw, err := bind.Call(s.ctx, s.client, nil, s.nameWrapper, data)
		s.Require().NoError(err)
		vals, err := s.getDataFn.DecodeReturn(raw)
		s.Require().NoError(err)
		owner, fuses, expiry := vals[0].(*types.Address), vals[1].(uint32), vals[2].(uint64)
		if holder == nil {
			holder = owner
		}
		if !owner.Equal(holder) || owner.Equal(s.zero) || fuses&0x1 == 0 || fuses&0x4 != 0 || time.Unix(int64(expiry), 0).Before(time.Now().Add(s.GraceMargin)) {
			s.T().Skipf("%s.eth is no longer a transferable locked name of %s", label, holder)
		}
	}

	var mds []*unlockedmigrationcontroller.MigrationData
	for _, label := range labels {
		mds = append(mds, unlockedmigrationcontroller.NewMigrationData(label, s.newOwner, s.zero, s.zero))
	}
	migrate, err := unlockedmigrationcontroller.EncodeMigrateWrappedBatch(holder, s.contract, mds)
	s.Require().NoError(err)
	results, err := bind.Simulate(s.ctx, s.client, nil, []bind.SimulateCall{bind.NewSimulateCall(holder, s.nameWrapper, nil, migrate)})
	s.Require().NoError(err)
	if !results[0].Success {
		mapped := MapRevertError(results[0].Error)
		s.Require().ErrorIs(mapped, permissionedregistry.ErrLabelAlreadyRegistered)
		s.T().Skipf("a batch label was migrated meanwhile: %v", mapped)
	}
	registered, err := permissionedregistry.ExtractLabelsRegistered(results[0].Logs)
	s.Require().NoError(err)
	s.Require().Len(registered, len(labels))
	for i, event := range registered {
		s.Require().Equal(labels[i], event.Label)
		s.Require().True(event.Owner.Equal(s.newOwner))
	}
	s.Require().NoError(s.controller.CallMigrateBatch(s.ctx, bind.NewCallOptions().WithFrom(holder), unlockedmigrationcontroller.NewMigrateBatchRequest(s.nameWrapper, s.contract, holder, mds)))

	s.T().Logf("LockedMigrationController Test04BatchMigratesEveryLockedName Result")
	s.T().Logf("\t%d locked names of %s, simulated safeBatchTransferFrom -> %d LabelRegistered (gas %d)", len(labels), holder, len(registered), results[0].GasUsed)
}

func (s *LockedMigrationControllerSuite) Test05FrozenApprovalBlocksMigration() {
	for _, label := range []string{"bnmig-0042-leg-lk-009-r01", "bnmig-0289-pw-wrapped-locked-001-r02"} {
		holder, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.nameWrapper, unlockedmigrationcontroller.WrappedTokenID(label)))
		s.Require().NoError(err)
		if holder.Equal(s.zero) {
			continue
		}
		err = s.controller.CallMigrate(s.ctx, bind.NewCallOptions().WithFrom(holder), unlockedmigrationcontroller.NewMigrateRequest(s.nameWrapper, s.contract, holder, unlockedmigrationcontroller.NewMigrationData(label, s.newOwner, s.zero, s.zero)))
		if errors.Is(err, permissionedregistry.ErrLabelAlreadyRegistered) {
			continue
		}
		s.Require().ErrorIs(err, ErrFrozenTokenApproval)
		typed, ok := errors.AsType[*unlockedmigrationcontroller.TokenError](err)
		s.Require().True(ok)
		s.Require().Zero(typed.TokenID.Cmp(unlockedmigrationcontroller.WrappedTokenID(label)))

		s.T().Logf("LockedMigrationController Test05FrozenApprovalBlocksMigration Result")
		s.T().Logf("\t%s.eth (CANNOT_APPROVE with a live approval) held by %s -> %v", label, holder, err)
		return
	}
	s.T().Skip("no CANNOT_APPROVE name with a frozen approval left among the candidates")
}

func (s *LockedMigrationControllerSuite) Test06UnlockedNameIsRejected() {
	holder, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.nameWrapper, unlockedmigrationcontroller.WrappedTokenID("test")))
	s.Require().NoError(err)
	if holder.Equal(s.zero) {
		s.T().Skip("test.eth is no longer wrapped")
	}

	err = s.controller.CallMigrate(s.ctx, bind.NewCallOptions().WithFrom(holder), unlockedmigrationcontroller.NewMigrateRequest(s.nameWrapper, s.contract, holder, unlockedmigrationcontroller.NewMigrationData("test", s.newOwner, s.zero, s.zero)))
	s.Require().ErrorIs(err, ErrNameNotLocked)
	s.Require().ErrorContains(err, unlockedmigrationcontroller.WrappedErrorPrefix)
	typed, ok := errors.AsType[*unlockedmigrationcontroller.TokenError](err)
	s.Require().True(ok)
	s.Require().Zero(typed.TokenID.Cmp(unlockedmigrationcontroller.WrappedTokenID("test")))

	s.T().Logf("LockedMigrationController Test06UnlockedNameIsRejected Result")
	s.T().Logf("\tunlocked test.eth held by %s -> %v", holder, err)
}

func (s *LockedMigrationControllerSuite) Test07CannotTransferNamesStayInV1() {
	for _, label := range []string{"citi", "quantumbank", "domaindigital"} {
		data, err := s.getDataFn.EncodeCall(unlockedmigrationcontroller.WrappedTokenID(label))
		s.Require().NoError(err)
		raw, err := bind.Call(s.ctx, s.client, nil, s.nameWrapper, data)
		s.Require().NoError(err)
		vals, err := s.getDataFn.DecodeReturn(raw)
		s.Require().NoError(err)
		holder, fuses := vals[0].(*types.Address), vals[1].(uint32)
		if fuses&0x4 == 0 || holder.Equal(s.zero) {
			continue
		}

		err = s.controller.CallMigrate(s.ctx, bind.NewCallOptions().WithFrom(holder), unlockedmigrationcontroller.NewMigrateRequest(s.nameWrapper, s.contract, holder, unlockedmigrationcontroller.NewMigrationData(label, s.newOwner, s.zero, s.zero)))
		s.Require().ErrorIs(err, unlockedmigrationcontroller.ErrUnknown)
		s.Require().ErrorContains(err, "0xa2a72013", "NameWrapper's OperationProhibited(node)")

		s.T().Logf("LockedMigrationController Test07CannotTransferNamesStayInV1 Result")
		s.T().Logf("\t%s.eth (fuses 0x%x, CANNOT_TRANSFER) held by %s -> %v", label, fuses, holder, err)
		return
	}
	s.T().Skip("no CANNOT_TRANSFER name left among the candidates")
}

func (s *LockedMigrationControllerSuite) Test08ZeroOwnerIsRejectedBeforeTheCall() {
	holder, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.nameWrapper, unlockedmigrationcontroller.WrappedTokenID("widget")))
	s.Require().NoError(err)
	if holder.Equal(s.zero) {
		s.T().Skip("widget.eth is no longer wrapped")
	}

	err = s.controller.CallMigrate(s.ctx, bind.NewCallOptions().WithFrom(holder), unlockedmigrationcontroller.NewMigrateRequest(s.nameWrapper, s.contract, holder, unlockedmigrationcontroller.NewMigrationData("widget", s.zero, s.zero, s.zero)))
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)
	s.Require().NotErrorIs(err, unlockedmigrationcontroller.ErrInvalidOwner)

	s.T().Logf("LockedMigrationController Test08ZeroOwnerIsRejectedBeforeTheCall Result")
	s.T().Logf("\twidget.eth held by %s, v2 owner zero -> %v", holder, err)
}

func (s *LockedMigrationControllerSuite) Test09OnlyTheHolderCanMigrate() {
	holder, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.nameWrapper, unlockedmigrationcontroller.WrappedTokenID("widget")))
	s.Require().NoError(err)
	signed, hash, err := s.controller.Migrate(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), unlockedmigrationcontroller.NewMigrateRequest(s.nameWrapper, s.contract, holder, unlockedmigrationcontroller.NewMigrationData("widget", s.from, s.zero, s.zero)))
	s.Require().ErrorIs(err, unlockedmigrationcontroller.ErrUnknown)
	s.Require().ErrorContains(err, "caller is not owner nor approved")
	s.Require().Nil(signed)
	s.Require().Nil(hash)

	s.T().Logf("LockedMigrationController Test09OnlyTheHolderCanMigrate Result")
	s.T().Logf("\tactor %s moving %s's widget.eth -> %v", s.from, holder, err)
}

func (s *LockedMigrationControllerSuite) Test10ReceiverHooksRejectDirectCalls() {
	data, err := s.onERC1155Fn.EncodeCall(s.from, s.from, unlockedmigrationcontroller.WrappedTokenID("widget"), big.NewInt(1), []byte{})
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.contract, data)
	hook := MapRevertError(err)
	s.Require().ErrorIs(hook, unlockedmigrationcontroller.ErrUnauthorizedCaller)
	s.Require().ErrorContains(hook, unlockedmigrationcontroller.WrappedErrorPrefix)

	data, err = s.finishFn.EncodeCall([]*big.Int{unlockedmigrationcontroller.WrappedTokenID("widget")}, []any{[]any{"widget", s.from, s.zero, s.zero}})
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.contract, data)
	finish := MapRevertError(err)
	typed, ok := errors.AsType[*unlockedmigrationcontroller.UnauthorizedCallerError](finish)
	s.Require().True(ok, "finishERC1155Migration reverts raw: %v", finish)
	s.Require().True(typed.Caller.Equal(s.from))

	s.T().Logf("LockedMigrationController Test10ReceiverHooksRejectDirectCalls Result")
	s.T().Logf("\tonERC1155Received from %s -> %v", s.from, hook)
	s.T().Logf("\tfinishERC1155Migration from %s -> %v", s.from, finish)
}
