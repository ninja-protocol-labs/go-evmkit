package erc165

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// InterfaceID is an ERC-165 interface identifier, the XOR of the selectors of every function in the interface.
type InterfaceID [4]byte

// IERC165ID is IERC165's own interface id, the selector of supportsInterface(bytes4).
var IERC165ID = InterfaceID{0x01, 0xff, 0xc9, 0xa7}

// NewInterfaceID returns the XOR of sels, the interface id of an interface with those functions.
func NewInterfaceID(sels ...abi.Selector) InterfaceID {
	var id InterfaceID
	for i := range sels {
		id[0] ^= sels[i][0]
		id[1] ^= sels[i][1]
		id[2] ^= sels[i][2]
		id[3] ^= sels[i][3]
	}
	return id
}

// Equal reports whether id and o are the same interface id.
func (id InterfaceID) Equal(o InterfaceID) bool {
	return id == o
}

// String returns id as 0x-prefixed hex.
func (id InterfaceID) String() string {
	return encoding.Hex.EncodePrefixed(id[:])
}

// SupportsInterfaceRequest is supportsInterface(interfaceId)'s input on Contract.
type SupportsInterfaceRequest struct {
	Contract    *types.Address
	InterfaceID InterfaceID
}

func NewSupportsInterfaceRequest(contract *types.Address, id InterfaceID) *SupportsInterfaceRequest {
	return &SupportsInterfaceRequest{
		Contract:    contract,
		InterfaceID: id,
	}
}

func (r *SupportsInterfaceRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}
