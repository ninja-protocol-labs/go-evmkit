// Package erc4361 implements Sign-In with Ethereum: building, parsing and checking SIWE messages, and verifying their signatures
// offline for EOAs or through ERC-1271 for contract accounts, while ERC-6492 counterfactual accounts are left to erc6492.
package erc4361

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip191"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
)

var _ IERC4361 = (*ERC4361)(nil)

// IERC4361 verifies signed SIWE messages against chain state and includes IERC1271, which ERC-4361 requires.
type IERC4361 interface {
	erc1271.IERC1271
	IERC4361Reader
}

// ERC4361 verifies SIWE messages over a Client connected to the message's chain.
type ERC4361 struct {
	*erc1271.ERC1271
	*ERC4361Reader
}

// New returns an ERC4361 verifying contract accounts via c.
func New(c rpc.Client) *ERC4361 {
	return &ERC4361{
		ERC1271:       erc1271.New(c),
		ERC4361Reader: NewERC4361Reader(c),
	}
}

// VerifyEOA parses and checks message, then accepts only a 65-byte low-s ECDSA signature recovering to the message address.
func VerifyEOA(message string, signature []byte, opts *CheckOptions) (*Message, error) {
	m, err := Parse(message)
	if err != nil {
		return nil, fmt.Errorf("erc4361: verifyEOA: %w", err)
	}
	if err := m.Check(opts); err != nil {
		return nil, fmt.Errorf("erc4361: verifyEOA: %w", err)
	}

	sig, err := types.NewSignatureFromBytes(signature)
	if err != nil {
		return nil, fmt.Errorf("erc4361: verifyEOA: %w: %w", ErrInvalidSignature, err)
	}
	ok, err := core.VerifyAddress(eip191.Hash([]byte(message)), sig, m.Address)
	if err != nil {
		return nil, fmt.Errorf("erc4361: verifyEOA: %w: %w", ErrInvalidSignature, err)
	}
	if !ok {
		return nil, fmt.Errorf("erc4361: verifyEOA: %w: not signed by %s", ErrInvalidSignature, m.Address)
	}
	return m, nil
}
