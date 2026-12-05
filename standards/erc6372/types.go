package erc6372

import (
	"errors"
	"fmt"
	"net/url"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ModeBlockNumber, etc. are the CLOCK_MODE values ERC-6372 defines.
const (
	ModeBlockNumber = "blocknumber"
	ModeTimestamp   = "timestamp"
	FromDefault     = "default"
)

// ErrInvalidClockMode means a CLOCK_MODE string is not an ERC-6372 query string with a mode.
var ErrInvalidClockMode = errors.New("invalid clock mode")

// ClockMode is a parsed CLOCK_MODE(): From is "default" (the NUMBER opcode) or a CAIP-2 chain id for blocknumber, empty otherwise.
type ClockMode struct {
	Mode string
	From string
}

func NewClockMode(mode, from string) *ClockMode {
	return &ClockMode{
		Mode: mode,
		From: from,
	}
}

// ParseClockMode parses s as ERC-6372's URL query string, e.g. "mode=blocknumber&from=default" or "mode=timestamp".
func ParseClockMode(s string) (*ClockMode, error) {
	values, err := url.ParseQuery(s)
	if err != nil {
		return nil, fmt.Errorf("erc6372: parseClockMode: %w: %w", ErrInvalidClockMode, err)
	}

	mode := values.Get("mode")
	if mode == "" {
		return nil, fmt.Errorf("erc6372: parseClockMode: %w: mode is missing in %q", ErrInvalidClockMode, s)
	}

	from := values.Get("from")
	if mode == ModeBlockNumber && from == "" {
		return nil, fmt.Errorf("erc6372: parseClockMode: %w: blocknumber mode has no from in %q", ErrInvalidClockMode, s)
	}

	return NewClockMode(mode, from), nil
}

// IsBlockNumber reports whether timepoints are this chain's block numbers (the NUMBER opcode).
func (m *ClockMode) IsBlockNumber() bool {
	return m.Mode == ModeBlockNumber && m.From == FromDefault
}

// IsTimestamp reports whether timepoints are block timestamps in seconds.
func (m *ClockMode) IsTimestamp() bool {
	return m.Mode == ModeTimestamp
}

// ClockRequest is clock()'s input on Contract.
type ClockRequest struct {
	Contract *types.Address
}

func NewClockRequest(contract *types.Address) *ClockRequest {
	return &ClockRequest{
		Contract: contract,
	}
}

func (r *ClockRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ClockModeRequest is CLOCK_MODE()'s input on Contract.
type ClockModeRequest struct {
	Contract *types.Address
}

func NewClockModeRequest(contract *types.Address) *ClockModeRequest {
	return &ClockModeRequest{
		Contract: contract,
	}
}

func (r *ClockModeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}
