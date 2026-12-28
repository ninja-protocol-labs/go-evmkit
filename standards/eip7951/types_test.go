package eip7951

import (
	"crypto/sha256"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-lib-cryptography/secp256r1"
)

func TestNewInputVerifiesAndEncodes(t *testing.T) {
	key, err := secp256r1.GeneratePrivateKey()
	require.NoError(t, err)
	hash := sha256.Sum256([]byte("evmkit p256"))
	sig, err := secp256r1.Sign(key, hash[:])
	require.NoError(t, err)

	in, err := NewInput(hash, sig, key.PublicKey())
	require.NoError(t, err)
	require.NoError(t, in.Validate())
	require.True(t, in.VerifyOffchain())

	point := key.PublicKey().BytesUncompressed()
	r, s := sig.R(), sig.S()
	encoded := in.Encode()
	require.Len(t, encoded, InputLength)
	require.Equal(t, hash[:], encoded[0:32])
	require.Equal(t, r[:], encoded[32:64])
	require.Equal(t, s[:], encoded[64:96])
	require.Equal(t, point[1:33], encoded[96:128])
	require.Equal(t, point[33:65], encoded[128:160])

	decoded, err := DecodeInput(encoded)
	require.NoError(t, err)
	require.Equal(t, in, decoded)
	encoded[0] ^= 0x01
	require.Equal(t, hash, decoded.Hash, "the decoded input does not alias its source")
}

func TestNewInputRejectsNil(t *testing.T) {
	key, err := secp256r1.GeneratePrivateKey()
	require.NoError(t, err)
	hash := sha256.Sum256([]byte("evmkit p256"))
	sig, err := secp256r1.Sign(key, hash[:])
	require.NoError(t, err)

	in, err := NewInput(hash, nil, key.PublicKey())
	require.ErrorIs(t, err, ErrInvalidSignature)
	require.Nil(t, in)
	in, err = NewInput(hash, sig, nil)
	require.ErrorIs(t, err, ErrInvalidPublicKey)
	require.Nil(t, in)
}

func TestVerifyOffchainRejectsEveryTamperedField(t *testing.T) {
	key, err := secp256r1.GeneratePrivateKey()
	require.NoError(t, err)
	hash := sha256.Sum256([]byte("tamper"))
	sig, err := secp256r1.Sign(key, hash[:])
	require.NoError(t, err)
	in, err := NewInput(hash, sig, key.PublicKey())
	require.NoError(t, err)

	other, err := secp256r1.GeneratePrivateKey()
	require.NoError(t, err)
	otherPoint := other.PublicKey().BytesUncompressed()

	hashFlipped := *in
	hashFlipped.Hash[31] ^= 0x01
	require.False(t, hashFlipped.VerifyOffchain())
	rFlipped := *in
	rFlipped.R[31] ^= 0x01
	require.False(t, rFlipped.VerifyOffchain())
	sFlipped := *in
	sFlipped.S[31] ^= 0x01
	require.False(t, sFlipped.VerifyOffchain())
	otherKey := *in
	otherKey.X, otherKey.Y = [32]byte(otherPoint[1:33]), [32]byte(otherPoint[33:65])
	require.NoError(t, otherKey.Validate())
	require.False(t, otherKey.VerifyOffchain())
	yFlipped := *in
	yFlipped.Y[31] ^= 0x01
	require.ErrorIs(t, yFlipped.Validate(), ErrInvalidPublicKey)
	require.False(t, yFlipped.VerifyOffchain())
	require.True(t, in.VerifyOffchain())
}

func TestVerifyOffchainAcceptsHighS(t *testing.T) {
	key, err := secp256r1.GeneratePrivateKey()
	require.NoError(t, err)
	hash := sha256.Sum256([]byte("malleable"))
	sig, err := secp256r1.Sign(key, hash[:])
	require.NoError(t, err)
	in, err := NewInput(hash, sig, key.PublicKey())
	require.NoError(t, err)

	order := secp256r1.Order()
	flipped := *in
	new(big.Int).Sub(new(big.Int).SetBytes(order[:]), new(big.Int).SetBytes(in.S[:])).FillBytes(flipped.S[:])
	require.NotEqual(t, in.S, flipped.S)
	require.NoError(t, flipped.Validate())
	require.True(t, in.VerifyOffchain())
	require.True(t, flipped.VerifyOffchain(), "FIPS 186-5 and EIP-7951 accept both s and n-s")
}

func TestVerifyOffchainReducesHashesAboveTheOrder(t *testing.T) {
	key, err := secp256r1.GeneratePrivateKey()
	require.NoError(t, err)
	var hash [32]byte
	for i := range hash {
		hash[i] = 0xff
	}
	sig, err := secp256r1.Sign(key, hash[:])
	require.NoError(t, err)
	in, err := NewInput(hash, sig, key.PublicKey())
	require.NoError(t, err)
	require.True(t, in.VerifyOffchain(), "h is not range checked, only used mod n")
}

func TestValidateRejectsOutOfRangeInputs(t *testing.T) {
	key, err := secp256r1.GeneratePrivateKey()
	require.NoError(t, err)
	hash := sha256.Sum256([]byte("ranges"))
	sig, err := secp256r1.Sign(key, hash[:])
	require.NoError(t, err)
	in, err := NewInput(hash, sig, key.PublicKey())
	require.NoError(t, err)
	order := secp256r1.Order()

	zeroR := *in
	zeroR.R = [32]byte{}
	require.ErrorIs(t, zeroR.Validate(), ErrInvalidSignature)
	require.False(t, zeroR.VerifyOffchain())
	orderR := *in
	orderR.R = order
	require.ErrorIs(t, orderR.Validate(), ErrInvalidSignature)
	require.False(t, orderR.VerifyOffchain())
	zeroS := *in
	zeroS.S = [32]byte{}
	require.ErrorIs(t, zeroS.Validate(), ErrInvalidSignature)
	require.False(t, zeroS.VerifyOffchain())
	orderS := *in
	orderS.S = order
	require.ErrorIs(t, orderS.Validate(), ErrInvalidSignature)
	require.False(t, orderS.VerifyOffchain())
	maxS := *in
	new(big.Int).Sub(new(big.Int).SetBytes(order[:]), big.NewInt(1)).FillBytes(maxS.S[:])
	require.NoError(t, maxS.Validate(), "n-1 is in range")

	modulusX := *in
	modulusX.X = FieldModulus()
	require.ErrorIs(t, modulusX.Validate(), ErrInvalidPublicKey)
	require.False(t, modulusX.VerifyOffchain())
	modulusY := *in
	modulusY.Y = FieldModulus()
	require.ErrorIs(t, modulusY.Validate(), ErrInvalidPublicKey)
	require.False(t, modulusY.VerifyOffchain())
	offCurve := *in
	offCurve.X, offCurve.Y = [32]byte{31: 0x01}, [32]byte{31: 0x01}
	require.ErrorIs(t, offCurve.Validate(), ErrInvalidPublicKey)
	require.False(t, offCurve.VerifyOffchain())
	infinity := *in
	infinity.X, infinity.Y = [32]byte{}, [32]byte{}
	require.ErrorIs(t, infinity.Validate(), ErrInvalidPublicKey)
	require.False(t, infinity.VerifyOffchain())

	require.ErrorIs(t, (*Input)(nil).Validate(), ErrInvalidInput)
}

func TestDecodeInputRejectsOtherLengths(t *testing.T) {
	for _, n := range []int{0, 1, 159, 161, 192} {
		in, err := DecodeInput(make([]byte, n))
		require.ErrorIs(t, err, ErrInvalidInput, "%d bytes", n)
		require.ErrorContains(t, err, "eip7951: decodeInput: ")
		require.Nil(t, in)
	}
}

func TestVerifyRequestValidate(t *testing.T) {
	err := (*VerifyRequest)(nil).Validate()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "invalid request: request is nil")
	err = NewVerifyRequest(nil).Validate()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "invalid request: input is nil")
	require.NoError(t, NewVerifyRequest(&Input{}).Validate())
	require.Equal(t, &VerifyRequest{Input: &Input{Hash: [32]byte{0x01}}}, NewVerifyRequest(&Input{Hash: [32]byte{0x01}}))
}
