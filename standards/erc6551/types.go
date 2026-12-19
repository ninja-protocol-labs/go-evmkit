package erc6551

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Operation is IERC6551Executable.execute's operation code.
type Operation uint8

// Operations every IERC6551Executable account must accept, though an account may still refuse some of them.
const (
	OperationCall         Operation = 0
	OperationDelegateCall Operation = 1
	OperationCreate       Operation = 2
	OperationCreate2      Operation = 3
)

// Binding is what the registry derives a token bound account from, where Salt and ChainID let one token own several accounts.
type Binding struct {
	Implementation *types.Address
	Salt           [32]byte
	ChainID        *big.Int
	TokenContract  *types.Address
	TokenID        *big.Int
}

func NewBinding(implementation *types.Address, salt [32]byte, chainID *big.Int, tokenContract *types.Address, tokenID *big.Int) *Binding {
	return &Binding{
		Implementation: implementation,
		Salt:           salt,
		ChainID:        chainID,
		TokenContract:  tokenContract,
		TokenID:        tokenID,
	}
}

func (b *Binding) Validate() error {
	if b == nil {
		return fmt.Errorf("%w: binding is nil", bind.ErrInvalidRequest)
	}

	if b.Implementation.IsZero() {
		return fmt.Errorf("%w: implementation is zero", bind.ErrInvalidRequest)
	}

	if b.ChainID == nil || b.ChainID.Sign() < 0 || b.ChainID.BitLen() > 256 {
		return fmt.Errorf("%w: chainId must be a uint256", bind.ErrInvalidRequest)
	}

	if b.TokenContract == nil {
		return fmt.Errorf("%w: token contract is nil", bind.ErrInvalidRequest)
	}

	if b.TokenID == nil || b.TokenID.Sign() < 0 || b.TokenID.BitLen() > 256 {
		return fmt.Errorf("%w: tokenId must be a uint256", bind.ErrInvalidRequest)
	}

	return nil
}

// Token is the non-fungible token that owns an account, as token() returns it.
type Token struct {
	ChainID       *big.Int
	TokenContract *types.Address
	TokenID       *big.Int
}

func NewToken(chainID *big.Int, tokenContract *types.Address, tokenID *big.Int) *Token {
	return &Token{
		ChainID:       chainID,
		TokenContract: tokenContract,
		TokenID:       tokenID,
	}
}

// ContractRequest is a read on Contract that takes no arguments.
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

// AccountRequest is account or createAccount on the registry Contract for Binding.
type AccountRequest struct {
	Contract *types.Address
	Binding  *Binding
}

func NewAccountRequest(contract *types.Address, binding *Binding) *AccountRequest {
	return &AccountRequest{
		Contract: contract,
		Binding:  binding,
	}
}

func (r *AccountRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return r.Binding.Validate()
}

// IsValidSignerRequest is isValidSigner(Signer, Context) on the account Contract.
type IsValidSignerRequest struct {
	Contract *types.Address
	Signer   *types.Address
	Context  []byte
}

func NewIsValidSignerRequest(contract, signer *types.Address, context []byte) *IsValidSignerRequest {
	return &IsValidSignerRequest{
		Contract: contract,
		Signer:   signer,
		Context:  context,
	}
}

func (r *IsValidSignerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Signer == nil {
		return fmt.Errorf("%w: signer is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ExecuteRequest is execute(To, Value, Data, Operation) on the account Contract, while the call's own value comes from the options.
type ExecuteRequest struct {
	Contract  *types.Address
	To        *types.Address
	Value     *big.Int
	Data      []byte
	Operation Operation
}

func NewExecuteRequest(contract, to *types.Address, value *big.Int, data []byte, operation Operation) *ExecuteRequest {
	return &ExecuteRequest{
		Contract:  contract,
		To:        to,
		Value:     value,
		Data:      data,
		Operation: operation,
	}
}

func (r *ExecuteRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.To == nil {
		return fmt.Errorf("%w: to is nil", bind.ErrInvalidRequest)
	}

	if r.Value == nil || r.Value.Sign() < 0 || r.Value.BitLen() > 256 {
		return fmt.Errorf("%w: value must be a uint256", bind.ErrInvalidRequest)
	}

	return nil
}

// AccountCreatedEvent is ERC6551AccountCreated: the registry Contract deployed Account for Binding.
type AccountCreatedEvent struct {
	Contract *types.Address
	Account  *types.Address
	Binding  *Binding
}

func NewAccountCreatedEvent(contract, account *types.Address, binding *Binding) *AccountCreatedEvent {
	return &AccountCreatedEvent{
		Contract: contract,
		Account:  account,
		Binding:  binding,
	}
}
