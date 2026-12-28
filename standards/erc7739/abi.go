package erc7739

import (
	"errors"

	"github.com/ninja-protocol-labs/go-evmkit/core"
)

var supportHash = [32]byte{
	0x77, 0x39, 0x77, 0x39, 0x77, 0x39, 0x77, 0x39, 0x77, 0x39, 0x77, 0x39, 0x77, 0x39, 0x77, 0x39,
	0x77, 0x39, 0x77, 0x39, 0x77, 0x39, 0x77, 0x39, 0x77, 0x39, 0x77, 0x39, 0x77, 0x39, 0x77, 0x39,
}

// SupportHash returns the hash an ERC-7739 account answers with SupportMagic when isValidSignature gets it with an empty signature.
func SupportHash() [32]byte {
	return supportHash
}

var supportMagic = [4]byte{0x77, 0x39, 0x00, 0x01}

// SupportMagic returns the bytes4 an ERC-7739 account returns for SupportHash, which later spec revisions may increment.
func SupportMagic() [4]byte {
	return supportMagic
}

var personalSignTypehash = core.Keccak256([]byte("PersonalSign(bytes prefixed)")).Array()

// PersonalSignTypehash returns keccak256("PersonalSign(bytes prefixed)").
func PersonalSignTypehash() [32]byte {
	return personalSignTypehash
}

// ErrInvalidContentsDescription, etc. report malformed ERC-7739 inputs, for errors.Is.
var (
	ErrInvalidContentsDescription = errors.New("invalid contents description")
	ErrInvalidSignatureEncoding   = errors.New("invalid nested signature encoding")
	ErrInvalidAccountDomain       = errors.New("invalid account domain")
)
