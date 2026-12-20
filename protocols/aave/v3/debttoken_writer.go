package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IVariableDebtTokenWriter = (*VariableDebtTokenWriter)(nil)

// IVariableDebtTokenWriter is the write surface of IVariableDebtToken.
type IVariableDebtTokenWriter interface {
	ApproveDelegation(ctx context.Context, opts *bind.TransactOptions, req *ApproveDelegationRequest) (core.Transaction, error)
	RenounceDelegation(ctx context.Context, opts *bind.TransactOptions, req *RenounceDelegationRequest) (core.Transaction, error)
	DelegationWithSig(ctx context.Context, opts *bind.TransactOptions, req *DelegationWithSigRequest) (core.Transaction, error)
}

// VariableDebtTokenWriter implements IVariableDebtTokenWriter over a Client.
type VariableDebtTokenWriter struct {
	c rpc.Client
}

// NewVariableDebtTokenWriter returns a VariableDebtTokenWriter calling contracts via c.
func NewVariableDebtTokenWriter(c rpc.Client) *VariableDebtTokenWriter {
	return &VariableDebtTokenWriter{
		c: c,
	}
}

// ApproveDelegation sends approveDelegation on req.Contract, setting what req.Delegatee may borrow on opts.Signer's credit.
func (w *VariableDebtTokenWriter) ApproveDelegation(ctx context.Context, opts *bind.TransactOptions, req *ApproveDelegationRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: approveDelegation: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev3: approveDelegation: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeApproveDelegation(req.Delegatee, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev3: approveDelegation: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: approveDelegation: %w", MapRevertError(err))
	}

	return signed, nil
}

// RenounceDelegation sends renounceDelegation on req.Contract, zeroing what req.Delegator lets opts.Signer borrow, and debt tokens before v3.6 lack it.
func (w *VariableDebtTokenWriter) RenounceDelegation(ctx context.Context, opts *bind.TransactOptions, req *RenounceDelegationRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: renounceDelegation: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev3: renounceDelegation: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRenounceDelegation(req.Delegator)
	if err != nil {
		return nil, fmt.Errorf("aavev3: renounceDelegation: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: renounceDelegation: %w", MapRevertError(err))
	}

	return signed, nil
}

// DelegationWithSig relays delegationWithSig on req.Contract from opts.Signer, with req.Signature signed by req.Delegator.
func (w *VariableDebtTokenWriter) DelegationWithSig(ctx context.Context, opts *bind.TransactOptions, req *DelegationWithSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: delegationWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev3: delegationWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeDelegationWithSig(req.Delegator, req.Delegatee, req.Amount, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev3: delegationWithSig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: delegationWithSig: %w", MapRevertError(err))
	}

	return signed, nil
}
