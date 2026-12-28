package eip7951

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var _ IEIP7951Reader = (*EIP7951Reader)(nil)

// IEIP7951Reader is the read surface of IEIP7951.
type IEIP7951Reader interface {
	Verify(ctx context.Context, opts *bind.CallOptions, req *VerifyRequest) (bool, error)
	Supported(ctx context.Context, opts *bind.CallOptions) (bool, error)
}

// EIP7951Reader implements IEIP7951Reader over a Client.
type EIP7951Reader struct {
	c rpc.Client
}

// NewEIP7951Reader returns an EIP7951Reader calling contracts via c.
func NewEIP7951Reader(c rpc.Client) *EIP7951Reader {
	return &EIP7951Reader{
		c: c,
	}
}

// Verify sends req.Input to P256VERIFY and reports an invalid input or signature as false, since the precompile never reverts.
func (r *EIP7951Reader) Verify(ctx context.Context, opts *bind.CallOptions, req *VerifyRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("eip7951: verify: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, p256VerifyAddress, req.Input.Encode())
	if err != nil {
		return false, fmt.Errorf("eip7951: verify: %w", err)
	}

	valid, err := DecodeVerify(data)
	if err != nil {
		return false, fmt.Errorf("eip7951: verify: %w", err)
	}

	return valid, nil
}

// Supported reports whether the chain has P256VERIFY by verifying a known-valid vector, since without it 0x100 is empty and returns nothing.
func (r *EIP7951Reader) Supported(ctx context.Context, opts *bind.CallOptions) (bool, error) {
	input, err := encoding.Hex.Decode(supportInput)
	if err != nil {
		return false, fmt.Errorf("eip7951: supported: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, p256VerifyAddress, input)
	if err != nil {
		return false, fmt.Errorf("eip7951: supported: %w", err)
	}

	valid, err := DecodeVerify(data)
	if err != nil {
		return false, fmt.Errorf("eip7951: supported: %w", err)
	}

	return valid, nil
}
