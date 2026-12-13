package core

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// Block holds the block fields common to every EVM chain; decode chain-specific fields from Raw.
type Block struct {
	Number                uint64
	Hash                  *types.Hash // nil for a pending block
	ParentHash            *types.Hash
	Timestamp             uint64
	Miner                 *types.Address // nil when the node omits it
	GasLimit              uint64
	GasUsed               uint64
	BaseFeePerGas         *big.Int // nil before London
	Difficulty            *big.Int // nil when the node omits it
	MixHash               *types.Hash
	Nonce                 []byte
	ExtraData             []byte
	LogsBloom             []byte
	Size                  uint64
	Sha3Uncles            *types.Hash
	StateRoot             *types.Hash
	TransactionsRoot      *types.Hash
	ReceiptsRoot          *types.Hash
	WithdrawalsRoot       *types.Hash // nil before Shanghai
	BlobGasUsed           uint64      // 0 before Cancun
	ExcessBlobGas         uint64      // 0 before Cancun
	ParentBeaconBlockRoot *types.Hash // nil before Cancun
	RequestsHash          *types.Hash // nil before Prague
	Uncles                []types.Hash
	Withdrawals           []Withdrawal // nil before Shanghai

	// TxHashes lists the block's transaction hashes in order, whether or not full transactions were requested.
	TxHashes []types.Hash
	// Transactions holds the full transactions when they were requested, nil otherwise.
	Transactions []TransactionInfo

	// Raw is the block object as received.
	Raw jsontext.Value
}

// Withdrawal is a consensus-layer withdrawal included in a block; Amount is in gwei.
type Withdrawal struct {
	Index          uint64
	ValidatorIndex uint64
	Address        *types.Address
	Amount         uint64
}

// Found reports whether b holds a block, false for the zero Block an unknown block's null result leaves.
func (b *Block) Found() bool {
	return b != nil && b.Raw != nil
}

// UnmarshalJSON decodes a block object with either transaction hashes or full transactions; null resets b.
func (b *Block) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*b = Block{}
		return nil
	}

	var j struct {
		Number                *string           `json:"number"`
		Hash                  *string           `json:"hash"`
		ParentHash            *string           `json:"parentHash"`
		Timestamp             *string           `json:"timestamp"`
		Miner                 *string           `json:"miner"`
		GasLimit              *string           `json:"gasLimit"`
		GasUsed               *string           `json:"gasUsed"`
		BaseFeePerGas         *string           `json:"baseFeePerGas"`
		Difficulty            *string           `json:"difficulty"`
		MixHash               *string           `json:"mixHash"`
		Nonce                 *string           `json:"nonce"`
		ExtraData             *string           `json:"extraData"`
		LogsBloom             *string           `json:"logsBloom"`
		Size                  *string           `json:"size"`
		Sha3Uncles            *string           `json:"sha3Uncles"`
		StateRoot             *string           `json:"stateRoot"`
		TransactionsRoot      *string           `json:"transactionsRoot"`
		ReceiptsRoot          *string           `json:"receiptsRoot"`
		WithdrawalsRoot       *string           `json:"withdrawalsRoot"`
		BlobGasUsed           *string           `json:"blobGasUsed"`
		ExcessBlobGas         *string           `json:"excessBlobGas"`
		ParentBeaconBlockRoot *string           `json:"parentBeaconBlockRoot"`
		RequestsHash          *string           `json:"requestsHash"`
		Uncles                []string          `json:"uncles"`
		Transactions          *[]jsontext.Value `json:"transactions"`
		Withdrawals           *[]struct {
			Index          *string `json:"index"`
			ValidatorIndex *string `json:"validatorIndex"`
			Address        *string `json:"address"`
			Amount         *string `json:"amount"`
		} `json:"withdrawals"`
	}
	if err := json.Unmarshal(data, &j); err != nil {
		return fmt.Errorf("core: block: %w", err)
	}

	var (
		out Block
		err error
	)

	if j.Number == nil {
		return fmt.Errorf("core: block: missing number")
	}
	if out.Number, err = encoding.Hex.DecodeUint64(*j.Number); err != nil {
		return fmt.Errorf("core: block: number: %w", err)
	}
	if j.ParentHash == nil {
		return fmt.Errorf("core: block: missing parentHash")
	}
	if out.ParentHash, err = types.NewHashFromHex(*j.ParentHash); err != nil {
		return fmt.Errorf("core: block: parentHash: %w", err)
	}
	if j.Timestamp == nil {
		return fmt.Errorf("core: block: missing timestamp")
	}
	if out.Timestamp, err = encoding.Hex.DecodeUint64(*j.Timestamp); err != nil {
		return fmt.Errorf("core: block: timestamp: %w", err)
	}
	if j.GasLimit == nil {
		return fmt.Errorf("core: block: missing gasLimit")
	}
	if out.GasLimit, err = encoding.Hex.DecodeUint64(*j.GasLimit); err != nil {
		return fmt.Errorf("core: block: gasLimit: %w", err)
	}
	if j.GasUsed == nil {
		return fmt.Errorf("core: block: missing gasUsed")
	}
	if out.GasUsed, err = encoding.Hex.DecodeUint64(*j.GasUsed); err != nil {
		return fmt.Errorf("core: block: gasUsed: %w", err)
	}
	if j.Transactions == nil {
		return fmt.Errorf("core: block: missing transactions")
	}

	if j.Hash != nil {
		if out.Hash, err = types.NewHashFromHex(*j.Hash); err != nil {
			return fmt.Errorf("core: block: hash: %w", err)
		}
	}
	if j.Miner != nil {
		if out.Miner, err = types.NewAddressFromHex(*j.Miner); err != nil {
			return fmt.Errorf("core: block: miner: %w", err)
		}
	}
	if j.BaseFeePerGas != nil {
		if out.BaseFeePerGas, err = encoding.Hex.DecodeBig(*j.BaseFeePerGas); err != nil {
			return fmt.Errorf("core: block: baseFeePerGas: %w", err)
		}
	}
	if j.Difficulty != nil {
		if out.Difficulty, err = encoding.Hex.DecodeBig(*j.Difficulty); err != nil {
			return fmt.Errorf("core: block: difficulty: %w", err)
		}
	}
	if j.MixHash != nil {
		if out.MixHash, err = types.NewHashFromHex(*j.MixHash); err != nil {
			return fmt.Errorf("core: block: mixHash: %w", err)
		}
	}
	if j.Nonce != nil {
		if out.Nonce, err = encoding.Hex.Decode(*j.Nonce); err != nil {
			return fmt.Errorf("core: block: nonce: %w", err)
		}
	}
	if j.ExtraData != nil {
		if out.ExtraData, err = encoding.Hex.Decode(*j.ExtraData); err != nil {
			return fmt.Errorf("core: block: extraData: %w", err)
		}
	}
	if j.LogsBloom != nil {
		if out.LogsBloom, err = encoding.Hex.Decode(*j.LogsBloom); err != nil {
			return fmt.Errorf("core: block: logsBloom: %w", err)
		}
	}
	if j.Size != nil {
		if out.Size, err = encoding.Hex.DecodeUint64(*j.Size); err != nil {
			return fmt.Errorf("core: block: size: %w", err)
		}
	}
	if j.Sha3Uncles != nil {
		if out.Sha3Uncles, err = types.NewHashFromHex(*j.Sha3Uncles); err != nil {
			return fmt.Errorf("core: block: sha3Uncles: %w", err)
		}
	}
	if j.StateRoot != nil {
		if out.StateRoot, err = types.NewHashFromHex(*j.StateRoot); err != nil {
			return fmt.Errorf("core: block: stateRoot: %w", err)
		}
	}
	if j.TransactionsRoot != nil {
		if out.TransactionsRoot, err = types.NewHashFromHex(*j.TransactionsRoot); err != nil {
			return fmt.Errorf("core: block: transactionsRoot: %w", err)
		}
	}
	if j.ReceiptsRoot != nil {
		if out.ReceiptsRoot, err = types.NewHashFromHex(*j.ReceiptsRoot); err != nil {
			return fmt.Errorf("core: block: receiptsRoot: %w", err)
		}
	}
	if j.WithdrawalsRoot != nil {
		if out.WithdrawalsRoot, err = types.NewHashFromHex(*j.WithdrawalsRoot); err != nil {
			return fmt.Errorf("core: block: withdrawalsRoot: %w", err)
		}
	}
	if j.BlobGasUsed != nil {
		if out.BlobGasUsed, err = encoding.Hex.DecodeUint64(*j.BlobGasUsed); err != nil {
			return fmt.Errorf("core: block: blobGasUsed: %w", err)
		}
	}
	if j.ExcessBlobGas != nil {
		if out.ExcessBlobGas, err = encoding.Hex.DecodeUint64(*j.ExcessBlobGas); err != nil {
			return fmt.Errorf("core: block: excessBlobGas: %w", err)
		}
	}
	if j.ParentBeaconBlockRoot != nil {
		if out.ParentBeaconBlockRoot, err = types.NewHashFromHex(*j.ParentBeaconBlockRoot); err != nil {
			return fmt.Errorf("core: block: parentBeaconBlockRoot: %w", err)
		}
	}
	if j.RequestsHash != nil {
		if out.RequestsHash, err = types.NewHashFromHex(*j.RequestsHash); err != nil {
			return fmt.Errorf("core: block: requestsHash: %w", err)
		}
	}
	for i, h := range j.Uncles {
		hash, err := types.NewHashFromHex(h)
		if err != nil {
			return fmt.Errorf("core: block: uncles[%d]: %w", i, err)
		}
		out.Uncles = append(out.Uncles, *hash)
	}
	if j.Withdrawals != nil {
		out.Withdrawals = make([]Withdrawal, len(*j.Withdrawals))
		for i, w := range *j.Withdrawals {
			if w.Index == nil {
				return fmt.Errorf("core: block: withdrawals[%d]: missing index", i)
			}
			if out.Withdrawals[i].Index, err = encoding.Hex.DecodeUint64(*w.Index); err != nil {
				return fmt.Errorf("core: block: withdrawals[%d]: index: %w", i, err)
			}
			if w.ValidatorIndex == nil {
				return fmt.Errorf("core: block: withdrawals[%d]: missing validatorIndex", i)
			}
			if out.Withdrawals[i].ValidatorIndex, err = encoding.Hex.DecodeUint64(*w.ValidatorIndex); err != nil {
				return fmt.Errorf("core: block: withdrawals[%d]: validatorIndex: %w", i, err)
			}
			if w.Address == nil {
				return fmt.Errorf("core: block: withdrawals[%d]: missing address", i)
			}
			if out.Withdrawals[i].Address, err = types.NewAddressFromHex(*w.Address); err != nil {
				return fmt.Errorf("core: block: withdrawals[%d]: address: %w", i, err)
			}
			if w.Amount == nil {
				return fmt.Errorf("core: block: withdrawals[%d]: missing amount", i)
			}
			if out.Withdrawals[i].Amount, err = encoding.Hex.DecodeUint64(*w.Amount); err != nil {
				return fmt.Errorf("core: block: withdrawals[%d]: amount: %w", i, err)
			}
		}
	}

	txs := *j.Transactions
	full := len(txs) > 0 && txs[0].Kind() == '{'
	out.TxHashes = make([]types.Hash, len(txs))
	if full {
		out.Transactions = make([]TransactionInfo, len(txs))
	}
	for i, raw := range txs {
		if !full {
			var h string
			if err := json.Unmarshal(raw, &h); err != nil {
				return fmt.Errorf("core: block: transactions[%d]: %w", i, err)
			}
			hash, err := types.NewHashFromHex(h)
			if err != nil {
				return fmt.Errorf("core: block: transactions[%d]: %w", i, err)
			}
			out.TxHashes[i] = *hash
			continue
		}
		if raw.Kind() != '{' {
			return fmt.Errorf("core: block: transactions[%d]: want a transaction object like transactions[0], got %s", i, raw.Kind())
		}
		if err := json.Unmarshal(raw, &out.Transactions[i]); err != nil {
			return fmt.Errorf("core: block: transactions[%d]: %w", i, err)
		}
		if out.Transactions[i].Hash == nil {
			return fmt.Errorf("core: block: transactions[%d]: missing hash", i)
		}
		if out.Transactions[i].BlockHash != nil && out.Hash != nil && !out.Transactions[i].BlockHash.Equal(out.Hash) {
			return fmt.Errorf("core: block: transactions[%d]: blockHash %s, block is %s", i, out.Transactions[i].BlockHash, out.Hash)
		}
		if out.Transactions[i].BlockHash != nil && out.Transactions[i].BlockNumber != out.Number {
			return fmt.Errorf("core: block: transactions[%d]: blockNumber %d, block is %d", i, out.Transactions[i].BlockNumber, out.Number)
		}
		out.TxHashes[i] = *out.Transactions[i].Hash
	}

	out.Raw = bytes.Clone(data)
	*b = out
	return nil
}
