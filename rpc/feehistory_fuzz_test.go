package rpc

import (
	"encoding/json/v2"
	"testing"
)

// go test -run '^$' -fuzz '^FuzzFeeHistoryUnmarshalDoesNotPanic$' -fuzztime=10s ./rpc
func FuzzFeeHistoryUnmarshalDoesNotPanic(f *testing.F) {
	f.Add([]byte(`{"oldestBlock":"0x10","baseFeePerGas":["0x64","0x6e"],"gasUsedRatio":[0.5],"reward":[["0x9"]]}`))
	f.Add([]byte(`{"oldestBlock":"0x0","gasUsedRatio":[]}`))
	f.Add([]byte(`{"oldestBlock":"0x10","baseFeePerGas":["0xa","0xb"],"gasUsedRatio":[0.9,0.9],"reward":[["0x1"],["0x1"]]}`))
	f.Add([]byte(`{"oldestBlock":"0x10","baseFeePerGas":["0xa","0xb"],"gasUsedRatio":[0.5],"baseFeePerBlobGas":["0x1","0x1"],"blobGasUsedRatio":[0.1],"reward":[["0x1"]]}`))
	f.Add([]byte(`null`))
	f.Fuzz(func(t *testing.T, data []byte) {
		var h FeeHistory
		if err := json.Unmarshal(data, &h); err != nil {
			return
		}
		if h.Raw == nil {
			return
		}
		n := len(h.GasUsedRatio)
		if len(h.BaseFeePerGas) > 0 && len(h.BaseFeePerGas) != n+1 || len(h.BaseFeePerBlobGas) > 0 && len(h.BaseFeePerBlobGas) != n+1 {
			t.Fatalf("base fees do not cover %d blocks plus the next: %s", n, data)
		}
		if len(h.BlobGasUsedRatio) > 0 && len(h.BlobGasUsedRatio) != n || len(h.Reward) > 0 && len(h.Reward) != n {
			t.Fatalf("per-block arrays do not cover %d blocks: %s", n, data)
		}
		if len(h.BaseFeePerGas) > 0 && h.NextBaseFee() != h.BaseFeePerGas[n] {
			t.Fatalf("NextBaseFee is not the next block's base fee: %s", data)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzAccessListResultUnmarshalDoesNotPanic$' -fuzztime=10s ./rpc
func FuzzAccessListResultUnmarshalDoesNotPanic(f *testing.F) {
	f.Add([]byte(`{"accessList":[{"address":"0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48","storageKeys":["0x01"]}],"gasUsed":"0x6a2c"}`))
	f.Add([]byte(`{"accessList":[],"gasUsed":"0x5d1c","error":"execution reverted"}`))
	f.Add([]byte(`null`))
	f.Fuzz(func(t *testing.T, data []byte) {
		var r AccessListResult
		if err := json.Unmarshal(data, &r); err != nil {
			return
		}
		for i := range r.AccessList {
			if r.AccessList[i].Address == nil {
				t.Fatalf("accessList[%d] decoded without an address: %s", i, data)
			}
		}
		if r.Raw == nil {
			return
		}
		if _, err := json.Marshal(r.AccessList); err != nil {
			t.Fatalf("decoded list does not encode: %v: %s", err, data)
		}
	})
}
