package tx

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// MaxTxGas is EIP-7825's per-transaction gas cap (Fusaka); Pack never buffers an estimate past it.
const MaxTxGas uint64 = 1 << 24

// Builder builds a Packer for a call to "to" with data, letting callers
// (e.g. contract packages) pick a transaction type without hardcoding one.
type Builder interface {
	// ChainID sets ChainID explicitly on every Packer Build produces, skipping eth_chainId in Pack.
	ChainID(id *big.Int)
	// Nonce sets Nonce explicitly on every Packer Build produces, skipping eth_getTransactionCount in Pack.
	Nonce(nonce uint64)
	// NonceBlockTag sets the block parameter Pack passes to eth_getTransactionCount when Nonce isn't set explicitly.
	NonceBlockTag(tag string)
	// Limit sets GasLimit explicitly on every Packer Build produces, skipping eth_estimateGas in Pack.
	Limit(limit uint64)
	// Price sets feeCap (Legacy GasPrice or 1559 GasFeeCap) and tipCap (ignored for Legacy), skipping Pack's fee lookups.
	Price(feeCap, tipCap *big.Int)
	// LimitBuffer scales an estimated GasLimit by percent/100, capped at MaxTxGas; it has no effect on an explicit Limit.
	LimitBuffer(percent uint64)
	// PriceBuffer scales a fetched gas price by percent/100 on every Packer
	// Build produces: GasPrice (Legacy), or the base fee multiplier used to
	// compute GasFeeCap (DynamicFee/SetCode). It has no effect on an
	// explicit Price.
	PriceBuffer(percent uint64)
	// StateOverride sets the state override Pack passes to eth_estimateGas; it has no effect on an explicit Limit.
	StateOverride(override *rpc.StateOverride)

	// Build returns a Packer for a call to "to" with data.
	Build(from, to *types.Address, value *big.Int, data []byte) Packer
}

var (
	_ Builder = (*LegacyBuilder)(nil)
	_ Builder = (*DynamicFeeBuilder)(nil)
	_ Builder = (*SetCodeBuilder)(nil)
)

// Packer is implemented by *LegacyTxConfig, *DynamicFeeTxConfig and
// *SetCodeTxConfig.
type Packer interface {
	Pack(context.Context, rpc.Client) (core.Transaction, error)
}

var (
	_ Packer = (*LegacyTxConfig)(nil)
	_ Packer = (*DynamicFeeTxConfig)(nil)
	_ Packer = (*SetCodeTxConfig)(nil)
)

// ErrBroadcastHashMismatch the node accepted raw but reported a hash other than keccak256(raw); look the tx up by keccak256(raw) before resending.
var ErrBroadcastHashMismatch = errors.New("tx: broadcast: node returned a different tx hash")

// Submit packs cfg, signs the result with signer, and broadcasts it,
// returning its hash. Callers who need to stop partway through (sign now,
// broadcast later; inspect the raw bytes first) should call Pack, Sign,
// EncodeRLP and Broadcast individually instead.
func Submit(ctx context.Context, c rpc.Client, p Packer, s core.Signer) (*types.Hash, error) {
	txn, err := p.Pack(ctx, c)
	if err != nil {
		return nil, err
	}

	if err = txn.Sign(s); err != nil {
		return nil, fmt.Errorf("tx: sign: %w", err)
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
