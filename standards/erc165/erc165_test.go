package erc165

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var (
	interfaceIDERC165  = [4]byte{0x01, 0xff, 0xc9, 0xa7}
	interfaceIDERC721  = [4]byte{0x80, 0xac, 0x58, 0xcd}
	interfaceIDInvalid = [4]byte{0xff, 0xff, 0xff, 0xff}
)

type ERC165Suite struct {
	suite.Suite

	RPCURL               string
	Timeout              time.Duration
	ContractHex          string
	NonERC165ContractHex string

	ctx    context.Context
	cancel context.CancelFunc

	client            rpc.Client
	contract          *types.Address
	nonERC165Contract *types.Address
	erc165            *ERC165
}

func TestERC165Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)

	suite.Run(t, &ERC165Suite{
		RPCURL:               c.RPCURL,
		Timeout:              60 * time.Second,
		ContractHex:          c.Addresses.Protocol.Uniswap.V4.PositionManager,
		NonERC165ContractHex: c.Addresses.Standard.Multicall,
	})
}

func (s *ERC165Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL)

	var err error
	s.contract, err = types.NewAddressFromHex(s.ContractHex)
	s.Require().NoError(err)

	s.nonERC165Contract, err = types.NewAddressFromHex(s.NonERC165ContractHex)
	s.Require().NoError(err)

	s.erc165 = New(s.client)
}

func (s *ERC165Suite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC165Suite) Test01SupportsInterfaceERC165() {
	ok, err := s.erc165.SupportsInterface(s.ctx, nil, NewSupportsInterfaceRequest(s.contract, interfaceIDERC165))
	s.Require().NoError(err)
	s.Require().True(ok)
}

func (s *ERC165Suite) Test02SupportsInterfaceERC721() {
	ok, err := s.erc165.SupportsInterface(s.ctx, nil, NewSupportsInterfaceRequest(s.contract, interfaceIDERC721))
	s.Require().NoError(err)
	s.Require().True(ok)
}

func (s *ERC165Suite) Test03SupportsInterfaceUnsupported() {
	ok, err := s.erc165.SupportsInterface(s.ctx, nil, NewSupportsInterfaceRequest(s.contract, interfaceIDInvalid))
	s.Require().NoError(err)
	s.Require().False(ok)
}

func (s *ERC165Suite) Test04SupportsInterfaceNotImplemented() {
	ok, err := s.erc165.SupportsInterface(s.ctx, nil, NewSupportsInterfaceRequest(s.nonERC165Contract, interfaceIDERC165))
	s.Require().Error(err)
	s.Require().False(ok)
	s.Require().ErrorIs(err, ErrNotImplementedERC165)
	rpcErr, isRPC := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(isRPC, "%v", err)
	s.Require().True(rpcErr.Reverted(), "code %d, message %q", rpcErr.Code, rpcErr.Message)

	s.T().Logf("ERC165 Test04SupportsInterfaceNotImplemented Result")
	s.T().Logf("\tcontract %s: %v (reverted %t)", s.nonERC165Contract, err, rpcErr.Reverted())
}

func (s *ERC165Suite) Test05NodeErrorIsNotNotImplemented() {
	opts := bind.NewCallOptions().WithBlock("0xffffffffff")
	ok, err := s.erc165.SupportsInterface(s.ctx, opts, NewSupportsInterfaceRequest(s.nonERC165Contract, interfaceIDERC165))
	s.Require().False(ok)
	s.Require().Error(err)
	s.Require().NotErrorIs(err, ErrNotImplementedERC165)
	rpcErr, isRPC := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(isRPC, "%v", err)
	s.Require().False(rpcErr.Reverted(), "code %d, message %q", rpcErr.Code, rpcErr.Message)

	s.T().Logf("ERC165 Test05NodeErrorIsNotNotImplemented Result")
	s.T().Logf("\tblock 0xffffffffff: code %d, message %q, reverted %t", rpcErr.Code, rpcErr.Message, rpcErr.Reverted())
}
