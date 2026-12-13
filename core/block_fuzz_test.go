package core

import (
	"encoding/json/v2"
	"testing"
)

// go test -run '^$' -fuzz '^FuzzBlockUnmarshalDoesNotPanic$' -fuzztime=10s ./core
func FuzzBlockUnmarshalDoesNotPanic(f *testing.F) {
	f.Add([]byte(`null`))
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"number":"0x1","parentHash":"0x0000000000000000000000000000000000000000000000000000000000000000","timestamp":"0x1","gasLimit":"0x1","gasUsed":"0x0","transactions":["0x0000000000000000000000000000000000000000000000000000000000000001"]}`))
	f.Add([]byte(`{"number":"0x1","hash":"0x0000000000000000000000000000000000000000000000000000000000000002","parentHash":"0x0000000000000000000000000000000000000000000000000000000000000000","timestamp":"0x1","gasLimit":"0x1","gasUsed":"0x0","transactions":[{"type":"0x7e","value":"0x0","gas":"0x1","input":"0x","nonce":"0x1","hash":"0x0000000000000000000000000000000000000000000000000000000000000001","blockHash":"0x0000000000000000000000000000000000000000000000000000000000000002","blockNumber":"0x1"}],"withdrawals":[{"index":"0x1","validatorIndex":"0x2","address":"0x0000000000000000000000000000000000000001","amount":"0x3"}]}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		var b Block
		if err := json.Unmarshal(data, &b); err != nil {
			return
		}
		if !b.Found() {
			return
		}
		if b.ParentHash == nil {
			t.Fatalf("found block without parentHash: %s", data)
		}
		if b.Transactions != nil && len(b.Transactions) != len(b.TxHashes) {
			t.Fatalf("%d transactions but %d hashes: %s", len(b.Transactions), len(b.TxHashes), data)
		}
		for i := range b.Transactions {
			if !b.Transactions[i].Hash.Equal(&b.TxHashes[i]) {
				t.Fatalf("transactions[%d] hash %s, TxHashes %s: %s", i, b.Transactions[i].Hash, &b.TxHashes[i], data)
			}
		}
	})
}
