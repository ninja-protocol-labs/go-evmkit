package reverseregistrar

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
)

var _ IReverseRegistrarWriter = (*ReverseRegistrarWriter)(nil)

// IReverseRegistrarWriter is the write surface of IReverseRegistrar.
type IReverseRegistrarWriter interface {
	ClaimForAddr(ctx context.Context, opts *bind.TransactOptions, req *ClaimForAddrRequest) (core.Transaction, error)
	SetNameForAddr(ctx context.Context, opts *bind.TransactOptions, req *SetNameForAddrRequest) (core.Transaction, error)
	SetDefaultResolver(ctx context.Context, opts *bind.TransactOptions, req *SetDefaultResolverRequest) (core.Transaction, error)
	SetController(ctx context.Context, opts *bind.TransactOptions, req *SetControllerRequest) (core.Transaction, error)
	TransferOwnership(ctx context.Context, opts *bind.TransactOptions, req *erc173.TransferOwnershipRequest) (core.Transaction, error)
	RenounceOwnership(ctx context.Context, opts *bind.TransactOptions, req *ContractRequest) (core.Transaction, error)
}

// ReverseRegistrarWriter implements IReverseRegistrarWriter over a Client.
type ReverseRegistrarWriter struct {
	c rpc.Client
}

// NewReverseRegistrarWriter returns a ReverseRegistrarWriter calling contracts via c.
func NewReverseRegistrarWriter(c rpc.Client) *ReverseRegistrarWriter {
	return &ReverseRegistrarWriter{
		c: c,
	}
}

// ClaimForAddr gives req.Addr's reverse record to req.Owner with req.Resolver.
func (w *ReverseRegistrarWriter) ClaimForAddr(ctx context.Context, opts *bind.TransactOptions, req *ClaimForAddrRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistrar: claimForAddr: %w", err)
	}

	calldata, err := EncodeClaimForAddr(req.Addr, req.Owner, req.Resolver)
	if err != nil {
		return nil, fmt.Errorf("reverseregistrar: claimForAddr: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("reverseregistrar: claimForAddr: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetNameForAddr claims req.Addr's reverse record and sets its name on req.Resolver in one call.
func (w *ReverseRegistrarWriter) SetNameForAddr(ctx context.Context, opts *bind.TransactOptions, req *SetNameForAddrRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistrar: setNameForAddr: %w", err)
	}

	calldata, err := EncodeSetNameForAddr(req.Addr, req.Owner, req.Resolver, req.Name)
	if err != nil {
		return nil, fmt.Errorf("reverseregistrar: setNameForAddr: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("reverseregistrar: setNameForAddr: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetDefaultResolver changes the default resolver, where the sender must be the owner and the resolver non-zero.
func (w *ReverseRegistrarWriter) SetDefaultResolver(ctx context.Context, opts *bind.TransactOptions, req *SetDefaultResolverRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistrar: setDefaultResolver: %w", err)
	}

	calldata, err := EncodeSetDefaultResolver(req.Resolver)
	if err != nil {
		return nil, fmt.Errorf("reverseregistrar: setDefaultResolver: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("reverseregistrar: setDefaultResolver: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetController enables or disables req.Controller, and the sender must be the owner.
func (w *ReverseRegistrarWriter) SetController(ctx context.Context, opts *bind.TransactOptions, req *SetControllerRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistrar: setController: %w", err)
	}

	calldata, err := EncodeSetController(req.Controller, req.Enabled)
	if err != nil {
		return nil, fmt.Errorf("reverseregistrar: setController: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("reverseregistrar: setController: %w", MapRevertError(err))
	}

	return signed, nil
}

// TransferOwnership sends transferOwnership(newOwner), mapping the v4 Ownable Error(string) reasons to the erc173 sentinels.
func (w *ReverseRegistrarWriter) TransferOwnership(ctx context.Context, opts *bind.TransactOptions, req *erc173.TransferOwnershipRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistrar: transferOwnership: %w", err)
	}

	calldata, err := erc173.EncodeTransferOwnership(req.NewOwner)
	if err != nil {
		return nil, fmt.Errorf("reverseregistrar: transferOwnership: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("reverseregistrar: transferOwnership: %w", MapRevertError(err))
	}

	return signed, nil
}

// RenounceOwnership drops the owner for good, freezing the controllers and default resolver.
func (w *ReverseRegistrarWriter) RenounceOwnership(ctx context.Context, opts *bind.TransactOptions, req *ContractRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistrar: renounceOwnership: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, EncodeRenounceOwnership())
	if err != nil {
		return signed, fmt.Errorf("reverseregistrar: renounceOwnership: %w", MapRevertError(err))
	}

	return signed, nil
}
