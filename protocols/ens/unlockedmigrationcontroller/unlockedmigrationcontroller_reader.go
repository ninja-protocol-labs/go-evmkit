package unlockedmigrationcontroller

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IUnlockedMigrationControllerReader = (*UnlockedMigrationControllerReader)(nil)

// IUnlockedMigrationControllerReader is the read surface of IUnlockedMigrationController.
type IUnlockedMigrationControllerReader interface {
	NameWrapper(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	Graveyard(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	ETHRegistry(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	ContractNamer(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *NamerRequest) (bool, error)
	CallMigrateUnwrapped(ctx context.Context, opts *bind.CallOptions, req *MigrateRequest) error
	CallMigrateWrapped(ctx context.Context, opts *bind.CallOptions, req *MigrateRequest) error
	CallMigrateWrappedBatch(ctx context.Context, opts *bind.CallOptions, req *MigrateBatchRequest) error
}

// UnlockedMigrationControllerReader implements IUnlockedMigrationControllerReader over a Client.
type UnlockedMigrationControllerReader struct {
	c rpc.Client
}

// NewUnlockedMigrationControllerReader returns an UnlockedMigrationControllerReader calling contracts via c.
func NewUnlockedMigrationControllerReader(c rpc.Client) *UnlockedMigrationControllerReader {
	return &UnlockedMigrationControllerReader{
		c: c,
	}
}

// NameWrapper returns the v1 NameWrapper whose ERC-1155 transfers the controller accepts.
func (r *UnlockedMigrationControllerReader) NameWrapper(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: nameWrapper: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeNameWrapper())
	if err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: nameWrapper: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// Graveyard returns the address migrated v1 tokens and registry records are parked at.
func (r *UnlockedMigrationControllerReader) Graveyard(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: graveyard: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGraveyard())
	if err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: graveyard: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// ETHRegistry returns the v2 .eth PermissionedRegistry migrated names are registered in.
func (r *UnlockedMigrationControllerReader) ETHRegistry(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: ethRegistry: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeETHRegistry())
	if err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: ethRegistry: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// ContractNamer returns the namer isContractNamer delegates to.
func (r *UnlockedMigrationControllerReader) ContractNamer(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: contractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeContractNamer())
	if err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: contractNamer: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// IsContractNamer reports whether req.Namer may name the controller itself, as decided by its ContractNamer.
func (r *UnlockedMigrationControllerReader) IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *NamerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("unlockedmigrationcontroller: isContractNamer: %w", err)
	}

	calldata, err := EncodeIsContractNamer(req.Namer)
	if err != nil {
		return false, fmt.Errorf("unlockedmigrationcontroller: isContractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("unlockedmigrationcontroller: isContractNamer: %w", MapRevertError(err))
	}

	return DecodeIsContractNamer(raw)
}

// CallMigrateUnwrapped simulates MigrateUnwrapped with eth_call from opts.From, which should be the token owner or an approved operator.
func (r *UnlockedMigrationControllerReader) CallMigrateUnwrapped(ctx context.Context, opts *bind.CallOptions, req *MigrateRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("unlockedmigrationcontroller: callMigrateUnwrapped: %w", err)
	}

	calldata, err := EncodeMigrateUnwrapped(req.From, req.Controller, req.Data)
	if err != nil {
		return fmt.Errorf("unlockedmigrationcontroller: callMigrateUnwrapped: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Token, calldata); err != nil {
		return fmt.Errorf("unlockedmigrationcontroller: callMigrateUnwrapped: %w", MapRevertError(err))
	}
	return nil
}

// CallMigrateWrapped simulates MigrateWrapped with eth_call from opts.From, which should be the token owner or an approved operator.
func (r *UnlockedMigrationControllerReader) CallMigrateWrapped(ctx context.Context, opts *bind.CallOptions, req *MigrateRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("unlockedmigrationcontroller: callMigrateWrapped: %w", err)
	}

	calldata, err := EncodeMigrateWrapped(req.From, req.Controller, req.Data)
	if err != nil {
		return fmt.Errorf("unlockedmigrationcontroller: callMigrateWrapped: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Token, calldata); err != nil {
		return fmt.Errorf("unlockedmigrationcontroller: callMigrateWrapped: %w", MapRevertError(err))
	}
	return nil
}

// CallMigrateWrappedBatch simulates MigrateWrappedBatch with eth_call from opts.From, which should be the token owner or an approved operator.
func (r *UnlockedMigrationControllerReader) CallMigrateWrappedBatch(ctx context.Context, opts *bind.CallOptions, req *MigrateBatchRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("unlockedmigrationcontroller: callMigrateWrappedBatch: %w", err)
	}

	calldata, err := EncodeMigrateWrappedBatch(req.From, req.Controller, req.Data)
	if err != nil {
		return fmt.Errorf("unlockedmigrationcontroller: callMigrateWrappedBatch: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Token, calldata); err != nil {
		return fmt.Errorf("unlockedmigrationcontroller: callMigrateWrappedBatch: %w", MapRevertError(err))
	}
	return nil
}
