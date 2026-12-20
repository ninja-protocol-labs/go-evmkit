package erc2309

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
)

// ConsecutiveTransferEvent is IERC2309's ConsecutiveTransfer: every token in the inclusive range moved From → To on Contract.
type ConsecutiveTransferEvent struct {
	Contract    *types.Address
	FromTokenID *big.Int
	ToTokenID   *big.Int
	From        *types.Address
	To          *types.Address
}

func NewConsecutiveTransferEvent(contract *types.Address, fromTokenID, toTokenID *big.Int, from, to *types.Address) *ConsecutiveTransferEvent {
	return &ConsecutiveTransferEvent{
		Contract:    contract,
		FromTokenID: fromTokenID,
		ToTokenID:   toTokenID,
		From:        from,
		To:          to,
	}
}

// IsMint reports whether the range was created (From is the zero address).
func (e *ConsecutiveTransferEvent) IsMint() bool {
	return e != nil && e.From.IsZero()
}

// IsBurn reports whether the range was destroyed (To is the zero address).
func (e *ConsecutiveTransferEvent) IsBurn() bool {
	return e != nil && e.To.IsZero()
}

// Contains reports whether tokenID lies in the event's inclusive range, which contains nothing when From is above To.
func (e *ConsecutiveTransferEvent) Contains(tokenID *big.Int) bool {
	if e == nil || e.FromTokenID == nil || e.ToTokenID == nil || tokenID == nil {
		return false
	}
	return ops.BigLte(e.FromTokenID, tokenID) && ops.BigLte(tokenID, e.ToTokenID)
}

// Count returns the number of tokens in the inclusive range, 0 when it is empty or unset.
func (e *ConsecutiveTransferEvent) Count() *big.Int {
	if e == nil || e.FromTokenID == nil || e.ToTokenID == nil || ops.BigGt(e.FromTokenID, e.ToTokenID) {
		return big.NewInt(0)
	}
	return ops.BigAdd(ops.BigSub(e.ToTokenID, e.FromTokenID), big.NewInt(1))
}

// Expand returns one erc721.TransferEvent per token in the range, as a Transfer-only indexer would have seen them, refusing ranges over limit tokens.
func (e *ConsecutiveTransferEvent) Expand(limit uint64) ([]erc721.TransferEvent, error) {
	if e == nil || e.FromTokenID == nil || e.ToTokenID == nil {
		return nil, fmt.Errorf("erc2309: expand: event or token range is nil")
	}
	if ops.BigGt(e.FromTokenID, e.ToTokenID) {
		return nil, fmt.Errorf("erc2309: expand: fromTokenId %s is above toTokenId %s", e.FromTokenID, e.ToTokenID)
	}
	count := e.Count()
	if !count.IsUint64() || count.Uint64() > limit {
		return nil, fmt.Errorf("erc2309: expand: range of %s tokens exceeds limit %d", count, limit)
	}

	transfers := make([]erc721.TransferEvent, 0, count.Uint64())
	one := big.NewInt(1)
	for id := ops.BigCopy(e.FromTokenID); ops.BigLte(id, e.ToTokenID); id.Add(id, one) {
		transfers = append(transfers, *erc721.NewTransferEvent(e.Contract, e.From, e.To, ops.BigCopy(id)))
	}
	return transfers, nil
}
