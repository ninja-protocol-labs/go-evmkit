package erc5267

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

func TestSelector(t *testing.T) {
	require.Equal(t, "0x84b0196e", eip712DomainFn.Selector().String())
	require.Equal(t, core.Keccak256([]byte("eip712Domain()")).Bytes()[:4], EncodeEIP712Domain())
}

func TestEIP712DomainFunctionShape(t *testing.T) {
	require.Empty(t, eip712DomainFn.Inputs())
	require.Equal(t, abi.NewTypes(abi.Bytes1, abi.String, abi.String, abi.Uint256, abi.Address, abi.Bytes32, abi.Slice(abi.Uint256)), eip712DomainFn.Outputs())
}

func TestDecodeEIP712DomainOpenZeppelin(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	data, err := eip712DomainFn.EncodeReturn([]byte{0x0f}, "Test Token", "1", big.NewInt(84532), token, make([]byte, 32), []*big.Int{})
	require.NoError(t, err)

	got, err := DecodeEIP712Domain(data)
	require.NoError(t, err)
	require.Equal(t, byte(0x0f), got.Fields)
	require.Equal(t, "Test Token", got.Name)
	require.Equal(t, "1", got.Version)
	require.Zero(t, got.ChainID.Cmp(big.NewInt(84532)))
	require.True(t, got.VerifyingContract.Equal(token))
	require.Equal(t, make([]byte, 32), got.Salt.Bytes())
	require.Empty(t, got.Extensions)
}

func TestDecodeEIP712DomainSaltAndExtensions(t *testing.T) {
	account := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	salt := make([]byte, 32)
	salt[31] = 0x05
	data, err := eip712DomainFn.EncodeReturn([]byte{0x1f}, "Calibur", "1.0.0", big.NewInt(1), account, salt, []*big.Int{big.NewInt(7), big.NewInt(9)})
	require.NoError(t, err)

	got, err := DecodeEIP712Domain(data)
	require.NoError(t, err)
	require.Equal(t, byte(0x1f), got.Fields)
	require.Equal(t, salt, got.Salt.Bytes())
	require.Len(t, got.Extensions, 2)
	require.Zero(t, got.Extensions[0].Cmp(big.NewInt(7)))
	require.Zero(t, got.Extensions[1].Cmp(big.NewInt(9)))
}

func TestDecodeEIP712DomainRejectsGarbage(t *testing.T) {
	valid, err := eip712DomainFn.EncodeReturn([]byte{0x0f}, "n", "1", big.NewInt(1), types.ZeroAddress(), make([]byte, 32), []*big.Int{})
	require.NoError(t, err)
	dirtyFields := append([]byte{}, valid...)
	dirtyFields[1] = 0x01

	for _, data := range [][]byte{nil, make([]byte, 32), valid[:len(valid)-1], dirtyFields} {
		_, err := DecodeEIP712Domain(data)
		require.ErrorContains(t, err, "erc5267: decodeEIP712Domain: ")
	}
}

func TestMapRevertError(t *testing.T) {
	raw, err := json.Marshal("0x")
	require.NoError(t, err)
	original := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: raw}

	mapped := MapRevertError(original)
	require.ErrorIs(t, mapped, ErrNotImplementedERC5267)
	rpcErr, ok := errors.AsType[*rpc.ResponseError](mapped)
	require.True(t, ok)
	require.Same(t, original, rpcErr)

	transport := errors.New("rpc: send http request: connection refused")
	require.Same(t, transport, MapRevertError(transport))
	require.NoError(t, MapRevertError(nil))
	var typedNil *rpc.ResponseError
	require.NoError(t, MapRevertError(typedNil))

	for _, node := range []*rpc.ResponseError{
		{Code: -32603, Message: "internal error"},
		{Code: -32005, Message: "limit exceeded"},
		{Code: -32000, Message: "header not found"},
		{Code: 429, Message: "Too Many Requests"},
	} {
		wrapped := fmt.Errorf("rpc: eth_call: %w", node)
		require.Same(t, wrapped, MapRevertError(wrapped), node.Message)
		require.NotErrorIs(t, MapRevertError(wrapped), ErrNotImplementedERC5267, node.Message)
	}
}
