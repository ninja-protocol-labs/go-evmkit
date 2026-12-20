package bind

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
)

// TransactOptions configures a signed, broadcast transaction, where Signer and Template are required and Signer is the sender.
// The With methods change o in place, so build options per request instead of sharing one across goroutines.
type TransactOptions struct {
	Signer core.Signer
	// Template picks the transaction type and the chain id, nonce, gas and fee settings copied onto every call it serves.
	Template tx.Template
	// Value is msg.value in wei, where nil means zero.
	Value *big.Int
}

// NewTransactOptions returns TransactOptions with its required Signer and Template.
func NewTransactOptions(s core.Signer, t tx.Template) *TransactOptions {
	return &TransactOptions{
		Signer:   s,
		Template: t,
	}
}

// WithValue sets Value in place and returns o.
func (o *TransactOptions) WithValue(value *big.Int) *TransactOptions {
	o.Value = value
	return o
}

// From returns the address Signer signs for.
func (o *TransactOptions) From() (*types.Address, error) {
	if o == nil {
		return nil, fmt.Errorf("bind: from: %w: options is nil", ErrInvalidOptions)
	}
	from, err := core.SignerAddress(o.Signer)
	if err != nil {
		return nil, fmt.Errorf("bind: from: %w: %w", ErrInvalidOptions, err)
	}
	return from, nil
}

// Transact signs calldata to "to" (nil deploys a contract) through tx.Sign and broadcasts it.
// A failed broadcast still returns the signed transaction, whose Hash tracks it.
func Transact(ctx context.Context, c rpc.Client, opts *TransactOptions, to *types.Address, calldata []byte) (core.Transaction, error) {
	if opts == nil {
		return nil, fmt.Errorf("bind: transact: %w: options is nil", ErrInvalidOptions)
	}
	from, err := core.SignerAddress(opts.Signer)
	if err != nil {
		return nil, fmt.Errorf("bind: transact: %w: %w", ErrInvalidOptions, err)
	}
	if opts.Template == nil {
		return nil, fmt.Errorf("bind: transact: %w: template is nil", ErrInvalidOptions)
	}

	value := opts.Value
	if value == nil {
		value = big.NewInt(0)
	}

	cfg, err := opts.Template.Configure(from, to, value, calldata)
	if err != nil {
		return nil, fmt.Errorf("bind: transact: %w: %w", ErrInvalidOptions, err)
	}

	signed, err := tx.Sign(ctx, c, opts.Template.Builder(), cfg, opts.Signer)
	if err != nil {
		return nil, fmt.Errorf("bind: transact: %w", err)
	}

	raw, err := signed.EncodeRLP()
	if err != nil {
		return nil, fmt.Errorf("bind: transact: encode: %w", err)
	}

	if _, err := tx.Broadcast(ctx, c, raw); err != nil {
		return signed, fmt.Errorf("bind: transact: %w", err)
	}
	return signed, nil
}
