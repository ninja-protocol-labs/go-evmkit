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

// Receipt holds the transaction receipt fields common to every EVM chain; decode chain-specific fields from Raw.
type Receipt struct {
	Type              uint8
	TxHash            *types.Hash
	TransactionIndex  uint64
	BlockHash         *types.Hash
	BlockNumber       uint64
	From              *types.Address
	To                *types.Address // nil for a contract creation
	Status            bool           // true for 0x1 (success), false for 0x0; anything else fails decoding
	CumulativeGasUsed uint64
	GasUsed           uint64
	EffectiveGasPrice *big.Int       // nil when the node omits it
	ContractAddress   *types.Address // nil unless this was a contract creation
	LogsBloom         []byte
	BlobGasUsed       uint64   // 0 unless this was a blob transaction
	BlobGasPrice      *big.Int // nil unless this was a blob transaction
	Logs              []Log

	// Raw is the eth_getTransactionReceipt result as received.
	Raw jsontext.Value
}

// Log holds the event log fields common to every EVM chain; decode chain-specific fields from Raw.
type Log struct {
	Address          *types.Address
	Topics           []types.Hash
	Data             []byte
	BlockHash        *types.Hash // nil when the node omits it
	BlockNumber      uint64
	BlockTimestamp   uint64 // 0 when the node omits it
	TxHash           *types.Hash
	TransactionIndex uint64
	LogIndex         uint64
	Removed          bool

	// Raw is the log object as received.
	Raw jsontext.Value
}

// Mined reports whether r holds a receipt, false for the zero Receipt a pending transaction's null result leaves.
func (r *Receipt) Mined() bool {
	return r != nil && r.TxHash != nil
}

// Success reports whether r is mined with status 0x1, which says nothing about finality: a reorg can still drop the receipt.
func (r *Receipt) Success() bool {
	return r.Mined() && r.Status
}

// UnmarshalJSON decodes a receipt object, rejecting missing required fields, a status other than 0x0/0x1 and logs of another transaction; null resets r.
func (r *Receipt) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*r = Receipt{}
		return nil
	}

	var j struct {
		Type              *string `json:"type"`
		TransactionHash   *string `json:"transactionHash"`
		TransactionIndex  *string `json:"transactionIndex"`
		BlockHash         *string `json:"blockHash"`
		BlockNumber       *string `json:"blockNumber"`
		From              *string `json:"from"`
		To                *string `json:"to"`
		Status            *string `json:"status"`
		CumulativeGasUsed *string `json:"cumulativeGasUsed"`
		GasUsed           *string `json:"gasUsed"`
		EffectiveGasPrice *string `json:"effectiveGasPrice"`
		ContractAddress   *string `json:"contractAddress"`
		LogsBloom         *string `json:"logsBloom"`
		BlobGasUsed       *string `json:"blobGasUsed"`
		BlobGasPrice      *string `json:"blobGasPrice"`
		Logs              []Log   `json:"logs"`
	}
	if err := json.Unmarshal(data, &j); err != nil {
		return fmt.Errorf("core: receipt: %w", err)
	}

	var (
		out Receipt
		err error
	)

	if j.TransactionHash == nil {
		return fmt.Errorf("core: receipt: missing transactionHash")
	}
	if out.TxHash, err = types.NewHashFromHex(*j.TransactionHash); err != nil {
		return fmt.Errorf("core: receipt: transactionHash: %w", err)
	}

	if j.BlockHash == nil {
		return fmt.Errorf("core: receipt: missing blockHash")
	}
	if out.BlockHash, err = types.NewHashFromHex(*j.BlockHash); err != nil {
		return fmt.Errorf("core: receipt: blockHash: %w", err)
	}

	if j.BlockNumber == nil {
		return fmt.Errorf("core: receipt: missing blockNumber")
	}
	if out.BlockNumber, err = encoding.Hex.DecodeUint64(*j.BlockNumber); err != nil {
		return fmt.Errorf("core: receipt: blockNumber: %w", err)
	}

	if j.Status == nil {
		return fmt.Errorf("core: receipt: missing status")
	}
	status, err := encoding.Hex.DecodeUint64(*j.Status)
	if err != nil {
		return fmt.Errorf("core: receipt: status: %w", err)
	}
	if status > 1 {
		return fmt.Errorf("core: receipt: status %s is neither 0x0 nor 0x1", *j.Status)
	}
	out.Status = status == 1

	if j.GasUsed == nil {
		return fmt.Errorf("core: receipt: missing gasUsed")
	}
	if out.GasUsed, err = encoding.Hex.DecodeUint64(*j.GasUsed); err != nil {
		return fmt.Errorf("core: receipt: gasUsed: %w", err)
	}

	if j.Type != nil {
		typ, err := encoding.Hex.DecodeUint64(*j.Type)
		if err != nil {
			return fmt.Errorf("core: receipt: type: %w", err)
		}
		if typ > 0xff {
			return fmt.Errorf("core: receipt: type %s exceeds 0xff", *j.Type)
		}
		out.Type = uint8(typ)
	}
	if j.TransactionIndex != nil {
		if out.TransactionIndex, err = encoding.Hex.DecodeUint64(*j.TransactionIndex); err != nil {
			return fmt.Errorf("core: receipt: transactionIndex: %w", err)
		}
	}
	if j.From != nil {
		if out.From, err = types.NewAddressFromHex(*j.From); err != nil {
			return fmt.Errorf("core: receipt: from: %w", err)
		}
	}
	if j.To != nil && *j.To != "" {
		if out.To, err = types.NewAddressFromHex(*j.To); err != nil {
			return fmt.Errorf("core: receipt: to: %w", err)
		}
	}
	if j.CumulativeGasUsed != nil {
		if out.CumulativeGasUsed, err = encoding.Hex.DecodeUint64(*j.CumulativeGasUsed); err != nil {
			return fmt.Errorf("core: receipt: cumulativeGasUsed: %w", err)
		}
	}
	if j.EffectiveGasPrice != nil {
		if out.EffectiveGasPrice, err = encoding.Hex.DecodeBig(*j.EffectiveGasPrice); err != nil {
			return fmt.Errorf("core: receipt: effectiveGasPrice: %w", err)
		}
	}
	if j.ContractAddress != nil && *j.ContractAddress != "" {
		if out.ContractAddress, err = types.NewAddressFromHex(*j.ContractAddress); err != nil {
			return fmt.Errorf("core: receipt: contractAddress: %w", err)
		}
	}
	if j.LogsBloom != nil {
		if out.LogsBloom, err = encoding.Hex.Decode(*j.LogsBloom); err != nil {
			return fmt.Errorf("core: receipt: logsBloom: %w", err)
		}
	}
	if j.BlobGasUsed != nil {
		if out.BlobGasUsed, err = encoding.Hex.DecodeUint64(*j.BlobGasUsed); err != nil {
			return fmt.Errorf("core: receipt: blobGasUsed: %w", err)
		}
	}
	if j.BlobGasPrice != nil {
		if out.BlobGasPrice, err = encoding.Hex.DecodeBig(*j.BlobGasPrice); err != nil {
			return fmt.Errorf("core: receipt: blobGasPrice: %w", err)
		}
	}

	for i := range j.Logs {
		if err := out.CheckLog(&j.Logs[i]); err != nil {
			return fmt.Errorf("core: receipt: logs[%d]: %w", i, err)
		}
	}
	out.Logs = j.Logs
	out.Raw = bytes.Clone(data)

	*r = out
	return nil
}

// UnmarshalJSON decodes a log object, rejecting missing required fields.
func (l *Log) UnmarshalJSON(data []byte) error {
	var j struct {
		Address          *string   `json:"address"`
		Topics           *[]string `json:"topics"`
		Data             *string   `json:"data"`
		BlockHash        *string   `json:"blockHash"`
		BlockNumber      *string   `json:"blockNumber"`
		BlockTimestamp   *string   `json:"blockTimestamp"`
		TransactionHash  *string   `json:"transactionHash"`
		TransactionIndex *string   `json:"transactionIndex"`
		LogIndex         *string   `json:"logIndex"`
		Removed          bool      `json:"removed"`
	}
	if err := json.Unmarshal(data, &j); err != nil {
		return fmt.Errorf("core: log: %w", err)
	}

	var (
		out Log
		err error
	)

	if j.Address == nil {
		return fmt.Errorf("core: log: missing address")
	}
	if out.Address, err = types.NewAddressFromHex(*j.Address); err != nil {
		return fmt.Errorf("core: log: address: %w", err)
	}

	if j.Topics == nil {
		return fmt.Errorf("core: log: missing topics")
	}
	out.Topics = make([]types.Hash, len(*j.Topics))
	for i, t := range *j.Topics {
		h, err := types.NewHashFromHex(t)
		if err != nil {
			return fmt.Errorf("core: log: topics[%d]: %w", i, err)
		}
		out.Topics[i] = *h
	}

	if j.Data == nil {
		return fmt.Errorf("core: log: missing data")
	}
	if out.Data, err = encoding.Hex.Decode(*j.Data); err != nil {
		return fmt.Errorf("core: log: data: %w", err)
	}

	if j.BlockNumber == nil {
		return fmt.Errorf("core: log: missing blockNumber")
	}
	if out.BlockNumber, err = encoding.Hex.DecodeUint64(*j.BlockNumber); err != nil {
		return fmt.Errorf("core: log: blockNumber: %w", err)
	}

	if j.TransactionHash == nil {
		return fmt.Errorf("core: log: missing transactionHash")
	}
	if out.TxHash, err = types.NewHashFromHex(*j.TransactionHash); err != nil {
		return fmt.Errorf("core: log: transactionHash: %w", err)
	}

	if j.LogIndex == nil {
		return fmt.Errorf("core: log: missing logIndex")
	}
	if out.LogIndex, err = encoding.Hex.DecodeUint64(*j.LogIndex); err != nil {
		return fmt.Errorf("core: log: logIndex: %w", err)
	}

	if j.BlockHash != nil {
		if out.BlockHash, err = types.NewHashFromHex(*j.BlockHash); err != nil {
			return fmt.Errorf("core: log: blockHash: %w", err)
		}
	}
	if j.BlockTimestamp != nil {
		if out.BlockTimestamp, err = encoding.Hex.DecodeUint64(*j.BlockTimestamp); err != nil {
			return fmt.Errorf("core: log: blockTimestamp: %w", err)
		}
	}
	if j.TransactionIndex != nil {
		if out.TransactionIndex, err = encoding.Hex.DecodeUint64(*j.TransactionIndex); err != nil {
			return fmt.Errorf("core: log: transactionIndex: %w", err)
		}
	}
	out.Removed = j.Removed
	out.Raw = bytes.Clone(data)

	*l = out
	return nil
}

// CheckLog fails unless l belongs to r's transaction: same transactionHash and blockNumber, and the same blockHash when l has one; Removed is left to the caller.
func (r *Receipt) CheckLog(l *Log) error {
	if !l.TxHash.Equal(r.TxHash) {
		return fmt.Errorf("transactionHash %s, want %s", l.TxHash, r.TxHash)
	}
	if l.BlockNumber != r.BlockNumber {
		return fmt.Errorf("blockNumber %d, want %d", l.BlockNumber, r.BlockNumber)
	}
	if l.BlockHash != nil && !l.BlockHash.Equal(r.BlockHash) {
		return fmt.Errorf("blockHash %s, want %s", l.BlockHash, r.BlockHash)
	}
	return nil
}
