package permit2

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IAllowanceTransferReader = (*AllowanceTransferReader)(nil)

// IAllowanceTransferReader is the read surface of IAllowanceTransfer.
type IAllowanceTransferReader interface {
	Allowance(ctx context.Context, opts *bind.CallOptions, req *AllowanceRequest) (*PackedAllowance, error)
}

// AllowanceTransferReader implements IAllowanceTransferReader over a Client.
type AllowanceTransferReader struct {
	c rpc.Client
}

// NewAllowanceTransferReader returns an AllowanceTransferReader calling contracts via c.
func NewAllowanceTransferReader(c rpc.Client) *AllowanceTransferReader {
	return &AllowanceTransferReader{
		c: c,
	}
}

// Allowance returns req.Owner's allowance of req.Token for req.Spender.
func (r *AllowanceTransferReader) Allowance(ctx context.Context, opts *bind.CallOptions, req *AllowanceRequest) (*PackedAllowance, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permit2: allowance: %w", err)
	}

	calldata, err := EncodeAllowance(req.Owner, req.Token, req.Spender)
	if err != nil {
		return nil, fmt.Errorf("permit2: allowance: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permit2: allowance: %w", MapRevertError(err))
	}

	out, err := DecodeAllowance(data)
	if err != nil {
		return nil, fmt.Errorf("permit2: allowance: %w", err)
	}

	return out, nil
}
