// Package erc2771 is a client for ERC-2771 meta transactions: recipients and OpenZeppelin's ERC2771Forwarder (v5.7.0, solidity/).
package erc2771

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
)

// IERC2771 covers both sides of ERC-2771: the recipient's isTrustedForwarder (plus ERC2771Context's trustedForwarder)
// and OpenZeppelin's ERC2771Forwarder, embedding erc5267 for the domain forward requests are signed under.
type IERC2771 interface {
	erc5267.IERC5267

	IsTrustedForwarder(ctx context.Context, opts *bind.CallOptions, req *IsTrustedForwarderRequest) (bool, error)
	TrustedForwarder(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	Nonces(ctx context.Context, opts *bind.CallOptions, req *NoncesRequest) (*big.Int, error)
	Verify(ctx context.Context, opts *bind.CallOptions, req *VerifyRequest) (bool, error)
	CallExecute(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) error
	CallExecuteBatch(ctx context.Context, opts *bind.CallOptions, req *ExecuteBatchRequest) error

	Execute(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, *types.Hash, error)
	ExecuteBatch(ctx context.Context, opts *bind.TransactOptions, req *ExecuteBatchRequest) (core.Transaction, *types.Hash, error)
}

var _ IERC2771 = (*ERC2771)(nil)

// ERC2771 calls ERC-2771 recipients and forwarders over a Client; it holds no contract address.
type ERC2771 struct {
	*erc5267.ERC5267

	c rpc.Client
}

// New returns an ERC2771 calling recipients and forwarders via cli.
func New(cli rpc.Client) *ERC2771 {
	return &ERC2771{
		ERC5267: erc5267.New(cli),
		c:       cli,
	}
}

// IsTrustedForwarder reports whether req.Contract accepts meta transactions relayed by req.Forwarder.
func (e *ERC2771) IsTrustedForwarder(ctx context.Context, opts *bind.CallOptions, req *IsTrustedForwarderRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc2771: isTrustedForwarder: %w", err)
	}

	calldata, err := EncodeIsTrustedForwarder(req.Forwarder)
	if err != nil {
		return false, fmt.Errorf("erc2771: isTrustedForwarder: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc2771: isTrustedForwarder: %w", MapRevertError(err))
	}

	trusted, err := DecodeBool(data)
	if err != nil {
		return false, fmt.Errorf("erc2771: isTrustedForwarder: %w", err)
	}

	return trusted, nil
}

// TrustedForwarder returns the single forwarder an OpenZeppelin ERC2771Context recipient trusts; other recipients may not have it.
func (e *ERC2771) TrustedForwarder(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc2771: trustedForwarder: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeTrustedForwarder())
	if err != nil {
		return nil, fmt.Errorf("erc2771: trustedForwarder: %w", MapRevertError(err))
	}

	forwarder, err := DecodeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("erc2771: trustedForwarder: %w", err)
	}

	return forwarder, nil
}

// Nonces returns the nonce req.Owner's next forward request must be signed with.
func (e *ERC2771) Nonces(ctx context.Context, opts *bind.CallOptions, req *NoncesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc2771: nonces: %w", err)
	}

	calldata, err := EncodeNonces(req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc2771: nonces: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc2771: nonces: %w", MapRevertError(err))
	}

	nonce, err := DecodeNonces(data)
	if err != nil {
		return nil, fmt.Errorf("erc2771: nonces: %w", err)
	}

	return nonce, nil
}

// Verify reports whether the forwarder would execute req.Request now: the target trusts it, the deadline has not passed and the signature matches From's current nonce.
func (e *ERC2771) Verify(ctx context.Context, opts *bind.CallOptions, req *VerifyRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc2771: verify: %w", err)
	}

	calldata, err := EncodeVerify(req.Request)
	if err != nil {
		return false, fmt.Errorf("erc2771: verify: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc2771: verify: %w", MapRevertError(err))
	}

	valid, err := DecodeBool(data)
	if err != nil {
		return false, fmt.Errorf("erc2771: verify: %w", err)
	}

	return valid, nil
}

// CallExecute simulates execute(req.Request) via eth_call with msg.value set to the request's value; opts.Value must be nil.
func (e *ERC2771) CallExecute(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc2771: callExecute: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return fmt.Errorf("erc2771: callExecute: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeExecute(req.Request)
	if err != nil {
		return fmt.Errorf("erc2771: callExecute: %w", err)
	}

	callOpts := bind.NewCallOptions()
	if opts != nil {
		*callOpts = *opts
	}
	callOpts.Value = req.Request.Request.Value

	if _, err := bind.Call(ctx, e.c, callOpts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc2771: callExecute: %w", MapRevertError(err))
	}

	return nil
}

// CallExecuteBatch simulates executeBatch via eth_call with msg.value set to req.TotalValue(); opts.Value must be nil.
func (e *ERC2771) CallExecuteBatch(ctx context.Context, opts *bind.CallOptions, req *ExecuteBatchRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc2771: callExecuteBatch: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return fmt.Errorf("erc2771: callExecuteBatch: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeExecuteBatch(req.Requests, req.RefundReceiver)
	if err != nil {
		return fmt.Errorf("erc2771: callExecuteBatch: %w", err)
	}

	callOpts := bind.NewCallOptions()
	if opts != nil {
		*callOpts = *opts
	}
	callOpts.Value = req.TotalValue()

	if _, err := bind.Call(ctx, e.c, callOpts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc2771: callExecuteBatch: %w", MapRevertError(err))
	}

	return nil
}

// Execute relays req.Request through the forwarder, paid for by opts.Signer, with msg.value set to the request's value; opts.Value must be nil.
func (e *ERC2771) Execute(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc2771: execute: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, nil, fmt.Errorf("erc2771: execute: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeExecute(req.Request)
	if err != nil {
		return nil, nil, fmt.Errorf("erc2771: execute: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.Request.Request.Value
		txOpts = &o
	}

	signed, hash, err := bind.Transact(ctx, e.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc2771: execute: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// ExecuteBatch relays req.Requests in one transaction with msg.value set to req.TotalValue(); opts.Value must be nil.
func (e *ERC2771) ExecuteBatch(ctx context.Context, opts *bind.TransactOptions, req *ExecuteBatchRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc2771: executeBatch: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, nil, fmt.Errorf("erc2771: executeBatch: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeExecuteBatch(req.Requests, req.RefundReceiver)
	if err != nil {
		return nil, nil, fmt.Errorf("erc2771: executeBatch: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.TotalValue()
		txOpts = &o
	}

	signed, hash, err := bind.Transact(ctx, e.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc2771: executeBatch: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
