// Package eip7951 calls the P256VERIFY precompile (secp256r1 ECDSA verification at 0x100, which supersedes RIP-7212) and mirrors it offchain.
package eip7951

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// IEIP7951 is the P256VERIFY precompile's surface.
type IEIP7951 interface {
	Verify(ctx context.Context, opts *bind.CallOptions, req *VerifyRequest) (bool, error)
	Supported(ctx context.Context, opts *bind.CallOptions) (bool, error)
}

var _ IEIP7951 = (*EIP7951)(nil)

// EIP7951 calls P256VERIFY over a Client.
type EIP7951 struct {
	c rpc.Client
}

// New returns an EIP7951 calling the precompile via cli.
func New(cli rpc.Client) *EIP7951 {
	return &EIP7951{
		c: cli,
	}
}

// Verify sends req.Input to P256VERIFY; an invalid input or signature is false, as the precompile never reverts.
func (e *EIP7951) Verify(ctx context.Context, opts *bind.CallOptions, req *VerifyRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("eip7951: verify: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, Address, req.Input.Encode())
	if err != nil {
		return false, fmt.Errorf("eip7951: verify: %w", err)
	}

	valid, err := DecodeVerify(data)
	if err != nil {
		return false, fmt.Errorf("eip7951: verify: %w", err)
	}

	return valid, nil
}

// Supported reports whether the chain has P256VERIFY by verifying a known-valid vector; without it 0x100 is empty and returns nothing.
func (e *EIP7951) Supported(ctx context.Context, opts *bind.CallOptions) (bool, error) {
	input, err := encoding.Hex.Decode(supportInput)
	if err != nil {
		return false, fmt.Errorf("eip7951: supported: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, Address, input)
	if err != nil {
		return false, fmt.Errorf("eip7951: supported: %w", err)
	}

	valid, err := DecodeVerify(data)
	if err != nil {
		return false, fmt.Errorf("eip7951: supported: %w", err)
	}

	return valid, nil
}
