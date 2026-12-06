package eip1577

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ContenthashRequest is contenthash(Node) on the resolver Contract.
type ContenthashRequest struct {
	Contract *types.Address
	Node     *types.Hash
}

func NewContenthashRequest(contract *types.Address, node *types.Hash) *ContenthashRequest {
	return &ContenthashRequest{
		Contract: contract,
		Node:     node,
	}
}

func (r *ContenthashRequest) Validate() error {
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
