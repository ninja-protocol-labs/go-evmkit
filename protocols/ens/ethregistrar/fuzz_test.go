package ethregistrar

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
)

// go test -run '^$' -fuzz '^FuzzComputeCommitmentMatchesMakeCommitmentCalldata$' -fuzztime=10s ./protocols/ens/ethregistrar
func FuzzComputeCommitmentMatchesMakeCommitmentCalldata(f *testing.F) {
	f.Add("evmkit", []byte{0x11}, []byte{0x65, 0x46}, []byte{0x22}, []byte{0x33}, uint64(31536000), []byte{0x9b})
	f.Add("🦊", []byte{}, []byte{}, []byte{}, []byte{}, uint64(0), []byte{})
	f.Add("a", []byte{0xff}, []byte{0xff}, []byte{0xff}, []byte{0xff}, ^uint64(0), []byte{0xff})
	f.Fuzz(func(t *testing.T, label string, ownerSeed, secretSeed, subregistrySeed, resolverSeed []byte, duration uint64, referrerSeed []byte) {
		owner := types.NewAddressFromBytes(core.Keccak256(ownerSeed).Bytes()[12:])
		subregistry := types.NewAddressFromBytes(core.Keccak256(subregistrySeed).Bytes()[12:])
		resolver := types.NewAddressFromBytes(core.Keccak256(resolverSeed).Bytes()[12:])
		secret := [32]byte(core.Keccak256(secretSeed).Bytes())
		referrer := [32]byte(core.Keccak256(referrerSeed).Bytes())
		r := NewRegistration(label, owner, secret, subregistry, resolver, duration, referrer)

		commitment, err := ComputeCommitment(r)
		if label == "" {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		calldata, err := EncodeMakeCommitment(r)
		require.NoError(t, err)
		require.True(t, commitment.Equal(core.Keccak256(calldata[4:])))

		vals, err := makeCommitmentFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.Equal(t, label, vals[0])
		require.True(t, owner.Equal(vals[1].(*types.Address)))
		require.Equal(t, secret[:], vals[2])
		require.True(t, subregistry.Equal(vals[3].(*types.Address)))
		require.True(t, resolver.Equal(vals[4].(*types.Address)))
		require.Equal(t, duration, vals[5])
		require.Equal(t, referrer[:], vals[6])
	})
}

// go test -run '^$' -fuzz '^FuzzRegisterCalldataRoundTrips$' -fuzztime=10s ./protocols/ens/ethregistrar
func FuzzRegisterCalldataRoundTrips(f *testing.F) {
	f.Add("evmkit", []byte{0x01}, uint64(31536000), []byte{0x02})
	f.Add("x", []byte{}, uint64(0), []byte{})
	f.Fuzz(func(t *testing.T, label string, seed []byte, duration uint64, referrerSeed []byte) {
		if label == "" {
			return
		}
		owner := types.NewAddressFromBytes(core.Keccak256(seed).Bytes()[12:])
		token := types.NewAddressFromBytes(core.Keccak256(append([]byte{0x7}, seed...)).Bytes()[12:])
		secret := [32]byte(core.Keccak256(append([]byte{0x5}, seed...)).Bytes())
		referrer := [32]byte(core.Keccak256(referrerSeed).Bytes())
		r := NewRegistration(label, owner, secret, owner, token, duration, referrer)

		calldata, err := EncodeRegister(r, token)
		require.NoError(t, err)
		vals, err := registerFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.Equal(t, label, vals[0])
		require.True(t, owner.Equal(vals[1].(*types.Address)))
		require.Equal(t, secret[:], vals[2])
		require.True(t, owner.Equal(vals[3].(*types.Address)))
		require.True(t, token.Equal(vals[4].(*types.Address)))
		require.Equal(t, duration, vals[5])
		require.True(t, token.Equal(vals[6].(*types.Address)))
		require.Equal(t, referrer[:], vals[7])

		commitment, err := ComputeCommitment(r)
		require.NoError(t, err)
		makeCommitment, err := EncodeMakeCommitment(r)
		require.NoError(t, err)
		require.True(t, commitment.Equal(core.Keccak256(makeCommitment[4:])))
	})
}

// go test -run '^$' -fuzz '^FuzzRenewBatchCalldataRoundTrips$' -fuzztime=10s ./protocols/ens/ethregistrar
func FuzzRenewBatchCalldataRoundTrips(f *testing.F) {
	f.Add("evmkit", "nick", uint64(31536000), uint64(1), uint8(2))
	f.Add("", "", uint64(0), uint64(0), uint8(0))
	f.Fuzz(func(t *testing.T, first, second string, d1, d2 uint64, n uint8) {
		token := types.MustNewAddressFromHex("0x240b0316Df57887DBBE58b586508b19e633a14aa")
		var rds []*RenewData
		for i := range int(n % 8) {
			if i%2 == 0 {
				rds = append(rds, NewRenewData(first, d1, [32]byte{byte(i)}))
			} else {
				rds = append(rds, NewRenewData(second, d2, [32]byte{byte(i)}))
			}
		}

		calldata, err := EncodeRenewBatch(rds, token)
		require.NoError(t, err)
		vals, err := renewBatchFn.DecodeCall(calldata)
		require.NoError(t, err)
		items, ok := vals[0].([]any)
		require.True(t, ok)
		require.Len(t, items, len(rds))
		for i, item := range items {
			fields, ok := item.([]any)
			require.True(t, ok)
			require.Equal(t, rds[i].Label, fields[0])
			require.Equal(t, rds[i].Duration, fields[1])
			require.Equal(t, rds[i].Referrer[:], fields[2])
		}
		require.True(t, token.Equal(vals[1].(*types.Address)))

		if len(rds) > 0 {
			single, err := EncodeRenew(rds[0], token)
			require.NoError(t, err)
			vals, err := renewFn.DecodeCall(single)
			require.NoError(t, err)
			fields, ok := vals[0].([]any)
			require.True(t, ok)
			require.Equal(t, rds[0].Label, fields[0])
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/ens/ethregistrar
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0x6b, 0xe6, 0x14, 0xe3})
	f.Add([]byte{0x0c, 0xb9, 0xdf, 0x3f, 0x00})
	f.Add([]byte{0xa0, 0x96, 0xb8, 0x44})
	f.Add([]byte{0x49, 0xe2, 0x7c, 0xff})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		if tooNew, ok := errors.AsType[*CommitmentTooNewError](err); ok {
			args, packErr := abi.Pack(errCommitmentTooNew.Inputs, tooNew.Commitment[:], tooNew.ValidFrom, tooNew.BlockTimestamp)
			require.NoError(t, packErr)
			require.Equal(t, data[4:4+len(args)], args)
		}
		if tooOld, ok := errors.AsType[*CommitmentTooOldError](err); ok {
			args, packErr := abi.Pack(errCommitmentTooOld.Inputs, tooOld.Commitment[:], tooOld.ValidTo, tooOld.BlockTimestamp)
			require.NoError(t, packErr)
			require.Equal(t, data[4:4+len(args)], args)
		}
		if short, ok := errors.AsType[*DurationTooShortError](err); ok {
			args, packErr := abi.Pack(errDurationTooShort.Inputs, short.Duration, short.MinDuration)
			require.NoError(t, packErr)
			require.Equal(t, data[4:4+len(args)], args)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeReturnsNeverPanic$' -fuzztime=10s ./protocols/ens/ethregistrar
func FuzzDecodeReturnsNeverPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 64))
	f.Fuzz(func(t *testing.T, data []byte) {
		if v, err := DecodeUint64(data); err == nil {
			word, packErr := abi.Pack(abi.NewTypes(abi.Uint64), v)
			require.NoError(t, packErr)
			require.Equal(t, data[:32], word)
		}
		if v, err := DecodeUint256(data); err == nil {
			require.Equal(t, new(big.Int).SetBytes(data[:32]), v)
		}
		if p, err := DecodeGetRegisterPrice(data); err == nil {
			require.Equal(t, new(big.Int).SetBytes(data[32:64]), p.Premium)
		}
		_, _ = DecodeRegister(data)
		_, _ = DecodeBool(data)
		_, _ = DecodeAddress(data)
		_, _ = DecodeMakeCommitment(data)
	})
}

// go test -run '^$' -fuzz '^FuzzExtractorsNeverPanic$' -fuzztime=10s ./protocols/ens/ethregistrar
func FuzzExtractorsNeverPanic(f *testing.F) {
	f.Add(uint8(0), uint8(3), []byte{0x01}, []byte{})
	f.Add(uint8(1), uint8(3), make([]byte, 320), []byte{0x02})
	f.Add(uint8(2), uint8(1), make([]byte, 32), []byte{0x03})
	f.Fuzz(func(t *testing.T, which, topicCount uint8, data, seed []byte) {
		topic0s := []string{
			"0x561eb038a114723afa3c72b445add7b8602de546264da1e7e826af628316dbcb",
			"0xebd3982eafd13b820e3edb2a4abd57a82ce3b8802e0cd45637a5de51383f9fac",
			"0xbd0c01e5bf66003280556423db4a8bf79043c146ac57f657c30049dd43316649",
			"0x1c7fc0b502196498c71ac9519a0d4b981ad9332bb9f67a3688f7beda68fb7ac9",
		}
		topics := []*types.Hash{types.MustNewHashFromHex(topic0s[int(which)%len(topic0s)])}
		for i := range int(topicCount % 5) {
			topics = append(topics, core.Keccak256(append([]byte{byte(i)}, seed...)))
		}
		logs := []tx.Log{{Address: types.MustNewAddressFromHex("0xf633e7FC17e2bbE0D0965D18ec1821dcB754a3d3"), Topics: topics, Data: data}}

		_, _ = ExtractCommitmentsMade(logs)
		_, _ = ExtractNamesRegistered(logs)
		_, _ = ExtractNamesRenewed(logs)
		_, _ = ExtractRentPriceOracleUpdates(logs)
	})
}
