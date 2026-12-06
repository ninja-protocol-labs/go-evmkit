package erc2771

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
)

// go test -run '^$' -fuzz '^FuzzEncodeExecuteRoundTrips$' -fuzztime=10s ./standards/erc2771
func FuzzEncodeExecuteRoundTrips(f *testing.F) {
	f.Add([]byte{0x11}, []byte{0x01}, []byte{0x02}, uint64(1767225600), []byte{0x12, 0x34}, uint8(1))
	f.Add([]byte{}, []byte{}, []byte{}, uint64(0), []byte{}, uint8(0))
	f.Add(make([]byte, 40), make([]byte, 32), make([]byte, 32), uint64(1<<48-1), make([]byte, 100), uint8(4))
	f.Fuzz(func(t *testing.T, seed, valueBytes, gasBytes []byte, deadline uint64, data []byte, count uint8) {
		if len(valueBytes) > 32 {
			valueBytes = valueBytes[:32]
		}
		if len(gasBytes) > 32 {
			gasBytes = gasBytes[:32]
		}
		deadline &= MaxDeadline
		keyHash := core.Keccak256(append(append([]byte{}, seed...), 0x4b))
		key, err := types.NewPrivateKeyFromHex(keyHash.String())
		if err != nil {
			return
		}
		from := core.PubkeyToAddress(key.PublicKey())
		to := types.NewAddressFromBytes(core.Keccak256(append(append([]byte{}, seed...), 0x54)).Bytes()[12:])
		domain := eip712.NewDomain("evmkit forwarder", "1", big.NewInt(11155111), to, nil)

		requests := make([]*ForwardRequestData, int(count%5)+1)
		for i := range requests {
			request := NewForwardRequest(from, to, new(big.Int).Add(new(big.Int).SetBytes(valueBytes), big.NewInt(int64(i))), new(big.Int).SetBytes(gasBytes), big.NewInt(int64(i)), deadline, data)
			sig, err := request.Sign(domain, key)
			require.NoError(t, err)
			digest, err := request.Hash(domain)
			require.NoError(t, err)
			pub, err := sig.ECRecover(digest)
			require.NoError(t, err)
			require.True(t, core.PubkeyToAddress(pub).Equal(from))
			requests[i] = NewForwardRequestData(request, sig)
		}

		calldata, err := EncodeExecute(requests[0])
		require.NoError(t, err)
		vals, err := executeFn.DecodeCall(calldata)
		require.NoError(t, err)
		tuple := vals[0].([]any)
		require.True(t, from.Equal(tuple[0].(*types.Address)))
		require.True(t, to.Equal(tuple[1].(*types.Address)))
		require.Zero(t, requests[0].Request.Value.Cmp(tuple[2].(*big.Int)))
		require.Zero(t, requests[0].Request.Gas.Cmp(tuple[3].(*big.Int)))
		require.Equal(t, deadline, tuple[4].(*big.Int).Uint64())
		require.Equal(t, append([]byte{}, data...), append([]byte{}, tuple[5].([]byte)...))
		require.Equal(t, requests[0].Signature.LegacyBytes(), tuple[6].([]byte))

		batch, err := EncodeExecuteBatch(requests, nil)
		require.NoError(t, err)
		vals, err = executeBatchFn.DecodeCall(batch)
		require.NoError(t, err)
		require.Len(t, vals[0].([]any), len(requests))
		require.True(t, vals[1].(*types.Address).IsZero())
		total := NewExecuteBatchRequest(to, requests, nil).TotalValue()
		sum := new(big.Int)
		for _, item := range vals[0].([]any) {
			sum.Add(sum, item.([]any)[2].(*big.Int))
		}
		require.Zero(t, total.Cmp(sum))
	})
}

// go test -run '^$' -fuzz '^FuzzSplitSenderRoundTrips$' -fuzztime=10s ./standards/erc2771
func FuzzSplitSenderRoundTrips(f *testing.F) {
	f.Add([]byte{0x12, 0x34, 0x56, 0x78}, []byte{0xf1, 0x7b})
	f.Add([]byte{}, []byte{})
	f.Add(make([]byte, 19), make([]byte, 20))
	f.Fuzz(func(t *testing.T, data, senderBytes []byte) {
		sender := types.NewAddressFromBytes(senderBytes)
		forwarded, err := AppendSender(data, sender)
		require.NoError(t, err)
		require.Len(t, forwarded, len(data)+types.AddressLength)
		original, got, err := SplitSender(forwarded)
		require.NoError(t, err)
		require.Equal(t, append([]byte{}, data...), append([]byte{}, original...))
		require.True(t, sender.Equal(got))

		original, got, err = SplitSender(data)
		if len(data) < types.AddressLength {
			require.Error(t, err)
			require.Nil(t, original)
			require.Nil(t, got)
			return
		}
		require.NoError(t, err)
		require.Len(t, original, len(data)-types.AddressLength)
		require.Equal(t, data[len(data)-types.AddressLength:], got.Bytes())
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./standards/erc2771
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0xc8, 0x45, 0xa0, 0x56})
	f.Add([]byte{0x70, 0x64, 0x7f, 0x79, 0x00})
	f.Add([]byte{0x94, 0xee, 0xf5, 0x8a})
	f.Add([]byte{0xd2, 0x65, 0x0c, 0xd1})
	f.Add([]byte{0x39, 0xc6, 0xe3, 0xb7})
	f.Add([]byte{0xd6, 0xbd, 0xa2, 0x75})
	f.Add([]byte{0xcf, 0x47, 0x91, 0x81})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		matched := 0
		for _, sentinel := range []error{ErrNoRefundReceiver, ErrInvalidSigner, ErrMismatchedValue, ErrExpiredRequest, ErrUntrustfulTarget, ErrFailedCall, ErrInsufficientBalance, ErrUnknown} {
			if errors.Is(err, sentinel) {
				matched++
			}
		}
		require.Equal(t, 1, matched)
	})
}

// go test -run '^$' -fuzz '^FuzzExtractNeverPanics$' -fuzztime=10s ./standards/erc2771
func FuzzExtractNeverPanics(f *testing.F) {
	f.Add([]byte{0x84, 0x2f, 0xb2, 0x4a}, []byte{0x01}, []byte{0x00}, uint8(2))
	f.Add([]byte{}, []byte{}, []byte{}, uint8(0))
	f.Add(make([]byte, 32), make([]byte, 32), make([]byte, 64), uint8(3))
	f.Fuzz(func(t *testing.T, topic0, topic1, data []byte, topicCount uint8) {
		topics := []*types.Hash{types.MustNewHashFromHex("0x842fb24a83793558587a3dab2be7674da4a51d09c5542d6dd354e5d0ea70813c"), types.NewHashFromBytes(topic1), types.NewHashFromBytes(topic0)}[:topicCount%4]
		forwarder := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")
		events, err := ExtractExecutedForwardRequests([]tx.Log{{Address: forwarder, Topics: topics, Data: data}, {Address: forwarder, Topics: []*types.Hash{types.NewHashFromBytes(topic0)}, Data: data}})
		if err != nil {
			require.Nil(t, events)
			return
		}
		for _, event := range events {
			require.True(t, event.Contract.Equal(forwarder))
			require.NotNil(t, event.Signer)
			require.NotNil(t, event.Nonce)
		}
	})
}
