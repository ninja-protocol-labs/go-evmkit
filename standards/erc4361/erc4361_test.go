package erc4361

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc6492"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC4361Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	NicksFactoryHex     string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	Salt                string
	WalletCode          string
	Domain              string
	URI                 string
	MainnetRPCURL       string

	ctx    context.Context
	cancel context.CancelFunc

	client      rpc.Client
	key         *types.PrivateKey
	from        *types.Address
	nicks       *types.Address
	wallet      *types.Address
	walletSalt  [32]byte
	walletInit  []byte
	walletBlock uint64
	chainID     uint64
	erc4361     *ERC4361
	mainnet     *ERC4361
	vectors     map[string]struct{ Message, Signature string }
	argent      []byte
	loopring    []byte
	totalFee    *big.Int
}

func TestERC4361Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	m := testenv.MustLoad(t, testenv.Mainnet, testenv.Ethereum)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &ERC4361Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		Salt:                "go-evmkit-erc4361",
		WalletCode:          testenv.ERC1271WalletByteCodeHex,
		Domain:              "login.go-evmkit.test",
		URI:                 "https://login.go-evmkit.test/siwe",
		MainnetRPCURL:       m.RPCURL,
	})
}

func (s *ERC4361Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc4361 = New(s.client)
	s.mainnet = New(rpc.NewClient(s.MainnetRPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second))))
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	s.nicks, err = types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	raw, err := os.ReadFile("testdata/eip1271.json")
	s.Require().NoError(err)
	s.Require().NoError(json.Unmarshal(raw, &s.vectors))
	s.Require().Len(s.vectors, 2)
	s.argent, err = encoding.Hex.Decode(s.vectors["argent"].Signature)
	s.Require().NoError(err)
	s.loopring, err = encoding.Hex.Decode(s.vectors["loopring"].Signature)
	s.Require().NoError(err)
	var chainIDHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHChainID("chainId", &chainIDHex)))
	s.chainID, err = encoding.Hex.DecodeUint64(chainIDHex)
	s.Require().NoError(err)

	code, err := encoding.Hex.Decode(s.WalletCode)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	salt := [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())).Bytes())
	deployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(code, abi.NewTypes(abi.Address), []any{s.from}), salt)
	args, err := abi.Pack(abi.NewTypes(abi.Address), s.from)
	s.Require().NoError(err)
	s.walletSalt, s.walletInit = salt, append(append([]byte{}, code...), args...)
	signed, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(s.nicks, deployment))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "ERC1271WalletMock deploy reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.walletBlock = receipt.BlockNumber
	s.wallet, err = deployer.DeployAddress(deploy.NewCreate2Request(s.nicks, deployment))
	s.Require().NoError(err)
	s.Require().Eventually(func() bool {
		var codeHex string
		if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", s.wallet.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
			return false
		}
		return codeHex != "0x"
	}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed wallet %s", s.wallet)

	s.T().Logf("SetupSuite: chain %d, ERC1271WalletMock %s owned by %s (tx %s, block %d, gas %d)", s.chainID, s.wallet, s.from, hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC4361Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC4361Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC4361Suite) Test01EOASignInVerifies() {
	nonce, err := NewNonce()
	s.Require().NoError(err)
	now := time.Now()
	m := NewMessage(s.Domain, s.from, s.URI, s.chainID, nonce, now).
		WithScheme("https").
		WithStatement("Sign in to go-evmkit live tests").
		WithExpirationTime(now.Add(5 * time.Minute)).
		WithResources("https://login.go-evmkit.test/terms")
	sig, err := m.Sign(s.key)
	s.Require().NoError(err)
	check := NewCheckOptions().WithScheme("https").WithDomain(s.Domain).WithURI(s.URI).WithNonce(nonce).WithChainID(s.chainID)

	verified, err := s.erc4361.Verify(s.ctx, nil, NewVerifyRequest(m.String(), sig.LegacyBytes(), check))
	s.Require().NoError(err)
	s.Require().Equal(m, verified)
	offline, err := VerifyEOA(m.String(), sig.LegacyBytes(), check)
	s.Require().NoError(err)
	s.Require().Equal(m, offline)

	s.T().Logf("ERC4361 Test01EOASignInVerifies Result")
	s.T().Logf("\t%s signed nonce %s for %s on chain %d; Verify and VerifyEOA agree", s.from, nonce, s.Domain, s.chainID)
}

func (s *ERC4361Suite) Test02DeployedERC1271WalletSignInVerifies() {
	nonce, err := NewNonce()
	s.Require().NoError(err)
	m := NewMessage(s.Domain, s.wallet, s.URI, s.chainID, nonce, time.Now())
	sig, err := m.Sign(s.key)
	s.Require().NoError(err)

	verified, err := s.erc4361.Verify(s.ctx, nil, NewVerifyRequest(m.String(), sig.LegacyBytes(), NewCheckOptions().WithNonce(nonce)))
	s.Require().NoError(err)
	s.Require().True(verified.Address.Equal(s.wallet))
	_, err = VerifyEOA(m.String(), sig.LegacyBytes(), nil)
	s.Require().ErrorIs(err, ErrInvalidSignature, "the owner's key is not the wallet's address, so only ERC-1271 can accept it")

	s.T().Logf("ERC4361 Test02DeployedERC1271WalletSignInVerifies Result")
	s.T().Logf("\twallet %s accepted its owner %s's signature through ERC-1271; VerifyEOA alone: %v", s.wallet, s.from, err)
}

func (s *ERC4361Suite) Test03DeployedWalletRejectsAStranger() {
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	nonce, err := NewNonce()
	s.Require().NoError(err)
	m := NewMessage(s.Domain, s.wallet, s.URI, s.chainID, nonce, time.Now())
	sig, err := m.Sign(strangerKey)
	s.Require().NoError(err)

	verified, err := s.erc4361.Verify(s.ctx, nil, NewVerifyRequest(m.String(), sig.LegacyBytes(), nil))
	s.Require().ErrorIs(err, ErrInvalidSignature)
	s.Require().Nil(verified)

	s.T().Logf("ERC4361 Test03DeployedWalletRejectsAStranger Result")
	s.T().Logf("\t%s signing for wallet %s: %v", core.PubkeyToAddress(strangerKey.PublicKey()), s.wallet, err)
}

func (s *ERC4361Suite) Test04CounterfactualWalletSignsInThroughERC6492Composed() {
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

	nonce, err := NewNonce()
	s.Require().NoError(err)
	m := NewMessage(s.Domain, account, s.URI, s.chainID, nonce, time.Now())
	sig, err := m.Sign(ownerKey)
	s.Require().NoError(err)
	wrapped, err := erc6492.EncodeWrappedSignature(erc6492.NewWrappedSignature(s.nicks, append(append([]byte{}, salt[:]...), initCode...), sig.LegacyBytes()))
	s.Require().NoError(err)

	parsed, err := Parse(m.String())
	s.Require().NoError(err)
	s.Require().NoError(parsed.Check(nil))
	digest, err := parsed.Hash()
	s.Require().NoError(err)
	valid, err := erc6492.New(s.client).ValidateSigOffchain(s.ctx, nil, erc6492.NewValidateSigOffchainRequest(parsed.Address, [32]byte(digest.Bytes()), wrapped))
	s.Require().NoError(err)
	s.Require().True(valid)
	verified, err := s.erc4361.Verify(s.ctx, nil, NewVerifyRequest(m.String(), wrapped, nil))
	s.Require().ErrorIs(err, ErrInvalidSignature)
	s.Require().ErrorIs(err, erc1271.ErrNotImplementedERC1271, "an undeployed account has no code to ask")
	s.Require().Nil(verified)
	plain, err := s.erc4361.Verify(s.ctx, nil, NewVerifyRequest(m.String(), sig.LegacyBytes(), nil))
	s.Require().ErrorIs(err, ErrInvalidSignature)
	s.Require().Nil(plain)
	var after string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetCode("code", account.String(), rpc.BlockTagLatest, &after)))
	s.Require().Equal("0x", after, "verification is an eth_call and must not deploy the account")

	s.T().Logf("ERC4361 Test04CounterfactualWalletSignsInThroughERC6492Composed Result")
	s.T().Logf("\taccount %s (owner %s) not deployed; Check + erc6492 accepts the wrapped %d-byte signature, Verify (ERC-1271 only) does not", account, owner, len(wrapped))
}

func (s *ERC4361Suite) Test05ContractAccountOnAnotherChainIsRejected() {
	nonce, err := NewNonce()
	s.Require().NoError(err)
	m := NewMessage(s.Domain, s.wallet, s.URI, s.chainID+1, nonce, time.Now())
	sig, err := m.Sign(s.key)
	s.Require().NoError(err)

	verified, err := s.erc4361.Verify(s.ctx, nil, NewVerifyRequest(m.String(), sig.LegacyBytes(), nil))
	s.Require().ErrorIs(err, ErrChainIDMismatch)
	s.Require().Nil(verified)

	s.T().Logf("ERC4361 Test05ContractAccountOnAnotherChainIsRejected Result")
	s.T().Logf("\twallet message for chain %d on a chain %d client: %v", s.chainID+1, s.chainID, err)
}

func (s *ERC4361Suite) Test06EOASignatureIsChainIndependent() {
	nonce, err := NewNonce()
	s.Require().NoError(err)
	m := NewMessage(s.Domain, s.from, s.URI, s.chainID+1, nonce, time.Now())
	sig, err := m.Sign(s.key)
	s.Require().NoError(err)

	verified, err := s.erc4361.Verify(s.ctx, nil, NewVerifyRequest(m.String(), sig.LegacyBytes(), nil))
	s.Require().NoError(err)
	s.Require().Equal(s.chainID+1, verified.ChainID)
	_, err = s.erc4361.Verify(s.ctx, nil, NewVerifyRequest(m.String(), sig.LegacyBytes(), NewCheckOptions().WithChainID(s.chainID)))
	s.Require().ErrorIs(err, ErrChainIDMismatch, "binding the session to a chain is the relying party's CheckOptions")

	s.T().Logf("ERC4361 Test06EOASignatureIsChainIndependent Result")
	s.T().Logf("\tEOA message for chain %d verifies on a chain %d client; WithChainID(%d) rejects it", s.chainID+1, s.chainID, s.chainID)
}

func (s *ERC4361Suite) Test07WalletVerifiesOnlyFromItsDeploymentBlock() {
	nonce, err := NewNonce()
	s.Require().NoError(err)
	m := NewMessage(s.Domain, s.wallet, s.URI, s.chainID, nonce, time.Now())
	sig, err := m.Sign(s.key)
	s.Require().NoError(err)

	before, beforeErr := s.erc4361.Verify(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(s.walletBlock-1)), NewVerifyRequest(m.String(), sig.LegacyBytes(), nil))
	s.Require().ErrorIs(beforeErr, ErrInvalidSignature)
	s.Require().Nil(before)
	at, err := s.erc4361.Verify(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(s.walletBlock)), NewVerifyRequest(m.String(), sig.LegacyBytes(), nil))
	s.Require().NoError(err)
	s.Require().True(at.Address.Equal(s.wallet))

	s.T().Logf("ERC4361 Test07WalletVerifiesOnlyFromItsDeploymentBlock Result")
	s.T().Logf("\tblock %d (no code): %v; block %d: verified", s.walletBlock-1, beforeErr, s.walletBlock)
}

func (s *ERC4361Suite) Test08TamperedMessageFailsForBothPaths() {
	nonce, err := NewNonce()
	s.Require().NoError(err)
	m := NewMessage(s.Domain, s.wallet, s.URI, s.chainID, nonce, time.Now()).WithStatement("Sign in")
	sig, err := m.Sign(s.key)
	s.Require().NoError(err)
	tampered := strings.Replace(m.String(), "Sign in", "Sign in and approve everything", 1)

	_, err = s.erc4361.Verify(s.ctx, nil, NewVerifyRequest(tampered, sig.LegacyBytes(), nil))
	s.Require().ErrorIs(err, ErrInvalidSignature)
	eoa := NewMessage(s.Domain, s.from, s.URI, s.chainID, nonce, time.Now()).WithStatement("Sign in")
	eoaSig, err := eoa.Sign(s.key)
	s.Require().NoError(err)
	_, err = s.erc4361.Verify(s.ctx, nil, NewVerifyRequest(strings.Replace(eoa.String(), "Sign in", "Sign in and approve everything", 1), eoaSig.LegacyBytes(), nil))
	s.Require().ErrorIs(err, ErrInvalidSignature)

	s.T().Logf("ERC4361 Test08TamperedMessageFailsForBothPaths Result")
	s.T().Logf("\tan edited statement breaks the wallet (ERC-1271) and the EOA signature alike")
}

func (s *ERC4361Suite) Test09WrappedSignatureOfADeployedWalletIsForERC6492() {
	nonce, err := NewNonce()
	s.Require().NoError(err)
	m := NewMessage(s.Domain, s.wallet, s.URI, s.chainID, nonce, time.Now())
	sig, err := m.Sign(s.key)
	s.Require().NoError(err)
	s.Require().True(eip1014.Address(s.nicks, s.walletSalt, s.walletInit).Equal(s.wallet))
	wrapped, err := erc6492.EncodeWrappedSignature(erc6492.NewWrappedSignature(s.nicks, append(append([]byte{}, s.walletSalt[:]...), s.walletInit...), sig.LegacyBytes()))
	s.Require().NoError(err)

	digest, err := m.Hash()
	s.Require().NoError(err)
	valid, err := erc6492.New(s.client).ValidateSigOffchain(s.ctx, nil, erc6492.NewValidateSigOffchainRequest(s.wallet, [32]byte(digest.Bytes()), wrapped))
	s.Require().NoError(err)
	s.Require().True(valid)
	verified, err := s.erc4361.Verify(s.ctx, nil, NewVerifyRequest(m.String(), wrapped, nil))
	s.Require().ErrorIs(err, ErrInvalidSignature, "the wallet's own isValidSignature does not unwrap ERC-6492")
	s.Require().Nil(verified)
	verified, err = s.erc4361.Verify(s.ctx, nil, NewVerifyRequest(m.String(), sig.LegacyBytes(), nil))
	s.Require().NoError(err)
	s.Require().True(verified.Address.Equal(s.wallet))

	s.T().Logf("ERC4361 Test09WrappedSignatureOfADeployedWalletIsForERC6492 Result")
	s.T().Logf("\twallet %s already has code; erc6492 accepts the %d-byte wrapped signature, Verify takes only the bare one", s.wallet, len(wrapped))
}

func (s *ERC4361Suite) Test10StateOverrideHandsTheWalletToAStranger() {
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	stranger := core.PubkeyToAddress(strangerKey.PublicKey())
	nonce, err := NewNonce()
	s.Require().NoError(err)
	m := NewMessage(s.Domain, s.wallet, s.URI, s.chainID, nonce, time.Now())
	sig, err := m.Sign(strangerKey)
	s.Require().NoError(err)
	var ownerSlot [32]byte
	copy(ownerSlot[12:], stranger.Bytes())

	plain, err := s.erc4361.Verify(s.ctx, nil, NewVerifyRequest(m.String(), sig.LegacyBytes(), nil))
	s.Require().ErrorIs(err, ErrInvalidSignature)
	s.Require().Nil(plain)
	verified, err := s.erc4361.Verify(s.ctx, bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithState(s.wallet, [32]byte{}, ownerSlot)), NewVerifyRequest(m.String(), sig.LegacyBytes(), nil))
	s.Require().NoError(err)
	s.Require().True(verified.Address.Equal(s.wallet))

	s.T().Logf("ERC4361 Test10StateOverrideHandsTheWalletToAStranger Result")
	s.T().Logf("	slot 0 of %s overridden to %s: rejected without the override, verified with it", s.wallet, stranger)
}

func (s *ERC4361Suite) Test11StateOverrideGivesAnEmptyAddressWalletCode() {
	accountKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(accountKey.PublicKey())
	runtime, err := encoding.Hex.Decode(testenv.ERC1271WalletRuntimeHex)
	s.Require().NoError(err)
	var ownerSlot [32]byte
	copy(ownerSlot[12:], s.from.Bytes())
	nonce, err := NewNonce()
	s.Require().NoError(err)
	m := NewMessage(s.Domain, account, s.URI, s.chainID, nonce, time.Now())
	sig, err := m.Sign(s.key)
	s.Require().NoError(err)

	plain, err := s.erc4361.Verify(s.ctx, nil, NewVerifyRequest(m.String(), sig.LegacyBytes(), nil))
	s.Require().ErrorIs(err, ErrInvalidSignature, "with no code the validator falls back to ecrecover, which yields the actor, not the account")
	s.Require().Nil(plain)
	verified, err := s.erc4361.Verify(s.ctx, bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(account, runtime).WithState(account, [32]byte{}, ownerSlot)), NewVerifyRequest(m.String(), sig.LegacyBytes(), nil))
	s.Require().NoError(err)
	s.Require().True(verified.Address.Equal(account))

	s.T().Logf("ERC4361 Test11StateOverrideGivesAnEmptyAddressWalletCode Result")
	s.T().Logf("	%s has no code onchain; overriding in ERC1271WalletMock owned by %s makes the actor's signature verify", account, s.from)
}

func (s *ERC4361Suite) Test12HighSEOASignatureIsRejectedThoughEcrecoverTakesIt() {
	nonce, err := NewNonce()
	s.Require().NoError(err)
	m := NewMessage(s.Domain, s.from, s.URI, s.chainID, nonce, time.Now())
	sig, err := m.Sign(s.key)
	s.Require().NoError(err)
	n, ok := new(big.Int).SetString("fffffffffffffffffffffffffffffffebaaedce6af48a03bbfd25e8cd0364141", 16)
	s.Require().True(ok)
	highS := sig.LegacyBytes()
	new(big.Int).Sub(n, sig.S()).FillBytes(highS[32:64])
	highS[64] = 55 - highS[64]
	digest, err := m.Hash()
	s.Require().NoError(err)

	onchain, err := erc6492.New(s.client).ValidateSigOffchain(s.ctx, nil, erc6492.NewValidateSigOffchainRequest(s.from, [32]byte(digest.Bytes()), highS))
	s.Require().NoError(err)
	s.Require().True(onchain, "the validator's bare ecrecover accepts the malleated form")
	verified, err := s.erc4361.Verify(s.ctx, nil, NewVerifyRequest(m.String(), highS, nil))
	s.Require().ErrorIs(err, ErrInvalidSignature)
	s.Require().Nil(verified)

	s.T().Logf("ERC4361 Test12HighSEOASignatureIsRejectedThoughEcrecoverTakesIt Result")
	s.T().Logf("	validator ecrecover on the high-s form: %v; Verify: %v", onchain, err)
}

func (s *ERC4361Suite) Test13ArgentWalletSignInVerifies() {
	message := s.vectors["argent"].Message

	verified, err := s.mainnet.Verify(s.ctx, nil, NewVerifyRequest(message, s.argent, NewCheckOptions().WithDomain("localhost:4361").WithNonce("FbYd6TNB4m0IUHDG7").WithChainID(1)))
	s.Require().NoError(err)
	s.Require().Equal("0xa5b3A53800cD49669F34DE80f2C569c6D4Ca3009", verified.Address.String())
	s.Require().Equal(message, verified.String())
	_, err = VerifyEOA(message, s.argent, nil)
	s.Require().ErrorIs(err, ErrInvalidSignature, "the guardian-backed wallet is not the signing key")

	s.T().Logf("ERC4361 Test13ArgentWalletSignInVerifies Result")
	s.T().Logf("\tArgent %s accepted its %d-byte signature", verified.Address, len(s.argent))
}

func (s *ERC4361Suite) Test14LoopringWalletSignInVerifies() {
	message := s.vectors["loopring"].Message

	verified, err := s.mainnet.Verify(s.ctx, nil, NewVerifyRequest(message, s.loopring, nil))
	s.Require().NoError(err)
	s.Require().Equal("0x0e565A6dFc43DE21455a67bbF196f7F7b15447A7", verified.Address.String())
	s.Require().Len(s.loopring, 66, "Loopring appends a signature-type byte, so the offline ECDSA path cannot even parse it")

	s.T().Logf("ERC4361 Test14LoopringWalletSignInVerifies Result")
	s.T().Logf("\tLoopring %s accepted its %d-byte signature", verified.Address, len(s.loopring))
}

func (s *ERC4361Suite) Test15ArgentRevertOnATamperedMessageIsAnInvalidSignature() {
	tampered := strings.Replace(s.vectors["argent"].Message, "SIWE Notepad Example", "SIWE Notepad Exampl3", 1)

	verified, err := s.mainnet.Verify(s.ctx, nil, NewVerifyRequest(tampered, s.argent, nil))
	s.Require().ErrorIs(err, ErrInvalidSignature)
	s.Require().ErrorIs(err, erc1271.ErrNotImplementedERC1271, "Argent reverts with \"TM: Invalid signer\" instead of returning a non-magic value")
	s.Require().Nil(verified)

	s.T().Logf("ERC4361 Test15ArgentRevertOnATamperedMessageIsAnInvalidSignature Result")
	s.T().Logf("\t%v", err)
}

func (s *ERC4361Suite) Test16LoopringFalseOnATamperedMessageIsAnInvalidSignature() {
	tampered := strings.Replace(s.vectors["loopring"].Message, "SIWE Notepad Example", "SIWE Notepad Exampl3", 1)

	verified, err := s.mainnet.Verify(s.ctx, nil, NewVerifyRequest(tampered, s.loopring, nil))
	s.Require().ErrorIs(err, ErrInvalidSignature)
	s.Require().NotErrorIs(err, erc1271.ErrNotImplementedERC1271, "Loopring returns 0x00000000 rather than reverting")
	s.Require().Nil(verified)

	s.T().Logf("ERC4361 Test16LoopringFalseOnATamperedMessageIsAnInvalidSignature Result")
	s.T().Logf("\t%v", err)
}

func (s *ERC4361Suite) Test17SignaturesDoNotCrossWallets() {
	argentWithLoopringSig, err := s.mainnet.Verify(s.ctx, nil, NewVerifyRequest(s.vectors["argent"].Message, s.loopring, nil))
	s.Require().ErrorIs(err, ErrInvalidSignature)
	s.Require().ErrorIs(err, erc1271.ErrNotImplementedERC1271, "Argent reverts on a 66-byte signature: \"TM: invalid signature length\"")
	s.Require().Nil(argentWithLoopringSig)
	loopringWithArgentSig, err := s.mainnet.Verify(s.ctx, nil, NewVerifyRequest(s.vectors["loopring"].Message, s.argent, nil))
	s.Require().ErrorIs(err, ErrInvalidSignature)
	s.Require().Nil(loopringWithArgentSig)

	s.T().Logf("ERC4361 Test17SignaturesDoNotCrossWallets Result")
	s.T().Logf("\tLoopring signature on Argent's message and the reverse are both rejected")
}

func (s *ERC4361Suite) Test18ContractVerificationNeedsTheMessageChain() {
	verified, err := s.mainnet.Verify(s.ctx, nil, NewVerifyRequest(s.vectors["argent"].Message, s.argent, NewCheckOptions().WithChainID(8453)))
	s.Require().ErrorIs(err, ErrChainIDMismatch)
	s.Require().Nil(verified)

	s.T().Logf("ERC4361 Test18ContractVerificationNeedsTheMessageChain Result")
	s.T().Logf("\tchain 1 message checked against relying-party chain 8453: %v", err)
}

func (s *ERC4361Suite) Test19NodeErrorIsNotAnInvalidSignature() {
	nonce, err := NewNonce()
	s.Require().NoError(err)
	m := NewMessage(s.Domain, s.wallet, s.URI, s.chainID, nonce, time.Now())
	sig, err := m.Sign(s.key)
	s.Require().NoError(err)

	opts := bind.NewCallOptions().WithBlock("0xffffffffff")
	verified, err := s.erc4361.Verify(s.ctx, opts, NewVerifyRequest(m.String(), sig.LegacyBytes(), NewCheckOptions().WithNonce(nonce)))
	s.Require().Error(err)
	s.Require().Nil(verified)
	s.Require().NotErrorIs(err, ErrInvalidSignature)
	s.Require().NotErrorIs(err, erc1271.ErrNotImplementedERC1271)
	rpcErr, isRPC := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(isRPC, "%v", err)
	s.Require().False(rpcErr.Reverted(), "code %d, message %q", rpcErr.Code, rpcErr.Message)

	s.T().Logf("ERC4361 Test19NodeErrorIsNotAnInvalidSignature Result")
	s.T().Logf("\twallet %s at block 0xffffffffff: %v", s.wallet, err)
}
