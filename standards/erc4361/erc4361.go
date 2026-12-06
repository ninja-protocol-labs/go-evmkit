// Package erc4361 implements Sign-In with Ethereum: building, parsing and checking SIWE messages, and verifying their signatures
// offline for EOAs or through ERC-1271 for contract accounts, as the spec requires; ERC-6492 counterfactual accounts are erc6492's.
package erc4361

import (
	"context"
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip191"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
	"github.com/ninja-protocol-labs/go-lib-cryptography/secp256k1"
)

// IERC4361 verifies signed SIWE messages against chain state; it includes IERC1271, which ERC-4361 requires.
type IERC4361 interface {
	erc1271.IERC1271

	Verify(ctx context.Context, opts *bind.CallOptions, req *VerifyRequest) (*Message, error)
}

var _ IERC4361 = (*ERC4361)(nil)

// ERC4361 verifies SIWE messages over a Client connected to the message's chain.
type ERC4361 struct {
	*erc1271.ERC1271

	c rpc.Client
}

// New returns an ERC4361 verifying contract accounts via cli.
func New(cli rpc.Client) *ERC4361 {
	return &ERC4361{
		ERC1271: erc1271.New(cli),
		c:       cli,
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

// Verify parses and checks req.Message, accepts a low-s EOA signature offline, rejects a high-s one by the same key, and otherwise asks
// the account's ERC-1271 isValidSignature on the message chain, where a revert or no code also means ErrInvalidSignature; opts apply to that call.
func (e *ERC4361) Verify(ctx context.Context, opts *bind.CallOptions, req *VerifyRequest) (*Message, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4361: verify: %w", err)
	}

	m, err := Parse(req.Message)
	if err != nil {
		return nil, fmt.Errorf("erc4361: verify: %w", err)
	}
	if err := m.Check(req.Check); err != nil {
		return nil, fmt.Errorf("erc4361: verify: %w", err)
	}

	digest := eip191.Hash([]byte(req.Message))
	if sig, err := types.NewSignatureFromBytes(req.Signature); err == nil {
		if sig.IsLowS() {
			if ok, err := core.VerifyAddress(digest, sig, m.Address); err == nil && ok {
				return m, nil
			}
		} else if raw, err := secp256k1.SignatureFromBytes(req.Signature[:secp256k1.SignatureCompactLen]); err == nil {
			low, _ := raw.Normalize()
			lowBytes := low.Bytes()
			if lowSig, err := types.NewSignatureFromBytes(append(lowBytes[:], sig.Bytes()[secp256k1.SignatureCompactLen]^1)); err == nil {
				if ok, err := core.VerifyAddress(digest, lowSig, m.Address); err == nil && ok {
					return nil, fmt.Errorf("erc4361: verify: %w: high-s signature by %s (EIP-2)", ErrInvalidSignature, m.Address)
				}
			}
		}
	}

	var chainIDHex string
	if err := e.c.Call(ctx, rpc.ETHChainID("chainId", &chainIDHex)); err != nil {
		return nil, fmt.Errorf("erc4361: verify: %w", err)
	}
	chainID, err := encoding.Hex.DecodeUint64(chainIDHex)
	if err != nil {
		return nil, fmt.Errorf("erc4361: verify: chain id %q: %w", chainIDHex, err)
	}
	if chainID != m.ChainID {
		return nil, fmt.Errorf("erc4361: verify: %w: message chain %d, client chain %d", ErrChainIDMismatch, m.ChainID, chainID)
	}

	valid, err := e.IsValidSignature(ctx, opts, erc1271.NewIsValidSignatureRequest(m.Address, [32]byte(digest.Bytes()), req.Signature))
	if errors.Is(err, erc1271.ErrNotImplementedERC1271) {
		return nil, fmt.Errorf("erc4361: verify: %w: %w", ErrInvalidSignature, err)
	}
	if err != nil {
		return nil, fmt.Errorf("erc4361: verify: %w", err)
	}
	if !valid {
		return nil, fmt.Errorf("erc4361: verify: %w: %s rejected it", ErrInvalidSignature, m.Address)
	}
	return m, nil
}
