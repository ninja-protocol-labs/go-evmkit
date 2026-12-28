package ccip

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IOffRampWriter = (*OffRampWriter)(nil)

// IOffRampWriter manually executes messages on an OffRamp, which anyone may do once verifier results exist.
type IOffRampWriter interface {
	Execute(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, error)
}

// OffRampWriter signs and sends OffRamp transactions over a Client.
type OffRampWriter struct {
	c rpc.Client
}

func NewOffRampWriter(c rpc.Client) *OffRampWriter {
	return &OffRampWriter{
		c: c,
	}
}

// Execute sends execute for req.EncodedMessage with the verifier results the CCVs produced (not the CCIPMessageSent verifierBlobs); a successful receipt only means the outer call ran, so read the message's state from ExtractExecutionStateChanges or GetExecutionState.
func (w *OffRampWriter) Execute(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: execute: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("ccip: execute: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeExecute(req.EncodedMessage, req.CCVs, req.VerifierResults, req.GasLimitOverride)
	if err != nil {
		return nil, fmt.Errorf("ccip: execute: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("ccip: execute: %w", MapRevertError(err))
	}

	return signed, nil
}
