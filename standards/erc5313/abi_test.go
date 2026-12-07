package erc5313

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelector(t *testing.T) {
	require.Equal(t, "owner()", ownerFn.Signature())
	require.Equal(t, "0x8da5cb5b", ownerFn.Selector().String())
	require.Equal(t, "0x8da5cb5b", encoding.Hex.EncodePrefixed(EncodeOwner()))
}

func TestDecodeOwner(t *testing.T) {
	word, err := encoding.Hex.Decode("0x000000000000000000000000538c4f2afa012911851dadf0655cb61377e7a8eb")
	require.NoError(t, err)
	owner, err := DecodeOwner(word)
	require.NoError(t, err)
	require.Equal(t, "0x538C4F2AfA012911851dAdf0655cb61377e7a8EB", owner.String())

	renounced, err := DecodeOwner(make([]byte, 32))
	require.NoError(t, err)
	require.True(t, renounced.IsZero())

	maxWord, err := encoding.Hex.Decode("0x000000000000000000000000ffffffffffffffffffffffffffffffffffffffff")
	require.NoError(t, err)
	highest, err := DecodeOwner(maxWord)
	require.NoError(t, err)
	require.Equal(t, "0xFFfFfFffFFfffFFfFFfFFFFFffFFFffffFfFFFfF", highest.String())
}

func TestDecodeOwnerRejectsGarbage(t *testing.T) {
	dirty, err := encoding.Hex.Decode("0x000000000000000000000001538c4f2afa012911851dadf0655cb61377e7a8eb")
	require.NoError(t, err)
	owner, err := DecodeOwner(dirty)
	require.ErrorIs(t, err, abi.ErrDirtyPadding)
	require.ErrorContains(t, err, "erc5313: decodeOwner: ")
	require.Nil(t, owner)

	for _, data := range [][]byte{nil, {}, {0x01}, make([]byte, 31)} {
		owner, err := DecodeOwner(data)
		require.ErrorContains(t, err, "erc5313: decodeOwner: ", "%x", data)
		require.Nil(t, owner)
	}
}

func TestMapRevertError(t *testing.T) {
	for _, data := range []string{``, `"0x"`, `"0x118cdaa7000000000000000000000000f39fd6e51aad88f6f4ce6ab8827279cfffb92266"`, `"0xdeadbeef"`, `42`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", rpcErr))
		require.ErrorIs(t, mapped, ErrNotImplementedERC5313, data)
		require.ErrorIs(t, mapped, rpcErr, data)
	}

	transport := errors.New("dial tcp: connection refused")
	require.Equal(t, transport, MapRevertError(transport))
	require.NotErrorIs(t, MapRevertError(transport), ErrNotImplementedERC5313)
	require.NoError(t, MapRevertError(nil))
	require.NoError(t, MapRevertError((*rpc.ResponseError)(nil)))

	for _, node := range []*rpc.ResponseError{
		{Code: -32603, Message: "internal error"},
		{Code: -32005, Message: "limit exceeded"},
		{Code: -32000, Message: "header not found"},
		{Code: 429, Message: "Too Many Requests"},
	} {
		wrapped := fmt.Errorf("rpc: eth_call: %w", node)
		require.Same(t, wrapped, MapRevertError(wrapped), node.Message)
		require.NotErrorIs(t, MapRevertError(wrapped), ErrNotImplementedERC5313, node.Message)
	}
}
