package erc2309

import "github.com/ninja-protocol-labs/go-evmkit/core/abi"

// consecutiveTransferEvent is IERC2309's ConsecutiveTransfer; toTokenId is the only non-indexed field.
var consecutiveTransferEvent = abi.NewEvent("ConsecutiveTransfer", []abi.EventParam{
	{Type: abi.Uint256, Indexed: true},
	{Type: abi.Uint256},
	{Type: abi.Address, Indexed: true},
	{Type: abi.Address, Indexed: true},
}, false)
