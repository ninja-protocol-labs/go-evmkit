package eip205

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IEIP205Reader = (*EIP205Reader)(nil)

// IEIP205Reader is the read surface of IEIP205.
type IEIP205Reader interface {
	ABI(ctx context.Context, opts *bind.CallOptions, req *ABIRequest) (*ABIRecord, error)
}

// EIP205Reader implements IEIP205Reader over a Client.
type EIP205Reader struct {
	c rpc.Client
}

// NewEIP205Reader returns an EIP205Reader calling contracts via c.
func NewEIP205Reader(c rpc.Client) *EIP205Reader {
	return &EIP205Reader{
		c: c,
	}
}

// ABI calls ABI(req.Node, req.ContentTypes) on the resolver req.Contract, returning ErrUnexpectedContentType for a content type that is not one requested bit.
func (r *EIP205Reader) ABI(ctx context.Context, opts *bind.CallOptions, req *ABIRequest) (*ABIRecord, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip205: abi: %w", err)
	}

	calldata, err := EncodeABI(req.Node, req.ContentTypes)
	if err != nil {
		return nil, fmt.Errorf("eip205: abi: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("eip205: abi: %w", err)
	}

	contentType, encoded, err := DecodeABI(data)
	if err != nil {
		return nil, fmt.Errorf("eip205: abi: %w", err)
	}
	if err := CheckContentType(req.ContentTypes, contentType, encoded); err != nil {
		return nil, fmt.Errorf("eip205: abi: %w", err)
	}
	return &ABIRecord{ContentType: contentType.Uint64(), Data: encoded}, nil
}
