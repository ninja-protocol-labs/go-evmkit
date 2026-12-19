package eip205

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ABIRequest is ABI(Node, ContentTypes) on the resolver Contract, where ContentTypes ORs the ContentType* encodings the caller accepts.
type ABIRequest struct {
	Contract     *types.Address
	Node         *types.Hash
	ContentTypes uint64
}

func NewABIRequest(contract *types.Address, node *types.Hash, contentTypes uint64) *ABIRequest {
	return &ABIRequest{
		Contract:     contract,
		Node:         node,
		ContentTypes: contentTypes,
	}
}

func (r *ABIRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Node == nil {
		return fmt.Errorf("%w: node is nil", bind.ErrInvalidRequest)
	}

	if r.ContentTypes == 0 {
		return fmt.Errorf("%w: contentTypes is zero", bind.ErrInvalidRequest)
	}

	return nil
}

// ABIRecord is an ABI a resolver returned: one requested ContentType and Data in that encoding, or 0 and empty Data when none.
type ABIRecord struct {
	ContentType uint64
	Data        []byte
}
