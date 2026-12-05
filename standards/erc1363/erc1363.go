// Package erc1363 is a client for ERC-1363 payable tokens, mirroring IERC1363.sol; the ERC-20 and ERC-165 surfaces are promoted from an
// embedded *erc20.ERC20 and *erc165.ERC165. Each *AndCall reverts unless the receiver or spender is a contract that accepts the callback.
package erc1363

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

// IERC1363 mirrors IERC1363.sol, embedding erc20 and erc165 since ERC-1363 requires ERC-20 and ERC-165; the WithData methods are the bytes overloads.
type IERC1363 interface {
	erc20.IERC20Metadata
	erc165.IERC165

	CallTransferAndCall(ctx context.Context, opts *bind.CallOptions, req *TransferAndCallRequest) (bool, error)
	CallTransferAndCallWithData(ctx context.Context, opts *bind.CallOptions, req *TransferAndCallWithDataRequest) (bool, error)
	CallTransferFromAndCall(ctx context.Context, opts *bind.CallOptions, req *TransferFromAndCallRequest) (bool, error)
	CallTransferFromAndCallWithData(ctx context.Context, opts *bind.CallOptions, req *TransferFromAndCallWithDataRequest) (bool, error)
	CallApproveAndCall(ctx context.Context, opts *bind.CallOptions, req *ApproveAndCallRequest) (bool, error)
	CallApproveAndCallWithData(ctx context.Context, opts *bind.CallOptions, req *ApproveAndCallWithDataRequest) (bool, error)

	TransferAndCall(ctx context.Context, opts *bind.TransactOptions, req *TransferAndCallRequest) (core.Transaction, *types.Hash, error)
	TransferAndCallWithData(ctx context.Context, opts *bind.TransactOptions, req *TransferAndCallWithDataRequest) (core.Transaction, *types.Hash, error)
	TransferFromAndCall(ctx context.Context, opts *bind.TransactOptions, req *TransferFromAndCallRequest) (core.Transaction, *types.Hash, error)
	TransferFromAndCallWithData(ctx context.Context, opts *bind.TransactOptions, req *TransferFromAndCallWithDataRequest) (core.Transaction, *types.Hash, error)
	ApproveAndCall(ctx context.Context, opts *bind.TransactOptions, req *ApproveAndCallRequest) (core.Transaction, *types.Hash, error)
	ApproveAndCallWithData(ctx context.Context, opts *bind.TransactOptions, req *ApproveAndCallWithDataRequest) (core.Transaction, *types.Hash, error)
}

var _ IERC1363 = (*ERC1363)(nil)

// ERC1363 calls any ERC-1363 token over a Client; it holds no contract address.
type ERC1363 struct {
	*erc20.ERC20
	*erc165.ERC165

	c rpc.Client
}

// New returns an ERC1363 calling tokens via cli.
func New(cli rpc.Client) *ERC1363 {
	return &ERC1363{
		ERC20:  erc20.New(cli),
		ERC165: erc165.New(cli),
		c:      cli,
	}
}

// CallTransferAndCall simulates TransferAndCall via eth_call, returning the bool it would return or the mapped revert.
func (e *ERC1363) CallTransferAndCall(ctx context.Context, opts *bind.CallOptions, req *TransferAndCallRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc1363: callTransferAndCall: %w", err)
	}

	calldata, err := EncodeTransferAndCall(req.To, req.Amount)
	if err != nil {
		return false, fmt.Errorf("erc1363: callTransferAndCall: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc1363: callTransferAndCall: %w", MapRevertError(err))
	}

	out, err := DecodeTransferAndCall(data)
	if err != nil {
		return false, fmt.Errorf("erc1363: callTransferAndCall: %w", err)
	}

	return out, nil
}

// CallTransferAndCallWithData simulates TransferAndCallWithData via eth_call, returning the bool it would return or the mapped revert.
func (e *ERC1363) CallTransferAndCallWithData(ctx context.Context, opts *bind.CallOptions, req *TransferAndCallWithDataRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc1363: callTransferAndCallWithData: %w", err)
	}

	calldata, err := EncodeTransferAndCallWithData(req.To, req.Amount, req.Data)
	if err != nil {
		return false, fmt.Errorf("erc1363: callTransferAndCallWithData: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc1363: callTransferAndCallWithData: %w", MapRevertError(err))
	}

	out, err := DecodeTransferAndCallWithData(data)
	if err != nil {
		return false, fmt.Errorf("erc1363: callTransferAndCallWithData: %w", err)
	}

	return out, nil
}

// CallTransferFromAndCall simulates TransferFromAndCall via eth_call, returning the bool it would return or the mapped revert.
func (e *ERC1363) CallTransferFromAndCall(ctx context.Context, opts *bind.CallOptions, req *TransferFromAndCallRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc1363: callTransferFromAndCall: %w", err)
	}

	calldata, err := EncodeTransferFromAndCall(req.From, req.To, req.Amount)
	if err != nil {
		return false, fmt.Errorf("erc1363: callTransferFromAndCall: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc1363: callTransferFromAndCall: %w", MapRevertError(err))
	}

	out, err := DecodeTransferFromAndCall(data)
	if err != nil {
		return false, fmt.Errorf("erc1363: callTransferFromAndCall: %w", err)
	}

	return out, nil
}

// CallTransferFromAndCallWithData simulates TransferFromAndCallWithData via eth_call, returning the bool it would return or the mapped revert.
func (e *ERC1363) CallTransferFromAndCallWithData(ctx context.Context, opts *bind.CallOptions, req *TransferFromAndCallWithDataRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc1363: callTransferFromAndCallWithData: %w", err)
	}

	calldata, err := EncodeTransferFromAndCallWithData(req.From, req.To, req.Amount, req.Data)
	if err != nil {
		return false, fmt.Errorf("erc1363: callTransferFromAndCallWithData: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc1363: callTransferFromAndCallWithData: %w", MapRevertError(err))
	}

	out, err := DecodeTransferFromAndCallWithData(data)
	if err != nil {
		return false, fmt.Errorf("erc1363: callTransferFromAndCallWithData: %w", err)
	}

	return out, nil
}

// CallApproveAndCall simulates ApproveAndCall via eth_call, returning the bool it would return or the mapped revert.
func (e *ERC1363) CallApproveAndCall(ctx context.Context, opts *bind.CallOptions, req *ApproveAndCallRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc1363: callApproveAndCall: %w", err)
	}

	calldata, err := EncodeApproveAndCall(req.Spender, req.Amount)
	if err != nil {
		return false, fmt.Errorf("erc1363: callApproveAndCall: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc1363: callApproveAndCall: %w", MapRevertError(err))
	}

	out, err := DecodeApproveAndCall(data)
	if err != nil {
		return false, fmt.Errorf("erc1363: callApproveAndCall: %w", err)
	}

	return out, nil
}

// CallApproveAndCallWithData simulates ApproveAndCallWithData via eth_call, returning the bool it would return or the mapped revert.
func (e *ERC1363) CallApproveAndCallWithData(ctx context.Context, opts *bind.CallOptions, req *ApproveAndCallWithDataRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc1363: callApproveAndCallWithData: %w", err)
	}

	calldata, err := EncodeApproveAndCallWithData(req.Spender, req.Amount, req.Data)
	if err != nil {
		return false, fmt.Errorf("erc1363: callApproveAndCallWithData: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc1363: callApproveAndCallWithData: %w", MapRevertError(err))
	}

	out, err := DecodeApproveAndCallWithData(data)
	if err != nil {
		return false, fmt.Errorf("erc1363: callApproveAndCallWithData: %w", err)
	}

	return out, nil
}

// TransferAndCall transfers req.Amount to req.To, then calls its onTransferReceived with empty data.
func (e *ERC1363) TransferAndCall(ctx context.Context, opts *bind.TransactOptions, req *TransferAndCallRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc1363: transferAndCall: %w", err)
	}

	calldata, err := EncodeTransferAndCall(req.To, req.Amount)
	if err != nil {
		return nil, nil, fmt.Errorf("erc1363: transferAndCall: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc1363: transferAndCall: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// TransferAndCallWithData transfers req.Amount to req.To, then calls its onTransferReceived with req.Data.
func (e *ERC1363) TransferAndCallWithData(ctx context.Context, opts *bind.TransactOptions, req *TransferAndCallWithDataRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc1363: transferAndCallWithData: %w", err)
	}

	calldata, err := EncodeTransferAndCallWithData(req.To, req.Amount, req.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("erc1363: transferAndCallWithData: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc1363: transferAndCallWithData: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// TransferFromAndCall moves req.Amount from req.From to req.To on the sender's allowance, then calls req.To's onTransferReceived with empty data.
func (e *ERC1363) TransferFromAndCall(ctx context.Context, opts *bind.TransactOptions, req *TransferFromAndCallRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc1363: transferFromAndCall: %w", err)
	}

	calldata, err := EncodeTransferFromAndCall(req.From, req.To, req.Amount)
	if err != nil {
		return nil, nil, fmt.Errorf("erc1363: transferFromAndCall: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc1363: transferFromAndCall: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// TransferFromAndCallWithData moves req.Amount from req.From to req.To on the sender's allowance, then calls req.To's onTransferReceived with req.Data.
func (e *ERC1363) TransferFromAndCallWithData(ctx context.Context, opts *bind.TransactOptions, req *TransferFromAndCallWithDataRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc1363: transferFromAndCallWithData: %w", err)
	}

	calldata, err := EncodeTransferFromAndCallWithData(req.From, req.To, req.Amount, req.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("erc1363: transferFromAndCallWithData: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc1363: transferFromAndCallWithData: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// ApproveAndCall sets req.Spender's allowance to req.Amount, then calls its onApprovalReceived with empty data.
func (e *ERC1363) ApproveAndCall(ctx context.Context, opts *bind.TransactOptions, req *ApproveAndCallRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc1363: approveAndCall: %w", err)
	}

	calldata, err := EncodeApproveAndCall(req.Spender, req.Amount)
	if err != nil {
		return nil, nil, fmt.Errorf("erc1363: approveAndCall: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc1363: approveAndCall: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// ApproveAndCallWithData sets req.Spender's allowance to req.Amount, then calls its onApprovalReceived with req.Data.
func (e *ERC1363) ApproveAndCallWithData(ctx context.Context, opts *bind.TransactOptions, req *ApproveAndCallWithDataRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc1363: approveAndCallWithData: %w", err)
	}

	calldata, err := EncodeApproveAndCallWithData(req.Spender, req.Amount, req.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("erc1363: approveAndCallWithData: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc1363: approveAndCallWithData: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
