package tx

import (
	"context"
	"encoding/json/v2"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
)

// go test -run '^$' -fuzz '^FuzzWaitForReceiptAcceptsOnlyTheRequestedHash$' -fuzztime=10s ./tx
func FuzzWaitForReceiptAcceptsOnlyTheRequestedHash(f *testing.F) {
	f.Add([]byte("tx"), core.Keccak256([]byte("tx")).String())
	f.Add([]byte("tx"), core.Keccak256([]byte("other")).String())
	f.Add([]byte("tx"), core.Keccak256([]byte("tx")).String()[2:])
	f.Add([]byte("tx"), "0x1234")
	f.Fuzz(func(t *testing.T, seed []byte, receiptHash string) {
		want := core.Keccak256(seed)
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			if e.Method != rpc.MethodETHGetTransactionReceipt || e.Params.([]any)[0] != want.String() {
				t.Fatalf("unexpected %s %v", e.Method, e.Params)
			}
			data, err := json.Marshal(map[string]any{
				"transactionHash": receiptHash,
				"blockHash":       core.Keccak256([]byte("block")).String(),
				"blockNumber":     "0x10",
				"status":          "0x1",
				"gasUsed":         "0x5208",
				"logs":            []any{},
			})
			if err != nil {
				return err
			}
			return json.Unmarshal(data, e.Result)
		}).Once()

		receipt, err := WaitForReceipt(t.Context(), c, want, time.Millisecond, time.Second)
		parsed, parseErr := types.NewHashFromHex(receiptHash)
		if parseErr != nil {
			if err == nil || errors.Is(err, ErrReceiptHashMismatch) {
				t.Fatalf("unparsable hash %q: err %v", receiptHash, err)
			}
			return
		}
		if parsed.Equal(want) != (err == nil) {
			t.Fatalf("receipt hash %q for %s: err %v", receiptHash, want, err)
		}
		if err != nil {
			if receipt != nil || !errors.Is(err, ErrReceiptHashMismatch) {
				t.Fatalf("receipt %v, err %v", receipt, err)
			}
			return
		}
		if !receipt.TxHash.Equal(want) {
			t.Fatalf("receipt hash = %s, want %s", receipt.TxHash, want)
		}
	})
}
