package universalresolver

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzEncodeNameRoundTrips$' -fuzztime=10s ./protocols/ens/universalresolver
func FuzzEncodeNameRoundTrips(f *testing.F) {
	f.Add("")
	f.Add("eth")
	f.Add("vitalik.eth")
	f.Add("a..eth")
	f.Add("🦊.eth")
	f.Add(strings.Repeat("a", 256))
	f.Fuzz(func(t *testing.T, name string) {
		encoded, err := EncodeName(name)
		if err != nil {
			require.ErrorIs(t, err, ErrDNSEncodingFailed)
			return
		}
		require.Len(t, encoded, len(name)+min(len(name), 1)+1)
		decoded, err := DecodeName(encoded)
		require.NoError(t, err)
		require.Equal(t, name, decoded)
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeNameNeverPanics$' -fuzztime=10s ./protocols/ens/universalresolver
func FuzzDecodeNameNeverPanics(f *testing.F) {
	f.Add([]byte{0})
	f.Add([]byte{3, 'e', 't', 'h', 0})
	f.Add([]byte{3, 'a', '.', 'b', 0})
	f.Add([]byte{0xff})
	f.Fuzz(func(t *testing.T, dns []byte) {
		name, err := DecodeName(dns)
		if err != nil {
			require.ErrorIs(t, err, ErrDNSDecodingFailed)
			return
		}
		encoded, err := EncodeName(name)
		require.NoError(t, err)
		require.Equal(t, dns, encoded)
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/ens/universalresolver
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0x77, 0x20, 0x9f, 0xe8})
	f.Add([]byte{0x01, 0x80, 0x01, 0x52, 0x00})
	f.Add([]byte{0x2d, 0xba, 0x13, 0x53})
	f.Add([]byte{0x4e, 0x85, 0x47, 0xe9, 0x00})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		require.Error(t, DecodeError(data))
		if len(data)%32 != 0 {
			require.Error(t, MulticallItemError(data))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzBatchQueryRoundTrips$' -fuzztime=10s ./protocols/ens/universalresolver
func FuzzBatchQueryRoundTrips(f *testing.F) {
	f.Add([]byte{0x23, 0x1b}, "https://a.example/{sender}/{data}.json", "x-batch-gateway:true", []byte{0x3b, 0x3b, 0x57, 0xde})
	f.Add([]byte{}, "", "", []byte{})
	f.Fuzz(func(t *testing.T, seed []byte, first, second string, data []byte) {
		raw := make([]byte, types.AddressLength)
		copy(raw, seed)
		sender := types.NewAddressFromBytes(raw)
		requests := []BatchRequest{*NewBatchRequest(sender, []string{first, second}, data), *NewBatchRequest(sender, nil, nil)}
		calldata, err := EncodeBatchQuery(requests)
		require.NoError(t, err)
		decoded, err := DecodeBatchQuery(calldata)
		require.NoError(t, err)
		require.Len(t, decoded, 2)
		require.True(t, decoded[0].Sender.Equal(sender))
		require.Equal(t, []string{first, second}, decoded[0].URLs)
		require.True(t, bytes.Equal(data, decoded[0].Data))
		require.Empty(t, decoded[1].URLs)
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeBatchResponseNeverPanics$' -fuzztime=10s ./protocols/ens/universalresolver
func FuzzDecodeBatchResponseNeverPanics(f *testing.F) {
	ok, err := EncodeBatchResponse([]bool{false, true}, [][]byte{{0x01}, {0x02, 0x03}})
	require.NoError(f, err)
	f.Add(ok)
	f.Add([]byte{0x01})
	f.Fuzz(func(t *testing.T, data []byte) {
		failures, responses, err := DecodeBatchResponse(data)
		if err != nil {
			return
		}
		require.Len(t, responses, len(failures))
		again, err := EncodeBatchResponse(failures, responses)
		require.NoError(t, err)
		refailures, reresponses, err := DecodeBatchResponse(again)
		require.NoError(t, err)
		require.Equal(t, failures, refailures)
		require.Equal(t, len(responses), len(reresponses))
	})
}

// go test -run '^$' -fuzz '^FuzzMulticallRoundTrips$' -fuzztime=10s ./protocols/ens/universalresolver
func FuzzMulticallRoundTrips(f *testing.F) {
	f.Add([]byte{0x3b, 0x3b, 0x57, 0xde}, []byte{}, uint8(3))
	f.Add([]byte{}, []byte{0x01}, uint8(0))
	f.Fuzz(func(t *testing.T, first, second []byte, count uint8) {
		calls := make([][]byte, int(count%8))
		for i := range calls {
			if i%2 == 0 {
				calls[i] = first
			} else {
				calls[i] = second
			}
		}
		calldata, err := EncodeMulticall(calls)
		require.NoError(t, err)
		require.Equal(t, []byte{0xac, 0x96, 0x50, 0xd8}, calldata[:4])
		items, err := DecodeMulticall(calldata[4:])
		require.NoError(t, err)
		require.Len(t, items, len(calls))
		for i := range calls {
			require.True(t, bytes.Equal(calls[i], items[i]))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzMulticallItemErrorClassifies$' -fuzztime=10s ./protocols/ens/universalresolver
func FuzzMulticallItemErrorClassifies(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add([]byte{0x77, 0x20, 0x9f, 0xe8})
	f.Add([]byte{0x90, 0x61, 0xb9, 0x23, 0x01})
	f.Fuzz(func(t *testing.T, item []byte) {
		err := MulticallItemError(item)
		switch {
		case len(item) == 0:
			require.ErrorIs(t, err, ErrUnsupportedResolverProfile)
		case len(item)%32 == 0:
			require.NoError(t, err)
		default:
			require.Error(t, err)
			require.Equal(t, DecodeError(item).Error(), err.Error())
		}
	})
}

// go test -run '^$' -fuzz '^FuzzEVMCoinType$' -fuzztime=10s ./protocols/ens/universalresolver
func FuzzEVMCoinType(f *testing.F) {
	f.Add(uint64(0))
	f.Add(uint64(1))
	f.Add(uint64(8453))
	f.Add(uint64(1<<31 - 1))
	f.Add(uint64(1 << 31))
	f.Fuzz(func(t *testing.T, chainID uint64) {
		coinType, err := EVMCoinType(chainID)
		switch {
		case chainID == 1:
			require.NoError(t, err)
			require.Equal(t, CoinTypeETH, coinType.Uint64())
		case chainID >= CoinTypeDefault:
			require.Error(t, err)
			require.Nil(t, coinType)
		default:
			require.NoError(t, err)
			require.True(t, coinType.IsUint64())
			require.Equal(t, CoinTypeDefault|chainID, coinType.Uint64())
			require.Equal(t, chainID, coinType.Uint64()&^CoinTypeDefault)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzHTTPErrorRoundTrips$' -fuzztime=10s ./protocols/ens/universalresolver
func FuzzHTTPErrorRoundTrips(f *testing.F) {
	f.Add(uint16(404), "no such record")
	f.Add(uint16(0), "")
	f.Add(uint16(65535), "🦊")
	f.Fuzz(func(t *testing.T, status uint16, message string) {
		data, err := EncodeHTTPError(status, message)
		require.NoError(t, err)
		require.Equal(t, []byte{0x01, 0x80, 0x01, 0x52}, data[:4])
		decoded := DecodeError(data)
		require.ErrorIs(t, decoded, ErrHTTPError)
		httpErr, ok := errors.AsType[*HTTPError](decoded)
		require.True(t, ok)
		require.Equal(t, NewHTTPError(status, message), httpErr)
		require.Equal(t, decoded.Error(), MulticallItemError(data).Error())
	})
}
