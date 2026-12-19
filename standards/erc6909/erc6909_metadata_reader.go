package erc6909

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC6909MetadataReader = (*ERC6909MetadataReader)(nil)

// IERC6909MetadataReader is the read surface of IERC6909Metadata.
type IERC6909MetadataReader interface {
	Name(ctx context.Context, opts *bind.CallOptions, req *NameRequest) (string, error)
	Symbol(ctx context.Context, opts *bind.CallOptions, req *SymbolRequest) (string, error)
	Decimals(ctx context.Context, opts *bind.CallOptions, req *DecimalsRequest) (uint8, error)
}

// ERC6909MetadataReader implements IERC6909MetadataReader over a Client.
type ERC6909MetadataReader struct {
	c rpc.Client
}

// NewERC6909MetadataReader returns an ERC6909MetadataReader calling contracts via c.
func NewERC6909MetadataReader(c rpc.Client) *ERC6909MetadataReader {
	return &ERC6909MetadataReader{
		c: c,
	}
}

// Name returns req.ID's name on req.Contract.
func (r *ERC6909MetadataReader) Name(ctx context.Context, opts *bind.CallOptions, req *NameRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("erc6909: name: %w", err)
	}

	calldata, err := EncodeName(req.ID)
	if err != nil {
		return "", fmt.Errorf("erc6909: name: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return "", fmt.Errorf("erc6909: name: %w", MapRevertError(err))
	}

	out, err := DecodeName(data)
	if err != nil {
		return "", fmt.Errorf("erc6909: name: %w", err)
	}

	return out, nil
}

// Symbol returns req.ID's symbol on req.Contract.
func (r *ERC6909MetadataReader) Symbol(ctx context.Context, opts *bind.CallOptions, req *SymbolRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("erc6909: symbol: %w", err)
	}

	calldata, err := EncodeSymbol(req.ID)
	if err != nil {
		return "", fmt.Errorf("erc6909: symbol: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return "", fmt.Errorf("erc6909: symbol: %w", MapRevertError(err))
	}

	out, err := DecodeSymbol(data)
	if err != nil {
		return "", fmt.Errorf("erc6909: symbol: %w", err)
	}

	return out, nil
}

// Decimals returns req.ID's decimals on req.Contract.
func (r *ERC6909MetadataReader) Decimals(ctx context.Context, opts *bind.CallOptions, req *DecimalsRequest) (uint8, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("erc6909: decimals: %w", err)
	}

	calldata, err := EncodeDecimals(req.ID)
	if err != nil {
		return 0, fmt.Errorf("erc6909: decimals: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("erc6909: decimals: %w", MapRevertError(err))
	}

	out, err := DecodeDecimals(data)
	if err != nil {
		return 0, fmt.Errorf("erc6909: decimals: %w", err)
	}

	return out, nil
}
