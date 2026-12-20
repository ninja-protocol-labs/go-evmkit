package erc165

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

func TestEncodeSupportsInterface(t *testing.T) {
	interfaceId := InterfaceID{0x80, 0xac, 0x58, 0xcd}
	data, err := EncodeSupportsInterface(interfaceId)
	require.NoError(t, err)
	require.Equal(t, []byte{0x01, 0xff, 0xc9, 0xa7}, data[:4])

	vals, err := supportsInterfaceFn.DecodeCall(data)
	require.NoError(t, err)
	require.Equal(t, interfaceId[:], vals[0].([]byte))
}

func TestDecodeSupportsInterface(t *testing.T) {
	data, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	ok, err := DecodeSupportsInterface(data)
	require.NoError(t, err)
	require.True(t, ok)
}

func TestDecodeSupportsInterfaceRejectsGarbage(t *testing.T) {
	_, err := DecodeSupportsInterface([]byte{0x01, 0x02})
	require.Error(t, err)
}

func TestMapRevertError(t *testing.T) {
	require.NoError(t, MapRevertError(nil))
	var success *rpc.ResponseError
	require.NoError(t, MapRevertError(success))

	plain := fmt.Errorf("dial tcp: connection refused")
	require.Same(t, plain, MapRevertError(plain))

	for _, rpcErr := range []*rpc.ResponseError{
		{Code: 3, Message: "execution reverted"},
		{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)},
		{Code: -32000, Message: "execution reverted: invalid opcode"},
	} {
		mapped := MapRevertError(rpcErr)
		require.ErrorIs(t, mapped, ErrNotImplementedERC165)
		got, ok := errors.AsType[*rpc.ResponseError](mapped)
		require.True(t, ok)
		require.Same(t, rpcErr, got)
	}

	wrapped := fmt.Errorf("rpc: %s: %w", rpc.MethodETHCall, &rpc.ResponseError{Code: 3, Message: "execution reverted"})
	require.ErrorIs(t, MapRevertError(wrapped), ErrNotImplementedERC165)

	for _, node := range []*rpc.ResponseError{
		{Code: -32603, Message: "internal error"},
		{Code: -32005, Message: "limit exceeded"},
		{Code: -32000, Message: "header not found"},
		{Code: 429, Message: "Too Many Requests"},
	} {
		wrapped := fmt.Errorf("rpc: eth_call: %w", node)
		require.Same(t, wrapped, MapRevertError(wrapped), node.Message)
		require.NotErrorIs(t, MapRevertError(wrapped), ErrNotImplementedERC165, node.Message)
	}
}

func TestNewInterfaceID(t *testing.T) {
	require.Equal(t, InterfaceID{}, NewInterfaceID())
	require.Equal(t, IERC165ID, NewInterfaceID(supportsInterfaceFn.Selector()))
	require.Equal(t, "0x01ffc9a7", IERC165ID.String())
	require.Equal(t, "0x00000000", InterfaceID{}.String())

	sels := []abi.Selector{
		abi.NewFunction("balanceOf", abi.NewTypes(abi.Address), nil).Selector(),
		abi.NewFunction("ownerOf", abi.NewTypes(abi.Uint256), nil).Selector(),
		abi.NewFunction("safeTransferFrom", abi.NewTypes(abi.Address, abi.Address, abi.Uint256, abi.Bytes), nil).Selector(),
		abi.NewFunction("safeTransferFrom", abi.NewTypes(abi.Address, abi.Address, abi.Uint256), nil).Selector(),
		abi.NewFunction("transferFrom", abi.NewTypes(abi.Address, abi.Address, abi.Uint256), nil).Selector(),
		abi.NewFunction("approve", abi.NewTypes(abi.Address, abi.Uint256), nil).Selector(),
		abi.NewFunction("setApprovalForAll", abi.NewTypes(abi.Address, abi.Bool), nil).Selector(),
		abi.NewFunction("getApproved", abi.NewTypes(abi.Uint256), nil).Selector(),
		abi.NewFunction("isApprovedForAll", abi.NewTypes(abi.Address, abi.Address), nil).Selector(),
	}
	erc721 := NewInterfaceID(sels...)
	require.Equal(t, InterfaceID{0x80, 0xac, 0x58, 0xcd}, erc721)
	require.Equal(t, "0x80ac58cd", erc721.String())

	reversed := make([]abi.Selector, len(sels))
	for i := range sels {
		reversed[len(sels)-1-i] = sels[i]
	}
	require.Equal(t, erc721, NewInterfaceID(reversed...))
	require.Equal(t, InterfaceID{}, NewInterfaceID(sels[0], sels[0]))
	require.Equal(t, NewInterfaceID(sels[1:]...), NewInterfaceID(append(sels, sels[0])...))
	require.Equal(t, InterfaceID(sels[0]), NewInterfaceID(sels[0]))
}

func TestInterfaceIDEqual(t *testing.T) {
	require.True(t, IERC165ID.Equal(InterfaceID{0x01, 0xff, 0xc9, 0xa7}))
	require.True(t, InterfaceID{}.Equal(InterfaceID{}))
	for i := range 4 {
		id := IERC165ID
		id[i] ^= 0x01
		require.False(t, IERC165ID.Equal(id))
		require.False(t, id.Equal(IERC165ID))
	}
}

func TestInterfaceIDZeroAllocs(t *testing.T) {
	a, b, c := abi.Selector{0x01, 0x02, 0x03, 0x04}, abi.Selector{0xff, 0x00, 0xff, 0x00}, abi.Selector{0xde, 0xad, 0xbe, 0xef}
	var id InterfaceID
	var ok bool
	require.Zero(t, testing.AllocsPerRun(100, func() { id = NewInterfaceID(a, b, c) }))
	require.Zero(t, testing.AllocsPerRun(100, func() { ok = id.Equal(IERC165ID) }))
	require.False(t, ok)
}
