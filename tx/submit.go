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

// MaxTxGas is EIP-7825's per-transaction gas cap (Fusaka); Build never buffers an estimate past it.
const MaxTxGas uint64 = 1 << 24

var (
	// ErrBroadcastHashMismatch the node accepted raw but reported a hash other than keccak256(raw); look the tx up by keccak256(raw) before resending.
	ErrBroadcastHashMismatch = errors.New("tx: broadcast: node returned a different tx hash")

	// ErrSignerMismatch is returned when the signer is not the configurator's From, or the signature recovers to another address.
	ErrSignerMismatch = errors.New("tx: signer does not match sender")
)

// Sign builds cfg with b and signs it with s, failing with ErrSignerMismatch before building when s is not cfg's From
// or after signing when the signature recovers to another address, and with ErrAuthorizationNonce when a type-4 tx carries a misnumbered self authorization.
func Sign(ctx context.Context, c rpc.Client, b Builder, cfg Configurator, s core.Signer) (core.Transaction, error) {
	if s == nil {
		return nil, fmt.Errorf("tx: sign: signer is nil")
	}
	if b == nil {
		return nil, fmt.Errorf("tx: sign: builder is nil")
	}
	if cfg == nil {
		return nil, fmt.Errorf("tx: sign: configurator is nil")
	}
	signer := core.PubkeyToAddress(s.PublicKey())
	if from := cfg.From(); from != nil && !from.Equal(signer) {
		return nil, fmt.Errorf("%w: signer %s, sender %s", ErrSignerMismatch, signer, from)
	}

	txn, err := b.Build(ctx, cfg, c)
	if err != nil {
		return nil, err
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
	if sc, ok := txn.(*core.SetCodeTx); ok {
		if err = checkSelfAuthorizations(sc.AuthList, sender, sc.Nonce); err != nil {
			return nil, fmt.Errorf("tx: sign: %w", err)
		}
	}
	return txn, nil
}

// Submit signs cfg through Sign and broadcasts it; call Build, Sign, EncodeRLP and Broadcast individually to stop partway.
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

// Broadcast sends raw via eth_sendRawTransaction and returns keccak256(raw), which the node's reply must match;
// a failed send still succeeds if the node returns a tx with that hash.
func Broadcast(ctx context.Context, c rpc.Client, raw []byte) (*types.Hash, error) {
	hash := core.Keccak256(raw)

	var result string
	sendErr := c.Call(ctx, rpc.ETHSendRawTransaction("send", encoding.Hex.EncodePrefixed(raw), &result))
	if sendErr == nil {
		got, err := types.NewHashFromHex(result)
		if err != nil {
			return nil, fmt.Errorf("%w: got %q, want %s", ErrBroadcastHashMismatch, result, hash)
		}
		if !got.Equal(hash) {
			return nil, fmt.Errorf("%w: got %s, want %s", ErrBroadcastHashMismatch, got, hash)
		}
		return hash, nil
	}

	var known core.TransactionInfo
	if err := c.Call(ctx, rpc.ETHGetTransactionByHash("known", hash.String(), &known)); err == nil && known.Found() && known.Hash.Equal(hash) {
		return hash, nil
	}
	return nil, fmt.Errorf("tx: broadcast: %w", sendErr)
}
