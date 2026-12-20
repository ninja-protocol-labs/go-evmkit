package unlockedmigrationcontroller

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// MigrationData is LibMigration.Data for Label's v2 registration, and Validate rejects a zero Owner, which _inject reverts with InvalidOwner.
type MigrationData struct {
	Label       string
	Owner       *types.Address
	Subregistry *types.Address
	Resolver    *types.Address
}

func NewMigrationData(label string, owner, subregistry, resolver *types.Address) *MigrationData {
	return &MigrationData{
		Label:       label,
		Owner:       owner,
		Subregistry: subregistry,
		Resolver:    resolver,
	}
}

func (d *MigrationData) Validate() error {
	if d == nil {
		return fmt.Errorf("%w: migration data is nil", bind.ErrInvalidRequest)
	}

	if d.Label == "" {
		return fmt.Errorf("%w: label is empty", bind.ErrInvalidRequest)
	}
	if d.Owner == nil || d.Owner.IsZero() {
		return fmt.Errorf("%w: owner is nil or zero", bind.ErrInvalidRequest)
	}
	if d.Subregistry == nil {
		return fmt.Errorf("%w: subregistry is nil", bind.ErrInvalidRequest)
	}
	if d.Resolver == nil {
		return fmt.Errorf("%w: resolver is nil", bind.ErrInvalidRequest)
	}

	return nil
}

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

// NamerRequest is the input of isContractNamer(Namer) on Contract.
type NamerRequest struct {
	Contract *types.Address
	Namer    *types.Address
}

func NewNamerRequest(contract, namer *types.Address) *NamerRequest {
	return &NamerRequest{
		Contract: contract,
		Namer:    namer,
	}
}

func (r *NamerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if r.Namer == nil {
		return fmt.Errorf("%w: namer is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// MigrateRequest moves From's v1 token of Data.Label from Token (the BaseRegistrar or the NameWrapper) to Controller, which registers it in v2.
type MigrateRequest struct {
	Token      *types.Address
	Controller *types.Address
	From       *types.Address
	Data       *MigrationData
}

func NewMigrateRequest(token, controller, from *types.Address, data *MigrationData) *MigrateRequest {
	return &MigrateRequest{
		Token:      token,
		Controller: controller,
		From:       from,
		Data:       data,
	}
}

func (r *MigrateRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Token == nil {
		return fmt.Errorf("%w: token is nil", bind.ErrInvalidRequest)
	}
	if r.Controller == nil {
		return fmt.Errorf("%w: controller is nil", bind.ErrInvalidRequest)
	}
	if r.From == nil {
		return fmt.Errorf("%w: from is nil", bind.ErrInvalidRequest)
	}

	return r.Data.Validate()
}

// MigrateBatchRequest moves From's wrapped v1 tokens of every Data label from the NameWrapper Token to Controller in one transfer.
type MigrateBatchRequest struct {
	Token      *types.Address
	Controller *types.Address
	From       *types.Address
	Data       []MigrationData
}

func NewMigrateBatchRequest(token, controller, from *types.Address, data []MigrationData) *MigrateBatchRequest {
	return &MigrateBatchRequest{
		Token:      token,
		Controller: controller,
		From:       from,
		Data:       data,
	}
}

func (r *MigrateBatchRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Token == nil {
		return fmt.Errorf("%w: token is nil", bind.ErrInvalidRequest)
	}
	if r.Controller == nil {
		return fmt.Errorf("%w: controller is nil", bind.ErrInvalidRequest)
	}
	if r.From == nil {
		return fmt.Errorf("%w: from is nil", bind.ErrInvalidRequest)
	}
	if len(r.Data) == 0 {
		return fmt.Errorf("%w: data is empty", bind.ErrInvalidRequest)
	}
	for i, d := range r.Data {
		if err := d.Validate(); err != nil {
			return fmt.Errorf("data[%d]: %w", i, err)
		}
	}

	return nil
}

// TokenError is NameDataMismatch(tokenId) or NameIsLocked(tokenId) and unwraps to the matching sentinel.
type TokenError struct {
	Err     error
	TokenID *big.Int
}

func NewTokenError(err error, tokenID *big.Int) *TokenError {
	return &TokenError{
		Err:     err,
		TokenID: tokenID,
	}
}

// Error formats the revert with its decoded arguments.
func (e *TokenError) Error() string {
	return fmt.Sprintf("%s: token 0x%064x", e.Err, e.TokenID)
}

// Unwrap returns Err, the sentinel for this revert, so errors.Is matches it.
func (e *TokenError) Unwrap() error {
	return e.Err
}

// UnauthorizedCallerError is UnauthorizedCaller(caller): a receiver hook was called by someone other than the v1 token contract.
type UnauthorizedCallerError struct {
	Caller *types.Address
}

func NewUnauthorizedCallerError(caller *types.Address) *UnauthorizedCallerError {
	return &UnauthorizedCallerError{
		Caller: caller,
	}
}

// Error formats the revert with its decoded arguments.
func (e *UnauthorizedCallerError) Error() string {
	return fmt.Sprintf("%s: %s", ErrUnauthorizedCaller, e.Caller)
}

// Unwrap returns ErrUnauthorizedCaller, so errors.Is matches it.
func (e *UnauthorizedCallerError) Unwrap() error {
	return ErrUnauthorizedCaller
}
