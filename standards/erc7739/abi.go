package erc7739

import (
	"errors"

	"github.com/ninja-protocol-labs/go-evmkit/core"
)

// SupportHash is the hash an ERC-7739 account answers with SupportMagic when isValidSignature gets it with an empty signature.
var SupportHash = [32]byte{
	0x77, 0x39, 0x77, 0x39, 0x77, 0x39, 0x77, 0x39, 0x77, 0x39, 0x77, 0x39, 0x77, 0x39, 0x77, 0x39,
	0x77, 0x39, 0x77, 0x39, 0x77, 0x39, 0x77, 0x39, 0x77, 0x39, 0x77, 0x39, 0x77, 0x39, 0x77, 0x39,
}

// SupportMagic is the bytes4 an ERC-7739 account returns for SupportHash; the spec lets later revisions increment it.
var SupportMagic = [4]byte{0x77, 0x39, 0x00, 0x01}

// PersonalSignTypehash is keccak256("PersonalSign(bytes prefixed)").
var PersonalSignTypehash = [32]byte(core.Keccak256([]byte("PersonalSign(bytes prefixed)")).Bytes())

// ErrInvalidContentsDescription, etc. report malformed ERC-7739 inputs, for errors.Is.
var (
	ErrInvalidContentsDescription = errors.New("invalid contents description")
	ErrInvalidSignatureEncoding   = errors.New("invalid nested signature encoding")
	ErrInvalidAccountDomain       = errors.New("invalid account domain")
)
