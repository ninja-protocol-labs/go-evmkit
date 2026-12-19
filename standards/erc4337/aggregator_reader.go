package erc4337

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IAggregatorReader = (*AggregatorReader)(nil)

// IAggregatorReader is the read surface of IAggregator.
type IAggregatorReader interface {
	ValidateSignatures(ctx context.Context, opts *bind.CallOptions, req *ValidateSignaturesRequest) error
	ValidateUserOpSignature(ctx context.Context, opts *bind.CallOptions, req *ValidateUserOpSignatureRequest) ([]byte, error)
	AggregateSignatures(ctx context.Context, opts *bind.CallOptions, req *AggregateSignaturesRequest) ([]byte, error)
}

// AggregatorReader implements IAggregatorReader over a Client.
type AggregatorReader struct {
	c rpc.Client
}

// NewAggregatorReader returns an AggregatorReader calling contracts via c.
func NewAggregatorReader(c rpc.Client) *AggregatorReader {
	return &AggregatorReader{
		c: c,
	}
}

// ValidateSignatures returns nil when req.Signature is a valid aggregate of req.UserOps and reverts on a mismatch.
func (r *AggregatorReader) ValidateSignatures(ctx context.Context, opts *bind.CallOptions, req *ValidateSignaturesRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc4337: validateSignatures: %w", err)
	}

	calldata, err := EncodeValidateSignatures(req.UserOps, req.Signature)
	if err != nil {
		return fmt.Errorf("erc4337: validateSignatures: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc4337: validateSignatures: %w", MapRevertError(err))
	}
	return nil
}

// ValidateUserOpSignature checks req.UserOp's own signature and returns the value to put in its signature field for handleAggregatedOps.
func (r *AggregatorReader) ValidateUserOpSignature(ctx context.Context, opts *bind.CallOptions, req *ValidateUserOpSignatureRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: validateUserOpSignature: %w", err)
	}

	calldata, err := EncodeValidateUserOpSignature(req.UserOp)
	if err != nil {
		return nil, fmt.Errorf("erc4337: validateUserOpSignature: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4337: validateUserOpSignature: %w", MapRevertError(err))
	}

	sig, err := DecodeValidateUserOpSignature(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: validateUserOpSignature: %w", err)
	}
	return sig, nil
}

// AggregateSignatures returns the aggregated signature of req.UserOps, the UserOpsPerAggregator signature.
func (r *AggregatorReader) AggregateSignatures(ctx context.Context, opts *bind.CallOptions, req *AggregateSignaturesRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: aggregateSignatures: %w", err)
	}

	calldata, err := EncodeAggregateSignatures(req.UserOps)
	if err != nil {
		return nil, fmt.Errorf("erc4337: aggregateSignatures: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4337: aggregateSignatures: %w", MapRevertError(err))
	}

	sig, err := DecodeAggregateSignatures(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: aggregateSignatures: %w", err)
	}
	return sig, nil
}
