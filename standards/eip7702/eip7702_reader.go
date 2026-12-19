package eip7702

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IEIP7702Reader = (*EIP7702Reader)(nil)

// IEIP7702Reader is the read surface of IEIP7702.
type IEIP7702Reader interface {
	GetDelegation(ctx context.Context, opts *bind.CallOptions, req *GetDelegationRequest) (*AccountCode, error)
}

// EIP7702Reader implements IEIP7702Reader over a Client.
type EIP7702Reader struct {
	c rpc.Client
}

// NewEIP7702Reader returns an EIP7702Reader calling contracts via c.
func NewEIP7702Reader(c rpc.Client) *EIP7702Reader {
	return &EIP7702Reader{
		c: c,
	}
}

// GetDelegation classifies req.Account's code at opts.Block via eth_getCode, reading only Block from opts.
func (r *EIP7702Reader) GetDelegation(ctx context.Context, opts *bind.CallOptions, req *GetDelegationRequest) (*AccountCode, error) {
	var code AccountCode
	elem, err := GetDelegationElement("code", opts, req, &code)
	if err != nil {
		return nil, err
	}

	if err := r.c.Call(ctx, elem); err != nil {
		return nil, fmt.Errorf("eip7702: getDelegation: %w", err)
	}
	return &code, nil
}
