package erc7511

import (
	"encoding/json/v2"
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// GetCloneRequest reads Contract's code to see whether it is an ERC-7511 proxy.
type GetCloneRequest struct {
	Contract *types.Address
}

func NewGetCloneRequest(contract *types.Address) *GetCloneRequest {
	return &GetCloneRequest{
		Contract: contract,
	}
}

func (r *GetCloneRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// Clone is an ERC-7511 proxy's implementation, where a nil Implementation means the code is not one.
type Clone struct {
	Implementation *types.Address
}

func NewClone(implementation *types.Address) *Clone {
	return &Clone{
		Implementation: implementation,
	}
}

// UnmarshalJSON parses an eth_getCode hex result, leaving a zero Clone for other code and rejecting null or "" rather than reading them as empty code.
func (c *Clone) UnmarshalJSON(data []byte) error {
	var raw *string
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("erc7511: clone code: %w", err)
	}
	if raw == nil || *raw == "" {
		return errors.New("erc7511: clone code: empty eth_getCode result")
	}

	code, err := encoding.Hex.Decode(*raw)
	if err != nil {
		return fmt.Errorf("erc7511: clone code: %w", err)
	}

	*c = Clone{}
	if implementation, ok := ParseClone(code); ok {
		*c = Clone{Implementation: implementation}
	}
	return nil
}
