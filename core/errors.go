package core

import "errors"

// ErrInvalidRequest marks caller input rejected before any RPC; bind.ErrInvalidRequest is the same value.
var ErrInvalidRequest = errors.New("invalid request")
