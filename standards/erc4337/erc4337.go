// Package erc4337 is a client for ERC-4337 account abstraction: UserOperation packing and v0.8/v0.9 hashing, EntryPoint v0.8/v0.9 (IEntryPoint, IStakeManager, INonceManager), IAggregator and BaseAccount calldata.
package erc4337

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var (
	_ IEntryPoint          = (*EntryPoint)(nil)
	_ IAggregator          = (*EntryPoint)(nil)
	_ IEntryPointSimulator = (*EntryPoint)(nil)
)

// IEntryPoint mirrors EntryPoint v0.8/v0.9's external surface: IEntryPoint, IStakeManager, INonceManager and its public views.
type IEntryPoint interface {
	IEntryPointReader
	IEntryPointWriter
}

// IAggregator mirrors IAggregator, the signature aggregator a bundler queries before handleAggregatedOps.
type IAggregator interface {
	IAggregatorReader
}

// IEntryPointSimulator runs EntryPointSimulations by state override at the EntryPoint address and estimates op gas, mirroring no deployed contract.
type IEntryPointSimulator interface {
	IEntryPointSimulatorReader
}

// EntryPoint calls any EntryPoint v0.8 deployment over a Client and holds no contract address.
type EntryPoint struct {
	*EntryPointReader
	*EntryPointWriter
	*AggregatorReader
	*EntryPointSimulatorReader
}

// New returns an EntryPoint calling contracts via c.
func New(c rpc.Client) *EntryPoint {
	return &EntryPoint{
		EntryPointReader:          NewEntryPointReader(c),
		EntryPointWriter:          NewEntryPointWriter(c),
		AggregatorReader:          NewAggregatorReader(c),
		EntryPointSimulatorReader: NewEntryPointSimulatorReader(c),
	}
}
