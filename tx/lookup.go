package tx

import (
	"context"
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var (
	// ErrTransactionNotFound the node knows no transaction with this hash: never sent, dropped from its pool, or held by another node behind the same RPC.
	ErrTransactionNotFound = errors.New("tx: transaction not found")
	// ErrUnsupportedTxType the transaction type is not one core can rebuild (legacy, type 2 or type 4).
	ErrUnsupportedTxType = errors.New("tx: unsupported transaction type")
	// ErrTransactionHashMismatch the fields the node returned do not hash to the hash that was asked for.
	ErrTransactionHashMismatch = errors.New("tx: transaction fields do not match the requested hash")
)

// GetTransaction reads hash with eth_getTransactionByHash and requires a signed legacy, type-2 or type-4 transaction that hashes back to hash.
func GetTransaction(ctx context.Context, client rpc.Client, hash *types.Hash) (*core.TransactionInfo, error) {
	if hash == nil {
		return nil, fmt.Errorf("tx: get transaction: hash is nil")
	}

	var info core.TransactionInfo
	if err := client.Call(ctx, rpc.ETHGetTransactionByHash("tx", hash.String(), &info)); err != nil {
		return nil, fmt.Errorf("tx: get transaction: %w", err)
	}
	if !info.Found() {
		return nil, fmt.Errorf("%w: %s", ErrTransactionNotFound, hash)
	}
	if info.Tx == nil {
		return nil, fmt.Errorf("%w: 0x%x", ErrUnsupportedTxType, info.Type)
	}

	got, err := info.Tx.Hash()
	if err != nil {
		return nil, fmt.Errorf("tx: get transaction: %w", err)
	}
	if !got.Equal(hash) {
		return nil, fmt.Errorf("%w: rebuilt %s, asked for %s", ErrTransactionHashMismatch, got, hash)
	}
	return &info, nil
}
