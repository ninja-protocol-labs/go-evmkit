package erc5267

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
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip7702"
)

type ERC5267Suite struct {
	suite.Suite

	RPCURL       string
	ChainID      *big.Int
	Timeout      time.Duration
	CaliburHex   string
	MulticallHex string

	ctx    context.Context
	cancel context.CancelFunc

	client    rpc.Client
	calibur   *types.Address
	multicall *types.Address
	erc5267   *ERC5267
}

func TestERC5267Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Uniswap.Calibur == "" || c.Addresses.Standard.Multicall == "" {
		t.Skip("testenv: no Calibur or Multicall3 configured for this network")
	}

	suite.Run(t, &ERC5267Suite{
		RPCURL:       c.RPCURL,
		ChainID:      big.NewInt(int64(c.Constant.ChainID)),
		Timeout:      60 * time.Second,
		CaliburHex:   c.Addresses.Protocol.Uniswap.Calibur,
		MulticallHex: c.Addresses.Standard.Multicall,
	})
}

func (s *ERC5267Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc5267 = New(s.client)

	var err error
	s.calibur, err = types.NewAddressFromHex(s.CaliburHex)
	s.Require().NoError(err)
	s.multicall, err = types.NewAddressFromHex(s.MulticallHex)
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: Calibur %s as the ERC-5267 account code, Multicall3 %s as a contract without ERC-5267", s.calibur, s.multicall)
}

func (s *ERC5267Suite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC5267Suite) Test01DelegatedAccountReportsCaliburDomain() {
	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(key.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.calibur)
	s.Require().NoError(err)
	opts := bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(account, designator))

	got, err := s.erc5267.EIP712Domain(s.ctx, opts, NewEIP712DomainRequest(account))
	s.Require().NoError(err)
	s.Require().Equal(byte(0x1f), got.Fields)
	s.Require().Equal("Calibur", got.Name)
	s.Require().Equal("1.0.0", got.Version)
	s.Require().Zero(got.ChainID.Cmp(s.ChainID))
	s.Require().True(got.VerifyingContract.Equal(account))
	s.Require().Equal(append(make([]byte, 12), s.calibur.Bytes()...), got.Salt.Bytes())
	s.Require().Empty(got.Extensions)

	s.T().Logf("ERC5267 Test01DelegatedAccountReportsCaliburDomain Result")
	s.T().Logf("\taccount %s (override-delegated to Calibur %s)", account, s.calibur)
	s.T().Logf("\tfields 0x%02x, name %q, version %q, chainId %s, verifyingContract %s, salt %s", got.Fields, got.Name, got.Version, got.ChainID, got.VerifyingContract, got.Salt)
}

func (s *ERC5267Suite) Test02DomainSeparatorMatchesOnChain() {
	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(key.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.calibur)
	s.Require().NoError(err)
	opts := bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(account, designator))

	reported, err := s.erc5267.EIP712Domain(s.ctx, opts, NewEIP712DomainRequest(account))
	s.Require().NoError(err)
	domain, err := reported.Domain()
	s.Require().NoError(err)
	local, err := eip712.DomainSeparator(domain)
	s.Require().NoError(err)

	domainSeparatorFn := abi.NewFunction("domainSeparator", nil, abi.NewTypes(abi.Bytes32))
	data, err := bind.Call(s.ctx, s.client, opts, account, domainSeparatorFn.SelectorBytes())
	s.Require().NoError(err)
	onchain, err := domainSeparatorFn.DecodeSingleReturn[[]byte](data)
	s.Require().NoError(err)
	s.Require().Equal(onchain, local.Bytes())

	s.T().Logf("ERC5267 Test02DomainSeparatorMatchesOnChain Result")
	s.T().Logf("\taccount %s: eip712Domain() -> separator %s, domainSeparator() %s", account, local, types.NewHashFromBytes(onchain))
}

func (s *ERC5267Suite) Test03EOAIsNotImplemented() {
	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(key.PublicKey())

	got, err := s.erc5267.EIP712Domain(s.ctx, nil, NewEIP712DomainRequest(account))
	s.Require().ErrorIs(err, ErrNotImplementedERC5267)
	s.Require().Nil(got)

	s.T().Logf("ERC5267 Test03EOAIsNotImplemented Result")
	s.T().Logf("\tundelegated EOA %s: %v", account, err)
}

func (s *ERC5267Suite) Test04ContractWithoutERC5267IsNotImplemented() {
	got, err := s.erc5267.EIP712Domain(s.ctx, nil, NewEIP712DomainRequest(s.multicall))
	s.Require().ErrorIs(err, ErrNotImplementedERC5267)
	rpcErr, isRPC := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(isRPC, "%v", err)
	s.Require().True(rpcErr.Reverted(), "code %d, message %q", rpcErr.Code, rpcErr.Message)
	s.Require().Nil(got)

	s.T().Logf("ERC5267 Test04ContractWithoutERC5267IsNotImplemented Result")
	s.T().Logf("\tMulticall3 %s: %v (reverted %t)", s.multicall, err, rpcErr.Reverted())
}

func (s *ERC5267Suite) Test05PinnedBlockWithOverride() {
	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(key.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.calibur)
	s.Require().NoError(err)

	var blockHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("block", &blockHex)))
	opts := bind.NewCallOptions().WithBlock(blockHex).WithStateOverride(rpc.NewStateOverride().WithCode(account, designator))

	got, err := s.erc5267.EIP712Domain(s.ctx, opts, NewEIP712DomainRequest(account))
	s.Require().NoError(err)
	s.Require().True(got.VerifyingContract.Equal(account))

	s.T().Logf("ERC5267 Test05PinnedBlockWithOverride Result")
	s.T().Logf("\taccount %s at block %s -> name %q, verifyingContract %s", account, blockHex, got.Name, got.VerifyingContract)
}

func (s *ERC5267Suite) Test06NodeErrorIsNotNotImplemented() {
	opts := bind.NewCallOptions().WithBlock("0xffffffffff")
	got, err := s.erc5267.EIP712Domain(s.ctx, opts, NewEIP712DomainRequest(s.multicall))
	s.Require().Nil(got)
	s.Require().Error(err)
	s.Require().NotErrorIs(err, ErrNotImplementedERC5267)
	rpcErr, isRPC := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(isRPC, "%v", err)
	s.Require().False(rpcErr.Reverted(), "code %d, message %q", rpcErr.Code, rpcErr.Message)

	s.T().Logf("ERC5267 Test06NodeErrorIsNotNotImplemented Result")
	s.T().Logf("\tblock 0xffffffffff: code %d, message %q, reverted %t", rpcErr.Code, rpcErr.Message, rpcErr.Reverted())
}
