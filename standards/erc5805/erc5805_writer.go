package erc5805

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC5805Writer = (*ERC5805Writer)(nil)

// IERC5805Writer is the write surface of IERC5805.
type IERC5805Writer interface {
	Delegate(ctx context.Context, opts *bind.TransactOptions, req *DelegateRequest) (core.Transaction, error)
	DelegateBySig(ctx context.Context, opts *bind.TransactOptions, req *DelegateBySigRequest) (core.Transaction, error)
}

// ERC5805Writer implements IERC5805Writer over a Client.
type ERC5805Writer struct {
	c rpc.Client
}

// NewERC5805Writer returns an ERC5805Writer calling contracts via c.
func NewERC5805Writer(c rpc.Client) *ERC5805Writer {
	return &ERC5805Writer{
		c: c,
	}
}

// Delegate delegates the sender's votes to req.Delegatee on req.Contract.
func (w *ERC5805Writer) Delegate(ctx context.Context, opts *bind.TransactOptions, req *DelegateRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc5805: delegate: %w", err)
	}

	calldata, err := EncodeDelegate(req.Delegatee)
	if err != nil {
		return nil, fmt.Errorf("erc5805: delegate: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc5805: delegate: %w", MapRevertError(err))
	}

	return signed, nil
}

// DelegateBySig delegates the signer's votes to req.Delegatee with the signer's Delegation signature, which anyone may relay.
func (w *ERC5805Writer) DelegateBySig(ctx context.Context, opts *bind.TransactOptions, req *DelegateBySigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc5805: delegateBySig: %w", err)
	}

	calldata, err := EncodeDelegateBySig(req.Delegatee, req.Nonce, req.Expiry, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("erc5805: delegateBySig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc5805: delegateBySig: %w", MapRevertError(err))
	}

	return signed, nil
}
