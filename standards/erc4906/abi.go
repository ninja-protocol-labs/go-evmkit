package erc4906

import "github.com/ninja-protocol-labs/go-evmkit/core/abi"

// InterfaceID is ERC-4906's ERC-165 id; it is a fixed constant, not a selector XOR, since IERC4906 declares only events.
var InterfaceID = [4]byte{0x49, 0x06, 0x49, 0x06}

// Events from IERC4906, for decoding logs via Event.Decode.
var (
	metadataUpdateEvent = abi.NewEvent("MetadataUpdate", []abi.EventParam{
		{Type: abi.Uint256},
	}, false)
	batchMetadataUpdateEvent = abi.NewEvent("BatchMetadataUpdate", []abi.EventParam{
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
)
