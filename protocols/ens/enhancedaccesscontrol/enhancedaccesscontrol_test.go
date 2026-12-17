package enhancedaccesscontrol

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
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/ethregistrar"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type EnhancedAccessControlSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	ETHRegistrarHex     string
	PaymentTokenHex     string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration

	ctx    context.Context
	cancel context.CancelFunc

	client          rpc.Client
	eac             *EnhancedAccessControl
	key             *types.PrivateKey
	from            *types.Address
	registrar       *types.Address
	registry        *types.Address
	paymentToken    *types.Address
	delegate        *types.Address
	stranger        *types.Address
	nukeFn          *abi.Function
	label           string
	tokenID         *big.Int
	resource        *big.Int
	registerReceipt *core.Receipt
	roleSetResolver *big.Int
	roleRenew       *big.Int
	registration    *big.Int
	totalFee        *big.Int
}

func TestEnhancedAccessControlSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.ENS.ETHRegistrar == "" || c.Addresses.Protocol.ENS.PaymentToken == "" {
		t.Skip("testenv: no ETHRegistrar with a mintable payment token configured for this network")
	}

	suite.Run(t, &EnhancedAccessControlSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		ETHRegistrarHex:     c.Addresses.Protocol.ENS.ETHRegistrar,
		PaymentTokenHex:     c.Addresses.Protocol.ENS.PaymentToken,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             15 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
	})
}

func (s *EnhancedAccessControlSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.eac = New(s.client)
	s.totalFee = big.NewInt(0)
	s.registrar = types.MustNewAddressFromHex(s.ETHRegistrarHex)
	s.paymentToken = types.MustNewAddressFromHex(s.PaymentTokenHex)
	s.stranger = types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	s.nukeFn = abi.NewFunction("nuke", abi.NewTypes(abi.Address), nil)
	s.roleSetResolver = big.NewInt(1 << 24)
	s.roleRenew = big.NewInt(1 << 16)
	s.registration, _ = new(big.Int).SetString("1110000000000000000000000000000001100000", 16)
	registrar := ethregistrar.New(s.client)
	token := erc20.New(s.client)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	s.registry, err = registrar.ETHRegistry(s.ctx, nil, ethregistrar.NewContractRequest(s.registrar))
	s.Require().NoError(err)
	minAge, err := registrar.MinCommitmentAge(s.ctx, nil, ethregistrar.NewContractRequest(s.registrar))
	s.Require().NoError(err)
	duration, err := registrar.MinRegisterDuration(s.ctx, nil, ethregistrar.NewContractRequest(s.registrar))
	s.Require().NoError(err)

	mintData, err := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil).EncodeCall(s.from, big.NewInt(1_000_000_000))
	s.Require().NoError(err)
	signed, err := bind.Transact(s.ctx, s.client, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), s.paymentToken, mintData)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "mint reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	random := make([]byte, 6)
	_, err = rand.Read(random)
	s.Require().NoError(err)
	s.label = fmt.Sprintf("evmkit-eac-%x", random)
	s.delegate = types.NewAddressFromBytes(core.Keccak256([]byte(s.label)).Bytes()[12:])
	secret, err := ethregistrar.NewSecret()
	s.Require().NoError(err)
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	registration := ethregistrar.NewRegistration(s.label, s.from, secret, zero, zero, duration, [32]byte{})
	commitment, err := ethregistrar.ComputeCommitment(registration)
	s.Require().NoError(err)
	signed, err = registrar.Commit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), ethregistrar.NewCommitmentRequest(s.registrar, [32]byte(commitment.Bytes())))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "commit reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	var block core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", encoding.Hex.EncodeUint64(receipt.BlockNumber), false, &block)))
	committedAt := block.Timestamp

	price, err := registrar.GetRegisterPrice(s.ctx, nil, ethregistrar.NewPriceRequest(s.registrar, s.label, duration, s.paymentToken))
	s.Require().NoError(err)
	signed, err = token.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc20.NewApproveRequest(s.paymentToken, s.registrar, price.Total()))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approve reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	s.Require().Eventually(func() bool {
		var latest core.Block
		if err := s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &latest)); err != nil {
			return false
		}
		return latest.Timestamp >= committedAt+minAge
	}, 3*time.Minute, 2*time.Second, "commitment never reached MIN_COMMITMENT_AGE")

	signed, err = registrar.Register(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), ethregistrar.NewRegisterRequest(s.registrar, registration, s.paymentToken))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	s.registerReceipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(s.registerReceipt.Status, "register reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(s.registerReceipt.EffectiveGasPrice, new(big.Int).SetUint64(s.registerReceipt.GasUsed)))
	registered, err := ethregistrar.ExtractNamesRegistered(s.registerReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(registered, 1)
	s.tokenID = registered[0].TokenID
	changes, err := ExtractRolesChanged(s.registerReceipt.Logs)
	s.Require().NoError(err)
	for _, change := range changes {
		if change.Contract.Equal(s.registry) && change.Account.Equal(s.from) {
			s.resource = change.Resource
		}
	}
	s.Require().NotNil(s.resource, "register emitted no EACRolesChanged for the owner")

	s.T().Logf("SetupSuite: registry %s, actor %s, delegate %s, %s.eth token %s resource %s (tx %s)", s.registry, s.from, s.delegate, s.label, s.tokenID, s.resource, s.registerReceipt.TxHash)
}

func (s *EnhancedAccessControlSuite) TearDownSuite() {
	if s.key != nil && s.nukeFn != nil {
		ctx, cancel := context.WithTimeout(s.T().Context(), 2*time.Minute)
		defer cancel()
		nukeData, err := s.nukeFn.EncodeCall(s.from)
		if err == nil {
			var sent core.Transaction
			if sent, err = bind.Transact(ctx, s.client, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), s.paymentToken, nukeData); err == nil {
				if hash, err := sent.Hash(); err == nil {
					if receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout); err == nil && receipt.EffectiveGasPrice != nil {
						s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
					}
				}
			}
		}
		if err != nil {
			s.T().Logf("TearDownSuite: burning leftover payment tokens failed: %v", err)
		}
	}

	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("EnhancedAccessControlSuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *EnhancedAccessControlSuite) Test01RegistrySupportsTheInterface() {
	ok, err := s.eac.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.registry, IEnhancedAccessControlID))
	s.Require().NoError(err)
	s.Require().True(ok)
	ok, err = s.eac.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.registrar, IEnhancedAccessControlID))
	s.Require().NoError(err)
	s.Require().False(ok, "the Ownable ETHRegistrar has no enhanced access control")
	root, err := s.eac.RootResource(s.ctx, nil, NewContractRequest(s.registry))
	s.Require().NoError(err)
	s.Require().Zero(root.Sign())

	s.T().Logf("EnhancedAccessControl Test01RegistrySupportsTheInterface Result")
	s.T().Logf("\tregistry %s supports 0x%x, ROOT_RESOURCE %s; registrar %s does not", s.registry, IEnhancedAccessControlID, root, s.registrar)
}

func (s *EnhancedAccessControlSuite) Test02RegisterGrantsTheOwnerTokenRoles() {
	var ownerChange *RolesChangedEvent
	changes, err := ExtractRolesChanged(s.registerReceipt.Logs)
	s.Require().NoError(err)
	for i := range changes {
		if changes[i].Contract.Equal(s.registry) {
			ownerChange = &changes[i]
		}
	}
	s.Require().NotNil(ownerChange)
	s.Require().True(ownerChange.Account.Equal(s.from))
	s.Require().Zero(ownerChange.OldRoleBitmap.Sign())
	s.Require().Zero(ownerChange.NewRoleBitmap.Cmp(s.registration))

	roles, err := s.eac.Roles(s.ctx, nil, NewAccountRequest(s.registry, s.resource, s.from))
	s.Require().NoError(err)
	s.Require().Zero(roles.Cmp(s.registration))
	delegateRoles, err := s.eac.Roles(s.ctx, nil, NewAccountRequest(s.registry, s.resource, s.delegate))
	s.Require().NoError(err)
	s.Require().Zero(delegateRoles.Sign())
	has, err := s.eac.HasRoles(s.ctx, nil, NewRolesRequest(s.registry, s.resource, new(big.Int).Or(s.roleSetResolver, big.NewInt(1<<20)), s.from))
	s.Require().NoError(err)
	s.Require().True(has)
	has, err = s.eac.HasRoles(s.ctx, nil, NewRolesRequest(s.registry, s.resource, new(big.Int).Or(s.roleSetResolver, s.roleRenew), s.from))
	s.Require().NoError(err)
	s.Require().False(has, "hasRoles needs every role of the bitmap")
	root, err := s.eac.HasRootRoles(s.ctx, nil, NewRootRolesRequest(s.registry, s.roleSetResolver, s.from))
	s.Require().NoError(err)
	s.Require().False(root)

	count, err := s.eac.RoleCount(s.ctx, nil, NewResourceRequest(s.registry, s.resource))
	s.Require().NoError(err)
	s.Require().Zero(count.Cmp(s.registration), "one assignee per granted role")
	assignees, err := s.eac.GetAssigneeCount(s.ctx, nil, NewAssigneeRequest(s.registry, s.resource, s.roleSetResolver))
	s.Require().NoError(err)
	s.Require().Zero(assignees.Counts.Cmp(s.roleSetResolver))
	s.Require().Zero(assignees.Mask.Cmp(big.NewInt(0xf << 24)))
	s.Require().Equal(uint8(1), assignees.Of(6))
	assigned, err := s.eac.HasAssignees(s.ctx, nil, NewAssigneeRequest(s.registry, s.resource, s.roleSetResolver))
	s.Require().NoError(err)
	s.Require().True(assigned)
	assigned, err = s.eac.HasAssignees(s.ctx, nil, NewAssigneeRequest(s.registry, s.resource, s.roleRenew))
	s.Require().NoError(err)
	s.Require().False(assigned)
	only, err := s.eac.IsOnlyAssignee(s.ctx, nil, NewRolesRequest(s.registry, s.resource, s.roleSetResolver, s.from))
	s.Require().NoError(err)
	s.Require().True(only)

	s.T().Logf("EnhancedAccessControl Test02RegisterGrantsTheOwnerTokenRoles Result")
	s.T().Logf("\towner roles 0x%x in resource %s, role count 0x%x, set-resolver assignees %d", roles, s.resource, count, assignees.Of(6))
}

func (s *EnhancedAccessControlSuite) Test03MalformedRoleBitmapsRevertInViews() {
	_, err := s.eac.GetAssigneeCount(s.ctx, nil, NewAssigneeRequest(s.registry, s.resource, big.NewInt(2)))
	invalid, ok := errors.AsType[*InvalidRoleBitmapError](err)
	s.Require().True(ok, "%v", err)
	s.Require().Zero(invalid.RoleBitmap.Cmp(big.NewInt(2)))
	_, err = s.eac.HasAssignees(s.ctx, nil, NewAssigneeRequest(s.registry, s.resource, big.NewInt(0x30)))
	s.Require().ErrorIs(err, ErrInvalidRoleBitmap)
	_, err = s.eac.IsOnlyAssignee(s.ctx, nil, NewRolesRequest(s.registry, s.resource, big.NewInt(0x8), s.from))
	s.Require().ErrorIs(err, ErrInvalidRoleBitmap)

	s.T().Logf("EnhancedAccessControl Test03MalformedRoleBitmapsRevertInViews Result")
	s.T().Logf("\t%v", invalid)
}

func (s *EnhancedAccessControlSuite) Test04OwnerGrantsATokenRoleToADelegate() {
	added, err := s.eac.CallGrantRoles(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRolesRequest(s.registry, s.tokenID, s.roleSetResolver, s.delegate))
	s.Require().NoError(err)
	s.Require().True(added)

	signed, err := s.eac.GrantRoles(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRolesRequest(s.registry, s.tokenID, s.roleSetResolver, s.delegate))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "grantRoles reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	changes, err := ExtractRolesChanged(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(changes, 1)
	s.Require().True(changes[0].Contract.Equal(s.registry))
	s.Require().Zero(changes[0].Resource.Cmp(s.resource), "grantRoles maps the token id to its resource")
	s.Require().True(changes[0].Account.Equal(s.delegate))
	s.Require().Zero(changes[0].OldRoleBitmap.Sign())
	s.Require().Zero(changes[0].NewRoleBitmap.Cmp(s.roleSetResolver))

	roles, err := s.eac.Roles(s.ctx, nil, NewAccountRequest(s.registry, s.resource, s.delegate))
	s.Require().NoError(err)
	s.Require().Zero(roles.Cmp(s.roleSetResolver))
	has, err := s.eac.HasRoles(s.ctx, nil, NewRolesRequest(s.registry, s.resource, s.roleSetResolver, s.delegate))
	s.Require().NoError(err)
	s.Require().True(has)
	assignees, err := s.eac.GetAssigneeCount(s.ctx, nil, NewAssigneeRequest(s.registry, s.resource, s.roleSetResolver))
	s.Require().NoError(err)
	s.Require().Equal(uint8(2), assignees.Of(6))
	only, err := s.eac.IsOnlyAssignee(s.ctx, nil, NewRolesRequest(s.registry, s.resource, s.roleSetResolver, s.from))
	s.Require().NoError(err)
	s.Require().False(only)

	s.T().Logf("EnhancedAccessControl Test04OwnerGrantsATokenRoleToADelegate Result")
	s.T().Logf("\tgranted 0x%x to %s in tx %s (gas %d); set-resolver assignees now %d", s.roleSetResolver, s.delegate, receipt.TxHash, receipt.GasUsed, assignees.Of(6))
}

func (s *EnhancedAccessControlSuite) Test05RegrantingAHeldRoleChangesNothing() {
	added, err := s.eac.CallGrantRoles(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRolesRequest(s.registry, s.resource, s.roleSetResolver, s.delegate))
	s.Require().NoError(err)
	s.Require().False(added)

	signed, err := s.eac.GrantRoles(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRolesRequest(s.registry, s.resource, s.roleSetResolver, s.delegate))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	changes, err := ExtractRolesChanged(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(changes)
	assignees, err := s.eac.GetAssigneeCount(s.ctx, nil, NewAssigneeRequest(s.registry, s.resource, s.roleSetResolver))
	s.Require().NoError(err)
	s.Require().Equal(uint8(2), assignees.Of(6))

	s.T().Logf("EnhancedAccessControl Test05RegrantingAHeldRoleChangesNothing Result")
	s.T().Logf("\tno-op grant in tx %s emitted %d logs and no EACRolesChanged", receipt.TxHash, len(receipt.Logs))
}

func (s *EnhancedAccessControlSuite) Test06GrantsBeyondTheSenderAdminRolesAreRefused() {
	adminRole := new(big.Int).Lsh(s.roleSetResolver, 128)
	signed, err := s.eac.GrantRoles(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRolesRequest(s.registry, s.resource, adminRole, s.delegate))
	cannot, ok := errors.AsType[*AccountRolesError](err)
	s.Require().True(ok, "%v", err)
	s.Require().ErrorIs(err, ErrCannotGrantRoles)
	s.Require().Zero(cannot.Resource.Cmp(s.resource))
	s.Require().Zero(cannot.RoleBitmap.Cmp(adminRole))
	s.Require().True(cannot.Account.Equal(s.from), "the error names the sender, not the grantee")
	s.Require().Nil(signed)

	_, err = s.eac.CallGrantRoles(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRolesRequest(s.registry, s.resource, s.roleRenew, s.delegate))
	s.Require().ErrorIs(err, ErrCannotGrantRoles)
	_, err = s.eac.CallGrantRoles(s.ctx, bind.NewCallOptions().WithFrom(s.delegate), NewRolesRequest(s.registry, s.resource, s.roleSetResolver, s.stranger))
	delegateErr, ok := errors.AsType[*AccountRolesError](err)
	s.Require().True(ok, "%v", err)
	s.Require().True(delegateErr.Account.Equal(s.delegate), "a plain role holder holds no admin role")

	s.T().Logf("EnhancedAccessControl Test06GrantsBeyondTheSenderAdminRolesAreRefused Result")
	s.T().Logf("\tadmin role: %v", cannot)
	s.T().Logf("\tdelegate: %v", delegateErr)
}

func (s *EnhancedAccessControlSuite) Test07GrantingToTheZeroAccountIsInvalid() {
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	signed, err := s.eac.GrantRoles(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRolesRequest(s.registry, s.resource, s.roleSetResolver, zero))
	s.Require().ErrorIs(err, ErrInvalidAccount)
	s.Require().Nil(signed)

	s.T().Logf("EnhancedAccessControl Test07GrantingToTheZeroAccountIsInvalid Result")
	s.T().Logf("\t%v", err)
}

func (s *EnhancedAccessControlSuite) Test08RootRolesNeedRootAdminRoles() {
	signed, err := s.eac.GrantRootRoles(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRootRolesRequest(s.registry, s.roleSetResolver, s.delegate))
	grant, ok := errors.AsType[*AccountRolesError](err)
	s.Require().True(ok, "%v", err)
	s.Require().ErrorIs(err, ErrCannotGrantRoles)
	s.Require().Zero(grant.Resource.Sign())
	s.Require().Nil(signed)

	_, err = s.eac.CallRevokeRootRoles(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRootRolesRequest(s.registry, s.roleSetResolver, s.from))
	revoke, ok := errors.AsType[*AccountRolesError](err)
	s.Require().True(ok, "%v", err)
	s.Require().ErrorIs(err, ErrCannotRevokeRoles)
	s.Require().Zero(revoke.Resource.Sign())

	s.T().Logf("EnhancedAccessControl Test08RootRolesNeedRootAdminRoles Result")
	s.T().Logf("\tgrant: %v", grant)
	s.T().Logf("\trevoke: %v", revoke)
}

func (s *EnhancedAccessControlSuite) Test09StateOverrideRootAdminReachesRootChecks() {
	padded := make([]byte, 32)
	copy(padded[12:], s.from.Bytes())
	inner := make([]byte, 64)
	inner[63] = 2
	key := append(padded, core.Keccak256(inner).Bytes()...)
	var rootAdmin [32]byte
	new(big.Int).Or(s.roleSetResolver, new(big.Int).Lsh(s.roleSetResolver, 128)).FillBytes(rootAdmin[:])
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.registry, [32]byte(core.Keccak256(key).Bytes()), rootAdmin))

	root, err := s.eac.HasRootRoles(s.ctx, opts, NewRootRolesRequest(s.registry, s.roleSetResolver, s.from))
	s.Require().NoError(err)
	s.Require().True(root, "_roles lives in slot 2")
	has, err := s.eac.HasRoles(s.ctx, opts, NewRolesRequest(s.registry, big.NewInt(12345), s.roleSetResolver, s.from))
	s.Require().NoError(err)
	s.Require().True(has, "root roles apply to every resource")
	added, err := s.eac.CallGrantRootRoles(s.ctx, opts, NewRootRolesRequest(s.registry, s.roleSetResolver, s.delegate))
	s.Require().NoError(err)
	s.Require().True(added)
	_, grantErr := s.eac.CallGrantRoles(s.ctx, opts, NewRolesRequest(s.registry, big.NewInt(0), s.roleSetResolver, s.delegate))
	s.Require().ErrorIs(grantErr, ErrRootResourceNotAllowed)
	_, revokeErr := s.eac.CallRevokeRoles(s.ctx, opts, NewRolesRequest(s.registry, big.NewInt(0), s.roleSetResolver, s.from))
	s.Require().ErrorIs(revokeErr, ErrRootResourceNotAllowed)
	root, err = s.eac.HasRootRoles(s.ctx, nil, NewRootRolesRequest(s.registry, s.roleSetResolver, s.from))
	s.Require().NoError(err)
	s.Require().False(root, "eth_call changes nothing")

	s.T().Logf("EnhancedAccessControl Test09StateOverrideRootAdminReachesRootChecks Result")
	s.T().Logf("\tgrantRoles(0): %v", grantErr)
	s.T().Logf("\trevokeRoles(0): %v", revokeErr)
}

func (s *EnhancedAccessControlSuite) Test10StateOverrideAssigneeCountsHitTheNybbleBounds() {
	countKey := append(append([]byte{}, s.resource.FillBytes(make([]byte, 32))...), make([]byte, 32)...)
	countKey[63] = 3
	slot := [32]byte(core.Keccak256(countKey).Bytes())
	current, err := s.eac.RoleCount(s.ctx, nil, NewResourceRequest(s.registry, s.resource))
	s.Require().NoError(err)
	var full, empty [32]byte
	new(big.Int).Or(new(big.Int).AndNot(current, big.NewInt(0xf<<24)), big.NewInt(0xf<<24)).FillBytes(full[:])
	new(big.Int).AndNot(current, big.NewInt(0xf<<24)).FillBytes(empty[:])
	fullOpts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.registry, slot, full))
	emptyOpts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.registry, slot, empty))

	assignees, err := s.eac.GetAssigneeCount(s.ctx, fullOpts, NewAssigneeRequest(s.registry, s.resource, s.roleSetResolver))
	s.Require().NoError(err)
	s.Require().Equal(uint8(15), assignees.Of(6), "_roleCount lives in slot 3")
	_, err = s.eac.CallGrantRoles(s.ctx, fullOpts, NewRolesRequest(s.registry, s.resource, s.roleSetResolver, s.stranger))
	maxErr, ok := errors.AsType[*AssigneesError](err)
	s.Require().True(ok, "%v", err)
	s.Require().ErrorIs(err, ErrMaxAssignees)
	s.Require().Zero(maxErr.Resource.Cmp(s.resource))
	s.Require().Zero(maxErr.Role.Cmp(s.roleSetResolver))
	_, err = s.eac.CallRevokeRoles(s.ctx, emptyOpts, NewRolesRequest(s.registry, s.resource, s.roleSetResolver, s.delegate))
	minErr, ok := errors.AsType[*AssigneesError](err)
	s.Require().True(ok, "%v", err)
	s.Require().ErrorIs(err, ErrMinAssignees)

	s.T().Logf("EnhancedAccessControl Test10StateOverrideAssigneeCountsHitTheNybbleBounds Result")
	s.T().Logf("\t15 assignees: %v", maxErr)
	s.T().Logf("\t0 assignees: %v", minErr)
}

func (s *EnhancedAccessControlSuite) Test11RoleGatedRegistryCallsSurfaceUnauthorizedRoles() {
	setResolverData, err := abi.NewFunction("setResolver", abi.NewTypes(abi.Uint256, abi.Address), nil).EncodeCall(s.tokenID, s.stranger)
	s.Require().NoError(err)

	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.delegate), s.registry, setResolverData)
	s.Require().NoError(err, "the delegate holds ROLE_SET_RESOLVER")
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.stranger), s.registry, setResolverData)
	mapped := MapRevertError(err)
	unauthorized, ok := errors.AsType[*AccountRolesError](mapped)
	s.Require().True(ok, "%v", mapped)
	s.Require().ErrorIs(mapped, ErrUnauthorizedAccountRoles)
	s.Require().Zero(unauthorized.Resource.Cmp(s.resource))
	s.Require().Zero(unauthorized.RoleBitmap.Cmp(s.roleSetResolver))
	s.Require().True(unauthorized.Account.Equal(s.stranger))

	s.T().Logf("EnhancedAccessControl Test11RoleGatedRegistryCallsSurfaceUnauthorizedRoles Result")
	s.T().Logf("\t%v", unauthorized)
}

func (s *EnhancedAccessControlSuite) Test12OwnerRevokesTheDelegate() {
	removed, err := s.eac.CallRevokeRoles(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRolesRequest(s.registry, s.resource, s.roleSetResolver, s.delegate))
	s.Require().NoError(err)
	s.Require().True(removed)

	signed, err := s.eac.RevokeRoles(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRolesRequest(s.registry, s.resource, s.roleSetResolver, s.delegate))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "revokeRoles reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	changes, err := ExtractRolesChanged(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(changes, 1)
	s.Require().True(changes[0].Account.Equal(s.delegate))
	s.Require().Zero(changes[0].Resource.Cmp(s.resource))
	s.Require().Zero(changes[0].OldRoleBitmap.Cmp(s.roleSetResolver))
	s.Require().Zero(changes[0].NewRoleBitmap.Sign())

	roles, err := s.eac.Roles(s.ctx, nil, NewAccountRequest(s.registry, s.resource, s.delegate))
	s.Require().NoError(err)
	s.Require().Zero(roles.Sign())
	only, err := s.eac.IsOnlyAssignee(s.ctx, nil, NewRolesRequest(s.registry, s.resource, s.roleSetResolver, s.from))
	s.Require().NoError(err)
	s.Require().True(only)
	removed, err = s.eac.CallRevokeRoles(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRolesRequest(s.registry, s.resource, s.roleSetResolver, s.delegate))
	s.Require().NoError(err)
	s.Require().False(removed)

	s.T().Logf("EnhancedAccessControl Test12OwnerRevokesTheDelegate Result")
	s.T().Logf("\trevoked 0x%x from %s in tx %s; owner is the only set-resolver assignee again", s.roleSetResolver, s.delegate, receipt.TxHash)
}
