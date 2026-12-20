package l2reverseregistrar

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
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/universalresolver"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1014"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc6492"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type L2ReverseRegistrarSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	RegistrarHex        string
	ChainID             int
	WalletCode          string
	WalletRuntime       string
	NicksFactoryHex     string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration

	ctx    context.Context
	cancel context.CancelFunc

	client    rpc.Client
	registrar *L2ReverseRegistrar
	key       *types.PrivateKey
	from      *types.Address
	contract  *types.Address
	wallet    *types.Address
	nicks     *types.Address
	coinType  *big.Int
	prefix    string
	totalFee  *big.Int
}

func TestL2ReverseRegistrarSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.ENS.L2ReverseRegistrar == "" {
		t.Skip("testenv: no ENS L2ReverseRegistrar configured for this network")
	}

	suite.Run(t, &L2ReverseRegistrarSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		RegistrarHex:        c.Addresses.Protocol.ENS.L2ReverseRegistrar,
		ChainID:             c.Constant.ChainID,
		WalletCode:          testenv.ERC1271WalletByteCodeHex,
		WalletRuntime:       testenv.ERC1271WalletRuntimeHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
	})
}

func (s *L2ReverseRegistrarSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.registrar = New(s.client)
	s.totalFee = big.NewInt(0)
	s.contract = types.MustNewAddressFromHex(s.RegistrarHex)
	s.nicks = types.MustNewAddressFromHex(s.NicksFactoryHex)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	s.coinType, err = universalresolver.EVMCoinType(uint64(s.ChainID))
	s.Require().NoError(err)

	random := make([]byte, 6)
	_, err = rand.Read(random)
	s.Require().NoError(err)
	s.prefix = fmt.Sprintf("evmkit-l2rr-%x", random)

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

	s.T().Logf("SetupSuite: registrar %s (coin type %s), Ownable wallet %s owned by actor %s (deploy %s), prefix %s", s.contract, s.coinType, s.wallet, s.from, hash, s.prefix)
}

func (s *L2ReverseRegistrarSuite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("L2ReverseRegistrarSuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *L2ReverseRegistrarSuite) Test01RegistrarReportsItsSurface() {
	for _, id := range []erc165.InterfaceID{IL2ReverseRegistrarID, IStandaloneReverseRegistrarID, {0x01, 0xff, 0xc9, 0xa7}} {
		ok, err := s.registrar.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, id))
		s.Require().NoError(err)
		s.Require().True(ok, "0x%x", id)
	}
	ok, err := s.registrar.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, erc165.InterfaceID{0xff, 0xff, 0xff, 0xff}))
	s.Require().NoError(err)
	s.Require().False(ok)

	coinType, err := s.registrar.CoinType(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	s.Require().Zero(coinType.Cmp(s.coinType), "coinType is 0x80000000 | chainId")

	s.T().Logf("L2ReverseRegistrar Test01RegistrarReportsItsSurface Result")
	s.T().Logf("\t%s supports IL2ReverseRegistrar 0x%x and IStandaloneReverseRegistrar 0x%x, coinType %s (chain %d)", s.contract, IL2ReverseRegistrarID, IStandaloneReverseRegistrarID, coinType, s.ChainID)
}

func (s *L2ReverseRegistrarSuite) Test02SetNameNamesTheSender() {
	name := s.prefix + ".eth"
	signed, err := s.registrar.SetName(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetNameRequest(s.contract, name))
	s.Require().NoError(err)
	hash, err := signed.Hash()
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

	s.T().Logf("L2ReverseRegistrar Test02SetNameNamesTheSender Result")
	s.T().Logf("\tnameForAddr(%s) = %q", s.from, got)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *L2ReverseRegistrarSuite) Test03SetNameEmptyClearsTheRecord() {
	signed, err := s.registrar.SetName(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetNameRequest(s.contract, ""))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setName(\"\") reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractNamesForAddrChanged(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().Empty(events[0].Name)
	got, err := s.registrar.NameForAddr(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewAddrRequest(s.contract, s.from))
	s.Require().NoError(err)
	s.Require().Empty(got)

	s.T().Logf("L2ReverseRegistrar Test03SetNameEmptyClearsTheRecord Result")
	s.T().Logf("\tnameForAddr(%s) = %q after clearing", s.from, got)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *L2ReverseRegistrarSuite) Test04SetNameForAddrRejectsAnotherAccount() {
	target := types.NewAddressFromBytes(core.Keccak256([]byte(s.prefix + "/stranger")).Bytes()[12:])
	signed, err := s.registrar.SetNameForAddr(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetNameForAddrRequest(s.contract, target, s.prefix+".eth"))
	s.Require().ErrorIs(err, ErrUnauthorised)
	s.Require().Nil(signed)

	var strangerOwner [32]byte
	copy(strangerOwner[12:], target.Bytes())
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.wallet, [32]byte{}, strangerOwner))
	calldata, err := EncodeSetNameForAddr(s.wallet, s.prefix+".eth")
	s.Require().NoError(err)
	_, callErr := bind.Call(s.ctx, s.client, opts, s.contract, calldata)
	s.Require().ErrorIs(MapRevertError(callErr), ErrUnauthorised, "a contract owned by someone else")

	s.T().Logf("L2ReverseRegistrar Test04SetNameForAddrRejectsAnotherAccount Result")
	s.T().Logf("\tsetNameForAddr(EOA %s) -> %v", target, err)
	s.T().Logf("\tsetNameForAddr(wallet %s with owner overridden to %s) -> %v", s.wallet, target, MapRevertError(callErr))
}

func (s *L2ReverseRegistrarSuite) Test05SetNameForAddrNamesAnOwnedContract() {
	name := s.prefix + "-wallet.eth"
	signed, err := s.registrar.SetNameForAddr(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetNameForAddrRequest(s.contract, s.wallet, name))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setNameForAddr reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractNamesForAddrChanged(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Addr.Equal(s.wallet))
	s.Require().Equal(name, events[0].Name)
	got, err := s.registrar.NameForAddr(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewAddrRequest(s.contract, s.wallet))
	s.Require().NoError(err)
	s.Require().Equal(name, got)

	s.T().Logf("L2ReverseRegistrar Test05SetNameForAddrNamesAnOwnedContract Result")
	s.T().Logf("\towner %s named wallet %s -> nameForAddr = %q", s.from, s.wallet, got)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *L2ReverseRegistrarSuite) Test06SetNameForAddrWithSignatureRelaysAnEOASignature() {
	signerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	signer := core.PubkeyToAddress(signerKey.PublicKey())
	name := s.prefix + "-signed.eth"
	coinTypes := []*big.Int{big.NewInt(60), s.coinType}
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &latest)))
	expiry := latest.Timestamp + 600

	digest, err := SetNameForAddrHash(s.contract, signer, expiry, name, coinTypes)
	s.Require().NoError(err)
	sig, err := signerKey.Sign(digest)
	s.Require().NoError(err)
	req := NewSetNameForAddrWithSignatureRequest(s.contract, signer, expiry, name, coinTypes, sig.LegacyBytes())
	s.Require().NoError(s.registrar.CallSetNameForAddrWithSignature(s.ctx, nil, req))

	signed, err := s.registrar.SetNameForAddrWithSignature(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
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

	s.T().Logf("L2ReverseRegistrar Test06SetNameForAddrWithSignatureRelaysAnEOASignature Result")
	s.T().Logf("\tsigner %s signed digest %s for coin types %v (expiry now+600), relayed by %s -> nameForAddr = %q", signer, digest, coinTypes, s.from, got)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *L2ReverseRegistrarSuite) Test07SignatureFailuresMapToSentinels() {
	signerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	signer := core.PubkeyToAddress(signerKey.PublicKey())
	otherKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	name := s.prefix + "-fail.eth"
	coinTypes := []*big.Int{s.coinType}
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &latest)))
	now := latest.Timestamp

	l1Only := []*big.Int{big.NewInt(60)}
	l1Digest, err := SetNameForAddrHash(s.contract, signer, now+600, name, l1Only)
	s.Require().NoError(err)
	l1Sig, err := signerKey.Sign(l1Digest)
	s.Require().NoError(err)
	missingCoinType := s.registrar.CallSetNameForAddrWithSignature(s.ctx, nil, NewSetNameForAddrWithSignatureRequest(s.contract, signer, now+600, name, l1Only, l1Sig.LegacyBytes()))
	s.Require().ErrorIs(missingCoinType, ErrCoinTypeNotFound)
	noCoinTypes := s.registrar.CallSetNameForAddrWithSignature(s.ctx, nil, NewSetNameForAddrWithSignatureRequest(s.contract, signer, now+600, name, nil, l1Sig.LegacyBytes()))
	s.Require().ErrorIs(noCoinTypes, bind.ErrInvalidRequest)
	s.Require().NotErrorIs(noCoinTypes, ErrCoinTypeNotFound)

	digest, err := SetNameForAddrHash(s.contract, signer, now+600, name, coinTypes)
	s.Require().NoError(err)
	otherSig, err := otherKey.Sign(digest)
	s.Require().NoError(err)
	wrongSigner := s.registrar.CallSetNameForAddrWithSignature(s.ctx, nil, NewSetNameForAddrWithSignatureRequest(s.contract, signer, now+600, name, coinTypes, otherSig.LegacyBytes()))
	s.Require().ErrorIs(wrongSigner, ErrInvalidSignature)

	sig, err := signerKey.Sign(digest)
	s.Require().NoError(err)
	wrongName := s.registrar.CallSetNameForAddrWithSignature(s.ctx, nil, NewSetNameForAddrWithSignatureRequest(s.contract, signer, now+600, name+"x", coinTypes, sig.LegacyBytes()))
	s.Require().ErrorIs(wrongName, ErrInvalidSignature)
	moreCoinTypes := s.registrar.CallSetNameForAddrWithSignature(s.ctx, nil, NewSetNameForAddrWithSignatureRequest(s.contract, signer, now+600, name, []*big.Int{s.coinType, big.NewInt(60)}, sig.LegacyBytes()))
	s.Require().ErrorIs(moreCoinTypes, ErrInvalidSignature, "the coin types are part of the digest")

	expiredDigest, err := SetNameForAddrHash(s.contract, signer, now-1, name, coinTypes)
	s.Require().NoError(err)
	expiredSig, err := signerKey.Sign(expiredDigest)
	s.Require().NoError(err)
	expired := s.registrar.CallSetNameForAddrWithSignature(s.ctx, nil, NewSetNameForAddrWithSignatureRequest(s.contract, signer, now-1, name, coinTypes, expiredSig.LegacyBytes()))
	s.Require().ErrorIs(expired, ErrSignatureExpired)

	farDigest, err := SetNameForAddrHash(s.contract, signer, now+MaxSignatureExpiry+600, name, coinTypes)
	s.Require().NoError(err)
	farSig, err := signerKey.Sign(farDigest)
	s.Require().NoError(err)
	tooHigh := s.registrar.CallSetNameForAddrWithSignature(s.ctx, nil, NewSetNameForAddrWithSignatureRequest(s.contract, signer, now+MaxSignatureExpiry+600, name, coinTypes, farSig.LegacyBytes()))
	s.Require().ErrorIs(tooHigh, ErrSignatureExpiryTooHigh)

	signed, err := s.registrar.SetNameForAddrWithSignature(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetNameForAddrWithSignatureRequest(s.contract, signer, now-1, name, coinTypes, expiredSig.LegacyBytes()))
	s.Require().ErrorIs(err, ErrSignatureExpired)
	s.Require().Nil(signed)

	s.T().Logf("L2ReverseRegistrar Test07SignatureFailuresMapToSentinels Result")
	s.T().Logf("\tcoin types [60] %v; no coin types %v", missingCoinType, noCoinTypes)
	s.T().Logf("\twrong signer %v; wrong name %v; extra coin type %v", wrongSigner, wrongName, moreCoinTypes)
	s.T().Logf("\texpiry now-1 %v; expiry now+%d %v; relay of expired -> %v", expired, MaxSignatureExpiry+600, tooHigh, err)
}

func (s *L2ReverseRegistrarSuite) Test08SetNameForOwnableWithSignatureRelaysTheOwner() {
	name := s.prefix + "-ownable.eth"
	coinTypes := []*big.Int{s.coinType}
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &latest)))
	expiry := latest.Timestamp + 600

	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	stranger := core.PubkeyToAddress(strangerKey.PublicKey())
	strangerDigest, err := SetNameForOwnableHash(s.contract, s.wallet, stranger, expiry, name, coinTypes)
	s.Require().NoError(err)
	strangerSig, err := strangerKey.Sign(strangerDigest)
	s.Require().NoError(err)
	notOwner := s.registrar.CallSetNameForOwnableWithSignature(s.ctx, nil, NewSetNameForOwnableWithSignatureRequest(s.contract, s.wallet, stranger, expiry, name, coinTypes, strangerSig.LegacyBytes()))
	s.Require().ErrorIs(notOwner, ErrNotOwnerOfContract)
	eoa := s.registrar.CallSetNameForOwnableWithSignature(s.ctx, nil, NewSetNameForOwnableWithSignatureRequest(s.contract, stranger, stranger, expiry, name, coinTypes, strangerSig.LegacyBytes()))
	s.Require().ErrorIs(eoa, ErrNotOwnerOfContract, "an EOA has no owner()")

	digest, err := SetNameForOwnableHash(s.contract, s.wallet, s.from, expiry, name, coinTypes)
	s.Require().NoError(err)
	forged := s.registrar.CallSetNameForOwnableWithSignature(s.ctx, nil, NewSetNameForOwnableWithSignatureRequest(s.contract, s.wallet, s.from, expiry, name, coinTypes, strangerSig.LegacyBytes()))
	s.Require().ErrorIs(forged, ErrInvalidSignature)

	sig, err := s.key.Sign(digest)
	s.Require().NoError(err)
	req := NewSetNameForOwnableWithSignatureRequest(s.contract, s.wallet, s.from, expiry, name, coinTypes, sig.LegacyBytes())
	s.Require().NoError(s.registrar.CallSetNameForOwnableWithSignature(s.ctx, bind.NewCallOptions().WithFrom(stranger), req))

	signed, err := s.registrar.SetNameForOwnableWithSignature(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setNameForOwnableWithSignature reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractNamesForAddrChanged(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Addr.Equal(s.wallet))
	s.Require().Equal(name, events[0].Name)
	got, err := s.registrar.NameForAddr(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewAddrRequest(s.contract, s.wallet))
	s.Require().NoError(err)
	s.Require().Equal(name, got)

	s.T().Logf("L2ReverseRegistrar Test08SetNameForOwnableWithSignatureRelaysTheOwner Result")
	s.T().Logf("\tstranger as owner %v; EOA as contract %v; stranger's signature for the owner %v", notOwner, eoa, forged)
	s.T().Logf("\towner %s signed digest %s for wallet %s -> nameForAddr = %q", s.from, digest, s.wallet, got)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *L2ReverseRegistrarSuite) Test09ERC1271AccountSignsThroughItsOwner() {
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
	name := s.prefix + "-1271.eth"
	coinTypes := []*big.Int{s.coinType}
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &latest)))
	now := latest.Timestamp

	digest, err := SetNameForAddrHash(s.contract, account, now+600, name, coinTypes)
	s.Require().NoError(err)
	sig, err := ownerKey.Sign(digest)
	s.Require().NoError(err)
	s.Require().NoError(s.registrar.CallSetNameForAddrWithSignature(s.ctx, opts, NewSetNameForAddrWithSignatureRequest(s.contract, account, now+600, name, coinTypes, sig.LegacyBytes())))

	accountSig, err := accountKey.Sign(digest)
	s.Require().NoError(err)
	rejected := s.registrar.CallSetNameForAddrWithSignature(s.ctx, opts, NewSetNameForAddrWithSignatureRequest(s.contract, account, now+600, name, coinTypes, accountSig.LegacyBytes()))
	s.Require().ErrorIs(rejected, ErrInvalidSignature, "with code at the account, ERC-1271 decides, not the account key")

	s.T().Logf("L2ReverseRegistrar Test09ERC1271AccountSignsThroughItsOwner Result")
	s.T().Logf("\taccount %s (override: wallet runtime, owner %s) accepted; account key -> %v", account, owner, rejected)
}

func (s *L2ReverseRegistrarSuite) Test10ERC6492CounterfactualAccountSigns() {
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
	name := s.prefix + "-6492.eth"
	coinTypes := []*big.Int{s.coinType}
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &latest)))
	now := latest.Timestamp
	var before string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetCode("code", account.String(), rpc.BlockTagLatest, &before)))
	s.Require().Equal("0x", before, "the counterfactual account must not exist yet")

	digest, err := SetNameForAddrHash(s.contract, account, now+600, name, coinTypes)
	s.Require().NoError(err)
	sig, err := ownerKey.Sign(digest)
	s.Require().NoError(err)
	wrapped, err := erc6492.EncodeWrappedSignature(erc6492.NewWrappedSignature(s.nicks, append(append([]byte{}, salt[:]...), initCode...), sig.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().True(erc6492.IsWrappedSignature(wrapped))
	s.Require().NoError(s.registrar.CallSetNameForAddrWithSignature(s.ctx, nil, NewSetNameForAddrWithSignatureRequest(s.contract, account, now+600, name, coinTypes, wrapped)))

	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	strangerSig, err := strangerKey.Sign(digest)
	s.Require().NoError(err)
	strangerWrapped, err := erc6492.EncodeWrappedSignature(erc6492.NewWrappedSignature(s.nicks, append(append([]byte{}, salt[:]...), initCode...), strangerSig.LegacyBytes()))
	s.Require().NoError(err)
	rejected := s.registrar.CallSetNameForAddrWithSignature(s.ctx, nil, NewSetNameForAddrWithSignatureRequest(s.contract, account, now+600, name, coinTypes, strangerWrapped))
	s.Require().ErrorIs(rejected, ErrInvalidSignature)

	s.T().Logf("L2ReverseRegistrar Test10ERC6492CounterfactualAccountSigns Result")
	s.T().Logf("\taccount %s = CREATE2(%s, salt %x), owner %s, wrapped signature %d bytes accepted", account, s.nicks, salt, owner, len(wrapped))
	s.T().Logf("\twrapped signature by another key -> %v", rejected)
}
