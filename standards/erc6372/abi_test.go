package erc6372

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectors(t *testing.T) {
	require.Equal(t, "0x91ddadf4", clockFn.Selector().String())
	require.Equal(t, "0x4bf5d7e9", clockModeFn.Selector().String())
	require.Equal(t, "0x91ddadf4", encoding.Hex.EncodePrefixed(EncodeClock()))
	require.Equal(t, "0x4bf5d7e9", encoding.Hex.EncodePrefixed(EncodeClockMode()))
	require.Equal(t, "0x6ff07140", errInconsistentClock.Selector().String())
}

func TestDecodeClock(t *testing.T) {
	word, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000002a")
	require.NoError(t, err)
	got, err := DecodeClock(word)
	require.NoError(t, err)
	require.Equal(t, uint64(42), got)

	maxWord, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000ffffffffffff")
	require.NoError(t, err)
	got, err = DecodeClock(maxWord)
	require.NoError(t, err)
	require.Equal(t, uint64(1<<48-1), got)

	overflow, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000001000000000000")
	require.NoError(t, err)
	got, err = DecodeClock(overflow)
	require.ErrorContains(t, err, "erc6372: decodeClock: ")
	require.Zero(t, got)

	got, err = DecodeClock([]byte{0x01})
	require.ErrorContains(t, err, "erc6372: decodeClock: ")
	require.Zero(t, got)
}

func TestDecodeClockMode(t *testing.T) {
	blockNumber, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000001d6d6f64653d626c6f636b6e756d6265722666726f6d3d64656661756c74000000")
	require.NoError(t, err)
	got, err := DecodeClockMode(blockNumber)
	require.NoError(t, err)
	require.Equal(t, "mode=blocknumber&from=default", got)

	timestamp, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000e6d6f64653d74696d657374616d70000000000000000000000000000000000000")
	require.NoError(t, err)
	got, err = DecodeClockMode(timestamp)
	require.NoError(t, err)
	require.Equal(t, "mode=timestamp", got)

	got, err = DecodeClockMode(make([]byte, 32))
	require.NoError(t, err)
	require.Empty(t, got)

	truncated, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000020")
	require.NoError(t, err)
	got, err = DecodeClockMode(truncated)
	require.ErrorContains(t, err, "erc6372: decodeClockMode: ")
	require.Empty(t, got)

	got, err = DecodeClockMode([]byte{0x01})
	require.ErrorContains(t, err, "erc6372: decodeClockMode: ")
	require.Empty(t, got)
}

func TestMapRevertError(t *testing.T) {
	for _, tc := range []struct {
		name   string
		revert string
		want   error
	}{
		{"inconsistent clock", "0x6ff07140", ErrInconsistentClock},
		{"inconsistent clock with trailing data", "0x6ff07140000000000000000000000000000000000000000000000000000000000000002a", ErrInconsistentClock},
		{"unknown", "0xdeadbeef", ErrUnknown},
		{"error string", "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000046e6f706500000000000000000000000000000000000000000000000000000000", ErrUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + tc.revert + `"`)}
			mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", rpcErr))
			require.ErrorIs(t, mapped, tc.want)
			require.ErrorIs(t, mapped, rpcErr)
		})
	}

	for _, data := range []string{``, `"0x"`, `"0x6ff071"`, `"0xzz"`, `42`, `{"data":"0x6ff07140"}`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		require.Equal(t, error(rpcErr), MapRevertError(rpcErr), data)
	}
	transport := errors.New("dial tcp: connection refused")
	require.Equal(t, transport, MapRevertError(transport))
	require.NoError(t, MapRevertError(nil))
}
