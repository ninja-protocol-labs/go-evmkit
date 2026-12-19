package eip205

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

func TestABISendsCalldataAndDecodes(t *testing.T) {
	resolver := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	vitalik := types.MustNewHashFromHex("0xee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835")
	block := "0x195693e"
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, resolver.String(), call.To)
		switch call.Data {
		case "0x2203ab56ee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835000000000000000000000000000000000000000000000000000000000000000f":
			require.Equal(t, block, e.Params.([]any)[1])
			*e.Result.(*string) = "0x00000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000002cd9010082a2646e616d656341424964747970656866756e6374696f6ea2d81900d81901d81902656576656e740000000000000000000000000000000000000000"
		case "0x01ffc9a72203ab5600000000000000000000000000000000000000000000000000000000":
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		default:
			t.Fatalf("unexpected calldata %v", call.Data)
		}
		return nil
	}).Twice()

	var client IEIP205 = New(c)
	record, err := client.ABI(t.Context(), bind.NewCallOptions().WithBlock(block), NewABIRequest(resolver, vitalik, ContentTypeJSON|ContentTypeZlibJSON|ContentTypeCBOR|ContentTypeURI))
	require.NoError(t, err)
	require.Equal(t, ContentTypeCBOR, record.ContentType)
	json, err := ABIToJSON(record.ContentType, record.Data)
	require.NoError(t, err)
	require.Equal(t, `[{"name":"ABI","type":"function"},{"name":"ABI","type":"event"}]`, string(json))
	supported, err := client.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(resolver, ABIInterfaceID))
	require.NoError(t, err)
	require.True(t, supported)
}

func TestABINoneIsAnEmptyRecord(t *testing.T) {
	resolver := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	node := types.MustNewHashFromHex("0xee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000000"
		return nil
	}).Once()

	record, err := NewEIP205Reader(c).ABI(t.Context(), nil, NewABIRequest(resolver, node, ContentTypeJSON))
	require.NoError(t, err)
	require.Zero(t, record.ContentType)
	require.Empty(t, record.Data)
}

func TestABIRejectsUnexpectedContentTypes(t *testing.T) {
	resolver := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	node := types.MustNewHashFromHex("0xee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835")

	for _, tc := range []struct {
		requested uint64
		result    string
		want      string
	}{
		{ContentTypeJSON | ContentTypeCBOR, "0x0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000025b5d000000000000000000000000000000000000000000000000000000000000", "0x2 for request 0x5"},
		{ContentTypeJSON | ContentTypeZlibJSON, "0x0000000000000000000000000000000000000000000000000000000000000003000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000025b5d000000000000000000000000000000000000000000000000000000000000", "0x3 for request 0x3"},
		{ContentTypeJSON, "0x0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000025b5d000000000000000000000000000000000000000000000000000000000000", "0 with 2 bytes of data"},
		{^uint64(0), "0x0000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000025b5d000000000000000000000000000000000000000000000000000000000000", "0x10000000000000000 for request 0xffffffffffffffff"},
	} {
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			*e.Result.(*string) = tc.result
			return nil
		}).Once()
		record, err := NewEIP205Reader(c).ABI(t.Context(), nil, NewABIRequest(resolver, node, tc.requested))
		require.ErrorIs(t, err, ErrUnexpectedContentType)
		require.EqualError(t, err, "eip205: abi: eip205: unexpected content type: "+tc.want)
		require.Nil(t, record)
	}
}

func TestABIErrors(t *testing.T) {
	resolver := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	node := types.MustNewHashFromHex("0xee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835")

	transport := errors.New("dial tcp: connection refused")
	broken := mocks.NewClient(t)
	broken.EXPECT().Call(mock.Anything, mock.Anything).Return(transport).Once()
	record, err := NewEIP205Reader(broken).ABI(t.Context(), nil, NewABIRequest(resolver, node, ContentTypeJSON))
	require.ErrorIs(t, err, transport)
	require.ErrorContains(t, err, "eip205: abi: ")
	require.Nil(t, record)

	reverting := mocks.NewClient(t)
	reverting.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted"}).Once()
	_, err = NewEIP205Reader(reverting).ABI(t.Context(), nil, NewABIRequest(resolver, node, ContentTypeJSON))
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)

	eoa := mocks.NewClient(t)
	eoa.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x"
		return nil
	}).Once()
	record, err = NewEIP205Reader(eoa).ABI(t.Context(), nil, NewABIRequest(resolver, node, ContentTypeJSON))
	require.ErrorContains(t, err, "eip205: abi: eip205: decodeABI: ")
	require.Nil(t, record)

	client := NewEIP205Reader(mocks.NewClient(t))
	for _, req := range []*ABIRequest{nil, NewABIRequest(nil, node, ContentTypeJSON), NewABIRequest(resolver, nil, ContentTypeJSON), NewABIRequest(resolver, node, 0)} {
		_, err = client.ABI(t.Context(), nil, req)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "eip205: abi: ")
	}
}
