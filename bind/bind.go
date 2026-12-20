// Package bind is the path every contract client shares: reads go through Call, writes through Transact, and multi-call previews through Simulate.
package bind

import (
	"errors"

	"github.com/ninja-protocol-labs/go-evmkit/core"
)

var (
	ErrInvalidOptions = errors.New("invalid options")
	// ErrInvalidRequest is core.ErrInvalidRequest, so errors.Is matches either.
	ErrInvalidRequest = core.ErrInvalidRequest
)
