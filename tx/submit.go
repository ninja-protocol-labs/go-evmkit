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

// Submit builds cfg with b, signs it with s and broadcasts it, failing with ErrSignerMismatch before broadcast when s is not cfg's From;
// call Build, Sign, EncodeRLP and Broadcast individually to stop partway.
func Submit(ctx context.Context, c rpc.Client, b Builder, cfg Configurator, s core.Signer) (*types.Hash, error) {
	if s == nil {
		return nil, fmt.Errorf("tx: sign: signer is nil")
	}
	signer := core.PubkeyToAddress(s.PublicKey())

	txn, err := b.Build(ctx, cfg, c)
	if err != nil {
		return nil, err
	}
	if from := cfg.From(); from != nil && !from.Equal(signer) {
		return nil, fmt.Errorf("%w: signer %s, sender %s", ErrSignerMismatch, signer, from)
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

	var known map[string]any
	if err := c.Call(ctx, rpc.ETHGetTransactionByHash("known", hash.String(), &known)); err == nil && known != nil {
		if knownHex, ok := known["hash"].(string); ok {
			if knownHash, err := types.NewHashFromHex(knownHex); err == nil && knownHash.Equal(hash) {
				return hash, nil
			}
		}
	}
	return nil, fmt.Errorf("tx: broadcast: %w", sendErr)
}
