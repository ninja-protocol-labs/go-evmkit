package tx

import (
	"context"
	"encoding/json/v2"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
)

// go test -run '^$' -fuzz '^FuzzBroadcastAcceptsOnlyTheRawHash$' -fuzztime=10s ./tx
func FuzzBroadcastAcceptsOnlyTheRawHash(f *testing.F) {
	f.Add([]byte{0x02, 0xf8, 0x6b}, core.Keccak256([]byte{0x02, 0xf8, 0x6b}).String())
	f.Add([]byte{0x02, 0xf8, 0x6b}, core.Keccak256([]byte{0x02}).String())
	f.Add([]byte{}, core.Keccak256(nil).String()[2:])
	f.Add([]byte{0x01}, "")
	f.Add([]byte{0x01}, "0x1234")
	f.Fuzz(func(t *testing.T, raw []byte, reply string) {
		want := core.Keccak256(raw)
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			if e.Method != rpc.MethodETHSendRawTransaction {
				t.Fatalf("unexpected %s", e.Method)
			}
			*e.Result.(*string) = reply
			return nil
		}).Once()

		hash, err := Broadcast(t.Context(), c, raw)
		parsed, parseErr := types.NewHashFromHex(reply)
		matches := parseErr == nil && parsed.Equal(want)
		if matches != (err == nil) {
			t.Fatalf("reply %q for %s: matches %v, err %v", reply, want, matches, err)
		}
		if err != nil {
			if hash != nil || !errors.Is(err, ErrBroadcastHashMismatch) {
				t.Fatalf("hash %v, err %v", hash, err)
			}
			return
		}
		if !hash.Equal(want) {
			t.Fatalf("hash = %s, want %s", hash, want)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzBroadcastFallbackAcceptsOnlyTheRawHash$' -fuzztime=10s ./tx
func FuzzBroadcastFallbackAcceptsOnlyTheRawHash(f *testing.F) {
	f.Add([]byte{0x02, 0xf8, 0x6b}, core.Keccak256([]byte{0x02, 0xf8, 0x6b}).String(), true)
	f.Add([]byte{0x02, 0xf8, 0x6b}, core.Keccak256([]byte{0x02}).String(), true)
	f.Add([]byte{0x02}, core.Keccak256([]byte{0x02}).String(), false)
	f.Add([]byte{0x01}, "", true)
	f.Fuzz(func(t *testing.T, raw []byte, knownHash string, found bool) {
		want := core.Keccak256(raw)
		sendErr := &rpc.ResponseError{Code: -32000, Message: "already known"}
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			switch e.Method {
			case rpc.MethodETHSendRawTransaction:
				return sendErr
			case rpc.MethodETHGetTransactionByHash:
				if e.Params.([]any)[0] != want.String() {
					t.Fatalf("looked up %v, want %s", e.Params, want)
				}
				if !found {
					return nil
				}
				data, err := json.Marshal(map[string]any{
					"type": "0x2", "chainId": "0x1", "nonce": "0x11", "gas": "0x5208", "maxFeePerGas": "0x2", "maxPriorityFeePerGas": "0x1",
					"value": "0x0", "input": "0x", "r": "0x1", "s": "0x1", "yParity": "0x0", "hash": knownHash,
				})
				if err != nil {
					return err
				}
				return json.Unmarshal(data, e.Result)
			}
			t.Fatalf("unexpected %s", e.Method)
			return nil
		}).Twice()

		hash, err := Broadcast(t.Context(), c, raw)
		parsed, parseErr := types.NewHashFromHex(knownHash)
		matches := found && parseErr == nil && parsed.Equal(want)
		if matches != (err == nil) {
			t.Fatalf("known %q (found %v) for %s: matches %v, err %v", knownHash, found, want, matches, err)
		}
		if err != nil {
			if hash != nil || !errors.Is(err, sendErr) || errors.Is(err, ErrBroadcastHashMismatch) {
				t.Fatalf("hash %v, err %v", hash, err)
			}
			return
		}
		if !hash.Equal(want) {
			t.Fatalf("hash = %s, want %s", hash, want)
		}
	})
}
