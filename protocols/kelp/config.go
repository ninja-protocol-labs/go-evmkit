package kelp

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IConfig = (*Config)(nil)

// IConfig is the LRTConfig read surface: rsETH, the supported assets, their limits and strategies, and the contract registry.
type IConfig interface {
	RSETH(ctx context.Context, opts *bind.CallOptions, req *ConfigRequest) (*types.Address, error)
	SupportedAssetList(ctx context.Context, opts *bind.CallOptions, req *ConfigRequest) ([]types.Address, error)
	IsSupportedAsset(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (bool, error)
	DepositLimitByAsset(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*big.Int, error)
	AssetStrategy(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*types.Address, error)
	ProtocolFeeInBPS(ctx context.Context, opts *bind.CallOptions, req *ConfigRequest) (*big.Int, error)
	Contract(ctx context.Context, opts *bind.CallOptions, req *ContractKeyRequest) (*types.Address, error)
}

// Config implements IConfig over a Client.
type Config struct {
	c rpc.Client
}

// NewConfig returns a Config calling contracts via c.
func NewConfig(c rpc.Client) *Config {
	return &Config{
		c: c,
	}
}

// RSETH returns the rsETH token.
func (r *Config) RSETH(ctx context.Context, opts *bind.CallOptions, req *ConfigRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: rsETH: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRSETH())
	if err != nil {
		return nil, fmt.Errorf("kelp: rsETH: %w", MapRevertError(err))
	}

	out, err := DecodeRSETH(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: rsETH: %w", err)
	}

	return out, nil
}

// SupportedAssetList returns the assets Kelp accepts.
func (r *Config) SupportedAssetList(ctx context.Context, opts *bind.CallOptions, req *ConfigRequest) ([]types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: supportedAssetList: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeSupportedAssetList())
	if err != nil {
		return nil, fmt.Errorf("kelp: supportedAssetList: %w", MapRevertError(err))
	}

	out, err := DecodeSupportedAssetList(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: supportedAssetList: %w", err)
	}

	return out, nil
}

// IsSupportedAsset returns whether Asset is accepted.
func (r *Config) IsSupportedAsset(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("kelp: isSupportedAsset: %w", err)
	}

	calldata, err := EncodeIsSupportedAsset(req.Asset)
	if err != nil {
		return false, fmt.Errorf("kelp: isSupportedAsset: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("kelp: isSupportedAsset: %w", MapRevertError(err))
	}

	out, err := DecodeIsSupportedAsset(data)
	if err != nil {
		return false, fmt.Errorf("kelp: isSupportedAsset: %w", err)
	}

	return out, nil
}

// DepositLimitByAsset returns the cap on total Asset deposits.
func (r *Config) DepositLimitByAsset(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: depositLimitByAsset: %w", err)
	}

	calldata, err := EncodeDepositLimitByAsset(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: depositLimitByAsset: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kelp: depositLimitByAsset: %w", MapRevertError(err))
	}

	out, err := DecodeDepositLimitByAsset(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: depositLimitByAsset: %w", err)
	}

	return out, nil
}

// AssetStrategy returns the EigenLayer strategy for Asset, zero for ETH.
func (r *Config) AssetStrategy(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: assetStrategy: %w", err)
	}

	calldata, err := EncodeAssetStrategy(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: assetStrategy: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kelp: assetStrategy: %w", MapRevertError(err))
	}

	out, err := DecodeAssetStrategy(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: assetStrategy: %w", err)
	}

	return out, nil
}

// ProtocolFeeInBPS returns the protocol fee on rewards in basis points.
func (r *Config) ProtocolFeeInBPS(ctx context.Context, opts *bind.CallOptions, req *ConfigRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: protocolFeeInBPS: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeProtocolFeeInBPS())
	if err != nil {
		return nil, fmt.Errorf("kelp: protocolFeeInBPS: %w", MapRevertError(err))
	}

	out, err := DecodeProtocolFeeInBPS(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: protocolFeeInBPS: %w", err)
	}

	return out, nil
}

// Contract returns the address registered under Key, reverting for an unset key.
func (r *Config) Contract(ctx context.Context, opts *bind.CallOptions, req *ContractKeyRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: contract: %w", err)
	}

	calldata, err := EncodeContract(req.Key)
	if err != nil {
		return nil, fmt.Errorf("kelp: contract: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kelp: contract: %w", MapRevertError(err))
	}

	out, err := DecodeContract(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: contract: %w", err)
	}

	return out, nil
}
