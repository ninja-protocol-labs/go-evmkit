package rpc

import (
	"encoding/json/v2"
	"errors"
	"strings"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// go test -run '^$' -fuzz '^FuzzLogFilterMarshal$' -fuzztime=10s ./rpc
func FuzzLogFilterMarshal(f *testing.F) {
	f.Add(uint8(0b1011), int8(0), int8(2), uint8(2), []byte{0xdd, 0xf2}, true, "0x1", "")
	f.Add(uint8(0), int8(3), int8(3), uint8(0), []byte{}, false, "", "latest")
	f.Add(uint8(1), int8(4), int8(-1), uint8(5), []byte{0x01}, true, "", "")
	f.Fuzz(func(t *testing.T, mask uint8, first, second int8, count uint8, seed []byte, withHash bool, from, to string) {
		if count > 8 || len(seed) > 32 {
			t.Skip()
		}
		filter := NewLogFilter().WithFromBlock(from).WithToBlock(to)
		if withHash {
			filter.WithBlockHash(types.NewHashFromBytes(seed))
		}
		for i := range 4 {
			if mask&(1<<i) != 0 {
				filter.WithAddresses(types.NewAddressFromBytes(append([]byte{byte(i)}, seed...)))
			}
		}
		hashes := make([]*types.Hash, count)
		for i := range hashes {
			hashes[i] = types.NewHashFromBytes(append([]byte{byte(i)}, seed...))
		}
		filter.WithTopic(int(first), hashes...).WithTopic(int(second))

		data, err := json.Marshal(filter)
		badPosition := first < 0 || first > 3 || second < 0 || second > 3
		mixed := withHash && (from != "" || to != "")
		badBlock := false
		for _, v := range []string{from, to} {
			switch v {
			case "", BlockTagEarliest, BlockTagLatest, BlockTagPending, BlockTagSafe, BlockTagFinalized:
				continue
			}
			if _, err := encoding.Hex.DecodeUint64(v); err != nil || !strings.HasPrefix(v, "0x") {
				badBlock = true
			}
		}
		if badPosition || mixed || badBlock {
			if !errors.Is(err, ErrInvalidLogFilter) {
				t.Fatalf("bad position %v, hash with range %v, bad block %v: err %v", badPosition, mixed, badBlock, err)
			}
			return
		}
		if err != nil {
			t.Fatalf("valid filter: %v", err)
		}
		var decoded struct {
			Address []string `json:"address"`
			Topics  []any    `json:"topics"`
		}
		if err := json.Unmarshal(data, &decoded); err != nil {
			t.Fatalf("filter %s: %v", data, err)
		}
		if len(decoded.Topics) > MaxLogTopics {
			t.Fatalf("%d topic positions: %s", len(decoded.Topics), data)
		}
		if len(decoded.Topics) > 0 && decoded.Topics[len(decoded.Topics)-1] == nil {
			t.Fatalf("trailing null topic: %s", data)
		}
		wantTopics := 0
		if count > 0 && first != second {
			wantTopics = int(first) + 1
		}
		if len(decoded.Topics) != wantTopics {
			t.Fatalf("%d topic positions, want %d: %s", len(decoded.Topics), wantTopics, data)
		}
	})
}
