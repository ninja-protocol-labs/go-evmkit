// Package unlockedmigrationcontroller is a client for ENS v2's UnlockedMigrationController, which moves unlocked v1 .eth names into the v2 registry when their v1 token is sent to it.
package unlockedmigrationcontroller

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// IUnlockedMigrationController mirrors UnlockedMigrationController's views plus the v1 token transfers that drive its receiver hooks.
type IUnlockedMigrationController interface {
	erc165.IERC165

	NameWrapper(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	Graveyard(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	ETHRegistry(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	ContractNamer(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *NamerRequest) (bool, error)
	CallMigrateUnwrapped(ctx context.Context, opts *bind.CallOptions, req *MigrateRequest) error
	CallMigrateWrapped(ctx context.Context, opts *bind.CallOptions, req *MigrateRequest) error
	CallMigrateWrappedBatch(ctx context.Context, opts *bind.CallOptions, req *MigrateBatchRequest) error

	MigrateUnwrapped(ctx context.Context, opts *bind.TransactOptions, req *MigrateRequest) (core.Transaction, *types.Hash, error)
	MigrateWrapped(ctx context.Context, opts *bind.TransactOptions, req *MigrateRequest) (core.Transaction, *types.Hash, error)
	MigrateWrappedBatch(ctx context.Context, opts *bind.TransactOptions, req *MigrateBatchRequest) (core.Transaction, *types.Hash, error)
}

var _ IUnlockedMigrationController = (*UnlockedMigrationController)(nil)

// UnlockedMigrationController calls any UnlockedMigrationController over a Client; it holds no contract address.
type UnlockedMigrationController struct {
	*erc165.ERC165

	c rpc.Client
}

// New returns an UnlockedMigrationController calling deployments via cli.
func New(cli rpc.Client) *UnlockedMigrationController {
	return &UnlockedMigrationController{
		ERC165: erc165.New(cli),
		c:      cli,
	}
}

// NameWrapper returns the v1 NameWrapper whose ERC-1155 transfers the controller accepts.
func (m *UnlockedMigrationController) NameWrapper(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: nameWrapper: %w", err)
	}

	raw, err := bind.Call(ctx, m.c, opts, req.Contract, EncodeNameWrapper())
	if err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: nameWrapper: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// Graveyard returns the address migrated v1 tokens and registry records are parked at.
func (m *UnlockedMigrationController) Graveyard(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: graveyard: %w", err)
	}

	raw, err := bind.Call(ctx, m.c, opts, req.Contract, EncodeGraveyard())
	if err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: graveyard: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// ETHRegistry returns the v2 .eth PermissionedRegistry migrated names are registered in.
func (m *UnlockedMigrationController) ETHRegistry(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: ethRegistry: %w", err)
	}

	raw, err := bind.Call(ctx, m.c, opts, req.Contract, EncodeETHRegistry())
	if err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: ethRegistry: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// ContractNamer returns the namer isContractNamer delegates to.
func (m *UnlockedMigrationController) ContractNamer(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: contractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, m.c, opts, req.Contract, EncodeContractNamer())
	if err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: contractNamer: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// IsContractNamer reports whether req.Namer may name the controller itself, as decided by its ContractNamer.
func (m *UnlockedMigrationController) IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *NamerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("unlockedmigrationcontroller: isContractNamer: %w", err)
	}

	calldata, err := EncodeIsContractNamer(req.Namer)
	if err != nil {
		return false, fmt.Errorf("unlockedmigrationcontroller: isContractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, m.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("unlockedmigrationcontroller: isContractNamer: %w", MapRevertError(err))
	}

	return DecodeIsContractNamer(raw)
}

// CallMigrateUnwrapped simulates MigrateUnwrapped with eth_call; set opts.From to the token owner or an approved operator.
func (m *UnlockedMigrationController) CallMigrateUnwrapped(ctx context.Context, opts *bind.CallOptions, req *MigrateRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("unlockedmigrationcontroller: callMigrateUnwrapped: %w", err)
	}

	calldata, err := EncodeMigrateUnwrapped(req.From, req.Controller, req.Data)
	if err != nil {
		return fmt.Errorf("unlockedmigrationcontroller: callMigrateUnwrapped: %w", err)
	}

	if _, err := bind.Call(ctx, m.c, opts, req.Token, calldata); err != nil {
		return fmt.Errorf("unlockedmigrationcontroller: callMigrateUnwrapped: %w", MapRevertError(err))
	}
	return nil
}

// CallMigrateWrapped simulates MigrateWrapped with eth_call; set opts.From to the token owner or an approved operator.
func (m *UnlockedMigrationController) CallMigrateWrapped(ctx context.Context, opts *bind.CallOptions, req *MigrateRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("unlockedmigrationcontroller: callMigrateWrapped: %w", err)
	}

	calldata, err := EncodeMigrateWrapped(req.From, req.Controller, req.Data)
	if err != nil {
		return fmt.Errorf("unlockedmigrationcontroller: callMigrateWrapped: %w", err)
	}

	if _, err := bind.Call(ctx, m.c, opts, req.Token, calldata); err != nil {
		return fmt.Errorf("unlockedmigrationcontroller: callMigrateWrapped: %w", MapRevertError(err))
	}
	return nil
}

// CallMigrateWrappedBatch simulates MigrateWrappedBatch with eth_call; set opts.From to the token owner or an approved operator.
func (m *UnlockedMigrationController) CallMigrateWrappedBatch(ctx context.Context, opts *bind.CallOptions, req *MigrateBatchRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("unlockedmigrationcontroller: callMigrateWrappedBatch: %w", err)
	}

	calldata, err := EncodeMigrateWrappedBatch(req.From, req.Controller, req.Data)
	if err != nil {
		return fmt.Errorf("unlockedmigrationcontroller: callMigrateWrappedBatch: %w", err)
	}

	if _, err := bind.Call(ctx, m.c, opts, req.Token, calldata); err != nil {
		return fmt.Errorf("unlockedmigrationcontroller: callMigrateWrappedBatch: %w", MapRevertError(err))
	}
	return nil
}

// MigrateUnwrapped sends the unwrapped v1 token of req.Data.Label from the BaseRegistrar req.Token to the controller, registering it in v2 per req.Data.
func (m *UnlockedMigrationController) MigrateUnwrapped(ctx context.Context, opts *bind.TransactOptions, req *MigrateRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("unlockedmigrationcontroller: migrateUnwrapped: %w", err)
	}

	calldata, err := EncodeMigrateUnwrapped(req.From, req.Controller, req.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("unlockedmigrationcontroller: migrateUnwrapped: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, m.c, opts, req.Token, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("unlockedmigrationcontroller: migrateUnwrapped: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// MigrateWrapped sends the wrapped, unlocked v1 token of req.Data.Label from the NameWrapper req.Token to the controller, registering it in v2 per req.Data.
func (m *UnlockedMigrationController) MigrateWrapped(ctx context.Context, opts *bind.TransactOptions, req *MigrateRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("unlockedmigrationcontroller: migrateWrapped: %w", err)
	}

	calldata, err := EncodeMigrateWrapped(req.From, req.Controller, req.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("unlockedmigrationcontroller: migrateWrapped: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, m.c, opts, req.Token, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("unlockedmigrationcontroller: migrateWrapped: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// MigrateWrappedBatch migrates several wrapped, unlocked names in one NameWrapper batch transfer.
func (m *UnlockedMigrationController) MigrateWrappedBatch(ctx context.Context, opts *bind.TransactOptions, req *MigrateBatchRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("unlockedmigrationcontroller: migrateWrappedBatch: %w", err)
	}

	calldata, err := EncodeMigrateWrappedBatch(req.From, req.Controller, req.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("unlockedmigrationcontroller: migrateWrappedBatch: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, m.c, opts, req.Token, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("unlockedmigrationcontroller: migrateWrappedBatch: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
