package ccip

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ITokenAdminRegistryReader = (*TokenAdminRegistryReader)(nil)

// ITokenAdminRegistryReader reads a TokenAdminRegistry, the 2.0 source of supported tokens and their pools.
type ITokenAdminRegistryReader interface {
	GetPool(ctx context.Context, opts *bind.CallOptions, req *TokenRequest) (*types.Address, error)
	GetPools(ctx context.Context, opts *bind.CallOptions, req *TokensRequest) ([]types.Address, error)
	GetTokenConfig(ctx context.Context, opts *bind.CallOptions, req *TokenRequest) (*TokenConfig, error)
	GetAllConfiguredTokens(ctx context.Context, opts *bind.CallOptions, req *ConfiguredTokensRequest) ([]types.Address, error)
	IsAdministrator(ctx context.Context, opts *bind.CallOptions, req *IsAdministratorRequest) (bool, error)
	TypeAndVersion(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (string, error)
}

// TokenAdminRegistryReader reads a CCIP TokenAdminRegistry over a Client.
type TokenAdminRegistryReader struct {
	c rpc.Client
}

func NewTokenAdminRegistryReader(c rpc.Client) *TokenAdminRegistryReader {
	return &TokenAdminRegistryReader{
		c: c,
	}
}

// GetPool returns req.Token's pool, the zero address when it has none.
func (r *TokenAdminRegistryReader) GetPool(ctx context.Context, opts *bind.CallOptions, req *TokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getPool: %w", err)
	}

	calldata, err := EncodeGetPool(req.Token)
	if err != nil {
		return nil, fmt.Errorf("ccip: getPool: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ccip: getPool: %w", MapRevertError(err))
	}

	out, err := DecodeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getPool: %w", err)
	}

	return out, nil
}

// GetPools returns the pools of req.Tokens, index for index.
func (r *TokenAdminRegistryReader) GetPools(ctx context.Context, opts *bind.CallOptions, req *TokensRequest) ([]types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getPools: %w", err)
	}

	calldata, err := EncodeGetPools(req.Tokens)
	if err != nil {
		return nil, fmt.Errorf("ccip: getPools: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ccip: getPools: %w", MapRevertError(err))
	}

	out, err := DecodeAddresses(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getPools: %w", err)
	}

	return out, nil
}

// GetTokenConfig returns req.Token's administrator, pending administrator and pool.
func (r *TokenAdminRegistryReader) GetTokenConfig(ctx context.Context, opts *bind.CallOptions, req *TokenRequest) (*TokenConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getTokenConfig: %w", err)
	}

	calldata, err := EncodeGetTokenConfig(req.Token)
	if err != nil {
		return nil, fmt.Errorf("ccip: getTokenConfig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ccip: getTokenConfig: %w", MapRevertError(err))
	}

	out, err := DecodeGetTokenConfig(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getTokenConfig: %w", err)
	}

	return out, nil
}

// GetAllConfiguredTokens returns up to req.MaxCount registered tokens from req.StartIndex, fewer at the end of the list.
func (r *TokenAdminRegistryReader) GetAllConfiguredTokens(ctx context.Context, opts *bind.CallOptions, req *ConfiguredTokensRequest) ([]types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getAllConfiguredTokens: %w", err)
	}

	calldata, err := EncodeGetAllConfiguredTokens(req.StartIndex, req.MaxCount)
	if err != nil {
		return nil, fmt.Errorf("ccip: getAllConfiguredTokens: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ccip: getAllConfiguredTokens: %w", MapRevertError(err))
	}

	out, err := DecodeAddresses(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getAllConfiguredTokens: %w", err)
	}

	return out, nil
}

// IsAdministrator reports whether req.Administrator administers req.Token.
func (r *TokenAdminRegistryReader) IsAdministrator(ctx context.Context, opts *bind.CallOptions, req *IsAdministratorRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("ccip: isAdministrator: %w", err)
	}

	calldata, err := EncodeIsAdministrator(req.Token, req.Administrator)
	if err != nil {
		return false, fmt.Errorf("ccip: isAdministrator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("ccip: isAdministrator: %w", MapRevertError(err))
	}

	out, err := DecodeBool(data)
	if err != nil {
		return false, fmt.Errorf("ccip: isAdministrator: %w", err)
	}

	return out, nil
}

// TypeAndVersion returns the registry type and version, such as "TokenAdminRegistry 1.5.0".
func (r *TokenAdminRegistryReader) TypeAndVersion(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (string, error) {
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
