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
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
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
			var me *HashMismatchError
			if hash != nil || !errors.Is(err, ErrBroadcastHashMismatch) || !errors.As(err, &me) || !me.Expected.Equal(want) || me.Reported != reply {
				t.Fatalf("hash %v, err %v", hash, err)
			}
			return
		}
		if !hash.Equal(want) {
			t.Fatalf("hash = %s, want %s", hash, want)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzBroadcastFallbackAcceptsOnlyTheSentTx$' -fuzztime=10s ./tx
func FuzzBroadcastFallbackAcceptsOnlyTheSentTx(f *testing.F) {
	pendingJSON := `{"accessList":[],"blockNumber":null,"blockHash":null,"chainId":"0xaa37dc","gas":"0x5208","input":"0x","maxFeePerGas":"0xf4434","maxPriorityFeePerGas":"0xf4240","nonce":"0x0","r":"0xe91ef180de596ed9fcc2a8a85c93f8cc5ad2f4c3d202d5516c10c5f3bc89af8b","s":"0x49d12b570594b02dc72c494480fa23f1c0e205afafde1adfbfbb276aa56cb1fd","to":"0xdc18dc84d6414bfb712a631798c5cf014dab9afd","type":"0x2","v":"0x1","value":"0x3e8","yParity":"0x1"}`
	var sent core.TransactionInfo
	if err := json.Unmarshal([]byte(pendingJSON), &sent); err != nil {
		f.Fatal(err)
	}
	raw, err := sent.Tx.EncodeRLP()
	if err != nil {
		f.Fatal(err)
	}
	want := core.Keccak256(raw)
	f.Add("", uint64(1000), true)
	f.Add(want.String(), uint64(1000), true)
	f.Add(want.String()[2:], uint64(1000), true)
	f.Add(want.String(), uint64(1001), true)
	f.Add(core.Keccak256([]byte{0x02}).String(), uint64(1000), true)
	f.Add(want.String(), uint64(1000), false)
	f.Fuzz(func(t *testing.T, knownHash string, value uint64, found bool) {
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
				var fields map[string]any
				if err := json.Unmarshal([]byte(pendingJSON), &fields); err != nil {
					return err
				}
				fields["value"] = encoding.Hex.EncodeUint64(value)
				if knownHash != "" {
					fields["hash"] = knownHash
				}
				data, err := json.Marshal(fields)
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
		matches := found && value == 1000 && (knownHash == "" || parseErr == nil && parsed.Equal(want))
		if matches != (err == nil) {
			t.Fatalf("known %q value %d (found %v): matches %v, err %v", knownHash, value, found, matches, err)
		}
		if err != nil {
			if hash != nil || !errors.Is(err, sendErr) || errors.Is(err, ErrBroadcastHashMismatch) {
				t.Fatalf("hash %v, err %v", hash, err)
			}
			be, ok := errors.AsType[*BroadcastError](err)
			if !ok || !be.Hash.Equal(want) || be.LookupErr == nil {
				t.Fatalf("broadcast error %+v", be)
			}
			return
		}
		if !hash.Equal(want) {
			t.Fatalf("hash = %s, want %s", hash, want)
		}
	})
}
