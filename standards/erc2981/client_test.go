package erc2981

import (
	"context"
	"encoding/json/jsontext"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

func TestRoyaltyInfoSendsCallAndDecodes(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Equal(t, "0x2a55205a00000000000000000000000000000000000000000000000000000000000000070000000000000000000000000000000000000000000000000de0b6b3a7640000", call.Data)
		require.Equal(t, "0x1b4", params[1])
		*e.Result.(*string) = "0x000000000000000000000000222222222222222222222222222222222222222200000000000000000000000000000000000000000000000000b1a2bc2ec50000"
		return nil
	}).Once()

	info, err := NewERC2981Reader(c).RoyaltyInfo(t.Context(), bind.NewCallOptions().WithBlock("0x1b4"), NewRoyaltyInfoRequest(contract, big.NewInt(7), big.NewInt(1_000_000_000_000_000_000)))
	require.NoError(t, err)
	require.True(t, info.Receiver.Equal(types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")))
	require.Equal(t, "50000000000000000", info.Amount.String())
}

func TestRoyaltyInfoMapsRevert(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x4e487b710000000000000000000000000000000000000000000000000000000000000011"`)}).Once()

	info, err := NewERC2981Reader(c).RoyaltyInfo(t.Context(), nil, NewRoyaltyInfoRequest(contract, big.NewInt(0), big.NewInt(1)))
	require.ErrorIs(t, err, ErrUnknown)
	require.ErrorContains(t, err, "erc2981: royaltyInfo: ")
	require.Nil(t, info)
}

func TestRoyaltyInfoRejectsMalformedResult(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	for _, result := range []string{"0x", "0x01", "0xzz", "0x0000000000000000000000000000000000000000000000000000000000000001"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Once()

			info, err := NewERC2981Reader(c).RoyaltyInfo(t.Context(), nil, NewRoyaltyInfoRequest(contract, big.NewInt(1), big.NewInt(1)))
			require.ErrorContains(t, err, "erc2981: royaltyInfo: ")
			require.Nil(t, info)
		})
	}
}

func TestRoyaltyInfoRejectsInvalidRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	e := NewERC2981Reader(mocks.NewClient(t))

	info, err := e.RoyaltyInfo(t.Context(), nil, NewRoyaltyInfoRequest(contract, big.NewInt(-1), big.NewInt(1)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "erc2981: royaltyInfo: ")
	require.Nil(t, info)

	info, err = e.RoyaltyInfo(t.Context(), nil, NewRoyaltyInfoRequest(contract, big.NewInt(1), big.NewInt(-1)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, info)
}

func TestEmbeddedERC165IsPromoted(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, "0x01ffc9a72a55205a00000000000000000000000000000000000000000000000000000000", call.Data)
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Once()

	var client IERC2981 = New(c)
	supported, err := client.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(contract, InterfaceID))
	require.NoError(t, err)
	require.True(t, supported)
}
