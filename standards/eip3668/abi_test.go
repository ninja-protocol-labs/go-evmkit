package eip3668

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestOffchainLookupSelector(t *testing.T) {
	require.Equal(t, "OffchainLookup(address,string[],bytes,bytes4,bytes)", offchainLookupErr.Signature())
	require.Equal(t, [4]byte(offchainLookupErr.Selector()), OffchainLookupSelector())
	require.Equal(t, "0x556f1830", encoding.Hex.EncodePrefixed(offchainLookupSelector[:]))
}

func TestNewOffchainLookup(t *testing.T) {
	sender := types.MustNewAddressFromHex("0xaabbCCDdeeaABBcCddeeaABbCCDdEeAabBccDDee")
	require.Equal(t, &OffchainLookup{
		Sender:           sender,
		URLs:             []string{"https://example.com/{data}"},
		CallData:         []byte{0x01},
		CallbackFunction: [4]byte{0xf4, 0xd4, 0xd2, 0xf8},
		ExtraData:        []byte{0x02},
	}, NewOffchainLookup(sender, []string{"https://example.com/{data}"}, []byte{0x01}, [4]byte{0xf4, 0xd4, 0xd2, 0xf8}, []byte{0x02}))
	require.Equal(t, &OffchainLookup{}, NewOffchainLookup(nil, nil, nil, [4]byte{}, nil))
}

func TestOffchainLookupEncoding(t *testing.T) {
	lookup := NewOffchainLookup(types.MustNewAddressFromHex("0xaabbccddeeaabbccddeeaabbccddeeaabbccddee"), []string{"https://example.com/gateway/{sender}/{data}.json", "https://example.com/gateway/{sender}.json"}, []byte{0x00, 0x11, 0x22, 0x33}, [4]byte{0xf4, 0xd4, 0xd2, 0xf8}, []byte{0xde, 0xad, 0xbe, 0xef})
	golden := "0x556f1830000000000000000000000000aabbccddeeaabbccddeeaabbccddeeaabbccddee00000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000001c0f4d4d2f80000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000000000000000000000000000000000000000003068747470733a2f2f6578616d706c652e636f6d2f676174657761792f7b73656e6465727d2f7b646174617d2e6a736f6e00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000002968747470733a2f2f6578616d706c652e636f6d2f676174657761792f7b73656e6465727d2e6a736f6e0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000400112233000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004deadbeef00000000000000000000000000000000000000000000000000000000"

	encoded, err := EncodeOffchainLookup(lookup)
	require.NoError(t, err)
	require.Equal(t, golden, encoding.Hex.EncodePrefixed(encoded))
	decoded, err := DecodeOffchainLookup(encoded)
	require.NoError(t, err)
	require.Equal(t, lookup, decoded)

	empty, err := encoding.Hex.Decode("0x556f1830000000000000000000000000aabbccddeeaabbccddeeaabbccddeeaabbccddee00000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000c0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000e0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	decoded, err = DecodeOffchainLookup(empty)
	require.NoError(t, err)
	require.Empty(t, decoded.URLs)
	require.Empty(t, decoded.CallData)
	require.Equal(t, [4]byte{}, decoded.CallbackFunction)
	require.Empty(t, decoded.ExtraData)
	reencoded, err := EncodeOffchainLookup(decoded)
	require.NoError(t, err)
	require.Equal(t, empty, reencoded)

	for _, data := range [][]byte{nil, {}, encoded[:4], encoded[:100], empty[:len(empty)-32], append([]byte{0x55, 0x6f, 0x18, 0x31}, encoded[4:]...)} {
		lookup, err := DecodeOffchainLookup(data)
		require.ErrorContains(t, err, "eip3668: decodeOffchainLookup: ")
		require.Nil(t, lookup)
	}

	_, err = EncodeOffchainLookup(nil)
	require.EqualError(t, err, "eip3668: encodeOffchainLookup: lookup or sender is nil")
	_, err = EncodeOffchainLookup(NewOffchainLookup(nil, nil, nil, [4]byte{}, nil))
	require.EqualError(t, err, "eip3668: encodeOffchainLookup: lookup or sender is nil")
}

func TestEncodeCallback(t *testing.T) {
	calldata, err := EncodeCallback(NewOffchainLookup(nil, nil, nil, [4]byte{0xf4, 0xd4, 0xd2, 0xf8}, []byte{0xde, 0xad, 0xbe, 0xef}), []byte{0xde, 0xad, 0xbe, 0xef, 0xde, 0xca, 0xfb, 0xad})
	require.NoError(t, err)
	require.Equal(t, "0xf4d4d2f8000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000800000000000000000000000000000000000000000000000000000000000000008deadbeefdecafbad0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004deadbeef00000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(calldata))

	_, err = EncodeCallback(nil, nil)
	require.EqualError(t, err, "eip3668: encodeCallback: lookup is nil")
}

func TestOffchainLookupFromError(t *testing.T) {
	revert := "0x556f1830000000000000000000000000aabbccddeeaabbccddeeaabbccddeeaabbccddee00000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000c0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000e0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000"
	data, err := json.Marshal(revert)
	require.NoError(t, err)
	rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: data}

	lookup, ok := OffchainLookupFromError(fmt.Errorf("bind: call: %w", rpcErr))
	require.True(t, ok)
	require.Equal(t, "0xaabbCCDdeeaABBcCddeeaABbCCDdEeAabBccDDee", lookup.Sender.String())

	for _, err := range []error{
		nil,
		errors.New("dial tcp: connection refused"),
		(*rpc.ResponseError)(nil),
		&rpc.ResponseError{Code: 3, Message: "execution reverted"},
		&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"0x08c379a0"`)},
		&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"0x556f1830"`)},
		&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"0x556f18"`)},
		&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`{"data":"0x556f1830"}`)},
		&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"zz"`)},
	} {
		lookup, ok := OffchainLookupFromError(err)
		require.False(t, ok, "%v", err)
		require.Nil(t, lookup)
	}
}

func TestConstantsReturnCopies(t *testing.T) {
	offchainLookupSelectorCopy := OffchainLookupSelector()
	offchainLookupSelectorCopy[0] ^= 0xff
	require.NotEqual(t, offchainLookupSelectorCopy, OffchainLookupSelector())
}
