package feeds

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// go test -run '^$' -fuzz '^FuzzEncodeGetRoundDataRoundTrip$' -fuzztime=10s ./protocols/chainlink/feeds
func FuzzEncodeGetRoundDataRoundTrip(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x07, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x8d, 0xfc})
	f.Add([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff})

	f.Fuzz(func(t *testing.T, roundIDRaw []byte) {
		if len(roundIDRaw) > 10 {
			roundIDRaw = roundIDRaw[len(roundIDRaw)-10:]
		}
		roundID := new(big.Int).SetBytes(roundIDRaw)

		data, err := EncodeGetRoundData(roundID)
		require.NoError(t, err)

		vals, err := getRoundDataFn.DecodeCall(data)
		require.NoError(t, err)
		require.Zero(t, roundID.Cmp(vals[0].(*big.Int)))
	})
}

// go test -run '^$' -fuzz '^FuzzRoundDataRoundTrip$' -fuzztime=10s ./protocols/chainlink/feeds
func FuzzRoundDataRoundTrip(f *testing.F) {
	f.Add(uint64(1), int64(165_327_740_000), uint64(1_795_586_656), uint64(1_795_586_675), uint16(7))
	f.Add(uint64(0), int64(-1), uint64(0), uint64(0), uint16(0))

	f.Fuzz(func(t *testing.T, aggregatorRound uint64, answerRaw int64, startedAtRaw, updatedAtRaw uint64, phase uint16) {
		roundID := new(big.Int).Or(new(big.Int).Lsh(new(big.Int).SetUint64(uint64(phase)), 64), new(big.Int).SetUint64(aggregatorRound))
		answer := big.NewInt(answerRaw)
		startedAt := new(big.Int).SetUint64(startedAtRaw)
		updatedAt := new(big.Int).SetUint64(updatedAtRaw)

		data, err := latestRoundDataFn.EncodeReturn(roundID, answer, startedAt, updatedAt, roundID)
		require.NoError(t, err)

		got, err := DecodeLatestRoundData(data)
		require.NoError(t, err)
		require.Zero(t, roundID.Cmp(got.RoundID))
		require.Zero(t, answer.Cmp(got.Answer))
		require.Zero(t, startedAt.Cmp(got.StartedAt))
		require.Zero(t, updatedAt.Cmp(got.UpdatedAt))
		require.Zero(t, roundID.Cmp(got.AnsweredInRound))
	})
}

// go test -run '^$' -fuzz '^FuzzAggregatorDecodersDoNotPanic$' -fuzztime=10s ./protocols/chainlink/feeds
func FuzzAggregatorDecodersDoNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x00})
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 96))
	f.Add(make([]byte, 5*32))

	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = DecodeDecimals(data)
		_, _ = DecodeDescription(data)
		_, _ = DecodeVersion(data)
		_, _ = DecodeGetRoundData(data)
		_, _ = DecodeLatestRoundData(data)
	})
}

// go test -run '^$' -fuzz '^FuzzGetRoundDataRequestValidate$' -fuzztime=10s ./protocols/chainlink/feeds
func FuzzGetRoundDataRequestValidate(f *testing.F) {
	f.Add(uint8(0), []byte{0x01}, false)
	f.Add(uint8(0x03), []byte{0x01}, true)
	f.Add(uint8(0x03), make([]byte, 11), false)
	f.Add(uint8(0x04), []byte{}, false)

	feed := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")

	f.Fuzz(func(t *testing.T, mask uint8, roundIDRaw []byte, negative bool) {
		var req *GetRoundDataRequest
		if mask&0x04 == 0 {
			req = &GetRoundDataRequest{}
			if mask&0x01 != 0 {
				req.Contract = feed
			}
			if mask&0x02 != 0 {
				req.RoundID = new(big.Int).SetBytes(roundIDRaw)
				if negative {
					req.RoundID.Neg(req.RoundID)
				}
			}
		}

		want := ""
		switch {
		case req == nil:
			want = "invalid request: request is nil"
		case req.Contract == nil:
			want = "invalid request: contract is nil"
		case req.RoundID == nil:
			want = "invalid request: roundId is nil"
		case req.RoundID.Sign() < 0:
			want = "invalid request: roundId is negative"
		case req.RoundID.BitLen() > 80:
			want = "invalid request: roundId exceeds uint80"
		}

		err := req.Validate()
		if want == "" {
			require.NoError(t, err)
			_, err = EncodeGetRoundData(req.RoundID)
			require.NoError(t, err)
			return
		}
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, want)
	})
}

// go test -run '^$' -fuzz '^FuzzAggregatorReadsSurviveArbitraryResult$' -fuzztime=10s ./protocols/chainlink/feeds
func FuzzAggregatorReadsSurviveArbitraryResult(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 31))
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 5*32))

	feed := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")

	f.Fuzz(func(t *testing.T, result []byte) {
		cli := mocks.NewClient(t)
		cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
			return nil
		}).Times(4)
		a := NewAggregatorV3Reader(cli)

		version, err := a.Version(t.Context(), nil, NewVersionRequest(feed))
		require.True(t, (err == nil) != (version == nil))
		round, err := a.GetRoundData(t.Context(), nil, NewGetRoundDataRequest(feed, big.NewInt(1)))
		require.True(t, (err == nil) != (round == nil))
		if round != nil {
			require.Equal(t, "1", round.RoundID.String())
		}
		latest, err := a.LatestRoundData(t.Context(), nil, NewLatestRoundDataRequest(feed))
		require.True(t, (err == nil) != (latest == nil))
		if latest != nil {
			require.NotZero(t, latest.UpdatedAt.Sign())
		}
		_, _ = a.Description(t.Context(), nil, NewDescriptionRequest(feed))
	})
}

// go test -run '^$' -fuzz '^FuzzDecodePricesArbitrary$' -fuzztime=10s ./protocols/chainlink/feeds
func FuzzDecodePricesArbitrary(f *testing.F) {
	f.Add([]byte{}, uint8(1))
	f.Add(make([]byte, 64), uint8(0))
	seed, _ := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), []any{[]any{true, make([]byte, 160)}, []any{false, []byte{0x01}}})
	f.Add(seed, uint8(1))
	f.Fuzz(func(t *testing.T, data []byte, n uint8) {
		n %= 8
		proxies := make([]types.Address, n)
		for i := range proxies {
			proxies[i] = *types.NewAddressFromBytes([]byte{byte(i + 1)})
		}
		rows, err := DecodePrices(proxies, data)
		if err != nil {
			require.Nil(t, rows)
			require.ErrorIs(t, err, rpc.ErrInvalidResponse)
		} else {
			require.Len(t, rows, int(n))
			for i, row := range rows {
				require.True(t, row.Proxy.Equal(&proxies[i]))
				require.True(t, (row.Price == nil) != (row.Err == nil))
				if row.Err != nil {
					require.True(t, errors.Is(row.Err, ErrNoDataPresent) || errors.Is(row.Err, ErrReverted) || errors.Is(row.Err, rpc.ErrInvalidResponse), "%v", row.Err)
					continue
				}
				require.Positive(t, row.Price.Round.UpdatedAt.Sign())
				require.True(t, ops.IsInt(row.Price.Round.Answer, 256))
				require.True(t, ops.IsUint(row.Price.Round.RoundID, 80))
				_, err := row.Price.DecimalString()
				require.NoError(t, err)
			}
		}

		rounds, err := DecodeLatestRoundDataBatch(proxies, data)
		if err != nil {
			require.Nil(t, rounds)
			require.ErrorIs(t, err, rpc.ErrInvalidResponse)
			return
		}
		require.Len(t, rounds, int(n))
		for _, row := range rounds {
			require.True(t, (row.Round == nil) != (row.Err == nil))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzPricesRoundTrip$' -fuzztime=10s ./protocols/chainlink/feeds
func FuzzPricesRoundTrip(f *testing.F) {
	f.Add(uint64(36348), int64(300012345678), uint64(1767225570), uint8(8), uint16(7), uint8(0))
	f.Add(uint64(1), int64(-5), uint64(0), uint8(0), uint16(0), uint8(0xff))
	f.Add(uint64(0), int64(0), uint64(1), uint8(255), uint16(0xffff), uint8(0x0f))
	f.Fuzz(func(t *testing.T, aggregatorRound uint64, answerRaw int64, updatedAtRaw uint64, decimals uint8, phase uint16, failMask uint8) {
		roundID := new(big.Int).Or(new(big.Int).Lsh(new(big.Int).SetUint64(uint64(phase)), 64), new(big.Int).SetUint64(aggregatorRound))
		answer := new(big.Int).Mul(big.NewInt(answerRaw), new(big.Int).Lsh(big.NewInt(1), uint(phase%190)))
		updatedAt := new(big.Int).SetUint64(updatedAtRaw)
		round, err := latestRoundDataFn.EncodeReturn(roundID, answer, big.NewInt(1), updatedAt, roundID)
		require.NoError(t, err)
		dec, err := decimalsFn.EncodeReturn(decimals)
		require.NoError(t, err)
		reasonArgs, err := abi.Pack(abi.NewTypes(abi.String), "No data present")
		require.NoError(t, err)
		noData := append([]byte{0x08, 0xc3, 0x79, 0xa0}, reasonArgs...)

		proxies := make([]types.Address, 4)
		items := make([]any, 0, 8)
		for i := range proxies {
			proxies[i] = *types.NewAddressFromBytes([]byte{byte(i + 1), 0x01})
			roundOK := failMask&(1<<(2*i)) == 0
			decOK := failMask&(1<<(2*i+1)) == 0
			if roundOK {
				items = append(items, []any{true, round})
			} else {
				items = append(items, []any{false, noData})
			}
			if decOK {
				items = append(items, []any{true, dec})
			} else {
				items = append(items, []any{false, []byte{}})
			}
		}
		data, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), items)
		require.NoError(t, err)

		rows, err := DecodePrices(proxies, data)
		require.NoError(t, err)
		require.Len(t, rows, 4)
		want := new(big.Rat).SetFrac(answer, ops.Pow10(uint(decimals)))
		for i, row := range rows {
			roundOK := failMask&(1<<(2*i)) == 0
			decOK := failMask&(1<<(2*i+1)) == 0
			switch {
			case !roundOK:
				require.ErrorIs(t, row.Err, ErrNoDataPresent)
			case updatedAt.Sign() == 0:
				require.ErrorIs(t, row.Err, ErrNoDataPresent)
			case !decOK:
				require.ErrorIs(t, row.Err, ErrReverted)
				require.NotErrorIs(t, row.Err, ErrNoDataPresent)
			default:
				require.NoError(t, row.Err)
				require.Zero(t, roundID.Cmp(row.Price.Round.RoundID))
				require.Zero(t, answer.Cmp(row.Price.Round.Answer))
				require.Zero(t, updatedAt.Cmp(row.Price.Round.UpdatedAt))
				require.Equal(t, decimals, row.Price.Decimals)
				r, err := row.Price.Rat()
				require.NoError(t, err)
				require.Zero(t, want.Cmp(r))
				s, err := row.Price.DecimalString()
				require.NoError(t, err)
				parsed, ok := new(big.Rat).SetString(s)
				require.True(t, ok, s)
				require.Zero(t, want.Cmp(parsed))
				p, err := NewPrice(row.Price.Round, decimals)
				require.NoError(t, err)
				require.Equal(t, row.Price.Copy(), p)
			}
		}

		roundItems := make([]any, 0, 4)
		for i := range proxies {
			if failMask&(1<<(2*i)) == 0 {
				roundItems = append(roundItems, []any{true, round})
			} else {
				roundItems = append(roundItems, []any{false, noData})
			}
		}
		roundData, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), roundItems)
		require.NoError(t, err)
		rounds, err := DecodeLatestRoundDataBatch(proxies, roundData)
		require.NoError(t, err)
		for i, row := range rounds {
			if failMask&(1<<(2*i)) != 0 || updatedAt.Sign() == 0 {
				require.ErrorIs(t, row.Err, ErrNoDataPresent)
				continue
			}
			require.NoError(t, row.Err)
			require.Zero(t, answer.Cmp(row.Round.Answer))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzEncodePricesLayout$' -fuzztime=10s ./protocols/chainlink/feeds
func FuzzEncodePricesLayout(f *testing.F) {
	f.Add([]byte{0x01}, uint8(1), true)
	f.Add(make([]byte, 40), uint8(5), false)
	f.Fuzz(func(t *testing.T, seed []byte, n uint8, allowFailure bool) {
		n %= 64
		proxies := make([]types.Address, n)
		for i := range proxies {
			raw := make([]byte, 20)
			copy(raw, seed)
			raw[19] ^= byte(i)
			raw[0] |= 0x80
			proxies[i] = *types.NewAddressFromBytes(raw)
		}
		data, err := EncodePrices(proxies, allowFailure)
		if n == 0 {
			require.Error(t, err)
			return
		}
		require.NoError(t, err)
		require.Len(t, data, 68+384*int(n))
		rounds, err := EncodeLatestRoundDataBatch(proxies, allowFailure)
		require.NoError(t, err)
		require.Len(t, rounds, 68+192*int(n))

		call := abi.NewFunction("aggregate3", abi.NewTypes(abi.Slice(abi.Tuple(abi.Address, abi.Bool, abi.Bytes))), nil)
		vals, err := call.DecodeCall(data)
		require.NoError(t, err)
		elems := vals[0].([]any)
		require.Len(t, elems, 2*int(n))
		for i := range proxies {
			r := elems[2*i].([]any)
			d := elems[2*i+1].([]any)
			require.True(t, proxies[i].Equal(r[0].(*types.Address)))
			require.True(t, proxies[i].Equal(d[0].(*types.Address)))
			require.Equal(t, allowFailure, r[1])
			require.Equal(t, EncodeLatestRoundData(), r[2])
			require.Equal(t, EncodeDecimals(), d[2])
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeFeedMetadata$' -fuzztime=10s ./protocols/chainlink/feeds
func FuzzDecodeFeedMetadata(f *testing.F) {
	f.Add([]byte{}, uint8(1), "ETH / USD", uint8(8), uint64(6), uint16(0))
	f.Add([]byte{0x01}, uint8(0), "", uint8(0), uint64(0), uint16(0x1ff))
	f.Fuzz(func(t *testing.T, arbitrary []byte, n uint8, desc string, decimals uint8, version uint64, failMask uint16) {
		n %= 4
		proxies := make([]types.Address, n)
		for i := range proxies {
			proxies[i] = *types.NewAddressFromBytes([]byte{byte(i + 1), 0x02})
		}

		rows, err := DecodeFeedMetadata(proxies, arbitrary)
		if err != nil {
			require.Nil(t, rows)
			require.ErrorIs(t, err, rpc.ErrInvalidResponse)
		} else {
			require.Len(t, rows, int(n))
		}

		dec, err := decimalsFn.EncodeReturn(decimals)
		require.NoError(t, err)
		descData, err := descriptionFn.EncodeReturn(desc)
		require.NoError(t, err)
		ver, err := versionFn.EncodeReturn(new(big.Int).SetUint64(version))
		require.NoError(t, err)
		items := make([]any, 0, 3*int(n))
		for i := range int(n) {
			for j, word := range [][]byte{dec, descData, ver} {
				if failMask&(1<<(3*i+j)) != 0 {
					items = append(items, []any{false, []byte{}})
				} else {
					items = append(items, []any{true, word})
				}
			}
		}
		data, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), items)
		require.NoError(t, err)
		rows, err = DecodeFeedMetadata(proxies, data)
		require.NoError(t, err)
		require.Len(t, rows, int(n))
		for i, row := range rows {
			require.True(t, row.Proxy.Equal(&proxies[i]))
			if failMask&(1<<(3*i)) != 0 {
				require.ErrorIs(t, row.DecimalsErr, ErrReverted)
			} else {
				require.NoError(t, row.DecimalsErr)
				require.Equal(t, decimals, row.Decimals)
			}
			if failMask&(1<<(3*i+1)) != 0 {
				require.ErrorIs(t, row.DescriptionErr, ErrReverted)
				require.Empty(t, row.Description)
			} else {
				require.NoError(t, row.DescriptionErr)
				require.Equal(t, desc, row.Description)
			}
			if failMask&(1<<(3*i+2)) != 0 {
				require.ErrorIs(t, row.VersionErr, ErrReverted)
				require.Nil(t, row.Version)
			} else {
				require.NoError(t, row.VersionErr)
				require.Equal(t, new(big.Int).SetUint64(version).String(), row.Version.String())
			}
		}
	})
}

// go test -run '^$' -fuzz '^FuzzSequencerStatus$' -fuzztime=10s ./protocols/chainlink/feeds
func FuzzSequencerStatus(f *testing.F) {
	f.Add([]byte{0x00}, []byte{0x66, 0x1d, 0x5c, 0xcf}, uint64(1713191136), uint64(3600), []byte{})
	f.Add([]byte{0x01}, []byte{}, uint64(0), uint64(0), []byte{0x01})
	f.Add([]byte{0xff, 0xff}, []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, ^uint64(0), ^uint64(0), []byte{0xfe})
	f.Fuzz(func(t *testing.T, answerRaw, startedRaw []byte, now, grace uint64, arbitrary []byte) {
		answer := new(big.Int).SetBytes(answerRaw)
		if len(answerRaw) > 0 && answerRaw[0]&0x80 != 0 {
			answer.Neg(answer)
		}
		if answer.BitLen() > 255 {
			return
		}
		startedAt := new(big.Int).SetBytes(startedRaw)
		if startedAt.BitLen() > 256 {
			return
		}
		data, err := latestRoundDataFn.EncodeReturn(big.NewInt(1), answer, startedAt, big.NewInt(1), big.NewInt(1))
		require.NoError(t, err)

		s, err := DecodeSequencerStatus(data)
		switch {
		case answer.Sign() != 0 && answer.Cmp(big.NewInt(1)) != 0:
			require.Nil(t, s)
			require.ErrorIs(t, err, ErrUnknownSequencerStatus)
		case startedAt.Sign() == 0:
			require.Nil(t, s)
			require.ErrorIs(t, err, ErrSequencerNotInitialized)
		default:
			require.NoError(t, err)
			require.Equal(t, answer.Sign() == 0, s.Up())
			want := answer.Sign() == 0 && new(big.Int).SetUint64(now).Cmp(new(big.Int).Add(startedAt, new(big.Int).SetUint64(grace))) > 0
			require.Equal(t, want, s.Ready(now, grace))
			require.Zero(t, s.Round.StartedAt.Cmp(startedAt))
		}

		s, err = DecodeSequencerStatus(arbitrary)
		if err != nil {
			require.Nil(t, s)
			require.True(t, errors.Is(err, rpc.ErrInvalidResponse) || errors.Is(err, ErrUnknownSequencerStatus) || errors.Is(err, ErrSequencerNotInitialized))
			return
		}
		require.Len(t, arbitrary, 160)
		require.True(t, s.Round.Answer.Sign() == 0 || s.Round.Answer.Cmp(big.NewInt(1)) == 0)
		require.Positive(t, s.Round.StartedAt.Sign())
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeGetRoundDataBatchArbitrary$' -fuzztime=10s ./protocols/chainlink/feeds
func FuzzDecodeGetRoundDataBatchArbitrary(f *testing.F) {
	f.Add([]byte{}, uint8(0), uint64(0))
	seed, _ := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), []any{[]any{true, make([]byte, 160)}, []any{false, []byte{0x01}}})
	f.Add(seed, uint8(2), uint64(0))
	f.Fuzz(func(t *testing.T, data []byte, n uint8, roundID uint64) {
		n %= 8
		queries := make([]RoundQuery, n)
		for i := range queries {
			queries[i] = NewRoundQuery(types.NewAddressFromBytes([]byte{byte(i + 1)}), new(big.Int).SetUint64(roundID+uint64(i)))
		}
		rows, err := DecodeGetRoundDataBatch(queries, data)
		if err != nil {
			require.Nil(t, rows)
			require.ErrorIs(t, err, rpc.ErrInvalidResponse)
			return
		}
		require.Len(t, rows, int(n))
		for i, row := range rows {
			require.True(t, row.Proxy.Equal(&queries[i].Proxy))
			require.True(t, (row.Round == nil) != (row.Err == nil))
			if row.Err != nil {
				require.True(t, errors.Is(row.Err, ErrNoDataPresent) || errors.Is(row.Err, ErrReverted) || errors.Is(row.Err, ErrRoundMismatch) || errors.Is(row.Err, rpc.ErrInvalidResponse), "%v", row.Err)
				continue
			}
			require.Zero(t, queries[i].RoundID.Cmp(row.Round.RoundID))
			require.Positive(t, row.Round.UpdatedAt.Sign())
		}
	})
}

// go test -run '^$' -fuzz '^FuzzGetRoundDataBatchRoundTrip$' -fuzztime=10s ./protocols/chainlink/feeds
func FuzzGetRoundDataBatchRoundTrip(f *testing.F) {
	f.Add(uint64(36348), uint16(7), int64(300012345678), uint64(1767225570), uint8(0), uint8(0), true)
	f.Add(uint64(1), uint16(0), int64(-5), uint64(0), uint8(0xff), uint8(0x0f), false)
	f.Add(^uint64(0), uint16(0xffff), int64(0), uint64(1), uint8(0x0f), uint8(0xf0), true)
	f.Fuzz(func(t *testing.T, aggregatorRound uint64, phase uint16, answerRaw int64, updatedAtRaw uint64, failMask, mismatchMask uint8, allowFailure bool) {
		base := new(big.Int).Or(new(big.Int).Lsh(new(big.Int).SetUint64(uint64(phase)), 64), new(big.Int).SetUint64(aggregatorRound))
		reasonArgs, err := abi.Pack(abi.NewTypes(abi.String), "No data present")
		require.NoError(t, err)
		noData := append([]byte{0x08, 0xc3, 0x79, 0xa0}, reasonArgs...)

		queries := make([]RoundQuery, 4)
		items := make([]any, 0, 4)
		for i := range queries {
			roundID := new(big.Int).Xor(base, big.NewInt(int64(i)))
			queries[i] = NewRoundQuery(types.NewAddressFromBytes([]byte{byte(i + 1), 0x01}), roundID)
			replyID := roundID
			if mismatchMask&(1<<i) != 0 {
				replyID = new(big.Int).Xor(roundID, big.NewInt(1<<4))
			}
			reply, err := getRoundDataFn.EncodeReturn(replyID, big.NewInt(answerRaw), big.NewInt(1), new(big.Int).SetUint64(updatedAtRaw), replyID)
			require.NoError(t, err)
			if failMask&(1<<i) != 0 {
				items = append(items, []any{false, noData})
			} else {
				items = append(items, []any{true, reply})
			}
		}

		calldata, err := EncodeGetRoundDataBatch(queries, allowFailure)
		require.NoError(t, err)
		require.Len(t, calldata, 68+224*len(queries))
		call := abi.NewFunction("aggregate3", abi.NewTypes(abi.Slice(abi.Tuple(abi.Address, abi.Bool, abi.Bytes))), nil)
		vals, err := call.DecodeCall(calldata)
		require.NoError(t, err)
		elems := vals[0].([]any)
		require.Len(t, elems, len(queries))
		for i, q := range queries {
			e := elems[i].([]any)
			require.True(t, q.Proxy.Equal(e[0].(*types.Address)))
			require.Equal(t, allowFailure, e[1])
			inner, err := getRoundDataFn.DecodeCall(e[2].([]byte))
			require.NoError(t, err)
			require.Zero(t, q.RoundID.Cmp(inner[0].(*big.Int)))
		}

		data, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), items)
		require.NoError(t, err)
		rows, err := DecodeGetRoundDataBatch(queries, data)
		require.NoError(t, err)
		require.Len(t, rows, len(queries))
		for i, row := range rows {
			switch {
			case failMask&(1<<i) != 0:
				require.ErrorIs(t, row.Err, ErrNoDataPresent)
			case updatedAtRaw == 0:
				require.ErrorIs(t, row.Err, ErrNoDataPresent)
			case mismatchMask&(1<<i) != 0:
				require.ErrorIs(t, row.Err, ErrRoundMismatch)
			default:
				require.NoError(t, row.Err)
				require.Zero(t, queries[i].RoundID.Cmp(row.Round.RoundID))
				require.Equal(t, answerRaw, row.Round.Answer.Int64())
				require.Equal(t, updatedAtRaw, row.Round.UpdatedAt.Uint64())
			}
		}
	})
}

// go test -run '^$' -fuzz '^FuzzSplitRoundIDRoundTrip$' -fuzztime=10s ./protocols/chainlink/feeds
func FuzzSplitRoundIDRoundTrip(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x07, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x94, 0x22})
	f.Add([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff})
	f.Add([]byte{0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00})

	f.Fuzz(func(t *testing.T, raw []byte) {
		id := new(big.Int).SetBytes(raw)

		phase, round, err := SplitRoundID(id)
		if !ops.IsUint(id, 80) {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)
		require.Zero(t, id.Cmp(PhaseRoundID(phase, round)))
		require.Zero(t, new(big.Int).Rsh(id, 64).Cmp(ops.BigFromUint(phase)))
	})
}
