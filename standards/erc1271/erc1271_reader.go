package erc1271

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC1271Reader = (*ERC1271Reader)(nil)

// IERC1271Reader is the read surface of IERC1271.
type IERC1271Reader interface {
	IsValidSignature(ctx context.Context, opts *bind.CallOptions, req *IsValidSignatureRequest) (bool, error)
}

// ERC1271Reader implements IERC1271Reader over a Client.
type ERC1271Reader struct {
	c rpc.Client
}

// NewERC1271Reader returns an ERC1271Reader calling contracts via c.
func NewERC1271Reader(c rpc.Client) *ERC1271Reader {
	return &ERC1271Reader{
		c: c,
	}
}

// IsValidSignature reports whether req.Account returns MagicValue for req.Hash and req.Signature, and any other bytes4 is false.
func (r *ERC1271Reader) IsValidSignature(ctx context.Context, opts *bind.CallOptions, req *IsValidSignatureRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc1271: isValidSignature: %w", err)
	}

	calldata, err := EncodeIsValidSignature(req.Hash, req.Signature)
	if err != nil {
		return false, fmt.Errorf("erc1271: isValidSignature: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Account, calldata)
	if err != nil {
		return false, fmt.Errorf("erc1271: isValidSignature: %w", MapRevertError(err))
	}

	magic, err := DecodeIsValidSignature(data)
	if err != nil {
		return false, fmt.Errorf("erc1271: isValidSignature: %w: %w", ErrNotImplementedERC1271, err)
	}

	return magic == MagicValue, nil
}
