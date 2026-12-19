package erc5267

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestEIP712DomainSendsCallAndDecodes(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	result, err := eip712DomainFn.EncodeReturn([]byte{0x0f}, "Token", "1", big.NewInt(84532), contract, make([]byte, 32), []*big.Int{})
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Equal(t, "0x84b0196e", call.Data)
		require.Equal(t, rpc.BlockTagLatest, params[1])
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
		return nil
	}).Once()

	got, err := NewERC5267Reader(c).EIP712Domain(t.Context(), nil, NewEIP712DomainRequest(contract))
	require.NoError(t, err)
	require.Equal(t, byte(0x0f), got.Fields)
	require.Equal(t, "Token", got.Name)
	require.Equal(t, "1", got.Version)
	require.Zero(t, got.ChainID.Cmp(big.NewInt(84532)))
	require.True(t, got.VerifyingContract.Equal(contract))
}

func TestEIP712DomainForwardsCallOptions(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	result, err := eip712DomainFn.EncodeReturn([]byte{0x0f}, "Token", "1", big.NewInt(1), contract, make([]byte, 32), []*big.Int{})
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		params := e.Params.([]any)
		require.Equal(t, "0x1b4", params[1])
		require.Len(t, params, 3)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
		return nil
	}).Once()

	opts := bind.NewCallOptions().WithBlock("0x1b4").WithStateOverride(rpc.NewStateOverride().WithCode(contract, []byte{0xef, 0x01, 0x00}))
	_, err = NewERC5267Reader(c).EIP712Domain(t.Context(), opts, NewEIP712DomainRequest(contract))
	require.NoError(t, err)
}

func TestEIP712DomainEmptyReturnIsNotImplemented(t *testing.T) {
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x"
		return nil
	}).Once()

	got, err := NewERC5267Reader(c).EIP712Domain(t.Context(), nil, NewEIP712DomainRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")))
	require.ErrorIs(t, err, ErrNotImplementedERC5267)
	require.Nil(t, got)
}

func TestEIP712DomainRevertIsNotImplemented(t *testing.T) {
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted"}).Once()

	got, err := NewERC5267Reader(c).EIP712Domain(t.Context(), nil, NewEIP712DomainRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")))
	require.ErrorIs(t, err, ErrNotImplementedERC5267)
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	require.True(t, ok)
	require.Equal(t, 3, rpcErr.Code)
	require.Nil(t, got)
}

func TestEIP712DomainTransportErrorIsNotNotImplemented(t *testing.T) {
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(errors.New("rpc: send http request: connection refused")).Once()

	got, err := NewERC5267Reader(c).EIP712Domain(t.Context(), nil, NewEIP712DomainRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")))
	require.ErrorContains(t, err, "connection refused")
	require.NotErrorIs(t, err, ErrNotImplementedERC5267)
	require.Nil(t, got)
}

func TestEIP712DomainRejectsInvalidRequest(t *testing.T) {
	got, err := NewERC5267Reader(mocks.NewClient(t)).EIP712Domain(t.Context(), nil, NewEIP712DomainRequest(nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc5267: eip712Domain: invalid request: contract is nil")
	require.Nil(t, got)
}
