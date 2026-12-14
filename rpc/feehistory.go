package rpc

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// FeeHistory is the eth_feeHistory result for blocks OldestBlock through OldestBlock+len(GasUsedRatio)-1.
type FeeHistory struct {
	OldestBlock       uint64
	BaseFeePerGas     []*big.Int // one per block plus the next block's; empty when the chain reports none
	GasUsedRatio      []float64
	BaseFeePerBlobGas []*big.Int   // one per block plus the next block's; nil before Cancun
	BlobGasUsedRatio  []float64    // nil before Cancun
	Reward            [][]*big.Int // per block, one tip per requested percentile; nil when none were requested

	// Raw is the eth_feeHistory result as received.
	Raw jsontext.Value
}

// NextBaseFee returns the base fee the node expects for the block after the window, or nil when it reports none.
func (h *FeeHistory) NextBaseFee() *big.Int {
	if h == nil || len(h.BaseFeePerGas) == 0 {
		return nil
	}
	return h.BaseFeePerGas[len(h.BaseFeePerGas)-1]
}

// UnmarshalJSON decodes an eth_feeHistory result; oldestBlock is required and every array present must fit the gasUsedRatio window.
func (h *FeeHistory) UnmarshalJSON(data []byte) error {
	var j struct {
		OldestBlock       *string    `json:"oldestBlock"`
		BaseFeePerGas     []string   `json:"baseFeePerGas"`
		GasUsedRatio      []float64  `json:"gasUsedRatio"`
		BaseFeePerBlobGas []string   `json:"baseFeePerBlobGas"`
		BlobGasUsedRatio  []float64  `json:"blobGasUsedRatio"`
		Reward            [][]string `json:"reward"`
	}
	if err := json.Unmarshal(data, &j); err != nil {
		return fmt.Errorf("rpc: feeHistory: %w", err)
	}

	var (
		out FeeHistory
		err error
	)
	if j.OldestBlock == nil {
		return fmt.Errorf("rpc: feeHistory: missing oldestBlock")
	}
	if out.OldestBlock, err = encoding.Hex.DecodeUint64(*j.OldestBlock); err != nil {
		return fmt.Errorf("rpc: feeHistory: oldestBlock: %w", err)
	}
	for i, v := range j.BaseFeePerGas {
		fee, err := encoding.Hex.DecodeBig(v)
		if err != nil {
			return fmt.Errorf("rpc: feeHistory: baseFeePerGas[%d]: %w", i, err)
		}
		out.BaseFeePerGas = append(out.BaseFeePerGas, fee)
	}
	for i, v := range j.BaseFeePerBlobGas {
		fee, err := encoding.Hex.DecodeBig(v)
		if err != nil {
			return fmt.Errorf("rpc: feeHistory: baseFeePerBlobGas[%d]: %w", i, err)
		}
		out.BaseFeePerBlobGas = append(out.BaseFeePerBlobGas, fee)
	}
	for i := range j.Reward {
		row := make([]*big.Int, len(j.Reward[i]))
		for k, v := range j.Reward[i] {
			if row[k], err = encoding.Hex.DecodeBig(v); err != nil {
				return fmt.Errorf("rpc: feeHistory: reward[%d][%d]: %w", i, k, err)
			}
		}
		out.Reward = append(out.Reward, row)
	}
	out.GasUsedRatio = j.GasUsedRatio
	out.BlobGasUsedRatio = j.BlobGasUsedRatio

	n := len(out.GasUsedRatio)
	if len(out.BaseFeePerGas) > 0 && len(out.BaseFeePerGas) != n+1 {
		return fmt.Errorf("rpc: feeHistory: %d baseFeePerGas for %d blocks, want %d", len(out.BaseFeePerGas), n, n+1)
	}
	if len(out.BaseFeePerBlobGas) > 0 && len(out.BaseFeePerBlobGas) != n+1 {
		return fmt.Errorf("rpc: feeHistory: %d baseFeePerBlobGas for %d blocks, want %d", len(out.BaseFeePerBlobGas), n, n+1)
	}
	if len(out.BlobGasUsedRatio) > 0 && len(out.BlobGasUsedRatio) != n {
		return fmt.Errorf("rpc: feeHistory: %d blobGasUsedRatio for %d blocks", len(out.BlobGasUsedRatio), n)
	}
	if len(out.Reward) > 0 && len(out.Reward) != n {
		return fmt.Errorf("rpc: feeHistory: %d reward rows for %d blocks", len(out.Reward), n)
	}

	out.Raw = bytes.Clone(data)
	*h = out
	return nil
}
