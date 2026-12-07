package erc1271

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip7702"
)

type ERC1271Suite struct {
	suite.Suite

	RPCURL       string
	Timeout      time.Duration
	CaliburHex   string
	MulticallHex string

	ctx    context.Context
	cancel context.CancelFunc

	client    rpc.Client
	calibur   *types.Address
	multicall *types.Address
	erc1271   *ERC1271
}

func TestERC1271Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Uniswap.Calibur == "" || c.Addresses.Standard.Multicall == "" {
		t.Skip("testenv: no Calibur or Multicall3 configured for this network")
	}

	suite.Run(t, &ERC1271Suite{
		RPCURL:       c.RPCURL,
		Timeout:      60 * time.Second,
		CaliburHex:   c.Addresses.Protocol.Uniswap.Calibur,
		MulticallHex: c.Addresses.Standard.Multicall,
	})
}

func (s *ERC1271Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc1271 = New(s.client)

	var err error
	s.calibur, err = types.NewAddressFromHex(s.CaliburHex)
	s.Require().NoError(err)
	s.multicall, err = types.NewAddressFromHex(s.MulticallHex)
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: Calibur %s as the ERC-1271 account code, Multicall3 %s as a contract without ERC-1271", s.calibur, s.multicall)
}

func (s *ERC1271Suite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC1271Suite) Test01DelegatedAccountAcceptsOwnSignature() {
	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(key.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.calibur)
	s.Require().NoError(err)
	opts := bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(account, designator))

	digest := core.Keccak256([]byte("go-evmkit-erc1271-own-signature"))
	sig, err := key.Sign(digest)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], digest.Bytes())

	ok, err := s.erc1271.IsValidSignature(s.ctx, opts, NewIsValidSignatureRequest(account, hash, sig.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().True(ok, "a Calibur-delegated account must accept its own raw ECDSA signature")

	s.T().Logf("ERC1271 Test01DelegatedAccountAcceptsOwnSignature Result")
	s.T().Logf("\taccount %s (override-delegated to Calibur %s)", account, s.calibur)
	s.T().Logf("\tdigest %s, signature %d bytes -> valid %t", digest, len(sig.LegacyBytes()), ok)
}

func (s *ERC1271Suite) Test02DelegatedAccountRejectsOtherSigner() {
	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(key.PublicKey())
	otherKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	designator, err := eip7702.EncodeDelegation(s.calibur)
	s.Require().NoError(err)
	opts := bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(account, designator))

	digest := core.Keccak256([]byte("go-evmkit-erc1271-other-signer"))
	sig, err := otherKey.Sign(digest)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], digest.Bytes())

	ok, err := s.erc1271.IsValidSignature(s.ctx, opts, NewIsValidSignatureRequest(account, hash, sig.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().False(ok)

	s.T().Logf("ERC1271 Test02DelegatedAccountRejectsOtherSigner Result")
	s.T().Logf("\taccount %s, signer %s, digest %s -> valid %t", account, core.PubkeyToAddress(otherKey.PublicKey()), digest, ok)
}

func (s *ERC1271Suite) Test03DelegatedAccountRejectsOtherDigest() {
	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(key.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.calibur)
	s.Require().NoError(err)
	opts := bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(account, designator))

	signed := core.Keccak256([]byte("go-evmkit-erc1271-signed"))
	asked := core.Keccak256([]byte("go-evmkit-erc1271-asked"))
	sig, err := key.Sign(signed)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], asked.Bytes())

	ok, err := s.erc1271.IsValidSignature(s.ctx, opts, NewIsValidSignatureRequest(account, hash, sig.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().False(ok)

	s.T().Logf("ERC1271 Test03DelegatedAccountRejectsOtherDigest Result")
	s.T().Logf("\taccount %s signed %s, asked about %s -> valid %t", account, signed, asked, ok)
}

func (s *ERC1271Suite) Test04EOAIsNotImplemented() {
	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(key.PublicKey())
	digest := core.Keccak256([]byte("go-evmkit-erc1271-eoa"))
	sig, err := key.Sign(digest)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], digest.Bytes())

	ok, err := s.erc1271.IsValidSignature(s.ctx, nil, NewIsValidSignatureRequest(account, hash, sig.LegacyBytes()))
	s.Require().ErrorIs(err, ErrNotImplementedERC1271)
	s.Require().False(ok)

	s.T().Logf("ERC1271 Test04EOAIsNotImplemented Result")
	s.T().Logf("\tundelegated EOA %s: %v", account, err)
}

func (s *ERC1271Suite) Test05ContractWithoutERC1271IsNotImplemented() {
	digest := core.Keccak256([]byte("go-evmkit-erc1271-multicall"))
	var hash [32]byte
	copy(hash[:], digest.Bytes())

	ok, err := s.erc1271.IsValidSignature(s.ctx, nil, NewIsValidSignatureRequest(s.multicall, hash, append(make([]byte, 64), 0x1b)))
	s.Require().ErrorIs(err, ErrNotImplementedERC1271)
	rpcErr, isRPC := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(isRPC, "%v", err)
	s.Require().True(rpcErr.Reverted(), "code %d, message %q", rpcErr.Code, rpcErr.Message)
	s.Require().False(ok)

	s.T().Logf("ERC1271 Test05ContractWithoutERC1271IsNotImplemented Result")
	s.T().Logf("\tMulticall3 %s: %v (reverted %t)", s.multicall, err, rpcErr.Reverted())
}

func (s *ERC1271Suite) Test06PinnedBlockBeforeOverrideStillWorks() {
	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(key.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.calibur)
	s.Require().NoError(err)

	var blockHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("block", &blockHex)))
	opts := bind.NewCallOptions().WithBlock(blockHex).WithStateOverride(rpc.NewStateOverride().WithCode(account, designator))

	digest := core.Keccak256([]byte("go-evmkit-erc1271-pinned"))
	sig, err := key.Sign(digest)
	s.Require().NoError(err)
	var hash [32]byte
	copy(hash[:], digest.Bytes())

	ok, err := s.erc1271.IsValidSignature(s.ctx, opts, NewIsValidSignatureRequest(account, hash, sig.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().True(ok)

	s.T().Logf("ERC1271 Test06PinnedBlockBeforeOverrideStillWorks Result")
	s.T().Logf("\taccount %s at block %s with override -> valid %t", account, blockHex, ok)
}

func (s *ERC1271Suite) Test07NodeErrorIsNotNotImplemented() {
	opts := bind.NewCallOptions().WithBlock("0xffffffffff")
	digest := core.Keccak256([]byte("go-evmkit-erc1271-node-error"))
	var hash [32]byte
	copy(hash[:], digest.Bytes())

	ok, err := s.erc1271.IsValidSignature(s.ctx, opts, NewIsValidSignatureRequest(s.multicall, hash, append(make([]byte, 64), 0x1b)))
	s.Require().False(ok)
	s.Require().Error(err)
	s.Require().NotErrorIs(err, ErrNotImplementedERC1271)
	rpcErr, isRPC := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(isRPC, "%v", err)
	s.Require().False(rpcErr.Reverted(), "code %d, message %q", rpcErr.Code, rpcErr.Message)

	s.T().Logf("ERC1271 Test07NodeErrorIsNotNotImplemented Result")
	s.T().Logf("\tblock 0xffffffffff: code %d, message %q, reverted %t", rpcErr.Code, rpcErr.Message, rpcErr.Reverted())
}
