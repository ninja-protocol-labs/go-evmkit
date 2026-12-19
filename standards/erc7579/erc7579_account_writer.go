package erc7579

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC7579AccountWriter = (*ERC7579AccountWriter)(nil)

// IERC7579AccountWriter is the write surface of IERC7579Account.
type IERC7579AccountWriter interface {
	Execute(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, error)
	ExecuteFromExecutor(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, error)
	InstallModule(ctx context.Context, opts *bind.TransactOptions, req *ModuleRequest) (core.Transaction, error)
	UninstallModule(ctx context.Context, opts *bind.TransactOptions, req *ModuleRequest) (core.Transaction, error)
}

// ERC7579AccountWriter implements IERC7579AccountWriter over a Client.
type ERC7579AccountWriter struct {
	c rpc.Client
}

// NewERC7579AccountWriter returns an ERC7579AccountWriter calling contracts via c.
func NewERC7579AccountWriter(c rpc.Client) *ERC7579AccountWriter {
	return &ERC7579AccountWriter{
		c: c,
	}
}

// Execute sends execute(mode, executionCalldata) for an EIP-7702 delegated sender acting on itself, while ERC-4337 callers put EncodeExecute in the UserOperation.
func (w *ERC7579AccountWriter) Execute(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7579: execute: %w", err)
	}

	calldata, err := EncodeExecute(req.Mode, req.ExecutionCalldata)
	if err != nil {
		return nil, fmt.Errorf("erc7579: execute: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc7579: execute: %w", MapRevertError(err))
	}
	return signed, nil
}

// ExecuteFromExecutor sends executeFromExecutor, which only an installed executor may call.
func (w *ERC7579AccountWriter) ExecuteFromExecutor(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7579: executeFromExecutor: %w", err)
	}

	calldata, err := EncodeExecuteFromExecutor(req.Mode, req.ExecutionCalldata)
	if err != nil {
		return nil, fmt.Errorf("erc7579: executeFromExecutor: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc7579: executeFromExecutor: %w", MapRevertError(err))
	}
	return signed, nil
}

// InstallModule sends installModule for an EIP-7702 delegated sender acting on itself, while ERC-4337 callers put EncodeInstallModule in the UserOperation.
func (w *ERC7579AccountWriter) InstallModule(ctx context.Context, opts *bind.TransactOptions, req *ModuleRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7579: installModule: %w", err)
	}

	calldata, err := EncodeInstallModule(req.ModuleTypeID, req.Module, req.Data)
	if err != nil {
		return nil, fmt.Errorf("erc7579: installModule: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc7579: installModule: %w", MapRevertError(err))
	}
	return signed, nil
}

// UninstallModule sends uninstallModule for an EIP-7702 delegated sender acting on itself, while ERC-4337 callers put EncodeUninstallModule in the UserOperation.
func (w *ERC7579AccountWriter) UninstallModule(ctx context.Context, opts *bind.TransactOptions, req *ModuleRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7579: uninstallModule: %w", err)
	}

	calldata, err := EncodeUninstallModule(req.ModuleTypeID, req.Module, req.Data)
	if err != nil {
		return nil, fmt.Errorf("erc7579: uninstallModule: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc7579: uninstallModule: %w", MapRevertError(err))
	}
	return signed, nil
}
