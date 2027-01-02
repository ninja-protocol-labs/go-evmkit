package gsm

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRegistryReader = (*RegistryReader)(nil)

// IRegistryReader is the GsmRegistry read surface.
type IRegistryReader interface {
	GsmList(ctx context.Context, opts *bind.CallOptions, req *RegistryRequest) ([]types.Address, error)
	GsmListLength(ctx context.Context, opts *bind.CallOptions, req *RegistryRequest) (*big.Int, error)
	GsmAtIndex(ctx context.Context, opts *bind.CallOptions, req *GsmAtIndexRequest) (*types.Address, error)
}

// RegistryReader implements IRegistryReader over a Client.
type RegistryReader struct {
	c rpc.Client
}

// NewRegistryReader returns a RegistryReader calling contracts via c.
func NewRegistryReader(c rpc.Client) *RegistryReader {
	return &RegistryReader{
		c: c,
	}
}

// GsmList returns every GSM the registry lists.
func (r *RegistryReader) GsmList(ctx context.Context, opts *bind.CallOptions, req *RegistryRequest) ([]types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: gsmList: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGsmList())
	if err != nil {
		return nil, fmt.Errorf("gsm: gsmList: %w", MapRevertError(err))
	}

	out, err := DecodeGsmList(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: gsmList: %w", err)
	}

	return out, nil
}

// GsmListLength returns how many GSMs the registry lists.
func (r *RegistryReader) GsmListLength(ctx context.Context, opts *bind.CallOptions, req *RegistryRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: gsmListLength: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGsmListLength())
	if err != nil {
		return nil, fmt.Errorf("gsm: gsmListLength: %w", MapRevertError(err))
	}

	out, err := DecodeGsmListLength(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: gsmListLength: %w", err)
	}

	return out, nil
}

// GsmAtIndex returns the GSM at req.Index, reverting with ErrInvalidIndex past the end.
func (r *RegistryReader) GsmAtIndex(ctx context.Context, opts *bind.CallOptions, req *GsmAtIndexRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gsm: gsmAtIndex: %w", err)
	}

	calldata, err := EncodeGsmAtIndex(req.Index)
	if err != nil {
		return nil, fmt.Errorf("gsm: gsmAtIndex: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("gsm: gsmAtIndex: %w", MapRevertError(err))
	}

	out, err := DecodeGsmAtIndex(data)
	if err != nil {
		return nil, fmt.Errorf("gsm: gsmAtIndex: %w", err)
	}

	return out, nil
}
