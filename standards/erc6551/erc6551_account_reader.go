package erc6551

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC6551AccountReader = (*ERC6551AccountReader)(nil)

// IERC6551AccountReader is the read surface of IERC6551Account.
type IERC6551AccountReader interface {
	Token(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*Token, error)
	State(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*big.Int, error)
	IsValidSigner(ctx context.Context, opts *bind.CallOptions, req *IsValidSignerRequest) (bool, error)
}

// ERC6551AccountReader implements IERC6551AccountReader over a Client.
type ERC6551AccountReader struct {
	c rpc.Client
}

// NewERC6551AccountReader returns an ERC6551AccountReader calling contracts via c.
func NewERC6551AccountReader(c rpc.Client) *ERC6551AccountReader {
	return &ERC6551AccountReader{
		c: c,
	}
}

// Token returns the token that owns the account req.Contract.
func (r *ERC6551AccountReader) Token(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*Token, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6551: token: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeToken())
	if err != nil {
		return nil, fmt.Errorf("erc6551: token: %w", MapRevertError(err))
	}

	t, err := DecodeToken(data)
	if err != nil {
		return nil, fmt.Errorf("erc6551: token: %w", err)
	}
	return t, nil
}

// State returns the account's state, which should change whenever the account does.
func (r *ERC6551AccountReader) State(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6551: state: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeState())
	if err != nil {
		return nil, fmt.Errorf("erc6551: state: %w", MapRevertError(err))
	}

	n, err := DecodeState(data)
	if err != nil {
		return nil, fmt.Errorf("erc6551: state: %w", err)
	}
	return n, nil
}

// IsValidSigner reports whether the account returns ValidSignerMagic for req.Signer, treating any other bytes4 as false.
func (r *ERC6551AccountReader) IsValidSigner(ctx context.Context, opts *bind.CallOptions, req *IsValidSignerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc6551: isValidSigner: %w", err)
	}

	calldata, err := EncodeIsValidSigner(req.Signer, req.Context)
	if err != nil {
		return false, fmt.Errorf("erc6551: isValidSigner: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc6551: isValidSigner: %w", MapRevertError(err))
	}

	magic, err := DecodeIsValidSigner(data)
	if err != nil {
		return false, fmt.Errorf("erc6551: isValidSigner: %w", err)
	}
	return magic == ValidSignerMagic, nil
}
