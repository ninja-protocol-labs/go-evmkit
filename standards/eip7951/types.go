package eip7951

import (
	"bytes"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-lib-cryptography/secp256r1"
)

// Input is the precompile's 160-byte argument, each field a big-endian 32-byte word.
type Input struct {
	Hash [32]byte
	R    [32]byte
	S    [32]byte
	X    [32]byte
	Y    [32]byte
}

// NewInput packs a secp256r1 signature over hash and the signer's public key, passing s as is since the precompile accepts high s.
func NewInput(hash [32]byte, signature *secp256r1.Signature, publicKey *secp256r1.PublicKey) (*Input, error) {
	if signature == nil {
		return nil, fmt.Errorf("eip7951: newInput: %w: signature is nil", ErrInvalidSignature)
	}
	if publicKey == nil {
		return nil, fmt.Errorf("eip7951: newInput: %w: public key is nil", ErrInvalidPublicKey)
	}

	point := publicKey.BytesUncompressed()
	return &Input{
		Hash: hash,
		R:    signature.R(),
		S:    signature.S(),
		X:    [32]byte(point[1:33]),
		Y:    [32]byte(point[33:65]),
	}, nil
}

// DecodeInput splits a 160-byte input, returning ErrInvalidInput for any other length, which the precompile answers with failure.
func DecodeInput(data []byte) (*Input, error) {
	if len(data) != InputLength {
		return nil, fmt.Errorf("eip7951: decodeInput: %w: %d bytes, need %d", ErrInvalidInput, len(data), InputLength)
	}

	return &Input{
		Hash: [32]byte(data[0:32]),
		R:    [32]byte(data[32:64]),
		S:    [32]byte(data[64:96]),
		X:    [32]byte(data[96:128]),
		Y:    [32]byte(data[128:160]),
	}, nil
}

// Encode returns Hash ‖ R ‖ S ‖ X ‖ Y.
func (in *Input) Encode() []byte {
	out := make([]byte, 0, InputLength)
	out = append(out, in.Hash[:]...)
	out = append(out, in.R[:]...)
	out = append(out, in.S[:]...)
	out = append(out, in.X[:]...)
	return append(out, in.Y[:]...)
}

// Validate applies the spec's input checks: 0 < r, s < n, qx, qy < p, and (qx, qy) on the curve and not infinity.
func (in *Input) Validate() error {
	if in == nil {
		return fmt.Errorf("%w: input is nil", ErrInvalidInput)
	}

	order := secp256r1.Order()
	if in.R == [32]byte{} || bytes.Compare(in.R[:], order[:]) >= 0 {
		return fmt.Errorf("%w: r 0x%x is not in (0, n)", ErrInvalidSignature, in.R)
	}
	if in.S == [32]byte{} || bytes.Compare(in.S[:], order[:]) >= 0 {
		return fmt.Errorf("%w: s 0x%x is not in (0, n)", ErrInvalidSignature, in.S)
	}
	if bytes.Compare(in.X[:], FieldModulus[:]) >= 0 || bytes.Compare(in.Y[:], FieldModulus[:]) >= 0 {
		return fmt.Errorf("%w: coordinate is not below p", ErrInvalidPublicKey)
	}
	if _, err := secp256r1.PublicKeyFromBytes(append(append([]byte{0x04}, in.X[:]...), in.Y[:]...)); err != nil {
		return fmt.Errorf("%w: (0x%x, 0x%x) is not a point on secp256r1: %w", ErrInvalidPublicKey, in.X, in.Y, err)
	}

	return nil
}

// VerifyOffchain answers as P256VERIFY would, without a node: false for any input Validate rejects.
func (in *Input) VerifyOffchain() bool {
	if in.Validate() != nil {
		return false
	}

	publicKey, err := secp256r1.PublicKeyFromBytes(append(append([]byte{0x04}, in.X[:]...), in.Y[:]...))
	if err != nil {
		return false
	}
	signature, err := secp256r1.SignatureFromBytes(append(append([]byte{}, in.R[:]...), in.S[:]...))
	if err != nil {
		return false
	}

	return secp256r1.Verify(publicKey, in.Hash[:], signature)
}

// VerifyRequest is P256VERIFY's input.
type VerifyRequest struct {
	Input *Input
}

func NewVerifyRequest(input *Input) *VerifyRequest {
	return &VerifyRequest{
		Input: input,
	}
}

func (r *VerifyRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Input == nil {
		return fmt.Errorf("%w: input is nil", bind.ErrInvalidRequest)
	}

	return nil
}
