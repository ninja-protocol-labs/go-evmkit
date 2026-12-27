package ccip

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ITokenPoolReader = (*TokenPoolReader)(nil)

// ITokenPoolReader reads 2.0 token pools and the 1.5.x pools still on 2.0 lanes; pick the rate limiter view by TypeAndVersion.
type ITokenPoolReader interface {
	TypeAndVersion(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (string, error)
	GetToken(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	GetTokenDecimals(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (uint8, error)
	IsSupportedToken(ctx context.Context, opts *bind.CallOptions, req *TokenRequest) (bool, error)
	IsSupportedChain(ctx context.Context, opts *bind.CallOptions, req *ChainRequest) (bool, error)
	GetSupportedChains(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) ([]uint64, error)
	GetRemoteToken(ctx context.Context, opts *bind.CallOptions, req *ChainRequest) ([]byte, error)
	GetRemotePools(ctx context.Context, opts *bind.CallOptions, req *ChainRequest) ([][]byte, error)
	GetAllowedFinalityConfig(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (FinalityConfig, error)
	GetCurrentRateLimiterState(ctx context.Context, opts *bind.CallOptions, req *RateLimiterStateRequest) (*RateLimiterState, error)
	GetCurrentOutboundRateLimiterState(ctx context.Context, opts *bind.CallOptions, req *ChainRequest) (*TokenBucket, error)
	GetCurrentInboundRateLimiterState(ctx context.Context, opts *bind.CallOptions, req *ChainRequest) (*TokenBucket, error)
	GetTokenTransferFeeConfig(ctx context.Context, opts *bind.CallOptions, req *TokenTransferFeeConfigRequest) (*TokenTransferFeeConfig, error)
}

// TokenPoolReader reads a CCIP token pool over a Client.
type TokenPoolReader struct {
	c rpc.Client
}

func NewTokenPoolReader(c rpc.Client) *TokenPoolReader {
	return &TokenPoolReader{
		c: c,
	}
}

// TypeAndVersion returns the pool type and version, such as "BurnMintTokenPool 2.0.0" or a 1.5.x pool.
func (r *TokenPoolReader) TypeAndVersion(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (string, error) {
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

// GetToken returns the token the pool locks, burns or mints.
func (r *TokenPoolReader) GetToken(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getToken: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetToken())
	if err != nil {
		return nil, fmt.Errorf("ccip: getToken: %w", MapRevertError(err))
	}

	out, err := DecodeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getToken: %w", err)
	}

	return out, nil
}

// GetTokenDecimals returns the local decimals the pool scales remote amounts to.
func (r *TokenPoolReader) GetTokenDecimals(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (uint8, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("ccip: getTokenDecimals: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetTokenDecimals())
	if err != nil {
		return 0, fmt.Errorf("ccip: getTokenDecimals: %w", MapRevertError(err))
	}

	out, err := DecodeUint8(data)
	if err != nil {
		return 0, fmt.Errorf("ccip: getTokenDecimals: %w", err)
	}

	return out, nil
}

// IsSupportedToken reports whether the pool serves req.Token.
func (r *TokenPoolReader) IsSupportedToken(ctx context.Context, opts *bind.CallOptions, req *TokenRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("ccip: isSupportedToken: %w", err)
	}

	calldata, err := EncodeIsSupportedToken(req.Token)
	if err != nil {
		return false, fmt.Errorf("ccip: isSupportedToken: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("ccip: isSupportedToken: %w", MapRevertError(err))
	}

	out, err := DecodeBool(data)
	if err != nil {
		return false, fmt.Errorf("ccip: isSupportedToken: %w", err)
	}

	return out, nil
}

// IsSupportedChain reports whether the pool has a lane to req.ChainSelector.
func (r *TokenPoolReader) IsSupportedChain(ctx context.Context, opts *bind.CallOptions, req *ChainRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("ccip: isSupportedChain: %w", err)
	}

	calldata, err := EncodePoolIsSupportedChain(req.ChainSelector)
	if err != nil {
		return false, fmt.Errorf("ccip: isSupportedChain: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("ccip: isSupportedChain: %w", MapRevertError(err))
	}

	out, err := DecodeBool(data)
	if err != nil {
		return false, fmt.Errorf("ccip: isSupportedChain: %w", err)
	}

	return out, nil
}

// GetSupportedChains returns every remote chain selector the pool serves.
func (r *TokenPoolReader) GetSupportedChains(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) ([]uint64, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getSupportedChains: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetSupportedChains())
	if err != nil {
		return nil, fmt.Errorf("ccip: getSupportedChains: %w", MapRevertError(err))
	}

	out, err := DecodeGetSupportedChains(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getSupportedChains: %w", err)
	}

	return out, nil
}

// GetRemoteToken returns the remote token in req.ChainSelector's encoding, abi.encode(address) for EVM.
func (r *TokenPoolReader) GetRemoteToken(ctx context.Context, opts *bind.CallOptions, req *ChainRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getRemoteToken: %w", err)
	}

	calldata, err := EncodeGetRemoteToken(req.ChainSelector)
	if err != nil {
		return nil, fmt.Errorf("ccip: getRemoteToken: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ccip: getRemoteToken: %w", MapRevertError(err))
	}

	out, err := DecodeBytes(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getRemoteToken: %w", err)
	}

	return out, nil
}

// GetRemotePools returns the remote pools accepted from req.ChainSelector, in that chain's encoding.
func (r *TokenPoolReader) GetRemotePools(ctx context.Context, opts *bind.CallOptions, req *ChainRequest) ([][]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getRemotePools: %w", err)
	}

	calldata, err := EncodeGetRemotePools(req.ChainSelector)
	if err != nil {
		return nil, fmt.Errorf("ccip: getRemotePools: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ccip: getRemotePools: %w", MapRevertError(err))
	}

	out, err := DecodeGetRemotePools(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getRemotePools: %w", err)
	}

	return out, nil
}

// GetAllowedFinalityConfig returns the faster-than-finality modes a 2.0 pool accepts, zero for finality only.
func (r *TokenPoolReader) GetAllowedFinalityConfig(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (FinalityConfig, error) {
	if err := req.Validate(); err != nil {
		return FinalityConfig{}, fmt.Errorf("ccip: getAllowedFinalityConfig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetAllowedFinalityConfig())
	if err != nil {
		return FinalityConfig{}, fmt.Errorf("ccip: getAllowedFinalityConfig: %w", MapRevertError(err))
	}

	out, err := DecodeGetAllowedFinalityConfig(data)
	if err != nil {
		return FinalityConfig{}, fmt.Errorf("ccip: getAllowedFinalityConfig: %w", err)
	}

	return out, nil
}

// GetCurrentRateLimiterState returns a 2.0 pool's refilled outbound and inbound buckets for the lane.
func (r *TokenPoolReader) GetCurrentRateLimiterState(ctx context.Context, opts *bind.CallOptions, req *RateLimiterStateRequest) (*RateLimiterState, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getCurrentRateLimiterState: %w", err)
	}

	calldata, err := EncodeGetCurrentRateLimiterState(req.RemoteChainSelector, req.FastFinality)
	if err != nil {
		return nil, fmt.Errorf("ccip: getCurrentRateLimiterState: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ccip: getCurrentRateLimiterState: %w", MapRevertError(err))
	}

	out, err := DecodeGetCurrentRateLimiterState(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getCurrentRateLimiterState: %w", err)
	}

	return out, nil
}

// GetCurrentOutboundRateLimiterState returns a 1.5 pool's refilled outbound bucket toward req.ChainSelector.
func (r *TokenPoolReader) GetCurrentOutboundRateLimiterState(ctx context.Context, opts *bind.CallOptions, req *ChainRequest) (*TokenBucket, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getCurrentOutboundRateLimiterState: %w", err)
	}

	calldata, err := EncodeGetCurrentOutboundRateLimiterState(req.ChainSelector)
	if err != nil {
		return nil, fmt.Errorf("ccip: getCurrentOutboundRateLimiterState: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ccip: getCurrentOutboundRateLimiterState: %w", MapRevertError(err))
	}

	out, err := DecodeTokenBucket(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getCurrentOutboundRateLimiterState: %w", err)
	}

	return out, nil
}

// GetCurrentInboundRateLimiterState returns a 1.5 pool's refilled inbound bucket from req.ChainSelector.
func (r *TokenPoolReader) GetCurrentInboundRateLimiterState(ctx context.Context, opts *bind.CallOptions, req *ChainRequest) (*TokenBucket, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getCurrentInboundRateLimiterState: %w", err)
	}

	calldata, err := EncodeGetCurrentInboundRateLimiterState(req.ChainSelector)
	if err != nil {
		return nil, fmt.Errorf("ccip: getCurrentInboundRateLimiterState: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ccip: getCurrentInboundRateLimiterState: %w", MapRevertError(err))
	}

	out, err := DecodeTokenBucket(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getCurrentInboundRateLimiterState: %w", err)
	}

	return out, nil
}

// GetTokenTransferFeeConfig returns a 2.0 pool's transfer fees toward req.DestChainSelector.
func (r *TokenPoolReader) GetTokenTransferFeeConfig(ctx context.Context, opts *bind.CallOptions, req *TokenTransferFeeConfigRequest) (*TokenTransferFeeConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getTokenTransferFeeConfig: %w", err)
	}

	calldata, err := EncodeGetTokenTransferFeeConfig(req.Token, req.DestChainSelector, req.Finality, req.TokenArgs)
	if err != nil {
		return nil, fmt.Errorf("ccip: getTokenTransferFeeConfig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ccip: getTokenTransferFeeConfig: %w", MapRevertError(err))
	}

	out, err := DecodeGetTokenTransferFeeConfig(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getTokenTransferFeeConfig: %w", err)
	}

	return out, nil
}
