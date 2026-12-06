package erc4361

import "errors"

// ErrInvalidMessage, etc. are the failures Parse, Validate, Check and Verify wrap, for errors.Is.
var (
	ErrInvalidMessage   = errors.New("invalid SIWE message")
	ErrExpired          = errors.New("message expired")
	ErrNotYetValid      = errors.New("message not yet valid")
	ErrDomainMismatch   = errors.New("domain does not match")
	ErrSchemeMismatch   = errors.New("scheme does not match")
	ErrURIMismatch      = errors.New("uri does not match")
	ErrNonceMismatch    = errors.New("nonce does not match")
	ErrChainIDMismatch  = errors.New("chain id does not match")
	ErrInvalidSignature = errors.New("invalid signature")
)
