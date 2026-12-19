package eip2304

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// AddrRequest is addr(Node, CoinType) on the resolver Contract.
type AddrRequest struct {
	Contract *types.Address
	Node     *types.Hash
	CoinType uint64
}

func NewAddrRequest(contract *types.Address, node *types.Hash, coinType uint64) *AddrRequest {
	return &AddrRequest{
		Contract: contract,
		Node:     node,
		CoinType: coinType,
	}
}

func (r *AddrRequest) Validate() error {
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

// SetAddrRequest is setAddr(Node, CoinType, Addr) on the resolver Contract, where Addr is the binary form (see ParseAddress) and empty clears it.
type SetAddrRequest struct {
	Contract *types.Address
	Node     *types.Hash
	CoinType uint64
	Addr     []byte
}

func NewSetAddrRequest(contract *types.Address, node *types.Hash, coinType uint64, addr []byte) *SetAddrRequest {
	return &SetAddrRequest{
		Contract: contract,
		Node:     node,
		CoinType: coinType,
		Addr:     addr,
	}
}

func (r *SetAddrRequest) Validate() error {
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

// AddressChangedEvent is a resolver's AddressChanged, where Node's CoinType address became NewAddress and CoinType is the full uint256.
type AddressChangedEvent struct {
	Contract   *types.Address
	Node       *types.Hash
	CoinType   *big.Int
	NewAddress []byte
}

func NewAddressChangedEvent(contract *types.Address, node *types.Hash, coinType *big.Int, newAddress []byte) *AddressChangedEvent {
	return &AddressChangedEvent{
		Contract:   contract,
		Node:       node,
		CoinType:   coinType,
		NewAddress: newAddress,
	}
}
