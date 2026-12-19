package erc2771

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC2771Reader = (*ERC2771Reader)(nil)

// IERC2771Reader is the read surface of IERC2771.
type IERC2771Reader interface {
	IsTrustedForwarder(ctx context.Context, opts *bind.CallOptions, req *IsTrustedForwarderRequest) (bool, error)
	TrustedForwarder(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	Nonces(ctx context.Context, opts *bind.CallOptions, req *NoncesRequest) (*big.Int, error)
	Verify(ctx context.Context, opts *bind.CallOptions, req *VerifyRequest) (bool, error)
	CallExecute(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) error
	CallExecuteBatch(ctx context.Context, opts *bind.CallOptions, req *ExecuteBatchRequest) error
}

// ERC2771Reader implements IERC2771Reader over a Client.
type ERC2771Reader struct {
	c rpc.Client
}

// NewERC2771Reader returns an ERC2771Reader calling contracts via c.
func NewERC2771Reader(c rpc.Client) *ERC2771Reader {
	return &ERC2771Reader{
		c: c,
	}
}

// IsTrustedForwarder reports whether req.Contract accepts meta transactions relayed by req.Forwarder.
func (r *ERC2771Reader) IsTrustedForwarder(ctx context.Context, opts *bind.CallOptions, req *IsTrustedForwarderRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc2771: isTrustedForwarder: %w", err)
	}

	calldata, err := EncodeIsTrustedForwarder(req.Forwarder)
	if err != nil {
		return false, fmt.Errorf("erc2771: isTrustedForwarder: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc2771: isTrustedForwarder: %w", MapRevertError(err))
	}

	trusted, err := DecodeBool(data)
	if err != nil {
		return false, fmt.Errorf("erc2771: isTrustedForwarder: %w", err)
	}

	return trusted, nil
}

// TrustedForwarder returns the single forwarder an OpenZeppelin ERC2771Context recipient trusts, which other recipients may not have.
func (r *ERC2771Reader) TrustedForwarder(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc2771: trustedForwarder: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTrustedForwarder())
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
func (r *ERC2771Reader) Nonces(ctx context.Context, opts *bind.CallOptions, req *NoncesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc2771: nonces: %w", err)
	}

	calldata, err := EncodeNonces(req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc2771: nonces: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC2771Reader) Verify(ctx context.Context, opts *bind.CallOptions, req *VerifyRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc2771: verify: %w", err)
	}

	calldata, err := EncodeVerify(req.Request)
	if err != nil {
		return false, fmt.Errorf("erc2771: verify: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc2771: verify: %w", MapRevertError(err))
	}

	valid, err := DecodeBool(data)
	if err != nil {
		return false, fmt.Errorf("erc2771: verify: %w", err)
	}

	return valid, nil
}

// CallExecute simulates execute(req.Request) via eth_call with msg.value set to the request's value, so opts.Value must be nil.
func (r *ERC2771Reader) CallExecute(ctx context.Context, opts *bind.CallOptions, req *ExecuteRequest) error {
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

	if _, err := bind.Call(ctx, r.c, callOpts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc2771: callExecute: %w", MapRevertError(err))
	}

	return nil
}

// CallExecuteBatch simulates executeBatch via eth_call with msg.value set to req.TotalValue(), so opts.Value must be nil.
func (r *ERC2771Reader) CallExecuteBatch(ctx context.Context, opts *bind.CallOptions, req *ExecuteBatchRequest) error {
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

	if _, err := bind.Call(ctx, r.c, callOpts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc2771: callExecuteBatch: %w", MapRevertError(err))
	}

	return nil
}
