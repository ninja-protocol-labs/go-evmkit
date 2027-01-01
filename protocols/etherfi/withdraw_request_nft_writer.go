package etherfi

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IWithdrawRequestNFTWriter = (*WithdrawRequestNFTWriter)(nil)

// IWithdrawRequestNFTWriter is the write surface of IWithdrawRequestNFT.
type IWithdrawRequestNFTWriter interface {
	ClaimWithdraw(ctx context.Context, opts *bind.TransactOptions, req *ClaimWithdrawRequest) (core.Transaction, error)
	BatchClaimWithdraw(ctx context.Context, opts *bind.TransactOptions, req *BatchClaimWithdrawRequest) (core.Transaction, error)
}

// WithdrawRequestNFTWriter implements IWithdrawRequestNFTWriter over a Client.
type WithdrawRequestNFTWriter struct {
	c rpc.Client
}

// NewWithdrawRequestNFTWriter returns a WithdrawRequestNFTWriter calling contracts via c.
func NewWithdrawRequestNFTWriter(c rpc.Client) *WithdrawRequestNFTWriter {
	return &WithdrawRequestNFTWriter{
		c: c,
	}
}

// ClaimWithdraw burns finalized request req.RequestID and pays its claimable ETH to the NFT owner, whoever sends it.
func (w *WithdrawRequestNFTWriter) ClaimWithdraw(ctx context.Context, opts *bind.TransactOptions, req *ClaimWithdrawRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: claimWithdraw: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("etherfi: claimWithdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimWithdraw(req.RequestID)
	if err != nil {
		return nil, fmt.Errorf("etherfi: claimWithdraw: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("etherfi: claimWithdraw: %w", MapRevertError(err))
	}

	return signed, nil
}

// BatchClaimWithdraw claims every request in req.RequestIDs like ClaimWithdraw, reverting all if one fails.
func (w *WithdrawRequestNFTWriter) BatchClaimWithdraw(ctx context.Context, opts *bind.TransactOptions, req *BatchClaimWithdrawRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: batchClaimWithdraw: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("etherfi: batchClaimWithdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBatchClaimWithdraw(req.RequestIDs)
	if err != nil {
		return nil, fmt.Errorf("etherfi: batchClaimWithdraw: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("etherfi: batchClaimWithdraw: %w", MapRevertError(err))
	}

	return signed, nil
}
