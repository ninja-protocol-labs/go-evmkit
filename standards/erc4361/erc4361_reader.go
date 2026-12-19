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

var _ IERC4361Reader = (*ERC4361Reader)(nil)

// IERC4361Reader is the read surface of IERC4361.
type IERC4361Reader interface {
	Verify(ctx context.Context, opts *bind.CallOptions, req *VerifyRequest) (*Message, error)
}

// ERC4361Reader implements IERC4361Reader over a Client.
type ERC4361Reader struct {
	c       rpc.Client
	erc1271 *erc1271.ERC1271
}

// NewERC4361Reader returns an ERC4361Reader calling contracts via c.
func NewERC4361Reader(c rpc.Client) *ERC4361Reader {
	return &ERC4361Reader{
		c:       c,
		erc1271: erc1271.New(c),
	}
}

// Verify parses and checks req.Message, accepts a low-s EOA signature offline and rejects a high-s one by the same key.
// Otherwise it calls the account's ERC-1271 isValidSignature on the message chain with opts, where a revert or no code also means ErrInvalidSignature.
func (r *ERC4361Reader) Verify(ctx context.Context, opts *bind.CallOptions, req *VerifyRequest) (*Message, error) {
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
	if err := r.c.Call(ctx, rpc.ETHChainID("chainId", &chainIDHex)); err != nil {
		return nil, fmt.Errorf("erc4361: verify: %w", err)
	}
	chainID, err := encoding.Hex.DecodeUint64(chainIDHex)
	if err != nil {
		return nil, fmt.Errorf("erc4361: verify: chain id %q: %w", chainIDHex, err)
	}
	if chainID != m.ChainID {
		return nil, fmt.Errorf("erc4361: verify: %w: message chain %d, client chain %d", ErrChainIDMismatch, m.ChainID, chainID)
	}

	valid, err := r.erc1271.IsValidSignature(ctx, opts, erc1271.NewIsValidSignatureRequest(m.Address, [32]byte(digest.Bytes()), req.Signature))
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
