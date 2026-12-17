package erc6492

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1014"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip7702"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC6492Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	NicksFactoryHex     string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	CaliburHex          string
	ValidatorSalt       [32]byte
	WalletCode          string
	WalletRuntime       string

	ctx    context.Context
	cancel context.CancelFunc

	client    rpc.Client
	key       *types.PrivateKey
	from      *types.Address
	nicks     *types.Address
	validator *types.Address
	erc6492   *ERC6492
	totalFee  *big.Int
}

func TestERC6492Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	var salt [32]byte
	copy(salt[:], core.Keccak256([]byte("go-evmkit-erc6492-universal-sig-validator")).Bytes())
	suite.Run(t, &ERC6492Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		CaliburHex:          c.Addresses.Protocol.Uniswap.Calibur,
		ValidatorSalt:       salt,
		WalletCode:          testenv.ERC1271WalletByteCodeHex,
		WalletRuntime:       testenv.ERC1271WalletRuntimeHex,
	})
}

func (s *ERC6492Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc6492 = New(s.client)
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	s.nicks, err = types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	var nicksCode string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetCode("code", s.nicks.String(), rpc.BlockTagLatest, &nicksCode)))
	s.Require().NotEqual("0x", nicksCode, "Nick's factory has no code on this network")

	code, err := encoding.Hex.Decode(UniversalSigValidatorByteCode)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	request := deploy.NewCreate2Request(s.nicks, deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(code, nil, nil), s.ValidatorSalt))
	s.validator, err = deployer.DeployAddress(request)
	s.Require().NoError(err)

	var existing string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetCode("code", s.validator.String(), rpc.BlockTagLatest, &existing)))
	if existing != "0x" {
		s.T().Logf("SetupSuite: UniversalSigValidator already at %s (CREATE2 via %s), reusing it; actor %s", s.validator, s.nicks, s.from)
		return
	}

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	deployTx, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tmpl), request)
	s.Require().NoError(err)
	deployHash, err := deployTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, deployHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "UniversalSigValidator deploy reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.Require().Eventually(func() bool {
		var codeHex string
		if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", s.validator.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
			return false
		}
		return codeHex != "0x"
	}, 20*time.Second, s.ReceiptPollInterval, "no code visible at the deployed validator %s", s.validator)
	s.T().Logf("SetupSuite: deployed UniversalSigValidator %s via %s (tx %s, block %d, gas %d); actor %s", s.validator, s.nicks, deployHash, receipt.BlockNumber, receipt.GasUsed, s.from)
}

func (s *ERC6492Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC6492Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC6492Suite) Test01EOASignatureIsValid() {
	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	signer := core.PubkeyToAddress(key.PublicKey())
	digest := core.Keccak256([]byte("go-evmkit-erc6492-eoa"))
	sig, err := key.Sign(digest)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], digest.Bytes())

	ok, err := s.erc6492.ValidateSigOffchain(s.ctx, nil, NewValidateSigOffchainRequest(signer, hash, sig.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().True(ok, "an EOA's own signature must pass the ecrecover branch")

	s.T().Logf("ERC6492 Test01EOASignatureIsValid Result")
	s.T().Logf("\tsigner %s (no code), digest %s, signature %d bytes -> valid %t", signer, digest, len(sig.LegacyBytes()), ok)
}

func (s *ERC6492Suite) Test02EOARejectsOtherSigner() {
	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	signer := core.PubkeyToAddress(key.PublicKey())
	otherKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	digest := core.Keccak256([]byte("go-evmkit-erc6492-eoa-other"))
	sig, err := otherKey.Sign(digest)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], digest.Bytes())

	ok, err := s.erc6492.ValidateSigOffchain(s.ctx, nil, NewValidateSigOffchainRequest(signer, hash, sig.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().False(ok)

	s.T().Logf("ERC6492 Test02EOARejectsOtherSigner Result")
	s.T().Logf("\tsigner %s, signed by %s -> valid %t", signer, core.PubkeyToAddress(otherKey.PublicKey()), ok)
}

func (s *ERC6492Suite) Test03CounterfactualWrappedSignatureIsValid() {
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

	digest := core.Keccak256([]byte("go-evmkit-erc6492-counterfactual"))
	sig, err := ownerKey.Sign(digest)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], digest.Bytes())
	wrapped, err := EncodeWrappedSignature(NewWrappedSignature(s.nicks, append(append([]byte{}, salt[:]...), initCode...), sig.LegacyBytes()))
	s.Require().NoError(err)

	var atBlock string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("block", &atBlock)))
	var before string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetCode("code", account.String(), atBlock, &before)))
	s.Require().Equal("0x", before, "the counterfactual account must not exist yet")

	ok, err := s.erc6492.ValidateSigOffchain(s.ctx, bind.NewCallOptions().WithBlock(atBlock), NewValidateSigOffchainRequest(account, hash, wrapped))
	s.Require().NoError(err)
	s.Require().True(ok, "the wrapped signature must deploy the wallet inside the call and pass ERC-1271")

	var after string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetCode("code", account.String(), rpc.BlockTagLatest, &after)))
	s.Require().Equal("0x", after, "validation is an eth_call and must not deploy the account")

	s.T().Logf("ERC6492 Test03CounterfactualWrappedSignatureIsValid Result")
	s.T().Logf("\taccount %s = CREATE2(%s, salt %x, initCode %d bytes), owner %s", account, s.nicks, salt, len(initCode), owner)
	s.T().Logf("\twrapped signature %d bytes at block %s -> valid %t, code before %s after %s", len(wrapped), atBlock, ok, before, after)
}

func (s *ERC6492Suite) Test04CounterfactualRejectsOtherOwner() {
	ownerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	owner := core.PubkeyToAddress(ownerKey.PublicKey())
	otherKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	code, err := encoding.Hex.Decode(s.WalletCode)
	s.Require().NoError(err)
	args, err := abi.Pack(abi.NewTypes(abi.Address), owner)
	s.Require().NoError(err)
	initCode := append(append([]byte{}, code...), args...)
	var salt [32]byte
	copy(salt[:], core.Keccak256(owner.Bytes()).Bytes())
	account := eip1014.Address(s.nicks, salt, initCode)

	digest := core.Keccak256([]byte("go-evmkit-erc6492-counterfactual-other"))
	sig, err := otherKey.Sign(digest)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], digest.Bytes())
	wrapped, err := EncodeWrappedSignature(NewWrappedSignature(s.nicks, append(append([]byte{}, salt[:]...), initCode...), sig.LegacyBytes()))
	s.Require().NoError(err)

	ok, err := s.erc6492.ValidateSigOffchain(s.ctx, nil, NewValidateSigOffchainRequest(account, hash, wrapped))
	s.Require().NoError(err)
	s.Require().False(ok)

	s.T().Logf("ERC6492 Test04CounterfactualRejectsOtherOwner Result")
	s.T().Logf("\taccount %s owned by %s, signed by %s -> valid %t", account, owner, core.PubkeyToAddress(otherKey.PublicKey()), ok)
}

func (s *ERC6492Suite) Test05RevertingFactoryIsDeployFailed() {
	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(key.PublicKey())
	digest := core.Keccak256([]byte("go-evmkit-erc6492-deploy-failed"))
	sig, err := key.Sign(digest)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], digest.Bytes())
	revertingInit := append(make([]byte, 32), 0xfe)
	wrapped, err := EncodeWrappedSignature(NewWrappedSignature(s.nicks, revertingInit, sig.LegacyBytes()))
	s.Require().NoError(err)

	ok, err := s.erc6492.ValidateSigOffchain(s.ctx, nil, NewValidateSigOffchainRequest(account, hash, wrapped))
	s.Require().ErrorIs(err, ErrDeployFailed)
	s.Require().False(ok)

	s.T().Logf("ERC6492 Test05RevertingFactoryIsDeployFailed Result")
	s.T().Logf("\taccount %s, factory calldata = salt ‖ 0xfe (INVALID) -> %v", account, err)
}

func (s *ERC6492Suite) Test06DeployedAccountAcceptsPlainSignature() {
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

	digest := core.Keccak256([]byte("go-evmkit-erc6492-deployed-plain"))
	sig, err := ownerKey.Sign(digest)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], digest.Bytes())

	ok, err := s.erc6492.ValidateSigOffchain(s.ctx, opts, NewValidateSigOffchainRequest(account, hash, sig.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().True(ok, "a deployed account's plain signature must pass the ERC-1271 branch")

	direct, err := s.erc6492.IsValidSignature(s.ctx, opts, erc1271.NewIsValidSignatureRequest(account, hash, sig.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().True(direct, "the embedded ERC-1271 call must agree")

	s.T().Logf("ERC6492 Test06DeployedAccountAcceptsPlainSignature Result")
	s.T().Logf("\taccount %s (override: wallet runtime, owner %s in slot 0) -> ValidateSigOffchain %t, IsValidSignature %t", account, owner, ok, direct)
}

func (s *ERC6492Suite) Test07DeployedAccountAcceptsWrappedSignature() {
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
	runtime, err := encoding.Hex.Decode(s.WalletRuntime)
	s.Require().NoError(err)
	var ownerSlot [32]byte
	copy(ownerSlot[12:], owner.Bytes())
	opts := bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(account, runtime).WithState(account, [32]byte{}, ownerSlot))

	digest := core.Keccak256([]byte("go-evmkit-erc6492-deployed-wrapped"))
	sig, err := ownerKey.Sign(digest)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], digest.Bytes())
	wrapped, err := EncodeWrappedSignature(NewWrappedSignature(s.nicks, append(append([]byte{}, salt[:]...), initCode...), sig.LegacyBytes()))
	s.Require().NoError(err)

	ok, err := s.erc6492.ValidateSigOffchain(s.ctx, opts, NewValidateSigOffchainRequest(account, hash, wrapped))
	s.Require().NoError(err)
	s.Require().True(ok, "a wrapped signature stays valid after the account is deployed; the factory call is skipped")

	s.T().Logf("ERC6492 Test07DeployedAccountAcceptsWrappedSignature Result")
	s.T().Logf("\taccount %s already has code (override), wrapped signature %d bytes -> valid %t", account, len(wrapped), ok)
}

func (s *ERC6492Suite) Test08DeployedAccountRetriesFailedWrappedSignatureAsPrepare() {
	ownerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	owner := core.PubkeyToAddress(ownerKey.PublicKey())
	otherKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	code, err := encoding.Hex.Decode(s.WalletCode)
	s.Require().NoError(err)
	args, err := abi.Pack(abi.NewTypes(abi.Address), owner)
	s.Require().NoError(err)
	initCode := append(append([]byte{}, code...), args...)
	var salt [32]byte
	copy(salt[:], core.Keccak256(owner.Bytes()).Bytes())
	account := eip1014.Address(s.nicks, salt, initCode)
	runtime, err := encoding.Hex.Decode(s.WalletRuntime)
	s.Require().NoError(err)
	var ownerSlot [32]byte
	copy(ownerSlot[12:], owner.Bytes())
	opts := bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(account, runtime).WithState(account, [32]byte{}, ownerSlot))

	digest := core.Keccak256([]byte("go-evmkit-erc6492-deployed-wrapped-other"))
	sig, err := otherKey.Sign(digest)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], digest.Bytes())
	wrapped, err := EncodeWrappedSignature(NewWrappedSignature(s.nicks, append(append([]byte{}, salt[:]...), initCode...), sig.LegacyBytes()))
	s.Require().NoError(err)

	ok, err := s.erc6492.ValidateSigOffchain(s.ctx, opts, NewValidateSigOffchainRequest(account, hash, wrapped))
	s.Require().ErrorIs(err, ErrDeployFailed, "a failed ERC-1271 check on a deployed account re-runs the factory as a prepare call, and CREATE2 onto existing code reverts")
	s.Require().False(ok)

	s.T().Logf("ERC6492 Test08DeployedAccountRetriesFailedWrappedSignatureAsPrepare Result")
	s.T().Logf("\taccount %s owned by %s, wrapped signature from %s -> %v", account, owner, core.PubkeyToAddress(otherKey.PublicKey()), err)
}

func (s *ERC6492Suite) Test09CaliburDelegatedAccountAcceptsOwnSignature() {
	if s.CaliburHex == "" {
		s.T().Skip("testenv: no Calibur configured for this network")
	}
	calibur, err := types.NewAddressFromHex(s.CaliburHex)
	s.Require().NoError(err)
	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(key.PublicKey())
	designator, err := eip7702.EncodeDelegation(calibur)
	s.Require().NoError(err)
	opts := bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(account, designator))

	digest := core.Keccak256([]byte("go-evmkit-erc6492-calibur"))
	sig, err := key.Sign(digest)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], digest.Bytes())

	ok, err := s.erc6492.ValidateSigOffchain(s.ctx, opts, NewValidateSigOffchainRequest(account, hash, sig.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().True(ok, "a Calibur-delegated EOA has code, so its signature goes through ERC-1271")

	s.T().Logf("ERC6492 Test09CaliburDelegatedAccountAcceptsOwnSignature Result")
	s.T().Logf("\taccount %s (override-delegated to Calibur %s) -> valid %t", account, calibur, ok)
}

func (s *ERC6492Suite) Test10CallIsValidSigAcceptsEOASignature() {
	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	signer := core.PubkeyToAddress(key.PublicKey())
	digest := core.Keccak256([]byte("go-evmkit-erc6492-singleton-eoa"))
	sig, err := key.Sign(digest)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], digest.Bytes())

	ok, err := s.erc6492.CallIsValidSig(s.ctx, nil, NewIsValidSigRequest(s.validator, signer, hash, sig.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().True(ok)

	s.T().Logf("ERC6492 Test10CallIsValidSigAcceptsEOASignature Result")
	s.T().Logf("\tvalidator %s, EOA signer %s, digest %s -> valid %t", s.validator, signer, digest, ok)
}

func (s *ERC6492Suite) Test11CallIsValidSigAcceptsCounterfactualSignature() {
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
	digest := core.Keccak256([]byte("go-evmkit-erc6492-singleton-counterfactual"))
	sig, err := ownerKey.Sign(digest)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], digest.Bytes())
	wrapped, err := EncodeWrappedSignature(NewWrappedSignature(s.nicks, append(append([]byte{}, salt[:]...), initCode...), sig.LegacyBytes()))
	s.Require().NoError(err)

	ok, err := s.erc6492.CallIsValidSig(s.ctx, nil, NewIsValidSigRequest(s.validator, account, hash, wrapped))
	s.Require().NoError(err)
	s.Require().True(ok, "isValidSig deploys the account in a reverted sub-call and returns its 1271 result")

	s.T().Logf("ERC6492 Test11CallIsValidSigAcceptsCounterfactualSignature Result")
	s.T().Logf("\taccount %s (undeployed, owner %s), wrapped %d bytes -> valid %t", account, owner, len(wrapped), ok)
}

func (s *ERC6492Suite) Test12CallIsValidSigWithSideEffectsAcceptsCounterfactualSignature() {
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
	digest := core.Keccak256([]byte("go-evmkit-erc6492-singleton-side-effects-call"))
	sig, err := ownerKey.Sign(digest)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], digest.Bytes())
	wrapped, err := EncodeWrappedSignature(NewWrappedSignature(s.nicks, append(append([]byte{}, salt[:]...), initCode...), sig.LegacyBytes()))
	s.Require().NoError(err)

	ok, err := s.erc6492.CallIsValidSigWithSideEffects(s.ctx, nil, NewIsValidSigWithSideEffectsRequest(s.validator, account, hash, wrapped))
	s.Require().NoError(err)
	s.Require().True(ok)

	s.T().Logf("ERC6492 Test12CallIsValidSigWithSideEffectsAcceptsCounterfactualSignature Result")
	s.T().Logf("\taccount %s (undeployed, owner %s) -> valid %t", account, owner, ok)
}

func (s *ERC6492Suite) Test13CallIsValidSigImplReadsRevertedResult() {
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
	digest := core.Keccak256([]byte("go-evmkit-erc6492-singleton-impl"))
	sig, err := ownerKey.Sign(digest)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], digest.Bytes())
	wrapped, err := EncodeWrappedSignature(NewWrappedSignature(s.nicks, append(append([]byte{}, salt[:]...), initCode...), sig.LegacyBytes()))
	s.Require().NoError(err)

	ok, err := s.erc6492.CallIsValidSigImpl(s.ctx, nil, NewIsValidSigImplRequest(s.validator, account, hash, wrapped, false, false))
	s.Require().NoError(err)
	s.Require().True(ok, "without side effects isValidSigImpl reverts with the result byte after deploying")

	s.T().Logf("ERC6492 Test13CallIsValidSigImplReadsRevertedResult Result")
	s.T().Logf("\taccount %s (undeployed), allowSideEffects false -> result read from the one-byte revert: %t", account, ok)
}

func (s *ERC6492Suite) Test14IsValidSigTransactionLeavesAccountUndeployed() {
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
	digest := core.Keccak256([]byte("go-evmkit-erc6492-singleton-tx-is-valid-sig"))
	sig, err := ownerKey.Sign(digest)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], digest.Bytes())
	wrapped, err := EncodeWrappedSignature(NewWrappedSignature(s.nicks, append(append([]byte{}, salt[:]...), initCode...), sig.LegacyBytes()))
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.erc6492.IsValidSig(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewIsValidSigRequest(s.validator, account, hash, wrapped))
	s.Require().NoError(err)
	sent, err := sentTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, sent, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "isValidSig transaction reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	var codeHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetCode("code", account.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &codeHex)))
	s.Require().Equal("0x", codeHex, "isValidSig undoes the counterfactual deploy even in a mined transaction")

	s.T().Logf("ERC6492 Test14IsValidSigTransactionLeavesAccountUndeployed Result")
	s.T().Logf("\taccount %s code after %s", account, codeHex)
	s.T().Logf("\tTx: %s (block %d, gas %d)", sent, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC6492Suite) Test15IsValidSigWithSideEffectsTransactionDeploysAccount() {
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
	digest := core.Keccak256([]byte("go-evmkit-erc6492-singleton-tx-side-effects"))
	sig, err := ownerKey.Sign(digest)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], digest.Bytes())
	wrapped, err := EncodeWrappedSignature(NewWrappedSignature(s.nicks, append(append([]byte{}, salt[:]...), initCode...), sig.LegacyBytes()))
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.erc6492.IsValidSigWithSideEffects(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewIsValidSigWithSideEffectsRequest(s.validator, account, hash, wrapped))
	s.Require().NoError(err)
	sent, err := sentTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, sent, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "isValidSigWithSideEffects transaction reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	var codeHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.ctx, rpc.ETHGetCode("code", account.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &codeHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "account code not readable at the receipt block")
	s.Require().Equal(strings.ToLower(s.WalletRuntime), strings.ToLower(codeHex), "the factory call is kept, so the account is deployed")

	ok, err := s.erc6492.CallIsValidSig(s.ctx, nil, NewIsValidSigRequest(s.validator, account, hash, sig.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().True(ok, "after deployment the plain ERC-1271 signature is valid")

	s.T().Logf("ERC6492 Test15IsValidSigWithSideEffectsTransactionDeploysAccount Result")
	s.T().Logf("\taccount %s deployed (%d code bytes), plain signature now valid %t", account, (len(codeHex)-2)/2, ok)
	s.T().Logf("\tTx: %s (block %d, gas %d)", sent, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC6492Suite) Test16IsValidSigImplTransactionWithSideEffectsDeploysAccount() {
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
	digest := core.Keccak256([]byte("go-evmkit-erc6492-singleton-tx-impl"))
	sig, err := ownerKey.Sign(digest)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], digest.Bytes())
	wrapped, err := EncodeWrappedSignature(NewWrappedSignature(s.nicks, append(append([]byte{}, salt[:]...), initCode...), sig.LegacyBytes()))
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.erc6492.IsValidSigImpl(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewIsValidSigImplRequest(s.validator, account, hash, wrapped, true, false))
	s.Require().NoError(err)
	sent, err := sentTx.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, sent, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "isValidSigImpl transaction reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	var codeHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.ctx, rpc.ETHGetCode("code", account.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &codeHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "account code not readable at the receipt block")
	s.Require().Equal(strings.ToLower(s.WalletRuntime), strings.ToLower(codeHex), "allowSideEffects keeps the deploy")

	s.T().Logf("ERC6492 Test16IsValidSigImplTransactionWithSideEffectsDeploysAccount Result")
	s.T().Logf("\taccount %s deployed by isValidSigImpl(allowSideEffects true)", account)
	s.T().Logf("\tTx: %s (block %d, gas %d)", sent, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC6492Suite) Test17DeploylessZeroSignerIsRejectedBeforeTheCall() {
	zero := types.ZeroAddress()
	digest := core.Keccak256([]byte("go-evmkit-erc6492-zero-signer-deployless"))
	var hash [32]byte
	copy(hash[:], digest.Bytes())
	unrecoverable := make([]byte, 65)
	unrecoverable[64] = 27
	code, err := encoding.Hex.Decode(ValidateSigOffchainByteCode)
	s.Require().NoError(err)
	args, err := abi.Pack(validateSigOffchainArgTypes, zero, hash[:], unrecoverable)
	s.Require().NoError(err)

	var raw string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHCall("validateSigOffchain", rpc.NewCallArgs("", "", encoding.Hex.EncodePrefixed(append(code, args...))), rpc.BlockTagLatest, nil, &raw)))
	data, err := encoding.Hex.Decode(raw)
	s.Require().NoError(err)
	onChain, err := DecodeValidateSigOffchain(data)
	s.Require().NoError(err)
	s.Require().True(onChain, "ecrecover returns the zero address for an unrecoverable signature, so the validator accepts a zero signer")

	ok, err := s.erc6492.ValidateSigOffchain(s.ctx, nil, NewValidateSigOffchainRequest(zero, hash, unrecoverable))
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)
	s.Require().False(ok)

	s.T().Logf("ERC6492 Test17DeploylessZeroSignerIsRejectedBeforeTheCall Result")
	s.T().Logf("\traw deployless eth_call, signer %s, r = s = 0, v = 27 -> on-chain valid %t", zero, onChain)
	s.T().Logf("\tValidateSigOffchain -> %v", err)
}

func (s *ERC6492Suite) Test18SingletonZeroSignerIsRejectedBeforeTheCall() {
	zero := types.ZeroAddress()
	digest := core.Keccak256([]byte("go-evmkit-erc6492-zero-signer-singleton"))
	var hash [32]byte
	copy(hash[:], digest.Bytes())
	unrecoverable := make([]byte, 65)
	unrecoverable[64] = 27
	calldata, err := isValidSigFn.EncodeCall(zero, hash[:], unrecoverable)
	s.Require().NoError(err)

	data, err := bind.Call(s.ctx, s.client, nil, s.validator, calldata)
	s.Require().NoError(err)
	onChain, err := DecodeIsValidSig(data)
	s.Require().NoError(err)
	s.Require().True(onChain, "the singleton's ecrecover branch also accepts a zero signer")

	ok, err := s.erc6492.CallIsValidSig(s.ctx, nil, NewIsValidSigRequest(s.validator, zero, hash, unrecoverable))
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)
	s.Require().False(ok)
	ok, err = s.erc6492.CallIsValidSigWithSideEffects(s.ctx, nil, NewIsValidSigWithSideEffectsRequest(s.validator, zero, hash, unrecoverable))
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)
	s.Require().False(ok)
	ok, err = s.erc6492.CallIsValidSigImpl(s.ctx, nil, NewIsValidSigImplRequest(s.validator, zero, hash, unrecoverable, false, false))
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)
	s.Require().False(ok)

	s.T().Logf("ERC6492 Test18SingletonZeroSignerIsRejectedBeforeTheCall Result")
	s.T().Logf("\traw isValidSig eth_call on %s, signer %s, r = s = 0, v = 27 -> on-chain valid %t", s.validator, zero, onChain)
	s.T().Logf("\tCallIsValidSig / WithSideEffects / Impl -> %v", err)
}

func (s *ERC6492Suite) Test19CallIsValidSigImplWithSideEffectsReturnsTheResult() {
	ownerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	owner := core.PubkeyToAddress(ownerKey.PublicKey())
	code, err := encoding.Hex.Decode(s.WalletCode)
	s.Require().NoError(err)
	args, err := abi.Pack(abi.NewTypes(abi.Address), owner)
	s.Require().NoError(err)
	initCode := append(append([]byte{}, code...), args...)
	var salt [32]byte
	copy(salt[:], core.Keccak256(append(owner.Bytes(), 0x19)).Bytes())
	account := eip1014.Address(s.nicks, salt, initCode)
	digest := core.Keccak256([]byte("go-evmkit-erc6492-singleton-impl-side-effects"))
	sig, err := ownerKey.Sign(digest)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], digest.Bytes())
	wrapped, err := EncodeWrappedSignature(NewWrappedSignature(s.nicks, append(append([]byte{}, salt[:]...), initCode...), sig.LegacyBytes()))
	s.Require().NoError(err)

	ok, err := s.erc6492.CallIsValidSigImpl(s.ctx, nil, NewIsValidSigImplRequest(s.validator, account, hash, wrapped, true, false))
	s.Require().NoError(err)
	s.Require().True(ok, "with side effects isValidSigImpl returns the bool instead of reverting")

	otherKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	otherSig, err := otherKey.Sign(digest)
	s.Require().NoError(err)
	otherWrapped, err := EncodeWrappedSignature(NewWrappedSignature(s.nicks, append(append([]byte{}, salt[:]...), initCode...), otherSig.LegacyBytes()))
	s.Require().NoError(err)
	rejected, err := s.erc6492.CallIsValidSigImpl(s.ctx, nil, NewIsValidSigImplRequest(s.validator, account, hash, otherWrapped, true, false))
	s.Require().NoError(err)
	s.Require().False(rejected)

	s.T().Logf("ERC6492 Test19CallIsValidSigImplWithSideEffectsReturnsTheResult Result")
	s.T().Logf("\taccount %s (undeployed), allowSideEffects true -> owner %t, other key %t", account, ok, rejected)
}
