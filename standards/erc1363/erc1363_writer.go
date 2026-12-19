package erc1363

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC1363Writer = (*ERC1363Writer)(nil)

// IERC1363Writer is the write surface of IERC1363.
type IERC1363Writer interface {
	TransferAndCall(ctx context.Context, opts *bind.TransactOptions, req *TransferAndCallRequest) (core.Transaction, error)
	TransferAndCallWithData(ctx context.Context, opts *bind.TransactOptions, req *TransferAndCallWithDataRequest) (core.Transaction, error)
	TransferFromAndCall(ctx context.Context, opts *bind.TransactOptions, req *TransferFromAndCallRequest) (core.Transaction, error)
	TransferFromAndCallWithData(ctx context.Context, opts *bind.TransactOptions, req *TransferFromAndCallWithDataRequest) (core.Transaction, error)
	ApproveAndCall(ctx context.Context, opts *bind.TransactOptions, req *ApproveAndCallRequest) (core.Transaction, error)
	ApproveAndCallWithData(ctx context.Context, opts *bind.TransactOptions, req *ApproveAndCallWithDataRequest) (core.Transaction, error)
}

// ERC1363Writer implements IERC1363Writer over a Client.
type ERC1363Writer struct {
	c rpc.Client
}

// NewERC1363Writer returns an ERC1363Writer calling contracts via c.
func NewERC1363Writer(c rpc.Client) *ERC1363Writer {
	return &ERC1363Writer{
		c: c,
	}
}

// TransferAndCall transfers req.Amount to req.To, then calls its onTransferReceived with empty data.
func (w *ERC1363Writer) TransferAndCall(ctx context.Context, opts *bind.TransactOptions, req *TransferAndCallRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1363: transferAndCall: %w", err)
	}

	calldata, err := EncodeTransferAndCall(req.To, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("erc1363: transferAndCall: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc1363: transferAndCall: %w", MapRevertError(err))
	}

	return signed, nil
}

// TransferAndCallWithData transfers req.Amount to req.To, then calls its onTransferReceived with req.Data.
func (w *ERC1363Writer) TransferAndCallWithData(ctx context.Context, opts *bind.TransactOptions, req *TransferAndCallWithDataRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1363: transferAndCallWithData: %w", err)
	}

	calldata, err := EncodeTransferAndCallWithData(req.To, req.Amount, req.Data)
	if err != nil {
		return nil, fmt.Errorf("erc1363: transferAndCallWithData: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc1363: transferAndCallWithData: %w", MapRevertError(err))
	}

	return signed, nil
}

// TransferFromAndCall moves req.Amount from req.From to req.To on the sender's allowance, then calls req.To's onTransferReceived with empty data.
func (w *ERC1363Writer) TransferFromAndCall(ctx context.Context, opts *bind.TransactOptions, req *TransferFromAndCallRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1363: transferFromAndCall: %w", err)
	}

	calldata, err := EncodeTransferFromAndCall(req.From, req.To, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("erc1363: transferFromAndCall: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc1363: transferFromAndCall: %w", MapRevertError(err))
	}

	return signed, nil
}

// TransferFromAndCallWithData moves req.Amount from req.From to req.To on the sender's allowance, then calls req.To's onTransferReceived with req.Data.
func (w *ERC1363Writer) TransferFromAndCallWithData(ctx context.Context, opts *bind.TransactOptions, req *TransferFromAndCallWithDataRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1363: transferFromAndCallWithData: %w", err)
	}

	calldata, err := EncodeTransferFromAndCallWithData(req.From, req.To, req.Amount, req.Data)
	if err != nil {
		return nil, fmt.Errorf("erc1363: transferFromAndCallWithData: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc1363: transferFromAndCallWithData: %w", MapRevertError(err))
	}

	return signed, nil
}

// ApproveAndCall sets req.Spender's allowance to req.Amount, then calls its onApprovalReceived with empty data.
func (w *ERC1363Writer) ApproveAndCall(ctx context.Context, opts *bind.TransactOptions, req *ApproveAndCallRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1363: approveAndCall: %w", err)
	}

	calldata, err := EncodeApproveAndCall(req.Spender, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("erc1363: approveAndCall: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc1363: approveAndCall: %w", MapRevertError(err))
	}

	return signed, nil
}

// ApproveAndCallWithData sets req.Spender's allowance to req.Amount, then calls its onApprovalReceived with req.Data.
func (w *ERC1363Writer) ApproveAndCallWithData(ctx context.Context, opts *bind.TransactOptions, req *ApproveAndCallWithDataRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1363: approveAndCallWithData: %w", err)
	}

	calldata, err := EncodeApproveAndCallWithData(req.Spender, req.Amount, req.Data)
	if err != nil {
		return nil, fmt.Errorf("erc1363: approveAndCallWithData: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc1363: approveAndCallWithData: %w", MapRevertError(err))
	}

	return signed, nil
}
