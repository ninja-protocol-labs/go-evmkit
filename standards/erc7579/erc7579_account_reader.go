package erc7579

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC7579AccountReader = (*ERC7579AccountReader)(nil)

// IERC7579AccountReader is the read surface of IERC7579Account.
type IERC7579AccountReader interface {
	AccountID(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (string, error)
	SupportsExecutionMode(ctx context.Context, opts *bind.CallOptions, req *SupportsExecutionModeRequest) (bool, error)
	SupportsModule(ctx context.Context, opts *bind.CallOptions, req *ModuleTypeRequest) (bool, error)
	IsModuleInstalled(ctx context.Context, opts *bind.CallOptions, req *ModuleRequest) (bool, error)
	CallExecute(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) error
	CallExecuteFromExecutor(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) ([][]byte, error)
	CallInstallModule(ctx context.Context, opts *bind.CallOptions, req *ModuleRequest) error
	CallUninstallModule(ctx context.Context, opts *bind.CallOptions, req *ModuleRequest) error
}

// ERC7579AccountReader implements IERC7579AccountReader over a Client.
type ERC7579AccountReader struct {
	c rpc.Client
}

// NewERC7579AccountReader returns an ERC7579AccountReader calling contracts via c.
func NewERC7579AccountReader(c rpc.Client) *ERC7579AccountReader {
	return &ERC7579AccountReader{
		c: c,
	}
}

// AccountID returns req.Contract's vendorname.accountname.semver.
func (r *ERC7579AccountReader) AccountID(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("erc7579: accountId: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeAccountID())
	if err != nil {
		return "", fmt.Errorf("erc7579: accountId: %w", MapRevertError(err))
	}

	id, err := DecodeAccountID(data)
	if err != nil {
		return "", fmt.Errorf("erc7579: accountId: %w", err)
	}
	return id, nil
}

// SupportsExecutionMode reports whether req.Contract executes req.Mode.
func (r *ERC7579AccountReader) SupportsExecutionMode(ctx context.Context, opts *bind.CallOptions, req *SupportsExecutionModeRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc7579: supportsExecutionMode: %w", err)
	}

	calldata, err := EncodeSupportsExecutionMode(req.Mode)
	if err != nil {
		return false, fmt.Errorf("erc7579: supportsExecutionMode: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc7579: supportsExecutionMode: %w", MapRevertError(err))
	}

	ok, err := DecodeBool(data)
	if err != nil {
		return false, fmt.Errorf("erc7579: supportsExecutionMode: %w", err)
	}
	return ok, nil
}

// SupportsModule reports whether req.Contract accepts modules of req.ModuleTypeID.
func (r *ERC7579AccountReader) SupportsModule(ctx context.Context, opts *bind.CallOptions, req *ModuleTypeRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc7579: supportsModule: %w", err)
	}

	calldata, err := EncodeSupportsModule(req.ModuleTypeID)
	if err != nil {
		return false, fmt.Errorf("erc7579: supportsModule: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc7579: supportsModule: %w", MapRevertError(err))
	}

	ok, err := DecodeBool(data)
	if err != nil {
		return false, fmt.Errorf("erc7579: supportsModule: %w", err)
	}
	return ok, nil
}

// IsModuleInstalled reports whether req.Module is installed as req.ModuleTypeID, with req.Data as the additionalContext (e.g. a fallback selector).
func (r *ERC7579AccountReader) IsModuleInstalled(ctx context.Context, opts *bind.CallOptions, req *ModuleRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc7579: isModuleInstalled: %w", err)
	}

	calldata, err := EncodeIsModuleInstalled(req.ModuleTypeID, req.Module, req.Data)
	if err != nil {
		return false, fmt.Errorf("erc7579: isModuleInstalled: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc7579: isModuleInstalled: %w", MapRevertError(err))
	}

	ok, err := DecodeBool(data)
	if err != nil {
		return false, fmt.Errorf("erc7579: isModuleInstalled: %w", err)
	}
	return ok, nil
}

// CallExecute simulates execute(mode, executionCalldata), which accounts gate, so set opts.From to the account or its EntryPoint.
func (r *ERC7579AccountReader) CallExecute(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc7579: callExecute: %w", err)
	}

	calldata, err := EncodeExecute(req.Mode, req.ExecutionCalldata)
	if err != nil {
		return fmt.Errorf("erc7579: callExecute: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc7579: callExecute: %w", MapRevertError(err))
	}
	return nil
}

// CallExecuteFromExecutor simulates executeFromExecutor with opts.From as the executor and returns each execution's returnData.
func (r *ERC7579AccountReader) CallExecuteFromExecutor(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) ([][]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7579: callExecuteFromExecutor: %w", err)
	}

	calldata, err := EncodeExecuteFromExecutor(req.Mode, req.ExecutionCalldata)
	if err != nil {
		return nil, fmt.Errorf("erc7579: callExecuteFromExecutor: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7579: callExecuteFromExecutor: %w", MapRevertError(err))
	}

	returnData, err := DecodeExecuteFromExecutor(data)
	if err != nil {
		return nil, fmt.Errorf("erc7579: callExecuteFromExecutor: %w", err)
	}
	return returnData, nil
}

// CallInstallModule simulates installModule, which accounts gate, so set opts.From to the account or its EntryPoint.
func (r *ERC7579AccountReader) CallInstallModule(ctx context.Context, opts *bind.CallOptions, req *ModuleRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc7579: callInstallModule: %w", err)
	}

	calldata, err := EncodeInstallModule(req.ModuleTypeID, req.Module, req.Data)
	if err != nil {
		return fmt.Errorf("erc7579: callInstallModule: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc7579: callInstallModule: %w", MapRevertError(err))
	}
	return nil
}

// CallUninstallModule simulates uninstallModule, which accounts gate, so set opts.From to the account or its EntryPoint.
func (r *ERC7579AccountReader) CallUninstallModule(ctx context.Context, opts *bind.CallOptions, req *ModuleRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc7579: callUninstallModule: %w", err)
	}

	calldata, err := EncodeUninstallModule(req.ModuleTypeID, req.Module, req.Data)
	if err != nil {
		return fmt.Errorf("erc7579: callUninstallModule: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc7579: callUninstallModule: %w", MapRevertError(err))
	}
	return nil
}
