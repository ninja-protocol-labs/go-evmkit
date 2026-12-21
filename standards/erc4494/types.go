package erc4494

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

const (
	primaryType = "Permit"

	spenderName  = "spender"
	tokenIdName  = "tokenId"
	nonceName    = "nonce"
	deadlineName = "deadline"
)

// DefaultVersion is the reference implementation's domain version, since the spec leaves the domain open.
const DefaultVersion = "1"

// permitTypes is the EIP-712 schema for Permit.
var permitTypes = eip712.NewTypes(primaryType,
	eip712.NewField(spenderName, abi.Address.String()),
	eip712.NewField(tokenIdName, abi.Uint256.String()),
	eip712.NewField(nonceName, abi.Uint256.String()),
	eip712.NewField(deadlineName, abi.Uint256.String()),
)

// Permit is ERC-4494's signable struct: the owner of TokenID approves Spender until Deadline at the token's current Nonce.
type Permit struct {
	Spender  *types.Address
	TokenID  *big.Int
	Nonce    *big.Int
	Deadline *big.Int
}

func NewPermit(spender *types.Address, tokenID, nonce, deadline *big.Int) *Permit {
	return &Permit{
		Spender:  spender,
		TokenID:  tokenID,
		Nonce:    nonce,
		Deadline: deadline,
	}
}

func (p *Permit) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: permit is nil", bind.ErrInvalidRequest)
	}

	if p.Spender == nil {
		return fmt.Errorf("%w: spender is nil", bind.ErrInvalidRequest)
	}

	if p.TokenID == nil || !ops.IsUint(p.TokenID, 256) {
		return fmt.Errorf("%w: token id is nil or out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Nonce == nil || !ops.IsUint(p.Nonce, 256) {
		return fmt.Errorf("%w: nonce is nil or out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Deadline == nil || !ops.IsUint(p.Deadline, 256) {
		return fmt.Errorf("%w: deadline is nil or out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// Hash returns the signable EIP-712 digest for p under domain.
func (p *Permit) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("erc4494: hash: %w", err)
	}

	message := map[string]any{
		spenderName:  p.Spender,
		tokenIdName:  p.TokenID,
		nonceName:    p.Nonce,
		deadlineName: p.Deadline,
	}

	h, err := eip712.Hash(domain, primaryType, permitTypes, message)
	if err != nil {
		return nil, fmt.Errorf("erc4494: hash: %w", err)
	}
	return h, nil
}

// Sign returns signer's signature over p's digest, to pass to permit as LegacyBytes() (65 bytes) or CompactBytes() (EIP-2098).
func (p *Permit) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("erc4494: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("erc4494: sign: %w", err)
	}
	return sig, nil
}

// NoncesRequest is nonces(tokenId)'s input on Contract.
type NoncesRequest struct {
	Contract *types.Address
	TokenID  *big.Int
}

func NewNoncesRequest(contract *types.Address, tokenID *big.Int) *NoncesRequest {
	return &NoncesRequest{
		Contract: contract,
		TokenID:  tokenID,
	}
}

func (r *NoncesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.TokenID == nil || !ops.IsUint(r.TokenID, 256) {
		return fmt.Errorf("%w: token id is nil or out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// DomainSeparatorRequest is DOMAIN_SEPARATOR()'s input on Contract.
type DomainSeparatorRequest struct {
	Contract *types.Address
}

func NewDomainSeparatorRequest(contract *types.Address) *DomainSeparatorRequest {
	return &DomainSeparatorRequest{
		Contract: contract,
	}
}

func (r *DomainSeparatorRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// PermitRequest is permit(spender, tokenId, deadline, sig)'s input on Contract, where Signature is 65-byte, EIP-2098 or ERC-1271 bytes.
type PermitRequest struct {
	Contract  *types.Address
	Spender   *types.Address
	TokenID   *big.Int
	Deadline  *big.Int
	Signature []byte
}

func NewPermitRequest(contract, spender *types.Address, tokenID, deadline *big.Int, signature []byte) *PermitRequest {
	return &PermitRequest{
		Contract:  contract,
		Spender:   spender,
		TokenID:   tokenID,
		Deadline:  deadline,
		Signature: signature,
	}
}

func (r *PermitRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Spender == nil {
		return fmt.Errorf("%w: spender is nil", bind.ErrInvalidRequest)
	}

	if r.TokenID == nil || !ops.IsUint(r.TokenID, 256) {
		return fmt.Errorf("%w: token id is nil or out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Deadline == nil || !ops.IsUint(r.Deadline, 256) {
		return fmt.Errorf("%w: deadline is nil or out of uint256 range", bind.ErrInvalidRequest)
	}

	if len(r.Signature) == 0 {
		return fmt.Errorf("%w: signature is empty", bind.ErrInvalidRequest)
	}

	return nil
}
