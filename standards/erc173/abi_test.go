package erc173

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorsAndInterfaceID(t *testing.T) {
	require.Equal(t, "transferOwnership(address)", transferOwnershipFn.Signature())
	require.Equal(t, "0xf2fde38b", transferOwnershipFn.Selector().String())
	require.Equal(t, "0x118cdaa7", errOwnableUnauthorizedAccount.Selector().String())
	require.Equal(t, "0x1e4fbdf7", errOwnableInvalidOwner.Selector().String())

	require.Equal(t, "0x7f5828d0", InterfaceID.String())
	owner := abi.NewFunction("owner", nil, abi.NewTypes(abi.Address)).Selector()
	transfer := transferOwnershipFn.Selector()
	xor := erc165.NewInterfaceID(owner, transfer)
	require.Equal(t, InterfaceID, xor)
}

func TestEventSignatureAndTopics(t *testing.T) {
	require.Equal(t, "OwnershipTransferred(address,address)", ownershipTransferredEvent.Signature())
	topic0, ok := ownershipTransferredEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0", encoding.Hex.EncodePrefixed(topic0[:]))
	require.Equal(t, 3, ownershipTransferredEvent.TopicCount(), "both owners are indexed")
}

func TestEncodeTransferOwnership(t *testing.T) {
	data, err := EncodeTransferOwnership(types.MustNewAddressFromHex("0x000000000000000000000000000000000000beef"))
	require.NoError(t, err)
	require.Equal(t, "0xf2fde38b000000000000000000000000000000000000000000000000000000000000beef", encoding.Hex.EncodePrefixed(data))

	renounce, err := EncodeTransferOwnership(types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000"))
	require.NoError(t, err)
	require.Equal(t, "0xf2fde38b0000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(renounce))

	data, err = EncodeTransferOwnership(nil)
	require.EqualError(t, err, "erc173: encodeTransferOwnership: newOwner is nil")
	require.Nil(t, data)
}

func TestMapRevertError(t *testing.T) {
	for _, tc := range []struct {
		name   string
		revert string
		want   error
	}{
		{"unauthorized account", "0x118cdaa7000000000000000000000000000000000000000000000000000000000000beef", ErrUnauthorizedAccount},
		{"invalid owner", "0x1e4fbdf70000000000000000000000000000000000000000000000000000000000000000", ErrInvalidOwner},
		{"selector only", "0x118cdaa7", ErrUnauthorizedAccount},
		{"unknown", "0xdeadbeef", ErrUnknown},
		{"error string", "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000204f776e61626c653a2063616c6c6572206973206e6f7420746865206f776e6572", ErrUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + tc.revert + `"`)}
			mapped := MapRevertError(fmt.Errorf("rpc: eth_estimateGas: %w", rpcErr))
			require.ErrorIs(t, mapped, tc.want)
			require.ErrorIs(t, mapped, rpcErr)
		})
	}

	for _, data := range []string{``, `"0x"`, `"0x118cda"`, `"0xzz"`, `42`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		require.Equal(t, error(rpcErr), MapRevertError(rpcErr), data)
	}
	transport := errors.New("dial tcp: connection refused")
	require.Equal(t, transport, MapRevertError(transport))
	require.NoError(t, MapRevertError(nil))
	require.NoError(t, MapRevertError((*rpc.ResponseError)(nil)))
}
