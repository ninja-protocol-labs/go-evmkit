// Package erc6492 verifies signatures from accounts that may not be deployed yet with the ERC-6492 reference validator, deployless (ValidateSigOffchain) or at a UniversalSigValidator singleton; the ERC-1271 surface is promoted from an embedded *erc1271.ERC1271.
package erc6492

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// IERC6492 is implemented by *ERC6492, embedding erc1271 since ERC-6492 requires ERC-1271.
type IERC6492 interface {
	erc1271.IERC1271
	ValidateSigOffchain(ctx context.Context, opts *bind.CallOptions, req *ValidateSigOffchainRequest) (bool, error)
	CallIsValidSig(ctx context.Context, opts *bind.CallOptions, req *IsValidSigRequest) (bool, error)
	CallIsValidSigWithSideEffects(ctx context.Context, opts *bind.CallOptions, req *IsValidSigWithSideEffectsRequest) (bool, error)
	CallIsValidSigImpl(ctx context.Context, opts *bind.CallOptions, req *IsValidSigImplRequest) (bool, error)
	IsValidSig(ctx context.Context, opts *bind.TransactOptions, req *IsValidSigRequest) (core.Transaction, *types.Hash, error)
	IsValidSigWithSideEffects(ctx context.Context, opts *bind.TransactOptions, req *IsValidSigWithSideEffectsRequest) (core.Transaction, *types.Hash, error)
	IsValidSigImpl(ctx context.Context, opts *bind.TransactOptions, req *IsValidSigImplRequest) (core.Transaction, *types.Hash, error)
}

var _ IERC6492 = (*ERC6492)(nil)

// ERC6492 verifies signatures over a Client; ERC-1271 methods are promoted from the embedded *erc1271.ERC1271.
type ERC6492 struct {
	*erc1271.ERC1271
	c rpc.Client
}

// New returns an ERC6492 calling accounts via cli.
func New(cli rpc.Client) *ERC6492 {
	return &ERC6492{
		ERC1271: erc1271.New(cli),
		c:       cli,
	}
}

// ValidateSigOffchain runs ValidateSigOffchain via an eth_call without a to: a wrapped signature deploys or prepares the account in the call, then ERC-1271, else ecrecover.
// opts.From and opts.Value are ignored; opts.Block and opts.StateOverride apply.
func (e *ERC6492) ValidateSigOffchain(ctx context.Context, opts *bind.CallOptions, req *ValidateSigOffchainRequest) (bool, error) {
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

	block := opts.Block
	if block == "" {
		block = rpc.BlockTagLatest
	}

	var raw string
	if err := e.c.Call(ctx, rpc.ETHCall("validateSigOffchain", rpc.NewCallArgs("", "", encoding.Hex.EncodePrefixed(code)), block, opts.StateOverride, &raw)); err != nil {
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

// CallIsValidSig runs isValidSig via eth_call on the singleton at req.Contract; the contract itself undoes a counterfactual deploy.
func (e *ERC6492) CallIsValidSig(ctx context.Context, opts *bind.CallOptions, req *IsValidSigRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc6492: callIsValidSig: %w", err)
	}

	calldata, err := EncodeIsValidSig(req.Signer, req.Hash, req.Signature)
	if err != nil {
		return false, fmt.Errorf("erc6492: callIsValidSig: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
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
func (e *ERC6492) CallIsValidSigWithSideEffects(ctx context.Context, opts *bind.CallOptions, req *IsValidSigWithSideEffectsRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc6492: callIsValidSigWithSideEffects: %w", err)
	}

	calldata, err := EncodeIsValidSigWithSideEffects(req.Signer, req.Hash, req.Signature)
	if err != nil {
		return false, fmt.Errorf("erc6492: callIsValidSigWithSideEffects: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc6492: callIsValidSigWithSideEffects: %w", MapRevertError(err))
	}

	out, err := DecodeIsValidSigWithSideEffects(data)
	if err != nil {
		return false, fmt.Errorf("erc6492: callIsValidSigWithSideEffects: %w", err)
	}

	return out, nil
}

// CallIsValidSigImpl runs isValidSigImpl via eth_call on the singleton at req.Contract; with AllowSideEffects false, the one-byte revert it uses to undo a deploy is read as the result.
func (e *ERC6492) CallIsValidSigImpl(ctx context.Context, opts *bind.CallOptions, req *IsValidSigImplRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc6492: callIsValidSigImpl: %w", err)
	}

	calldata, err := EncodeIsValidSigImpl(req.Signer, req.Hash, req.Signature, req.AllowSideEffects, req.TryPrepare)
	if err != nil {
		return false, fmt.Errorf("erc6492: callIsValidSigImpl: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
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

// IsValidSig sends isValidSig on the singleton at req.Contract, signed by opts.Signer; a counterfactual deploy is undone inside the call.
func (e *ERC6492) IsValidSig(ctx context.Context, opts *bind.TransactOptions, req *IsValidSigRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc6492: isValidSig: %w", err)
	}

	calldata, err := EncodeIsValidSig(req.Signer, req.Hash, req.Signature)
	if err != nil {
		return nil, nil, fmt.Errorf("erc6492: isValidSig: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc6492: isValidSig: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// IsValidSigWithSideEffects sends isValidSigWithSideEffects on the singleton at req.Contract, signed by opts.Signer; a wrapped signature's factory call stays, so it deploys the account.
func (e *ERC6492) IsValidSigWithSideEffects(ctx context.Context, opts *bind.TransactOptions, req *IsValidSigWithSideEffectsRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc6492: isValidSigWithSideEffects: %w", err)
	}

	calldata, err := EncodeIsValidSigWithSideEffects(req.Signer, req.Hash, req.Signature)
	if err != nil {
		return nil, nil, fmt.Errorf("erc6492: isValidSigWithSideEffects: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc6492: isValidSigWithSideEffects: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// IsValidSigImpl sends isValidSigImpl on the singleton at req.Contract, signed by opts.Signer.
func (e *ERC6492) IsValidSigImpl(ctx context.Context, opts *bind.TransactOptions, req *IsValidSigImplRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc6492: isValidSigImpl: %w", err)
	}

	calldata, err := EncodeIsValidSigImpl(req.Signer, req.Hash, req.Signature, req.AllowSideEffects, req.TryPrepare)
	if err != nil {
		return nil, nil, fmt.Errorf("erc6492: isValidSigImpl: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc6492: isValidSigImpl: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
