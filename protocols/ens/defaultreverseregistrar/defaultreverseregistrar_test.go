package defaultreverseregistrar

import (
	"context"
	"crypto/rand"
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
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1014"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5313"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc6492"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type DefaultReverseRegistrarSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	NetworkRegistrarHex string
	ByteCode            string
	NicksFactoryHex     string
	WalletCode          string
	WalletRuntime       string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration

	ctx    context.Context
	cancel context.CancelFunc

	client        rpc.Client
	registrar     *DefaultReverseRegistrar
	key           *types.PrivateKey
	from          *types.Address
	network       *types.Address
	contract      *types.Address
	nicks         *types.Address
	deployReceipt *core.Receipt
	prefix        string
	totalFee      *big.Int
}

func TestDefaultReverseRegistrarSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.ENS.DefaultReverseRegistrar == "" {
		t.Skip("testenv: no ENS DefaultReverseRegistrar configured for this network")
	}

	suite.Run(t, &DefaultReverseRegistrarSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NetworkRegistrarHex: c.Addresses.Protocol.ENS.DefaultReverseRegistrar,
		ByteCode:            testenv.DefaultReverseRegistrarByteCodeHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		WalletCode:          testenv.ERC1271WalletByteCodeHex,
		WalletRuntime:       testenv.ERC1271WalletRuntimeHex,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
	})
}

func (s *DefaultReverseRegistrarSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.registrar = New(s.client)
	s.totalFee = big.NewInt(0)
	s.network = types.MustNewAddressFromHex(s.NetworkRegistrarHex)
	s.nicks = types.MustNewAddressFromHex(s.NicksFactoryHex)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())

	random := make([]byte, 6)
	_, err = rand.Read(random)
	s.Require().NoError(err)
	s.prefix = fmt.Sprintf("evmkit-drr-%x", random)

	code, err := encoding.Hex.Decode(s.ByteCode)
	s.Require().NoError(err)
	_, hash, err := deploy.NewCreateDeployer(s.client).Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreateRequest(deploy.NewContractDeployment(code, nil, nil)))
	s.Require().NoError(err)
	s.deployReceipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(s.deployReceipt.Status, "registrar deploy reverted")
	s.Require().NotNil(s.deployReceipt.ContractAddress)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(s.deployReceipt.EffectiveGasPrice, new(big.Int).SetUint64(s.deployReceipt.GasUsed)))
	s.contract = s.deployReceipt.ContractAddress

	s.T().Logf("SetupSuite: own DefaultReverseRegistrar %s (deploy %s, block %d, gas %d), network registrar %s, actor %s, prefix %s", s.contract, hash, s.deployReceipt.BlockNumber, s.deployReceipt.GasUsed, s.network, s.from, s.prefix)
}

func (s *DefaultReverseRegistrarSuite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("DefaultReverseRegistrarSuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *DefaultReverseRegistrarSuite) Test01RegistrarsReportTheirSurface() {
	for _, contract := range []*types.Address{s.contract, s.network} {
		for _, id := range [][4]byte{IDefaultReverseRegistrarID, IStandaloneReverseRegistrarID, {0x01, 0xff, 0xc9, 0xa7}} {
			ok, err := s.registrar.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(contract, id))
			s.Require().NoError(err)
			s.Require().True(ok, "%s 0x%x", contract, id)
		}
		for _, id := range [][4]byte{erc173.InterfaceID, {0xff, 0xff, 0xff, 0xff}} {
			ok, err := s.registrar.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(contract, id))
			s.Require().NoError(err)
			s.Require().False(ok, "%s 0x%x", contract, id)
		}
	}

	owner, err := s.registrar.Owner(s.ctx, nil, erc5313.NewOwnerRequest(s.contract))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.from))
	transfers, err := erc173.ExtractOwnershipTransfers(s.deployReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].Contract.Equal(s.contract))
	s.Require().True(transfers[0].PreviousOwner.Equal(types.NewAddressFromBytes(make([]byte, 20))))
	s.Require().True(transfers[0].NewOwner.Equal(s.from))

	networkOwner, err := s.registrar.Owner(s.ctx, nil, erc5313.NewOwnerRequest(s.network))
	s.Require().NoError(err)
	s.Require().False(networkOwner.Equal(types.NewAddressFromBytes(make([]byte, 20))))
	controller, err := s.registrar.Controllers(s.ctx, nil, NewControllerRequest(s.network, s.from))
	s.Require().NoError(err)
	s.Require().False(controller)
	controller, err = s.registrar.Controllers(s.ctx, nil, NewControllerRequest(s.contract, s.from))
	s.Require().NoError(err)
	s.Require().False(controller)
	name, err := s.registrar.NameForAddr(s.ctx, nil, NewAddrRequest(s.contract, s.from))
	s.Require().NoError(err)
	s.Require().Empty(name)

	s.T().Logf("DefaultReverseRegistrar Test01RegistrarsReportTheirSurface Result")
	s.T().Logf("\town %s owner %s, network %s owner %s", s.contract, owner, s.network, networkOwner)
	s.T().Logf("\tinterfaces 0x%x 0x%x 0x01ffc9a7 supported, ERC-173 0x%x not reported", IDefaultReverseRegistrarID, IStandaloneReverseRegistrarID, erc173.InterfaceID)
}

func (s *DefaultReverseRegistrarSuite) Test02SetNameNamesTheSender() {
	name := s.prefix + ".eth"
	_, hash, err := s.registrar.SetName(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetNameRequest(s.contract, name))
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setName reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractNamesForAddrChanged(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Contract.Equal(s.contract))
	s.Require().True(events[0].Addr.Equal(s.from))
	s.Require().Equal(name, events[0].Name)
	got, err := s.registrar.NameForAddr(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewAddrRequest(s.contract, s.from))
	s.Require().NoError(err)
	s.Require().Equal(name, got)

	s.T().Logf("DefaultReverseRegistrar Test02SetNameNamesTheSender Result")
	s.T().Logf("\tnameForAddr(%s) = %q", s.from, got)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *DefaultReverseRegistrarSuite) Test03SetNameEmptyClearsTheRecord() {
	_, hash, err := s.registrar.SetName(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetNameRequest(s.contract, ""))
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setName(\"\") reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractNamesForAddrChanged(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Addr.Equal(s.from))
	s.Require().Empty(events[0].Name)
	got, err := s.registrar.NameForAddr(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewAddrRequest(s.contract, s.from))
	s.Require().NoError(err)
	s.Require().Empty(got)

	s.T().Logf("DefaultReverseRegistrar Test03SetNameEmptyClearsTheRecord Result")
	s.T().Logf("\tnameForAddr(%s) = %q after clearing", s.from, got)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *DefaultReverseRegistrarSuite) Test04SetNameForAddrRejectsANonController() {
	target := types.NewAddressFromBytes(core.Keccak256([]byte(s.prefix + "/non-controller")).Bytes()[12:])
	signed, hash, err := s.registrar.SetNameForAddr(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetNameForAddrRequest(s.contract, target, s.prefix+".eth"))
	s.Require().ErrorIs(err, ErrNotController)
	s.Require().Nil(signed)
	s.Require().Nil(hash)

	signed, hash, err = s.registrar.SetNameForAddr(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetNameForAddrRequest(s.network, target, s.prefix+".eth"))
	s.Require().ErrorIs(err, ErrNotController)
	s.Require().Nil(signed)
	s.Require().Nil(hash)

	s.T().Logf("DefaultReverseRegistrar Test04SetNameForAddrRejectsANonController Result")
	s.T().Logf("\tsetNameForAddr(%s) on own and network registrars -> %v", target, err)
}

func (s *DefaultReverseRegistrarSuite) Test05SetControllerGatesSetNameForAddr() {
	target := types.NewAddressFromBytes(core.Keccak256([]byte(s.prefix + "/controlled")).Bytes()[12:])
	name := s.prefix + "-controlled.eth"

	_, enableHash, err := s.registrar.SetController(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetControllerRequest(s.contract, s.from, true))
	s.Require().NoError(err)
	enable, err := tx.WaitForReceipt(s.ctx, s.client, enableHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(enable.Status, "setController(true) reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(enable.EffectiveGasPrice, new(big.Int).SetUint64(enable.GasUsed)))
	changes, err := ExtractControllersChanged(enable.Logs)
	s.Require().NoError(err)
	s.Require().Len(changes, 1)
	s.Require().True(changes[0].Contract.Equal(s.contract))
	s.Require().True(changes[0].Controller.Equal(s.from))
	s.Require().True(changes[0].Enabled)
	enabled, err := s.registrar.Controllers(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(enable.BlockNumber)), NewControllerRequest(s.contract, s.from))
	s.Require().NoError(err)
	s.Require().True(enabled)

	_, setHash, err := s.registrar.SetNameForAddr(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetNameForAddrRequest(s.contract, target, name))
	s.Require().NoError(err)
	set, err := tx.WaitForReceipt(s.ctx, s.client, setHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(set.Status, "setNameForAddr reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(set.EffectiveGasPrice, new(big.Int).SetUint64(set.GasUsed)))
	events, err := ExtractNamesForAddrChanged(set.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Addr.Equal(target))
	s.Require().Equal(name, events[0].Name)
	got, err := s.registrar.NameForAddr(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(set.BlockNumber)), NewAddrRequest(s.contract, target))
	s.Require().NoError(err)
	s.Require().Equal(name, got)

	_, disableHash, err := s.registrar.SetController(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetControllerRequest(s.contract, s.from, false))
	s.Require().NoError(err)
	disable, err := tx.WaitForReceipt(s.ctx, s.client, disableHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(disable.Status, "setController(false) reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(disable.EffectiveGasPrice, new(big.Int).SetUint64(disable.GasUsed)))
	changes, err = ExtractControllersChanged(disable.Logs)
	s.Require().NoError(err)
	s.Require().Len(changes, 1)
	s.Require().False(changes[0].Enabled)
	enabled, err = s.registrar.Controllers(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(disable.BlockNumber)), NewControllerRequest(s.contract, s.from))
	s.Require().NoError(err)
	s.Require().False(enabled)

	s.T().Logf("DefaultReverseRegistrar Test05SetControllerGatesSetNameForAddr Result")
	s.T().Logf("\tcontroller %s enabled -> nameForAddr(%s) = %q -> disabled", s.from, target, got)
	s.T().Logf("\tTx: enable %s, setNameForAddr %s, disable %s", enableHash, setHash, disableHash)
}

func (s *DefaultReverseRegistrarSuite) Test06SetNameForAddrWithSignatureRelaysAnEOASignature() {
	signerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	signer := core.PubkeyToAddress(signerKey.PublicKey())
	name := s.prefix + "-signed.eth"
	var latest map[string]any
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &latest)))
	now, err := encoding.Hex.DecodeUint64(latest["timestamp"].(string))
	s.Require().NoError(err)
	expiry := now + 600

	digest, err := SetNameForAddrHash(s.contract, signer, expiry, name)
	s.Require().NoError(err)
	sig, err := signerKey.Sign(digest)
	s.Require().NoError(err)
	req := NewSetNameForAddrWithSignatureRequest(s.contract, signer, expiry, name, sig.LegacyBytes())
	s.Require().NoError(s.registrar.CallSetNameForAddrWithSignature(s.ctx, nil, req))

	_, hash, err := s.registrar.SetNameForAddrWithSignature(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setNameForAddrWithSignature reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractNamesForAddrChanged(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Addr.Equal(signer))
	s.Require().Equal(name, events[0].Name)
	got, err := s.registrar.NameForAddr(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewAddrRequest(s.contract, signer))
	s.Require().NoError(err)
	s.Require().Equal(name, got)
	relayer, err := s.registrar.NameForAddr(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewAddrRequest(s.contract, s.from))
	s.Require().NoError(err)
	s.Require().Empty(relayer, "the relayer's own record must stay untouched")

	s.T().Logf("DefaultReverseRegistrar Test06SetNameForAddrWithSignatureRelaysAnEOASignature Result")
	s.T().Logf("\tsigner %s signed digest %s (expiry %d = now+600), relayed by %s -> nameForAddr = %q", signer, digest, expiry, s.from, got)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *DefaultReverseRegistrarSuite) Test07NetworkRegistrarAcceptsTheDigest() {
	signerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	signer := core.PubkeyToAddress(signerKey.PublicKey())
	name := s.prefix + "-network.eth"
	var latest map[string]any
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &latest)))
	now, err := encoding.Hex.DecodeUint64(latest["timestamp"].(string))
	s.Require().NoError(err)

	digest, err := SetNameForAddrHash(s.network, signer, now+600, name)
	s.Require().NoError(err)
	sig, err := signerKey.Sign(digest)
	s.Require().NoError(err)
	s.Require().NoError(s.registrar.CallSetNameForAddrWithSignature(s.ctx, nil, NewSetNameForAddrWithSignatureRequest(s.network, signer, now+600, name, sig.LegacyBytes())))

	replayed := s.registrar.CallSetNameForAddrWithSignature(s.ctx, nil, NewSetNameForAddrWithSignatureRequest(s.contract, signer, now+600, name, sig.LegacyBytes()))
	s.Require().ErrorIs(replayed, ErrInvalidSignature, "the digest binds the registrar address")

	got, err := s.registrar.NameForAddr(s.ctx, nil, NewAddrRequest(s.network, signer))
	s.Require().NoError(err)
	s.Require().Empty(got, "eth_call must not write")

	s.T().Logf("DefaultReverseRegistrar Test07NetworkRegistrarAcceptsTheDigest Result")
	s.T().Logf("\tnetwork %s accepts signer %s for %q; replay on own %s -> %v", s.network, signer, name, s.contract, replayed)
}

func (s *DefaultReverseRegistrarSuite) Test08SignatureFailuresMapToSentinels() {
	signerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	signer := core.PubkeyToAddress(signerKey.PublicKey())
	otherKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	name := s.prefix + "-fail.eth"
	var latest map[string]any
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &latest)))
	now, err := encoding.Hex.DecodeUint64(latest["timestamp"].(string))
	s.Require().NoError(err)

	digest, err := SetNameForAddrHash(s.contract, signer, now+600, name)
	s.Require().NoError(err)
	otherSig, err := otherKey.Sign(digest)
	s.Require().NoError(err)
	wrongSigner := s.registrar.CallSetNameForAddrWithSignature(s.ctx, nil, NewSetNameForAddrWithSignatureRequest(s.contract, signer, now+600, name, otherSig.LegacyBytes()))
	s.Require().ErrorIs(wrongSigner, ErrInvalidSignature)

	sig, err := signerKey.Sign(digest)
	s.Require().NoError(err)
	wrongName := s.registrar.CallSetNameForAddrWithSignature(s.ctx, nil, NewSetNameForAddrWithSignatureRequest(s.contract, signer, now+600, name+"x", sig.LegacyBytes()))
	s.Require().ErrorIs(wrongName, ErrInvalidSignature)
	wrongExpiry := s.registrar.CallSetNameForAddrWithSignature(s.ctx, nil, NewSetNameForAddrWithSignatureRequest(s.contract, signer, now+601, name, sig.LegacyBytes()))
	s.Require().ErrorIs(wrongExpiry, ErrInvalidSignature)

	expiredDigest, err := SetNameForAddrHash(s.contract, signer, now-1, name)
	s.Require().NoError(err)
	expiredSig, err := signerKey.Sign(expiredDigest)
	s.Require().NoError(err)
	expired := s.registrar.CallSetNameForAddrWithSignature(s.ctx, nil, NewSetNameForAddrWithSignatureRequest(s.contract, signer, now-1, name, expiredSig.LegacyBytes()))
	s.Require().ErrorIs(expired, ErrSignatureExpired)

	farDigest, err := SetNameForAddrHash(s.contract, signer, now+MaxSignatureExpiry+600, name)
	s.Require().NoError(err)
	farSig, err := signerKey.Sign(farDigest)
	s.Require().NoError(err)
	tooHigh := s.registrar.CallSetNameForAddrWithSignature(s.ctx, nil, NewSetNameForAddrWithSignatureRequest(s.contract, signer, now+MaxSignatureExpiry+600, name, farSig.LegacyBytes()))
	s.Require().ErrorIs(tooHigh, ErrSignatureExpiryTooHigh)

	signed, hash, err := s.registrar.SetNameForAddrWithSignature(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetNameForAddrWithSignatureRequest(s.contract, signer, now-1, name, expiredSig.LegacyBytes()))
	s.Require().ErrorIs(err, ErrSignatureExpired)
	s.Require().Nil(signed)
	s.Require().Nil(hash)

	s.T().Logf("DefaultReverseRegistrar Test08SignatureFailuresMapToSentinels Result")
	s.T().Logf("\twrong signer %v; wrong name %v; wrong expiry %v", wrongSigner, wrongName, wrongExpiry)
	s.T().Logf("\texpiry now-1 %v; expiry now+%d %v; relay of expired -> %v", expired, MaxSignatureExpiry+600, tooHigh, err)
}

func (s *DefaultReverseRegistrarSuite) Test09ERC1271AccountSignsThroughItsOwner() {
	ownerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	owner := core.PubkeyToAddress(ownerKey.PublicKey())
	accountKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(accountKey.PublicKey())
	runtime, err := encoding.Hex.Decode(s.WalletRuntime)
	s.Require().NoError(err)
	var ownerSlot [32]byte
	copy(ownerSlot[12:], owner.Bytes())
	opts := bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(account, runtime).WithState(account, [32]byte{}, ownerSlot))
	name := s.prefix + "-wallet.eth"
	var latest map[string]any
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &latest)))
	now, err := encoding.Hex.DecodeUint64(latest["timestamp"].(string))
	s.Require().NoError(err)

	digest, err := SetNameForAddrHash(s.network, account, now+600, name)
	s.Require().NoError(err)
	sig, err := ownerKey.Sign(digest)
	s.Require().NoError(err)
	s.Require().NoError(s.registrar.CallSetNameForAddrWithSignature(s.ctx, opts, NewSetNameForAddrWithSignatureRequest(s.network, account, now+600, name, sig.LegacyBytes())))

	accountSig, err := accountKey.Sign(digest)
	s.Require().NoError(err)
	rejected := s.registrar.CallSetNameForAddrWithSignature(s.ctx, opts, NewSetNameForAddrWithSignatureRequest(s.network, account, now+600, name, accountSig.LegacyBytes()))
	s.Require().ErrorIs(rejected, ErrInvalidSignature, "with code at the account, ERC-1271 decides, not the account key")

	s.T().Logf("DefaultReverseRegistrar Test09ERC1271AccountSignsThroughItsOwner Result")
	s.T().Logf("\taccount %s (override: wallet runtime, owner %s) accepted on network %s; account key -> %v", account, owner, s.network, rejected)
}

func (s *DefaultReverseRegistrarSuite) Test10ERC6492CounterfactualAccountSigns() {
	ownerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	owner := core.PubkeyToAddress(ownerKey.PublicKey())
	code, err := encoding.Hex.Decode(s.WalletCode)
	s.Require().NoError(err)
	args, err := abi.Pack(abi.NewTypes(abi.Address), owner)
	s.Require().NoError(err)
	initCode := append(append([]byte{}, code...), args...)
	var salt [32]byte
	copy(salt[:], core.Keccak256(owner.Bytes()).Bytes())
	account := eip1014.Address(s.nicks, salt, initCode)
	name := s.prefix + "-counterfactual.eth"
	var latest map[string]any
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &latest)))
	now, err := encoding.Hex.DecodeUint64(latest["timestamp"].(string))
	s.Require().NoError(err)
	var before string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetCode("code", account.String(), rpc.BlockTagLatest, &before)))
	s.Require().Equal("0x", before, "the counterfactual account must not exist yet")

	digest, err := SetNameForAddrHash(s.network, account, now+600, name)
	s.Require().NoError(err)
	sig, err := ownerKey.Sign(digest)
	s.Require().NoError(err)
	wrapped, err := erc6492.EncodeWrappedSignature(erc6492.NewWrappedSignature(s.nicks, append(append([]byte{}, salt[:]...), initCode...), sig.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().True(erc6492.IsWrappedSignature(wrapped))
	s.Require().NoError(s.registrar.CallSetNameForAddrWithSignature(s.ctx, nil, NewSetNameForAddrWithSignatureRequest(s.network, account, now+600, name, wrapped)))

	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	strangerSig, err := strangerKey.Sign(digest)
	s.Require().NoError(err)
	strangerWrapped, err := erc6492.EncodeWrappedSignature(erc6492.NewWrappedSignature(s.nicks, append(append([]byte{}, salt[:]...), initCode...), strangerSig.LegacyBytes()))
	s.Require().NoError(err)
	rejected := s.registrar.CallSetNameForAddrWithSignature(s.ctx, nil, NewSetNameForAddrWithSignatureRequest(s.network, account, now+600, name, strangerWrapped))
	s.Require().ErrorIs(rejected, ErrInvalidSignature)

	s.T().Logf("DefaultReverseRegistrar Test10ERC6492CounterfactualAccountSigns Result")
	s.T().Logf("\taccount %s = CREATE2(%s, salt %x), owner %s, wrapped signature %d bytes accepted on network %s", account, s.nicks, salt, owner, len(wrapped), s.network)
	s.T().Logf("\twrapped signature by another key -> %v", rejected)
}

func (s *DefaultReverseRegistrarSuite) Test11TransferOwnershipToZeroIsRejected() {
	signed, hash, zeroOwner := s.registrar.TransferOwnership(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc173.NewTransferOwnershipRequest(s.contract, types.NewAddressFromBytes(make([]byte, 20))))
	s.Require().ErrorIs(zeroOwner, erc173.ErrInvalidOwner)
	s.Require().Nil(signed)
	s.Require().Nil(hash)

	signed, hash, err := s.registrar.SetController(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetControllerRequest(s.network, s.from, true))
	s.Require().ErrorIs(err, erc173.ErrUnauthorizedAccount)
	s.Require().Nil(signed)
	s.Require().Nil(hash)

	s.T().Logf("DefaultReverseRegistrar Test11TransferOwnershipToZeroIsRejected Result")
	s.T().Logf("\ttransferOwnership(0x0) on own -> %v", zeroOwner)
	s.T().Logf("\tsetController on network -> %v", err)
}

func (s *DefaultReverseRegistrarSuite) Test12RenounceOwnershipFreezesControllers() {
	_, hash, err := s.registrar.RenounceOwnership(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewContractRequest(s.contract))
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "renounceOwnership reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	transfers, err := erc173.ExtractOwnershipTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].PreviousOwner.Equal(s.from))
	s.Require().True(transfers[0].NewOwner.Equal(types.NewAddressFromBytes(make([]byte, 20))))
	owner, err := s.registrar.Owner(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc5313.NewOwnerRequest(s.contract))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(types.NewAddressFromBytes(make([]byte, 20))))

	signed, sent, err := s.registrar.SetController(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetControllerRequest(s.contract, s.from, true))
	s.Require().ErrorIs(err, erc173.ErrUnauthorizedAccount)
	s.Require().Nil(signed)
	s.Require().Nil(sent)

	s.T().Logf("DefaultReverseRegistrar Test12RenounceOwnershipFreezesControllers Result")
	s.T().Logf("\towner %s -> %s; setController afterwards -> %v", s.from, owner, err)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}
