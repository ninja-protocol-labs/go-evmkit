package tx

import (
	"context"
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var (
	// ErrTransactionNotFound the node knows no transaction with this hash: never sent, dropped from its pool, or held by another node behind the same RPC.
	ErrTransactionNotFound = errors.New("tx: transaction not found")
	// ErrUnsupportedTxType the transaction type is not one core can rebuild (legacy, type 2 or type 4).
	ErrUnsupportedTxType = errors.New("tx: unsupported transaction type")
	// ErrTransactionHashMismatch the fields the node returned, or its hash field, do not match the hash that was asked for.
	ErrTransactionHashMismatch = errors.New("tx: transaction fields do not match the requested hash")
	// ErrTransactionSenderMismatch the node's from field is not the address that signed the transaction.
	ErrTransactionSenderMismatch = errors.New("tx: transaction from does not match its signer")
	// ErrTransactionChainMismatch the node's chainId field is not the chain the signed transaction commits to.
	ErrTransactionChainMismatch = errors.New("tx: transaction chainId does not match its signature")
)

// GetTransaction reads hash with eth_getTransactionByHash and requires a signed legacy, type-2 or type-4 transaction that hashes back to hash, with hash, from and chainId fields, when present, matching it; a missing chainId is filled from the signed transaction.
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

	h, err := info.Tx.Hash()
	if err != nil {
		return nil, fmt.Errorf("tx: get transaction: %w", err)
	}
	if !h.Equal(hash) {
		return nil, fmt.Errorf("%w: rebuilt %s, asked for %s", ErrTransactionHashMismatch, h, hash)
	}
	if info.Hash != nil && !info.Hash.Equal(hash) {
		return nil, fmt.Errorf("%w: hash field %s, asked for %s", ErrTransactionHashMismatch, info.Hash, hash)
	}
	if info.ChainID == nil {
		info.ChainID = info.Tx.Chain()
	}
	if signed := info.Tx.Chain(); ops.BigIsPositive(signed) && !ops.BigEq(signed, info.ChainID) {
		return nil, fmt.Errorf("%w: chainId field %s, signed for %s", ErrTransactionChainMismatch, info.ChainID, signed)
	}
	if info.From != nil {
		sender, err := info.Tx.Sender()
		if err != nil {
			return nil, fmt.Errorf("tx: get transaction: %w", err)
		}
		if !info.From.Equal(sender) {
			return nil, fmt.Errorf("%w: from %s, signed by %s", ErrTransactionSenderMismatch, info.From, sender)
		}
	}
	return &info, nil
}
