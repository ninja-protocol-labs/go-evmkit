package rpc

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var ErrInvalidLogFilter = errors.New("invalid log filter")

// MaxLogTopics is the number of indexed topic positions a log can carry.
const MaxLogTopics = 4

// LogFilter is the eth_getLogs filter object: a block range or a single block hash, contracts, and per-position topics.
type LogFilter struct {
	fromBlock   string
	toBlock     string
	blockHash   *types.Hash
	addresses   []types.Address
	topics      [][]types.Hash
	nilValue    bool
	badPosition bool
}

// NewLogFilter returns a filter matching every log of the latest block.
func NewLogFilter() *LogFilter {
	return &LogFilter{}
}

// WithFromBlock sets the first block (number or tag) of the range; empty leaves the node default, latest.
func (f *LogFilter) WithFromBlock(block string) *LogFilter {
	f.fromBlock = block
	return f
}

// WithToBlock sets the last block (number or tag) of the range; empty leaves the node default, latest.
func (f *LogFilter) WithToBlock(block string) *LogFilter {
	f.toBlock = block
	return f
}

// WithBlockHash restricts the filter to one block; it cannot be combined with a range.
func (f *LogFilter) WithBlockHash(hash *types.Hash) *LogFilter {
	if hash == nil {
		f.nilValue = true
		return f
	}
	f.blockHash = hash.Copy()
	return f
}

// WithAddresses adds contracts whose logs match; no address matches every contract.
func (f *LogFilter) WithAddresses(addresses ...*types.Address) *LogFilter {
	for _, a := range addresses {
		if a == nil {
			f.nilValue = true
			continue
		}
		f.addresses = append(f.addresses, *a)
	}
	return f
}

// WithTopic sets the topics allowed at position (0 is the event signature); several hashes match any of them, none matches anything.
func (f *LogFilter) WithTopic(position int, hashes ...*types.Hash) *LogFilter {
	if position < 0 || position >= MaxLogTopics {
		f.badPosition = true
		return f
	}
	for len(f.topics) <= position {
		f.topics = append(f.topics, nil)
	}
	f.topics[position] = nil
	for _, h := range hashes {
		if h == nil {
			f.nilValue = true
			continue
		}
		f.topics[position] = append(f.topics[position], *h)
	}
	return f
}

// Validate reports a nil address or hash, a topic position outside 0-3, a block that is neither a tag nor a hex number, or a block hash combined with a range.
func (f *LogFilter) Validate() error {
	if f == nil {
		return fmt.Errorf("%w: filter is nil", ErrInvalidLogFilter)
	}
	if f.nilValue {
		return fmt.Errorf("%w: address or hash is nil", ErrInvalidLogFilter)
	}
	if f.badPosition {
		return fmt.Errorf("%w: topic position outside 0-%d", ErrInvalidLogFilter, MaxLogTopics-1)
	}
	for _, b := range []struct{ name, value string }{{"fromBlock", f.fromBlock}, {"toBlock", f.toBlock}} {
		switch b.value {
		case "", BlockTagEarliest, BlockTagLatest, BlockTagPending, BlockTagSafe, BlockTagFinalized:
			continue
		}
		if _, err := encoding.Hex.DecodeUint64(b.value); err != nil || !strings.HasPrefix(b.value, "0x") {
			return fmt.Errorf("%w: %s %q is neither a block tag nor a hex number", ErrInvalidLogFilter, b.name, b.value)
		}
	}
	if f.blockHash != nil && (f.fromBlock != "" || f.toBlock != "") {
		return fmt.Errorf("%w: blockHash cannot be combined with fromBlock or toBlock", ErrInvalidLogFilter)
	}
	return nil
}

// MarshalJSON validates f and encodes the filter object; a topic position with no hashes is null.
func (f *LogFilter) MarshalJSON() ([]byte, error) {
	if err := f.Validate(); err != nil {
		return nil, err
	}
	var out struct {
		FromBlock string   `json:"fromBlock,omitempty"`
		ToBlock   string   `json:"toBlock,omitempty"`
		BlockHash string   `json:"blockHash,omitempty"`
		Address   []string `json:"address,omitempty"`
		Topics    []any    `json:"topics,omitempty"`
	}
	out.FromBlock = f.fromBlock
	out.ToBlock = f.toBlock
	if f.blockHash != nil {
		out.BlockHash = f.blockHash.String()
	}
	for i := range f.addresses {
		out.Address = append(out.Address, f.addresses[i].String())
	}
	last := len(f.topics)
	for last > 0 && f.topics[last-1] == nil {
		last--
	}
	for i := range last {
		if f.topics[i] == nil {
			out.Topics = append(out.Topics, nil)
			continue
		}
		position := make([]string, len(f.topics[i]))
		for j := range f.topics[i] {
			position[j] = f.topics[i][j].String()
		}
		out.Topics = append(out.Topics, position)
	}
	return json.Marshal(out)
}
