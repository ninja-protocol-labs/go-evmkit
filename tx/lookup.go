package tx

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/rlp"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var (
	// ErrTransactionNotFound the node knows no transaction with this hash: never sent, dropped from its pool, or held by another node behind the same RPC.
	ErrTransactionNotFound = errors.New("tx: transaction not found")
	// ErrUnsupportedTxType the transaction type is not one core can rebuild (legacy, type 2 or type 4).
	ErrUnsupportedTxType = errors.New("tx: unsupported transaction type")
	// ErrTransactionHashMismatch the fields the node returned do not hash to the hash that was asked for.
	ErrTransactionHashMismatch = errors.New("tx: transaction fields do not match the requested hash")
)

// FetchedTransaction is eth_getTransactionByHash's answer: the signed transaction, and its block once mined.
type FetchedTransaction struct {
	Tx          core.Transaction
	Pending     bool
	BlockNumber uint64
}

func NewFetchedTransaction(txn core.Transaction, pending bool, blockNumber uint64) *FetchedTransaction {
	return &FetchedTransaction{
		Tx:          txn,
		Pending:     pending,
		BlockNumber: blockNumber,
	}
}

// GetTransaction reads hash with eth_getTransactionByHash and rebuilds the signed transaction, checking it hashes back to hash.
func GetTransaction(ctx context.Context, client rpc.Client, hash *types.Hash) (*FetchedTransaction, error) {
	if hash == nil {
		return nil, fmt.Errorf("tx: get transaction: hash is nil")
	}

	var raw map[string]any
	if err := client.Call(ctx, rpc.ETHGetTransactionByHash("tx", hash.String(), &raw)); err != nil {
		return nil, fmt.Errorf("tx: get transaction: %w", err)
	}
	if raw == nil {
		return nil, fmt.Errorf("%w: %s", ErrTransactionNotFound, hash)
	}

	txn, err := ParseTransaction(raw)
	if err != nil {
		return nil, err
	}
	got, err := txn.Hash()
	if err != nil {
		return nil, fmt.Errorf("tx: get transaction: %w", err)
	}
	if !got.Equal(hash) {
		return nil, fmt.Errorf("%w: rebuilt %s, asked for %s", ErrTransactionHashMismatch, got, hash)
	}

	if raw["blockNumber"] == nil {
		return NewFetchedTransaction(txn, true, 0), nil
	}
	blockHex, ok := raw["blockNumber"].(string)
	if !ok {
		return nil, fmt.Errorf("tx: get transaction: blockNumber: unexpected type %T", raw["blockNumber"])
	}
	block, err := encoding.Hex.DecodeUint64(blockHex)
	if err != nil {
		return nil, fmt.Errorf("tx: get transaction: blockNumber: %w", err)
	}
	return NewFetchedTransaction(txn, false, block), nil
}

// ParseTransaction decodes an eth_getTransactionByHash result into a signed legacy, type-2 or type-4 transaction;
// a result without type but with gasPrice and no maxFeePerGas is legacy, and v stands in for a missing yParity.
func ParseTransaction(raw map[string]any) (core.Transaction, error) {
	typeHex, ok := raw["type"].(string)
	if !ok && raw["type"] == nil && raw["gasPrice"] != nil && raw["maxFeePerGas"] == nil {
		typeHex, ok = "0x0", true
	}
	if !ok {
		return nil, fmt.Errorf("tx: transaction: missing type")
	}
	txType, err := encoding.Hex.DecodeUint64(typeHex)
	if err != nil {
		return nil, fmt.Errorf("tx: transaction: type: %w", err)
	}
	if txType != uint64(core.LegacyTxType) && txType != uint64(core.DynamicFeeTxType) && txType != uint64(core.SetCodeTxType) {
		return nil, fmt.Errorf("%w: 0x%x", ErrUnsupportedTxType, txType)
	}

	nonceHex, ok := raw["nonce"].(string)
	if !ok {
		return nil, fmt.Errorf("tx: transaction: missing nonce")
	}
	nonce, err := encoding.Hex.DecodeUint64(nonceHex)
	if err != nil {
		return nil, fmt.Errorf("tx: transaction: nonce: %w", err)
	}

	gasHex, ok := raw["gas"].(string)
	if !ok {
		return nil, fmt.Errorf("tx: transaction: missing gas")
	}
	gas, err := encoding.Hex.DecodeUint64(gasHex)
	if err != nil {
		return nil, fmt.Errorf("tx: transaction: gas: %w", err)
	}

	valueHex, ok := raw["value"].(string)
	if !ok {
		return nil, fmt.Errorf("tx: transaction: missing value")
	}
	value, err := encoding.Hex.DecodeBig(valueHex)
	if err != nil {
		return nil, fmt.Errorf("tx: transaction: value: %w", err)
	}

	inputHex, ok := raw["input"].(string)
	if !ok {
		return nil, fmt.Errorf("tx: transaction: missing input")
	}
	input, err := encoding.Hex.Decode(inputHex)
	if err != nil {
		return nil, fmt.Errorf("tx: transaction: input: %w", err)
	}

	var to *types.Address
	if raw["to"] != nil {
		toHex, ok := raw["to"].(string)
		if !ok {
			return nil, fmt.Errorf("tx: transaction: to: unexpected type %T", raw["to"])
		}
		to, err = types.NewAddressFromHex(toHex)
		if err != nil {
			return nil, fmt.Errorf("tx: transaction: to: %w", err)
		}
	}

	rHex, ok := raw["r"].(string)
	if !ok {
		return nil, fmt.Errorf("tx: transaction: missing r")
	}
	r, err := encoding.Hex.DecodeBig(rHex)
	if err != nil {
		return nil, fmt.Errorf("tx: transaction: r: %w", err)
	}

	sHex, ok := raw["s"].(string)
	if !ok {
		return nil, fmt.Errorf("tx: transaction: missing s")
	}
	s, err := encoding.Hex.DecodeBig(sHex)
	if err != nil {
		return nil, fmt.Errorf("tx: transaction: s: %w", err)
	}

	if txType == uint64(core.LegacyTxType) {
		gasPriceHex, ok := raw["gasPrice"].(string)
		if !ok {
			return nil, fmt.Errorf("tx: transaction: missing gasPrice")
		}
		gasPrice, err := encoding.Hex.DecodeBig(gasPriceHex)
		if err != nil {
			return nil, fmt.Errorf("tx: transaction: gasPrice: %w", err)
		}

		vHex, ok := raw["v"].(string)
		if !ok {
			return nil, fmt.Errorf("tx: transaction: missing v")
		}
		v, err := encoding.Hex.DecodeBig(vHex)
		if err != nil {
			return nil, fmt.Errorf("tx: transaction: v: %w", err)
		}
		chainID := new(big.Int)
		var recID byte
		switch {
		case v.IsUint64() && (v.Uint64() == 27 || v.Uint64() == 28):
			recID = byte(v.Uint64() - 27)
		case v.Cmp(big.NewInt(35)) >= 0:
			var odd *big.Int
			chainID, odd = new(big.Int).DivMod(new(big.Int).Sub(v, big.NewInt(35)), big.NewInt(2), new(big.Int))
			recID = byte(odd.Uint64())
		default:
			return nil, fmt.Errorf("tx: transaction: invalid v %s", v)
		}
		sig, err := rlp.SignatureFromRS(r, s, recID)
		if err != nil {
			return nil, fmt.Errorf("tx: transaction: %w", err)
		}

		return &core.LegacyTx{
			ChainID:   chainID,
			Nonce:     nonce,
			GasPrice:  gasPrice,
			GasLimit:  gas,
			To:        to,
			Value:     value,
			Data:      input,
			Signature: sig,
		}, nil
	}

	chainIDHex, ok := raw["chainId"].(string)
	if !ok {
		return nil, fmt.Errorf("tx: transaction: missing chainId")
	}
	chainID, err := encoding.Hex.DecodeBig(chainIDHex)
	if err != nil {
		return nil, fmt.Errorf("tx: transaction: chainId: %w", err)
	}

	feeCapHex, ok := raw["maxFeePerGas"].(string)
	if !ok {
		return nil, fmt.Errorf("tx: transaction: missing maxFeePerGas")
	}
	feeCap, err := encoding.Hex.DecodeBig(feeCapHex)
	if err != nil {
		return nil, fmt.Errorf("tx: transaction: maxFeePerGas: %w", err)
	}

	tipHex, ok := raw["maxPriorityFeePerGas"].(string)
	if !ok {
		return nil, fmt.Errorf("tx: transaction: missing maxPriorityFeePerGas")
	}
	tip, err := encoding.Hex.DecodeBig(tipHex)
	if err != nil {
		return nil, fmt.Errorf("tx: transaction: maxPriorityFeePerGas: %w", err)
	}

	parityName := "yParity"
	if raw[parityName] == nil {
		parityName = "v"
	}
	parityHex, ok := raw[parityName].(string)
	if !ok {
		return nil, fmt.Errorf("tx: transaction: missing yParity")
	}
	parity, err := encoding.Hex.DecodeUint64(parityHex)
	if err != nil {
		return nil, fmt.Errorf("tx: transaction: %s: %w", parityName, err)
	}
	if parity > 1 {
		return nil, fmt.Errorf("tx: transaction: %s %d is neither 0 nor 1", parityName, parity)
	}
	sig, err := rlp.SignatureFromRS(r, s, byte(parity))
	if err != nil {
		return nil, fmt.Errorf("tx: transaction: %w", err)
	}

	var accessList core.AccessList
	if raw["accessList"] != nil {
		entries, ok := raw["accessList"].([]any)
		if !ok {
			return nil, fmt.Errorf("tx: transaction: accessList: unexpected type %T", raw["accessList"])
		}
		for i, e := range entries {
			entry, ok := e.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("tx: transaction: accessList[%d]: unexpected type %T", i, e)
			}
			addressHex, ok := entry["address"].(string)
			if !ok {
				return nil, fmt.Errorf("tx: transaction: accessList[%d]: missing address", i)
			}
			address, err := types.NewAddressFromHex(addressHex)
			if err != nil {
				return nil, fmt.Errorf("tx: transaction: accessList[%d]: address: %w", i, err)
			}
			tuple := core.AccessTuple{Address: address}
			if entry["storageKeys"] != nil {
				keys, ok := entry["storageKeys"].([]any)
				if !ok {
					return nil, fmt.Errorf("tx: transaction: accessList[%d]: storageKeys: unexpected type %T", i, entry["storageKeys"])
				}
				for j, k := range keys {
					keyHex, ok := k.(string)
					if !ok {
						return nil, fmt.Errorf("tx: transaction: accessList[%d].storageKeys[%d]: unexpected type %T", i, j, k)
					}
					key, err := types.NewHashFromHex(keyHex)
					if err != nil {
						return nil, fmt.Errorf("tx: transaction: accessList[%d].storageKeys[%d]: %w", i, j, err)
					}
					tuple.StorageKeys = append(tuple.StorageKeys, *key)
				}
			}
			accessList = append(accessList, tuple)
		}
	}

	if txType == uint64(core.DynamicFeeTxType) {
		return &core.DynamicFeeTx{
			ChainID:    chainID,
			Nonce:      nonce,
			GasTipCap:  tip,
			GasFeeCap:  feeCap,
			GasLimit:   gas,
			To:         to,
			Value:      value,
			Data:       input,
			AccessList: accessList,
			Signature:  sig,
		}, nil
	}

	rawAuths, ok := raw["authorizationList"].([]any)
	if !ok {
		return nil, fmt.Errorf("tx: transaction: missing authorizationList")
	}
	authList := make(core.AuthorizationList, len(rawAuths))
	for i, a := range rawAuths {
		entry, ok := a.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("tx: transaction: authorizationList[%d]: unexpected type %T", i, a)
		}

		authChainIDHex, ok := entry["chainId"].(string)
		if !ok {
			return nil, fmt.Errorf("tx: transaction: authorizationList[%d]: missing chainId", i)
		}
		authChainID, err := encoding.Hex.DecodeBig(authChainIDHex)
		if err != nil {
			return nil, fmt.Errorf("tx: transaction: authorizationList[%d]: chainId: %w", i, err)
		}

		addressHex, ok := entry["address"].(string)
		if !ok {
			return nil, fmt.Errorf("tx: transaction: authorizationList[%d]: missing address", i)
		}
		address, err := types.NewAddressFromHex(addressHex)
		if err != nil {
			return nil, fmt.Errorf("tx: transaction: authorizationList[%d]: address: %w", i, err)
		}

		authNonceHex, ok := entry["nonce"].(string)
		if !ok {
			return nil, fmt.Errorf("tx: transaction: authorizationList[%d]: missing nonce", i)
		}
		authNonce, err := encoding.Hex.DecodeUint64(authNonceHex)
		if err != nil {
			return nil, fmt.Errorf("tx: transaction: authorizationList[%d]: nonce: %w", i, err)
		}

		authParityHex, ok := entry["yParity"].(string)
		if !ok && entry["yParity"] == nil {
			authParityHex, ok = entry["v"].(string)
		}
		if !ok {
			return nil, fmt.Errorf("tx: transaction: authorizationList[%d]: missing yParity", i)
		}
		authParity, err := encoding.Hex.DecodeUint64(authParityHex)
		if err != nil {
			return nil, fmt.Errorf("tx: transaction: authorizationList[%d]: yParity: %w", i, err)
		}
		if authParity > 1 {
			return nil, fmt.Errorf("tx: transaction: authorizationList[%d]: yParity %d is neither 0 nor 1", i, authParity)
		}

		authRHex, ok := entry["r"].(string)
		if !ok {
			return nil, fmt.Errorf("tx: transaction: authorizationList[%d]: missing r", i)
		}
		authR, err := encoding.Hex.DecodeBig(authRHex)
		if err != nil {
			return nil, fmt.Errorf("tx: transaction: authorizationList[%d]: r: %w", i, err)
		}

		authSHex, ok := entry["s"].(string)
		if !ok {
			return nil, fmt.Errorf("tx: transaction: authorizationList[%d]: missing s", i)
		}
		authS, err := encoding.Hex.DecodeBig(authSHex)
		if err != nil {
			return nil, fmt.Errorf("tx: transaction: authorizationList[%d]: s: %w", i, err)
		}

		authSig, err := rlp.SignatureFromRS(authR, authS, byte(authParity))
		if err != nil {
			return nil, fmt.Errorf("tx: transaction: authorizationList[%d]: %w", i, err)
		}
		authList[i] = core.Authorization{ChainID: authChainID, Address: address, Nonce: authNonce, Signature: authSig}
	}

	return &core.SetCodeTx{
		ChainID:    chainID,
		Nonce:      nonce,
		GasTipCap:  tip,
		GasFeeCap:  feeCap,
		GasLimit:   gas,
		To:         to,
		Value:      value,
		Data:       input,
		AccessList: accessList,
		AuthList:   authList,
		Signature:  sig,
	}, nil
}
