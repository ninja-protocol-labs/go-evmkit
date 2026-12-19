package eip1167

import (
	"encoding/json/v2"
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// GetCloneRequest reads Contract's code to see whether it is a minimal proxy.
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

// Clone is a minimal proxy's implementation and the immutable args appended to its code (empty for a plain clone), where a nil Implementation means the code is not a clone.
type Clone struct {
	Implementation *types.Address
	Args           []byte
}

func NewClone(implementation *types.Address, args []byte) *Clone {
	return &Clone{
		Implementation: implementation,
		Args:           args,
	}
}

// UnmarshalJSON parses an eth_getCode hex result, leaving a zero Clone for code that is not a minimal proxy and rejecting null or "" rather than reading them as empty code.
func (c *Clone) UnmarshalJSON(data []byte) error {
	var raw *string
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("eip1167: clone code: %w", err)
	}
	if raw == nil || *raw == "" {
		return errors.New("eip1167: clone code: empty eth_getCode result")
	}

	code, err := encoding.Hex.Decode(*raw)
	if err != nil {
		return fmt.Errorf("eip1167: clone code: %w", err)
	}

	*c = Clone{}
	if implementation, args, ok := ParseClone(code); ok {
		*c = Clone{Implementation: implementation, Args: args}
	}
	return nil
}
