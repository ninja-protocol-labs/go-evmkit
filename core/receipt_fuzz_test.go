package core

import (
	"encoding/json/v2"
	"fmt"
	"testing"

	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// go test -run '^$' -fuzz '^FuzzReceiptUnmarshalStatus$' -fuzztime=10s ./core
func FuzzReceiptUnmarshalStatus(f *testing.F) {
	f.Add("0x0")
	f.Add("0x1")
	f.Add("0x2")
	f.Add("0x0001")
	f.Add("0xffffffffffffffff")
	f.Add("0x10000000000000000")
	f.Add("")
	f.Add("1")
	f.Fuzz(func(t *testing.T, status string) {
		data, err := json.Marshal(map[string]any{
			"transactionHash": Keccak256([]byte("tx")).String(),
			"blockHash":       Keccak256([]byte("block")).String(),
			"blockNumber":     "0x10",
			"status":          status,
			"gasUsed":         "0x5208",
			"logs":            []any{},
		})
		if err != nil {
			t.Skip()
		}
		var r Receipt
		err = json.Unmarshal(data, &r)
		v, decodeErr := encoding.Hex.DecodeUint64(status)
		valid := decodeErr == nil && v <= 1
		if valid != (err == nil) {
			t.Fatalf("status %q: valid %v, err %v", status, valid, err)
		}
		if err == nil && r.Status != (v == 1) {
			t.Fatalf("status %q parsed as %v", status, r.Status)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzReceiptUnmarshalDoesNotPanic$' -fuzztime=10s ./core
func FuzzReceiptUnmarshalDoesNotPanic(f *testing.F) {
	f.Add([]byte(`null`))
	f.Add([]byte(`{}`))
	f.Add(fmt.Appendf(nil, `{"transactionHash":%q,"blockHash":%q,"blockNumber":"0x10","status":"0x1","gasUsed":"0x5208","logs":[{"address":"0x00000000000000000000000000000000000000cc","topics":[],"data":"0x","blockNumber":"0x10","transactionHash":%q,"logIndex":"0x0"}]}`,
		Keccak256([]byte("tx")).String(), Keccak256([]byte("block")).String(), Keccak256([]byte("tx")).String()))
	f.Fuzz(func(t *testing.T, data []byte) {
		var r Receipt
		if err := json.Unmarshal(data, &r); err != nil {
			return
		}
		if r.Mined() && (r.BlockHash == nil || len(r.Raw) == 0) {
			t.Fatalf("mined receipt missing blockHash or raw: %s", data)
		}
		for i, l := range r.Logs {
			if !l.TxHash.Equal(r.TxHash) || l.BlockNumber != r.BlockNumber || l.Removed {
				t.Fatalf("logs[%d] inconsistent with receipt: %s", i, data)
			}
		}
	})
}
