package erc5192

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// LockedRequest is locked(tokenId)'s input on Contract.
type LockedRequest struct {
	Contract *types.Address
	TokenID  *big.Int
}

func NewLockedRequest(contract *types.Address, tokenID *big.Int) *LockedRequest {
	return &LockedRequest{
		Contract: contract,
		TokenID:  tokenID,
	}
}

func (r *LockedRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.TokenID == nil {
		return fmt.Errorf("%w: token id is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.TokenID, 256) {
		return fmt.Errorf("%w: token id is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// LockedEvent is IERC5192's Locked(uint256 tokenId): TokenID became non-transferable on Contract.
type LockedEvent struct {
	Contract *types.Address
	TokenID  *big.Int
}

func NewLockedEvent(contract *types.Address, tokenID *big.Int) *LockedEvent {
	return &LockedEvent{
		Contract: contract,
		TokenID:  tokenID,
	}
}

// UnlockedEvent is IERC5192's Unlocked(uint256 tokenId): TokenID became transferable on Contract.
type UnlockedEvent struct {
	Contract *types.Address
	TokenID  *big.Int
}

func NewUnlockedEvent(contract *types.Address, tokenID *big.Int) *UnlockedEvent {
	return &UnlockedEvent{
		Contract: contract,
		TokenID:  tokenID,
	}
}
