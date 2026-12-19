package calibur

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ICaliburWriter = (*CaliburWriter)(nil)

// ICaliburWriter is the write surface of ICalibur.
type ICaliburWriter interface {
	ExecuteSigned(ctx context.Context, opts *bind.TransactOptions, req *ExecuteSignedRequest) (core.Transaction, error)
}

// CaliburWriter implements ICaliburWriter over a Client.
type CaliburWriter struct {
	c rpc.Client
}

// NewCaliburWriter returns a CaliburWriter calling contracts via c.
func NewCaliburWriter(c rpc.Client) *CaliburWriter {
	return &CaliburWriter{
		c: c,
	}
}

// ExecuteSigned sends execute(signedBatchedCall, wrappedSignature) to req.Account from opts' signer, the fee payer.
func (w *CaliburWriter) ExecuteSigned(ctx context.Context, opts *bind.TransactOptions, req *ExecuteSignedRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("calibur: executeSigned: %w", err)
	}

	calldata, err := EncodeExecuteSigned(req.SignedBatchedCall, req.WrappedSignature)
	if err != nil {
		return nil, fmt.Errorf("calibur: executeSigned: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Account, calldata)
	if err != nil {
		return signed, fmt.Errorf("calibur: executeSigned: %w", MapRevertError(err))
	}
	return signed, nil
}
