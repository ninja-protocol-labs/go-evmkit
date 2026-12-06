package eip3668

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// OffchainLookupSelector is the selector of OffchainLookup(address,string[],bytes,bytes4,bytes).
var OffchainLookupSelector = [4]byte{0x55, 0x6f, 0x18, 0x30}

var (
	offchainLookupErr = abi.NewError("OffchainLookup", abi.NewTypes(abi.Address, abi.Slice(abi.String), abi.Bytes, abi.Bytes4, abi.Bytes))
	callbackArgs      = abi.NewTypes(abi.Bytes, abi.Bytes)
)

// OffchainLookup is the revert a CCIP Read contract raises to ask the client for gateway data.
type OffchainLookup struct {
	Sender           *types.Address
	URLs             []string
	CallData         []byte
	CallbackFunction [4]byte
	ExtraData        []byte
}

func NewOffchainLookup(sender *types.Address, urls []string, callData []byte, callbackFunction [4]byte, extraData []byte) *OffchainLookup {
	return &OffchainLookup{
		Sender:           sender,
		URLs:             urls,
		CallData:         callData,
		CallbackFunction: callbackFunction,
		ExtraData:        extraData,
	}
}

// EncodeOffchainLookup returns the revert data of lookup, as a contract raises it.
func EncodeOffchainLookup(lookup *OffchainLookup) ([]byte, error) {
	if lookup == nil || lookup.Sender == nil {
		return nil, fmt.Errorf("eip3668: encodeOffchainLookup: lookup or sender is nil")
	}
	urls := make([]any, len(lookup.URLs))
	for i, url := range lookup.URLs {
		urls[i] = url
	}
	args, err := abi.Pack(offchainLookupErr.Inputs, lookup.Sender, urls, lookup.CallData, lookup.CallbackFunction[:], lookup.ExtraData)
	if err != nil {
		return nil, fmt.Errorf("eip3668: encodeOffchainLookup: %w", err)
	}
	selector := offchainLookupErr.Selector()
	return append(selector[:], args...), nil
}

// DecodeOffchainLookup decodes OffchainLookup revert data.
func DecodeOffchainLookup(data []byte) (*OffchainLookup, error) {
	vals, err := offchainLookupErr.Decode(data)
	if err != nil {
		return nil, fmt.Errorf("eip3668: decodeOffchainLookup: %w", err)
	}
	sender, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("eip3668: decodeOffchainLookup: unexpected decoded type for sender: %T", vals[0])
	}
	rawURLs, ok := vals[1].([]any)
	if !ok {
		return nil, fmt.Errorf("eip3668: decodeOffchainLookup: unexpected decoded type for urls: %T", vals[1])
	}
	urls := make([]string, len(rawURLs))
	for i, raw := range rawURLs {
		if urls[i], ok = raw.(string); !ok {
			return nil, fmt.Errorf("eip3668: decodeOffchainLookup: unexpected decoded type for urls[%d]: %T", i, raw)
		}
	}
	callData, ok := vals[2].([]byte)
	if !ok {
		return nil, fmt.Errorf("eip3668: decodeOffchainLookup: unexpected decoded type for callData: %T", vals[2])
	}
	callback, ok := vals[3].([]byte)
	if !ok || len(callback) != 4 {
		return nil, fmt.Errorf("eip3668: decodeOffchainLookup: unexpected decoded type for callbackFunction: %T", vals[3])
	}
	extraData, ok := vals[4].([]byte)
	if !ok {
		return nil, fmt.Errorf("eip3668: decodeOffchainLookup: unexpected decoded type for extraData: %T", vals[4])
	}
	return NewOffchainLookup(sender, urls, callData, [4]byte(callback), extraData), nil
}

// OffchainLookupFromError returns the OffchainLookup an eth_call reverted with, if err carries one.
func OffchainLookupFromError(err error) (*OffchainLookup, bool) {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if !ok || rpcErr == nil || len(rpcErr.Data) == 0 {
		return nil, false
	}
	var hexData string
	if json.Unmarshal(rpcErr.Data, &hexData) != nil {
		return nil, false
	}
	data, decErr := encoding.Hex.Decode(hexData)
	if decErr != nil || len(data) < 4 || [4]byte(data[:4]) != OffchainLookupSelector {
		return nil, false
	}
	lookup, decErr := DecodeOffchainLookup(data)
	if decErr != nil {
		return nil, false
	}
	return lookup, true
}

// EncodeCallback returns the calldata for lookup's callbackFunction(response, extraData).
func EncodeCallback(lookup *OffchainLookup, response []byte) ([]byte, error) {
	if lookup == nil {
		return nil, fmt.Errorf("eip3668: encodeCallback: lookup is nil")
	}
	args, err := abi.Pack(callbackArgs, response, lookup.ExtraData)
	if err != nil {
		return nil, fmt.Errorf("eip3668: encodeCallback: %w", err)
	}
	return append(lookup.CallbackFunction[:], args...), nil
}
