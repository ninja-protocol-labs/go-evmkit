package reverseregistraradapter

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
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/reverseregistrar"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip137"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip181"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ReverseRegistrarAdapterSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	AdapterHex          string
	RegistrarHex        string
	RegistryHex         string
	WalletCode          string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration

	ctx    context.Context
	cancel context.CancelFunc

	client    rpc.Client
	adapter   *ReverseRegistrarAdapter
	registrar *reverseregistrar.ReverseRegistrar
	ens       *eip137.EIP137
	key       *types.PrivateKey
	from      *types.Address
	contract  *types.Address
	reverse   *types.Address
	registry  *types.Address
	resolver  *types.Address
	factory   *types.Address
	wallet    *types.Address
	totalFee  *big.Int
}

func TestReverseRegistrarAdapterSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.ENS.ReverseRegistrarAdapter == "" {
		t.Skip("testenv: no ENSv2 ReverseRegistrarAdapter configured for this network")
	}

	suite.Run(t, &ReverseRegistrarAdapterSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		AdapterHex:          c.Addresses.Protocol.ENS.ReverseRegistrarAdapter,
		RegistrarHex:        c.Addresses.Protocol.ENS.ReverseRegistrar,
		RegistryHex:         c.Addresses.Protocol.ENS.Registry,
		WalletCode:          testenv.ERC1271WalletByteCodeHex,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
	})
}

func (s *ReverseRegistrarAdapterSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.adapter = New(s.client)
	s.registrar = reverseregistrar.New(s.client)
	s.ens = eip137.New(s.client)
	s.totalFee = big.NewInt(0)
	s.contract = types.MustNewAddressFromHex(s.AdapterHex)
	s.reverse = types.MustNewAddressFromHex(s.RegistrarHex)
	s.registry = types.MustNewAddressFromHex(s.RegistryHex)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	s.resolver, err = s.registrar.DefaultResolver(s.ctx, nil, reverseregistrar.NewContractRequest(s.reverse))
	s.Require().NoError(err)
	s.factory, err = s.adapter.StandaloneHCAFactory(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)

	code, err := encoding.Hex.Decode(s.WalletCode)
	s.Require().NoError(err)
	signed, err := deploy.NewCreateDeployer(s.client).Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreateRequest(deploy.NewContractDeployment(code, abi.NewTypes(abi.Address), []any{s.from})))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "wallet deploy reverted")
	s.Require().NotNil(receipt.ContractAddress)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.wallet = receipt.ContractAddress

	s.T().Logf("SetupSuite: adapter %s over registrar %s, HCA factory %s, default resolver %s, Ownable wallet %s owned by actor %s (deploy %s, gas %d)", s.contract, s.reverse, s.factory, s.resolver, s.wallet, s.from, hash, receipt.GasUsed)
}

func (s *ReverseRegistrarAdapterSuite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ReverseRegistrarAdapterSuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ReverseRegistrarAdapterSuite) Test01AdapterReportsItsSurface() {
	for _, id := range []erc165.InterfaceID{IReverseRegistrarAdapterID, IContractNamerID, {0x01, 0xff, 0xc9, 0xa7}} {
		ok, err := s.adapter.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, id))
		s.Require().NoError(err)
		s.Require().True(ok, "0x%x", id)
	}
	ok, err := s.adapter.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, erc165.InterfaceID{0xff, 0xff, 0xff, 0xff}))
	s.Require().NoError(err)
	s.Require().False(ok)

	reverse, err := s.adapter.ReverseRegistrar(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	s.Require().True(reverse.Equal(s.reverse))
	controller, err := s.registrar.Controllers(s.ctx, nil, reverseregistrar.NewControllerRequest(s.reverse, s.contract))
	s.Require().NoError(err)
	s.Require().True(controller, "the adapter must be a controller of the registrar")

	namer, err := s.adapter.ContractNamer(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	for _, addr := range []*types.Address{s.factory, namer} {
		var code string
		s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetCode("code", addr.String(), rpc.BlockTagLatest, &code)))
		s.Require().NotEqual("0x", code, "%s must be a contract", addr)
	}
	viaAdapter, err := s.adapter.IsContractNamer(s.ctx, nil, NewNamerRequest(s.contract, s.from))
	s.Require().NoError(err)
	direct, err := s.adapter.IsContractNamer(s.ctx, nil, NewNamerRequest(namer, s.from))
	s.Require().NoError(err)
	s.Require().Equal(direct, viaAdapter, "isContractNamer delegates to CONTRACT_NAMER")

	s.T().Logf("ReverseRegistrarAdapter Test01AdapterReportsItsSurface Result")
	s.T().Logf("\tREVERSE_REGISTRAR %s (controller %t), STANDALONE_HCA_FACTORY %s, CONTRACT_NAMER %s", reverse, controller, s.factory, namer)
	s.T().Logf("\tisContractNamer(%s) adapter %t, namer %t", s.from, viaAdapter, direct)
}

func (s *ReverseRegistrarAdapterSuite) Test02ClaimForAnOwnedContract() {
	req := NewClaimRequest(s.contract, s.wallet, s.resolver)
	simulated, err := s.adapter.CallClaim(s.ctx, bind.NewCallOptions().WithFrom(s.from), req)
	s.Require().NoError(err)
	s.Require().Equal(eip181.ReverseNode(s.wallet).String(), simulated.String())

	signed, err := s.adapter.Claim(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "claim reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	claims, err := reverseregistrar.ExtractReverseClaims(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(claims, 1)
	s.Require().True(claims[0].Contract.Equal(s.reverse))
	s.Require().True(claims[0].Addr.Equal(s.wallet))
	s.Require().Equal(simulated.String(), claims[0].Node.String())
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	owner, err := s.ens.Owner(s.ctx, at, eip137.NewNodeRequest(s.registry, simulated))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.from), "the adapter hands the record to the namer")
	resolver, err := s.ens.Resolver(s.ctx, at, eip137.NewNodeRequest(s.registry, simulated))
	s.Require().NoError(err)
	s.Require().True(resolver.Equal(s.resolver))

	s.T().Logf("ReverseRegistrarAdapter Test02ClaimForAnOwnedContract Result")
	s.T().Logf("\tclaim(wallet %s) by its owner %s -> node %s, registry owner %s, resolver %s", s.wallet, s.from, simulated, owner, resolver)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ReverseRegistrarAdapterSuite) Test03SelfClaimNeedsNoOwnership() {
	node, err := s.adapter.CallClaim(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewClaimRequest(s.contract, s.from, s.resolver))
	s.Require().NoError(err)
	s.Require().Equal(eip181.ReverseNode(s.from).String(), node.String())

	s.T().Logf("ReverseRegistrarAdapter Test03SelfClaimNeedsNoOwnership Result")
	s.T().Logf("\tclaim(%s) from itself -> node %s", s.from, node)
}

func (s *ReverseRegistrarAdapterSuite) Test04ForeignAccountsAreUnauthorizedNamers() {
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	stranger := core.PubkeyToAddress(strangerKey.PublicKey())

	_, eoa := s.adapter.CallClaim(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewClaimRequest(s.contract, stranger, s.resolver))
	s.Require().ErrorIs(eoa, ErrUnauthorizedNamer)
	typed, ok := errors.AsType[*AddressError](eoa)
	s.Require().True(ok)
	s.Require().True(typed.Address.Equal(s.from))

	_, unowned := s.adapter.CallClaim(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewClaimRequest(s.contract, s.registry, s.resolver))
	s.Require().ErrorIs(unowned, ErrUnauthorizedNamer)

	signed, sent := s.adapter.Claim(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewClaimRequest(s.contract, s.reverse, s.resolver))
	s.Require().ErrorIs(sent, ErrUnauthorizedNamer, "the registrar is Ownable but not owned by the actor")
	s.Require().Nil(signed)

	s.T().Logf("ReverseRegistrarAdapter Test04ForeignAccountsAreUnauthorizedNamers Result")
	s.T().Logf("\tEOA %s -> %v", stranger, eoa)
	s.T().Logf("\tregistry without owner() -> %v; registrar owned by someone else -> %v", unowned, sent)
}

func (s *ReverseRegistrarAdapterSuite) Test05ContractNamerAccountMayBeClaimed() {
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(strangerKey.PublicKey())
	approving, err := encoding.Hex.Decode("0x600160005260206000f3")
	s.Require().NoError(err)
	refusing, err := encoding.Hex.Decode("0x600060005260206000f3")
	s.Require().NoError(err)

	node, err := s.adapter.CallClaim(s.ctx, bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithCode(account, approving)), NewClaimRequest(s.contract, account, s.resolver))
	s.Require().NoError(err)
	s.Require().Equal(eip181.ReverseNode(account).String(), node.String())

	_, refused := s.adapter.CallClaim(s.ctx, bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithCode(account, refusing)), NewClaimRequest(s.contract, account, s.resolver))
	s.Require().ErrorIs(refused, ErrUnauthorizedNamer)

	s.T().Logf("ReverseRegistrarAdapter Test05ContractNamerAccountMayBeClaimed Result")
	s.T().Logf("\taccount %s whose owner() is 0x..01 and isContractNamer is true -> node %s", account, node)
	s.T().Logf("\tsame account answering false -> %v", refused)
}

func (s *ReverseRegistrarAdapterSuite) Test06ClaimWithHCARejectsAnUncertifiedCaller() {
	_, called := s.adapter.CallClaimWithHCA(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewClaimRequest(s.contract, s.from, s.resolver))
	s.Require().ErrorIs(called, ErrHCADeploymentNotTrusted)
	typed, ok := errors.AsType[*AddressError](called)
	s.Require().True(ok)
	s.Require().True(typed.Address.Equal(s.from))

	signed, sent := s.adapter.ClaimWithHCA(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewClaimRequest(s.contract, s.from, s.resolver))
	s.Require().ErrorIs(sent, ErrHCADeploymentNotTrusted)
	s.Require().Nil(signed)

	s.T().Logf("ReverseRegistrarAdapter Test06ClaimWithHCARejectsAnUncertifiedCaller Result")
	s.T().Logf("\tclaimWithHCA from %s -> %v", s.from, called)
}

func (s *ReverseRegistrarAdapterSuite) Test07ClaimWithHCAFollowsTheCertifiedOwner() {
	ownerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	owner := core.PubkeyToAddress(ownerKey.PublicKey())
	otherKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	other := core.PubkeyToAddress(otherKey.PublicKey())
	var slot, value [32]byte
	copy(slot[:], core.Keccak256(append(new(big.Int).SetBytes(s.from.Bytes()).FillBytes(make([]byte, 32)), new(big.Int).SetUint64(2).FillBytes(make([]byte, 32))...)).Bytes())
	copy(value[12:], owner.Bytes())
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.factory, slot, value))

	node, err := s.adapter.CallClaimWithHCA(s.ctx, opts, NewClaimRequest(s.contract, owner, s.resolver))
	s.Require().NoError(err)
	s.Require().Equal(eip181.ReverseNode(owner).String(), node.String())

	_, mismatch := s.adapter.CallClaimWithHCA(s.ctx, opts, NewClaimRequest(s.contract, other, s.resolver))
	s.Require().ErrorIs(mismatch, ErrHCAOwnerMismatch)
	typed, ok := errors.AsType[*HCAOwnerMismatchError](mismatch)
	s.Require().True(ok)
	s.Require().True(typed.Account.Equal(other))
	s.Require().True(typed.HCAOwner.Equal(owner))

	s.T().Logf("ReverseRegistrarAdapter Test07ClaimWithHCAFollowsTheCertifiedOwner Result")
	s.T().Logf("\toverride hcaOwners[%s] = %s at slot 0x%x -> claimWithHCA(%s) node %s", s.from, owner, slot, owner, node)
	s.T().Logf("\tclaimWithHCA(%s) -> %v", other, mismatch)
}
