package erc4337

import (
	_ "embed"
	"slices"
	"strings"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

//go:embed data/EntryPointSimulations.hex
var entryPointSimulationsHex string

//go:embed data/EntryPointSimulationsV09.hex
var entryPointSimulationsV09Hex string

var entryPointSimulationsCode = func() []byte {
	code, err := encoding.Hex.Decode(strings.TrimSpace(entryPointSimulationsHex))
	if err != nil {
		panic("erc4337: embedded EntryPointSimulations code: " + err.Error())
	}
	return code
}()

// EntryPointSimulationsCode returns EntryPointSimulations' runtime code from @account-abstraction/contracts@0.8.0, run by state override at the EntryPoint address.
func EntryPointSimulationsCode() []byte {
	return slices.Clone(entryPointSimulationsCode)
}

var entryPointSimulationsV09Code = func() []byte {
	code, err := encoding.Hex.Decode(strings.TrimSpace(entryPointSimulationsV09Hex))
	if err != nil {
		panic("erc4337: embedded EntryPointSimulations v0.9 code: " + err.Error())
	}
	return code
}()

// EntryPointSimulationsV09Code returns EntryPointSimulations' runtime code built from solidity/v09 (account-abstraction v0.9.0, solc 0.8.28, cancun, via-IR, 1,000,000 runs, no metadata).
func EntryPointSimulationsV09Code() []byte {
	return slices.Clone(entryPointSimulationsV09Code)
}

// transactionGas is the 21,000 base cost eth_estimateGas includes and callGasLimit does not.
const transactionGas = 21_000

// callGasTolerance is the gap at which EstimateUserOperationGas stops its callGasLimit binary search.
const callGasTolerance = 1000

// estimationBalance is the sender balance EstimateUserOperationGas sets so any prefund at the estimation ceilings is payable.
var estimationBalance = ops.Pow2(128)

// simulationCallOptions copies opts with a cloned StateOverride that also puts version's EntryPointSimulations code at contract.
func simulationCallOptions(opts *bind.CallOptions, contract *types.Address, version Version) *bind.CallOptions {
	out := bind.NewCallOptions()
	if opts != nil {
		*out = *opts
	}
	var code []byte
	if version == V09 {
		code = EntryPointSimulationsV09Code()
	} else {
		code = EntryPointSimulationsCode()
	}
	out.StateOverride = out.StateOverride.Clone().WithCode(contract, code)
	return out
}
