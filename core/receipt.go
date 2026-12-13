package core

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// Receipt holds the transaction receipt fields common to every EVM chain; read chain-specific fields from Raw.
type Receipt struct {
	TxHash      *types.Hash
	BlockHash   *types.Hash
	BlockNumber uint64
	Status      bool // true for 0x1 (success), false for 0x0; anything else fails ParseReceipt
	GasUsed     uint64
	// EffectiveGasPrice is the per-gas price actually charged; nil when the node omits it.
	EffectiveGasPrice *big.Int
	ContractAddress   *types.Address // nil unless this was a contract creation
	Logs              []Log

	// Raw is the full decoded eth_getTransactionReceipt result.
	Raw map[string]any
}

// Log holds the fields common to every EVM chain's event log.
type Log struct {
	Address     *types.Address
	Topics      []*types.Hash
	Data        []byte
	BlockNumber uint64
	TxHash      *types.Hash
	LogIndex    uint64
	Removed     bool

	// Raw is the full decoded log object.
	Raw map[string]any
}

// ParseReceipt decodes an eth_getTransactionReceipt result into a Receipt.
func ParseReceipt(raw map[string]any) (*Receipt, error) {
	txHashHex, ok := raw["transactionHash"].(string)
	if !ok {
		return nil, fmt.Errorf("core: receipt: missing transactionHash")
	}
	txHash, err := types.NewHashFromHex(txHashHex)
	if err != nil {
		return nil, fmt.Errorf("core: receipt: transactionHash: %w", err)
	}

	blockHashHex, ok := raw["blockHash"].(string)
	if !ok {
		return nil, fmt.Errorf("core: receipt: missing blockHash")
	}
	blockHash, err := types.NewHashFromHex(blockHashHex)
	if err != nil {
		return nil, fmt.Errorf("core: receipt: blockHash: %w", err)
	}

	blockNumberHex, ok := raw["blockNumber"].(string)
	if !ok {
		return nil, fmt.Errorf("core: receipt: missing blockNumber")
	}
	blockNumber, err := encoding.Hex.DecodeUint64(blockNumberHex)
	if err != nil {
		return nil, fmt.Errorf("core: receipt: blockNumber: %w", err)
	}

	statusHex, ok := raw["status"].(string)
	if !ok {
		return nil, fmt.Errorf("core: receipt: missing status")
	}
	status, err := encoding.Hex.DecodeUint64(statusHex)
	if err != nil {
		return nil, fmt.Errorf("core: receipt: status: %w", err)
	}
	if status > 1 {
		return nil, fmt.Errorf("core: receipt: status %s is neither 0x0 nor 0x1", statusHex)
	}

	gasUsedHex, ok := raw["gasUsed"].(string)
	if !ok {
		return nil, fmt.Errorf("core: receipt: missing gasUsed")
	}
	gasUsed, err := encoding.Hex.DecodeUint64(gasUsedHex)
	if err != nil {
		return nil, fmt.Errorf("core: receipt: gasUsed: %w", err)
	}

	var effectiveGasPrice *big.Int
	if raw["effectiveGasPrice"] != nil {
		priceHex, ok := raw["effectiveGasPrice"].(string)
		if !ok {
			return nil, fmt.Errorf("core: receipt: effectiveGasPrice: unexpected type %T", raw["effectiveGasPrice"])
		}
		effectiveGasPrice, err = encoding.Hex.DecodeBig(priceHex)
		if err != nil {
			return nil, fmt.Errorf("core: receipt: effectiveGasPrice: %w", err)
		}
	}

	var contractAddress *types.Address
	if ca, ok := raw["contractAddress"].(string); ok && ca != "" {
		contractAddress, err = types.NewAddressFromHex(ca)
		if err != nil {
			return nil, fmt.Errorf("core: receipt: contractAddress: %w", err)
		}
	}

	var logs []Log
	if raw["logs"] != nil {
		rawLogs, ok := raw["logs"].([]any)
		if !ok {
			return nil, fmt.Errorf("core: receipt: logs: unexpected type %T", raw["logs"])
		}
		logs = make([]Log, len(rawLogs))
		for i, l := range rawLogs {
			rawLog, ok := l.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("core: receipt: logs[%d]: unexpected type %T", i, l)
			}
			log, err := ParseLog(rawLog)
			if err != nil {
				return nil, fmt.Errorf("core: receipt: logs[%d]: %w", i, err)
			}
			logs[i] = log
		}
	}

	return &Receipt{
		TxHash:            txHash,
		BlockHash:         blockHash,
		BlockNumber:       blockNumber,
		Status:            status == 1,
		GasUsed:           gasUsed,
		EffectiveGasPrice: effectiveGasPrice,
		ContractAddress:   contractAddress,
		Logs:              logs,
		Raw:               raw,
	}, nil
}

// ParseLog decodes one entry of a receipt's "logs" array into a Log.
func ParseLog(raw map[string]any) (Log, error) {
	addressHex, ok := raw["address"].(string)
	if !ok {
		return Log{}, fmt.Errorf("missing address")
	}
	address, err := types.NewAddressFromHex(addressHex)
	if err != nil {
		return Log{}, fmt.Errorf("address: %w", err)
	}

	rawTopics, ok := raw["topics"].([]any)
	if !ok {
		return Log{}, fmt.Errorf("missing topics")
	}
	topics := make([]*types.Hash, len(rawTopics))
	for i, t := range rawTopics {
		topicHex, ok := t.(string)
		if !ok {
			return Log{}, fmt.Errorf("topics[%d]: unexpected type %T", i, t)
		}
		topics[i], err = types.NewHashFromHex(topicHex)
		if err != nil {
			return Log{}, fmt.Errorf("topics[%d]: %w", i, err)
		}
	}

	dataHex, ok := raw["data"].(string)
	if !ok {
		return Log{}, fmt.Errorf("missing data")
	}
	data, err := encoding.Hex.Decode(dataHex)
	if err != nil {
		return Log{}, fmt.Errorf("data: %w", err)
	}

	blockNumberHex, ok := raw["blockNumber"].(string)
	if !ok {
		return Log{}, fmt.Errorf("missing blockNumber")
	}
	blockNumber, err := encoding.Hex.DecodeUint64(blockNumberHex)
	if err != nil {
		return Log{}, fmt.Errorf("blockNumber: %w", err)
	}

	txHashHex, ok := raw["transactionHash"].(string)
	if !ok {
		return Log{}, fmt.Errorf("missing transactionHash")
	}
	txHash, err := types.NewHashFromHex(txHashHex)
	if err != nil {
		return Log{}, fmt.Errorf("transactionHash: %w", err)
	}

	logIndexHex, ok := raw["logIndex"].(string)
	if !ok {
		return Log{}, fmt.Errorf("missing logIndex")
	}
	logIndex, err := encoding.Hex.DecodeUint64(logIndexHex)
	if err != nil {
		return Log{}, fmt.Errorf("logIndex: %w", err)
	}

	removed, _ := raw["removed"].(bool)

	return Log{
		Address:     address,
		Topics:      topics,
		Data:        data,
		BlockNumber: blockNumber,
		TxHash:      txHash,
		LogIndex:    logIndex,
		Removed:     removed,
		Raw:         raw,
	}, nil
}
