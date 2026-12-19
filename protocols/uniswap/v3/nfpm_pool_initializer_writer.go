package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ INFPMPoolInitializerWriter = (*NFPMPoolInitializerWriter)(nil)

// INFPMPoolInitializerWriter is the write surface of INFPMPoolInitializer.
type INFPMPoolInitializerWriter interface {
	CreateAndInitializePoolIfNecessary(ctx context.Context, opts *bind.TransactOptions, req *CreateAndInitializePoolIfNecessaryRequest) (core.Transaction, error)
}

// NFPMPoolInitializerWriter implements INFPMPoolInitializerWriter over a Client.
type NFPMPoolInitializerWriter struct {
	c rpc.Client
}

// NewNFPMPoolInitializerWriter returns a NFPMPoolInitializerWriter calling contracts via c.
func NewNFPMPoolInitializerWriter(c rpc.Client) *NFPMPoolInitializerWriter {
	return &NFPMPoolInitializerWriter{
		c: c,
	}
}

// CreateAndInitializePoolIfNecessary creates and initializes the (Token0, Token1, Fee) pool unless it already exists, signed by opts.Signer.
func (w *NFPMPoolInitializerWriter) CreateAndInitializePoolIfNecessary(ctx context.Context, opts *bind.TransactOptions, req *CreateAndInitializePoolIfNecessaryRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: createAndInitializePoolIfNecessary: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: createAndInitializePoolIfNecessary: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeCreateAndInitializePoolIfNecessary(req.Token0, req.Token1, req.Fee, req.SqrtPriceX96)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: createAndInitializePoolIfNecessary: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: createAndInitializePoolIfNecessary: %w", mapNFPMRevertError(err))
	}

	return signed, nil
}
