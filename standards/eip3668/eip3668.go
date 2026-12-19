// Package eip3668 is a client for EIP-3668 CCIP Read: it follows OffchainLookup reverts through gateways back to the contract's callback.
package eip3668

import (
	"context"
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// DefaultMaxLookups is the spec's suggested floor on lookups per call.
const DefaultMaxLookups = 4

var (
	// ErrSenderMismatch is returned when an OffchainLookup's sender is not the called contract, i.e. it bubbled up from a nested call.
	ErrSenderMismatch = errors.New("eip3668: OffchainLookup sender is not the called contract")
	// ErrTooManyLookups is returned when the contract keeps asking for lookups past the limit.
	ErrTooManyLookups = errors.New("eip3668: too many lookups")
)

// IEIP3668 is a CCIP Read aware eth_call.
type IEIP3668 interface {
	Call(ctx context.Context, opts *bind.CallOptions, req *CallRequest) (*CallResult, error)
}

var _ IEIP3668 = (*EIP3668)(nil)

// Option configures an EIP3668.
type Option func(*EIP3668)

// WithGateway answers lookups with gateway instead of NewHTTPGateway(nil), and servers resolving untrusted names should pass NewHTTPGateway(NewRestrictedHTTPClient(nil)).
func WithGateway(gateway Gateway) Option {
	return func(e *EIP3668) {
		e.gateway = gateway
	}
}

// WithMaxLookups sets how many lookups one call may take, where below 1 keeps DefaultMaxLookups.
func WithMaxLookups(n int) Option {
	return func(e *EIP3668) {
		if n > 0 {
			e.maxLookups = n
		}
	}
}

// EIP3668 makes CCIP Read calls over a Client and holds no contract address.
type EIP3668 struct {
	c          rpc.Client
	gateway    Gateway
	maxLookups int
}

// New returns an EIP3668 calling via c.
func New(c rpc.Client, opts ...Option) *EIP3668 {
	e := &EIP3668{
		c:          c,
		gateway:    NewHTTPGateway(nil),
		maxLookups: DefaultMaxLookups,
	}
	for _, opt := range opts {
		opt(e)
	}
	return e
}

// Call runs req like eth_call, and on OffchainLookup from req.Contract it queries the gateway and calls the callback, up to the lookup limit.
func (e *EIP3668) Call(ctx context.Context, opts *bind.CallOptions, req *CallRequest) (*CallResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip3668: call: %w", err)
	}

	calldata := req.Data
	for lookups := 0; ; lookups++ {
		out, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
		if err == nil {
			return &CallResult{Return: out, Calldata: calldata, Lookups: lookups}, nil
		}
		lookup, ok := OffchainLookupFromError(err)
		if !ok {
			return nil, fmt.Errorf("eip3668: call: %w", err)
		}
		if !lookup.Sender.Equal(req.Contract) {
			return nil, fmt.Errorf("eip3668: call: %w: %s called, %s raised it", ErrSenderMismatch, req.Contract, lookup.Sender)
		}
		if lookups == e.maxLookups {
			return nil, fmt.Errorf("eip3668: call: %w: limit %d", ErrTooManyLookups, e.maxLookups)
		}

		response, err := e.gateway.Query(ctx, lookup)
		if err != nil {
			return nil, fmt.Errorf("eip3668: call: %w", err)
		}
		if calldata, err = EncodeCallback(lookup, response); err != nil {
			return nil, fmt.Errorf("eip3668: call: %w", err)
		}
	}
}
