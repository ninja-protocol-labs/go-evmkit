package reverseregistrar

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip181"
)

var _ IReverseRegistrarReader = (*ReverseRegistrarReader)(nil)

// IReverseRegistrarReader is the read surface of IReverseRegistrar.
type IReverseRegistrarReader interface {
	ENS(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	DefaultResolver(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	Controllers(ctx context.Context, opts *bind.CallOptions, req *ControllerRequest) (bool, error)
	CallClaimForAddr(ctx context.Context, opts *bind.CallOptions, req *ClaimForAddrRequest) (*types.Hash, error)
	CallSetNameForAddr(ctx context.Context, opts *bind.CallOptions, req *SetNameForAddrRequest) (*types.Hash, error)
}

// ReverseRegistrarReader implements IReverseRegistrarReader over a Client.
type ReverseRegistrarReader struct {
	c rpc.Client
}

// NewReverseRegistrarReader returns a ReverseRegistrarReader calling contracts via c.
func NewReverseRegistrarReader(c rpc.Client) *ReverseRegistrarReader {
	return &ReverseRegistrarReader{
		c: c,
	}
}

// ENS returns the ENS registry the registrar claims addr.reverse subnodes in.
func (r *ReverseRegistrarReader) ENS(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistrar: ens: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeENS())
	if err != nil {
		return nil, fmt.Errorf("reverseregistrar: ens: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// DefaultResolver returns the resolver claim and setName point the reverse record at.
func (r *ReverseRegistrarReader) DefaultResolver(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistrar: defaultResolver: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeDefaultResolver())
	if err != nil {
		return nil, fmt.Errorf("reverseregistrar: defaultResolver: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// Controllers reports whether req.Controller may claim or name any address.
func (r *ReverseRegistrarReader) Controllers(ctx context.Context, opts *bind.CallOptions, req *ControllerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("reverseregistrar: controllers: %w", err)
	}

	calldata, err := EncodeControllers(req.Controller)
	if err != nil {
		return false, fmt.Errorf("reverseregistrar: controllers: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("reverseregistrar: controllers: %w", MapRevertError(err))
	}

	return DecodeControllers(raw)
}

// CallClaimForAddr simulates ClaimForAddr with eth_call, returning the reverse node or the authorisation revert.
func (r *ReverseRegistrarReader) CallClaimForAddr(ctx context.Context, opts *bind.CallOptions, req *ClaimForAddrRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistrar: callClaimForAddr: %w", err)
	}

	calldata, err := EncodeClaimForAddr(req.Addr, req.Owner, req.Resolver)
	if err != nil {
		return nil, fmt.Errorf("reverseregistrar: callClaimForAddr: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("reverseregistrar: callClaimForAddr: %w", MapRevertError(err))
	}

	return eip181.DecodeClaimedNode(raw)
}

// CallSetNameForAddr simulates SetNameForAddr with eth_call, returning the reverse node.
func (r *ReverseRegistrarReader) CallSetNameForAddr(ctx context.Context, opts *bind.CallOptions, req *SetNameForAddrRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistrar: callSetNameForAddr: %w", err)
	}

	calldata, err := EncodeSetNameForAddr(req.Addr, req.Owner, req.Resolver, req.Name)
	if err != nil {
		return nil, fmt.Errorf("reverseregistrar: callSetNameForAddr: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("reverseregistrar: callSetNameForAddr: %w", MapRevertError(err))
	}

	return eip181.DecodeClaimedNode(raw)
}
