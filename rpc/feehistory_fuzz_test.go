package rpc

import (
	"encoding/json/v2"
	"testing"
)

// go test -run '^$' -fuzz '^FuzzFeeHistoryUnmarshalDoesNotPanic$' -fuzztime=10s ./rpc
func FuzzFeeHistoryUnmarshalDoesNotPanic(f *testing.F) {
	f.Add([]byte(`{"oldestBlock":"0x10","baseFeePerGas":["0x64","0x6e"],"gasUsedRatio":[0.5],"reward":[["0x9"]]}`))
	f.Add([]byte(`{"oldestBlock":"0x0","gasUsedRatio":[]}`))
	f.Add([]byte(`null`))
	f.Fuzz(func(t *testing.T, data []byte) {
		var h FeeHistory
		if err := json.Unmarshal(data, &h); err != nil {
			return
		}
		if h.Raw != nil && len(h.BaseFeePerGas) > 0 && h.NextBaseFee() != h.BaseFeePerGas[len(h.BaseFeePerGas)-1] {
			t.Fatalf("NextBaseFee is not the last base fee: %s", data)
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
