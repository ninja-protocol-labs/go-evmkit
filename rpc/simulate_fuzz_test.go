package rpc

import (
	"encoding/json/v2"
	"testing"
)

// go test -run '^$' -fuzz '^FuzzSimulatedBlockUnmarshalDoesNotPanic$' -fuzztime=10s ./rpc
func FuzzSimulatedBlockUnmarshalDoesNotPanic(f *testing.F) {
	f.Add([]byte(`[{"number":"0x11","hash":"0xabababababababababababababababababababababababababababababababab","parentHash":"0x4444444444444444444444444444444444444444444444444444444444444444","timestamp":"0x1","gasLimit":"0x1c9c380","gasUsed":"0x0","transactions":[],"calls":[{"status":"0x1","gasUsed":"0x5208","returnData":"0x","logs":[]},{"status":"0x0","gasUsed":"0x1","returnData":"0x","error":{"code":3,"message":"execution reverted","data":"0x"}}]}]`))
	f.Add([]byte(`[null]`))
	f.Add([]byte(`[{"calls":[]}]`))
	f.Fuzz(func(t *testing.T, data []byte) {
		var blocks []SimulatedBlock
		if err := json.Unmarshal(data, &blocks); err != nil {
			return
		}
		for i := range blocks {
			if !blocks[i].Found() {
				continue
			}
			if blocks[i].Calls == nil {
				t.Fatalf("blocks[%d] decoded without a calls slice: %s", i, data)
			}
		}
	})
}
