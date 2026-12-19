package erc1155

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC1155MetadataURIReader = (*ERC1155MetadataURIReader)(nil)

// IERC1155MetadataURIReader is the read surface of IERC1155MetadataURI.
type IERC1155MetadataURIReader interface {
	URI(ctx context.Context, opts *bind.CallOptions, req *URIRequest) (string, error)
}

// ERC1155MetadataURIReader implements IERC1155MetadataURIReader over a Client.
type ERC1155MetadataURIReader struct {
	c rpc.Client
}

// NewERC1155MetadataURIReader returns an ERC1155MetadataURIReader calling contracts via c.
func NewERC1155MetadataURIReader(c rpc.Client) *ERC1155MetadataURIReader {
	return &ERC1155MetadataURIReader{
		c: c,
	}
}

// URI returns req.ID's URI on req.Contract.
func (r *ERC1155MetadataURIReader) URI(ctx context.Context, opts *bind.CallOptions, req *URIRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("erc1155: uri: %w", err)
	}

	calldata, err := EncodeURI(req.ID)
	if err != nil {
		return "", fmt.Errorf("erc1155: uri: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return "", fmt.Errorf("erc1155: uri: %w", MapRevertError(err))
	}

	out, err := DecodeURI(data)
	if err != nil {
		return "", fmt.Errorf("erc1155: uri: %w", err)
	}

	return out, nil
}
