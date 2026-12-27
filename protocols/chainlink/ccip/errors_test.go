package ccip

import (
	"encoding/json/jsontext"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestRevertSelectorsMatchSolidity(t *testing.T) {
	for sig, sel := range map[string]string{
		"UnsupportedDestinationChain(uint64)": "0xae236d9c",
		"InsufficientFeeTokenAmount()":        "0x07da6ee6",
		"InvalidMsgValue()":                   "0x1841b4e1",
		"CursedByRMN(uint64)":                 "0xfdbd6a72",
		"CursedByRMN()":                       "0x53ad11d8",
		"GetSupportedTokensFunctionalityRemovedCheckAdminRegistry()": "0x9e7177c8",
		"TokenMaxCapacityExceeded(uint256,uint256,address)":          "0x1a76572a",
		"TokenRateLimitReached(uint256,uint256,address)":             "0xd0c8d23a",
		"InvalidDataLength(uint8,uint256)":                           "0xd9437f9d",
		"InvalidDataLength(uint8)":                                   "0xb4205b42",
	} {
		raw, err := encoding.Hex.Decode(sel)
		require.NoError(t, err)
		e, ok := revertErrors[abi.MustParseSelector(raw)]
		require.True(t, ok, sig)
		require.Equal(t, sig, e.def.Signature())
	}
	require.Len(t, revertErrors, 103)
}

func TestDecodeError(t *testing.T) {
	data, err := errUnsupportedDestinationChain.Encode(uint64(42))
	require.NoError(t, err)
	err = DecodeError(data)
	require.ErrorIs(t, err, ErrUnsupportedDestinationChain)
	require.ErrorContains(t, err, "[42]")

	data, err = errTokenRateLimitReached.Encode(big.NewInt(3), big.NewInt(4), types.MustNewAddressFromHex("0x88A2d74F47a237a62e7A51cdDa67270CE381555e"))
	require.NoError(t, err)
	require.ErrorIs(t, DecodeError(data), ErrTokenRateLimitReached)

	insufficient := errInsufficientFeeTokenAmount.Selector()
	require.ErrorIs(t, DecodeError(insufficient[:]), ErrInsufficientFeeTokenAmount)
	require.ErrorIs(t, DecodeError([]byte{0x9e, 0x71, 0x77, 0xc8}), ErrGetSupportedTokensFunctionalityRemovedCheckAdminRegistry)
	unsupported := errUnsupportedDestinationChain.Selector()
	require.ErrorIs(t, DecodeError(unsupported[:]), ErrUnsupportedDestinationChain)
	require.ErrorIs(t, DecodeError([]byte{1, 2}), ErrUnknown)
	require.ErrorIs(t, DecodeError([]byte{1, 2, 3, 4}), ErrUnknown)

	reason, err := abi.NewError("Error", abi.NewTypes(abi.String)).Encode("boom")
	require.NoError(t, err)
	err = DecodeError(reason)
	require.ErrorIs(t, err, ErrUnknown)
	require.ErrorContains(t, err, "boom")
}

func TestMapRevertError(t *testing.T) {
	require.Nil(t, MapRevertError(nil))
	plain := fmt.Errorf("dial failed")
	require.Equal(t, plain, MapRevertError(plain))
	data, err := errInvalidMsgValue.Encode()
	require.NoError(t, err)
	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(data) + `"`)}
	err = MapRevertError(fmt.Errorf("rpc: eth_call: %w", revert))
	require.ErrorIs(t, err, ErrInvalidMsgValue)
	require.ErrorIs(t, err, revert)
}
