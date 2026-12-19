package erc721

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC721MetadataReader = (*ERC721MetadataReader)(nil)

// IERC721MetadataReader is the read surface of IERC721Metadata.
type IERC721MetadataReader interface {
	Name(ctx context.Context, opts *bind.CallOptions, req *NameRequest) (string, error)
	Symbol(ctx context.Context, opts *bind.CallOptions, req *SymbolRequest) (string, error)
	TokenURI(ctx context.Context, opts *bind.CallOptions, req *TokenURIRequest) (string, error)
}

// ERC721MetadataReader implements IERC721MetadataReader over a Client.
type ERC721MetadataReader struct {
	c rpc.Client
}

// NewERC721MetadataReader returns an ERC721MetadataReader calling contracts via c.
func NewERC721MetadataReader(c rpc.Client) *ERC721MetadataReader {
	return &ERC721MetadataReader{
		c: c,
	}
}

// Name returns req.Contract's name.
func (r *ERC721MetadataReader) Name(ctx context.Context, opts *bind.CallOptions, req *NameRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("erc721: name: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeName())
	if err != nil {
		return "", fmt.Errorf("erc721: name: %w", MapRevertError(err))
	}

	out, err := DecodeName(data)
	if err != nil {
		return "", fmt.Errorf("erc721: name: %w", err)
	}

	return out, nil
}

// Symbol returns req.Contract's symbol.
func (r *ERC721MetadataReader) Symbol(ctx context.Context, opts *bind.CallOptions, req *SymbolRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("erc721: symbol: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeSymbol())
	if err != nil {
		return "", fmt.Errorf("erc721: symbol: %w", MapRevertError(err))
	}

	out, err := DecodeSymbol(data)
	if err != nil {
		return "", fmt.Errorf("erc721: symbol: %w", err)
	}

	return out, nil
}

// TokenURI returns req.TokenID's URI on req.Contract.
func (r *ERC721MetadataReader) TokenURI(ctx context.Context, opts *bind.CallOptions, req *TokenURIRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("erc721: tokenURI: %w", err)
	}

	calldata, err := EncodeTokenURI(req.TokenID)
	if err != nil {
		return "", fmt.Errorf("erc721: tokenURI: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return "", fmt.Errorf("erc721: tokenURI: %w", MapRevertError(err))
	}

	out, err := DecodeTokenURI(data)
	if err != nil {
		return "", fmt.Errorf("erc721: tokenURI: %w", err)
	}

	return out, nil
}
