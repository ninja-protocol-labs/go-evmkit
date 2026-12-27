package ccip

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// TokenConfig is TokenAdminRegistry.TokenConfig, with a zero TokenPool for a registered token without a pool.
type TokenConfig struct {
	Administrator        types.Address
	PendingAdministrator types.Address
	TokenPool            types.Address
}

// TokensRequest asks the registry at Contract about several tokens at once.
type TokensRequest struct {
	Contract *types.Address
	Tokens   []types.Address
}

func NewTokensRequest(contract *types.Address, tokens []types.Address) *TokensRequest {
	return &TokensRequest{
		Contract: contract,
		Tokens:   tokens,
	}
}

func (r *TokensRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// ConfiguredTokensRequest pages the registry's tokens from StartIndex, at most MaxCount of them.
type ConfiguredTokensRequest struct {
	Contract   *types.Address
	StartIndex uint64
	MaxCount   uint64
}

func NewConfiguredTokensRequest(contract *types.Address, startIndex, maxCount uint64) *ConfiguredTokensRequest {
	return &ConfiguredTokensRequest{
		Contract:   contract,
		StartIndex: startIndex,
		MaxCount:   maxCount,
	}
}

func (r *ConfiguredTokensRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.MaxCount == 0 {
		return fmt.Errorf("%w: max count is zero", bind.ErrInvalidRequest)
	}

	return nil
}

// IsAdministratorRequest asks the registry at Contract whether Administrator administers Token.
type IsAdministratorRequest struct {
	Contract      *types.Address
	Token         *types.Address
	Administrator *types.Address
}

func NewIsAdministratorRequest(contract, token, administrator *types.Address) *IsAdministratorRequest {
	return &IsAdministratorRequest{
		Contract:      contract,
		Token:         token,
		Administrator: administrator,
	}
}

func (r *IsAdministratorRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Token == nil {
		return fmt.Errorf("%w: token is nil", bind.ErrInvalidRequest)
	}

	if r.Administrator == nil {
		return fmt.Errorf("%w: administrator is nil", bind.ErrInvalidRequest)
	}

	return nil
}
