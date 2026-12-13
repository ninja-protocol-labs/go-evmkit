package core

import (
	"encoding/json/v2"
	"testing"
)

// go test -run '^$' -fuzz '^FuzzTransactionInfoUnmarshalDoesNotPanic$' -fuzztime=10s ./core
func FuzzTransactionInfoUnmarshalDoesNotPanic(f *testing.F) {
	f.Add([]byte(`null`))
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"type":"0x0","nonce":"0x0","gasPrice":"0x1","gas":"0x5208","value":"0x0","input":"0x","r":"0x1","s":"0x1","v":"0x25"}`))
	f.Add([]byte(`{"type":"0x2","chainId":"0x1","nonce":"0x0","gas":"0x5208","maxFeePerGas":"0x2","maxPriorityFeePerGas":"0x1","value":"0x0","input":"0x","accessList":[],"r":"0x1","s":"0x1","yParity":"0x0"}`))
	f.Add([]byte(`{"type":"0x4","chainId":"0x1","nonce":"0x0","gas":"0x5208","maxFeePerGas":"0x2","maxPriorityFeePerGas":"0x1","value":"0x0","input":"0x","accessList":[],"authorizationList":[{"chainId":"0x1","address":"0x0000000000000000000000000000000000000001","nonce":"0x0","yParity":"0x0","r":"0x1","s":"0x1"}],"r":"0x1","s":"0x1","yParity":"0x0"}`))
	f.Add([]byte(`{"type":"0x7e","from":"0xdeaddeaddeaddeaddeaddeaddeaddeaddead0001","value":"0x0","gas":"0x1","input":"0x","nonce":"0x1"}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		var info TransactionInfo
		if err := json.Unmarshal(data, &info); err != nil {
			return
		}
		if !info.Found() {
			return
		}
		if info.Value == nil {
			t.Fatalf("found transaction without value: %s", data)
		}
		if info.Tx != nil && byte(info.Tx.Type()) != info.Type {
			t.Fatalf("rebuilt type %d for reported type %d: %s", info.Tx.Type(), info.Type, data)
		}
	})
}
