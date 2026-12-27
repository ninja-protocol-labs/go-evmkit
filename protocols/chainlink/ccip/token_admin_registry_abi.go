package ccip

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from ITokenAdminRegistry and the TokenAdminRegistry 1.5.0 views.
var (
	getPoolFn                = abi.NewFunction("getPool", abi.NewTypes(abi.Address), abi.NewTypes(abi.Address))
	getPoolsFn               = abi.NewFunction("getPools", abi.NewTypes(abi.Slice(abi.Address)), abi.NewTypes(abi.Slice(abi.Address)))
	getTokenConfigFn         = abi.NewFunction("getTokenConfig", abi.NewTypes(abi.Address), abi.NewTypes(abi.Tuple(abi.Address, abi.Address, abi.Address)))
	getAllConfiguredTokensFn = abi.NewFunction("getAllConfiguredTokens", abi.NewTypes(abi.Uint64, abi.Uint64), abi.NewTypes(abi.Slice(abi.Address)))
	isAdministratorFn        = abi.NewFunction("isAdministrator", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Bool))
)

// EncodeGetPool returns the calldata for getPool(token).
func EncodeGetPool(token *types.Address) ([]byte, error) {
	data, err := getPoolFn.EncodeCall(token)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeGetPool: %w", err)
	}
	return data, nil
}

// EncodeGetPools returns the calldata for getPools(tokens).
func EncodeGetPools(tokens []types.Address) ([]byte, error) {
	if tokens == nil {
		tokens = []types.Address{}
	}
	data, err := getPoolsFn.EncodeCall(tokens)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeGetPools: %w", err)
	}
	return data, nil
}

// DecodeAddresses decodes a single address[] return such as getPools or getAllConfiguredTokens.
func DecodeAddresses(data []byte) ([]types.Address, error) {
	elems, err := getPoolsFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("ccip: decodeAddresses: %w", err)
	}
	out := make([]types.Address, len(elems))
	for i, e := range elems {
		addr, ok := e.(*types.Address)
		if !ok {
			return nil, fmt.Errorf("ccip: decodeAddresses: [%d]: unexpected decoded type: %T", i, e)
		}
		out[i] = *addr
	}
	return out, nil
}

// EncodeGetTokenConfig returns the calldata for getTokenConfig(token).
func EncodeGetTokenConfig(token *types.Address) ([]byte, error) {
	data, err := getTokenConfigFn.EncodeCall(token)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeGetTokenConfig: %w", err)
	}
	return data, nil
}

// DecodeGetTokenConfig decodes TokenAdminRegistry.TokenConfig.
func DecodeGetTokenConfig(data []byte) (*TokenConfig, error) {
	fields, err := getTokenConfigFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("ccip: decodeGetTokenConfig: %w", err)
	}
	if len(fields) != 3 {
		return nil, fmt.Errorf("ccip: decodeGetTokenConfig: %d fields, not 3", len(fields))
	}
	administrator, ok := fields[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetTokenConfig: unexpected decoded type for administrator: %T", fields[0])
	}
	pendingAdministrator, ok := fields[1].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetTokenConfig: unexpected decoded type for pendingAdministrator: %T", fields[1])
	}
	tokenPool, ok := fields[2].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetTokenConfig: unexpected decoded type for tokenPool: %T", fields[2])
	}
	return &TokenConfig{
		Administrator:        *administrator,
		PendingAdministrator: *pendingAdministrator,
		TokenPool:            *tokenPool,
	}, nil
}

// EncodeGetAllConfiguredTokens returns the calldata for getAllConfiguredTokens(startIndex, maxCount).
func EncodeGetAllConfiguredTokens(startIndex, maxCount uint64) ([]byte, error) {
	data, err := getAllConfiguredTokensFn.EncodeCall(startIndex, maxCount)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeGetAllConfiguredTokens: %w", err)
	}
	return data, nil
}

// EncodeIsAdministrator returns the calldata for isAdministrator(localToken, administrator).
func EncodeIsAdministrator(localToken, administrator *types.Address) ([]byte, error) {
	data, err := isAdministratorFn.EncodeCall(localToken, administrator)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeIsAdministrator: %w", err)
	}
	return data, nil
}
