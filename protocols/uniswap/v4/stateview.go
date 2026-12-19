package v4

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStateView = (*StateView)(nil)

// IStateViewImmutables mirrors IImmutableState, StateView's only state.
type IStateViewImmutables interface {
	IStateViewImmutablesReader
}

// IStateViewPool mirrors IStateView's pool-wide getters.
type IStateViewPool interface {
	IStateViewPoolReader
}

// IStateViewTicks mirrors IStateView's per-tick getters.
type IStateViewTicks interface {
	IStateViewTicksReader
}

// IStateViewPositions mirrors IStateView's per-position getters, where GetPositionInfoByID is the getPositionInfo(poolId, positionId) overload.
type IStateViewPositions interface {
	IStateViewPositionsReader
}

// IStateView mirrors IStateView.
type IStateView interface {
	IStateViewImmutables
	IStateViewPool
	IStateViewTicks
	IStateViewPositions
}

// StateView calls any StateView contract over a Client, and since it declares no custom errors RPC errors pass through unwrapped.
type StateView struct {
	*StateViewImmutablesReader
	*StateViewPoolReader
	*StateViewTicksReader
	*StateViewPositionsReader
}

// NewStateView returns a StateView calling StateView contracts via c.
func NewStateView(c rpc.Client) *StateView {
	return &StateView{
		StateViewImmutablesReader: NewStateViewImmutablesReader(c),
		StateViewPoolReader:       NewStateViewPoolReader(c),
		StateViewTicksReader:      NewStateViewTicksReader(c),
		StateViewPositionsReader:  NewStateViewPositionsReader(c),
	}
}
