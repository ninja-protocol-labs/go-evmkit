// Package erc7579 is a client for ERC-7579 modular smart accounts and their modules, with mode and execution encoders; errors follow OpenZeppelin v5.7.0 AccountERC7579 (solidity/).
package erc7579

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// IERC7579Account is implemented by *ERC7579; ERC-1271 is required and ERC-165 optional for accounts.
type IERC7579Account interface {
	erc165.IERC165
	erc1271.IERC1271

	AccountID(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (string, error)
	SupportsExecutionMode(ctx context.Context, opts *bind.CallOptions, req *SupportsExecutionModeRequest) (bool, error)
	SupportsModule(ctx context.Context, opts *bind.CallOptions, req *ModuleTypeRequest) (bool, error)
	IsModuleInstalled(ctx context.Context, opts *bind.CallOptions, req *ModuleRequest) (bool, error)
	CallExecute(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) error
	CallExecuteFromExecutor(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) ([][]byte, error)
	CallInstallModule(ctx context.Context, opts *bind.CallOptions, req *ModuleRequest) error
	CallUninstallModule(ctx context.Context, opts *bind.CallOptions, req *ModuleRequest) error

	Execute(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, *types.Hash, error)
	ExecuteFromExecutor(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, *types.Hash, error)
	InstallModule(ctx context.Context, opts *bind.TransactOptions, req *ModuleRequest) (core.Transaction, *types.Hash, error)
	UninstallModule(ctx context.Context, opts *bind.TransactOptions, req *ModuleRequest) (core.Transaction, *types.Hash, error)
}

// IERC7579Module is implemented by *ERC7579; onInstall, validateUserOp and the hook calls are only simulated since the account makes them.
type IERC7579Module interface {
	IsModuleType(ctx context.Context, opts *bind.CallOptions, req *ModuleTypeRequest) (bool, error)
	IsValidSignatureWithSender(ctx context.Context, opts *bind.CallOptions, req *IsValidSignatureWithSenderRequest) (bool, error)
	CallOnInstall(ctx context.Context, opts *bind.CallOptions, req *ModuleDataRequest) error
	CallOnUninstall(ctx context.Context, opts *bind.CallOptions, req *ModuleDataRequest) error
	CallValidateUserOp(ctx context.Context, opts *bind.CallOptions, req *ValidateUserOpRequest) (*big.Int, error)
	CallPreCheck(ctx context.Context, opts *bind.CallOptions, req *PreCheckRequest) ([]byte, error)
	CallPostCheck(ctx context.Context, opts *bind.CallOptions, req *ModuleDataRequest) error
}

var (
	_ IERC7579Account = (*ERC7579)(nil)
	_ IERC7579Module  = (*ERC7579)(nil)
)

// ERC7579 calls any ERC-7579 account or module over a Client; it holds no address.
type ERC7579 struct {
	*erc165.ERC165
	*erc1271.ERC1271
	c rpc.Client
}

// New returns an ERC7579 calling accounts and modules via cli.
func New(cli rpc.Client) *ERC7579 {
	return &ERC7579{
		ERC165:  erc165.New(cli),
		ERC1271: erc1271.New(cli),
		c:       cli,
	}
}

// AccountID returns req.Contract's vendorname.accountname.semver.
func (e *ERC7579) AccountID(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("erc7579: accountId: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeAccountID())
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
func (e *ERC7579) SupportsExecutionMode(ctx context.Context, opts *bind.CallOptions, req *SupportsExecutionModeRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc7579: supportsExecutionMode: %w", err)
	}

	calldata, err := EncodeSupportsExecutionMode(req.Mode)
	if err != nil {
		return false, fmt.Errorf("erc7579: supportsExecutionMode: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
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
func (e *ERC7579) SupportsModule(ctx context.Context, opts *bind.CallOptions, req *ModuleTypeRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc7579: supportsModule: %w", err)
	}

	calldata, err := EncodeSupportsModule(req.ModuleTypeID)
	if err != nil {
		return false, fmt.Errorf("erc7579: supportsModule: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc7579: supportsModule: %w", MapRevertError(err))
	}

	ok, err := DecodeBool(data)
	if err != nil {
		return false, fmt.Errorf("erc7579: supportsModule: %w", err)
	}
	return ok, nil
}

// IsModuleInstalled reports whether req.Module is installed as req.ModuleTypeID; req.Data is the additionalContext, e.g. a fallback selector.
func (e *ERC7579) IsModuleInstalled(ctx context.Context, opts *bind.CallOptions, req *ModuleRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc7579: isModuleInstalled: %w", err)
	}

	calldata, err := EncodeIsModuleInstalled(req.ModuleTypeID, req.Module, req.Data)
	if err != nil {
		return false, fmt.Errorf("erc7579: isModuleInstalled: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc7579: isModuleInstalled: %w", MapRevertError(err))
	}

	ok, err := DecodeBool(data)
	if err != nil {
		return false, fmt.Errorf("erc7579: isModuleInstalled: %w", err)
	}
	return ok, nil
}

// CallExecute simulates execute(mode, executionCalldata); accounts gate it, so set opts.From to the account or its EntryPoint.
func (e *ERC7579) CallExecute(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc7579: callExecute: %w", err)
	}

	calldata, err := EncodeExecute(req.Mode, req.ExecutionCalldata)
	if err != nil {
		return fmt.Errorf("erc7579: callExecute: %w", err)
	}

	if _, err := bind.Call(ctx, e.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc7579: callExecute: %w", MapRevertError(err))
	}
	return nil
}

// CallExecuteFromExecutor simulates executeFromExecutor with opts.From as the executor and returns each execution's returnData.
func (e *ERC7579) CallExecuteFromExecutor(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) ([][]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7579: callExecuteFromExecutor: %w", err)
	}

	calldata, err := EncodeExecuteFromExecutor(req.Mode, req.ExecutionCalldata)
	if err != nil {
		return nil, fmt.Errorf("erc7579: callExecuteFromExecutor: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7579: callExecuteFromExecutor: %w", MapRevertError(err))
	}

	returnData, err := DecodeExecuteFromExecutor(data)
	if err != nil {
		return nil, fmt.Errorf("erc7579: callExecuteFromExecutor: %w", err)
	}
	return returnData, nil
}

// CallInstallModule simulates installModule; accounts gate it, so set opts.From to the account or its EntryPoint.
func (e *ERC7579) CallInstallModule(ctx context.Context, opts *bind.CallOptions, req *ModuleRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc7579: callInstallModule: %w", err)
	}

	calldata, err := EncodeInstallModule(req.ModuleTypeID, req.Module, req.Data)
	if err != nil {
		return fmt.Errorf("erc7579: callInstallModule: %w", err)
	}

	if _, err := bind.Call(ctx, e.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc7579: callInstallModule: %w", MapRevertError(err))
	}
	return nil
}

// CallUninstallModule simulates uninstallModule; accounts gate it, so set opts.From to the account or its EntryPoint.
func (e *ERC7579) CallUninstallModule(ctx context.Context, opts *bind.CallOptions, req *ModuleRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc7579: callUninstallModule: %w", err)
	}

	calldata, err := EncodeUninstallModule(req.ModuleTypeID, req.Module, req.Data)
	if err != nil {
		return fmt.Errorf("erc7579: callUninstallModule: %w", err)
	}

	if _, err := bind.Call(ctx, e.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc7579: callUninstallModule: %w", MapRevertError(err))
	}
	return nil
}

// Execute sends execute(mode, executionCalldata), for an EIP-7702 delegated sender acting on itself; through ERC-4337, put EncodeExecute in the UserOperation.
func (e *ERC7579) Execute(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc7579: execute: %w", err)
	}

	calldata, err := EncodeExecute(req.Mode, req.ExecutionCalldata)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7579: execute: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc7579: execute: %w", MapRevertError(err))
	}
	return signed, hash, nil
}

// ExecuteFromExecutor sends executeFromExecutor, which only an installed executor may call.
func (e *ERC7579) ExecuteFromExecutor(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc7579: executeFromExecutor: %w", err)
	}

	calldata, err := EncodeExecuteFromExecutor(req.Mode, req.ExecutionCalldata)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7579: executeFromExecutor: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc7579: executeFromExecutor: %w", MapRevertError(err))
	}
	return signed, hash, nil
}

// InstallModule sends installModule, for an EIP-7702 delegated sender acting on itself; through ERC-4337, put EncodeInstallModule in the UserOperation.
func (e *ERC7579) InstallModule(ctx context.Context, opts *bind.TransactOptions, req *ModuleRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc7579: installModule: %w", err)
	}

	calldata, err := EncodeInstallModule(req.ModuleTypeID, req.Module, req.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7579: installModule: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc7579: installModule: %w", MapRevertError(err))
	}
	return signed, hash, nil
}

// UninstallModule sends uninstallModule, for an EIP-7702 delegated sender acting on itself; through ERC-4337, put EncodeUninstallModule in the UserOperation.
func (e *ERC7579) UninstallModule(ctx context.Context, opts *bind.TransactOptions, req *ModuleRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc7579: uninstallModule: %w", err)
	}

	calldata, err := EncodeUninstallModule(req.ModuleTypeID, req.Module, req.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7579: uninstallModule: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc7579: uninstallModule: %w", MapRevertError(err))
	}
	return signed, hash, nil
}

// IsModuleType reports whether module req.Contract is of type req.ModuleTypeID.
func (e *ERC7579) IsModuleType(ctx context.Context, opts *bind.CallOptions, req *ModuleTypeRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc7579: isModuleType: %w", err)
	}

	calldata, err := EncodeIsModuleType(req.ModuleTypeID)
	if err != nil {
		return false, fmt.Errorf("erc7579: isModuleType: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc7579: isModuleType: %w", MapRevertError(err))
	}

	ok, err := DecodeBool(data)
	if err != nil {
		return false, fmt.Errorf("erc7579: isModuleType: %w", err)
	}
	return ok, nil
}

// IsValidSignatureWithSender reports whether validator req.Contract returns the ERC-1271 magic value; set opts.From to the account it validates for.
func (e *ERC7579) IsValidSignatureWithSender(ctx context.Context, opts *bind.CallOptions, req *IsValidSignatureWithSenderRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc7579: isValidSignatureWithSender: %w", err)
	}

	calldata, err := EncodeIsValidSignatureWithSender(req.Sender, req.Hash, req.Signature)
	if err != nil {
		return false, fmt.Errorf("erc7579: isValidSignatureWithSender: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc7579: isValidSignatureWithSender: %w", MapRevertError(err))
	}

	magic, err := DecodeIsValidSignatureWithSender(data)
	if err != nil {
		return false, fmt.Errorf("erc7579: isValidSignatureWithSender: %w", err)
	}
	return magic == erc1271.MagicValue, nil
}

// CallOnInstall simulates onInstall(data) with opts.From as the installing account.
func (e *ERC7579) CallOnInstall(ctx context.Context, opts *bind.CallOptions, req *ModuleDataRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc7579: callOnInstall: %w", err)
	}

	calldata, err := EncodeOnInstall(req.Data)
	if err != nil {
		return fmt.Errorf("erc7579: callOnInstall: %w", err)
	}

	if _, err := bind.Call(ctx, e.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc7579: callOnInstall: %w", MapRevertError(err))
	}
	return nil
}

// CallOnUninstall simulates onUninstall(data) with opts.From as the uninstalling account.
func (e *ERC7579) CallOnUninstall(ctx context.Context, opts *bind.CallOptions, req *ModuleDataRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc7579: callOnUninstall: %w", err)
	}

	calldata, err := EncodeOnUninstall(req.Data)
	if err != nil {
		return fmt.Errorf("erc7579: callOnUninstall: %w", err)
	}

	if _, err := bind.Call(ctx, e.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc7579: callOnUninstall: %w", MapRevertError(err))
	}
	return nil
}

// CallValidateUserOp simulates validateUserOp with opts.From as the account and returns its validationData.
func (e *ERC7579) CallValidateUserOp(ctx context.Context, opts *bind.CallOptions, req *ValidateUserOpRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7579: callValidateUserOp: %w", err)
	}

	calldata, err := EncodeValidateUserOp(req.UserOp, req.UserOpHash)
	if err != nil {
		return nil, fmt.Errorf("erc7579: callValidateUserOp: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7579: callValidateUserOp: %w", MapRevertError(err))
	}

	validationData, err := DecodeValidateUserOp(data)
	if err != nil {
		return nil, fmt.Errorf("erc7579: callValidateUserOp: %w", err)
	}
	return validationData, nil
}

// CallPreCheck simulates preCheck with opts.From as the account and returns the hookData it would pass to postCheck.
func (e *ERC7579) CallPreCheck(ctx context.Context, opts *bind.CallOptions, req *PreCheckRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7579: callPreCheck: %w", err)
	}

	calldata, err := EncodePreCheck(req.MsgSender, req.Value, req.MsgData)
	if err != nil {
		return nil, fmt.Errorf("erc7579: callPreCheck: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7579: callPreCheck: %w", MapRevertError(err))
	}

	hookData, err := DecodePreCheck(data)
	if err != nil {
		return nil, fmt.Errorf("erc7579: callPreCheck: %w", err)
	}
	return hookData, nil
}

// CallPostCheck simulates postCheck(hookData) with opts.From as the account.
func (e *ERC7579) CallPostCheck(ctx context.Context, opts *bind.CallOptions, req *ModuleDataRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc7579: callPostCheck: %w", err)
	}

	calldata, err := EncodePostCheck(req.Data)
	if err != nil {
		return fmt.Errorf("erc7579: callPostCheck: %w", err)
	}

	if _, err := bind.Call(ctx, e.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc7579: callPostCheck: %w", MapRevertError(err))
	}
	return nil
}
