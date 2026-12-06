// Package reverseregistrar is a client for ENS's L1 ReverseRegistrar, the addr.reverse registrar that ENS v2's ReverseRegistrarAdapter forwards to.
package reverseregistrar

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip181"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5313"
)

// IReverseRegistrar mirrors ENS's ReverseRegistrar: EIP-181 plus the claimForAddr/setNameForAddr, Controllable and v4 Ownable surface.
type IReverseRegistrar interface {
	eip181.IEIP181
	erc5313.IERC5313

	ENS(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	DefaultResolver(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	Controllers(ctx context.Context, opts *bind.CallOptions, req *ControllerRequest) (bool, error)
	CallClaimForAddr(ctx context.Context, opts *bind.CallOptions, req *ClaimForAddrRequest) (*types.Hash, error)
	CallSetNameForAddr(ctx context.Context, opts *bind.CallOptions, req *SetNameForAddrRequest) (*types.Hash, error)

	ClaimForAddr(ctx context.Context, opts *bind.TransactOptions, req *ClaimForAddrRequest) (core.Transaction, *types.Hash, error)
	SetNameForAddr(ctx context.Context, opts *bind.TransactOptions, req *SetNameForAddrRequest) (core.Transaction, *types.Hash, error)
	SetDefaultResolver(ctx context.Context, opts *bind.TransactOptions, req *SetDefaultResolverRequest) (core.Transaction, *types.Hash, error)
	SetController(ctx context.Context, opts *bind.TransactOptions, req *SetControllerRequest) (core.Transaction, *types.Hash, error)
	TransferOwnership(ctx context.Context, opts *bind.TransactOptions, req *erc173.TransferOwnershipRequest) (core.Transaction, *types.Hash, error)
	RenounceOwnership(ctx context.Context, opts *bind.TransactOptions, req *ContractRequest) (core.Transaction, *types.Hash, error)
}

var _ IReverseRegistrar = (*ReverseRegistrar)(nil)

// ReverseRegistrar calls any ENS ReverseRegistrar over a Client; it holds no contract address.
type ReverseRegistrar struct {
	*eip181.EIP181
	*erc5313.ERC5313

	c rpc.Client
}

// New returns a ReverseRegistrar calling deployments via cli.
func New(cli rpc.Client) *ReverseRegistrar {
	return &ReverseRegistrar{
		EIP181:  eip181.New(cli),
		ERC5313: erc5313.New(cli),
		c:       cli,
	}
}

// ENS returns the ENS registry the registrar claims addr.reverse subnodes in.
func (r *ReverseRegistrar) ENS(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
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
func (r *ReverseRegistrar) DefaultResolver(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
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
func (r *ReverseRegistrar) Controllers(ctx context.Context, opts *bind.CallOptions, req *ControllerRequest) (bool, error) {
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
func (r *ReverseRegistrar) CallClaimForAddr(ctx context.Context, opts *bind.CallOptions, req *ClaimForAddrRequest) (*types.Hash, error) {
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
func (r *ReverseRegistrar) CallSetNameForAddr(ctx context.Context, opts *bind.CallOptions, req *SetNameForAddrRequest) (*types.Hash, error) {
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

// ClaimForAddr gives req.Addr's reverse record to req.Owner with req.Resolver.
func (r *ReverseRegistrar) ClaimForAddr(ctx context.Context, opts *bind.TransactOptions, req *ClaimForAddrRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("reverseregistrar: claimForAddr: %w", err)
	}

	calldata, err := EncodeClaimForAddr(req.Addr, req.Owner, req.Resolver)
	if err != nil {
		return nil, nil, fmt.Errorf("reverseregistrar: claimForAddr: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("reverseregistrar: claimForAddr: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetNameForAddr claims req.Addr's reverse record and sets its name on req.Resolver in one call.
func (r *ReverseRegistrar) SetNameForAddr(ctx context.Context, opts *bind.TransactOptions, req *SetNameForAddrRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("reverseregistrar: setNameForAddr: %w", err)
	}

	calldata, err := EncodeSetNameForAddr(req.Addr, req.Owner, req.Resolver, req.Name)
	if err != nil {
		return nil, nil, fmt.Errorf("reverseregistrar: setNameForAddr: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("reverseregistrar: setNameForAddr: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetDefaultResolver changes the default resolver; the sender must be the owner and the resolver non-zero.
func (r *ReverseRegistrar) SetDefaultResolver(ctx context.Context, opts *bind.TransactOptions, req *SetDefaultResolverRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("reverseregistrar: setDefaultResolver: %w", err)
	}

	calldata, err := EncodeSetDefaultResolver(req.Resolver)
	if err != nil {
		return nil, nil, fmt.Errorf("reverseregistrar: setDefaultResolver: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("reverseregistrar: setDefaultResolver: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetController enables or disables req.Controller; the sender must be the owner.
func (r *ReverseRegistrar) SetController(ctx context.Context, opts *bind.TransactOptions, req *SetControllerRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("reverseregistrar: setController: %w", err)
	}

	calldata, err := EncodeSetController(req.Controller, req.Enabled)
	if err != nil {
		return nil, nil, fmt.Errorf("reverseregistrar: setController: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("reverseregistrar: setController: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// TransferOwnership sends transferOwnership(newOwner), mapping the v4 Ownable Error(string) reasons to the erc173 sentinels.
func (r *ReverseRegistrar) TransferOwnership(ctx context.Context, opts *bind.TransactOptions, req *erc173.TransferOwnershipRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("reverseregistrar: transferOwnership: %w", err)
	}

	calldata, err := erc173.EncodeTransferOwnership(req.NewOwner)
	if err != nil {
		return nil, nil, fmt.Errorf("reverseregistrar: transferOwnership: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("reverseregistrar: transferOwnership: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// RenounceOwnership drops the owner for good, freezing the controllers and default resolver.
func (r *ReverseRegistrar) RenounceOwnership(ctx context.Context, opts *bind.TransactOptions, req *ContractRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("reverseregistrar: renounceOwnership: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, r.c, opts, req.Contract, EncodeRenounceOwnership())
	if err != nil {
		return signed, nil, fmt.Errorf("reverseregistrar: renounceOwnership: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
