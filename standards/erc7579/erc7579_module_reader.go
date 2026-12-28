package erc7579

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
)

var _ IERC7579ModuleReader = (*ERC7579ModuleReader)(nil)

// IERC7579ModuleReader is the read surface of IERC7579Module.
type IERC7579ModuleReader interface {
	IsModuleType(ctx context.Context, opts *bind.CallOptions, req *ModuleTypeRequest) (bool, error)
	IsValidSignatureWithSender(ctx context.Context, opts *bind.CallOptions, req *IsValidSignatureWithSenderRequest) (bool, error)
	CallOnInstall(ctx context.Context, opts *bind.CallOptions, req *ModuleDataRequest) error
	CallOnUninstall(ctx context.Context, opts *bind.CallOptions, req *ModuleDataRequest) error
	CallValidateUserOp(ctx context.Context, opts *bind.CallOptions, req *ValidateUserOpRequest) (*big.Int, error)
	CallPreCheck(ctx context.Context, opts *bind.CallOptions, req *PreCheckRequest) ([]byte, error)
	CallPostCheck(ctx context.Context, opts *bind.CallOptions, req *ModuleDataRequest) error
}

// ERC7579ModuleReader implements IERC7579ModuleReader over a Client.
type ERC7579ModuleReader struct {
	c rpc.Client
}

// NewERC7579ModuleReader returns an ERC7579ModuleReader calling contracts via c.
func NewERC7579ModuleReader(c rpc.Client) *ERC7579ModuleReader {
	return &ERC7579ModuleReader{
		c: c,
	}
}

// IsModuleType reports whether module req.Contract is of type req.ModuleTypeID.
func (r *ERC7579ModuleReader) IsModuleType(ctx context.Context, opts *bind.CallOptions, req *ModuleTypeRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc7579: isModuleType: %w", err)
	}

	calldata, err := EncodeIsModuleType(req.ModuleTypeID)
	if err != nil {
		return false, fmt.Errorf("erc7579: isModuleType: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc7579: isModuleType: %w", MapRevertError(err))
	}

	ok, err := DecodeBool(data)
	if err != nil {
		return false, fmt.Errorf("erc7579: isModuleType: %w", err)
	}
	return ok, nil
}

// IsValidSignatureWithSender reports whether validator req.Contract returns the ERC-1271 magic value, and opts.From must be the account it validates for.
func (r *ERC7579ModuleReader) IsValidSignatureWithSender(ctx context.Context, opts *bind.CallOptions, req *IsValidSignatureWithSenderRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc7579: isValidSignatureWithSender: %w", err)
	}

	calldata, err := EncodeIsValidSignatureWithSender(req.Sender, req.Hash, req.Signature)
	if err != nil {
		return false, fmt.Errorf("erc7579: isValidSignatureWithSender: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc7579: isValidSignatureWithSender: %w", MapRevertError(err))
	}

	magic, err := DecodeIsValidSignatureWithSender(data)
	if err != nil {
		return false, fmt.Errorf("erc7579: isValidSignatureWithSender: %w", err)
	}
	return magic == erc1271.MagicValue(), nil
}

// CallOnInstall simulates onInstall(data) with opts.From as the installing account.
func (r *ERC7579ModuleReader) CallOnInstall(ctx context.Context, opts *bind.CallOptions, req *ModuleDataRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc7579: callOnInstall: %w", err)
	}

	calldata, err := EncodeOnInstall(req.Data)
	if err != nil {
		return fmt.Errorf("erc7579: callOnInstall: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc7579: callOnInstall: %w", MapRevertError(err))
	}
	return nil
}

// CallOnUninstall simulates onUninstall(data) with opts.From as the uninstalling account.
func (r *ERC7579ModuleReader) CallOnUninstall(ctx context.Context, opts *bind.CallOptions, req *ModuleDataRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc7579: callOnUninstall: %w", err)
	}

	calldata, err := EncodeOnUninstall(req.Data)
	if err != nil {
		return fmt.Errorf("erc7579: callOnUninstall: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc7579: callOnUninstall: %w", MapRevertError(err))
	}
	return nil
}

// CallValidateUserOp simulates validateUserOp with opts.From as the account and returns its validationData.
func (r *ERC7579ModuleReader) CallValidateUserOp(ctx context.Context, opts *bind.CallOptions, req *ValidateUserOpRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7579: callValidateUserOp: %w", err)
	}

	calldata, err := EncodeValidateUserOp(req.UserOp, req.UserOpHash)
	if err != nil {
		return nil, fmt.Errorf("erc7579: callValidateUserOp: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC7579ModuleReader) CallPreCheck(ctx context.Context, opts *bind.CallOptions, req *PreCheckRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7579: callPreCheck: %w", err)
	}

	calldata, err := EncodePreCheck(req.MsgSender, req.Value, req.MsgData)
	if err != nil {
		return nil, fmt.Errorf("erc7579: callPreCheck: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC7579ModuleReader) CallPostCheck(ctx context.Context, opts *bind.CallOptions, req *ModuleDataRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc7579: callPostCheck: %w", err)
	}

	calldata, err := EncodePostCheck(req.Data)
	if err != nil {
		return fmt.Errorf("erc7579: callPostCheck: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc7579: callPostCheck: %w", MapRevertError(err))
	}
	return nil
}
