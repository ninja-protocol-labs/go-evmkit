package erc2981

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorAndInterfaceID(t *testing.T) {
	require.Equal(t, "0x2a55205a", royaltyInfoFn.Selector().String())
	require.Equal(t, InterfaceID, erc165.NewInterfaceID(royaltyInfoFn.Selector()))
	require.Equal(t, "0x2a55205a", InterfaceID.String())
}

func TestErrorSelectors(t *testing.T) {
	require.Equal(t, "0x6f483d09", errInvalidDefaultRoyalty.Selector().String())
	require.Equal(t, "0xb6d9900a", errInvalidDefaultRoyaltyReceiver.Selector().String())
	require.Equal(t, "0xdfd1fc1b", errInvalidTokenRoyalty.Selector().String())
	require.Equal(t, "0x969f0852", errInvalidTokenRoyaltyReceiver.Selector().String())
}

func TestEncodeRoyaltyInfoMatchesCast(t *testing.T) {
	data, err := EncodeRoyaltyInfo(big.NewInt(7), big.NewInt(1_000_000_000_000_000_000))
	require.NoError(t, err)
	require.Equal(t, "0x2a55205a"+
		"0000000000000000000000000000000000000000000000000000000000000007"+
		"0000000000000000000000000000000000000000000000000de0b6b3a7640000", encoding.Hex.EncodePrefixed(data))

	maxUint := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	data, err = EncodeRoyaltyInfo(maxUint, big.NewInt(0))
	require.NoError(t, err)
	require.Equal(t, "0x2a55205a"+
		"ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"+
		"0000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))
}

func TestEncodeRoyaltyInfoRejectsOutOfRange(t *testing.T) {
	_, err := EncodeRoyaltyInfo(big.NewInt(-1), big.NewInt(1))
	require.ErrorContains(t, err, "erc2981: encodeRoyaltyInfo: ")
	_, err = EncodeRoyaltyInfo(big.NewInt(1), new(big.Int).Lsh(big.NewInt(1), 256))
	require.ErrorContains(t, err, "erc2981: encodeRoyaltyInfo: ")
}

func TestDecodeRoyaltyInfo(t *testing.T) {
	data, err := encoding.Hex.Decode("0x" +
		"0000000000000000000000001111111111111111111111111111111111111111" +
		"00000000000000000000000000000000000000000000000000b1a2bc2ec50000")
	require.NoError(t, err)
	info, err := DecodeRoyaltyInfo(data)
	require.NoError(t, err)
	require.True(t, info.Receiver.Equal(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")))
	require.Equal(t, "50000000000000000", info.Amount.String())

	info, err = DecodeRoyaltyInfo(make([]byte, 64))
	require.NoError(t, err)
	require.True(t, info.Receiver.Equal(types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")))
	require.Zero(t, info.Amount.Sign())

	dirtyAddress, err := encoding.Hex.Decode("0x" +
		"0000000000000000000000011111111111111111111111111111111111111111" +
		"0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	info, err = DecodeRoyaltyInfo(dirtyAddress)
	require.ErrorContains(t, err, "erc2981: decodeRoyaltyInfo: ")
	require.Nil(t, info)

	for _, short := range [][]byte{{}, make([]byte, 32), make([]byte, 63)} {
		info, err = DecodeRoyaltyInfo(short)
		require.ErrorContains(t, err, "erc2981: decodeRoyaltyInfo: ", len(short))
		require.Nil(t, info)
	}
}

func TestMapRevertError(t *testing.T) {
	word := "0000000000000000000000000000000000000000000000000000000000002711"
	zero := "0000000000000000000000000000000000000000000000000000000000000000"
	for _, tc := range []struct {
		name   string
		revert string
		want   error
	}{
		{"invalid default royalty", "0x6f483d09" + word + word, ErrInvalidDefaultRoyalty},
		{"invalid default receiver", "0xb6d9900a" + zero, ErrInvalidDefaultRoyaltyReceiver},
		{"invalid token royalty", "0xdfd1fc1b" + word + word + word, ErrInvalidTokenRoyalty},
		{"invalid token receiver", "0x969f0852" + word + zero, ErrInvalidTokenRoyaltyReceiver},
		{"mulDiv overflow panic", "0x4e487b710000000000000000000000000000000000000000000000000000000000000011", ErrUnknown},
		{"error string", "0x08c379a0" + word, ErrUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + tc.revert + `"`)}
			mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", rpcErr))
			require.ErrorIs(t, mapped, tc.want)
			require.ErrorIs(t, mapped, rpcErr)
		})
	}

	for _, data := range []string{``, `"0x"`, `"0x6f483d"`, `"0xzz"`, `42`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		require.Equal(t, error(rpcErr), MapRevertError(rpcErr), data)
	}
	transport := errors.New("dial tcp: connection refused")
	require.Equal(t, transport, MapRevertError(transport))
	require.NoError(t, MapRevertError(nil))
}
