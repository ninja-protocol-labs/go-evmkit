package feeds

import (
	"encoding/json/jsontext"
	"errors"
	"math/big"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/multicall3"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestEncodeDecimals(t *testing.T) {
	require.Equal(t, []byte{0x31, 0x3c, 0xe5, 0x67}, EncodeDecimals())
}

func TestDecodeDecimals(t *testing.T) {
	data, err := abi.Pack(abi.NewTypes(abi.Uint8), uint8(8))
	require.NoError(t, err)

	got, err := DecodeDecimals(data)
	require.NoError(t, err)
	require.Equal(t, uint8(8), got)
}

func TestDecodeDecimalsRejectsGarbage(t *testing.T) {
	_, err := DecodeDecimals([]byte{0x01, 0x02})
	require.ErrorContains(t, err, "chainlinkfeeds: decodeDecimals: ")
}

func TestEncodeDescription(t *testing.T) {
	require.Equal(t, []byte{0x72, 0x84, 0xe4, 0x16}, EncodeDescription())
}

func TestDecodeDescription(t *testing.T) {
	data, err := abi.Pack(abi.NewTypes(abi.String), "ETH / USD")
	require.NoError(t, err)

	got, err := DecodeDescription(data)
	require.NoError(t, err)
	require.Equal(t, "ETH / USD", got)
}

func TestDecodeDescriptionRejectsGarbage(t *testing.T) {
	_, err := DecodeDescription([]byte{0x01, 0x02})
	require.ErrorContains(t, err, "chainlinkfeeds: decodeDescription: ")
}

func TestEncodeVersion(t *testing.T) {
	require.Equal(t, []byte{0x54, 0xfd, 0x4d, 0x50}, EncodeVersion())
}

func TestDecodeVersion(t *testing.T) {
	data, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(6))
	require.NoError(t, err)

	got, err := DecodeVersion(data)
	require.NoError(t, err)
	require.Zero(t, big.NewInt(6).Cmp(got))
}

func TestDecodeVersionRejectsGarbage(t *testing.T) {
	_, err := DecodeVersion([]byte{0x01, 0x02})
	require.ErrorContains(t, err, "chainlinkfeeds: decodeVersion: ")
}

func TestEncodeGetRoundData(t *testing.T) {
	roundID := new(big.Int).Or(new(big.Int).Lsh(big.NewInt(7), 64), big.NewInt(36348))
	data, err := EncodeGetRoundData(roundID)
	require.NoError(t, err)
	require.Equal(t, []byte{0x9a, 0x6f, 0xc8, 0xf5}, data[:4])
	require.Len(t, data, 4+32)

	vals, err := getRoundDataFn.DecodeCall(data)
	require.NoError(t, err)
	require.Zero(t, roundID.Cmp(vals[0].(*big.Int)))
}

func TestEncodeGetRoundDataRejectsOutOfRange(t *testing.T) {
	_, err := EncodeGetRoundData(new(big.Int).Lsh(big.NewInt(1), 80))
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "chainlinkfeeds: encodeGetRoundData: ")

	_, err = EncodeGetRoundData(big.NewInt(-1))
	require.Error(t, err)
}

func TestEncodeLatestRoundData(t *testing.T) {
	require.Equal(t, []byte{0xfe, 0xaf, 0x96, 0x8c}, EncodeLatestRoundData())
}

func TestDecodeRoundData(t *testing.T) {
	roundID := new(big.Int).Or(new(big.Int).Lsh(big.NewInt(7), 64), big.NewInt(36348))
	answer := big.NewInt(165_327_740_000)
	startedAt := big.NewInt(1_795_586_656)
	updatedAt := big.NewInt(1_795_586_675)
	data, err := latestRoundDataFn.EncodeReturn(roundID, answer, startedAt, updatedAt, roundID)
	require.NoError(t, err)
	want := NewRoundData(roundID, answer, startedAt, updatedAt, roundID)

	latest, err := DecodeLatestRoundData(data)
	require.NoError(t, err)
	require.Equal(t, want, latest)

	round, err := DecodeGetRoundData(data)
	require.NoError(t, err)
	require.Equal(t, want, round)
}

func TestDecodeRoundDataKeepsNegativeAnswer(t *testing.T) {
	answer := big.NewInt(-42)
	data, err := latestRoundDataFn.EncodeReturn(big.NewInt(1), answer, big.NewInt(2), big.NewInt(3), big.NewInt(1))
	require.NoError(t, err)

	got, err := DecodeLatestRoundData(data)
	require.NoError(t, err)
	require.Zero(t, answer.Cmp(got.Answer))
}

func TestDecodeRoundDataRejectsGarbage(t *testing.T) {
	for _, data := range [][]byte{nil, {0x01}, make([]byte, 4*32)} {
		_, err := DecodeLatestRoundData(data)
		require.ErrorContains(t, err, "chainlinkfeeds: decodeLatestRoundData: ")
		_, err = DecodeGetRoundData(data)
		require.ErrorContains(t, err, "chainlinkfeeds: decodeGetRoundData: ")
	}
}

func TestMapRevertError(t *testing.T) {
	noData, err := abi.Pack(abi.NewTypes(abi.String), reasonNoDataPresent)
	require.NoError(t, err)
	noDataRevert := append([]byte{0x08, 0xc3, 0x79, 0xa0}, noData...)
	other, err := abi.Pack(abi.NewTypes(abi.String), "other reason")
	require.NoError(t, err)
	otherRevert := append([]byte{0x08, 0xc3, 0x79, 0xa0}, other...)

	for _, tc := range []struct {
		name string
		data jsontext.Value
		want error
	}{
		{"no data present", jsontext.Value(`"` + encoding.Hex.EncodePrefixed(noDataRevert) + `"`), ErrNoDataPresent},
		{"other reason", jsontext.Value(`"` + encoding.Hex.EncodePrefixed(otherRevert) + `"`), ErrReverted},
		{"empty revert", jsontext.Value(`"0x"`), ErrReverted},
		{"no data", nil, ErrReverted},
		{"not a string", jsontext.Value(`{"x":1}`), ErrReverted},
		{"not hex", jsontext.Value(`"0xzz"`), ErrReverted},
		{"custom error selector", jsontext.Value(`"0xdeadbeef"`), ErrReverted},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: tc.data}
			err := MapRevertError(rpcErr)
			require.ErrorIs(t, err, tc.want)
			require.ErrorIs(t, err, rpcErr)
		})
	}

	plain := errors.New("dial tcp: connection refused")
	require.Equal(t, plain, MapRevertError(plain))
	require.NoError(t, MapRevertError(nil))
	require.NoError(t, MapRevertError((*rpc.ResponseError)(nil)))

	for _, rpcErr := range []*rpc.ResponseError{
		{Code: -32602, Message: "invalid params"},
		{Code: -32603, Message: "internal error", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(noDataRevert) + `"`)},
	} {
		err := MapRevertError(rpcErr)
		require.Same(t, rpcErr, err)
		require.NotErrorIs(t, err, ErrReverted)
		require.NotErrorIs(t, err, ErrNoDataPresent)
	}
}

func TestEncodePricesLayout(t *testing.T) {
	eth := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")
	usdc := types.MustNewAddressFromHex("0x8fFfFfd4AfB6115b954Bd326cbe7B4BA576818f6")
	proxies := []types.Address{*eth, *usdc, *eth}

	got, err := EncodePrices(proxies, true)
	require.NoError(t, err)
	want := multicall3.NewCalls3()
	want.Add(eth, true, EncodeLatestRoundData()).Add(eth, true, EncodeDecimals())
	want.Add(usdc, true, EncodeLatestRoundData()).Add(usdc, true, EncodeDecimals())
	want.Add(eth, true, EncodeLatestRoundData()).Add(eth, true, EncodeDecimals())
	wantData, err := multicall3.EncodeAggregate3(want)
	require.NoError(t, err)
	require.Equal(t, wantData, got)
	require.Len(t, got, 68+384*len(proxies))

	strict, err := EncodePrices(proxies, false)
	require.NoError(t, err)
	require.NotEqual(t, got, strict)

	rounds, err := EncodeLatestRoundDataBatch(proxies, false)
	require.NoError(t, err)
	wantRounds := multicall3.NewCalls3()
	wantRounds.Add(eth, false, EncodeLatestRoundData()).Add(usdc, false, EncodeLatestRoundData()).Add(eth, false, EncodeLatestRoundData())
	wantRoundsData, err := multicall3.EncodeAggregate3(wantRounds)
	require.NoError(t, err)
	require.Equal(t, wantRoundsData, rounds)
	require.Len(t, rounds, 68+192*len(proxies))
}

func TestEncodePricesRejects(t *testing.T) {
	eth := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")

	_, err := EncodePrices(nil, true)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = EncodePrices([]types.Address{}, true)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = EncodePrices([]types.Address{*eth, {}}, true)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "proxies[1]")

	_, err = EncodeLatestRoundDataBatch(nil, true)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = EncodeLatestRoundDataBatch([]types.Address{{}, *eth}, true)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "proxies[0]")
}

func TestEncodePricesKeepsInput(t *testing.T) {
	eth := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")
	proxies := []types.Address{*eth}
	_, err := EncodePrices(proxies, true)
	require.NoError(t, err)
	require.True(t, proxies[0].Equal(eth))
}

func TestDecodePrices(t *testing.T) {
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	b := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	c := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	d := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	e := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")
	f := types.MustNewAddressFromHex("0x6666666666666666666666666666666666666666")
	g := types.MustNewAddressFromHex("0x7777777777777777777777777777777777777777")
	proxies := []types.Address{*a, *b, *c, *d, *e, *f, *g, *a}

	rid, _ := new(big.Int).SetString("110680464442257320247", 10)
	ethRound, err := latestRoundDataFn.EncodeReturn(rid, big.NewInt(300012345678), big.NewInt(1767225500), big.NewInt(1767225570), rid)
	require.NoError(t, err)
	negRound, err := latestRoundDataFn.EncodeReturn(big.NewInt(2), big.NewInt(-5), big.NewInt(1), big.NewInt(2), big.NewInt(2))
	require.NoError(t, err)
	zeroUpdated, err := latestRoundDataFn.EncodeReturn(big.NewInt(3), big.NewInt(100), big.NewInt(0), big.NewInt(0), big.NewInt(3))
	require.NoError(t, err)
	dec8, err := abi.Pack(abi.NewTypes(abi.Uint8), uint8(8))
	require.NoError(t, err)
	dec0, err := abi.Pack(abi.NewTypes(abi.Uint8), uint8(0))
	require.NoError(t, err)
	reasonArgs, err := abi.Pack(abi.NewTypes(abi.String), "No data present")
	require.NoError(t, err)
	noData := append([]byte{0x08, 0xc3, 0x79, 0xa0}, reasonArgs...)
	otherArgs, err := abi.Pack(abi.NewTypes(abi.String), "boom")
	require.NoError(t, err)
	other := append([]byte{0x08, 0xc3, 0x79, 0xa0}, otherArgs...)

	data, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), []any{
		[]any{true, ethRound}, []any{true, dec8},
		[]any{true, negRound}, []any{true, dec0},
		[]any{false, noData}, []any{false, []byte{}},
		[]any{true, zeroUpdated}, []any{true, dec8},
		[]any{false, other}, []any{true, dec8},
		[]any{true, ethRound}, []any{false, []byte{}},
		[]any{true, append(append([]byte{}, ethRound...), 0x00)}, []any{true, dec8},
		[]any{true, ethRound}, []any{true, append(append([]byte{}, dec8...), make([]byte, 32)...)},
	})
	require.NoError(t, err)

	rows, err := DecodePrices(proxies, data)
	require.NoError(t, err)
	require.Len(t, rows, len(proxies))
	for i, row := range rows {
		require.True(t, row.Proxy.Equal(&proxies[i]))
		require.True(t, (row.Price == nil) != (row.Err == nil), "row %d", i)
	}

	s, err := rows[0].Price.DecimalString()
	require.NoError(t, err)
	require.Equal(t, "3000.12345678", s)
	require.Equal(t, "110680464442257320247", rows[0].Price.Round.RoundID.String())
	require.Equal(t, "1767225570", rows[0].Price.Round.UpdatedAt.String())
	require.Equal(t, uint8(8), rows[0].Price.Decimals)

	s, err = rows[1].Price.DecimalString()
	require.NoError(t, err)
	require.Equal(t, "-5", s)
	require.Equal(t, uint8(0), rows[1].Price.Decimals)

	require.ErrorIs(t, rows[2].Err, ErrNoDataPresent)
	require.ErrorContains(t, rows[2].Err, "latestRoundData")
	require.ErrorIs(t, rows[3].Err, ErrNoDataPresent)
	require.ErrorIs(t, rows[4].Err, ErrReverted)
	require.NotErrorIs(t, rows[4].Err, ErrNoDataPresent)
	require.ErrorIs(t, rows[5].Err, ErrReverted)
	require.ErrorContains(t, rows[5].Err, "decimals")
	require.ErrorIs(t, rows[6].Err, rpc.ErrInvalidResponse)
	require.ErrorContains(t, rows[6].Err, "161 bytes")
	require.ErrorIs(t, rows[7].Err, rpc.ErrInvalidResponse)
	require.ErrorContains(t, rows[7].Err, "proxies[7]")
}

func TestDecodePricesRejectsWholeBatch(t *testing.T) {
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	dec8, err := abi.Pack(abi.NewTypes(abi.Uint8), uint8(8))
	require.NoError(t, err)

	odd, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), []any{[]any{true, dec8}})
	require.NoError(t, err)
	_, err = DecodePrices([]types.Address{*a}, odd)
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
	_, err = DecodeLatestRoundDataBatch([]types.Address{*a, *a}, odd)
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)

	_, err = DecodePrices([]types.Address{*a}, []byte{0x01, 0x02})
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
	_, err = DecodeLatestRoundDataBatch([]types.Address{*a}, nil)
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
}

func TestDecodeLatestRoundDataBatch(t *testing.T) {
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	b := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	c := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	proxies := []types.Address{*a, *b, *c}

	round, err := latestRoundDataFn.EncodeReturn(big.NewInt(9), big.NewInt(99980000), big.NewInt(5), big.NewInt(6), big.NewInt(9))
	require.NoError(t, err)
	zeroUpdated, err := latestRoundDataFn.EncodeReturn(big.NewInt(1), big.NewInt(1), big.NewInt(0), big.NewInt(0), big.NewInt(1))
	require.NoError(t, err)
	data, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), []any{
		[]any{true, round},
		[]any{true, zeroUpdated},
		[]any{false, []byte{0xde, 0xad}},
	})
	require.NoError(t, err)

	rows, err := DecodeLatestRoundDataBatch(proxies, data)
	require.NoError(t, err)
	require.Len(t, rows, 3)
	require.True(t, rows[0].Proxy.Equal(a))
	require.NoError(t, rows[0].Err)
	require.Equal(t, "99980000", rows[0].Round.Answer.String())
	require.Nil(t, rows[1].Round)
	require.ErrorIs(t, rows[1].Err, ErrNoDataPresent)
	require.Nil(t, rows[2].Round)
	require.ErrorIs(t, rows[2].Err, ErrReverted)
	require.ErrorContains(t, rows[2].Err, "0xdead")

	p, err := NewPrice(rows[0].Round, 8)
	require.NoError(t, err)
	s, err := p.DecimalString()
	require.NoError(t, err)
	require.Equal(t, "0.9998", s)
}

func TestDecodePricesCopiesProxies(t *testing.T) {
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	round, err := latestRoundDataFn.EncodeReturn(big.NewInt(1), big.NewInt(1), big.NewInt(1), big.NewInt(1), big.NewInt(1))
	require.NoError(t, err)
	dec8, err := abi.Pack(abi.NewTypes(abi.Uint8), uint8(8))
	require.NoError(t, err)
	data, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), []any{[]any{true, round}, []any{true, dec8}})
	require.NoError(t, err)

	proxies := []types.Address{*a}
	rows, err := DecodePrices(proxies, data)
	require.NoError(t, err)
	proxies[0] = types.Address{}
	require.True(t, rows[0].Proxy.Equal(a))
}

func TestDecodePricesRejectsOutOfRangeWords(t *testing.T) {
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	round, err := latestRoundDataFn.EncodeReturn(big.NewInt(1), big.NewInt(1), big.NewInt(1), big.NewInt(1), big.NewInt(1))
	require.NoError(t, err)
	wideRound := append([]byte{}, round...)
	wideRound[0] = 0x01
	dec8, err := abi.Pack(abi.NewTypes(abi.Uint8), uint8(8))
	require.NoError(t, err)
	wideDecimals := make([]byte, 32)
	wideDecimals[30] = 0x01

	data, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), []any{
		[]any{true, wideRound}, []any{true, dec8},
		[]any{true, round}, []any{true, wideDecimals},
	})
	require.NoError(t, err)
	rows, err := DecodePrices([]types.Address{*a, *a}, data)
	require.NoError(t, err)
	require.ErrorIs(t, rows[0].Err, rpc.ErrInvalidResponse)
	require.ErrorContains(t, rows[0].Err, "uint80")
	require.ErrorIs(t, rows[1].Err, rpc.ErrInvalidResponse)
	require.ErrorContains(t, rows[1].Err, "uint8")
}

func TestEncodeFeedMetadataLayout(t *testing.T) {
	eth := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")
	usdc := types.MustNewAddressFromHex("0x8fFfFfd4AfB6115b954Bd326cbe7B4BA576818f6")

	got, err := EncodeFeedMetadata([]types.Address{*eth, *usdc}, true)
	require.NoError(t, err)
	want := multicall3.NewCalls3()
	want.Add(eth, true, EncodeDecimals()).Add(eth, true, EncodeDescription()).Add(eth, true, EncodeVersion())
	want.Add(usdc, true, EncodeDecimals()).Add(usdc, true, EncodeDescription()).Add(usdc, true, EncodeVersion())
	wantData, err := multicall3.EncodeAggregate3(want)
	require.NoError(t, err)
	require.Equal(t, wantData, got)

	_, err = EncodeFeedMetadata(nil, true)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = EncodeFeedMetadata([]types.Address{*eth, {}}, true)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "proxies[1]")
}

func TestDecodeFeedMetadata(t *testing.T) {
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	b := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	c := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	d := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	proxies := []types.Address{*a, *b, *c, *d}

	dec8, err := decimalsFn.EncodeReturn(uint8(8))
	require.NoError(t, err)
	dec0, err := decimalsFn.EncodeReturn(uint8(0))
	require.NoError(t, err)
	desc, err := descriptionFn.EncodeReturn("ETH / USD")
	require.NoError(t, err)
	v6, err := versionFn.EncodeReturn(big.NewInt(6))
	require.NoError(t, err)
	wideVersion := append(append([]byte{}, v6...), make([]byte, 32)...)

	data, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), []any{
		[]any{true, dec8}, []any{true, desc}, []any{true, v6},
		[]any{true, dec0}, []any{false, []byte{}}, []any{true, v6},
		[]any{false, []byte{0xde, 0xad}}, []any{true, []byte{0x01}}, []any{true, wideVersion},
		[]any{true, []byte{}}, []any{true, desc}, []any{false, []byte{}},
	})
	require.NoError(t, err)

	rows, err := DecodeFeedMetadata(proxies, data)
	require.NoError(t, err)
	require.Len(t, rows, 4)
	for i, row := range rows {
		require.True(t, row.Proxy.Equal(&proxies[i]))
	}

	require.NoError(t, rows[0].DecimalsErr)
	require.Equal(t, uint8(8), rows[0].Decimals)
	require.NoError(t, rows[0].DescriptionErr)
	require.Equal(t, "ETH / USD", rows[0].Description)
	require.NoError(t, rows[0].VersionErr)
	require.Equal(t, "6", rows[0].Version.String())

	require.NoError(t, rows[1].DecimalsErr)
	require.Equal(t, uint8(0), rows[1].Decimals)
	require.ErrorIs(t, rows[1].DescriptionErr, ErrReverted)
	require.Empty(t, rows[1].Description)
	require.NoError(t, rows[1].VersionErr)

	require.ErrorIs(t, rows[2].DecimalsErr, ErrReverted)
	require.ErrorContains(t, rows[2].DecimalsErr, "0xdead")
	require.ErrorIs(t, rows[2].DescriptionErr, rpc.ErrInvalidResponse)
	require.ErrorIs(t, rows[2].VersionErr, rpc.ErrInvalidResponse)
	require.ErrorContains(t, rows[2].VersionErr, "64 bytes")
	require.Nil(t, rows[2].Version)

	require.ErrorIs(t, rows[3].DecimalsErr, rpc.ErrInvalidResponse)
	require.NoError(t, rows[3].DescriptionErr)
	require.ErrorIs(t, rows[3].VersionErr, ErrReverted)
	require.ErrorContains(t, rows[3].VersionErr, "proxies[3]")

	_, err = DecodeFeedMetadata(proxies[:3], data)
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
	_, err = DecodeFeedMetadata(proxies, []byte{0x01})
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
}

func TestDecodeSequencerStatus(t *testing.T) {
	rid, ok := new(big.Int).SetString("18446744073709551619", 10)
	require.True(t, ok)
	up, err := latestRoundDataFn.EncodeReturn(rid, big.NewInt(0), big.NewInt(1713187535), big.NewInt(1713187535), rid)
	require.NoError(t, err)
	s, err := DecodeSequencerStatus(up)
	require.NoError(t, err)
	require.True(t, s.Up())
	require.Equal(t, "1713187535", s.Round.StartedAt.String())
	require.Equal(t, rid.String(), s.Round.RoundID.String())

	down, err := latestRoundDataFn.EncodeReturn(rid, big.NewInt(1), big.NewInt(1713190000), big.NewInt(1713190001), rid)
	require.NoError(t, err)
	s, err = DecodeSequencerStatus(down)
	require.NoError(t, err)
	require.False(t, s.Up())

	zero, err := latestRoundDataFn.EncodeReturn(big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(0))
	require.NoError(t, err)
	_, err = DecodeSequencerStatus(zero)
	require.ErrorIs(t, err, ErrSequencerNotInitialized)
	require.NotErrorIs(t, err, ErrNoDataPresent)

	two, err := latestRoundDataFn.EncodeReturn(rid, big.NewInt(2), big.NewInt(5), big.NewInt(5), rid)
	require.NoError(t, err)
	_, err = DecodeSequencerStatus(two)
	require.ErrorIs(t, err, ErrUnknownSequencerStatus)

	neg, err := latestRoundDataFn.EncodeReturn(rid, big.NewInt(-1), big.NewInt(5), big.NewInt(5), rid)
	require.NoError(t, err)
	_, err = DecodeSequencerStatus(neg)
	require.ErrorIs(t, err, ErrUnknownSequencerStatus)

	for _, data := range [][]byte{nil, up[:159], append(append([]byte{}, up...), 0x00)} {
		s, err := DecodeSequencerStatus(data)
		require.Nil(t, s)
		require.ErrorIs(t, err, rpc.ErrInvalidResponse)
		require.ErrorContains(t, err, "chainlinkfeeds: decodeSequencerStatus: ")
	}

	badRound := append([]byte{}, up...)
	badRound[0] = 0x01
	_, err = DecodeSequencerStatus(badRound)
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
}

func TestEncodeGetRoundDataBatch(t *testing.T) {
	eth := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")
	usdc := types.MustNewAddressFromHex("0x8fFfFfd4AfB6115b954Bd326cbe7B4BA576818f6")
	latest := new(big.Int).Or(new(big.Int).Lsh(big.NewInt(7), 64), big.NewInt(36348))
	queries := []RoundQuery{
		NewRoundQuery(eth, latest),
		NewRoundQuery(usdc, big.NewInt(1)),
		NewRoundQuery(eth, new(big.Int).Sub(latest, big.NewInt(1))),
	}

	got, err := EncodeGetRoundDataBatch(queries, true)
	require.NoError(t, err)
	want := multicall3.NewCalls3()
	for _, q := range queries {
		calldata, err := EncodeGetRoundData(q.RoundID)
		require.NoError(t, err)
		want.Add(&q.Proxy, true, calldata)
	}
	wantData, err := multicall3.EncodeAggregate3(want)
	require.NoError(t, err)
	require.Equal(t, wantData, got)
	require.Len(t, got, 68+224*len(queries))

	strict, err := EncodeGetRoundDataBatch(queries, false)
	require.NoError(t, err)
	require.NotEqual(t, got, strict)
}

func TestEncodeGetRoundDataBatchRejects(t *testing.T) {
	eth := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")

	_, err := EncodeGetRoundDataBatch(nil, true)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = EncodeGetRoundDataBatch([]RoundQuery{NewRoundQuery(eth, big.NewInt(1)), NewRoundQuery(nil, big.NewInt(1))}, true)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "queries[1]")
	_, err = EncodeGetRoundDataBatch([]RoundQuery{NewRoundQuery(eth, nil)}, true)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "roundId is nil")
	_, err = EncodeGetRoundDataBatch([]RoundQuery{NewRoundQuery(eth, big.NewInt(-1))}, true)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = EncodeGetRoundDataBatch([]RoundQuery{NewRoundQuery(eth, new(big.Int).Lsh(big.NewInt(1), 80))}, true)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "uint80")
}

func TestDecodeGetRoundDataBatch(t *testing.T) {
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	b := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	queries := []RoundQuery{
		NewRoundQuery(a, big.NewInt(9)),
		NewRoundQuery(a, big.NewInt(8)),
		NewRoundQuery(b, big.NewInt(9)),
		NewRoundQuery(b, big.NewInt(10)),
		NewRoundQuery(a, big.NewInt(11)),
		NewRoundQuery(b, big.NewInt(9)),
	}

	round9, err := getRoundDataFn.EncodeReturn(big.NewInt(9), big.NewInt(99980000), big.NewInt(5), big.NewInt(6), big.NewInt(9))
	require.NoError(t, err)
	zeroUpdated, err := getRoundDataFn.EncodeReturn(big.NewInt(10), big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(0))
	require.NoError(t, err)
	reasonArgs, err := abi.Pack(abi.NewTypes(abi.String), "No data present")
	require.NoError(t, err)
	noData := append([]byte{0x08, 0xc3, 0x79, 0xa0}, reasonArgs...)
	data, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), []any{
		[]any{true, round9},
		[]any{true, round9},
		[]any{true, append(append([]byte{}, round9...), 0x00)},
		[]any{true, zeroUpdated},
		[]any{false, noData},
		[]any{false, []byte{0xde, 0xad}},
	})
	require.NoError(t, err)

	rows, err := DecodeGetRoundDataBatch(queries, data)
	require.NoError(t, err)
	require.Len(t, rows, len(queries))
	for i, row := range rows {
		require.True(t, row.Proxy.Equal(&queries[i].Proxy))
		require.True(t, (row.Round == nil) != (row.Err == nil), "row %d", i)
	}
	require.Equal(t, "99980000", rows[0].Round.Answer.String())
	require.Equal(t, "9", rows[0].Round.RoundID.String())
	require.ErrorIs(t, rows[1].Err, ErrRoundMismatch)
	require.ErrorContains(t, rows[1].Err, "queries[1]")
	require.ErrorContains(t, rows[1].Err, "round 8")
	require.ErrorContains(t, rows[1].Err, "got round 9")
	require.ErrorIs(t, rows[2].Err, rpc.ErrInvalidResponse)
	require.ErrorContains(t, rows[2].Err, "161 bytes")
	require.ErrorIs(t, rows[3].Err, ErrNoDataPresent)
	require.NotErrorIs(t, rows[3].Err, ErrRoundMismatch)
	require.ErrorIs(t, rows[4].Err, ErrNoDataPresent)
	require.ErrorIs(t, rows[5].Err, ErrReverted)
	require.ErrorContains(t, rows[5].Err, "0xdead")
}

func TestDecodeGetRoundDataBatchRejectsWholeBatch(t *testing.T) {
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	round, err := getRoundDataFn.EncodeReturn(big.NewInt(1), big.NewInt(1), big.NewInt(1), big.NewInt(1), big.NewInt(1))
	require.NoError(t, err)
	one, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), []any{[]any{true, round}})
	require.NoError(t, err)
	queries := []RoundQuery{NewRoundQuery(a, big.NewInt(1)), NewRoundQuery(a, big.NewInt(1))}

	rows, err := DecodeGetRoundDataBatch(queries, one)
	require.Nil(t, rows)
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
	require.ErrorContains(t, err, "expected 2 results, got 1")

	rows, err = DecodeGetRoundDataBatch(queries[:1], []byte{0x01})
	require.Nil(t, rows)
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
}

func TestEncodeProxyReads(t *testing.T) {
	require.Equal(t, []byte{0x24, 0x5a, 0x7b, 0xfc}, EncodeAggregator())
	require.Equal(t, []byte{0x58, 0x30, 0x3b, 0x10}, EncodePhaseID())
	require.Equal(t, []byte{0xe8, 0xc4, 0xbe, 0x30}, EncodeProposedAggregator())

	data, err := EncodePhaseAggregators(7)
	require.NoError(t, err)
	require.Equal(t, "0xc15973040000000000000000000000000000000000000000000000000000000000000007", encoding.Hex.EncodePrefixed(data))
}

func TestDecodeProxyReads(t *testing.T) {
	agg := types.MustNewAddressFromHex("0x7d4E742018fb52E48b08BE73d041C18B21de6Fb5")
	word, err := abi.Pack(abi.NewTypes(abi.Address), agg)
	require.NoError(t, err)

	got, err := DecodeAggregator(word)
	require.NoError(t, err)
	require.Equal(t, agg, got)
	got, err = DecodePhaseAggregators(word)
	require.NoError(t, err)
	require.Equal(t, agg, got)
	got, err = DecodeProposedAggregator(make([]byte, 32))
	require.NoError(t, err)
	require.True(t, got.IsZero())

	phase, err := abi.Pack(abi.NewTypes(abi.Uint16), uint16(7))
	require.NoError(t, err)
	id, err := DecodePhaseID(phase)
	require.NoError(t, err)
	require.Equal(t, uint16(7), id)
}

func TestDecodeProxyReadsRejectGarbage(t *testing.T) {
	wide := make([]byte, 32)
	wide[29] = 0x01

	_, err := DecodeAggregator([]byte{0x01, 0x02})
	require.ErrorContains(t, err, "chainlinkfeeds: decodeAggregator: ")
	_, err = DecodePhaseAggregators([]byte{0x01, 0x02})
	require.ErrorContains(t, err, "chainlinkfeeds: decodePhaseAggregators: ")
	_, err = DecodeProposedAggregator([]byte{0x01, 0x02})
	require.ErrorContains(t, err, "chainlinkfeeds: decodeProposedAggregator: ")
	_, err = DecodePhaseID([]byte{0x01, 0x02})
	require.ErrorContains(t, err, "chainlinkfeeds: decodePhaseId: ")
	_, err = DecodePhaseID(wide)
	require.ErrorContains(t, err, "chainlinkfeeds: decodePhaseId: ")
}
