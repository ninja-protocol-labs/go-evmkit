package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPositionManagerUnorderedNonceWriter = (*PositionManagerUnorderedNonceWriter)(nil)

// IPositionManagerUnorderedNonceWriter is the write surface of IPositionManagerUnorderedNonce.
type IPositionManagerUnorderedNonceWriter interface {
	RevokeNonce(ctx context.Context, opts *bind.TransactOptions, req *RevokeNonceRequest) (core.Transaction, error)
}

// PositionManagerUnorderedNonceWriter implements IPositionManagerUnorderedNonceWriter over a Client.
type PositionManagerUnorderedNonceWriter struct {
	c rpc.Client
}

// NewPositionManagerUnorderedNonceWriter returns a PositionManagerUnorderedNonceWriter calling contracts via c.
func NewPositionManagerUnorderedNonceWriter(c rpc.Client) *PositionManagerUnorderedNonceWriter {
	return &PositionManagerUnorderedNonceWriter{
		c: c,
	}
}

// RevokeNonce sends revokeNonce(nonce) on req.Contract, signed by opts.Signer.
func (w *PositionManagerUnorderedNonceWriter) RevokeNonce(ctx context.Context, opts *bind.TransactOptions, req *RevokeNonceRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: revokeNonce: %w", err)
	}

	calldata, err := EncodeRevokeNonce(req.Nonce)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: revokeNonce: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: revokeNonce: %w", mapPositionManagerRevertError(err))
	}

	return signed, nil
}
