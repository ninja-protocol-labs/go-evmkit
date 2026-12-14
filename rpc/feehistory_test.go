package rpc

import (
	"encoding/json/v2"
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFeeHistoryDecodesNodeAnswer(t *testing.T) {
	raw := `{"oldestBlock":"0x1406f3e","baseFeePerGas":["0x3b9aca00","0x3b9aca07","0x3a8b7d1c"],"gasUsedRatio":[0.5002,0.2421],"baseFeePerBlobGas":["0x1","0x1","0x1"],"blobGasUsedRatio":[0.1667,0],"reward":[["0x5f5e100","0x77359400"],["0x0","0x3b9aca00"]]}`
	var h FeeHistory
	require.NoError(t, json.Unmarshal([]byte(raw), &h))
	require.Equal(t, uint64(0x1406f3e), h.OldestBlock)
	require.Equal(t, []*big.Int{big.NewInt(1_000_000_000), big.NewInt(1_000_000_007), big.NewInt(0x3a8b7d1c)}, h.BaseFeePerGas)
	require.Equal(t, []float64{0.5002, 0.2421}, h.GasUsedRatio)
	require.Equal(t, []*big.Int{big.NewInt(1), big.NewInt(1), big.NewInt(1)}, h.BaseFeePerBlobGas)
	require.Equal(t, []float64{0.1667, 0}, h.BlobGasUsedRatio)
	require.Equal(t, "[[100000000 2000000000] [0 1000000000]]", fmt.Sprint(h.Reward))
	require.Zero(t, big.NewInt(0x3a8b7d1c).Cmp(h.NextBaseFee()))
	require.JSONEq(t, raw, string(h.Raw))

	var bare FeeHistory
	require.NoError(t, json.Unmarshal([]byte(`{"oldestBlock":"0x0","gasUsedRatio":[]}`), &bare))
	require.Nil(t, bare.BaseFeePerGas)
	require.Nil(t, bare.Reward)
	require.Nil(t, bare.BaseFeePerBlobGas)
	require.Nil(t, bare.NextBaseFee())

	var nilHistory *FeeHistory
	require.Nil(t, nilHistory.NextBaseFee())
}

func TestFeeHistoryRejectsMalformed(t *testing.T) {
	base := `{"oldestBlock":"0x10","baseFeePerGas":["0x64","0x6e"],"gasUsedRatio":[0.5],"baseFeePerBlobGas":["0x1","0x1"],"reward":[["0x9"]]}`
	for _, tc := range []struct {
		name    string
		raw     string
		wantErr string
	}{
		{"missing oldestBlock", strings.Replace(base, `"oldestBlock":"0x10",`, ``, 1), "rpc: feeHistory: missing oldestBlock"},
		{"bad oldestBlock", strings.Replace(base, `"0x10"`, `"0xzz"`, 1), "rpc: feeHistory: oldestBlock: "},
		{"bad base fee", strings.Replace(base, `"0x6e"`, `"nope"`, 1), "rpc: feeHistory: baseFeePerGas[1]: "},
		{"bad blob base fee", strings.Replace(base, `["0x1","0x1"]`, `["0x1","0xzz"]`, 1), "rpc: feeHistory: baseFeePerBlobGas[1]: "},
		{"bad tip", strings.Replace(base, `[["0x9"]]`, `[["0x9","0xq"]]`, 1), "rpc: feeHistory: reward[0][1]: "},
		{"base fee not a string", strings.Replace(base, `"0x6e"`, `110`, 1), "rpc: feeHistory: "},
		{"ratio not a number", strings.Replace(base, `[0.5]`, `["half"]`, 1), "rpc: feeHistory: "},
		{"no next base fee", strings.Replace(base, `"baseFeePerGas":["0x64","0x6e"]`, `"baseFeePerGas":["0x64"]`, 1), "rpc: feeHistory: 1 baseFeePerGas for 1 blocks, want 2"},
		{"extra base fee", strings.Replace(base, `"baseFeePerGas":["0x64","0x6e"]`, `"baseFeePerGas":["0x64","0x6e","0x78"]`, 1), "rpc: feeHistory: 3 baseFeePerGas for 1 blocks, want 2"},
		{"two blocks with one next base fee", strings.Replace(strings.Replace(base, `[0.5]`, `[0.9,0.9]`, 1), `[["0x9"]]`, `[["0x9"],["0x9"]]`, 1), "rpc: feeHistory: 2 baseFeePerGas for 2 blocks, want 3"},
		{"no next blob base fee", strings.Replace(base, `"baseFeePerBlobGas":["0x1","0x1"]`, `"baseFeePerBlobGas":["0x1"]`, 1), "rpc: feeHistory: 1 baseFeePerBlobGas for 1 blocks, want 2"},
		{"blob ratio for another window", strings.Replace(base, `"reward"`, `"blobGasUsedRatio":[0.1,0.2],"reward"`, 1), "rpc: feeHistory: 2 blobGasUsedRatio for 1 blocks"},
		{"reward for another window", strings.Replace(base, `[["0x9"]]`, `[["0x9"],["0x9"]]`, 1), "rpc: feeHistory: 2 reward rows for 1 blocks"},
	} {
		var h FeeHistory
		require.ErrorContains(t, json.Unmarshal([]byte(tc.raw), &h), tc.wantErr, tc.name)
		require.Nil(t, h.Raw, tc.name)
	}
}
