package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPoolAddressesProviderReader = (*PoolAddressesProviderReader)(nil)

// IPoolAddressesProviderReader is the read surface of IPoolAddressesProvider.
type IPoolAddressesProviderReader interface {
	GetMarketID(ctx context.Context, opts *bind.CallOptions, req *AddressesProviderRequest) (string, error)
	GetAddress(ctx context.Context, opts *bind.CallOptions, req *GetAddressRequest) (*types.Address, error)
	GetPool(ctx context.Context, opts *bind.CallOptions, req *AddressesProviderRequest) (*types.Address, error)
	GetPoolConfigurator(ctx context.Context, opts *bind.CallOptions, req *AddressesProviderRequest) (*types.Address, error)
	GetPriceOracle(ctx context.Context, opts *bind.CallOptions, req *AddressesProviderRequest) (*types.Address, error)
	GetACLManager(ctx context.Context, opts *bind.CallOptions, req *AddressesProviderRequest) (*types.Address, error)
	GetACLAdmin(ctx context.Context, opts *bind.CallOptions, req *AddressesProviderRequest) (*types.Address, error)
	GetPriceOracleSentinel(ctx context.Context, opts *bind.CallOptions, req *AddressesProviderRequest) (*types.Address, error)
	GetPoolDataProvider(ctx context.Context, opts *bind.CallOptions, req *AddressesProviderRequest) (*types.Address, error)
}

// PoolAddressesProviderReader implements IPoolAddressesProviderReader over a Client.
type PoolAddressesProviderReader struct {
	c rpc.Client
}

// NewPoolAddressesProviderReader returns a PoolAddressesProviderReader calling contracts via c.
func NewPoolAddressesProviderReader(c rpc.Client) *PoolAddressesProviderReader {
	return &PoolAddressesProviderReader{
		c: c,
	}
}

// GetMarketID returns req.Contract's market identifier, such as "Aave Ethereum Market".
func (r *PoolAddressesProviderReader) GetMarketID(ctx context.Context, opts *bind.CallOptions, req *AddressesProviderRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("aavev3: getMarketID: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetMarketID())
	if err != nil {
		return "", fmt.Errorf("aavev3: getMarketID: %w", MapRevertError(err))
	}

	out, err := DecodeGetMarketID(data)
	if err != nil {
		return "", fmt.Errorf("aavev3: getMarketID: %w", err)
	}

	return out, nil
}

// GetAddress returns the address req.Contract registers under req.ID, the zero address when unset.
func (r *PoolAddressesProviderReader) GetAddress(ctx context.Context, opts *bind.CallOptions, req *GetAddressRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getAddress: %w", err)
	}

	calldata, err := EncodeGetAddress(req.ID)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getAddress: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getAddress: %w", MapRevertError(err))
	}

	out, err := DecodeGetAddress(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getAddress: %w", err)
	}

	return out, nil
}

// GetPool returns the Pool proxy users call registered on req.Contract.
func (r *PoolAddressesProviderReader) GetPool(ctx context.Context, opts *bind.CallOptions, req *AddressesProviderRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getPool: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetPool())
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPool: %w", MapRevertError(err))
	}

	out, err := DecodeGetPool(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPool: %w", err)
	}

	return out, nil
}

// GetPoolConfigurator returns the PoolConfigurator proxy registered on req.Contract.
func (r *PoolAddressesProviderReader) GetPoolConfigurator(ctx context.Context, opts *bind.CallOptions, req *AddressesProviderRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getPoolConfigurator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetPoolConfigurator())
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPoolConfigurator: %w", MapRevertError(err))
	}

	out, err := DecodeGetPoolConfigurator(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPoolConfigurator: %w", err)
	}

	return out, nil
}

// GetPriceOracle returns the AaveOracle registered on req.Contract.
func (r *PoolAddressesProviderReader) GetPriceOracle(ctx context.Context, opts *bind.CallOptions, req *AddressesProviderRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getPriceOracle: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetPriceOracle())
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPriceOracle: %w", MapRevertError(err))
	}

	out, err := DecodeGetPriceOracle(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPriceOracle: %w", err)
	}

	return out, nil
}

// GetACLManager returns the ACLManager registered on req.Contract.
func (r *PoolAddressesProviderReader) GetACLManager(ctx context.Context, opts *bind.CallOptions, req *AddressesProviderRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getACLManager: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetACLManager())
	if err != nil {
		return nil, fmt.Errorf("aavev3: getACLManager: %w", MapRevertError(err))
	}

	out, err := DecodeGetACLManager(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getACLManager: %w", err)
	}

	return out, nil
}

// GetACLAdmin returns the ACL admin registered on req.Contract.
func (r *PoolAddressesProviderReader) GetACLAdmin(ctx context.Context, opts *bind.CallOptions, req *AddressesProviderRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getACLAdmin: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetACLAdmin())
	if err != nil {
		return nil, fmt.Errorf("aavev3: getACLAdmin: %w", MapRevertError(err))
	}

	out, err := DecodeGetACLAdmin(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getACLAdmin: %w", err)
	}

	return out, nil
}

// GetPriceOracleSentinel returns the PriceOracleSentinel, the zero address when none is set registered on req.Contract.
func (r *PoolAddressesProviderReader) GetPriceOracleSentinel(ctx context.Context, opts *bind.CallOptions, req *AddressesProviderRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getPriceOracleSentinel: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetPriceOracleSentinel())
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPriceOracleSentinel: %w", MapRevertError(err))
	}

	out, err := DecodeGetPriceOracleSentinel(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPriceOracleSentinel: %w", err)
	}

	return out, nil
}

// GetPoolDataProvider returns the AaveProtocolDataProvider registered on req.Contract.
func (r *PoolAddressesProviderReader) GetPoolDataProvider(ctx context.Context, opts *bind.CallOptions, req *AddressesProviderRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getPoolDataProvider: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetPoolDataProvider())
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPoolDataProvider: %w", MapRevertError(err))
	}

	out, err := DecodeGetPoolDataProvider(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPoolDataProvider: %w", err)
	}

	return out, nil
}
