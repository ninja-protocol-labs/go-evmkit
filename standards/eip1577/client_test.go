package eip1577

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

func TestContenthashSendsCalldataAndDecodes(t *testing.T) {
	resolver := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	vitalik := types.MustNewHashFromHex("0xee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835")
	block := "0x195693e"
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, resolver.String(), call.To)
		switch call.Data {
		case "0xbc1c58d1ee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835":
			require.Equal(t, block, e.Params.([]any)[1])
			*e.Result.(*string) = "0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000026e301017012207fabe64745b67ef4ac6c186489bbece85baa91c991ec2bb4ebf41b8adaafcdd20000000000000000000000000000000000000000000000000000"
		case "0x01ffc9a7bc1c58d100000000000000000000000000000000000000000000000000000000":
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		default:
			t.Fatalf("unexpected calldata %v", call.Data)
		}
		return nil
	}).Twice()

	var client IEIP1577 = New(c)
	contenthash, err := client.Contenthash(t.Context(), bind.NewCallOptions().WithBlock(block), NewContenthashRequest(resolver, vitalik))
	require.NoError(t, err)
	text, err := FormatContenthash(contenthash)
	require.NoError(t, err)
	require.Equal(t, "ipfs://QmWw2WsxasK1C5bBfzoAscCBgsoDWAhy5BHp7AwtCZ7PhT", text)
	supported, err := client.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(resolver, ContenthashInterfaceID))
	require.NoError(t, err)
	require.True(t, supported)
}

func TestContenthashErrors(t *testing.T) {
	resolver := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	node := types.MustNewHashFromHex("0xee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835")

	transport := errors.New("dial tcp: connection refused")
	broken := mocks.NewClient(t)
	broken.EXPECT().Call(mock.Anything, mock.Anything).Return(transport).Once()
	contenthash, err := NewEIP1577Reader(broken).Contenthash(t.Context(), nil, NewContenthashRequest(resolver, node))
	require.ErrorIs(t, err, transport)
	require.ErrorContains(t, err, "eip1577: contenthash: ")
	require.Nil(t, contenthash)

	reverting := mocks.NewClient(t)
	reverting.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted"}).Once()
	_, err = NewEIP1577Reader(reverting).Contenthash(t.Context(), nil, NewContenthashRequest(resolver, node))
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)

	eoa := mocks.NewClient(t)
	eoa.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x"
		return nil
	}).Once()
	contenthash, err = NewEIP1577Reader(eoa).Contenthash(t.Context(), nil, NewContenthashRequest(resolver, node))
	require.ErrorContains(t, err, "eip1577: contenthash: eip1577: decodeContenthash: ")
	require.Nil(t, contenthash)

	client := NewEIP1577Reader(mocks.NewClient(t))
	for _, req := range []*ContenthashRequest{nil, NewContenthashRequest(nil, node), NewContenthashRequest(resolver, nil)} {
		_, err = client.Contenthash(t.Context(), nil, req)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "eip1577: contenthash: ")
	}
}
