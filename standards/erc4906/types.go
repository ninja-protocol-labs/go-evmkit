package erc4906

import (
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// MetadataUpdateEvent is IERC4906's MetadataUpdate(uint256 _tokenId): TokenID's metadata changed on Contract.
type MetadataUpdateEvent struct {
	Contract *types.Address
	TokenID  *big.Int
}

func NewMetadataUpdateEvent(contract *types.Address, tokenID *big.Int) *MetadataUpdateEvent {
	return &MetadataUpdateEvent{
		Contract: contract,
		TokenID:  tokenID,
	}
}

// BatchMetadataUpdateEvent is IERC4906's BatchMetadataUpdate(uint256 _fromTokenId, uint256 _toTokenId): the inclusive range's metadata changed.
type BatchMetadataUpdateEvent struct {
	Contract    *types.Address
	FromTokenID *big.Int
	ToTokenID   *big.Int
}

func NewBatchMetadataUpdateEvent(contract *types.Address, fromTokenID, toTokenID *big.Int) *BatchMetadataUpdateEvent {
	return &BatchMetadataUpdateEvent{
		Contract:    contract,
		FromTokenID: fromTokenID,
		ToTokenID:   toTokenID,
	}
}

// Contains reports whether tokenID lies in the event's inclusive range, which contains nothing when From is above To.
func (e *BatchMetadataUpdateEvent) Contains(tokenID *big.Int) bool {
	if e == nil || e.FromTokenID == nil || e.ToTokenID == nil || tokenID == nil {
		return false
	}
	return ops.BigLte(e.FromTokenID, tokenID) && ops.BigLte(tokenID, e.ToTokenID)
}
