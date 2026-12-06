// Package reverseregistraradapter is a client for ENS v2's ReverseRegistrarAdapter, which claims addr.reverse records for contracts and HCAs through the L1 ReverseRegistrar.
package reverseregistraradapter

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// IReverseRegistrarAdapter mirrors IReverseRegistrarAdapter plus its IContractNamer, HCAAuthorizer and ERC-165 surface.
type IReverseRegistrarAdapter interface {
	erc165.IERC165

	ReverseRegistrar(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	StandaloneHCAFactory(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	ContractNamer(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *NamerRequest) (bool, error)
	CallClaim(ctx context.Context, opts *bind.CallOptions, req *ClaimRequest) (*types.Hash, error)
	CallClaimWithHCA(ctx context.Context, opts *bind.CallOptions, req *ClaimRequest) (*types.Hash, error)

	Claim(ctx context.Context, opts *bind.TransactOptions, req *ClaimRequest) (core.Transaction, *types.Hash, error)
	ClaimWithHCA(ctx context.Context, opts *bind.TransactOptions, req *ClaimRequest) (core.Transaction, *types.Hash, error)
}

var _ IReverseRegistrarAdapter = (*ReverseRegistrarAdapter)(nil)

// ReverseRegistrarAdapter calls any ReverseRegistrarAdapter over a Client; it holds no contract address.
type ReverseRegistrarAdapter struct {
	*erc165.ERC165

	c rpc.Client
}

// New returns a ReverseRegistrarAdapter calling deployments via cli.
func New(cli rpc.Client) *ReverseRegistrarAdapter {
	return &ReverseRegistrarAdapter{
		ERC165: erc165.New(cli),
		c:      cli,
	}
}

// ReverseRegistrar returns the L1 ReverseRegistrar the adapter forwards to as a controller.
func (a *ReverseRegistrarAdapter) ReverseRegistrar(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: reverseRegistrar: %w", err)
	}

	raw, err := bind.Call(ctx, a.c, opts, req.Contract, EncodeReverseRegistrar())
	if err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: reverseRegistrar: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// StandaloneHCAFactory returns the factory whose certified HCA owners claimWithHCA trusts.
func (a *ReverseRegistrarAdapter) StandaloneHCAFactory(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: standaloneHCAFactory: %w", err)
	}

	raw, err := bind.Call(ctx, a.c, opts, req.Contract, EncodeStandaloneHCAFactory())
	if err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: standaloneHCAFactory: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// ContractNamer returns the namer isContractNamer delegates to.
func (a *ReverseRegistrarAdapter) ContractNamer(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: contractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, a.c, opts, req.Contract, EncodeContractNamer())
	if err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: contractNamer: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// IsContractNamer reports whether req.Namer may name the adapter itself, as decided by its ContractNamer.
func (a *ReverseRegistrarAdapter) IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *NamerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("reverseregistraradapter: isContractNamer: %w", err)
	}

	calldata, err := EncodeIsContractNamer(req.Namer)
	if err != nil {
		return false, fmt.Errorf("reverseregistraradapter: isContractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, a.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("reverseregistraradapter: isContractNamer: %w", MapRevertError(err))
	}

	return DecodeIsContractNamer(raw)
}

// CallClaim simulates Claim with eth_call, returning the reverse node; set opts.From to the namer.
func (a *ReverseRegistrarAdapter) CallClaim(ctx context.Context, opts *bind.CallOptions, req *ClaimRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: callClaim: %w", err)
	}

	calldata, err := EncodeClaim(req.Account, req.Resolver)
	if err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: callClaim: %w", err)
	}

	raw, err := bind.Call(ctx, a.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: callClaim: %w", MapRevertError(err))
	}

	return DecodeNode(raw)
}

// CallClaimWithHCA simulates ClaimWithHCA with eth_call, returning the reverse node; opts.From must be the HCA.
func (a *ReverseRegistrarAdapter) CallClaimWithHCA(ctx context.Context, opts *bind.CallOptions, req *ClaimRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: callClaimWithHCA: %w", err)
	}

	calldata, err := EncodeClaimWithHCA(req.Account, req.Resolver)
	if err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: callClaimWithHCA: %w", err)
	}

	raw, err := bind.Call(ctx, a.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: callClaimWithHCA: %w", MapRevertError(err))
	}

	return DecodeNode(raw)
}

// Claim gives req.Account's reverse record to the sender with req.Resolver; the sender must be the account, its Ownable owner or an approved contract namer.
func (a *ReverseRegistrarAdapter) Claim(ctx context.Context, opts *bind.TransactOptions, req *ClaimRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("reverseregistraradapter: claim: %w", err)
	}

	calldata, err := EncodeClaim(req.Account, req.Resolver)
	if err != nil {
		return nil, nil, fmt.Errorf("reverseregistraradapter: claim: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, a.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("reverseregistraradapter: claim: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// ClaimWithHCA gives req.Account's reverse record to it with req.Resolver; the sender must be an HCA the factory certified for req.Account.
func (a *ReverseRegistrarAdapter) ClaimWithHCA(ctx context.Context, opts *bind.TransactOptions, req *ClaimRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("reverseregistraradapter: claimWithHCA: %w", err)
	}

	calldata, err := EncodeClaimWithHCA(req.Account, req.Resolver)
	if err != nil {
		return nil, nil, fmt.Errorf("reverseregistraradapter: claimWithHCA: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, a.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("reverseregistraradapter: claimWithHCA: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
