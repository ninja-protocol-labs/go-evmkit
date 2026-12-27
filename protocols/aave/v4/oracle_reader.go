package v4

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IAaveOracleReader = (*AaveOracleReader)(nil)

// IAaveOracleReader is the read surface of IAaveOracle.
type IAaveOracleReader interface {
	GetDecimals(ctx context.Context, opts *bind.CallOptions, req *OracleRequest) (uint8, error)
	GetSpoke(ctx context.Context, opts *bind.CallOptions, req *OracleRequest) (*types.Address, error)
	GetReservePrice(ctx context.Context, opts *bind.CallOptions, req *OracleReserveRequest) (*big.Int, error)
	GetReserveSource(ctx context.Context, opts *bind.CallOptions, req *OracleReserveRequest) (*types.Address, error)
	GetReservesPrices(ctx context.Context, opts *bind.CallOptions, req *GetReservesPricesRequest) ([]*big.Int, error)
}

// AaveOracleReader implements IAaveOracleReader over a Client.
type AaveOracleReader struct {
	c rpc.Client
}

// NewAaveOracleReader returns a AaveOracleReader calling contracts via c.
func NewAaveOracleReader(c rpc.Client) *AaveOracleReader {
	return &AaveOracleReader{
		c: c,
	}
}

// GetDecimals returns the decimals of every price req.Contract reports.
func (r *AaveOracleReader) GetDecimals(ctx context.Context, opts *bind.CallOptions, req *OracleRequest) (uint8, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("aavev4: decimals: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeOracleDecimals())
	if err != nil {
		return 0, fmt.Errorf("aavev4: decimals: %w", MapRevertError(err))
	}

	out, err := DecodeOracleDecimals(data)
	if err != nil {
		return 0, fmt.Errorf("aavev4: decimals: %w", err)
	}

	return out, nil
}

// GetSpoke returns the Spoke whose reserve IDs req.Contract prices.
func (r *AaveOracleReader) GetSpoke(ctx context.Context, opts *bind.CallOptions, req *OracleRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: spoke: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeOracleSpoke())
	if err != nil {
		return nil, fmt.Errorf("aavev4: spoke: %w", MapRevertError(err))
	}

	out, err := DecodeOracleSpoke(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: spoke: %w", err)
	}

	return out, nil
}

// GetReservePrice returns the USD price of reserve req.ReserveID, reverting with ErrInvalidSource or ErrInvalidPrice.
func (r *AaveOracleReader) GetReservePrice(ctx context.Context, opts *bind.CallOptions, req *OracleReserveRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getReservePrice: %w", err)
	}

	calldata, err := EncodeGetReservePrice(req.ReserveID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReservePrice: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReservePrice: %w", MapRevertError(err))
	}

	out, err := DecodeGetReservePrice(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReservePrice: %w", err)
	}

	return out, nil
}

// GetReserveSource returns the price feed of reserve req.ReserveID, the zero address if unset.
func (r *AaveOracleReader) GetReserveSource(ctx context.Context, opts *bind.CallOptions, req *OracleReserveRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getReserveSource: %w", err)
	}

	calldata, err := EncodeGetReserveSource(req.ReserveID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveSource: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveSource: %w", MapRevertError(err))
	}

	out, err := DecodeGetReserveSource(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveSource: %w", err)
	}

	return out, nil
}

// GetReservesPrices returns the USD prices of req.ReserveIDs in order.
func (r *AaveOracleReader) GetReservesPrices(ctx context.Context, opts *bind.CallOptions, req *GetReservesPricesRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getReservesPrices: %w", err)
	}

	calldata, err := EncodeGetReservesPrices(req.ReserveIDs)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReservesPrices: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReservesPrices: %w", MapRevertError(err))
	}

	out, err := DecodeGetReservesPrices(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReservesPrices: %w", err)
	}
	if len(out) != len(req.ReserveIDs) {
		return nil, fmt.Errorf("aavev4: getReservesPrices: %w: %d prices for %d reserves", rpc.ErrInvalidResponse, len(out), len(req.ReserveIDs))
	}

	return out, nil
}
