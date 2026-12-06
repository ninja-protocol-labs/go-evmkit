package permissionedresolver

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
)

// go test -run '^$' -fuzz '^FuzzCalldataRoundTrips$' -fuzztime=10s ./protocols/ens/permissionedresolver
func FuzzCalldataRoundTrips(f *testing.F) {
	f.Add([]byte("\x06evmkit\x03eth\x00"), "url", "https://evmkit.dev", uint64(60), []byte{0x11})
	f.Add([]byte{}, "", "", uint64(0), []byte{})
	f.Add([]byte{0xff, 0x00}, "\x00\xff", "\xff", ^uint64(0), make([]byte, 64))
	f.Fuzz(func(t *testing.T, name []byte, key, value string, number uint64, seed []byte) {
		account := types.NewAddressFromBytes(core.Keccak256(seed).Bytes()[12:])
		node := core.Keccak256(name)

		calldata, err := EncodeSetText(name, key, value)
		require.NoError(t, err)
		vals, err := setTextFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.Equal(t, len(name), len(vals[0].([]byte)))
		require.Equal(t, key, vals[1].(string))
		require.Equal(t, value, vals[2].(string))

		calldata, err = EncodeSetAddress(name, number, seed)
		require.NoError(t, err)
		vals, err = setAddressFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.Equal(t, number, vals[1].(*big.Int).Uint64())
		require.Equal(t, len(seed), len(vals[2].([]byte)))

		calldata, err = EncodeSetData(name, key, seed)
		require.NoError(t, err)
		vals, err = setDataFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.Equal(t, key, vals[1].(string))

		calldata, err = EncodeLinkToNode(name, node)
		require.NoError(t, err)
		vals, err = linkToNodeFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.Equal(t, node.Bytes(), vals[1].([]byte))

		calldata, err = EncodeInitialize([]Grant{*NewGrant(account, new(big.Int).SetUint64(number))}, [][]byte{name, seed})
		require.NoError(t, err)
		vals, err = initializeFn.DecodeCall(calldata)
		require.NoError(t, err)
		grants := vals[0].([]any)
		require.Len(t, grants, 1)
		require.True(t, account.Equal(grants[0].([]any)[0].(*types.Address)))
		require.Equal(t, number, grants[0].([]any)[1].(*big.Int).Uint64())
		require.Len(t, vals[1].([]any), 2)

		calldata, err = EncodeMulticall([][]byte{name, seed})
		require.NoError(t, err)
		vals, err = multicallFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.Len(t, vals[0].([]any), 2)

		require.Equal(t, KeyResource(key), new(big.Int).SetBytes(core.Keccak256([]byte(key)).Bytes()))
		require.Equal(t, NumberResource(number), new(big.Int).SetBytes(core.Keccak256(new(big.Int).SetUint64(number).FillBytes(make([]byte, 32))).Bytes()))

		if hash, err := Namehash(name); err == nil {
			require.Len(t, hash.Bytes(), 32)
			require.Equal(t, byte(0), name[len(name)-1])
		} else {
			require.ErrorIs(t, err, ErrDNSDecodingFailed)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/ens/permissionedresolver
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0x7b, 0x1c, 0x46, 0x1b})
	f.Add([]byte{0x57, 0x42, 0xbb, 0x26, 0x00})
	f.Add([]byte{0x8d, 0x66, 0x6f, 0x60})
	f.Add([]byte{0xba, 0x4a, 0xdc, 0x23})
	f.Add([]byte{0xf2, 0xa3, 0xe8, 0xdb})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		if typed, ok := errors.AsType[*UnsupportedProfileError](err); ok {
			require.Equal(t, data[4:8], typed.Selector[:])
		}
		if typed, ok := errors.AsType[*InvalidContentTypeError](err); ok {
			args, packErr := abi.Pack(errInvalidContentType.Inputs, typed.ContentType)
			require.NoError(t, packErr)
			require.Equal(t, data[4:4+len(args)], args)
		}
		if typed, ok := errors.AsType[*BytesError](err); ok {
			require.Contains(t, string(data[4:]), string(typed.Value))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeReturnsNeverPanic$' -fuzztime=10s ./protocols/ens/permissionedresolver
func FuzzDecodeReturnsNeverPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 96))
	f.Add(make([]byte, 160))
	f.Fuzz(func(t *testing.T, data []byte) {
		if inner, err := DecodeResolve(data); err == nil {
			require.LessOrEqual(t, len(inner), len(data))
		}
		if results, err := DecodeMulticall(data); err == nil {
			require.LessOrEqual(t, len(results), len(data)/32)
		}
		if roles, err := DecodeDecodeSetter(data); err == nil {
			require.Zero(t, new(big.Int).SetBytes(data[32:64]).Cmp(roles.Resource))
			require.Zero(t, new(big.Int).SetBytes(data[64:96]).Cmp(roles.RoleBitmap))
		}
		if a, err := DecodeAddress(data); err == nil {
			require.Equal(t, data[12:32], a.Bytes())
		}
		_, _ = DecodeData(data)
		_, _ = DecodeUint256(data)
		_, _ = DecodeBool(data)
	})
}

// go test -run '^$' -fuzz '^FuzzExtractTextsUpdatedNeverPanics$' -fuzztime=10s ./protocols/ens/permissionedresolver
func FuzzExtractTextsUpdatedNeverPanics(f *testing.F) {
	f.Add(uint8(2), make([]byte, 128), []byte{0x01})
	f.Add(uint8(1), []byte{0x01}, []byte{})
	f.Add(uint8(4), make([]byte, 256), []byte{0x02})
	f.Fuzz(func(t *testing.T, topicCount uint8, data, seed []byte) {
		topics := []*types.Hash{types.MustNewHashFromHex("0x14cf4389d9a790cb32a054e033d7e3d3b78119dee4fea3c0983aac1db3f54015")}
		for i := range int(topicCount % 4) {
			topics = append(topics, core.Keccak256(append([]byte{byte(i)}, seed...)))
		}
		logs := []tx.Log{{Address: types.MustNewAddressFromHex("0xeEef3e194152b4AE160c3bdE7eEdE0be2D69c40a"), Topics: topics, Data: data}}

		events, err := ExtractTextsUpdated(logs)
		if err == nil && len(events) == 1 {
			require.Len(t, topics, 3)
			require.Zero(t, new(big.Int).SetBytes(topics[1].Bytes()).Cmp(events[0].RecordID))
			require.True(t, topics[2].Equal(events[0].KeyHash))
		}
	})
}
