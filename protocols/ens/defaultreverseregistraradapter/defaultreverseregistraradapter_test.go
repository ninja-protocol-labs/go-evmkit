package defaultreverseregistraradapter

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
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/defaultreverseregistrar"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type DefaultReverseRegistrarAdapterSuite struct {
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
	adapter   *DefaultReverseRegistrarAdapter
	registrar *defaultreverseregistrar.DefaultReverseRegistrar
	key       *types.PrivateKey
	from      *types.Address
	contract  *types.Address
	reverse   *types.Address
	registry  *types.Address
	factory   *types.Address
	wallet    *types.Address
	totalFee  *big.Int
}

func TestDefaultReverseRegistrarAdapterSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.ENS.DefaultReverseRegistrarAdapter == "" {
		t.Skip("testenv: no ENSv2 DefaultReverseRegistrarAdapter configured for this network")
	}

	suite.Run(t, &DefaultReverseRegistrarAdapterSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		AdapterHex:          c.Addresses.Protocol.ENS.DefaultReverseRegistrarAdapter,
		RegistrarHex:        c.Addresses.Protocol.ENS.DefaultReverseRegistrar,
		RegistryHex:         c.Addresses.Protocol.ENS.Registry,
		WalletCode:          testenv.ERC1271WalletByteCodeHex,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
	})
}

func (s *DefaultReverseRegistrarAdapterSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.adapter = New(s.client)
	s.registrar = defaultreverseregistrar.New(s.client)
	s.totalFee = big.NewInt(0)
	s.contract = types.MustNewAddressFromHex(s.AdapterHex)
	s.reverse = types.MustNewAddressFromHex(s.RegistrarHex)
	s.registry = types.MustNewAddressFromHex(s.RegistryHex)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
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

	s.T().Logf("SetupSuite: adapter %s over default registrar %s, HCA factory %s, Ownable wallet %s owned by actor %s (deploy %s, gas %d)", s.contract, s.reverse, s.factory, s.wallet, s.from, hash, receipt.GasUsed)
}

func (s *DefaultReverseRegistrarAdapterSuite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("DefaultReverseRegistrarAdapterSuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *DefaultReverseRegistrarAdapterSuite) Test01AdapterReportsItsSurface() {
	for _, id := range []erc165.InterfaceID{IDefaultReverseRegistrarAdapterID, IContractNamerID, {0x01, 0xff, 0xc9, 0xa7}} {
		ok, err := s.adapter.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, id))
		s.Require().NoError(err)
		s.Require().True(ok, "0x%x", id)
	}
	ok, err := s.adapter.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, erc165.InterfaceID{0xff, 0xff, 0xff, 0xff}))
	s.Require().NoError(err)
	s.Require().False(ok)

	reverse, err := s.adapter.DefaultReverseRegistrar(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	s.Require().True(reverse.Equal(s.reverse))
	controller, err := s.registrar.Controllers(s.ctx, nil, defaultreverseregistrar.NewControllerRequest(s.reverse, s.contract))
	s.Require().NoError(err)
	s.Require().True(controller, "the adapter must be a controller of the default registrar")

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

	s.T().Logf("DefaultReverseRegistrarAdapter Test01AdapterReportsItsSurface Result")
	s.T().Logf("\tDEFAULT_REVERSE_REGISTRAR %s (controller %t), STANDALONE_HCA_FACTORY %s, CONTRACT_NAMER %s", reverse, controller, s.factory, namer)
	s.T().Logf("\tisContractNamer(%s) adapter %t, namer %t", s.from, viaAdapter, direct)
}

func (s *DefaultReverseRegistrarAdapterSuite) Test02SetNameForAnOwnedContract() {
	name := fmt.Sprintf("evmkit-%d.eth", time.Now().Unix())
	req := NewSetNameRequest(s.contract, s.wallet, name)
	s.Require().NoError(s.adapter.CallSetName(s.ctx, bind.NewCallOptions().WithFrom(s.from), req))

	signed, err := s.adapter.SetName(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setName reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	changes, err := defaultreverseregistrar.ExtractNamesForAddrChanged(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(changes, 1)
	s.Require().True(changes[0].Contract.Equal(s.reverse))
	s.Require().True(changes[0].Addr.Equal(s.wallet))
	s.Require().Equal(name, changes[0].Name)
	stored, err := s.registrar.NameForAddr(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), defaultreverseregistrar.NewAddrRequest(s.reverse, s.wallet))
	s.Require().NoError(err)
	s.Require().Equal(name, stored)

	s.T().Logf("DefaultReverseRegistrarAdapter Test02SetNameForAnOwnedContract Result")
	s.T().Logf("\tsetName(wallet %s, %q) by its owner %s -> nameForAddr %q", s.wallet, name, s.from, stored)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *DefaultReverseRegistrarAdapterSuite) Test03EmptyNameClearsTheRecord() {
	signed, err := s.adapter.SetName(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetNameRequest(s.contract, s.wallet, ""))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setName reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	changes, err := defaultreverseregistrar.ExtractNamesForAddrChanged(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(changes, 1)
	s.Require().True(changes[0].Addr.Equal(s.wallet))
	s.Require().Empty(changes[0].Name)
	stored, err := s.registrar.NameForAddr(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), defaultreverseregistrar.NewAddrRequest(s.reverse, s.wallet))
	s.Require().NoError(err)
	s.Require().Empty(stored)

	s.T().Logf("DefaultReverseRegistrarAdapter Test03EmptyNameClearsTheRecord Result")
	s.T().Logf("\tsetName(wallet %s, \"\") -> nameForAddr %q", s.wallet, stored)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *DefaultReverseRegistrarAdapterSuite) Test04SelfNamingNeedsNoOwnership() {
	s.Require().NoError(s.adapter.CallSetName(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewSetNameRequest(s.contract, s.from, "self.eth")))

	s.T().Logf("DefaultReverseRegistrarAdapter Test04SelfNamingNeedsNoOwnership Result")
	s.T().Logf("\tsetName(%s, \"self.eth\") from itself simulates without revert", s.from)
}

func (s *DefaultReverseRegistrarAdapterSuite) Test05ForeignAccountsAreUnauthorizedNamers() {
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	stranger := core.PubkeyToAddress(strangerKey.PublicKey())

	eoa := s.adapter.CallSetName(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewSetNameRequest(s.contract, stranger, "stranger.eth"))
	s.Require().ErrorIs(eoa, ErrUnauthorizedNamer)
	typed, ok := errors.AsType[*AddressError](eoa)
	s.Require().True(ok)
	s.Require().True(typed.Address.Equal(s.from))

	unowned := s.adapter.CallSetName(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewSetNameRequest(s.contract, s.registry, "registry.eth"))
	s.Require().ErrorIs(unowned, ErrUnauthorizedNamer)

	signed, sent := s.adapter.SetName(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetNameRequest(s.contract, s.reverse, "registrar.eth"))
	s.Require().ErrorIs(sent, ErrUnauthorizedNamer, "the default registrar is Ownable but not owned by the actor")
	s.Require().Nil(signed)

	s.T().Logf("DefaultReverseRegistrarAdapter Test05ForeignAccountsAreUnauthorizedNamers Result")
	s.T().Logf("\tEOA %s -> %v", stranger, eoa)
	s.T().Logf("\tregistry without owner() -> %v; registrar owned by someone else -> %v", unowned, sent)
}

func (s *DefaultReverseRegistrarAdapterSuite) Test06ContractNamerAccountMayBeNamed() {
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(strangerKey.PublicKey())
	approving, err := encoding.Hex.Decode("0x600160005260206000f3")
	s.Require().NoError(err)
	refusing, err := encoding.Hex.Decode("0x600060005260206000f3")
	s.Require().NoError(err)

	approved := s.adapter.CallSetName(s.ctx, bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithCode(account, approving)), NewSetNameRequest(s.contract, account, "namer.eth"))
	s.Require().NoError(approved)

	refused := s.adapter.CallSetName(s.ctx, bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithCode(account, refusing)), NewSetNameRequest(s.contract, account, "namer.eth"))
	s.Require().ErrorIs(refused, ErrUnauthorizedNamer)

	s.T().Logf("DefaultReverseRegistrarAdapter Test06ContractNamerAccountMayBeNamed Result")
	s.T().Logf("\taccount %s whose owner() is 0x..01 and isContractNamer is true -> simulates without revert", account)
	s.T().Logf("\tsame account answering false -> %v", refused)
}

func (s *DefaultReverseRegistrarAdapterSuite) Test07SetNameWithHCARejectsAnUncertifiedCaller() {
	called := s.adapter.CallSetNameWithHCA(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewSetNameRequest(s.contract, s.from, "hca.eth"))
	s.Require().ErrorIs(called, ErrHCADeploymentNotTrusted)
	typed, ok := errors.AsType[*AddressError](called)
	s.Require().True(ok)
	s.Require().True(typed.Address.Equal(s.from))

	signed, sent := s.adapter.SetNameWithHCA(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetNameRequest(s.contract, s.from, "hca.eth"))
	s.Require().ErrorIs(sent, ErrHCADeploymentNotTrusted)
	s.Require().Nil(signed)

	s.T().Logf("DefaultReverseRegistrarAdapter Test07SetNameWithHCARejectsAnUncertifiedCaller Result")
	s.T().Logf("\tsetNameWithHCA from %s -> %v", s.from, called)
}

func (s *DefaultReverseRegistrarAdapterSuite) Test08SetNameWithHCAFollowsTheCertifiedOwner() {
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

	s.Require().NoError(s.adapter.CallSetNameWithHCA(s.ctx, opts, NewSetNameRequest(s.contract, owner, "hca.eth")))

	mismatch := s.adapter.CallSetNameWithHCA(s.ctx, opts, NewSetNameRequest(s.contract, other, "hca.eth"))
	s.Require().ErrorIs(mismatch, ErrHCAOwnerMismatch)
	typed, ok := errors.AsType[*HCAOwnerMismatchError](mismatch)
	s.Require().True(ok)
	s.Require().True(typed.Account.Equal(other))
	s.Require().True(typed.HCAOwner.Equal(owner))

	s.T().Logf("DefaultReverseRegistrarAdapter Test08SetNameWithHCAFollowsTheCertifiedOwner Result")
	s.T().Logf("\toverride hcaOwners[%s] = %s at slot 0x%x -> setNameWithHCA(%s) simulates without revert", s.from, owner, slot, owner)
	s.T().Logf("\tsetNameWithHCA(%s) -> %v", other, mismatch)
}
