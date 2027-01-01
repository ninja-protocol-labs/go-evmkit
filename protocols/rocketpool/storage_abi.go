package rocketpool

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Rocket Pool contract names registered in RocketStorage.
const (
	ContractDepositPool     = "rocketDepositPool"
	ContractTokenRETH       = "rocketTokenRETH"
	ContractDepositSettings = "rocketDAOProtocolSettingsDeposit"
	ContractNetworkBalances = "rocketNetworkBalances"
	ContractVault           = "rocketVault"
)

// Function signatures from RocketStorage.
var (
	getAddressFn = abi.NewFunction("getAddress", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Address))
)

// ContractAddressKey returns the RocketStorage key keccak256("contract.address" + name) that holds name's current address.
func ContractAddressKey(name string) [32]byte {
	return core.Keccak256([]byte("contract.address" + name)).Array()
}

// EncodeGetAddress returns the calldata for getAddress(key).
func EncodeGetAddress(key [32]byte) ([]byte, error) {
	data, err := getAddressFn.EncodeCall(key[:])
	if err != nil {
		return nil, fmt.Errorf("rocketpool: encodeGetAddress: %w", err)
	}
	return data, nil
}

// DecodeGetAddress decodes the return data of getAddress, the zero address for an unset key.
func DecodeGetAddress(data []byte) (*types.Address, error) {
	out, err := getAddressFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: decodeGetAddress: %w", err)
	}
	return out, nil
}
