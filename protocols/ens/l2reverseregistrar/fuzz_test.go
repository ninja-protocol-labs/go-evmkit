package l2reverseregistrar

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip191"
)

// go test -run '^$' -fuzz '^FuzzCalldataRoundTrips$' -fuzztime=10s ./protocols/ens/l2reverseregistrar
func FuzzCalldataRoundTrips(f *testing.F) {
	f.Add("evmkit.eth", uint64(1700000000), []byte{0x11}, uint64(2147568180), uint8(2))
	f.Add("", uint64(0), []byte{}, uint64(0), uint8(0))
	f.Add("\x00\xff", ^uint64(0), make([]byte, 65), ^uint64(0), uint8(5))
	f.Fuzz(func(t *testing.T, name string, expiry uint64, seed []byte, coinType uint64, count uint8) {
		addr := types.NewAddressFromBytes(core.Keccak256(seed).Bytes()[12:])
		owned := types.NewAddressFromBytes(core.Keccak256(append([]byte{0x02}, seed...)).Bytes()[12:])
		contract := types.NewAddressFromBytes(core.Keccak256(append([]byte{0x01}, seed...)).Bytes()[12:])
		coinTypes := make([]*big.Int, count%6)
		for i := range coinTypes {
			coinTypes[i] = new(big.Int).Add(new(big.Int).SetUint64(coinType), big.NewInt(int64(i)))
		}

		calldata, err := EncodeSetNameForAddrWithSignature(addr, expiry, name, coinTypes, seed)
		require.NoError(t, err)
		vals, err := setNameForAddrWithSignatureFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.True(t, addr.Equal(vals[0].(*types.Address)))
		require.Equal(t, expiry, vals[1].(*big.Int).Uint64())
		require.Equal(t, name, vals[2].(string))
		require.Len(t, vals[3].([]any), len(coinTypes))
		for i, ct := range vals[3].([]any) {
			require.Zero(t, coinTypes[i].Cmp(ct.(*big.Int)))
		}
		require.Equal(t, len(seed), len(vals[4].([]byte)))

		calldata, err = EncodeSetNameForOwnableWithSignature(owned, addr, expiry, name, coinTypes, seed)
		require.NoError(t, err)
		vals, err = setNameForOwnableWithSignatureFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.True(t, owned.Equal(vals[0].(*types.Address)))
		require.True(t, addr.Equal(vals[1].(*types.Address)))
		require.Equal(t, name, vals[3].(string))
		require.Len(t, vals[4].([]any), len(coinTypes))

		packed := make([]byte, 0)
		for _, ct := range coinTypes {
			packed = append(packed, ct.FillBytes(make([]byte, 32))...)
		}
		tail := append(append(new(big.Int).SetUint64(expiry).FillBytes(make([]byte, 32)), name...), packed...)

		hash, err := SetNameForAddrHash(contract, addr, expiry, name, coinTypes)
		require.NoError(t, err)
		want := append(append(append(append([]byte{}, contract.Bytes()...), 0x64, 0x75, 0x2d, 0x0b), addr.Bytes()...), tail...)
		require.Equal(t, eip191.Hash(core.Keccak256(want).Bytes()).String(), hash.String())

		hash, err = SetNameForOwnableHash(contract, owned, addr, expiry, name, coinTypes)
		require.NoError(t, err)
		want = append(append(append(append(append([]byte{}, contract.Bytes()...), 0x3e, 0x1e, 0xc1, 0xe5), owned.Bytes()...), addr.Bytes()...), tail...)
		require.Equal(t, eip191.Hash(core.Keccak256(want).Bytes()).String(), hash.String())
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/ens/l2reverseregistrar
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0xd7, 0xa2, 0xae, 0x6a})
	f.Add([]byte{0x45, 0x70, 0xa0, 0x24})
	f.Add([]byte{0x85, 0x37, 0xa0, 0x0b})
	f.Add([]byte{0x8b, 0xaa, 0x57, 0x9f})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		known := 0
		for _, sentinel := range []error{ErrUnauthorised, ErrNotOwnerOfContract, ErrCoinTypeNotFound, ErrInvalidSignature, ErrSignatureExpired, ErrSignatureExpiryTooHigh, ErrUnknown} {
			if errors.Is(err, sentinel) {
				known++
			}
		}
		require.Equal(t, 1, known)
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeReturnsNeverPanic$' -fuzztime=10s ./protocols/ens/l2reverseregistrar
func FuzzDecodeReturnsNeverPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 64))
	f.Add(make([]byte, 96))
	f.Fuzz(func(t *testing.T, data []byte) {
		if name, err := DecodeNameForAddr(data); err == nil {
			require.LessOrEqual(t, len(name), len(data))
		}
		if coinType, err := DecodeCoinType(data); err == nil {
			require.Zero(t, coinType.Cmp(new(big.Int).SetBytes(data[:32])))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzExtractNeverPanics$' -fuzztime=10s ./protocols/ens/l2reverseregistrar
func FuzzExtractNeverPanics(f *testing.F) {
	f.Add(uint8(1), make([]byte, 64), []byte{0x01})
	f.Add(uint8(0), []byte{0x01}, []byte{})
	f.Add(uint8(2), make([]byte, 128), []byte{0x02})
	f.Fuzz(func(t *testing.T, topicCount uint8, data, seed []byte) {
		registrar := types.MustNewAddressFromHex("0x0000000000D8e504002cC26E3Ec46D81971C1664")
		topics := []types.Hash{*types.MustNewHashFromHex("0x8af7a4c7007a33f680904f3b64733396b730fef22d79555dee29801ca2e479a9")}
		for i := range int(topicCount % 3) {
			topics = append(topics, *core.Keccak256(append([]byte{byte(i)}, seed...)))
		}

		names, err := ExtractNamesForAddrChanged([]core.Log{{Address: registrar, Topics: topics, Data: data}})
		if err == nil && len(names) == 1 {
			require.Len(t, topics, 2)
			require.Equal(t, topics[1].Bytes()[12:], names[0].Addr.Bytes())
		}
	})
}
