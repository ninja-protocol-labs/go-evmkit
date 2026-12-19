package erc1363

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC1363Reader = (*ERC1363Reader)(nil)

// IERC1363Reader is the read surface of IERC1363.
type IERC1363Reader interface {
	CallTransferAndCall(ctx context.Context, opts *bind.CallOptions, req *TransferAndCallRequest) (bool, error)
	CallTransferAndCallWithData(ctx context.Context, opts *bind.CallOptions, req *TransferAndCallWithDataRequest) (bool, error)
	CallTransferFromAndCall(ctx context.Context, opts *bind.CallOptions, req *TransferFromAndCallRequest) (bool, error)
	CallTransferFromAndCallWithData(ctx context.Context, opts *bind.CallOptions, req *TransferFromAndCallWithDataRequest) (bool, error)
	CallApproveAndCall(ctx context.Context, opts *bind.CallOptions, req *ApproveAndCallRequest) (bool, error)
	CallApproveAndCallWithData(ctx context.Context, opts *bind.CallOptions, req *ApproveAndCallWithDataRequest) (bool, error)
}

// ERC1363Reader implements IERC1363Reader over a Client.
type ERC1363Reader struct {
	c rpc.Client
}

// NewERC1363Reader returns an ERC1363Reader calling contracts via c.
func NewERC1363Reader(c rpc.Client) *ERC1363Reader {
	return &ERC1363Reader{
		c: c,
	}
}

// CallTransferAndCall simulates TransferAndCall via eth_call, returning the bool it would return or the mapped revert.
func (r *ERC1363Reader) CallTransferAndCall(ctx context.Context, opts *bind.CallOptions, req *TransferAndCallRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc1363: callTransferAndCall: %w", err)
	}

	calldata, err := EncodeTransferAndCall(req.To, req.Amount)
	if err != nil {
		return false, fmt.Errorf("erc1363: callTransferAndCall: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC1363Reader) CallTransferAndCallWithData(ctx context.Context, opts *bind.CallOptions, req *TransferAndCallWithDataRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc1363: callTransferAndCallWithData: %w", err)
	}

	calldata, err := EncodeTransferAndCallWithData(req.To, req.Amount, req.Data)
	if err != nil {
		return false, fmt.Errorf("erc1363: callTransferAndCallWithData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC1363Reader) CallTransferFromAndCall(ctx context.Context, opts *bind.CallOptions, req *TransferFromAndCallRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc1363: callTransferFromAndCall: %w", err)
	}

	calldata, err := EncodeTransferFromAndCall(req.From, req.To, req.Amount)
	if err != nil {
		return false, fmt.Errorf("erc1363: callTransferFromAndCall: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC1363Reader) CallTransferFromAndCallWithData(ctx context.Context, opts *bind.CallOptions, req *TransferFromAndCallWithDataRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc1363: callTransferFromAndCallWithData: %w", err)
	}

	calldata, err := EncodeTransferFromAndCallWithData(req.From, req.To, req.Amount, req.Data)
	if err != nil {
		return false, fmt.Errorf("erc1363: callTransferFromAndCallWithData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC1363Reader) CallApproveAndCall(ctx context.Context, opts *bind.CallOptions, req *ApproveAndCallRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc1363: callApproveAndCall: %w", err)
	}

	calldata, err := EncodeApproveAndCall(req.Spender, req.Amount)
	if err != nil {
		return false, fmt.Errorf("erc1363: callApproveAndCall: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC1363Reader) CallApproveAndCallWithData(ctx context.Context, opts *bind.CallOptions, req *ApproveAndCallWithDataRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc1363: callApproveAndCallWithData: %w", err)
	}

	calldata, err := EncodeApproveAndCallWithData(req.Spender, req.Amount, req.Data)
	if err != nil {
		return false, fmt.Errorf("erc1363: callApproveAndCallWithData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc1363: callApproveAndCallWithData: %w", MapRevertError(err))
	}

	out, err := DecodeApproveAndCallWithData(data)
	if err != nil {
		return false, fmt.Errorf("erc1363: callApproveAndCallWithData: %w", err)
	}

	return out, nil
}
