package eip7702

import (
	"fmt"
	"math"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// NewAuthorization returns an unsigned authorization delegating to delegate on chainID only, where chainID must be in [1, 2^256).
func NewAuthorization(chainID *big.Int, delegate *types.Address, nonce uint64) (*core.Authorization, error) {
	if delegate.IsZero() {
		return nil, fmt.Errorf("eip7702: newAuthorization: %w", ErrInvalidDelegate)
	}

	if !ops.IsUint(chainID, 256) || ops.BigIsZero(chainID) {
		return nil, fmt.Errorf("eip7702: newAuthorization: %w", ErrInvalidChainID)
	}
	if nonce == math.MaxUint64 {
		return nil, fmt.Errorf("eip7702: newAuthorization: %w", ErrInvalidNonce)
	}

	return core.NewAuthorization(chainID, delegate, nonce), nil
}

// NewRevocation returns an unsigned authorization that clears the delegation on chainID, which must be in [1, 2^256).
func NewRevocation(chainID *big.Int, nonce uint64) (*core.Authorization, error) {
	if !ops.IsUint(chainID, 256) || ops.BigIsZero(chainID) {
		return nil, fmt.Errorf("eip7702: newRevocation: %w", ErrInvalidChainID)
	}
	if nonce == math.MaxUint64 {
		return nil, fmt.Errorf("eip7702: newRevocation: %w", ErrInvalidNonce)
	}

	return core.NewAuthorization(chainID, types.ZeroAddress(), nonce), nil
}

// SelfAuthorizationNonce returns txNonce+1, the nonce of the first authorization signed by the tx sender, and each later one from the sender takes the next.
func SelfAuthorizationNonce(txNonce uint64) (uint64, error) {
	if txNonce >= math.MaxUint64-1 {
		return 0, fmt.Errorf("eip7702: selfAuthorizationNonce: %w", ErrInvalidNonce)
	}
	return txNonce + 1, nil
}

// CheckAuthorization verifies offline that authority signed auth for exactly chainID and delegate, and high-s signatures fail recovery.
func CheckAuthorization(auth *core.Authorization, authority *types.Address, chainID *big.Int, delegate *types.Address) error {
	if auth == nil {
		return fmt.Errorf("eip7702: checkAuthorization: %w: authorization is nil", bind.ErrInvalidRequest)
	}
	if authority == nil {
		return fmt.Errorf("eip7702: checkAuthorization: %w: authority is nil", bind.ErrInvalidRequest)
	}
	if delegate == nil {
		return fmt.Errorf("eip7702: checkAuthorization: %w: delegate is nil", bind.ErrInvalidRequest)
	}
	if !ops.IsUint(chainID, 256) || ops.BigIsZero(chainID) {
		return fmt.Errorf("eip7702: checkAuthorization: %w: expected chain id must be positive", ErrInvalidChainID)
	}

	if auth.ChainID == nil || !ops.BigEq(auth.ChainID, chainID) {
		return fmt.Errorf("eip7702: checkAuthorization: %w: %v, want %s", ErrInvalidChainID, auth.ChainID, chainID)
	}
	if !auth.Address.Equal(delegate) {
		return fmt.Errorf("eip7702: checkAuthorization: %w: %v, want %s", ErrInvalidDelegate, auth.Address, delegate)
	}
	if auth.Nonce == math.MaxUint64 {
		return fmt.Errorf("eip7702: checkAuthorization: %w", ErrInvalidNonce)
	}
	if auth.Signature.IsZero() {
		return fmt.Errorf("eip7702: checkAuthorization: %w: unsigned", ErrInvalidSignature)
	}

	signer, err := auth.Authority()
	if err != nil {
		return fmt.Errorf("eip7702: checkAuthorization: %w: %w", ErrInvalidSignature, err)
	}
	if !signer.Equal(authority) {
		return fmt.Errorf("eip7702: checkAuthorization: %w: signed by %s, want %s", ErrInvalidAuthority, signer, authority)
	}
	return nil
}
