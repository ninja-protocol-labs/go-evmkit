package migrationhelper

import (
	"context"
	"errors"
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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1155"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
)

type MigrationHelperSuite struct {
	suite.Suite

	RPCURL        string
	PrivateKeyHex string
	HelperHex     string
	UnlockedHex   string
	LockedHex     string
	Timeout       time.Duration
	GraceMargin   time.Duration

	ctx    context.Context
	cancel context.CancelFunc

	client        rpc.Client
	helper        *MigrationHelper
	nft           *erc721.ERC721
	getDataFn     *abi.Function
	key           *types.PrivateKey
	from          *types.Address
	contract      *types.Address
	nameWrapper   *types.Address
	baseRegistrar *types.Address
	ethRegistry   *types.Address
	graveyard     *types.Address
	newOwner      *types.Address
	zero          *types.Address
}

func TestMigrationHelperSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.ENS.MigrationHelper == "" {
		t.Skip("testenv: no ENSv2 MigrationHelper configured for this network")
	}

	suite.Run(t, &MigrationHelperSuite{
		RPCURL:        c.RPCURL,
		PrivateKeyHex: c.ActorPrivateKeyHex,
		HelperHex:     c.Addresses.Protocol.ENS.MigrationHelper,
		UnlockedHex:   c.Addresses.Protocol.ENS.UnlockedMigrationController,
		LockedHex:     c.Addresses.Protocol.ENS.LockedMigrationController,
		Timeout:       10 * time.Minute,
		GraceMargin:   91 * 24 * time.Hour,
	})
}

func (s *MigrationHelperSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.helper = New(s.client)
	s.nft = erc721.New(s.client)
	s.getDataFn = abi.NewFunction("getData", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Address, abi.Uint32, abi.Uint64))
	s.contract = types.MustNewAddressFromHex(s.HelperHex)
	s.zero = types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	ownerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.newOwner = core.PubkeyToAddress(ownerKey.PublicKey())

	s.nameWrapper, err = s.helper.NameWrapper(s.ctx, nil, unlockedmigrationcontroller.NewContractRequest(s.contract))
	s.Require().NoError(err)
	unlocked, err := s.helper.UnlockedController(s.ctx, nil, unlockedmigrationcontroller.NewContractRequest(s.contract))
	s.Require().NoError(err)
	umc := unlockedmigrationcontroller.New(s.client)
	s.ethRegistry, err = umc.ETHRegistry(s.ctx, nil, unlockedmigrationcontroller.NewContractRequest(unlocked))
	s.Require().NoError(err)
	s.graveyard, err = umc.Graveyard(s.ctx, nil, unlockedmigrationcontroller.NewContractRequest(unlocked))
	s.Require().NoError(err)
	registrarFn := abi.NewFunction("registrar", nil, abi.NewTypes(abi.Address))
	raw, err := bind.Call(s.ctx, s.client, nil, s.nameWrapper, registrarFn.SelectorBytes())
	s.Require().NoError(err)
	s.baseRegistrar, err = registrarFn.DecodeSingleReturn[*types.Address](raw)
	s.Require().NoError(err)

	s.T().Logf("SetupSuite: helper %s, NameWrapper %s, BaseRegistrar %s, v2 .eth registry %s, graveyard %s; actor %s, v2 owner for simulated migrations %s", s.contract, s.nameWrapper, s.baseRegistrar, s.ethRegistry, s.graveyard, s.from, s.newOwner)
}

func (s *MigrationHelperSuite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *MigrationHelperSuite) Test01HelperWiresBothControllers() {
	req := unlockedmigrationcontroller.NewContractRequest(s.contract)
	root, err := s.helper.RootRegistry(s.ctx, nil, req)
	s.Require().NoError(err)
	unlocked, err := s.helper.UnlockedController(s.ctx, nil, req)
	s.Require().NoError(err)
	locked, err := s.helper.LockedController(s.ctx, nil, req)
	s.Require().NoError(err)
	namer, err := s.helper.ContractNamer(s.ctx, nil, req)
	s.Require().NoError(err)
	if s.UnlockedHex != "" {
		s.Require().True(unlocked.Equal(types.MustNewAddressFromHex(s.UnlockedHex)))
	}
	if s.LockedHex != "" {
		s.Require().True(locked.Equal(types.MustNewAddressFromHex(s.LockedHex)))
	}

	getSubregistry, err := permissionedregistry.EncodeGetSubregistry("eth")
	s.Require().NoError(err)
	raw, err := bind.Call(s.ctx, s.client, nil, root, getSubregistry)
	s.Require().NoError(err)
	ethRegistry, err := permissionedregistry.DecodeAddress(raw)
	s.Require().NoError(err)
	s.Require().True(ethRegistry.Equal(s.ethRegistry), "ROOT_REGISTRY's eth subregistry is the registry the controllers write to")

	ok, err := s.helper.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, unlockedmigrationcontroller.IContractNamerID))
	s.Require().NoError(err)
	s.Require().True(ok)
	ok, err = s.helper.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, unlockedmigrationcontroller.IERC1155ReceiverID))
	s.Require().NoError(err)
	s.Require().False(ok, "the helper only forwards tokens, it never receives them")
	viaHelper, err := s.helper.IsContractNamer(s.ctx, nil, unlockedmigrationcontroller.NewNamerRequest(s.contract, s.from))
	s.Require().NoError(err)
	direct, err := s.helper.IsContractNamer(s.ctx, nil, unlockedmigrationcontroller.NewNamerRequest(namer, s.from))
	s.Require().NoError(err)
	s.Require().Equal(direct, viaHelper)

	s.T().Logf("MigrationHelper Test01HelperWiresBothControllers Result")
	s.T().Logf("\tROOT_REGISTRY %s (eth -> %s), UNLOCKED_CONTROLLER %s, LOCKED_CONTROLLER %s", root, ethRegistry, unlocked, locked)
	s.T().Logf("\tNAME_WRAPPER %s, CONTRACT_NAMER %s, isContractNamer(%s) %t", s.nameWrapper, namer, s.from, viaHelper)
}

func (s *MigrationHelperSuite) Test02OperatorMigratesAnUnwrappedName() {
	holder, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.baseRegistrar, unlockedmigrationcontroller.UnwrappedTokenID("abc")))
	s.Require().NoError(err)
	if holder.Equal(s.nameWrapper) || holder.Equal(s.graveyard) {
		s.T().Skip("abc.eth is no longer an unwrapped, unmigrated name")
	}

	approveHelper, err := erc721.EncodeSetApprovalForAll(s.contract, true)
	s.Require().NoError(err)
	approveActor, err := erc721.EncodeSetApprovalForAll(s.from, true)
	s.Require().NoError(err)
	migrate, err := EncodeMigrate([]*unlockedmigrationcontroller.MigrationData{unlockedmigrationcontroller.NewMigrationData("abc", s.newOwner, s.zero, s.zero)}, nil, nil, nil)
	s.Require().NoError(err)
	ownerOf, err := erc721.EncodeOwnerOf(unlockedmigrationcontroller.UnwrappedTokenID("abc"))
	s.Require().NoError(err)
	results, err := bind.Simulate(s.ctx, s.client, nil, []bind.SimulateCall{
		bind.NewSimulateCall(holder, s.baseRegistrar, nil, approveHelper),
		bind.NewSimulateCall(holder, s.baseRegistrar, nil, approveActor),
		bind.NewSimulateCall(s.from, s.contract, nil, migrate),
		bind.NewSimulateCall(s.from, s.baseRegistrar, nil, ownerOf),
	})
	s.Require().NoError(err)
	s.Require().True(results[2].Success, "migrate reverted: %v", MapRevertError(results[2].Error))
	registered, err := permissionedregistry.ExtractLabelsRegistered(results[2].Logs)
	s.Require().NoError(err)
	s.Require().Len(registered, 1)
	s.Require().Equal("abc", registered[0].Label)
	s.Require().True(registered[0].Owner.Equal(s.newOwner))
	v1Owner, err := erc721.DecodeOwnerOf(results[3].ReturnData)
	s.Require().NoError(err)
	s.Require().True(v1Owner.Equal(s.graveyard))

	s.T().Logf("MigrationHelper Test02OperatorMigratesAnUnwrappedName Result")
	s.T().Logf("\tabc.eth of %s, approved actor %s called migrate (gas %d)", holder, s.from, results[2].GasUsed)
	s.T().Logf("\tv2 owner %s; v1 token now at %s", registered[0].Owner, v1Owner)
}

func (s *MigrationHelperSuite) Test03UnlockedGroupsBatchAndSingle() {
	holder, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.nameWrapper, unlockedmigrationcontroller.WrappedTokenID("test")))
	s.Require().NoError(err)
	for _, label := range []string{"alice", "ens"} {
		other, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.nameWrapper, unlockedmigrationcontroller.WrappedTokenID(label)))
		s.Require().NoError(err)
		if !other.Equal(holder) || holder.Equal(s.zero) {
			s.T().Skipf("%s.eth no longer shares a wrapped holder with test.eth", label)
		}
	}

	approve, err := erc1155.EncodeSetApprovalForAll(s.contract, true)
	s.Require().NoError(err)
	groups := [][]*unlockedmigrationcontroller.MigrationData{
		{unlockedmigrationcontroller.NewMigrationData("test", s.newOwner, s.zero, s.zero), unlockedmigrationcontroller.NewMigrationData("alice", s.newOwner, s.zero, s.zero)},
		{unlockedmigrationcontroller.NewMigrationData("ens", s.newOwner, s.zero, s.zero)},
	}
	migrate, err := EncodeMigrate(nil, groups, nil, nil)
	s.Require().NoError(err)
	results, err := bind.Simulate(s.ctx, s.client, nil, []bind.SimulateCall{
		bind.NewSimulateCall(holder, s.nameWrapper, nil, approve),
		bind.NewSimulateCall(holder, s.contract, nil, migrate),
	})
	s.Require().NoError(err)
	s.Require().True(results[1].Success, "migrate reverted: %v", MapRevertError(results[1].Error))
	registered, err := permissionedregistry.ExtractLabelsRegistered(results[1].Logs)
	s.Require().NoError(err)
	s.Require().Len(registered, 3)
	for i, label := range []string{"test", "alice", "ens"} {
		s.Require().Equal(label, registered[i].Label)
		s.Require().True(registered[i].Contract.Equal(s.ethRegistry))
		s.Require().True(registered[i].Owner.Equal(s.newOwner))
	}

	s.T().Logf("MigrationHelper Test03UnlockedGroupsBatchAndSingle Result")
	s.T().Logf("\t[test alice] batch + [ens] single of %s -> %d LabelRegistered (gas %d)", holder, len(registered), results[1].GasUsed)
}

func (s *MigrationHelperSuite) Test04LockedParentAndChildMigrateTogether() {
	var parent, child string
	var holder *types.Address
	for _, pair := range [][2]string{{"bnmig-leg-parent-0053-r04", "child-0053"}, {"bnmig-leg-parent-0054-r04", "child-0054"}, {"bnmig-hs-parent-0817-r04", "child-0817"}, {"bnmig-hn-parent-0834-r04", "child-0834"}} {
		var owners []*types.Address
		for _, name := range []string{pair[0], pair[1] + "." + pair[0]} {
			data, err := s.getDataFn.EncodeCall(unlockedmigrationcontroller.WrappedTokenID(name))
			s.Require().NoError(err)
			raw, err := bind.Call(s.ctx, s.client, nil, s.nameWrapper, data)
			s.Require().NoError(err)
			vals, err := s.getDataFn.DecodeReturn(raw)
			s.Require().NoError(err)
			owner, fuses, expiry := vals[0].(*types.Address), vals[1].(uint32), vals[2].(uint64)
			if fuses&0x1 == 0 || fuses&0x4 != 0 || owner.Equal(s.zero) || time.Unix(int64(expiry), 0).Before(time.Now().Add(s.GraceMargin)) {
				break
			}
			owners = append(owners, owner)
		}
		if len(owners) == 2 && owners[0].Equal(owners[1]) {
			parent, child, holder = pair[0], pair[1], owners[0]
			break
		}
	}
	if parent == "" {
		s.T().Skip("no locked parent with a locked child left among the candidates")
	}

	approve, err := erc1155.EncodeSetApprovalForAll(s.contract, true)
	s.Require().NoError(err)
	migrate, err := EncodeMigrate(nil, nil,
		[][]*unlockedmigrationcontroller.MigrationData{{unlockedmigrationcontroller.NewMigrationData(parent, s.newOwner, s.zero, s.zero)}},
		[]*LockedChildren{NewLockedChildren(parent+".eth", [][]*unlockedmigrationcontroller.MigrationData{{unlockedmigrationcontroller.NewMigrationData(child, s.newOwner, s.zero, s.zero)}})},
	)
	s.Require().NoError(err)
	getSubregistry, err := permissionedregistry.EncodeGetSubregistry(parent)
	s.Require().NoError(err)
	results, err := bind.Simulate(s.ctx, s.client, nil, []bind.SimulateCall{
		bind.NewSimulateCall(holder, s.nameWrapper, nil, approve),
		bind.NewSimulateCall(holder, s.contract, nil, migrate),
		bind.NewSimulateCall(holder, s.ethRegistry, nil, getSubregistry),
	})
	s.Require().NoError(err)
	if !results[1].Success {
		mapped := MapRevertError(results[1].Error)
		s.Require().ErrorIs(mapped, permissionedregistry.ErrLabelAlreadyRegistered)
		s.T().Skipf("%s.eth was migrated meanwhile: %v", parent, mapped)
	}
	registered, err := permissionedregistry.ExtractLabelsRegistered(results[1].Logs)
	s.Require().NoError(err)
	s.Require().Len(registered, 2)
	wrapperRegistry, err := permissionedregistry.DecodeAddress(results[2].ReturnData)
	s.Require().NoError(err)
	s.Require().Equal(parent, registered[0].Label)
	s.Require().True(registered[0].Contract.Equal(s.ethRegistry))
	s.Require().Equal(child, registered[1].Label)
	s.Require().True(registered[1].Contract.Equal(wrapperRegistry), "the child lands in its parent's new WrapperRegistry")
	s.Require().True(registered[1].Owner.Equal(s.newOwner))

	s.T().Logf("MigrationHelper Test04LockedParentAndChildMigrateTogether Result")
	s.T().Logf("\t%s.eth and %s.%s.eth of %s in one migrate (gas %d)", parent, child, parent, holder, results[1].GasUsed)
	s.T().Logf("\tparent -> %s, child -> WrapperRegistry %s", registered[0].Contract, wrapperRegistry)
}

func (s *MigrationHelperSuite) Test05ChildrenNeedAMigratedParent() {
	holder, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.nameWrapper, unlockedmigrationcontroller.WrappedTokenID("child-0053.bnmig-leg-parent-0053-r04")))
	s.Require().NoError(err)
	err = s.helper.CallMigrate(s.ctx, bind.NewCallOptions().WithFrom(holder), NewMigrateRequest(s.contract, nil, nil, nil, []*LockedChildren{
		NewLockedChildren("bnmig-leg-parent-0053-r04.eth", [][]*unlockedmigrationcontroller.MigrationData{{unlockedmigrationcontroller.NewMigrationData("child-0053", s.newOwner, s.zero, s.zero)}}),
	}))
	if !errors.Is(err, ErrParentNotMigrated) {
		s.Require().ErrorIs(err, unlockedmigrationcontroller.ErrUnknown)
		s.T().Skipf("bnmig-leg-parent-0053-r04.eth already has a v2 registry: %v", err)
	}
	typed, ok := errors.AsType[*ParentNotMigratedError](err)
	s.Require().True(ok)
	s.Require().Equal([]byte("\x19bnmig-leg-parent-0053-r04\x03eth\x00"), typed.Name)

	s.T().Logf("MigrationHelper Test05ChildrenNeedAMigratedParent Result")
	s.T().Logf("\tchild-0053 without its parent, from %s -> %v", holder, err)
}

func (s *MigrationHelperSuite) Test06StrangersAreNotOperators() {
	holder, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.baseRegistrar, unlockedmigrationcontroller.UnwrappedTokenID("abc")))
	s.Require().NoError(err)
	req := NewMigrateRequest(s.contract, []*unlockedmigrationcontroller.MigrationData{unlockedmigrationcontroller.NewMigrationData("abc", s.from, s.zero, s.zero)}, nil, nil, nil)

	called := s.helper.CallMigrate(s.ctx, bind.NewCallOptions().WithFrom(s.from), req)
	s.Require().ErrorIs(called, ErrNotApprovedOperator)
	typed, ok := errors.AsType[*NotApprovedOperatorError](called)
	s.Require().True(ok)
	s.Require().True(typed.NFT.Equal(s.baseRegistrar))
	s.Require().True(typed.Owner.Equal(holder))

	signed, hash, sent := s.helper.Migrate(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
	s.Require().ErrorIs(sent, ErrNotApprovedOperator)
	s.Require().Nil(signed)
	s.Require().Nil(hash)

	s.T().Logf("MigrationHelper Test06StrangersAreNotOperators Result")
	s.T().Logf("\tactor %s on %s's abc.eth -> %v", s.from, holder, called)
}

func (s *MigrationHelperSuite) Test07GroupsMustShareAnOwner() {
	first, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.nameWrapper, unlockedmigrationcontroller.WrappedTokenID("test")))
	s.Require().NoError(err)
	second, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.nameWrapper, unlockedmigrationcontroller.WrappedTokenID("widget")))
	s.Require().NoError(err)
	if first.Equal(second) || first.Equal(s.zero) || second.Equal(s.zero) {
		s.T().Skip("test.eth and widget.eth no longer have two distinct holders")
	}

	approveFirst, err := erc1155.EncodeSetApprovalForAll(first, true)
	s.Require().NoError(err)
	migrate, err := EncodeMigrate(nil, [][]*unlockedmigrationcontroller.MigrationData{{
		unlockedmigrationcontroller.NewMigrationData("test", s.newOwner, s.zero, s.zero),
		unlockedmigrationcontroller.NewMigrationData("widget", s.newOwner, s.zero, s.zero),
	}}, nil, nil)
	s.Require().NoError(err)
	results, err := bind.Simulate(s.ctx, s.client, nil, []bind.SimulateCall{
		bind.NewSimulateCall(second, s.nameWrapper, nil, approveFirst),
		bind.NewSimulateCall(first, s.contract, nil, migrate),
	})
	s.Require().NoError(err)
	s.Require().False(results[1].Success)
	mismatch := MapRevertError(results[1].Error)
	s.Require().ErrorIs(mismatch, ErrWrappedOwnerMismatch)
	typed, ok := errors.AsType[*unlockedmigrationcontroller.TokenError](mismatch)
	s.Require().True(ok)
	s.Require().Zero(typed.TokenID.Cmp(unlockedmigrationcontroller.WrappedTokenID("widget")))

	s.T().Logf("MigrationHelper Test07GroupsMustShareAnOwner Result")
	s.T().Logf("\t[test of %s, widget of %s] in one group -> %v", first, second, mismatch)
}

func (s *MigrationHelperSuite) Test08OwnersMustApproveTheHelper() {
	holder, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.nameWrapper, unlockedmigrationcontroller.WrappedTokenID("test")))
	s.Require().NoError(err)
	err = s.helper.CallMigrate(s.ctx, bind.NewCallOptions().WithFrom(holder), NewMigrateRequest(s.contract, nil, [][]*unlockedmigrationcontroller.MigrationData{{unlockedmigrationcontroller.NewMigrationData("test", s.newOwner, s.zero, s.zero)}}, nil, nil))
	s.Require().ErrorIs(err, unlockedmigrationcontroller.ErrUnknown)
	s.Require().ErrorContains(err, "caller is not owner nor approved")

	s.T().Logf("MigrationHelper Test08OwnersMustApproveTheHelper Result")
	s.T().Logf("\ttest.eth owner %s without approving the helper -> %v", holder, err)
}

func (s *MigrationHelperSuite) Test09ControllerErrorsSurfaceThroughTheHelper() {
	var label string
	var holder *types.Address
	for _, candidate := range []string{"namechain", "agent", "integration-tests"} {
		owner, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.baseRegistrar, unlockedmigrationcontroller.UnwrappedTokenID(candidate)))
		if err != nil || owner.Equal(s.nameWrapper) {
			continue
		}
		label, holder = candidate, owner
		break
	}
	if label == "" {
		s.T().Skip("no unwrapped v1 name already registered in v2 among the candidates")
	}
	approve, err := erc721.EncodeSetApprovalForAll(s.contract, true)
	s.Require().NoError(err)
	migrate, err := EncodeMigrate([]*unlockedmigrationcontroller.MigrationData{unlockedmigrationcontroller.NewMigrationData(label, holder, s.zero, s.zero)}, nil, nil, nil)
	s.Require().NoError(err)
	results, err := bind.Simulate(s.ctx, s.client, nil, []bind.SimulateCall{
		bind.NewSimulateCall(holder, s.baseRegistrar, nil, approve),
		bind.NewSimulateCall(holder, s.contract, nil, migrate),
	})
	s.Require().NoError(err)
	s.Require().False(results[1].Success)
	registered := MapRevertError(results[1].Error)
	s.Require().ErrorIs(registered, permissionedregistry.ErrLabelAlreadyRegistered)

	s.T().Logf("MigrationHelper Test09ControllerErrorsSurfaceThroughTheHelper Result")
	s.T().Logf("\t%s.eth of %s, already registered in v2 -> %v", label, holder, registered)
}
