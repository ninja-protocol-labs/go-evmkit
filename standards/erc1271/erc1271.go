// Package erc1271 is a client for ERC-1271 contract signature validation, mirroring solidity/interfaces/IERC1271.sol and the ERC-1271 branch of OpenZeppelin SignatureChecker.
package erc1271

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// IERC1271 is implemented by *ERC1271.
type IERC1271 interface {
	IsValidSignature(ctx context.Context, opts *bind.CallOptions, req *IsValidSignatureRequest) (bool, error)
}

var _ IERC1271 = (*ERC1271)(nil)

// ERC1271 calls any ERC-1271 account (a smart account or an EIP-7702 delegated EOA) over a Client; it holds no address.
type ERC1271 struct {
	c rpc.Client
}

// New returns an ERC1271 calling accounts via cli.
func New(cli rpc.Client) *ERC1271 {
	return &ERC1271{
		c: cli,
	}
}

// IsValidSignature reports whether req.Account returns MagicValue for req.Hash and req.Signature; any other bytes4 is false.
func (e *ERC1271) IsValidSignature(ctx context.Context, opts *bind.CallOptions, req *IsValidSignatureRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc1271: isValidSignature: %w", err)
	}

	calldata, err := EncodeIsValidSignature(req.Hash, req.Signature)
	if err != nil {
		return false, fmt.Errorf("erc1271: isValidSignature: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Account, calldata)
	if err != nil {
		return false, fmt.Errorf("erc1271: isValidSignature: %w", MapRevertError(err))
	}

	magic, err := DecodeIsValidSignature(data)
	if err != nil {
		return false, fmt.Errorf("erc1271: isValidSignature: %w: %w", ErrNotImplementedERC1271, err)
	}

	return magic == MagicValue, nil
}
