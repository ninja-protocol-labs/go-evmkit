package eip7951

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

var p256VerifyAddress = types.MustNewAddressFromHex("0x0000000000000000000000000000000000000100")

// Address returns the P256VERIFY precompile, shared with RIP-7212.
func Address() *types.Address {
	return p256VerifyAddress.Copy()
}

// Gas is EIP-7951's flat cost, charged on failure too, while RIP-7212 chains charged RIP7212Gas.
const (
	Gas        = 6900
	RIP7212Gas = 3450
)

// InputLength is the only input length the precompile accepts: hash ‖ r ‖ s ‖ qx ‖ qy.
const InputLength = 160

var fieldModulus = [32]byte{
	0xff, 0xff, 0xff, 0xff, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
}

// FieldModulus returns secp256r1's p, which qx and qy must be below.
func FieldModulus() [32]byte {
	return fieldModulus
}

// successOutput is the 32-byte word the precompile returns for a valid signature.
var successOutput = [32]byte{31: 0x01}

// supportInput is Wycheproof secp256r1 SHA-256 P1363 case #1 from the EIP's test vectors, valid on any P256VERIFY.
const supportInput = "0xbb5a52f42f9c9261ed4361f59422a1e30036e7c32b270c8807a419feca605023" +
	"2ba3a8be6b94d5ec80a6d9d1190a436effe50d85a1eee859b8cc6af9bd5c2e18" +
	"4cd60b855d442f5b3c7b11eb6c4e0ae7525fe710fab9aa7c77a67f79e6fadd76" +
	"2927b10512bae3eddcfe467828128bad2903269919f7086069c8c4df6c732838" +
	"c7787964eaac00e5921fb1498a60f4606766b3d9685001558d1a974e7341513e"

// ErrInvalidInput, etc. report what the precompile would reject or an output it cannot return, for errors.Is.
var (
	ErrInvalidInput     = errors.New("invalid P256VERIFY input")
	ErrInvalidSignature = errors.New("invalid secp256r1 signature")
	ErrInvalidPublicKey = errors.New("invalid secp256r1 public key")
	ErrUnexpectedOutput = errors.New("unexpected P256VERIFY output")
)

// DecodeVerify reads the precompile's output: the word 1 is valid, empty is invalid, anything else is ErrUnexpectedOutput.
func DecodeVerify(data []byte) (bool, error) {
	if len(data) == 0 {
		return false, nil
	}
	if len(data) == 32 && [32]byte(data) == successOutput {
		return true, nil
	}
	return false, fmt.Errorf("eip7951: decodeVerify: %w: %d bytes 0x%x", ErrUnexpectedOutput, len(data), data)
}
