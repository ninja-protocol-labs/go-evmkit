package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPositionManagerPermitWriter = (*PositionManagerPermitWriter)(nil)

// IPositionManagerPermitWriter is the write surface of IPositionManagerPermit.
type IPositionManagerPermitWriter interface {
	ERC721Permit(ctx context.Context, opts *bind.TransactOptions, req *ERC721PermitRequest) (core.Transaction, error)
	ERC721PermitForAll(ctx context.Context, opts *bind.TransactOptions, req *ERC721PermitForAllRequest) (core.Transaction, error)
	Permit2Permit(ctx context.Context, opts *bind.TransactOptions, req *Permit2PermitRequest) (core.Transaction, error)
	Permit2PermitBatch(ctx context.Context, opts *bind.TransactOptions, req *Permit2PermitBatchRequest) (core.Transaction, error)
}

// PositionManagerPermitWriter implements IPositionManagerPermitWriter over a Client.
type PositionManagerPermitWriter struct {
	c rpc.Client
}

// NewPositionManagerPermitWriter returns a PositionManagerPermitWriter calling contracts via c.
func NewPositionManagerPermitWriter(c rpc.Client) *PositionManagerPermitWriter {
	return &PositionManagerPermitWriter{
		c: c,
	}
}

// ERC721Permit sends permit(spender, tokenId, deadline, nonce, signature) on req.Contract, signed by opts.Signer.
func (w *PositionManagerPermitWriter) ERC721Permit(ctx context.Context, opts *bind.TransactOptions, req *ERC721PermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: erc721Permit: %w", err)
	}

	calldata, err := EncodeERC721Permit(req.Spender, req.TokenID, req.Deadline, req.Nonce, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: erc721Permit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: erc721Permit: %w", mapPositionManagerRevertError(err))
	}

	return signed, nil
}

// ERC721PermitForAll sends permitForAll(owner, operator, approved, deadline, nonce, signature) on req.Contract, signed by opts.Signer.
func (w *PositionManagerPermitWriter) ERC721PermitForAll(ctx context.Context, opts *bind.TransactOptions, req *ERC721PermitForAllRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: erc721PermitForAll: %w", err)
	}

	calldata, err := EncodeERC721PermitForAll(req.Owner, req.Operator, req.Approved, req.Deadline, req.Nonce, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: erc721PermitForAll: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: erc721PermitForAll: %w", mapPositionManagerRevertError(err))
	}

	return signed, nil
}

// Permit2Permit sends Permit2Forwarder.permit(owner, permitSingle, signature) on req.Contract, signed by opts.Signer.
func (w *PositionManagerPermitWriter) Permit2Permit(ctx context.Context, opts *bind.TransactOptions, req *Permit2PermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: permit2Permit: %w", err)
	}

	calldata, err := EncodePermit2Permit(req.Owner, req.PermitSingle, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: permit2Permit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: permit2Permit: %w", mapPositionManagerRevertError(err))
	}

	return signed, nil
}

// Permit2PermitBatch sends Permit2Forwarder.permitBatch(owner, permitBatch, signature) on req.Contract, signed by opts.Signer.
func (w *PositionManagerPermitWriter) Permit2PermitBatch(ctx context.Context, opts *bind.TransactOptions, req *Permit2PermitBatchRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: permit2PermitBatch: %w", err)
	}

	calldata, err := EncodePermit2PermitBatch(req.Owner, req.PermitBatch, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: permit2PermitBatch: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: permit2PermitBatch: %w", mapPositionManagerRevertError(err))
	}

	return signed, nil
}
