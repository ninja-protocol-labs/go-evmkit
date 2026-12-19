package erc6492

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC6492Writer = (*ERC6492Writer)(nil)

// IERC6492Writer is the write surface of IERC6492.
type IERC6492Writer interface {
	IsValidSig(ctx context.Context, opts *bind.TransactOptions, req *IsValidSigRequest) (core.Transaction, error)
	IsValidSigWithSideEffects(ctx context.Context, opts *bind.TransactOptions, req *IsValidSigWithSideEffectsRequest) (core.Transaction, error)
	IsValidSigImpl(ctx context.Context, opts *bind.TransactOptions, req *IsValidSigImplRequest) (core.Transaction, error)
}

// ERC6492Writer implements IERC6492Writer over a Client.
type ERC6492Writer struct {
	c rpc.Client
}

// NewERC6492Writer returns an ERC6492Writer calling contracts via c.
func NewERC6492Writer(c rpc.Client) *ERC6492Writer {
	return &ERC6492Writer{
		c: c,
	}
}

// IsValidSig sends isValidSig on the singleton at req.Contract, signed by opts.Signer, and undoes a counterfactual deploy inside the call.
func (w *ERC6492Writer) IsValidSig(ctx context.Context, opts *bind.TransactOptions, req *IsValidSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6492: isValidSig: %w", err)
	}

	calldata, err := EncodeIsValidSig(req.Signer, req.Hash, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("erc6492: isValidSig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc6492: isValidSig: %w", MapRevertError(err))
	}

	return signed, nil
}

// IsValidSigWithSideEffects sends isValidSigWithSideEffects on the singleton at req.Contract, signed by opts.Signer, keeping a wrapped signature's factory call so it deploys the account.
func (w *ERC6492Writer) IsValidSigWithSideEffects(ctx context.Context, opts *bind.TransactOptions, req *IsValidSigWithSideEffectsRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6492: isValidSigWithSideEffects: %w", err)
	}

	calldata, err := EncodeIsValidSigWithSideEffects(req.Signer, req.Hash, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("erc6492: isValidSigWithSideEffects: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc6492: isValidSigWithSideEffects: %w", MapRevertError(err))
	}

	return signed, nil
}

// IsValidSigImpl sends isValidSigImpl on the singleton at req.Contract, signed by opts.Signer.
func (w *ERC6492Writer) IsValidSigImpl(ctx context.Context, opts *bind.TransactOptions, req *IsValidSigImplRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6492: isValidSigImpl: %w", err)
	}

	calldata, err := EncodeIsValidSigImpl(req.Signer, req.Hash, req.Signature, req.AllowSideEffects, req.TryPrepare)
	if err != nil {
		return nil, fmt.Errorf("erc6492: isValidSigImpl: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc6492: isValidSigImpl: %w", MapRevertError(err))
	}

	return signed, nil
}
