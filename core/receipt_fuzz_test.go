package core

import (
	"testing"

	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// go test -run '^$' -fuzz '^FuzzParseReceiptStatus$' -fuzztime=10s ./core
func FuzzParseReceiptStatus(f *testing.F) {
	f.Add("0x0")
	f.Add("0x1")
	f.Add("0x2")
	f.Add("0x0001")
	f.Add("0xffffffffffffffff")
	f.Add("0x10000000000000000")
	f.Add("")
	f.Add("1")
	f.Fuzz(func(t *testing.T, status string) {
		receipt, err := ParseReceipt(map[string]any{
			"transactionHash": Keccak256([]byte("tx")).String(),
			"blockHash":       Keccak256([]byte("block")).String(),
			"blockNumber":     "0x10",
			"status":          status,
			"gasUsed":         "0x5208",
			"logs":            []any{},
		})
		v, decodeErr := encoding.Hex.DecodeUint64(status)
		valid := decodeErr == nil && v <= 1
		if valid != (err == nil) {
			t.Fatalf("status %q: valid %v, err %v", status, valid, err)
		}
		if err == nil && receipt.Status != (v == 1) {
			t.Fatalf("status %q parsed as %v", status, receipt.Status)
		}
	})
}
