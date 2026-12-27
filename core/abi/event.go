package abi

import (
	"fmt"
	"strings"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
	"github.com/ninja-protocol-labs/go-lib-cryptography/keccak"
)

// Topic is a 32-byte log topic slot: topics[0] (the event signature hash,
// unless anonymous) or one indexed parameter's value/hash.
type Topic [32]byte

// String returns the "0x"-prefixed hex encoding of the topic.
func (t Topic) String() string {
	return encoding.Hex.EncodePrefixed(t[:])
}

// TopicsFromHashes converts a log's topics to Topic.
func TopicsFromHashes(hashes []types.Hash) []Topic {
	topics := make([]Topic, len(hashes))
	for i := range hashes {
		topics[i] = hashes[i].Array()
	}
	return topics
}

// EventParam is one parameter of an event declaration: a type plus whether
// it's indexed (stored as a topic) or not (stored in the log's data).
type EventParam struct {
	Type    Type
	Indexed bool
}

// Event describes a Solidity event and which inputs are indexed topics, and is read-only after NewEvent since the topic is cached.
type Event struct {
	name      string
	inputs    []EventParam
	anonymous bool

	// set once by NewEvent for safe concurrent reads, and nil when Anonymous since there is no signature topic.
	t0 *Topic
}

// NewEvent builds an Event from its name, a deep copy of its parameters and whether it is anonymous, which frees topics[0] for an indexed parameter.
func NewEvent(name string, inputs []EventParam, anonymous bool) *Event {
	var params []EventParam
	if inputs != nil {
		params = make([]EventParam, len(inputs))
		for i := range inputs {
			params[i] = EventParam{Type: inputs[i].Type.Clone(), Indexed: inputs[i].Indexed}
		}
	}
	e := &Event{
		name:      name,
		inputs:    params,
		anonymous: anonymous,
	}
	if !anonymous {
		t0 := e.computeTopic0()
		e.t0 = &t0
	}
	return e
}

// Name returns the event's name.
func (e *Event) Name() string {
	return e.name
}

// Inputs returns a deep copy of the parameters, so editing it leaves e unchanged.
func (e *Event) Inputs() []EventParam {
	if e.inputs == nil {
		return nil
	}
	out := make([]EventParam, len(e.inputs))
	for i := range e.inputs {
		out[i] = EventParam{Type: e.inputs[i].Type.Clone(), Indexed: e.inputs[i].Indexed}
	}
	return out
}

// Anonymous reports whether e is anonymous, so topics[0] holds an indexed parameter instead of the signature topic.
func (e *Event) Anonymous() bool {
	return e.anonymous
}

// Signature returns the event's canonical signature, e.g.
// "Transfer(address,address,uint256)" — indexed-ness doesn't affect it.
func (e *Event) Signature() string {
	names := make([]string, len(e.inputs))
	for i := range e.inputs {
		names[i] = e.inputs[i].Type.String()
	}
	return e.name + "(" + strings.Join(names, ",") + ")"
}

// Topic0 returns topics[0]: keccak256(Signature()). Anonymous events have none
// ok reports whether one exists.
func (e *Event) Topic0() (Topic, bool) {
	if e.t0 == nil {
		return Topic{}, false
	}
	return *e.t0, true
}

// Matches reports whether topic0 is e's Topic0, e.g. a log's first topic, and is always false for an Anonymous event.
func (e *Event) Matches(topic0 Topic) bool {
	t0, ok := e.Topic0()
	return ok && topic0 == t0
}

// TopicCount returns how many topics a log of e carries: one per indexed parameter, plus topics[0] unless Anonymous.
// Events sharing a signature can still differ here (ERC-20 vs ERC-721 Transfer), so extractors check it with Matches.
func (e *Event) TopicCount() int {
	n := 0
	for i := range e.inputs {
		if e.inputs[i].Indexed {
			n++
		}
	}
	if !e.anonymous {
		n++
	}
	return n
}

// Decode decodes a log's topics and data by the parameters in declaration order, expecting Topic0() first unless anonymous.
// Indexed dynamic types (string, bytes, arrays, tuples) decode to their raw Topic hash, since keccak256 cannot be reversed.
func (e *Event) Decode(topics []Topic, data []byte) ([]any, error) {
	var tIdx int
	if !e.anonymous {
		if len(topics) == 0 {
			return nil, fmt.Errorf("%w: no topics[0]", ErrByteLengthMismatch)
		}
		if t, _ := e.Topic0(); topics[0] != t {
			return nil, fmt.Errorf("%w: %x, not %x", ErrTopicMismatch, topics[0], t)
		}
		tIdx = 1
	}

	v := make([]any, len(e.inputs))
	var (
		dTyp Types
		dIdx []int
	)
	for i, p := range e.inputs {
		if !p.Indexed {
			dTyp = append(dTyp, p.Type)
			dIdx = append(dIdx, i)
			continue
		}
		if tIdx >= len(topics) {
			return nil, fmt.Errorf("%w: missing topic for indexed parameter %d", ErrByteLengthMismatch, i)
		}
		if p.Type.IsDynamic() {
			v[i] = topics[tIdx]
		} else {
			dv, err := decodeValue(p.Type, topics[tIdx][:])
			if err != nil {
				return nil, fmt.Errorf("abi: decode event %s: %w", e.name, err)
			}
			v[i] = dv
		}
		tIdx++
	}
	if tIdx != len(topics) {
		return nil, fmt.Errorf("%w: %d topics, not %d", ErrByteLengthMismatch, len(topics), tIdx)
	}

	dataVals, err := Unpack(dTyp, data)
	if err != nil {
		return nil, fmt.Errorf("abi: decode event %s: %w", e.name, err)
	}
	for i, idx := range dIdx {
		v[idx] = dataVals[i]
	}

	return v, nil
}

func (e *Event) computeTopic0() Topic {
	return keccak.Hash256([]byte(e.Signature())).Bytes()
}
