// Package bind is the path every contract client shares: reads go through Call, writes through Transact, and multi-call previews through Simulate.
// Options borrow what With* is given and are read when the call runs, so do not change them while a call is in flight.
package bind

import (
	"errors"

	"github.com/ninja-protocol-labs/go-evmkit/core"
)

var (
	ErrInvalidOptions = errors.New("invalid options")
	// ErrChainMismatch marks an RPC endpoint serving a different chain than the caller expects.
	ErrChainMismatch = errors.New("chain mismatch")
	// ErrInvalidRequest is core.ErrInvalidRequest, so errors.Is matches either.
	ErrInvalidRequest = core.ErrInvalidRequest
)
