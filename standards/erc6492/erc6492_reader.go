package erc6492

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var _ IERC6492Reader = (*ERC6492Reader)(nil)

// IERC6492Reader is the read surface of IERC6492.
type IERC6492Reader interface {
	ValidateSigOffchain(ctx context.Context, opts *bind.CallOptions, req *ValidateSigOffchainRequest) (bool, error)
	CallIsValidSig(ctx context.Context, opts *bind.CallOptions, req *IsValidSigRequest) (bool, error)
	CallIsValidSigWithSideEffects(ctx context.Context, opts *bind.CallOptions, req *IsValidSigWithSideEffectsRequest) (bool, error)
	CallIsValidSigImpl(ctx context.Context, opts *bind.CallOptions, req *IsValidSigImplRequest) (bool, error)
}

// ERC6492Reader implements IERC6492Reader over a Client.
type ERC6492Reader struct {
	c rpc.Client
}

// NewERC6492Reader returns an ERC6492Reader calling contracts via c.
func NewERC6492Reader(c rpc.Client) *ERC6492Reader {
	return &ERC6492Reader{
		c: c,
	}
}

// ValidateSigOffchain runs ValidateSigOffchain via an eth_call without a to, deploying or preparing a wrapped signature's account, then ERC-1271, else ecrecover.
// opts.Block and opts.StateOverride apply, while opts.From and opts.Value are ignored.
func (r *ERC6492Reader) ValidateSigOffchain(ctx context.Context, opts *bind.CallOptions, req *ValidateSigOffchainRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc6492: validateSigOffchain: %w", err)
	}
	if opts == nil {
		opts = bind.NewCallOptions()
	}
	if err := opts.StateOverride.Validate(); err != nil {
		return false, fmt.Errorf("erc6492: validateSigOffchain: %w: %w", bind.ErrInvalidOptions, err)
	}

	code, err := EncodeValidateSigOffchain(req.Signer, req.Hash, req.Signature)
	if err != nil {
		return false, fmt.Errorf("erc6492: validateSigOffchain: %w", err)
	}

	block, err := opts.BlockParam()
	if err != nil {
		return false, fmt.Errorf("erc6492: validateSigOffchain: %w", err)
	}

	var raw string
	if err := r.c.Call(ctx, rpc.ETHCall("validateSigOffchain", rpc.NewCallArgs("", "", encoding.Hex.EncodePrefixed(code)), block, opts.StateOverride, &raw)); err != nil {
		return false, fmt.Errorf("erc6492: validateSigOffchain: %w", MapRevertError(err))
	}

	data, err := encoding.Hex.Decode(raw)
	if err != nil {
		return false, fmt.Errorf("erc6492: validateSigOffchain: %w", err)
	}

	valid, err := DecodeValidateSigOffchain(data)
	if err != nil {
		return false, fmt.Errorf("erc6492: validateSigOffchain: %w", err)
	}

	return valid, nil
}

// CallIsValidSig runs isValidSig via eth_call on the singleton at req.Contract, which itself undoes a counterfactual deploy.
func (r *ERC6492Reader) CallIsValidSig(ctx context.Context, opts *bind.CallOptions, req *IsValidSigRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc6492: callIsValidSig: %w", err)
	}

	calldata, err := EncodeIsValidSig(req.Signer, req.Hash, req.Signature)
	if err != nil {
		return false, fmt.Errorf("erc6492: callIsValidSig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc6492: callIsValidSig: %w", MapRevertError(err))
	}

	out, err := DecodeIsValidSig(data)
	if err != nil {
		return false, fmt.Errorf("erc6492: callIsValidSig: %w", err)
	}

	return out, nil
}

// CallIsValidSigWithSideEffects runs isValidSigWithSideEffects via eth_call on the singleton at req.Contract.
func (r *ERC6492Reader) CallIsValidSigWithSideEffects(ctx context.Context, opts *bind.CallOptions, req *IsValidSigWithSideEffectsRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc6492: callIsValidSigWithSideEffects: %w", err)
	}

	calldata, err := EncodeIsValidSigWithSideEffects(req.Signer, req.Hash, req.Signature)
	if err != nil {
		return false, fmt.Errorf("erc6492: callIsValidSigWithSideEffects: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc6492: callIsValidSigWithSideEffects: %w", MapRevertError(err))
	}

	out, err := DecodeIsValidSigWithSideEffects(data)
	if err != nil {
		return false, fmt.Errorf("erc6492: callIsValidSigWithSideEffects: %w", err)
	}

	return out, nil
}

// CallIsValidSigImpl runs isValidSigImpl via eth_call on the singleton at req.Contract.
// With AllowSideEffects false, the one-byte revert it uses to undo a deploy is read as the result.
func (r *ERC6492Reader) CallIsValidSigImpl(ctx context.Context, opts *bind.CallOptions, req *IsValidSigImplRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc6492: callIsValidSigImpl: %w", err)
	}

	calldata, err := EncodeIsValidSigImpl(req.Signer, req.Hash, req.Signature, req.AllowSideEffects, req.TryPrepare)
	if err != nil {
		return false, fmt.Errorf("erc6492: callIsValidSigImpl: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		if valid, ok := DecodeRevertedResult(err); ok && !req.AllowSideEffects {
			return valid, nil
		}
		return false, fmt.Errorf("erc6492: callIsValidSigImpl: %w", MapRevertError(err))
	}

	out, err := DecodeIsValidSigImpl(data)
	if err != nil {
		return false, fmt.Errorf("erc6492: callIsValidSigImpl: %w", err)
	}

	return out, nil
}
