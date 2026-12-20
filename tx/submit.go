package tx

import (
	"context"
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// MaxTxGas is EIP-7825's per-transaction gas cap (Fusaka), which Build never buffers an estimate past, leaving a larger estimate to the chain.
const MaxTxGas uint64 = 1 << 24

var (
	// ErrBroadcastHashMismatch is wrapped by a *HashMismatchError when the node accepts raw but reports a hash other than keccak256(raw).
	ErrBroadcastHashMismatch = errors.New("tx: broadcast: node returned a different tx hash")

	// ErrSignerMismatch is returned when the signer is not the configurator's From, or the signature recovers to another address.
	ErrSignerMismatch = errors.New("tx: signer does not match sender")
)

// HashMismatchError reports a node that accepted the tx but replied Reported instead of Expected, keccak256(raw), so track Expected before resending.
type HashMismatchError struct {
	Expected *types.Hash
	Reported string
}

func (e *HashMismatchError) Error() string {
	return fmt.Sprintf("%s: got %q, want %s", ErrBroadcastHashMismatch, e.Reported, e.Expected)
}

// Unwrap returns ErrBroadcastHashMismatch, so errors.Is matches the sentinel.
func (e *HashMismatchError) Unwrap() error {
	return ErrBroadcastHashMismatch
}

// BroadcastError reports a send that failed and could not be confirmed by Hash, the signed tx's keccak256(raw).
// The tx may still be in a mempool, so track Hash before resending.
type BroadcastError struct {
	Hash      *types.Hash
	SendErr   error
	LookupErr error
}

func (e *BroadcastError) Error() string {
	return "tx: broadcast: " + e.SendErr.Error()
}

// Unwrap returns SendErr, so errors.Is and errors.As see the node's send error, while LookupErr stays a field.
func (e *BroadcastError) Unwrap() error {
	return e.SendErr
}

// Sign builds cfg with b and signs it with s, failing with ErrSignerMismatch when s is not cfg's From or the signature recovers to another address,
// and before signing with the error of the built tx's Validate for s's address, such as core.ErrNonceMax or ErrAuthorizationNonce.
func Sign(ctx context.Context, c rpc.Client, b Builder, cfg Configurator, s core.Signer) (core.Transaction, error) {
	signer, err := core.SignerAddress(s)
	if err != nil {
		return nil, fmt.Errorf("tx: sign: %w", err)
	}
	if b == nil {
		return nil, fmt.Errorf("tx: sign: builder is nil")
	}
	if cfg == nil {
		return nil, fmt.Errorf("tx: sign: configurator is nil")
	}
	if from := cfg.From(); from != nil && !from.Equal(signer) {
		return nil, fmt.Errorf("%w: signer %s, sender %s", ErrSignerMismatch, signer, from)
	}

	txn, err := b.Build(ctx, cfg, c)
	if err != nil {
		return nil, err
	}
	if err = txn.Validate(signer); err != nil {
		return nil, fmt.Errorf("tx: sign: %w", err)
	}
	if err = txn.Sign(s); err != nil {
		return nil, fmt.Errorf("tx: sign: %w", err)
	}

	sender, err := txn.Sender()
	if err != nil {
		return nil, fmt.Errorf("tx: sign: %w", err)
	}
	if !sender.Equal(signer) {
		return nil, fmt.Errorf("%w: signer %s, signature recovers to %s", ErrSignerMismatch, signer, sender)
	}
	return txn, nil
}

// Submit signs cfg through Sign and broadcasts it, so call Build, Sign, EncodeRLP and Broadcast individually to stop partway.
func Submit(ctx context.Context, c rpc.Client, b Builder, cfg Configurator, s core.Signer) (*types.Hash, error) {
	txn, err := Sign(ctx, c, b, cfg, s)
	if err != nil {
		return nil, err
	}

	raw, err := txn.EncodeRLP()
	if err != nil {
		return nil, fmt.Errorf("tx: encode: %w", err)
	}

	return Broadcast(ctx, c, raw)
}

// Broadcast sends raw via eth_sendRawTransaction and returns keccak256(raw), failing with a *HashMismatchError when the node's reply differs.
// A failed send still succeeds if GetTransaction finds and verifies a tx with that hash, otherwise a *BroadcastError carries the hash and both errors.
func Broadcast(ctx context.Context, c rpc.Client, raw []byte) (*types.Hash, error) {
	hash := core.Keccak256(raw)

	var result string
	sendErr := c.Call(ctx, rpc.ETHSendRawTransaction("send", encoding.Hex.EncodePrefixed(raw), &result))
	if sendErr == nil {
		got, err := types.NewHashFromHex(result)
		if err != nil || !got.Equal(hash) {
			return nil, &HashMismatchError{Expected: hash, Reported: result}
		}
		return hash, nil
	}

	_, lookupErr := GetTransaction(ctx, c, hash)
	if lookupErr == nil {
		return hash, nil
	}
	return nil, &BroadcastError{Hash: hash, SendErr: sendErr, LookupErr: lookupErr}
}
