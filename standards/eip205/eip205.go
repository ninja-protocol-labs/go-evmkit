// Package eip205 is a client for the EIP-205 ENS ABI profile and its JSON, zlib JSON and CBOR ABI encodings.
package eip205

import (
	"context"
	"fmt"
	"math/bits"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// IEIP205 is the ABI resolver profile plus the ERC-165 it must answer.
type IEIP205 interface {
	erc165.IERC165

	ABI(ctx context.Context, opts *bind.CallOptions, req *ABIRequest) (*ABIRecord, error)
}

var _ IEIP205 = (*EIP205)(nil)

// EIP205 calls any EIP-205 resolver over a Client; it holds no contract address.
type EIP205 struct {
	*erc165.ERC165

	c rpc.Client
}

// New returns an EIP205 calling resolvers via cli.
func New(cli rpc.Client) *EIP205 {
	return &EIP205{
		ERC165: erc165.New(cli),
		c:      cli,
	}
}

// ABI calls ABI(req.Node, req.ContentTypes) on the resolver req.Contract; a content type that is not one requested bit is ErrUnexpectedContentType.
func (e *EIP205) ABI(ctx context.Context, opts *bind.CallOptions, req *ABIRequest) (*ABIRecord, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip205: abi: %w", err)
	}

	calldata, err := EncodeABI(req.Node, req.ContentTypes)
	if err != nil {
		return nil, fmt.Errorf("eip205: abi: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("eip205: abi: %w", err)
	}

	contentType, encoded, err := DecodeABI(data)
	if err != nil {
		return nil, fmt.Errorf("eip205: abi: %w", err)
	}
	if contentType.Sign() == 0 {
		if len(encoded) != 0 {
			return nil, fmt.Errorf("eip205: abi: %w: 0 with %d bytes of data", ErrUnexpectedContentType, len(encoded))
		}
		return &ABIRecord{Data: encoded}, nil
	}
	if !contentType.IsUint64() || bits.OnesCount64(contentType.Uint64()) != 1 || contentType.Uint64()&req.ContentTypes == 0 {
		return nil, fmt.Errorf("eip205: abi: %w: %#x for request %#x", ErrUnexpectedContentType, contentType, req.ContentTypes)
	}
	return &ABIRecord{ContentType: contentType.Uint64(), Data: encoded}, nil
}
