package erc1271

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorAndMagicValue(t *testing.T) {
	require.Equal(t, "0x1626ba7e", isValidSignatureFn.Selector().String())
	require.Equal(t, core.Keccak256([]byte("isValidSignature(bytes32,bytes)")).Bytes()[:4], magicValue[:])
}

func TestEncodeIsValidSignature(t *testing.T) {
	hash := [32]byte{0x01, 0x02}
	signature := append(make([]byte, 64), 0x1b)

	data, err := EncodeIsValidSignature(hash, signature)
	require.NoError(t, err)
	require.Equal(t, magicValue[:], data[:4])

	out, err := isValidSignatureFn.DecodeCall(data)
	require.NoError(t, err)
	require.Equal(t, hash[:], out[0])
	require.Equal(t, signature, out[1])
}

func TestEncodeIsValidSignatureEmptySignature(t *testing.T) {
	data, err := EncodeIsValidSignature([32]byte{}, nil)
	require.NoError(t, err)

	out, err := isValidSignatureFn.DecodeCall(data)
	require.NoError(t, err)
	require.Empty(t, out[1])
}

func TestDecodeIsValidSignature(t *testing.T) {
	for _, tc := range []struct {
		name string
		data string
		want [4]byte
	}{
		{"magic", "0x1626ba7e00000000000000000000000000000000000000000000000000000000", MagicValue()},
		{"invalid sentinel", "0xffffffff00000000000000000000000000000000000000000000000000000000", [4]byte{0xff, 0xff, 0xff, 0xff}},
		{"zero", "0x0000000000000000000000000000000000000000000000000000000000000000", [4]byte{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := encoding.Hex.Decode(tc.data)
			require.NoError(t, err)

			got, err := DecodeIsValidSignature(data)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestDecodeIsValidSignatureRejectsGarbage(t *testing.T) {
	for _, data := range [][]byte{nil, {0x16, 0x26, 0xba, 0x7e}, append([]byte{0x16, 0x26, 0xba, 0x7e}, make([]byte, 27)...), append([]byte{0x16, 0x26, 0xba, 0x7e, 0x01}, make([]byte, 27)...)} {
		_, err := DecodeIsValidSignature(data)
		require.ErrorContains(t, err, "erc1271: decodeIsValidSignature: ")
	}
}

func TestMapRevertError(t *testing.T) {
	raw, err := json.Marshal("0x")
	require.NoError(t, err)
	original := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: raw}

	mapped := MapRevertError(original)
	require.ErrorIs(t, mapped, ErrNotImplementedERC1271)
	rpcErr, ok := errors.AsType[*rpc.ResponseError](mapped)
	require.True(t, ok)
	require.Same(t, original, rpcErr)

	for _, revert := range []*rpc.ResponseError{
		{Code: -32000, Message: "execution reverted"},
		{Code: -32015, Message: "VM execution error: Reverted"},
	} {
		require.ErrorIs(t, MapRevertError(fmt.Errorf("rpc: eth_call: %w", revert)), ErrNotImplementedERC1271, revert.Message)
	}

	for _, node := range []*rpc.ResponseError{
		{Code: -32603, Message: "internal error"},
		{Code: -32005, Message: "limit exceeded"},
		{Code: -32000, Message: "header not found"},
		{Code: 429, Message: "Too Many Requests"},
	} {
		wrapped := fmt.Errorf("rpc: eth_call: %w", node)
		require.Same(t, wrapped, MapRevertError(wrapped), node.Message)
		require.NotErrorIs(t, MapRevertError(wrapped), ErrNotImplementedERC1271, node.Message)
	}

	transport := errors.New("rpc: send http request: connection refused")
	require.Same(t, transport, MapRevertError(transport))
	require.NoError(t, MapRevertError(nil))
	var typedNil *rpc.ResponseError
	require.NoError(t, MapRevertError(typedNil))
}

func TestIsValidSignatureFunctionShape(t *testing.T) {
	require.Equal(t, abi.NewTypes(abi.Bytes32, abi.Bytes), isValidSignatureFn.Inputs())
	require.Equal(t, abi.NewTypes(abi.Bytes4), isValidSignatureFn.Outputs())
}

func TestConstantsReturnCopies(t *testing.T) {
	magicValueCopy := MagicValue()
	magicValueCopy[0] ^= 0xff
	require.NotEqual(t, magicValueCopy, MagicValue())
}
