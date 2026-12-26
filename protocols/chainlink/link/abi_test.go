package link

import (
	"encoding/json/jsontext"
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestEncodeTransferAndCall(t *testing.T) {
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")

	data, err := EncodeTransferAndCall(to, big.NewInt(1_000_000_000_000_000_000), []byte{0x01, 0x02})
	require.NoError(t, err)
	require.Equal(t, "0x4000aea0000000000000000000000000000000000000000000000000000000000000beef0000000000000000000000000000000000000000000000000de0b6b3a7640000000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000020102000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	empty, err := EncodeTransferAndCall(to, big.NewInt(1), nil)
	require.NoError(t, err)
	same, err := EncodeTransferAndCall(to, big.NewInt(1), []byte{})
	require.NoError(t, err)
	require.Equal(t, same, empty)
	require.Len(t, empty, 4+4*32)
}

func TestEncodeTransferAndCallRejects(t *testing.T) {
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")

	_, err := EncodeTransferAndCall(to, big.NewInt(-1), nil)
	require.ErrorContains(t, err, "link: encodeTransferAndCall: ")
	_, err = EncodeTransferAndCall(to, new(big.Int).Lsh(big.NewInt(1), 256), nil)
	require.ErrorContains(t, err, "link: encodeTransferAndCall: ")
}

func TestDecodeTransferAndCall(t *testing.T) {
	word, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	ok, err := DecodeTransferAndCall(word)
	require.NoError(t, err)
	require.True(t, ok)

	ok, err = DecodeTransferAndCall(make([]byte, 32))
	require.NoError(t, err)
	require.False(t, ok)

	_, err = DecodeTransferAndCall([]byte{0x01})
	require.ErrorContains(t, err, "link: decodeTransferAndCall: ")
}

func TestEncodeOnTokenTransfer(t *testing.T) {
	sender := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")

	data, err := EncodeOnTokenTransfer(sender, big.NewInt(5), nil)
	require.NoError(t, err)
	require.Equal(t, "0xa4c0ed36000000000000000000000000000000000000000000000000000000000000dead000000000000000000000000000000000000000000000000000000000000000500000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	_, err = EncodeOnTokenTransfer(sender, big.NewInt(-1), nil)
	require.ErrorContains(t, err, "link: encodeOnTokenTransfer: ")
}

func TestTransferEventTopic(t *testing.T) {
	topic0, ok := transferEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0xe19260aff97b920c7df27010903aeb9c8d2be5d310a2c67824cf3f15396e4c16", encoding.Hex.EncodePrefixed(topic0[:]))
	require.Equal(t, 3, transferEvent.TopicCount())
}

func TestMapRevertError(t *testing.T) {
	for _, tc := range []struct {
		reason string
		want   error
	}{
		{"ERC20: transfer amount exceeds balance", erc20.ErrInsufficientBalance},
		{"ERC20: transfer to the zero address", erc20.ErrInvalidReceiver},
		{"LinkToken: transfer/approve to this contract address", erc20.ErrInvalidReceiver},
		{"ERC20: something else", erc20.ErrUnknown},
	} {
		packed, err := abi.Pack(abi.NewTypes(abi.String), tc.reason)
		require.NoError(t, err)
		data := append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...)
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted: " + tc.reason, Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(data) + `"`)}

		err = MapRevertError(rpcErr)
		require.ErrorIs(t, err, tc.want)
		require.ErrorIs(t, err, rpcErr)
		require.NotErrorIs(t, err, ErrReverted)
	}

	args, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256), types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD"), big.NewInt(1), big.NewInt(2))
	require.NoError(t, err)
	sel := abi.NewError("ERC20InsufficientBalance", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256)).Selector()
	custom := append(sel[:], args...)
	err = MapRevertError(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(custom) + `"`)})
	require.ErrorIs(t, err, erc20.ErrInsufficientBalance)

	for _, rpcErr := range []*rpc.ResponseError{
		{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x"`)},
		{Code: 3, Message: "execution reverted"},
		{Code: -32000, Message: "execution reverted"},
	} {
		err = MapRevertError(rpcErr)
		require.ErrorIs(t, err, ErrReverted)
		require.ErrorIs(t, err, rpcErr)
	}

	opcode := &rpc.ResponseError{Code: -32003, Message: "EVM error: InvalidFEOpcode"}
	require.Same(t, opcode, MapRevertError(opcode))
	transport := errors.New("dial tcp: connection refused")
	require.Same(t, transport, MapRevertError(transport))
	require.NoError(t, MapRevertError((*rpc.ResponseError)(nil)))
	require.NoError(t, MapRevertError(nil))
}
