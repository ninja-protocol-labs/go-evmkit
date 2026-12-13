package rpc

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// AccessListResult is the eth_createAccessList result: the slots the call touches and the gas it uses with that list.
type AccessListResult struct {
	AccessList core.AccessList
	GasUsed    uint64
	Error      string // the node's message when the call reverts with the list, empty otherwise

	// Raw is the eth_createAccessList result as received.
	Raw jsontext.Value
}

// UnmarshalJSON decodes an eth_createAccessList result.
func (r *AccessListResult) UnmarshalJSON(data []byte) error {
	var j struct {
		AccessList *jsontext.Value `json:"accessList"`
		GasUsed    *string         `json:"gasUsed"`
		Error      string          `json:"error"`
	}
	if err := json.Unmarshal(data, &j); err != nil {
		return fmt.Errorf("rpc: accessList: %w", err)
	}

	var (
		out AccessListResult
		err error
	)
	if j.AccessList == nil {
		return fmt.Errorf("rpc: accessList: missing accessList")
	}
	if out.AccessList, err = core.DecodeAccessList(*j.AccessList); err != nil {
		return fmt.Errorf("rpc: accessList: %w", err)
	}
	if j.GasUsed == nil {
		return fmt.Errorf("rpc: accessList: missing gasUsed")
	}
	if out.GasUsed, err = encoding.Hex.DecodeUint64(*j.GasUsed); err != nil {
		return fmt.Errorf("rpc: accessList: gasUsed: %w", err)
	}
	out.Error = j.Error

	out.Raw = bytes.Clone(data)
	*r = out
	return nil
}
