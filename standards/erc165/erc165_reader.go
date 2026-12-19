package erc165

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC165Reader = (*ERC165Reader)(nil)

// IERC165Reader is the ERC-165 read surface: supportsInterface.
type IERC165Reader interface {
	SupportsInterface(ctx context.Context, opts *bind.CallOptions, req *SupportsInterfaceRequest) (bool, error)
}

// ERC165Reader calls supportsInterface on any contract over a Client.
type ERC165Reader struct {
	c rpc.Client
}

// NewERC165Reader returns an ERC165Reader calling contracts via c.
func NewERC165Reader(c rpc.Client) *ERC165Reader {
	return &ERC165Reader{
		c: c,
	}
}

// SupportsInterface returns whether req.Contract implements req.InterfaceID.
func (r *ERC165Reader) SupportsInterface(ctx context.Context, opts *bind.CallOptions, req *SupportsInterfaceRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc165: supportsInterface: %w", err)
	}

	calldata, err := EncodeSupportsInterface(req.InterfaceID)
	if err != nil {
		return false, fmt.Errorf("erc165: supportsInterface: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc165: supportsInterface: %w", MapRevertError(err))
	}

	ok, err := DecodeSupportsInterface(data)
	if err != nil {
		return false, fmt.Errorf("erc165: supportsInterface: %w: %w", ErrNotImplementedERC165, err)
	}

	return ok, nil
}
