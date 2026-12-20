package erc5192

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorAndInterfaceID(t *testing.T) {
	require.Equal(t, "0xb45a3c0e", lockedFn.Selector().String())
	require.Equal(t, InterfaceID, erc165.NewInterfaceID(lockedFn.Selector()), "the interface's only function makes its id")
}

func TestEventSignaturesAndTopics(t *testing.T) {
	require.Equal(t, "Locked(uint256)", lockedEvent.Signature())
	require.Equal(t, "Unlocked(uint256)", unlockedEvent.Signature())
	lockedTopic, ok := lockedEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0x032bc66be43dbccb7487781d168eb7bda224628a3b2c3388bdf69b532a3a1611", encoding.Hex.EncodePrefixed(lockedTopic[:]))
	unlockedTopic, ok := unlockedEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0xf27b6ce5b2f5e68ddb2fd95a8a909d4ecf1daaac270935fff052feacb24f1842", encoding.Hex.EncodePrefixed(unlockedTopic[:]))
	require.Equal(t, 1, lockedEvent.TopicCount(), "tokenId is not indexed")
	require.Equal(t, 1, unlockedEvent.TopicCount())
}

func TestEncodeLockedMatchesCast(t *testing.T) {
	data, err := EncodeLocked(big.NewInt(1))
	require.NoError(t, err)
	require.Equal(t, "0xb45a3c0e0000000000000000000000000000000000000000000000000000000000000001", encoding.Hex.EncodePrefixed(data))

	_, err = EncodeLocked(big.NewInt(-1))
	require.ErrorContains(t, err, "erc5192: encodeLocked: ")
	_, err = EncodeLocked(new(big.Int).Lsh(big.NewInt(1), 256))
	require.ErrorContains(t, err, "erc5192: encodeLocked: ")
}

func TestDecodeLocked(t *testing.T) {
	trueWord, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	got, err := DecodeLocked(trueWord)
	require.NoError(t, err)
	require.True(t, got)

	got, err = DecodeLocked(make([]byte, 32))
	require.NoError(t, err)
	require.False(t, got)

	dirty, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000002")
	require.NoError(t, err)
	got, err = DecodeLocked(dirty)
	require.ErrorContains(t, err, "erc5192: decodeLocked: ")
	require.False(t, got)

	got, err = DecodeLocked(nil)
	require.ErrorContains(t, err, "erc5192: decodeLocked: ")
	require.False(t, got)
}

func TestMapRevertError(t *testing.T) {
	for _, tc := range []struct {
		name   string
		revert string
		want   error
	}{
		{"nonexistent token", "0x7e2732890000000000000000000000000000000000000000000000000000000000000063", erc721.ErrNonexistentToken},
		{"insufficient approval", "0x177e802f000000000000000000000000000000000000000000000000000000000000beef0000000000000000000000000000000000000000000000000000000000000001", erc721.ErrInsufficientApproval},
		{"implementation lock error", "0x1d8fc1360000000000000000000000000000000000000000000000000000000000000001", ErrUnknown},
		{"error string", "0x08c379a0", ErrUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + tc.revert + `"`)}
			mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", rpcErr))
			require.ErrorIs(t, mapped, tc.want)
			require.ErrorIs(t, mapped, rpcErr)
		})
	}

	unknown := MapRevertError(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x1d8fc136"`)})
	require.NotErrorIs(t, unknown, erc721.ErrUnknown, "an unmapped revert surfaces as erc5192.ErrUnknown only")

	for _, data := range []string{``, `"0x"`, `"0x7e2732"`, `"0xzz"`, `42`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		require.Equal(t, error(rpcErr), MapRevertError(rpcErr), data)
	}
	transport := errors.New("dial tcp: connection refused")
	require.Equal(t, transport, MapRevertError(transport))
	require.NoError(t, MapRevertError(nil))
}
