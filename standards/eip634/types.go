package eip634

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// TextRequest is text(node, key) on the resolver Contract; any key is allowed, see IsGlobalKey and IsServiceKey.
type TextRequest struct {
	Contract *types.Address
	Node     *types.Hash
	Key      string
}

func NewTextRequest(contract *types.Address, node *types.Hash, key string) *TextRequest {
	return &TextRequest{
		Contract: contract,
		Node:     node,
		Key:      key,
	}
}

func (r *TextRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Node == nil {
		return fmt.Errorf("%w: node is nil", bind.ErrInvalidRequest)
	}

	return nil
}
