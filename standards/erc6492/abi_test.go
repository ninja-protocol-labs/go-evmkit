package erc6492

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectors(t *testing.T) {
	require.Equal(t, "0x6f2a9599", errERC1271Revert.Selector().String())
	require.Equal(t, "0x9d0d6e2d", errERC6492DeployFailed.Selector().String())
}

func TestEncodeValidateSigOffchainMatchesCast(t *testing.T) {
	signer := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	hash := [32]byte{0xaa}

	got, err := EncodeValidateSigOffchain(signer, hash, magicBytes[:])
	require.NoError(t, err)

	code, err := encoding.Hex.Decode(ValidateSigOffchainByteCode)
	require.NoError(t, err)
	require.Equal(t, code, got[:len(code)])
	require.Equal(t, "0x"+
		"0000000000000000000000001111111111111111111111111111111111111111"+
		"aa00000000000000000000000000000000000000000000000000000000000000"+
		"0000000000000000000000000000000000000000000000000000000000000060"+
		"0000000000000000000000000000000000000000000000000000000000000020"+
		"6492649264926492649264926492649264926492649264926492649264926492", encoding.Hex.EncodePrefixed(got[len(code):]))

	_, err = EncodeValidateSigOffchain(nil, hash, magicBytes[:])
	require.EqualError(t, err, "erc6492: encodeValidateSigOffchain: signer is nil or the zero address")
	_, err = EncodeValidateSigOffchain(types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000"), hash, magicBytes[:])
	require.EqualError(t, err, "erc6492: encodeValidateSigOffchain: signer is nil or the zero address")
}

func TestValidateSigOffchainByteCode(t *testing.T) {
	code, err := encoding.Hex.Decode(ValidateSigOffchainByteCode)
	require.NoError(t, err)
	require.Len(t, code, 3429)
	require.Equal(t, "0x9994df10d22da5d8a77b864fa9acd4b1aa1137780fe3bd83f18fcc30c0162f96", core.Keccak256(code).String())
}

func TestDecodeValidateSigOffchain(t *testing.T) {
	valid, err := DecodeValidateSigOffchain([]byte{0x01})
	require.NoError(t, err)
	require.True(t, valid)

	valid, err = DecodeValidateSigOffchain([]byte{0x00})
	require.NoError(t, err)
	require.False(t, valid)

	for _, data := range [][]byte{nil, {0x02}, {0x00, 0x01}, make([]byte, 32)} {
		valid, err = DecodeValidateSigOffchain(data)
		require.ErrorIs(t, err, ErrInvalidResult)
		require.False(t, valid)
	}
}

func TestMapRevertError(t *testing.T) {
	for _, tc := range []struct {
		name   string
		revert string
		want   error
	}{
		{"deploy failed", "0x9d0d6e2d" + "0000000000000000000000000000000000000000000000000000000000000020" + "0000000000000000000000000000000000000000000000000000000000000000", ErrDeployFailed},
		{"erc1271 revert", "0x6f2a9599" + "0000000000000000000000000000000000000000000000000000000000000020" + "0000000000000000000000000000000000000000000000000000000000000000", ErrERC1271Revert},
		{"error string", "0x08c379a0" + "0000000000000000000000000000000000000000000000000000000000000020" + "0000000000000000000000000000000000000000000000000000000000000000", erc1271.ErrNotImplementedERC1271},
		{"empty", "0x", erc1271.ErrNotImplementedERC1271},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + tc.revert + `"`)}
			mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", rpcErr))
			require.ErrorIs(t, mapped, tc.want)
			require.ErrorIs(t, mapped, rpcErr)
		})
	}

	transport := errors.New("dial tcp: connection refused")
	require.Equal(t, transport, MapRevertError(transport))
	require.NoError(t, MapRevertError(nil))
}

func TestMagicBytes(t *testing.T) {
	require.Equal(t, "0x6492649264926492649264926492649264926492649264926492649264926492", encoding.Hex.EncodePrefixed(magicBytes[:]))
}

func TestEncodeWrappedSignatureMatchesCast(t *testing.T) {
	factory := types.MustNewAddressFromHex("0x4e59b44847b379578588920cA78FbF26c0B4956C")

	got, err := EncodeWrappedSignature(NewWrappedSignature(factory, []byte{0x01, 0x02}, []byte{0xaa, 0xbb, 0xcc}))
	require.NoError(t, err)
	require.Equal(t, "0x"+
		"0000000000000000000000004e59b44847b379578588920ca78fbf26c0b4956c"+
		"0000000000000000000000000000000000000000000000000000000000000060"+
		"00000000000000000000000000000000000000000000000000000000000000a0"+
		"0000000000000000000000000000000000000000000000000000000000000002"+
		"0102000000000000000000000000000000000000000000000000000000000000"+
		"0000000000000000000000000000000000000000000000000000000000000003"+
		"aabbcc0000000000000000000000000000000000000000000000000000000000"+
		"6492649264926492649264926492649264926492649264926492649264926492", encoding.Hex.EncodePrefixed(got))
	require.True(t, IsWrappedSignature(got))
}

func TestEncodeWrappedSignatureNilSlicesAreEmpty(t *testing.T) {
	factory := types.MustNewAddressFromHex("0x4e59b44847b379578588920cA78FbF26c0B4956C")

	fromNil, err := EncodeWrappedSignature(NewWrappedSignature(factory, nil, nil))
	require.NoError(t, err)
	fromEmpty, err := EncodeWrappedSignature(NewWrappedSignature(factory, []byte{}, []byte{}))
	require.NoError(t, err)
	require.Equal(t, fromEmpty, fromNil)

	decoded, err := DecodeWrappedSignature(fromNil)
	require.NoError(t, err)
	require.Empty(t, decoded.FactoryCalldata)
	require.Empty(t, decoded.Signature)
}

func TestEncodeWrappedSignatureRejectsInvalid(t *testing.T) {
	_, err := EncodeWrappedSignature(nil)
	require.ErrorContains(t, err, "erc6492: encodeWrappedSignature: invalid request: wrapped signature is nil")

	_, err = EncodeWrappedSignature(NewWrappedSignature(nil, []byte{0x01}, []byte{0x02}))
	require.ErrorContains(t, err, "erc6492: encodeWrappedSignature: invalid request: factory is nil")
}

func TestDecodeWrappedSignatureRoundTrip(t *testing.T) {
	factory := types.MustNewAddressFromHex("0x4e59b44847b379578588920cA78FbF26c0B4956C")
	calldata := append(make([]byte, 32), 0x60, 0x80)
	inner := append(make([]byte, 64), 0x1b)

	wrapped, err := EncodeWrappedSignature(NewWrappedSignature(factory, calldata, inner))
	require.NoError(t, err)

	got, err := DecodeWrappedSignature(wrapped)
	require.NoError(t, err)
	require.True(t, got.Factory.Equal(factory))
	require.Equal(t, calldata, got.FactoryCalldata)
	require.Equal(t, inner, got.Signature)
}

func TestDecodeWrappedSignatureRejectsUnwrappedAndMalformed(t *testing.T) {
	_, err := DecodeWrappedSignature(append(make([]byte, 64), 0x1b))
	require.ErrorIs(t, err, ErrNotWrapped)

	_, err = DecodeWrappedSignature(nil)
	require.ErrorIs(t, err, ErrNotWrapped)

	_, err = DecodeWrappedSignature(magicBytes[:])
	require.Error(t, err)
	require.NotErrorIs(t, err, ErrNotWrapped)

	_, err = DecodeWrappedSignature(append([]byte{0x01, 0x02, 0x03}, magicBytes[:]...))
	require.Error(t, err)
	require.NotErrorIs(t, err, ErrNotWrapped)
}

func TestIsWrappedSignature(t *testing.T) {
	require.False(t, IsWrappedSignature(nil))
	require.False(t, IsWrappedSignature(magicBytes[1:]))
	require.True(t, IsWrappedSignature(magicBytes[:]))
	require.True(t, IsWrappedSignature(append([]byte{0xff}, magicBytes[:]...)))
	require.False(t, IsWrappedSignature(append(append([]byte{}, magicBytes[:]...), 0x00)))

	ecdsa := append(make([]byte, 64), 0x1c)
	require.False(t, IsWrappedSignature(ecdsa))
}

func TestSingletonSelectors(t *testing.T) {
	require.Equal(t, "0x98ef1ed8", isValidSigFn.Selector().String())
	require.Equal(t, "0x8f068430", isValidSigWithSideEffectsFn.Selector().String())
	require.Equal(t, "0x76be4cea", isValidSigImplFn.Selector().String())
}

func TestEncodeSingletonCallsMatchCast(t *testing.T) {
	signer := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	hash := [32]byte{0xaa}
	args := "0000000000000000000000001111111111111111111111111111111111111111" +
		"aa00000000000000000000000000000000000000000000000000000000000000" +
		"0000000000000000000000000000000000000000000000000000000000000060" +
		"0000000000000000000000000000000000000000000000000000000000000020" +
		"6492649264926492649264926492649264926492649264926492649264926492"

	got, err := EncodeIsValidSig(signer, hash, magicBytes[:])
	require.NoError(t, err)
	require.Equal(t, "0x98ef1ed8"+args, encoding.Hex.EncodePrefixed(got))

	got, err = EncodeIsValidSigWithSideEffects(signer, hash, magicBytes[:])
	require.NoError(t, err)
	require.Equal(t, "0x8f068430"+args, encoding.Hex.EncodePrefixed(got))

	got, err = EncodeIsValidSigImpl(signer, hash, magicBytes[:], true, false)
	require.NoError(t, err)
	require.Equal(t, "0x76be4cea"+
		"0000000000000000000000001111111111111111111111111111111111111111"+
		"aa00000000000000000000000000000000000000000000000000000000000000"+
		"00000000000000000000000000000000000000000000000000000000000000a0"+
		"0000000000000000000000000000000000000000000000000000000000000001"+
		"0000000000000000000000000000000000000000000000000000000000000000"+
		"0000000000000000000000000000000000000000000000000000000000000020"+
		"6492649264926492649264926492649264926492649264926492649264926492", encoding.Hex.EncodePrefixed(got))

	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	_, err = EncodeIsValidSig(nil, hash, magicBytes[:])
	require.EqualError(t, err, "erc6492: encodeIsValidSig: signer is nil or the zero address")
	_, err = EncodeIsValidSig(zero, hash, magicBytes[:])
	require.EqualError(t, err, "erc6492: encodeIsValidSig: signer is nil or the zero address")
	_, err = EncodeIsValidSigWithSideEffects(zero, hash, magicBytes[:])
	require.EqualError(t, err, "erc6492: encodeIsValidSigWithSideEffects: signer is nil or the zero address")
	_, err = EncodeIsValidSigImpl(zero, hash, magicBytes[:], false, false)
	require.EqualError(t, err, "erc6492: encodeIsValidSigImpl: signer is nil or the zero address")
}

func TestDecodeSingletonResults(t *testing.T) {
	trueWord, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	falseWord := make([]byte, 32)

	for _, decode := range []func([]byte) (bool, error){DecodeIsValidSig, DecodeIsValidSigWithSideEffects, DecodeIsValidSigImpl} {
		got, err := decode(trueWord)
		require.NoError(t, err)
		require.True(t, got)

		got, err = decode(falseWord)
		require.NoError(t, err)
		require.False(t, got)

		_, err = decode([]byte{0x01})
		require.Error(t, err)
	}
}

func TestDecodeRevertedResult(t *testing.T) {
	for _, tc := range []struct {
		data  string
		valid bool
		ok    bool
	}{
		{"0x01", true, true},
		{"0x00", false, true},
		{"0x02", false, false},
		{"0x0001", false, false},
		{"0x", false, false},
		{"0x9d0d6e2d", false, false},
	} {
		t.Run(tc.data, func(t *testing.T) {
			err := fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + tc.data + `"`)})
			valid, ok := DecodeRevertedResult(err)
			require.Equal(t, tc.valid, valid)
			require.Equal(t, tc.ok, ok)
		})
	}

	valid, ok := DecodeRevertedResult(errors.New("dial tcp: connection refused"))
	require.False(t, valid)
	require.False(t, ok)
	valid, ok = DecodeRevertedResult(&rpc.ResponseError{Code: 3, Message: "execution reverted"})
	require.False(t, valid)
	require.False(t, ok)
	valid, ok = DecodeRevertedResult(&rpc.ResponseError{Code: -32000, Message: "internal error", Data: jsontext.Value(`"0x01"`)})
	require.False(t, valid)
	require.False(t, ok)
	valid, ok = DecodeRevertedResult(&rpc.ResponseError{Code: -32603, Message: "request timed out", Data: jsontext.Value(`"0x00"`)})
	require.False(t, valid)
	require.False(t, ok)
	valid, ok = DecodeRevertedResult(&rpc.ResponseError{Code: -32000, Message: "execution reverted", Data: jsontext.Value(`"0x01"`)})
	require.True(t, valid)
	require.True(t, ok)
	valid, ok = DecodeRevertedResult(&rpc.ResponseError{Code: -32000, Message: "Execution reverted", Data: jsontext.Value(`"0x01"`)})
	require.True(t, valid)
	require.True(t, ok)
	valid, ok = DecodeRevertedResult(&rpc.ResponseError{Code: -32015, Message: "VM execution error.", Data: jsontext.Value(`"Reverted 0x01"`)})
	require.False(t, valid)
	require.False(t, ok)
}

func TestConstantsReturnCopies(t *testing.T) {
	magicBytesCopy := MagicBytes()
	magicBytesCopy[0] ^= 0xff
	require.NotEqual(t, magicBytesCopy, MagicBytes())
}
