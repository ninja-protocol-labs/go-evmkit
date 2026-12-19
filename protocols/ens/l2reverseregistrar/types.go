package l2reverseregistrar

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ContractRequest targets a call without arguments on Contract.
type ContractRequest struct {
	Contract *types.Address
}

func NewContractRequest(contract *types.Address) *ContractRequest {
	return &ContractRequest{
		Contract: contract,
	}
}

func (r *ContractRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// AddrRequest is the input of nameForAddr(Addr) on Contract.
type AddrRequest struct {
	Contract *types.Address
	Addr     *types.Address
}

func NewAddrRequest(contract, addr *types.Address) *AddrRequest {
	return &AddrRequest{
		Contract: contract,
		Addr:     addr,
	}
}

func (r *AddrRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if r.Addr == nil {
		return fmt.Errorf("%w: addr is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SetNameRequest is the input of setName(Name) on Contract, where an empty Name clears the caller's record.
type SetNameRequest struct {
	Contract *types.Address
	Name     string
}

func NewSetNameRequest(contract *types.Address, name string) *SetNameRequest {
	return &SetNameRequest{
		Contract: contract,
		Name:     name,
	}
}

func (r *SetNameRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SetNameForAddrRequest is the input of setNameForAddr(Addr, Name) on Contract, which Addr itself or the Ownable owner of contract Addr may send.
type SetNameForAddrRequest struct {
	Contract *types.Address
	Addr     *types.Address
	Name     string
}

func NewSetNameForAddrRequest(contract, addr *types.Address, name string) *SetNameForAddrRequest {
	return &SetNameForAddrRequest{
		Contract: contract,
		Addr:     addr,
		Name:     name,
	}
}

func (r *SetNameForAddrRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if r.Addr == nil {
		return fmt.Errorf("%w: addr is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SetNameForAddrWithSignatureRequest is the input of setNameForAddrWithSignature on Contract: Signature by Addr over SetNameForAddrHash, valid until SignatureExpiry, with CoinTypes including the registrar's.
type SetNameForAddrWithSignatureRequest struct {
	Contract        *types.Address
	Addr            *types.Address
	SignatureExpiry uint64
	Name            string
	CoinTypes       []*big.Int
	Signature       []byte
}

func NewSetNameForAddrWithSignatureRequest(contract, addr *types.Address, signatureExpiry uint64, name string, coinTypes []*big.Int, signature []byte) *SetNameForAddrWithSignatureRequest {
	return &SetNameForAddrWithSignatureRequest{
		Contract:        contract,
		Addr:            addr,
		SignatureExpiry: signatureExpiry,
		Name:            name,
		CoinTypes:       coinTypes,
		Signature:       signature,
	}
}

func (r *SetNameForAddrWithSignatureRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if r.Addr == nil {
		return fmt.Errorf("%w: addr is nil", bind.ErrInvalidRequest)
	}
	if len(r.CoinTypes) == 0 {
		return fmt.Errorf("%w: coinTypes is empty", bind.ErrInvalidRequest)
	}
	for i, ct := range r.CoinTypes {
		if ct == nil || ct.Sign() < 0 || ct.BitLen() > 256 {
			return fmt.Errorf("%w: coinTypes[%d] is not a uint256", bind.ErrInvalidRequest, i)
		}
	}
	if len(r.Signature) < 32 {
		return fmt.Errorf("%w: signature is shorter than 32 bytes", bind.ErrInvalidRequest)
	}

	return nil
}

// SetNameForOwnableWithSignatureRequest is the input of setNameForOwnableWithSignature on Contract: Signature by Owner, the Ownable owner of ContractAddr, over SetNameForOwnableHash.
type SetNameForOwnableWithSignatureRequest struct {
	Contract        *types.Address
	ContractAddr    *types.Address
	Owner           *types.Address
	SignatureExpiry uint64
	Name            string
	CoinTypes       []*big.Int
	Signature       []byte
}

func NewSetNameForOwnableWithSignatureRequest(contract, contractAddr, owner *types.Address, signatureExpiry uint64, name string, coinTypes []*big.Int, signature []byte) *SetNameForOwnableWithSignatureRequest {
	return &SetNameForOwnableWithSignatureRequest{
		Contract:        contract,
		ContractAddr:    contractAddr,
		Owner:           owner,
		SignatureExpiry: signatureExpiry,
		Name:            name,
		CoinTypes:       coinTypes,
		Signature:       signature,
	}
}

func (r *SetNameForOwnableWithSignatureRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if r.ContractAddr == nil {
		return fmt.Errorf("%w: contractAddr is nil", bind.ErrInvalidRequest)
	}
	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}
	if len(r.CoinTypes) == 0 {
		return fmt.Errorf("%w: coinTypes is empty", bind.ErrInvalidRequest)
	}
	for i, ct := range r.CoinTypes {
		if ct == nil || ct.Sign() < 0 || ct.BitLen() > 256 {
			return fmt.Errorf("%w: coinTypes[%d] is not a uint256", bind.ErrInvalidRequest, i)
		}
	}
	if len(r.Signature) < 32 {
		return fmt.Errorf("%w: signature is shorter than 32 bytes", bind.ErrInvalidRequest)
	}

	return nil
}

// NameForAddrChangedEvent is NameForAddrChanged(addr indexed, name).
type NameForAddrChangedEvent struct {
	Contract *types.Address
	Addr     *types.Address
	Name     string
}

func NewNameForAddrChangedEvent(contract, addr *types.Address, name string) *NameForAddrChangedEvent {
	return &NameForAddrChangedEvent{
		Contract: contract,
		Addr:     addr,
		Name:     name,
	}
}
