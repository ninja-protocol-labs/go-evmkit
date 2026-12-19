package erc20

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC20MetadataReader = (*ERC20MetadataReader)(nil)

// IERC20MetadataReader is the optional IERC20Metadata surface: name, symbol and decimals.
type IERC20MetadataReader interface {
	Name(ctx context.Context, opts *bind.CallOptions, req *NameRequest) (string, error)
	Symbol(ctx context.Context, opts *bind.CallOptions, req *SymbolRequest) (string, error)
	Decimals(ctx context.Context, opts *bind.CallOptions, req *DecimalsRequest) (uint8, error)
}

// ERC20MetadataReader reads the optional ERC-20 metadata over a Client.
type ERC20MetadataReader struct {
	c rpc.Client
}

// NewERC20MetadataReader returns an ERC20MetadataReader calling tokens via c.
func NewERC20MetadataReader(c rpc.Client) *ERC20MetadataReader {
	return &ERC20MetadataReader{
		c: c,
	}
}

// Name returns req.Contract's name.
func (r *ERC20MetadataReader) Name(ctx context.Context, opts *bind.CallOptions, req *NameRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("erc20: name: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeName())
	if err != nil {
		return "", fmt.Errorf("erc20: name: %w", MapRevertError(err))
	}

	out, err := DecodeName(data)
	if err != nil {
		return "", fmt.Errorf("erc20: name: %w", err)
	}

	return out, nil
}

// Symbol returns req.Contract's symbol.
func (r *ERC20MetadataReader) Symbol(ctx context.Context, opts *bind.CallOptions, req *SymbolRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("erc20: symbol: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeSymbol())
	if err != nil {
		return "", fmt.Errorf("erc20: symbol: %w", MapRevertError(err))
	}

	out, err := DecodeSymbol(data)
	if err != nil {
		return "", fmt.Errorf("erc20: symbol: %w", err)
	}

	return out, nil
}

// Decimals returns req.Contract's decimals.
func (r *ERC20MetadataReader) Decimals(ctx context.Context, opts *bind.CallOptions, req *DecimalsRequest) (uint8, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("erc20: decimals: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeDecimals())
	if err != nil {
		return 0, fmt.Errorf("erc20: decimals: %w", MapRevertError(err))
	}

	out, err := DecodeDecimals(data)
	if err != nil {
		return 0, fmt.Errorf("erc20: decimals: %w", err)
	}

	return out, nil
}
