package erc5267

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

// Bits of EIP712Domain.Fields, one per EIP712Domain member the contract uses.
const (
	FieldName              byte = 0x01
	FieldVersion           byte = 0x02
	FieldChainID           byte = 0x04
	FieldVerifyingContract byte = 0x08
	FieldSalt              byte = 0x10
)

// ErrUnsupportedDomain means the reported domain cannot be expressed as an eip712.Domain: extension fields, unknown bits, no fields, or an empty name or version.
var ErrUnsupportedDomain = errors.New("unsupported EIP-712 domain")

// EIP712DomainRequest is eip712Domain()'s input on Contract.
type EIP712DomainRequest struct {
	Contract *types.Address
}

func NewEIP712DomainRequest(contract *types.Address) *EIP712DomainRequest {
	return &EIP712DomainRequest{
		Contract: contract,
	}
}

func (r *EIP712DomainRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// EIP712Domain is eip712Domain()'s raw output, where values whose Fields bit is clear are not part of the domain.
type EIP712Domain struct {
	Fields            byte
	Name              string
	Version           string
	ChainID           *big.Int
	VerifyingContract *types.Address
	Salt              *types.Hash
	Extensions        []*big.Int
}

func NewEIP712Domain(fields byte, name, version string, chainID *big.Int, verifyingContract *types.Address, salt *types.Hash, extensions []*big.Int) *EIP712Domain {
	return &EIP712Domain{
		Fields:            fields,
		Name:              name,
		Version:           version,
		ChainID:           chainID,
		VerifyingContract: verifyingContract,
		Salt:              salt,
		Extensions:        extensions,
	}
}

// Domain returns the eip712.Domain holding exactly the members Fields marks.
func (d *EIP712Domain) Domain() (*eip712.Domain, error) {
	if d == nil {
		return nil, fmt.Errorf("erc5267: domain: eip712Domain is nil")
	}
	if len(d.Extensions) > 0 {
		return nil, fmt.Errorf("erc5267: domain: %w: extensions %v", ErrUnsupportedDomain, d.Extensions)
	}
	if d.Fields&^(FieldName|FieldVersion|FieldChainID|FieldVerifyingContract|FieldSalt) != 0 {
		return nil, fmt.Errorf("erc5267: domain: %w: fields 0x%02x has unknown bits", ErrUnsupportedDomain, d.Fields)
	}
	if d.Fields == 0 {
		return nil, fmt.Errorf("erc5267: domain: %w: no fields", ErrUnsupportedDomain)
	}

	domain := new(eip712.Domain)
	if d.Fields&FieldName != 0 {
		if d.Name == "" {
			return nil, fmt.Errorf("erc5267: domain: %w: name is empty", ErrUnsupportedDomain)
		}
		domain.Name = d.Name
	}
	if d.Fields&FieldVersion != 0 {
		if d.Version == "" {
			return nil, fmt.Errorf("erc5267: domain: %w: version is empty", ErrUnsupportedDomain)
		}
		domain.Version = d.Version
	}
	if d.Fields&FieldChainID != 0 {
		domain.ChainID = d.ChainID
	}
	if d.Fields&FieldVerifyingContract != 0 {
		domain.VerifyingContract = d.VerifyingContract
	}
	if d.Fields&FieldSalt != 0 {
		domain.Salt = d.Salt
	}
	return domain, nil
}
