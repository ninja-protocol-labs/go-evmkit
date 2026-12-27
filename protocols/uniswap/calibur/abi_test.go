package calibur

import (
	"encoding/json/v2"
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc7821"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectors(t *testing.T) {
	require.Equal(t, "0xc3c16ee4", executeSignedFn.Selector().String())
	require.Equal(t, "0x6a1ea88d", getSeqFn.Selector().String())
	require.Equal(t, "0x8dd7712f", executeUserOpFn.Selector().String())
	require.Equal(t, "0xf698da25", domainSeparatorFn.Selector().String())
	require.Equal(t, "0x82b42900", errUnauthorized.Selector().String())
	require.Equal(t, "0x8baa579f", errInvalidSignature.Selector().String())
	require.Equal(t, "0x0819bdcd", errSignatureExpired.Selector().String())
	require.Equal(t, "0x756688fe", errInvalidNonce.Selector().String())
	require.Equal(t, "0x7f181275", errUnsupportedExecutionMode.Selector().String())
	require.Equal(t, "0x4be6321b", errInvalidSignatureLength.Selector().String())
}

func TestWrapSignature(t *testing.T) {
	sig := append(make([]byte, 64), 0x1b)

	wrapped, err := WrapSignature(sig, nil)
	require.NoError(t, err)
	out, err := abi.Unpack(wrappedSignatureTypes, wrapped)
	require.NoError(t, err)
	require.Equal(t, sig, out[0])
	require.Empty(t, out[1])

	wrapped, err = WrapSignature(sig, []byte{0xaa})
	require.NoError(t, err)
	out, err = abi.Unpack(wrappedSignatureTypes, wrapped)
	require.NoError(t, err)
	require.Equal(t, []byte{0xaa}, out[1])

	_, err = WrapSignature(make([]byte, 63), nil)
	require.EqualError(t, err, "calibur: wrapSignature: signature must be at least 64 bytes, got 63")
}

func TestEncodeExecuteSigned(t *testing.T) {
	to := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	executor := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	call := NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{{To: to, Value: big.NewInt(3), Data: []byte{0x01}}, {}}, true), big.NewInt(9), [32]byte{0x05}, executor, big.NewInt(100))

	data, err := EncodeExecuteSigned(call, []byte{0xab})
	require.NoError(t, err)

	out, err := executeSignedFn.DecodeCall(data)
	require.NoError(t, err)
	signed := out[0].([]any)
	batched := signed[0].([]any)
	calls := batched[0].([]any)
	require.Len(t, calls, 2)
	first := calls[0].([]any)
	require.True(t, first[0].(*types.Address).Equal(to))
	require.Zero(t, first[1].(*big.Int).Cmp(big.NewInt(3)))
	require.Equal(t, []byte{0x01}, first[2])
	second := calls[1].([]any)
	require.True(t, second[0].(*types.Address).IsZero())
	require.Equal(t, true, batched[1])
	require.Zero(t, signed[1].(*big.Int).Cmp(big.NewInt(9)))
	require.Equal(t, append([]byte{0x05}, make([]byte, 31)...), signed[2])
	require.True(t, signed[3].(*types.Address).Equal(executor))
	require.Zero(t, signed[4].(*big.Int).Cmp(big.NewInt(100)))
	require.Equal(t, []byte{0xab}, out[1])
}

func TestEncodeExecuteSignedDefaultsExecutorAndDeadline(t *testing.T) {
	data, err := EncodeExecuteSigned(NewSignedBatchedCall(BatchedCall{}, big.NewInt(0), RootKeyHash, nil, nil), []byte{0x01})
	require.NoError(t, err)

	out, err := executeSignedFn.DecodeCall(data)
	require.NoError(t, err)
	signed := out[0].([]any)
	require.True(t, signed[3].(*types.Address).IsZero())
	require.Zero(t, signed[4].(*big.Int).Sign())
}

func TestEncodeExecuteSignedRejectsInvalidCall(t *testing.T) {
	_, err := EncodeExecuteSigned(nil, []byte{0x01})
	require.EqualError(t, err, "calibur: encodeExecuteSigned: invalid request: signed batched call is nil")
}

func TestGetSeqAndDomainSeparatorCodec(t *testing.T) {
	data, err := EncodeGetSeq(big.NewInt(7))
	require.NoError(t, err)
	require.Equal(t, "0x6a1ea88d0000000000000000000000000000000000000000000000000000000000000007", encoding.Hex.EncodePrefixed(data))

	seq, err := DecodeGetSeq(append(make([]byte, 31), 0x04))
	require.NoError(t, err)
	require.Equal(t, int64(4), seq.Int64())
	_, err = DecodeGetSeq([]byte{0x01})
	require.ErrorContains(t, err, "calibur: decodeGetSeq: ")

	data, err = EncodeDomainSeparator()
	require.NoError(t, err)
	require.Equal(t, "0xf698da25", encoding.Hex.EncodePrefixed(data))

	sep, err := DecodeDomainSeparator(append([]byte{0xd6}, make([]byte, 31)...))
	require.NoError(t, err)
	require.Equal(t, byte(0xd6), sep.Bytes()[0])
	_, err = DecodeDomainSeparator(nil)
	require.ErrorContains(t, err, "calibur: decodeDomainSeparator: ")
}

func TestMapRevertError(t *testing.T) {
	callFailed, err := abi.Pack(errCallFailed.Inputs(), []byte{0xe4, 0x50, 0xd3, 0x8c})
	require.NoError(t, err)

	for _, tc := range []struct {
		name   string
		data   string
		target error
	}{
		{"unauthorized", "0x82b42900", ErrUnauthorized},
		{"invalid signature", "0x8baa579f", ErrInvalidSignature},
		{"signature expired", "0x0819bdcd", ErrSignatureExpired},
		{"invalid nonce", "0x756688fe", ErrInvalidNonce},
		{"call failed", errCallFailed.Selector().String() + encoding.Hex.Encode(callFailed), ErrCallFailed},
		{"unsupported mode", "0x7f181275", ErrUnsupportedExecutionMode},
		{"only admin self call", errOnlyAdminCanSelfCall.Selector().String(), ErrOnlyAdminCanSelfCall},
		{"key does not exist", errKeyDoesNotExist.Selector().String(), ErrKeyDoesNotExist},
		{"invalid signature length", "0x4be6321b", ErrInvalidSignatureLength},
		{"unknown", "0xdeadbeef", ErrUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(tc.data)
			require.NoError(t, err)
			original := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: raw}

			mapped := MapRevertError(original)
			require.ErrorIs(t, mapped, tc.target)
			rpcErr, ok := errors.AsType[*rpc.ResponseError](mapped)
			require.True(t, ok)
			require.Same(t, original, rpcErr)
		})
	}
}

func TestMapRevertErrorPassesThrough(t *testing.T) {
	require.NoError(t, MapRevertError(nil))
	var typedNil *rpc.ResponseError
	require.NoError(t, MapRevertError(typedNil))

	transport := errors.New("rpc: send http request: connection refused")
	require.Same(t, transport, MapRevertError(transport))
	noData := &rpc.ResponseError{Code: 3, Message: "execution reverted"}
	require.Same(t, noData, MapRevertError(noData))
}

func TestCallFailedReason(t *testing.T) {
	inner := []byte{0xe4, 0x50, 0xd3, 0x8c, 0x01, 0x02}
	packed, err := abi.Pack(errCallFailed.Inputs(), inner)
	require.NoError(t, err)
	raw, err := json.Marshal(errCallFailed.Selector().String() + encoding.Hex.Encode(packed))
	require.NoError(t, err)

	reason, ok := CallFailedReason(MapRevertError(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: raw}))
	require.True(t, ok)
	require.Equal(t, inner, reason)

	other, err := json.Marshal("0x82b42900")
	require.NoError(t, err)
	_, ok = CallFailedReason(&rpc.ResponseError{Code: 3, Data: other})
	require.False(t, ok)
	_, ok = CallFailedReason(errors.New("boom"))
	require.False(t, ok)
	_, ok = CallFailedReason(nil)
	require.False(t, ok)
}

func TestEncodeExecuteUserOp(t *testing.T) {
	data, err := EncodeExecuteUserOp(NewBatchedCall([]erc7821.Call{
		*erc7821.NewCall(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), big.NewInt(1), []byte{0xab, 0xcd}),
		*erc7821.NewCall(types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"), nil, nil),
	}, true))
	require.NoError(t, err)
	require.Equal(t, "0x8dd7712f0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000e00000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000002abcd0000000000000000000000000000000000000000000000000000000000000000000000000000000000002222222222222222222222222222222222222222000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	_, err = EncodeExecuteUserOp(nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = EncodeExecuteUserOp(NewBatchedCall([]erc7821.Call{*erc7821.NewCall(nil, big.NewInt(-1), nil)}, false))
	require.ErrorContains(t, err, "calibur: encodeExecuteUserOp: ")
}
