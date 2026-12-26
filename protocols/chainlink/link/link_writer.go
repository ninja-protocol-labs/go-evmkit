package link

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ILinkTokenWriter = (*LinkTokenWriter)(nil)

// ILinkTokenWriter is the ERC-677 write surface of ILinkToken.
type ILinkTokenWriter interface {
	TransferAndCall(ctx context.Context, opts *bind.TransactOptions, req *TransferAndCallRequest) (core.Transaction, error)
}

// LinkTokenWriter implements ILinkTokenWriter over a Client.
type LinkTokenWriter struct {
	c rpc.Client
}

// NewLinkTokenWriter returns a LinkTokenWriter calling tokens via c.
func NewLinkTokenWriter(c rpc.Client) *LinkTokenWriter {
	return &LinkTokenWriter{
		c: c,
	}
}

// TransferAndCall transfers req.Amount to req.To and, when req.To has code, calls its onTokenTransfer(sender, amount, req.Data), reverting if it does not accept.
func (w *LinkTokenWriter) TransferAndCall(ctx context.Context, opts *bind.TransactOptions, req *TransferAndCallRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("link: transferAndCall: %w", err)
	}
	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("link: transferAndCall: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeTransferAndCall(req.To, req.Amount, req.Data)
	if err != nil {
		return nil, fmt.Errorf("link: transferAndCall: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("link: transferAndCall: %w", MapRevertError(err))
	}

	return signed, nil
}
