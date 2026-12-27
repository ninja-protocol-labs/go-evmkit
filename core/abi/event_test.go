package abi

import (
	"math/big"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func mustHexBytes(t *testing.T, s string) []byte {
	t.Helper()
	b, err := encoding.Hex.Decode(s)
	require.NoError(t, err)
	return b
}

func topicFromAddress(t *testing.T, addrHex string) Topic {
	t.Helper()
	addr := mustHexBytes(t, addrHex)
	require.Len(t, addr, 20)
	var topic Topic
	copy(topic[12:], addr)
	return topic
}

func TestParseEventBasic(t *testing.T) {
	e, err := ParseEvent("Transfer(address indexed from, address indexed to, uint256 value)")
	require.NoError(t, err)
	require.Equal(t, "Transfer", e.Name())
	require.Equal(t, "Transfer(address,address,uint256)", e.Signature())
	require.False(t, e.Anonymous())
}

func TestParseEventWithKeyword(t *testing.T) {
	e, err := ParseEvent("event Transfer(address indexed from, address indexed to, uint256 value)")
	require.NoError(t, err)
	require.Equal(t, "Transfer", e.Name())
	require.Equal(t, "Transfer(address,address,uint256)", e.Signature())
}

func TestParseEventIndexedFlags(t *testing.T) {
	e, err := ParseEvent("Transfer(address indexed from, address indexed to, uint256 value)")
	require.NoError(t, err)
	require.Len(t, e.Inputs(), 3)
	require.True(t, e.Inputs()[0].Indexed)
	require.True(t, e.Inputs()[1].Indexed)
	require.False(t, e.Inputs()[2].Indexed)
}

func TestParseEventIndexedNoName(t *testing.T) {
	e, err := ParseEvent("Foo(uint256 indexed)")
	require.NoError(t, err)
	require.True(t, e.Inputs()[0].Indexed)
	require.Equal(t, "Foo(uint256)", e.Signature())
}

func TestParseEventNameStartingWithIndexedIsNotStripped(t *testing.T) {
	e, err := ParseEvent("Foo(uint256 indexedCount)")
	require.NoError(t, err)
	require.False(t, e.Inputs()[0].Indexed)
}

func TestParseEventAnonymous(t *testing.T) {
	e, err := ParseEvent("Foo(uint256 indexed x) anonymous")
	require.NoError(t, err)
	require.True(t, e.Anonymous())

	_, ok := e.Topic0()
	require.False(t, ok)
}

func TestParseEventWithKeywordAndAnonymous(t *testing.T) {
	e, err := ParseEvent("event Foo(uint256 indexed x) anonymous")
	require.NoError(t, err)
	require.True(t, e.Anonymous())
}

func TestParseEventNoArgs(t *testing.T) {
	e, err := ParseEvent("Paused()")
	require.NoError(t, err)
	require.Equal(t, "Paused()", e.Signature())
	require.Empty(t, e.Inputs())
}

func TestParseEventTupleAndArrayArgs(t *testing.T) {
	e, err := ParseEvent("BatchProcessed((address,uint256)[] indexed items)")
	require.NoError(t, err)
	require.Equal(t, "BatchProcessed((address,uint256)[])", e.Signature())
	require.True(t, e.Inputs()[0].Indexed)
	require.True(t, e.Inputs()[0].Type.IsDynamic())
}

func TestParseEventRejectsMissingName(t *testing.T) {
	_, err := ParseEvent("(uint256)")
	require.ErrorIs(t, err, ErrInvalidTypeString)
}

func TestParseEventRejectsMissingParen(t *testing.T) {
	_, err := ParseEvent("Foo")
	require.ErrorIs(t, err, ErrInvalidTypeString)
}

func TestParseEventRejectsTrailingGarbage(t *testing.T) {
	_, err := ParseEvent("Foo(uint256) extra")
	require.ErrorIs(t, err, ErrInvalidTypeString)
}

func TestParseEventRejectsTrailingGarbageAfterAnonymous(t *testing.T) {
	_, err := ParseEvent("Foo(uint256) anonymous extra")
	require.ErrorIs(t, err, ErrInvalidTypeString)
}

func TestParseEventRejectsMalformedParamList(t *testing.T) {
	tests := []string{"Foo(uint256", "Foo(uint256,)", "Foo(,uint256)", "Foo(uint256 a uint256 b)"}
	for _, sig := range tests {
		_, err := ParseEvent(sig)
		require.Error(t, err, sig)
	}
}

func TestNewEventAndParseEventAgree(t *testing.T) {
	byHand := NewEvent("Transfer", []EventParam{
		{Type: Address, Indexed: true},
		{Type: Address, Indexed: true},
		{Type: Uint256},
	}, false)
	parsed, err := ParseEvent("Transfer(address indexed from, address indexed to, uint256 value)")
	require.NoError(t, err)

	require.Equal(t, byHand.Signature(), parsed.Signature())
	t0a, _ := byHand.Topic0()
	t0b, _ := parsed.Topic0()
	require.Equal(t, t0a, t0b)
}

func TestEventTopic0KnownValueTransfer(t *testing.T) {
	e, err := ParseEvent("Transfer(address indexed from, address indexed to, uint256 value)")
	require.NoError(t, err)

	t0, ok := e.Topic0()
	require.True(t, ok)
	require.Equal(t, "ddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef", encoding.Hex.Encode(t0[:]))
}

func TestEventTopic0Concurrent(t *testing.T) {
	e := NewEvent("Transfer", []EventParam{
		{Type: Address, Indexed: true},
		{Type: Address, Indexed: true},
		{Type: Uint256},
	}, false)

	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			a, _ := e.Topic0()
			b, _ := e.Topic0()
			require.Equal(t, a, b)
		})
	}
	wg.Wait()
}

func TestEventDecodeRealTransferLog(t *testing.T) {
	e, err := ParseEvent("Transfer(address indexed from, address indexed to, uint256 value)")
	require.NoError(t, err)

	t0, _ := e.Topic0()
	topics := []Topic{
		t0,
		topicFromAddress(t, "df6142dfa49fd954e660b1f5425698142194e074"),
		topicFromAddress(t, "05bd7a3d18324c1f7e216f7fbf2b15985ae5281a"),
	}
	data, err := Pack(NewTypes(Uint256), big.NewInt(13301442975181365))
	require.NoError(t, err)

	vals, err := e.Decode(topics, data)
	require.NoError(t, err)
	require.Len(t, vals, 3)

	wantFrom, err := types.NewAddressFromHex("0xdf6142dfa49fd954e660b1f5425698142194e074")
	require.NoError(t, err)
	wantTo, err := types.NewAddressFromHex("0x05bd7a3d18324c1f7e216f7fbf2b15985ae5281a")
	require.NoError(t, err)

	require.True(t, vals[0].(*types.Address).Equal(wantFrom))
	require.True(t, vals[1].(*types.Address).Equal(wantTo))
	require.Zero(t, vals[2].(*big.Int).Cmp(big.NewInt(13301442975181365)))
}

func TestEventDecodeIndexedDynamicReturnsRawTopic(t *testing.T) {
	e, err := ParseEvent("Foo(string indexed s, uint256 x)")
	require.NoError(t, err)

	t0, _ := e.Topic0()
	var sTopic Topic
	sTopic[31] = 0x01
	data, err := Pack(NewTypes(Uint256), big.NewInt(42))
	require.NoError(t, err)

	vals, err := e.Decode([]Topic{t0, sTopic}, data)
	require.NoError(t, err)
	require.Equal(t, sTopic, vals[0])
	require.Zero(t, vals[1].(*big.Int).Cmp(big.NewInt(42)))
}

func TestEventDecodeRejectsTopicMismatch(t *testing.T) {
	e, err := ParseEvent("Foo(uint256 indexed x)")
	require.NoError(t, err)

	t0, _ := e.Topic0()
	wrongTopic0 := t0
	wrongTopic0[0] ^= 0xff
	_, err = e.Decode([]Topic{wrongTopic0, {}}, nil)
	require.ErrorIs(t, err, ErrTopicMismatch)
}

func TestEventDecodeRejectsMissingTopic0(t *testing.T) {
	e, err := ParseEvent("Foo(uint256 indexed x)")
	require.NoError(t, err)

	_, err = e.Decode(nil, nil)
	require.ErrorIs(t, err, ErrByteLengthMismatch)
}

func TestEventDecodeRejectsTooFewIndexedTopics(t *testing.T) {
	e, err := ParseEvent("Foo(uint256 indexed x, uint256 indexed y)")
	require.NoError(t, err)

	t0, _ := e.Topic0()
	_, err = e.Decode([]Topic{t0, {}}, nil)
	require.ErrorIs(t, err, ErrByteLengthMismatch)
}

func TestEventDecodeRejectsTooManyTopics(t *testing.T) {
	e, err := ParseEvent("Foo(uint256 indexed x)")
	require.NoError(t, err)

	t0, _ := e.Topic0()
	_, err = e.Decode([]Topic{t0, {}, {}}, nil)
	require.ErrorIs(t, err, ErrByteLengthMismatch)
}

func TestEventDecodeRejectsMalformedData(t *testing.T) {
	e, err := ParseEvent("Foo(uint256 x)")
	require.NoError(t, err)

	t0, _ := e.Topic0()
	_, err = e.Decode([]Topic{t0}, make([]byte, 10))
	require.Error(t, err)
}

func TestEventDecodeAnonymousSkipsTopic0Check(t *testing.T) {
	e, err := ParseEvent("Foo(uint256 indexed x) anonymous")
	require.NoError(t, err)

	xTopic, err := Pack(NewTypes(Uint256), big.NewInt(7))
	require.NoError(t, err)
	var topic Topic
	copy(topic[:], xTopic)

	vals, err := e.Decode([]Topic{topic}, nil)
	require.NoError(t, err)
	require.Zero(t, vals[0].(*big.Int).Cmp(big.NewInt(7)))
}

func TestEventDecodeNoArgs(t *testing.T) {
	e, err := ParseEvent("Paused()")
	require.NoError(t, err)

	t0, _ := e.Topic0()
	vals, err := e.Decode([]Topic{t0}, nil)
	require.NoError(t, err)
	require.Empty(t, vals)
}

func TestEventDecodeRejectsDirtyIndexedAddressTopic(t *testing.T) {
	e, err := ParseEvent("Transfer(address indexed from, address indexed to, uint256 value)")
	require.NoError(t, err)

	t0, _ := e.Topic0()
	var dirtyFrom Topic
	dirtyFrom[0] = 0x01
	dirtyFrom[31] = 0x02
	var cleanTo Topic
	cleanTo[31] = 0x03
	data, err := Pack(NewTypes(Uint256), big.NewInt(1))
	require.NoError(t, err)

	_, err = e.Decode([]Topic{t0, dirtyFrom, cleanTo}, data)
	require.ErrorIs(t, err, ErrDirtyPadding)

	var cleanFrom Topic
	cleanFrom[31] = 0x02
	vals, err := e.Decode([]Topic{t0, cleanFrom, cleanTo}, data)
	require.NoError(t, err)
	require.Len(t, vals, 3)
}

func TestEventDecodeRejectsDirtyIndexedBoolAndIntTopics(t *testing.T) {
	e, err := ParseEvent("Flag(bool indexed on, int8 indexed delta)")
	require.NoError(t, err)
	t0, _ := e.Topic0()

	var badBool Topic
	badBool[31] = 0x02
	var okInt Topic
	_, err = e.Decode([]Topic{t0, badBool, okInt}, nil)
	require.ErrorIs(t, err, ErrDirtyPadding)

	var okBool Topic
	okBool[31] = 0x01
	var badInt Topic
	badInt[31] = 0xff
	_, err = e.Decode([]Topic{t0, okBool, badInt}, nil)
	require.ErrorIs(t, err, ErrIntegerOutOfRange)

	var negOneInt Topic
	for i := range negOneInt {
		negOneInt[i] = 0xff
	}
	vals, err := e.Decode([]Topic{t0, okBool, negOneInt}, nil)
	require.NoError(t, err)
	require.Equal(t, true, vals[0])
	require.Equal(t, int8(-1), vals[1])
}

func TestEventTopicCount(t *testing.T) {
	erc20Transfer := NewEvent("Transfer", []EventParam{{Type: Address, Indexed: true}, {Type: Address, Indexed: true}, {Type: Uint256}}, false)
	erc721Transfer := NewEvent("Transfer", []EventParam{{Type: Address, Indexed: true}, {Type: Address, Indexed: true}, {Type: Uint256, Indexed: true}}, false)
	unindexed := NewEvent("Transfer", []EventParam{{Type: Address}, {Type: Address}, {Type: Uint256}}, false)
	anonymous := NewEvent("Anon", []EventParam{{Type: Address, Indexed: true}, {Type: Uint256}}, true)

	require.Equal(t, 3, erc20Transfer.TopicCount())
	require.Equal(t, 4, erc721Transfer.TopicCount())
	require.Equal(t, 1, unindexed.TopicCount())
	require.Equal(t, 1, anonymous.TopicCount())
	t0, ok := erc20Transfer.Topic0()
	require.True(t, ok)
	t1, ok := erc721Transfer.Topic0()
	require.True(t, ok)
	require.Equal(t, t0, t1, "indexed-ness is not part of the signature, so only TopicCount tells them apart")
}

func TestNewEventCopiesParams(t *testing.T) {
	params := []EventParam{{Type: Address, Indexed: true}, {Type: Tuple(Uint256, Slice(Address))}}
	ev := NewEvent("E", params, false)
	t0, ok := ev.Topic0()
	require.True(t, ok)

	params[0] = EventParam{Type: Uint8}
	params[1].Type.Components[1].Elem.Kind = KindBool
	require.Equal(t, "E(address,(uint256,address[]))", ev.Signature())
	require.True(t, ev.Inputs()[0].Indexed)
	got, ok := ev.Topic0()
	require.True(t, ok)
	require.Equal(t, t0, got)

	require.Nil(t, NewEvent("E", nil, true).Inputs())
}

func TestEventAccessorsReturnCopies(t *testing.T) {
	e := NewEvent("Moved", []EventParam{{Type: Address, Indexed: true}, {Type: Tuple(Uint256, Slice(Address))}}, false)
	t0, ok := e.Topic0()
	require.True(t, ok)
	require.Equal(t, "Moved", e.Name())
	require.False(t, e.Anonymous())
	require.True(t, NewEvent("Moved", nil, true).Anonymous())
	require.Nil(t, NewEvent("Moved", nil, false).Inputs())

	in := e.Inputs()
	in[0].Indexed = false
	in[0].Type = Uint8
	in[1].Type.Components[1].Elem.Kind = KindBool

	require.Equal(t, "Moved(address,(uint256,address[]))", e.Signature())
	require.Equal(t, 2, e.TopicCount())
	require.True(t, e.Matches(t0))
	require.Equal(t, []EventParam{{Type: Address, Indexed: true}, {Type: Tuple(Uint256, Slice(Address))}}, e.Inputs())
}
