package v3

import (
	"bytes"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from IPoolAddressesProvider.
var (
	getMarketIDFn            = abi.NewFunction("getMarketId", nil, abi.NewTypes(abi.String))
	getAddressFn             = abi.NewFunction("getAddress", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Address))
	getPoolFn                = abi.NewFunction("getPool", nil, abi.NewTypes(abi.Address))
	getPoolConfiguratorFn    = abi.NewFunction("getPoolConfigurator", nil, abi.NewTypes(abi.Address))
	getPriceOracleFn         = abi.NewFunction("getPriceOracle", nil, abi.NewTypes(abi.Address))
	getACLManagerFn          = abi.NewFunction("getACLManager", nil, abi.NewTypes(abi.Address))
	getACLAdminFn            = abi.NewFunction("getACLAdmin", nil, abi.NewTypes(abi.Address))
	getPriceOracleSentinelFn = abi.NewFunction("getPriceOracleSentinel", nil, abi.NewTypes(abi.Address))
	getPoolDataProviderFn    = abi.NewFunction("getPoolDataProvider", nil, abi.NewTypes(abi.Address))
)

// EncodeGetMarketID returns the calldata for getMarketId().
func EncodeGetMarketID() []byte {
	return getMarketIDFn.SelectorBytes()
}

// DecodeGetMarketID decodes the return data of getMarketId, rejecting any reply that is not its canonical ABI encoding.
func DecodeGetMarketID(data []byte) (string, error) {
	if len(data) < 64 {
		return "", fmt.Errorf("aavev3: decodeGetMarketID: %d bytes, want at least 64", len(data))
	}
	if offset := new(big.Int).SetBytes(data[:32]); !ops.BigEq(offset, big.NewInt(32)) {
		return "", fmt.Errorf("aavev3: decodeGetMarketID: string offset %s, want 32", offset)
	}
	out, err := getMarketIDFn.DecodeSingleReturn[string](data)
	if err != nil {
		return "", fmt.Errorf("aavev3: decodeGetMarketID: %w", err)
	}
	if again, err := getMarketIDFn.EncodeReturn(out); err != nil || !bytes.Equal(again, data) {
		return "", fmt.Errorf("aavev3: decodeGetMarketID: reply of %d bytes is not the canonical encoding of a %d-byte string", len(data), len(out))
	}
	return out, nil
}

// EncodeGetAddress returns the calldata for getAddress(id).
func EncodeGetAddress(id *types.Hash) ([]byte, error) {
	if id == nil {
		return nil, fmt.Errorf("aavev3: encodeGetAddress: id is nil")
	}
	data, err := getAddressFn.EncodeCall(id.Bytes())
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetAddress: %w", err)
	}
	return data, nil
}

// DecodeGetAddress decodes the return data of getAddress: the zero address when id is unset.
func DecodeGetAddress(data []byte) (*types.Address, error) {
	out, err := getAddressFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetAddress: %w", err)
	}
	return out, nil
}

// EncodeGetPool returns the calldata for getPool().
func EncodeGetPool() []byte {
	return getPoolFn.SelectorBytes()
}

// DecodeGetPool decodes the return data of getPool.
func DecodeGetPool(data []byte) (*types.Address, error) {
	out, err := getPoolFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetPool: %w", err)
	}
	return out, nil
}

// EncodeGetPoolConfigurator returns the calldata for getPoolConfigurator().
func EncodeGetPoolConfigurator() []byte {
	return getPoolConfiguratorFn.SelectorBytes()
}

// DecodeGetPoolConfigurator decodes the return data of getPoolConfigurator.
func DecodeGetPoolConfigurator(data []byte) (*types.Address, error) {
	out, err := getPoolConfiguratorFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetPoolConfigurator: %w", err)
	}
	return out, nil
}

// EncodeGetPriceOracle returns the calldata for getPriceOracle().
func EncodeGetPriceOracle() []byte {
	return getPriceOracleFn.SelectorBytes()
}

// DecodeGetPriceOracle decodes the return data of getPriceOracle.
func DecodeGetPriceOracle(data []byte) (*types.Address, error) {
	out, err := getPriceOracleFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetPriceOracle: %w", err)
	}
	return out, nil
}

// EncodeGetACLManager returns the calldata for getACLManager().
func EncodeGetACLManager() []byte {
	return getACLManagerFn.SelectorBytes()
}

// DecodeGetACLManager decodes the return data of getACLManager.
func DecodeGetACLManager(data []byte) (*types.Address, error) {
	out, err := getACLManagerFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetACLManager: %w", err)
	}
	return out, nil
}

// EncodeGetACLAdmin returns the calldata for getACLAdmin().
func EncodeGetACLAdmin() []byte {
	return getACLAdminFn.SelectorBytes()
}

// DecodeGetACLAdmin decodes the return data of getACLAdmin.
func DecodeGetACLAdmin(data []byte) (*types.Address, error) {
	out, err := getACLAdminFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetACLAdmin: %w", err)
	}
	return out, nil
}

// EncodeGetPriceOracleSentinel returns the calldata for getPriceOracleSentinel().
func EncodeGetPriceOracleSentinel() []byte {
	return getPriceOracleSentinelFn.SelectorBytes()
}

// DecodeGetPriceOracleSentinel decodes the return data of getPriceOracleSentinel.
func DecodeGetPriceOracleSentinel(data []byte) (*types.Address, error) {
	out, err := getPriceOracleSentinelFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetPriceOracleSentinel: %w", err)
	}
	return out, nil
}

// EncodeGetPoolDataProvider returns the calldata for getPoolDataProvider().
func EncodeGetPoolDataProvider() []byte {
	return getPoolDataProviderFn.SelectorBytes()
}

// DecodeGetPoolDataProvider decodes the return data of getPoolDataProvider.
func DecodeGetPoolDataProvider(data []byte) (*types.Address, error) {
	out, err := getPoolDataProviderFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetPoolDataProvider: %w", err)
	}
	return out, nil
}
