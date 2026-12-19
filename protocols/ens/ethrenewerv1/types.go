package ethrenewerv1

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// SyncWrapperRequest is the input of syncWrapper(Labels) on Contract, where an empty Labels is a no-op the contract accepts.
type SyncWrapperRequest struct {
	Contract *types.Address
	Labels   []string
}

func NewSyncWrapperRequest(contract *types.Address, labels []string) *SyncWrapperRequest {
	return &SyncWrapperRequest{
		Contract: contract,
		Labels:   labels,
	}
}

func (r *SyncWrapperRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SetRentPriceOracleRequest is the input of setRentPriceOracle(Oracle) on Contract.
type SetRentPriceOracleRequest struct {
	Contract *types.Address
	Oracle   *types.Address
}

func NewSetRentPriceOracleRequest(contract, oracle *types.Address) *SetRentPriceOracleRequest {
	return &SetRentPriceOracleRequest{
		Contract: contract,
		Oracle:   oracle,
	}
}

func (r *SetRentPriceOracleRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if r.Oracle == nil {
		return fmt.Errorf("%w: oracle is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SetRegistrarResolverRequest is the input of setRegistrarResolver(Resolver) on Contract.
type SetRegistrarResolverRequest struct {
	Contract *types.Address
	Resolver *types.Address
}

func NewSetRegistrarResolverRequest(contract, resolver *types.Address) *SetRegistrarResolverRequest {
	return &SetRegistrarResolverRequest{
		Contract: contract,
		Resolver: resolver,
	}
}

func (r *SetRegistrarResolverRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if r.Resolver == nil {
		return fmt.Errorf("%w: resolver is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// TransferRegistrarOwnershipRequest is the input of transferRegistrarOwnership(NewOwner) on Contract.
type TransferRegistrarOwnershipRequest struct {
	Contract *types.Address
	NewOwner *types.Address
}

func NewTransferRegistrarOwnershipRequest(contract, newOwner *types.Address) *TransferRegistrarOwnershipRequest {
	return &TransferRegistrarOwnershipRequest{
		Contract: contract,
		NewOwner: newOwner,
	}
}

func (r *TransferRegistrarOwnershipRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if r.NewOwner == nil {
		return fmt.Errorf("%w: new owner is nil", bind.ErrInvalidRequest)
	}

	return nil
}
