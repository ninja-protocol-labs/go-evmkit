package permit2

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ISignatureTransferWriter = (*SignatureTransferWriter)(nil)

// ISignatureTransferWriter is the write surface of ISignatureTransfer.
type ISignatureTransferWriter interface {
	PermitTransferFrom(ctx context.Context, opts *bind.TransactOptions, req *PermitTransferFromRequest) (core.Transaction, error)
	PermitWitnessTransferFrom(ctx context.Context, opts *bind.TransactOptions, req *PermitWitnessTransferFromRequest) (core.Transaction, error)
	PermitTransferFromBatch(ctx context.Context, opts *bind.TransactOptions, req *PermitTransferFromBatchRequest) (core.Transaction, error)
	PermitWitnessTransferFromBatch(ctx context.Context, opts *bind.TransactOptions, req *PermitWitnessTransferFromBatchRequest) (core.Transaction, error)
	InvalidateUnorderedNonces(ctx context.Context, opts *bind.TransactOptions, req *InvalidateUnorderedNoncesRequest) (core.Transaction, error)
}

// SignatureTransferWriter implements ISignatureTransferWriter over a Client.
type SignatureTransferWriter struct {
	c rpc.Client
}

// NewSignatureTransferWriter returns a SignatureTransferWriter calling contracts via c.
func NewSignatureTransferWriter(c rpc.Client) *SignatureTransferWriter {
	return &SignatureTransferWriter{
		c: c,
	}
}

// PermitTransferFrom sends permitTransferFrom(permit, transferDetails, owner, signature) on req.Contract, signed by opts.Signer as the spender the owner signed for.
func (w *SignatureTransferWriter) PermitTransferFrom(ctx context.Context, opts *bind.TransactOptions, req *PermitTransferFromRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permit2: permitTransferFrom: %w", err)
	}

	calldata, err := EncodePermitTransferFrom(req.Permit, req.TransferDetails, req.Owner, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("permit2: permitTransferFrom: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permit2: permitTransferFrom: %w", MapRevertError(err))
	}

	return signed, nil
}

// PermitWitnessTransferFrom sends permitWitnessTransferFrom(permit, transferDetails, owner, witness, witnessTypeString, signature) on req.Contract, signed by opts.Signer as the spender.
func (w *SignatureTransferWriter) PermitWitnessTransferFrom(ctx context.Context, opts *bind.TransactOptions, req *PermitWitnessTransferFromRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permit2: permitWitnessTransferFrom: %w", err)
	}

	calldata, err := EncodePermitWitnessTransferFrom(req.Permit, req.TransferDetails, req.Owner, req.Witness, req.WitnessTypeString, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("permit2: permitWitnessTransferFrom: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permit2: permitWitnessTransferFrom: %w", MapRevertError(err))
	}

	return signed, nil
}

// PermitTransferFromBatch sends the batch permitTransferFrom(permit, transferDetails, owner, signature) on req.Contract, signed by opts.Signer as the spender.
func (w *SignatureTransferWriter) PermitTransferFromBatch(ctx context.Context, opts *bind.TransactOptions, req *PermitTransferFromBatchRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permit2: permitTransferFromBatch: %w", err)
	}

	calldata, err := EncodePermitTransferFromBatch(req.Permit, req.TransferDetails, req.Owner, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("permit2: permitTransferFromBatch: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permit2: permitTransferFromBatch: %w", MapRevertError(err))
	}

	return signed, nil
}

// PermitWitnessTransferFromBatch sends the batch permitWitnessTransferFrom(...) on req.Contract, signed by opts.Signer as the spender.
func (w *SignatureTransferWriter) PermitWitnessTransferFromBatch(ctx context.Context, opts *bind.TransactOptions, req *PermitWitnessTransferFromBatchRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permit2: permitWitnessTransferFromBatch: %w", err)
	}

	calldata, err := EncodePermitWitnessTransferFromBatch(req.Permit, req.TransferDetails, req.Owner, req.Witness, req.WitnessTypeString, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("permit2: permitWitnessTransferFromBatch: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permit2: permitWitnessTransferFromBatch: %w", MapRevertError(err))
	}

	return signed, nil
}

// InvalidateUnorderedNonces sends invalidateUnorderedNonces(wordPos, mask) on req.Contract, signed by opts.Signer as the owner.
func (w *SignatureTransferWriter) InvalidateUnorderedNonces(ctx context.Context, opts *bind.TransactOptions, req *InvalidateUnorderedNoncesRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permit2: invalidateUnorderedNonces: %w", err)
	}

	calldata, err := EncodeInvalidateUnorderedNonces(req.WordPos, req.Mask)
	if err != nil {
		return nil, fmt.Errorf("permit2: invalidateUnorderedNonces: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permit2: invalidateUnorderedNonces: %w", MapRevertError(err))
	}

	return signed, nil
}
