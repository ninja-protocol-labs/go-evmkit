package ccip

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IOnRampReader = (*OnRampReader)(nil)

// IOnRampReader reads an OnRamp 2.0.0, whose getSupportedTokens reverts and is left out in favor of the TokenAdminRegistry.
type IOnRampReader interface {
	GetStaticConfig(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*OnRampStaticConfig, error)
	GetDynamicConfig(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*OnRampDynamicConfig, error)
	GetDestChainConfig(ctx context.Context, opts *bind.CallOptions, req *ChainRequest) (*DestChainConfig, error)
	GetAllDestChainConfigs(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) ([]uint64, []DestChainConfig, error)
	GetExpectedNextMessageNumber(ctx context.Context, opts *bind.CallOptions, req *ChainRequest) (uint64, error)
	GetPoolBySourceToken(ctx context.Context, opts *bind.CallOptions, req *PoolBySourceTokenRequest) (*types.Address, error)
	TypeAndVersion(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (string, error)
}

// OnRampReader reads a CCIP OnRamp over a Client.
type OnRampReader struct {
	c rpc.Client
}

func NewOnRampReader(c rpc.Client) *OnRampReader {
	return &OnRampReader{
		c: c,
	}
}

// GetStaticConfig returns the OnRamp chain selector, RMN remote, per-message USD cap and token admin registry.
func (r *OnRampReader) GetStaticConfig(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*OnRampStaticConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getStaticConfig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeOnRampGetStaticConfig())
	if err != nil {
		return nil, fmt.Errorf("ccip: getStaticConfig: %w", MapRevertError(err))
	}

	out, err := DecodeOnRampGetStaticConfig(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getStaticConfig: %w", err)
	}

	return out, nil
}

// GetDynamicConfig returns the FeeQuoter and fee aggregator the OnRamp uses.
func (r *OnRampReader) GetDynamicConfig(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*OnRampDynamicConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getDynamicConfig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeOnRampGetDynamicConfig())
	if err != nil {
		return nil, fmt.Errorf("ccip: getDynamicConfig: %w", MapRevertError(err))
	}

	out, err := DecodeOnRampGetDynamicConfig(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getDynamicConfig: %w", err)
	}

	return out, nil
}

// GetDestChainConfig returns the lane config to req.ChainSelector, including its OffRamp, all zero for an unknown lane.
func (r *OnRampReader) GetDestChainConfig(ctx context.Context, opts *bind.CallOptions, req *ChainRequest) (*DestChainConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getDestChainConfig: %w", err)
	}

	calldata, err := EncodeGetDestChainConfig(req.ChainSelector)
	if err != nil {
		return nil, fmt.Errorf("ccip: getDestChainConfig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ccip: getDestChainConfig: %w", MapRevertError(err))
	}

	out, err := DecodeGetDestChainConfig(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getDestChainConfig: %w", err)
	}

	return out, nil
}

// GetAllDestChainConfigs returns every configured destination selector with its lane config, index for index.
func (r *OnRampReader) GetAllDestChainConfigs(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) ([]uint64, []DestChainConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("ccip: getAllDestChainConfigs: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetAllDestChainConfigs())
	if err != nil {
		return nil, nil, fmt.Errorf("ccip: getAllDestChainConfigs: %w", MapRevertError(err))
	}

	selectors, configs, err := DecodeGetAllDestChainConfigs(data)
	if err != nil {
		return nil, nil, fmt.Errorf("ccip: getAllDestChainConfigs: %w", err)
	}

	return selectors, configs, nil
}

// GetExpectedNextMessageNumber returns the message number the next message to req.ChainSelector gets.
func (r *OnRampReader) GetExpectedNextMessageNumber(ctx context.Context, opts *bind.CallOptions, req *ChainRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("ccip: getExpectedNextMessageNumber: %w", err)
	}

	calldata, err := EncodeGetExpectedNextMessageNumber(req.ChainSelector)
	if err != nil {
		return 0, fmt.Errorf("ccip: getExpectedNextMessageNumber: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("ccip: getExpectedNextMessageNumber: %w", MapRevertError(err))
	}

	out, err := DecodeUint64(data)
	if err != nil {
		return 0, fmt.Errorf("ccip: getExpectedNextMessageNumber: %w", err)
	}

	return out, nil
}

// GetPoolBySourceToken returns the registry pool for req.Token, the zero address when it has none.
func (r *OnRampReader) GetPoolBySourceToken(ctx context.Context, opts *bind.CallOptions, req *PoolBySourceTokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getPoolBySourceToken: %w", err)
	}

	calldata, err := EncodeGetPoolBySourceToken(req.DestChainSelector, req.Token)
	if err != nil {
		return nil, fmt.Errorf("ccip: getPoolBySourceToken: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ccip: getPoolBySourceToken: %w", MapRevertError(err))
	}

	out, err := DecodeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getPoolBySourceToken: %w", err)
	}

	return out, nil
}

// TypeAndVersion returns the OnRamp type and version, such as "OnRamp 2.0.0".
func (r *OnRampReader) TypeAndVersion(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("ccip: typeAndVersion: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTypeAndVersion())
	if err != nil {
		return "", fmt.Errorf("ccip: typeAndVersion: %w", MapRevertError(err))
	}

	out, err := DecodeString(data)
	if err != nil {
		return "", fmt.Errorf("ccip: typeAndVersion: %w", err)
	}

	return out, nil
}
