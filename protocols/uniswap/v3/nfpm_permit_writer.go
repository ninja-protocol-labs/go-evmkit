package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ INFPMPermitWriter = (*NFPMPermitWriter)(nil)

// INFPMPermitWriter is the write surface of INFPMPermit.
type INFPMPermitWriter interface {
	Permit(ctx context.Context, opts *bind.TransactOptions, req *PermitRequest) (core.Transaction, error)
}

// NFPMPermitWriter implements INFPMPermitWriter over a Client.
type NFPMPermitWriter struct {
	c rpc.Client
}

// NewNFPMPermitWriter returns a NFPMPermitWriter calling contracts via c.
func NewNFPMPermitWriter(c rpc.Client) *NFPMPermitWriter {
	return &NFPMPermitWriter{
		c: c,
	}
}

// Permit approves req.Spender for req.TokenID with the owner's EIP-712 signature req.Sig, signed by opts.Signer.
func (w *NFPMPermitWriter) Permit(ctx context.Context, opts *bind.TransactOptions, req *PermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: permit: %w", err)
	}

	calldata, err := EncodeNFTPermit(req.Spender, req.TokenID, req.Deadline, req.Sig)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: permit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: permit: %w", mapNFPMRevertError(err))
	}

	return signed, nil
}
