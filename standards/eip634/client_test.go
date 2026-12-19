package eip634

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

func TestTextSendsCalldataAndDecodes(t *testing.T) {
	resolver := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	node := types.MustNewHashFromHex("0xee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835")
	block := "0x195693e"
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, resolver.String(), call.To)
		switch call.Data {
		case "0x59d1d43cee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a534758350000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000000375726c0000000000000000000000000000000000000000000000000000000000":
			require.Equal(t, block, e.Params.([]any)[1])
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000001268747470733a2f2f766974616c696b2e63610000000000000000000000000000"
		case "0x01ffc9a759d1d43c00000000000000000000000000000000000000000000000000000000":
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		default:
			t.Fatalf("unexpected calldata %v", call.Data)
		}
		return nil
	}).Twice()

	var client IERC634 = New(c)
	text, err := client.Text(t.Context(), bind.NewCallOptions().WithBlock(block), NewTextRequest(resolver, node, KeyURL))
	require.NoError(t, err)
	require.Equal(t, "https://vitalik.ca", text)
	supported, err := client.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(resolver, TextInterfaceID))
	require.NoError(t, err)
	require.True(t, supported)
}

func TestTextErrors(t *testing.T) {
	resolver := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	node := types.MustNewHashFromHex("0xee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835")

	transport := errors.New("dial tcp: connection refused")
	broken := mocks.NewClient(t)
	broken.EXPECT().Call(mock.Anything, mock.Anything).Return(transport).Once()
	text, err := NewERC634Reader(broken).Text(t.Context(), nil, NewTextRequest(resolver, node, KeyURL))
	require.ErrorIs(t, err, transport)
	require.ErrorContains(t, err, "eip634: text: ")
	require.Empty(t, text)

	reverting := mocks.NewClient(t)
	reverting.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted"}).Once()
	_, err = NewERC634Reader(reverting).Text(t.Context(), nil, NewTextRequest(resolver, node, KeyURL))
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)

	eoa := mocks.NewClient(t)
	eoa.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x"
		return nil
	}).Once()
	text, err = NewERC634Reader(eoa).Text(t.Context(), nil, NewTextRequest(resolver, node, KeyURL))
	require.ErrorContains(t, err, "eip634: text: eip634: decodeText: ")
	require.Empty(t, text)

	client := NewERC634Reader(mocks.NewClient(t))
	for _, req := range []*TextRequest{nil, NewTextRequest(nil, node, KeyURL), NewTextRequest(resolver, nil, KeyURL)} {
		_, err = client.Text(t.Context(), nil, req)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "eip634: text: ")
	}
}
