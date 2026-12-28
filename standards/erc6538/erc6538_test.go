package erc6538

import (
	"context"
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
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5564"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC6538Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	ChainID             *big.Int
	RegistryHex         string
	NicksFactoryHex     string
	WalletByteCode      string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration

	ctx    context.Context
	cancel context.CancelFunc

	client   rpc.Client
	erc6538  *ERC6538
	key      *types.PrivateKey
	from     *types.Address
	registry *types.Address
	domain   *eip712.Domain
	eoaKey   *types.PrivateKey
	eoa      *types.Address
	ownerKey *types.PrivateKey
	wallet   *types.Address
	meta     []byte
	totalFee *big.Int
}

func TestERC6538Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.ERC6538Registry == "" || c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no ERC6538Registry or Nick's factory on this network")
	}

	suite.Run(t, &ERC6538Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		ChainID:             big.NewInt(int64(c.Constant.ChainID)),
		RegistryHex:         c.Addresses.Standard.ERC6538Registry,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		WalletByteCode:      testenv.ERC1271WalletByteCodeHex,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
	})
}

func (s *ERC6538Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc6538 = New(s.client)
	s.totalFee = big.NewInt(0)
	s.registry = types.MustNewAddressFromHex(s.RegistryHex)
	s.domain = NewDomain(s.ChainID, s.registry)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	s.eoaKey, err = types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.eoa = core.PubkeyToAddress(s.eoaKey.PublicKey())
	s.ownerKey, err = types.GeneratePrivateKey()
	s.Require().NoError(err)

	spending, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	viewing, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.meta = erc5564.NewMetaAddress(spending.PublicKey(), viewing.PublicKey()).Bytes()

	code, err := encoding.Hex.Decode(s.WalletByteCode)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	req := deploy.NewCreate2Request(types.MustNewAddressFromHex(s.NicksFactoryHex), deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(code, abi.NewTypes(abi.Address), []any{core.PubkeyToAddress(s.ownerKey.PublicKey())}), [32]byte(core.Keccak256(fmt.Appendf(nil, "evmkit-6538-wallet-%d", time.Now().UnixNano())).Bytes())))
	signed, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "wallet deploy reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.wallet, err = deployer.DeployAddress(req)
	s.Require().NoError(err)

	s.T().Logf("SetupSuite: registry %s, sender %s, EOA registrant %s, ERC-1271 wallet %s (deploy %s, gas %d)", s.registry, s.from, s.eoa, s.wallet, hash, receipt.GasUsed)
}

func (s *ERC6538Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC6538Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC6538Suite) Test01SurfaceMatchesTheSpec() {
	typehash, err := s.erc6538.EntryTypeHash(s.ctx, nil, NewContractRequest(s.registry))
	s.Require().NoError(err)
	s.Require().True(typehash.Equal(RegistryEntryTypehash()))

	separator, err := s.erc6538.DomainSeparator(s.ctx, nil, NewContractRequest(s.registry))
	s.Require().NoError(err)
	local, err := eip712.DomainSeparator(s.domain)
	s.Require().NoError(err)
	s.Require().True(separator.Equal(local))

	for _, registrant := range []*types.Address{s.eoa, s.wallet} {
		nonce, err := s.erc6538.NonceOf(s.ctx, nil, NewNonceOfRequest(s.registry, registrant))
		s.Require().NoError(err)
		s.Require().Zero(nonce.Sign())
		meta, err := s.erc6538.StealthMetaAddressOf(s.ctx, nil, NewStealthMetaAddressOfRequest(s.registry, registrant, big.NewInt(erc5564.SchemeIDSECP256k1)))
		s.Require().NoError(err)
		s.Require().Empty(meta)
	}

	s.T().Logf("ERC6538 Test01SurfaceMatchesTheSpec Result")
	s.T().Logf("\tentry typehash %s, domain separator %s matches NewDomain(%s, %s); fresh registrants have nonce 0 and nothing registered", typehash, separator, s.ChainID, s.registry)
}

func (s *ERC6538Suite) Test02RegisterKeysForTheSender() {
	s.Require().NoError(s.erc6538.CallRegisterKeys(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRegisterKeysRequest(s.registry, big.NewInt(erc5564.SchemeIDSECP256k1), s.meta)))
	signed, err := s.erc6538.RegisterKeys(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRegisterKeysRequest(s.registry, big.NewInt(erc5564.SchemeIDSECP256k1), s.meta))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "registerKeys reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractStealthMetaAddressSets(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Contract.Equal(s.registry))
	s.Require().True(events[0].Registrant.Equal(s.from))
	s.Require().Zero(events[0].SchemeID.Cmp(big.NewInt(erc5564.SchemeIDSECP256k1)))
	s.Require().Equal(s.meta, events[0].StealthMetaAddress)

	stored, err := s.erc6538.StealthMetaAddressOf(s.ctx, nil, NewStealthMetaAddressOfRequest(s.registry, s.from, big.NewInt(erc5564.SchemeIDSECP256k1)))
	s.Require().NoError(err)
	s.Require().Equal(s.meta, stored)
	parsed, err := erc5564.NewMetaAddressFromBytes(stored)
	s.Require().NoError(err)
	s.Require().Equal(s.meta, parsed.Bytes())

	s.T().Logf("ERC6538 Test02RegisterKeysForTheSender Result")
	s.T().Logf("\t%s registered %s", s.from, parsed.URI("sep"))
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC6538Suite) Test03RegisterOnBehalfOfAnEOA() {
	nonce, err := s.erc6538.NonceOf(s.ctx, nil, NewNonceOfRequest(s.registry, s.eoa))
	s.Require().NoError(err)
	sig, err := NewRegistryEntry(big.NewInt(erc5564.SchemeIDSECP256k1), s.meta, nonce).Sign(s.domain, s.eoaKey)
	s.Require().NoError(err)
	req := NewRegisterKeysOnBehalfRequest(s.registry, s.eoa, big.NewInt(erc5564.SchemeIDSECP256k1), sig.LegacyBytes(), s.meta)

	stranger, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	forged, err := NewRegistryEntry(big.NewInt(erc5564.SchemeIDSECP256k1), s.meta, nonce).Sign(s.domain, stranger)
	s.Require().NoError(err)
	err = s.erc6538.CallRegisterKeysOnBehalf(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRegisterKeysOnBehalfRequest(s.registry, s.eoa, big.NewInt(erc5564.SchemeIDSECP256k1), forged.LegacyBytes(), s.meta))
	s.Require().Error(err)
	s.Require().NotErrorIs(err, ErrInvalidSignature, "an EOA registrant reverts without data")
	s.Require().NoError(s.erc6538.CallRegisterKeysOnBehalf(s.ctx, bind.NewCallOptions().WithFrom(s.from), req))

	signed, err := s.erc6538.RegisterKeysOnBehalf(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "registerKeysOnBehalf reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	events, err := ExtractStealthMetaAddressSets(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Registrant.Equal(s.eoa))

	after, err := s.erc6538.NonceOf(s.ctx, nil, NewNonceOfRequest(s.registry, s.eoa))
	s.Require().NoError(err)
	s.Require().Zero(after.Cmp(new(big.Int).Add(nonce, big.NewInt(1))))
	stored, err := s.erc6538.StealthMetaAddressOf(s.ctx, nil, NewStealthMetaAddressOfRequest(s.registry, s.eoa, big.NewInt(erc5564.SchemeIDSECP256k1)))
	s.Require().NoError(err)
	s.Require().Equal(s.meta, stored)

	err = s.erc6538.CallRegisterKeysOnBehalf(s.ctx, bind.NewCallOptions().WithFrom(s.from), req)
	s.Require().Error(err, "a used signature must not replay")

	s.T().Logf("ERC6538 Test03RegisterOnBehalfOfAnEOA Result")
	s.T().Logf("\t%s paid to register for %s at nonce %s; nonce now %s; a stranger's signature and a replay both revert without data", s.from, s.eoa, nonce, after)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC6538Suite) Test04RegisterOnBehalfOfAContractWallet() {
	nonce, err := s.erc6538.NonceOf(s.ctx, nil, NewNonceOfRequest(s.registry, s.wallet))
	s.Require().NoError(err)
	sig, err := NewRegistryEntry(big.NewInt(erc5564.SchemeIDSECP256k1), s.meta, nonce).Sign(s.domain, s.ownerKey)
	s.Require().NoError(err)
	req := NewRegisterKeysOnBehalfRequest(s.registry, s.wallet, big.NewInt(erc5564.SchemeIDSECP256k1), sig.LegacyBytes(), s.meta)

	stranger, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	forged, err := NewRegistryEntry(big.NewInt(erc5564.SchemeIDSECP256k1), s.meta, nonce).Sign(s.domain, stranger)
	s.Require().NoError(err)
	err = s.erc6538.CallRegisterKeysOnBehalf(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRegisterKeysOnBehalfRequest(s.registry, s.wallet, big.NewInt(erc5564.SchemeIDSECP256k1), forged.LegacyBytes(), s.meta))
	s.Require().ErrorIs(err, ErrInvalidSignature)

	signed, err := s.erc6538.RegisterKeysOnBehalf(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "registerKeysOnBehalf reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	events, err := ExtractStealthMetaAddressSets(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Registrant.Equal(s.wallet))

	after, err := s.erc6538.NonceOf(s.ctx, nil, NewNonceOfRequest(s.registry, s.wallet))
	s.Require().NoError(err)
	s.Require().Zero(after.Cmp(new(big.Int).Add(nonce, big.NewInt(1))))

	err = s.erc6538.CallRegisterKeysOnBehalf(s.ctx, bind.NewCallOptions().WithFrom(s.from), req)
	s.Require().ErrorIs(err, ErrInvalidSignature, "the wallet rejects the replayed digest")

	s.T().Logf("ERC6538 Test04RegisterOnBehalfOfAContractWallet Result")
	s.T().Logf("\twallet %s accepted its owner's signature through ERC-1271; a stranger's signature and a replay map to ErrInvalidSignature", s.wallet)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC6538Suite) Test05IncrementNonceVoidsSignatures() {
	nonce, err := s.erc6538.NonceOf(s.ctx, nil, NewNonceOfRequest(s.registry, s.from))
	s.Require().NoError(err)
	sig, err := NewRegistryEntry(big.NewInt(erc5564.SchemeIDSECP256k1), s.meta, nonce).Sign(s.domain, s.key)
	s.Require().NoError(err)
	req := NewRegisterKeysOnBehalfRequest(s.registry, s.from, big.NewInt(erc5564.SchemeIDSECP256k1), sig.LegacyBytes(), s.meta)
	s.Require().NoError(s.erc6538.CallRegisterKeysOnBehalf(s.ctx, nil, req))
	s.Require().NoError(s.erc6538.CallIncrementNonce(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewContractRequest(s.registry)))

	signed, err := s.erc6538.IncrementNonce(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewContractRequest(s.registry))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "incrementNonce reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	events, err := ExtractNoncesIncremented(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Registrant.Equal(s.from))
	s.Require().Zero(events[0].NewNonce.Cmp(new(big.Int).Add(nonce, big.NewInt(1))))

	after, err := s.erc6538.NonceOf(s.ctx, nil, NewNonceOfRequest(s.registry, s.from))
	s.Require().NoError(err)
	s.Require().Zero(after.Cmp(events[0].NewNonce))
	s.Require().Error(s.erc6538.CallRegisterKeysOnBehalf(s.ctx, nil, req), "the old nonce's signature is void")

	fresh, err := NewRegistryEntry(big.NewInt(erc5564.SchemeIDSECP256k1), s.meta, after).Sign(s.domain, s.key)
	s.Require().NoError(err)
	s.Require().NoError(s.erc6538.CallRegisterKeysOnBehalf(s.ctx, nil, NewRegisterKeysOnBehalfRequest(s.registry, s.from, big.NewInt(erc5564.SchemeIDSECP256k1), fresh.LegacyBytes(), s.meta)))

	s.T().Logf("ERC6538 Test05IncrementNonceVoidsSignatures Result")
	s.T().Logf("\t%s nonce %s -> %s; the signature for %s no longer simulates, one for %s does", s.from, nonce, after, nonce, after)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC6538Suite) Test06EmptyMetaAddressClearsTheRegistration() {
	signed, err := s.erc6538.RegisterKeys(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRegisterKeysRequest(s.registry, big.NewInt(erc5564.SchemeIDSECP256k1), nil))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "registerKeys reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	events, err := ExtractStealthMetaAddressSets(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().Empty(events[0].StealthMetaAddress)

	stored, err := s.erc6538.StealthMetaAddressOf(s.ctx, nil, NewStealthMetaAddressOfRequest(s.registry, s.from, big.NewInt(erc5564.SchemeIDSECP256k1)))
	s.Require().NoError(err)
	s.Require().Empty(stored)

	s.T().Logf("ERC6538 Test06EmptyMetaAddressClearsTheRegistration Result")
	s.T().Logf("\t%s cleared its scheme 1 registration", s.from)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}
