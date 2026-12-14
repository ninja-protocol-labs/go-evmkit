package unlockedmigrationcontroller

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
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
)

type UnlockedMigrationControllerSuite struct {
	suite.Suite

	RPCURL        string
	PrivateKeyHex string
	ControllerHex string
	Timeout       time.Duration

	ctx    context.Context
	cancel context.CancelFunc

	client        rpc.Client
	controller    *UnlockedMigrationController
	nft           *erc721.ERC721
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

func TestUnlockedMigrationControllerSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.ENS.UnlockedMigrationController == "" {
		t.Skip("testenv: no ENSv2 UnlockedMigrationController configured for this network")
	}

	suite.Run(t, &UnlockedMigrationControllerSuite{
		RPCURL:        c.RPCURL,
		PrivateKeyHex: c.ActorPrivateKeyHex,
		ControllerHex: c.Addresses.Protocol.ENS.UnlockedMigrationController,
		Timeout:       10 * time.Minute,
	})
}

func (s *UnlockedMigrationControllerSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.controller = New(s.client)
	s.nft = erc721.New(s.client)
	s.contract = types.MustNewAddressFromHex(s.ControllerHex)
	s.zero = types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	ownerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.newOwner = core.PubkeyToAddress(ownerKey.PublicKey())

	req := NewContractRequest(s.contract)
	s.nameWrapper, err = s.controller.NameWrapper(s.ctx, nil, req)
	s.Require().NoError(err)
	s.ethRegistry, err = s.controller.ETHRegistry(s.ctx, nil, req)
	s.Require().NoError(err)
	s.graveyard, err = s.controller.Graveyard(s.ctx, nil, req)
	s.Require().NoError(err)
	registrarFn := abi.NewFunction("registrar", nil, abi.NewTypes(abi.Address))
	raw, err := bind.Call(s.ctx, s.client, nil, s.nameWrapper, registrarFn.SelectorBytes())
	s.Require().NoError(err)
	s.baseRegistrar, err = registrarFn.DecodeSingleReturn[*types.Address](raw)
	s.Require().NoError(err)

	s.T().Logf("SetupSuite: controller %s, NameWrapper %s, BaseRegistrar %s, v2 .eth registry %s, graveyard %s; v2 owner for simulated migrations %s", s.contract, s.nameWrapper, s.baseRegistrar, s.ethRegistry, s.graveyard, s.newOwner)
}

func (s *UnlockedMigrationControllerSuite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *UnlockedMigrationControllerSuite) Test01ControllerReportsItsSurface() {
	for _, id := range [][4]byte{IERC1155ReceiverID, IERC721ReceiverID, IContractNamerID, {0x01, 0xff, 0xc9, 0xa7}} {
		ok, err := s.controller.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, id))
		s.Require().NoError(err)
		s.Require().True(ok, "0x%x", id)
	}
	ok, err := s.controller.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, [4]byte{0xff, 0xff, 0xff, 0xff}))
	s.Require().NoError(err)
	s.Require().False(ok)

	namer, err := s.controller.ContractNamer(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	for _, addr := range []*types.Address{s.nameWrapper, s.baseRegistrar, s.ethRegistry, namer} {
		var code string
		s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetCode("code", addr.String(), rpc.BlockTagLatest, &code)))
		s.Require().NotEqual("0x", code, "%s must be a contract", addr)
	}
	viaController, err := s.controller.IsContractNamer(s.ctx, nil, NewNamerRequest(s.contract, s.from))
	s.Require().NoError(err)
	direct, err := s.controller.IsContractNamer(s.ctx, nil, NewNamerRequest(namer, s.from))
	s.Require().NoError(err)
	s.Require().Equal(direct, viaController, "isContractNamer delegates to CONTRACT_NAMER")

	s.T().Logf("UnlockedMigrationController Test01ControllerReportsItsSurface Result")
	s.T().Logf("\tNAME_WRAPPER %s (registrar %s), ETH_REGISTRY %s, GRAVEYARD %s, CONTRACT_NAMER %s", s.nameWrapper, s.baseRegistrar, s.ethRegistry, s.graveyard, namer)
	s.T().Logf("\tisContractNamer(%s) controller %t, namer %t", s.from, viaController, direct)
}

func (s *UnlockedMigrationControllerSuite) Test02UnwrappedNameMigratesIntoV2() {
	var label string
	var holder *types.Address
	for _, candidate := range []string{"abc", "xyz", "web3", "dao", "defi", "cat"} {
		owner, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.baseRegistrar, UnwrappedTokenID(candidate)))
		if err != nil || owner.Equal(s.nameWrapper) {
			continue
		}
		findOwner, err := permissionedregistry.EncodeFindOwner(candidate)
		s.Require().NoError(err)
		raw, err := bind.Call(s.ctx, s.client, nil, s.ethRegistry, findOwner)
		s.Require().NoError(err)
		v2Owner, err := permissionedregistry.DecodeAddress(raw)
		s.Require().NoError(err)
		if v2Owner.Equal(s.zero) {
			label, holder = candidate, owner
			break
		}
	}
	if label == "" {
		s.T().Skip("no unwrapped, unmigrated v1 name among the candidates")
	}

	md := NewMigrationData(label, s.newOwner, s.zero, s.zero)
	s.Require().NoError(s.controller.CallMigrateUnwrapped(s.ctx, bind.NewCallOptions().WithFrom(holder), NewMigrateRequest(s.baseRegistrar, s.contract, holder, md)))

	migrate, err := EncodeMigrateUnwrapped(holder, s.contract, md)
	s.Require().NoError(err)
	findOwner, err := permissionedregistry.EncodeFindOwner(label)
	s.Require().NoError(err)
	ownerOf, err := erc721.EncodeOwnerOf(UnwrappedTokenID(label))
	s.Require().NoError(err)
	results, err := bind.Simulate(s.ctx, s.client, nil, []bind.SimulateCall{
		bind.NewSimulateCall(holder, s.baseRegistrar, nil, migrate),
		bind.NewSimulateCall(holder, s.ethRegistry, nil, findOwner),
		bind.NewSimulateCall(holder, s.baseRegistrar, nil, ownerOf),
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
	v1Owner, err := erc721.DecodeOwnerOf(results[2].ReturnData)
	s.Require().NoError(err)
	s.Require().True(v1Owner.Equal(s.graveyard), "the v1 token is parked at the graveyard")

	s.T().Logf("UnlockedMigrationController Test02UnwrappedNameMigratesIntoV2 Result")
	s.T().Logf("\t%s.eth held by %s, simulated BaseRegistrar.safeTransferFrom to the controller (gas %d)", label, holder, results[0].GasUsed)
	s.T().Logf("\tv2 owner %s (LabelRegistered token %s, expiry %d); v1 token now at %s", v2Owner, registered[0].TokenID, registered[0].Expiry, v1Owner)
}

func (s *UnlockedMigrationControllerSuite) Test03WrappedNameMigratesIntoV2() {
	holder, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.nameWrapper, WrappedTokenID("test")))
	s.Require().NoError(err)
	if holder.Equal(s.zero) {
		s.T().Skip("test.eth is no longer wrapped")
	}

	md := NewMigrationData("test", s.newOwner, s.zero, s.zero)
	s.Require().NoError(s.controller.CallMigrateWrapped(s.ctx, bind.NewCallOptions().WithFrom(holder), NewMigrateRequest(s.nameWrapper, s.contract, holder, md)))

	migrate, err := EncodeMigrateWrapped(holder, s.contract, md)
	s.Require().NoError(err)
	findOwner, err := permissionedregistry.EncodeFindOwner("test")
	s.Require().NoError(err)
	ownerOf, err := erc721.EncodeOwnerOf(UnwrappedTokenID("test"))
	s.Require().NoError(err)
	results, err := bind.Simulate(s.ctx, s.client, nil, []bind.SimulateCall{
		bind.NewSimulateCall(holder, s.nameWrapper, nil, migrate),
		bind.NewSimulateCall(holder, s.ethRegistry, nil, findOwner),
		bind.NewSimulateCall(holder, s.baseRegistrar, nil, ownerOf),
	})
	s.Require().NoError(err)
	s.Require().True(results[0].Success, "migration reverted: %v", MapRevertError(results[0].Error))
	registered, err := permissionedregistry.ExtractLabelsRegistered(results[0].Logs)
	s.Require().NoError(err)
	s.Require().Len(registered, 1)
	s.Require().Equal("test", registered[0].Label)
	s.Require().True(registered[0].Owner.Equal(s.newOwner))
	v2Owner, err := permissionedregistry.DecodeAddress(results[1].ReturnData)
	s.Require().NoError(err)
	s.Require().True(v2Owner.Equal(s.newOwner))
	v1Owner, err := erc721.DecodeOwnerOf(results[2].ReturnData)
	s.Require().NoError(err)
	s.Require().True(v1Owner.Equal(s.graveyard), "the unwrapped v1 token is parked at the graveyard")

	s.T().Logf("UnlockedMigrationController Test03WrappedNameMigratesIntoV2 Result")
	s.T().Logf("\ttest.eth wrapped for %s, simulated NameWrapper.safeTransferFrom to the controller (gas %d)", holder, results[0].GasUsed)
	s.T().Logf("\tv2 owner %s; v1 BaseRegistrar token now at %s", v2Owner, v1Owner)
}

func (s *UnlockedMigrationControllerSuite) Test04WrappedBatchMigratesEveryName() {
	labels := []string{"test", "alice", "ens"}
	holder, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.nameWrapper, WrappedTokenID(labels[0])))
	s.Require().NoError(err)
	for _, label := range labels[1:] {
		other, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.nameWrapper, WrappedTokenID(label)))
		s.Require().NoError(err)
		if !other.Equal(holder) || holder.Equal(s.zero) {
			s.T().Skipf("%s.eth no longer shares a wrapped holder with %s.eth", label, labels[0])
		}
	}

	var mds []*MigrationData
	for _, label := range labels {
		mds = append(mds, NewMigrationData(label, s.newOwner, s.zero, s.zero))
	}
	migrate, err := EncodeMigrateWrappedBatch(holder, s.contract, mds)
	s.Require().NoError(err)
	results, err := bind.Simulate(s.ctx, s.client, nil, []bind.SimulateCall{bind.NewSimulateCall(holder, s.nameWrapper, nil, migrate)})
	s.Require().NoError(err)
	s.Require().True(results[0].Success, "batch migration reverted: %v", MapRevertError(results[0].Error))
	registered, err := permissionedregistry.ExtractLabelsRegistered(results[0].Logs)
	s.Require().NoError(err)
	s.Require().Len(registered, len(labels))
	for i, event := range registered {
		s.Require().Equal(labels[i], event.Label)
		s.Require().True(event.Owner.Equal(s.newOwner))
	}
	s.Require().NoError(s.controller.CallMigrateWrappedBatch(s.ctx, bind.NewCallOptions().WithFrom(holder), NewMigrateBatchRequest(s.nameWrapper, s.contract, holder, mds)))

	s.T().Logf("UnlockedMigrationController Test04WrappedBatchMigratesEveryName Result")
	s.T().Logf("\t%v wrapped for %s, simulated safeBatchTransferFrom -> %d LabelRegistered (gas %d)", labels, holder, len(registered), results[0].GasUsed)
}

func (s *UnlockedMigrationControllerSuite) Test05ZeroOwnerIsRejectedBeforeTheCall() {
	holder, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.nameWrapper, WrappedTokenID("test")))
	s.Require().NoError(err)
	wrapped := s.controller.CallMigrateWrapped(s.ctx, bind.NewCallOptions().WithFrom(holder), NewMigrateRequest(s.nameWrapper, s.contract, holder, NewMigrationData("test", s.zero, s.zero, s.zero)))
	s.Require().ErrorIs(wrapped, bind.ErrInvalidRequest)
	s.Require().NotErrorIs(wrapped, ErrInvalidOwner)

	unwrappedHolder, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.baseRegistrar, UnwrappedTokenID("abc")))
	s.Require().NoError(err)
	unwrapped := s.controller.CallMigrateUnwrapped(s.ctx, bind.NewCallOptions().WithFrom(unwrappedHolder), NewMigrateRequest(s.baseRegistrar, s.contract, unwrappedHolder, NewMigrationData("abc", s.zero, s.zero, s.zero)))
	s.Require().ErrorIs(unwrapped, bind.ErrInvalidRequest)
	s.Require().NotErrorIs(unwrapped, ErrInvalidOwner)

	s.T().Logf("UnlockedMigrationController Test05ZeroOwnerIsRejectedBeforeTheCall Result")
	s.T().Logf("\twrapped test.eth -> %v", wrapped)
	s.T().Logf("\tunwrapped abc.eth -> %v", unwrapped)
}

func (s *UnlockedMigrationControllerSuite) Test06AlreadyRegisteredNamesHitTheV2Registry() {
	var label string
	var holder *types.Address
	for _, candidate := range []string{"namechain", "agent", "integration-tests", "hello", "moon"} {
		owner, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.baseRegistrar, UnwrappedTokenID(candidate)))
		if err != nil || owner.Equal(s.nameWrapper) {
			continue
		}
		label, holder = candidate, owner
		break
	}
	if label == "" {
		s.T().Skip("no unwrapped v1 name already registered in v2 among the candidates")
	}

	err := s.controller.CallMigrateUnwrapped(s.ctx, bind.NewCallOptions().WithFrom(holder), NewMigrateRequest(s.baseRegistrar, s.contract, holder, NewMigrationData(label, s.newOwner, s.zero, s.zero)))
	s.Require().ErrorIs(err, permissionedregistry.ErrLabelAlreadyRegistered)

	s.T().Logf("UnlockedMigrationController Test06AlreadyRegisteredNamesHitTheV2Registry Result")
	s.T().Logf("\t%s.eth held by %s -> %v", label, holder, err)
}

func (s *UnlockedMigrationControllerSuite) Test07OnlyTheHolderCanMigrate() {
	holder, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.nameWrapper, WrappedTokenID("test")))
	s.Require().NoError(err)
	signed, hash, wrapped := s.controller.MigrateWrapped(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewMigrateRequest(s.nameWrapper, s.contract, holder, NewMigrationData("test", s.from, s.zero, s.zero)))
	s.Require().ErrorIs(wrapped, ErrUnknown)
	s.Require().ErrorContains(wrapped, "caller is not owner nor approved")
	s.Require().Nil(signed)
	s.Require().Nil(hash)

	unwrappedHolder, err := s.nft.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.baseRegistrar, UnwrappedTokenID("abc")))
	s.Require().NoError(err)
	_, _, unwrapped := s.controller.MigrateUnwrapped(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewMigrateRequest(s.baseRegistrar, s.contract, unwrappedHolder, NewMigrationData("abc", s.from, s.zero, s.zero)))
	s.Require().ErrorIs(unwrapped, ErrUnknown)
	s.Require().ErrorContains(unwrapped, "caller is not token owner or approved")

	s.T().Logf("UnlockedMigrationController Test07OnlyTheHolderCanMigrate Result")
	s.T().Logf("\tactor moving %s's test.eth -> %v", holder, wrapped)
	s.T().Logf("\tactor moving %s's abc.eth -> %v", unwrappedHolder, unwrapped)
}

func (s *UnlockedMigrationControllerSuite) Test08ReceiverHooksRejectDirectCalls() {
	onERC721Received := abi.NewFunction("onERC721Received", abi.NewTypes(abi.Address, abi.Address, abi.Uint256, abi.Bytes), abi.NewTypes(abi.Bytes4))
	data, err := onERC721Received.EncodeCall(s.from, s.from, UnwrappedTokenID("abc"), []byte{})
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.contract, data)
	direct := MapRevertError(err)
	s.Require().ErrorIs(direct, ErrUnauthorizedCaller)
	typed, ok := errors.AsType[*UnauthorizedCallerError](direct)
	s.Require().True(ok)
	s.Require().True(typed.Caller.Equal(s.from))

	onERC1155Received := abi.NewFunction("onERC1155Received", abi.NewTypes(abi.Address, abi.Address, abi.Uint256, abi.Uint256, abi.Bytes), abi.NewTypes(abi.Bytes4))
	data, err = onERC1155Received.EncodeCall(s.from, s.from, WrappedTokenID("test"), big.NewInt(1), []byte{})
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.contract, data)
	wrapped := MapRevertError(err)
	s.Require().ErrorIs(wrapped, ErrUnauthorizedCaller, "the ERC-1155 hook wraps the same error")

	s.T().Logf("UnlockedMigrationController Test08ReceiverHooksRejectDirectCalls Result")
	s.T().Logf("\tonERC721Received from %s -> %v", s.from, direct)
	s.T().Logf("\tonERC1155Received from %s -> %v", s.from, wrapped)
}
