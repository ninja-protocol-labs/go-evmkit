package feeds

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestAggregatorReadsSendCallAndDecode(t *testing.T) {
	feed := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	opts := bind.NewCallOptions().WithFrom(from).WithBlock("0x1b4")
	roundID := new(big.Int).Or(new(big.Int).Lsh(big.NewInt(7), 64), big.NewInt(36348))
	round := NewRoundData(roundID, big.NewInt(165_327_740_000), big.NewInt(1_795_586_656), big.NewInt(1_795_586_675), roundID)

	decimalsResult, err := decimalsFn.EncodeReturn(uint8(8))
	require.NoError(t, err)
	descriptionResult, err := descriptionFn.EncodeReturn("ETH / USD")
	require.NoError(t, err)
	versionResult, err := versionFn.EncodeReturn(big.NewInt(6))
	require.NoError(t, err)
	roundResult, err := latestRoundDataFn.EncodeReturn(
		round.RoundID,
		round.Answer,
		round.StartedAt,
		round.UpdatedAt,
		round.AnsweredInRound,
	)
	require.NoError(t, err)
	getRoundDataCalldata, err := EncodeGetRoundData(roundID)
	require.NoError(t, err)

	var wantCalldata, result []byte
	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		params, ok := e.Params.([]any)
		require.True(t, ok)
		require.Len(t, params, 2)
		call, ok := params[0].(*rpc.CallArgs)
		require.True(t, ok)
		require.Equal(t, feed.String(), call.To)
		require.Equal(t, from.String(), call.From)
		require.Equal(t, encoding.Hex.EncodePrefixed(wantCalldata), call.Data)
		require.Empty(t, call.Value)
		require.Equal(t, "0x1b4", params[1])
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
		return nil
	}).Times(5)
	a := NewAggregatorV3Reader(cli)

	wantCalldata, result = EncodeDecimals(), decimalsResult
	decimals, err := a.Decimals(t.Context(), opts, NewDecimalsRequest(feed))
	require.NoError(t, err)
	require.Equal(t, uint8(8), decimals)

	wantCalldata, result = EncodeDescription(), descriptionResult
	description, err := a.Description(t.Context(), opts, NewDescriptionRequest(feed))
	require.NoError(t, err)
	require.Equal(t, "ETH / USD", description)

	wantCalldata, result = EncodeVersion(), versionResult
	version, err := a.Version(t.Context(), opts, NewVersionRequest(feed))
	require.NoError(t, err)
	require.Zero(t, big.NewInt(6).Cmp(version))

	wantCalldata, result = EncodeLatestRoundData(), roundResult
	latest, err := a.LatestRoundData(t.Context(), opts, NewLatestRoundDataRequest(feed))
	require.NoError(t, err)
	require.Equal(t, round, latest)

	wantCalldata, result = getRoundDataCalldata, roundResult
	got, err := a.GetRoundData(t.Context(), opts, NewGetRoundDataRequest(feed, roundID))
	require.NoError(t, err)
	require.Equal(t, round, got)
}

func TestAggregatorRoundReadsRejectZeroUpdatedAt(t *testing.T) {
	feed := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")
	roundID := new(big.Int).Or(new(big.Int).Lsh(big.NewInt(7), 64), big.NewInt(36349))
	zero, err := latestRoundDataFn.EncodeReturn(
		new(big.Int).Lsh(big.NewInt(7), 64),
		big.NewInt(0),
		big.NewInt(0),
		big.NewInt(0),
		big.NewInt(0),
	)
	require.NoError(t, err)

	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(zero)
		return nil
	}).Times(2)
	a := NewAggregatorV3Reader(cli)

	round, err := a.GetRoundData(t.Context(), nil, NewGetRoundDataRequest(feed, roundID))
	require.Nil(t, round)
	require.ErrorIs(t, err, ErrNoDataPresent)
	require.EqualError(t, err, "chainlinkfeeds: getRoundData: no data present: round "+roundID.String()+" has zero updatedAt")

	latest, err := a.LatestRoundData(t.Context(), nil, NewLatestRoundDataRequest(feed))
	require.Nil(t, latest)
	require.ErrorIs(t, err, ErrNoDataPresent)
	require.EqualError(t, err, "chainlinkfeeds: latestRoundData: no data present: latest round has zero updatedAt")
}

func TestAggregatorGetRoundDataRejectsAnotherRound(t *testing.T) {
	feed := types.MustNewAddressFromHex("0x694AA1769357215DE4FAC081bf1f309aDC325306")
	other, err := getRoundDataFn.EncodeReturn(big.NewInt(10), big.NewInt(2000), big.NewInt(100), big.NewInt(101), big.NewInt(10))
	require.NoError(t, err)
	otherEmpty, err := getRoundDataFn.EncodeReturn(big.NewInt(10), big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(0))
	require.NoError(t, err)
	carried, err := getRoundDataFn.EncodeReturn(big.NewInt(9), big.NewInt(2000), big.NewInt(100), big.NewInt(101), big.NewInt(11))
	require.NoError(t, err)

	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(other)
		return nil
	}).Once()
	round, err := NewAggregatorV3Reader(cli).GetRoundData(t.Context(), nil, NewGetRoundDataRequest(feed, big.NewInt(9)))
	require.Nil(t, round)
	require.ErrorIs(t, err, ErrRoundMismatch)
	require.EqualError(t, err, "chainlinkfeeds: getRoundData: round mismatch: round 9 returned round 10")

	cli = mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(otherEmpty)
		return nil
	}).Once()
	round, err = NewAggregatorV3Reader(cli).GetRoundData(t.Context(), nil, NewGetRoundDataRequest(feed, big.NewInt(9)))
	require.Nil(t, round)
	require.ErrorIs(t, err, ErrNoDataPresent)
	require.NotErrorIs(t, err, ErrRoundMismatch)

	cli = mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(carried)
		return nil
	}).Once()
	round, err = NewAggregatorV3Reader(cli).GetRoundData(t.Context(), nil, NewGetRoundDataRequest(feed, big.NewInt(9)))
	require.NoError(t, err)
	require.Equal(t, "9", round.RoundID.String())
	require.Equal(t, "11", round.AnsweredInRound.String())
}

func TestAggregatorReadsMapRevertToSentinel(t *testing.T) {
	feed := types.MustNewAddressFromHex("0x694AA1769357215DE4FAC081bf1f309aDC325306")
	packed, err := abi.Pack(abi.NewTypes(abi.String), reasonNoDataPresent)
	require.NoError(t, err)
	noDataRevert := append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...)

	cli := mocks.NewClient(t)
	noDataErr := &rpc.ResponseError{
		Code:    3,
		Message: "execution reverted: No data present",
		Data:    jsontext.Value(`"` + encoding.Hex.EncodePrefixed(noDataRevert) + `"`),
	}
	cli.EXPECT().Call(mock.Anything, mock.Anything).Return(noDataErr).Once()
	req := NewGetRoundDataRequest(feed, new(big.Int).Lsh(big.NewInt(1), 70))
	round, err := NewAggregatorV3Reader(cli).GetRoundData(t.Context(), nil, req)
	require.Nil(t, round)
	require.ErrorIs(t, err, ErrNoDataPresent)
	require.ErrorContains(t, err, "chainlinkfeeds: getRoundData: no data present: ")
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)

	cli = mocks.NewClient(t)
	emptyErr := &rpc.ResponseError{
		Code:    3,
		Message: "execution reverted",
		Data:    jsontext.Value(`"0x"`),
	}
	cli.EXPECT().Call(mock.Anything, mock.Anything).Return(emptyErr).Once()
	round, err = NewAggregatorV3Reader(cli).GetRoundData(t.Context(), nil, NewGetRoundDataRequest(feed, big.NewInt(1)))
	require.Nil(t, round)
	require.ErrorIs(t, err, ErrReverted)
	require.NotErrorIs(t, err, ErrNoDataPresent)
	require.ErrorContains(t, err, "chainlinkfeeds: getRoundData: reverted: ")

	cli = mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted"}).Once()
	description, err := NewAggregatorV3Reader(cli).Description(t.Context(), nil, NewDescriptionRequest(feed))
	require.Empty(t, description)
	require.ErrorIs(t, err, ErrReverted)
	require.ErrorContains(t, err, "chainlinkfeeds: description: reverted: ")

	cli = mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).Return(errors.New("dial tcp: connection refused")).Once()
	decimals, err := NewAggregatorV3Reader(cli).Decimals(t.Context(), nil, NewDecimalsRequest(feed))
	require.Zero(t, decimals)
	require.EqualError(t, err, "chainlinkfeeds: decimals: dial tcp: connection refused")
	require.NotErrorIs(t, err, ErrReverted)
}

func TestAggregatorReadsRejectMalformedResult(t *testing.T) {
	feed := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")

	for _, result := range []string{"0x", "0xzz", "0x01", "0x00", "not hex"} {
		t.Run(result, func(t *testing.T) {
			cli := mocks.NewClient(t)
			cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(5)
			a := NewAggregatorV3Reader(cli)

			decimals, err := a.Decimals(t.Context(), nil, NewDecimalsRequest(feed))
			require.Zero(t, decimals)
			require.ErrorContains(t, err, "chainlinkfeeds: decimals: ")

			description, err := a.Description(t.Context(), nil, NewDescriptionRequest(feed))
			require.Empty(t, description)
			require.ErrorContains(t, err, "chainlinkfeeds: description: ")

			version, err := a.Version(t.Context(), nil, NewVersionRequest(feed))
			require.Nil(t, version)
			require.ErrorContains(t, err, "chainlinkfeeds: version: ")

			round, err := a.GetRoundData(t.Context(), nil, NewGetRoundDataRequest(feed, big.NewInt(1)))
			require.Nil(t, round)
			require.ErrorContains(t, err, "chainlinkfeeds: getRoundData: ")

			latest, err := a.LatestRoundData(t.Context(), nil, NewLatestRoundDataRequest(feed))
			require.Nil(t, latest)
			require.ErrorContains(t, err, "chainlinkfeeds: latestRoundData: ")
		})
	}
}

func TestAggregatorMethodsRejectInvalidRequestWithoutRPC(t *testing.T) {
	feed := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")
	a := NewAggregatorV3Reader(mocks.NewClient(t))
	ctx := t.Context()

	_, err := a.Decimals(ctx, nil, &DecimalsRequest{})
	require.EqualError(t, err, "chainlinkfeeds: decimals: invalid request: contract is nil")
	_, err = a.Description(ctx, nil, &DescriptionRequest{})
	require.EqualError(t, err, "chainlinkfeeds: description: invalid request: contract is nil")
	_, err = a.Version(ctx, nil, &VersionRequest{})
	require.EqualError(t, err, "chainlinkfeeds: version: invalid request: contract is nil")
	_, err = a.GetRoundData(ctx, nil, NewGetRoundDataRequest(feed, nil))
	require.EqualError(t, err, "chainlinkfeeds: getRoundData: invalid request: roundId is nil")
	_, err = a.GetRoundData(ctx, nil, NewGetRoundDataRequest(feed, new(big.Int).Lsh(big.NewInt(1), 80)))
	require.EqualError(t, err, "chainlinkfeeds: getRoundData: invalid request: roundId exceeds uint80")
	_, err = a.LatestRoundData(ctx, nil, &LatestRoundDataRequest{})
	require.EqualError(t, err, "chainlinkfeeds: latestRoundData: invalid request: contract is nil")
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}

func TestAggregatorCallsPropagateContext(t *testing.T) {
	type marker struct{}
	ctx := context.WithValue(t.Context(), marker{}, "aggregator")
	feed := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")
	word, err := decimalsFn.EncodeReturn(uint8(8))
	require.NoError(t, err)

	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(got context.Context, e rpc.Element) error {
		require.Equal(t, "aggregator", got.Value(marker{}))
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
		return nil
	}).Once()

	_, err = NewAggregatorV3Reader(cli).Decimals(ctx, nil, NewDecimalsRequest(feed))
	require.NoError(t, err)
}

func TestBatchReaderPricesSendsOneCall(t *testing.T) {
	multicall := types.MustNewAddressFromHex("0xcA11bde05977b3631167028862bE2a173976CA11")
	eth := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")
	usdc := types.MustNewAddressFromHex("0x8fFfFfd4AfB6115b954Bd326cbe7B4BA576818f6")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	opts := bind.NewCallOptions().WithFrom(from).WithBlock("0x1b4")
	proxies := []types.Address{*eth, *usdc}

	ethRound, err := latestRoundDataFn.EncodeReturn(big.NewInt(5), big.NewInt(300012345678), big.NewInt(1), big.NewInt(2), big.NewInt(5))
	require.NoError(t, err)
	usdcRound, err := latestRoundDataFn.EncodeReturn(big.NewInt(6), big.NewInt(99980000), big.NewInt(3), big.NewInt(4), big.NewInt(6))
	require.NoError(t, err)
	dec8, err := decimalsFn.EncodeReturn(uint8(8))
	require.NoError(t, err)
	result, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), []any{
		[]any{true, ethRound}, []any{true, dec8},
		[]any{true, usdcRound}, []any{true, dec8},
	})
	require.NoError(t, err)
	calldata, err := EncodePrices(proxies, true)
	require.NoError(t, err)

	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, multicall.String(), call.To)
		require.Equal(t, from.String(), call.From)
		require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
		require.Equal(t, "0x1b4", params[1])
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
		return nil
	}).Once()

	req := NewPricesRequest(multicall, proxies, true)
	proxies[0] = types.Address{}
	rows, err := NewAggregator(cli).Prices(t.Context(), opts, req)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	require.True(t, rows[0].Proxy.Equal(eth))
	require.True(t, rows[1].Proxy.Equal(usdc))
	s, err := rows[0].Price.DecimalString()
	require.NoError(t, err)
	require.Equal(t, "3000.12345678", s)
	s, err = rows[1].Price.DecimalString()
	require.NoError(t, err)
	require.Equal(t, "0.9998", s)
}

func TestBatchReaderLatestRoundDataBatchSendsOneCall(t *testing.T) {
	multicall := types.MustNewAddressFromHex("0xcA11bde05977b3631167028862bE2a173976CA11")
	eth := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")
	proxies := []types.Address{*eth, *eth}

	round, err := latestRoundDataFn.EncodeReturn(big.NewInt(5), big.NewInt(300012345678), big.NewInt(1), big.NewInt(2), big.NewInt(5))
	require.NoError(t, err)
	result, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), []any{
		[]any{true, round}, []any{false, []byte{}},
	})
	require.NoError(t, err)
	calldata, err := EncodeLatestRoundDataBatch(proxies, true)
	require.NoError(t, err)

	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, multicall.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
		return nil
	}).Once()

	rows, err := NewAggregatorV3BatchReader(cli).LatestRoundDataBatch(t.Context(), nil, NewLatestRoundDataBatchRequest(multicall, proxies, true))
	require.NoError(t, err)
	require.Len(t, rows, 2)
	require.Equal(t, "300012345678", rows[0].Round.Answer.String())
	require.ErrorIs(t, rows[1].Err, ErrReverted)
}

func TestBatchReaderKeepsRowOrderWhenRowsFail(t *testing.T) {
	multicall := types.MustNewAddressFromHex("0xcA11bde05977b3631167028862bE2a173976CA11")
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	b := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	c := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	d := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	proxies := []types.Address{*a, *b, *c, *d}

	roundA, err := latestRoundDataFn.EncodeReturn(big.NewInt(1), big.NewInt(300000000000), big.NewInt(1), big.NewInt(2), big.NewInt(1))
	require.NoError(t, err)
	roundD, err := latestRoundDataFn.EncodeReturn(big.NewInt(4), big.NewInt(100000000), big.NewInt(3), big.NewInt(4), big.NewInt(4))
	require.NoError(t, err)
	dec8, err := decimalsFn.EncodeReturn(uint8(8))
	require.NoError(t, err)
	prices, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), []any{
		[]any{true, roundA}, []any{true, dec8},
		[]any{false, []byte{}}, []any{true, dec8},
		[]any{true, roundA}, []any{false, []byte{}},
		[]any{true, roundD}, []any{true, dec8},
	})
	require.NoError(t, err)
	rounds, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), []any{
		[]any{false, []byte{}},
		[]any{true, roundA},
		[]any{true, []byte{0x01}},
		[]any{true, roundD},
	})
	require.NoError(t, err)

	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(prices)
		return nil
	}).Once()
	cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(rounds)
		return nil
	}).Once()
	r := NewAggregatorV3BatchReader(cli)

	rows, err := r.Prices(t.Context(), nil, NewPricesRequest(multicall, proxies, true))
	require.NoError(t, err)
	require.Len(t, rows, 4)
	require.True(t, rows[0].Proxy.Equal(a))
	require.NoError(t, rows[0].Err)
	require.Equal(t, "300000000000", rows[0].Price.Round.Answer.String())
	require.True(t, rows[1].Proxy.Equal(b))
	require.Nil(t, rows[1].Price)
	require.ErrorIs(t, rows[1].Err, ErrReverted)
	require.ErrorContains(t, rows[1].Err, "latestRoundData")
	require.True(t, rows[2].Proxy.Equal(c))
	require.Nil(t, rows[2].Price)
	require.ErrorIs(t, rows[2].Err, ErrReverted)
	require.ErrorContains(t, rows[2].Err, "decimals")
	require.True(t, rows[3].Proxy.Equal(d))
	require.NoError(t, rows[3].Err)
	require.Equal(t, "100000000", rows[3].Price.Round.Answer.String())
	require.Equal(t, "4", rows[3].Price.Round.RoundID.String())

	roundRows, err := r.LatestRoundDataBatch(t.Context(), nil, NewLatestRoundDataBatchRequest(multicall, proxies, true))
	require.NoError(t, err)
	require.Len(t, roundRows, 4)
	require.True(t, roundRows[0].Proxy.Equal(a))
	require.Nil(t, roundRows[0].Round)
	require.ErrorIs(t, roundRows[0].Err, ErrReverted)
	require.True(t, roundRows[1].Proxy.Equal(b))
	require.NoError(t, roundRows[1].Err)
	require.Equal(t, "1", roundRows[1].Round.RoundID.String())
	require.True(t, roundRows[2].Proxy.Equal(c))
	require.Nil(t, roundRows[2].Round)
	require.ErrorIs(t, roundRows[2].Err, rpc.ErrInvalidResponse)
	require.True(t, roundRows[3].Proxy.Equal(d))
	require.NoError(t, roundRows[3].Err)
	require.Equal(t, "4", roundRows[3].Round.RoundID.String())
}

func TestBatchReaderMapsOuterFailures(t *testing.T) {
	multicall := types.MustNewAddressFromHex("0xcA11bde05977b3631167028862bE2a173976CA11")
	eth := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")
	packed, err := abi.Pack(abi.NewTypes(abi.String), "Multicall3: call failed")
	require.NoError(t, err)
	callFailed := append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...)

	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{
		Code:    3,
		Message: "execution reverted: Multicall3: call failed",
		Data:    jsontext.Value(`"` + encoding.Hex.EncodePrefixed(callFailed) + `"`),
	}).Once()
	rows, err := NewAggregatorV3BatchReader(cli).Prices(t.Context(), nil, NewPricesRequest(multicall, []types.Address{*eth}, false))
	require.Nil(t, rows)
	require.ErrorIs(t, err, ErrReverted)
	require.ErrorContains(t, err, "chainlinkfeeds: prices: reverted: ")

	cli = mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted"}).Once()
	rounds, err := NewAggregatorV3BatchReader(cli).LatestRoundDataBatch(t.Context(), nil, NewLatestRoundDataBatchRequest(multicall, []types.Address{*eth}, false))
	require.Nil(t, rounds)
	require.ErrorIs(t, err, ErrReverted)
	require.ErrorContains(t, err, "chainlinkfeeds: latestRoundDataBatch: reverted: ")

	cli = mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x"
		return nil
	}).Once()
	rows, err = NewAggregatorV3BatchReader(cli).Prices(t.Context(), nil, NewPricesRequest(multicall, []types.Address{*eth}, true))
	require.Nil(t, rows)
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
}

func TestBatchReaderRejectsInvalidRequestWithoutRPC(t *testing.T) {
	multicall := types.MustNewAddressFromHex("0xcA11bde05977b3631167028862bE2a173976CA11")
	eth := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")
	r := NewAggregatorV3BatchReader(mocks.NewClient(t))

	for _, req := range []*PricesRequest{
		nil,
		NewPricesRequest(nil, []types.Address{*eth}, true),
		NewPricesRequest(&types.Address{}, []types.Address{*eth}, true),
		NewPricesRequest(multicall, nil, true),
		NewPricesRequest(multicall, []types.Address{*eth, {}}, true),
	} {
		rows, err := r.Prices(t.Context(), nil, req)
		require.Nil(t, rows)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "chainlinkfeeds: prices: ")
	}

	for _, req := range []*LatestRoundDataBatchRequest{
		nil,
		NewLatestRoundDataBatchRequest(nil, []types.Address{*eth}, true),
		NewLatestRoundDataBatchRequest(&types.Address{}, []types.Address{*eth}, true),
		NewLatestRoundDataBatchRequest(multicall, []types.Address{}, true),
		NewLatestRoundDataBatchRequest(multicall, []types.Address{{}}, true),
	} {
		rows, err := r.LatestRoundDataBatch(t.Context(), nil, req)
		require.Nil(t, rows)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "chainlinkfeeds: latestRoundDataBatch: ")
	}
}

func TestNewPricesRequestCopiesProxies(t *testing.T) {
	multicall := types.MustNewAddressFromHex("0xcA11bde05977b3631167028862bE2a173976CA11")
	eth := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")
	proxies := []types.Address{*eth}

	req := NewPricesRequest(multicall, proxies, true)
	rounds := NewLatestRoundDataBatchRequest(multicall, proxies, false)
	proxies[0] = types.Address{}
	require.True(t, req.Proxies[0].Equal(eth))
	require.True(t, rounds.Proxies[0].Equal(eth))
	require.True(t, req.AllowFailure)
	require.False(t, rounds.AllowFailure)
	require.Nil(t, NewPricesRequest(multicall, nil, true).Proxies)
}

func TestBatchReaderLatestRoundDataBatchRejectsMalformedResult(t *testing.T) {
	multicall := types.MustNewAddressFromHex("0xcA11bde05977b3631167028862bE2a173976CA11")
	eth := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")
	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x01"
		return nil
	}).Once()
	rows, err := NewAggregatorV3BatchReader(cli).LatestRoundDataBatch(t.Context(), nil, NewLatestRoundDataBatchRequest(multicall, []types.Address{*eth}, true))
	require.Nil(t, rows)
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
	require.ErrorContains(t, err, "chainlinkfeeds: latestRoundDataBatch: ")
}

func TestBatchReaderFeedMetadataSendsOneCall(t *testing.T) {
	multicall := types.MustNewAddressFromHex("0xcA11bde05977b3631167028862bE2a173976CA11")
	eth := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")
	opts := bind.NewCallOptions().WithBlock("0x1b4")

	dec8, err := decimalsFn.EncodeReturn(uint8(8))
	require.NoError(t, err)
	desc, err := descriptionFn.EncodeReturn("ETH / USD")
	require.NoError(t, err)
	v6, err := versionFn.EncodeReturn(big.NewInt(6))
	require.NoError(t, err)
	result, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), []any{
		[]any{true, dec8}, []any{true, desc}, []any{true, v6},
	})
	require.NoError(t, err)
	calldata, err := EncodeFeedMetadata([]types.Address{*eth}, true)
	require.NoError(t, err)

	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, multicall.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
		require.Equal(t, "0x1b4", params[1])
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
		return nil
	}).Once()

	proxies := []types.Address{*eth}
	req := NewFeedMetadataRequest(multicall, proxies, true)
	proxies[0] = types.Address{}
	rows, err := NewAggregator(cli).FeedMetadata(t.Context(), opts, req)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.True(t, rows[0].Proxy.Equal(eth))
	require.Equal(t, uint8(8), rows[0].Decimals)
	require.Equal(t, "ETH / USD", rows[0].Description)
	require.Equal(t, "6", rows[0].Version.String())
}

func TestBatchReaderFeedMetadataFailures(t *testing.T) {
	multicall := types.MustNewAddressFromHex("0xcA11bde05977b3631167028862bE2a173976CA11")
	eth := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")
	r := NewAggregatorV3BatchReader(mocks.NewClient(t))

	for _, req := range []*FeedMetadataRequest{
		nil,
		NewFeedMetadataRequest(nil, []types.Address{*eth}, true),
		NewFeedMetadataRequest(&types.Address{}, []types.Address{*eth}, true),
		NewFeedMetadataRequest(multicall, nil, true),
		NewFeedMetadataRequest(multicall, []types.Address{{}}, true),
	} {
		rows, err := r.FeedMetadata(t.Context(), nil, req)
		require.Nil(t, rows)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "chainlinkfeeds: feedMetadata: ")
	}

	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted"}).Once()
	rows, err := NewAggregatorV3BatchReader(cli).FeedMetadata(t.Context(), nil, NewFeedMetadataRequest(multicall, []types.Address{*eth}, false))
	require.Nil(t, rows)
	require.ErrorIs(t, err, ErrReverted)

	cli = mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x01"
		return nil
	}).Once()
	rows, err = NewAggregatorV3BatchReader(cli).FeedMetadata(t.Context(), nil, NewFeedMetadataRequest(multicall, []types.Address{*eth}, true))
	require.Nil(t, rows)
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
}

func TestSequencerStatusSendsCallAndDecodes(t *testing.T) {
	seq := types.MustNewAddressFromHex("0xFdB631F5EE196F0ed6FAa767959853A9F217697D")
	opts := bind.NewCallOptions().WithBlock("0x1b4")
	up, err := latestRoundDataFn.EncodeReturn(big.NewInt(3), big.NewInt(0), big.NewInt(1713187535), big.NewInt(1713187535), big.NewInt(3))
	require.NoError(t, err)

	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, seq.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(EncodeLatestRoundData()), call.Data)
		require.Equal(t, "0x1b4", params[1])
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(up)
		return nil
	}).Once()

	s, err := NewAggregator(cli).SequencerStatus(t.Context(), opts, NewSequencerStatusRequest(seq))
	require.NoError(t, err)
	require.True(t, s.Up())
	require.True(t, s.Ready(1713191136, 3600))
	require.False(t, s.Ready(1713191135, 3600))
}

func TestSequencerStatusFailures(t *testing.T) {
	seq := types.MustNewAddressFromHex("0xFdB631F5EE196F0ed6FAa767959853A9F217697D")

	for _, req := range []*SequencerStatusRequest{nil, NewSequencerStatusRequest(nil)} {
		s, err := NewSequencerUptimeReader(mocks.NewClient(t)).SequencerStatus(t.Context(), nil, req)
		require.Nil(t, s)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "chainlinkfeeds: sequencerStatus: ")
	}

	zero, err := latestRoundDataFn.EncodeReturn(big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(0))
	require.NoError(t, err)
	two, err := latestRoundDataFn.EncodeReturn(big.NewInt(1), big.NewInt(2), big.NewInt(5), big.NewInt(5), big.NewInt(1))
	require.NoError(t, err)
	for _, tc := range []struct {
		result string
		err    error
	}{
		{encoding.Hex.EncodePrefixed(zero), ErrSequencerNotInitialized},
		{encoding.Hex.EncodePrefixed(two), ErrUnknownSequencerStatus},
		{"0x", rpc.ErrInvalidResponse},
	} {
		cli := mocks.NewClient(t)
		cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			*e.Result.(*string) = tc.result
			return nil
		}).Once()
		s, err := NewSequencerUptimeReader(cli).SequencerStatus(t.Context(), nil, NewSequencerStatusRequest(seq))
		require.Nil(t, s)
		require.ErrorIs(t, err, tc.err)
		require.ErrorContains(t, err, "chainlinkfeeds: sequencerStatus: ")
	}

	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted"}).Once()
	s, err := NewSequencerUptimeReader(cli).SequencerStatus(t.Context(), nil, NewSequencerStatusRequest(seq))
	require.Nil(t, s)
	require.ErrorIs(t, err, ErrReverted)

	cli = mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).Return(errors.New("dial tcp: refused")).Once()
	s, err = NewSequencerUptimeReader(cli).SequencerStatus(t.Context(), nil, NewSequencerStatusRequest(seq))
	require.Nil(t, s)
	require.ErrorContains(t, err, "dial tcp: refused")
}

func TestBatchReaderGetRoundDataBatchSendsOneCall(t *testing.T) {
	multicall := types.MustNewAddressFromHex("0xcA11bde05977b3631167028862bE2a173976CA11")
	eth := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")
	opts := bind.NewCallOptions().WithBlock("0x1b4")
	queries := []RoundQuery{NewRoundQuery(eth, big.NewInt(5)), NewRoundQuery(eth, big.NewInt(4))}

	round, err := getRoundDataFn.EncodeReturn(big.NewInt(5), big.NewInt(300012345678), big.NewInt(1), big.NewInt(2), big.NewInt(5))
	require.NoError(t, err)
	result, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), []any{
		[]any{true, round}, []any{true, round},
	})
	require.NoError(t, err)
	calldata, err := EncodeGetRoundDataBatch(queries, true)
	require.NoError(t, err)

	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, multicall.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
		require.Equal(t, "0x1b4", params[1])
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
		return nil
	}).Once()

	rows, err := NewAggregatorV3BatchReader(cli).GetRoundDataBatch(t.Context(), opts, NewGetRoundDataBatchRequest(multicall, queries, true))
	require.NoError(t, err)
	require.Len(t, rows, 2)
	require.Equal(t, "300012345678", rows[0].Round.Answer.String())
	require.Nil(t, rows[1].Round)
	require.ErrorIs(t, rows[1].Err, ErrRoundMismatch)
}

func TestBatchReaderGetRoundDataBatchRejects(t *testing.T) {
	multicall := types.MustNewAddressFromHex("0xcA11bde05977b3631167028862bE2a173976CA11")
	eth := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")
	r := NewAggregatorV3BatchReader(mocks.NewClient(t))

	for _, req := range []*GetRoundDataBatchRequest{
		nil,
		NewGetRoundDataBatchRequest(nil, []RoundQuery{NewRoundQuery(eth, big.NewInt(1))}, true),
		NewGetRoundDataBatchRequest(&types.Address{}, []RoundQuery{NewRoundQuery(eth, big.NewInt(1))}, true),
		NewGetRoundDataBatchRequest(multicall, nil, true),
		NewGetRoundDataBatchRequest(multicall, []RoundQuery{NewRoundQuery(eth, big.NewInt(1)), NewRoundQuery(nil, big.NewInt(1))}, true),
		NewGetRoundDataBatchRequest(multicall, []RoundQuery{NewRoundQuery(eth, nil)}, true),
	} {
		rows, err := r.GetRoundDataBatch(t.Context(), nil, req)
		require.Nil(t, rows)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "chainlinkfeeds: getRoundDataBatch: ")
	}

	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted"}).Once()
	rows, err := NewAggregatorV3BatchReader(cli).GetRoundDataBatch(t.Context(), nil, NewGetRoundDataBatchRequest(multicall, []RoundQuery{NewRoundQuery(eth, big.NewInt(1))}, false))
	require.Nil(t, rows)
	require.ErrorIs(t, err, ErrReverted)

	cli = mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x01"
		return nil
	}).Once()
	rows, err = NewAggregatorV3BatchReader(cli).GetRoundDataBatch(t.Context(), nil, NewGetRoundDataBatchRequest(multicall, []RoundQuery{NewRoundQuery(eth, big.NewInt(1))}, true))
	require.Nil(t, rows)
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
}

func TestNewGetRoundDataBatchRequestCopiesQueries(t *testing.T) {
	multicall := types.MustNewAddressFromHex("0xcA11bde05977b3631167028862bE2a173976CA11")
	eth := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")
	roundID := big.NewInt(7)
	q := NewRoundQuery(eth, roundID)
	roundID.SetInt64(8)
	require.Equal(t, "7", q.RoundID.String())
	require.True(t, q.Proxy.Equal(eth))

	queries := []RoundQuery{q}
	req := NewGetRoundDataBatchRequest(multicall, queries, true)
	queries[0].RoundID.SetInt64(9)
	queries[0].Proxy = types.Address{}
	require.Equal(t, "7", req.Queries[0].RoundID.String())
	require.True(t, req.Queries[0].Proxy.Equal(eth))
	require.True(t, req.AllowFailure)
	require.Nil(t, NewGetRoundDataBatchRequest(multicall, nil, true).Queries)
	require.Empty(t, NewGetRoundDataBatchRequest(multicall, []RoundQuery{}, true).Queries)

	c := req.Queries[0].Copy()
	c.RoundID.SetInt64(10)
	require.Equal(t, "7", req.Queries[0].RoundID.String())
	require.Nil(t, RoundQuery{}.Copy().RoundID)
	require.ErrorIs(t, RoundQuery{}.Validate(), bind.ErrInvalidRequest)
	require.NoError(t, req.Queries[0].Validate())
}

func TestProxyReadsSendCallAndDecode(t *testing.T) {
	feed := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")
	agg := types.MustNewAddressFromHex("0x7d4E742018fb52E48b08BE73d041C18B21de6Fb5")
	opts := bind.NewCallOptions().WithBlock("0x1b4")

	aggResult, err := aggregatorFn.EncodeReturn(agg)
	require.NoError(t, err)
	phaseResult, err := phaseIDFn.EncodeReturn(uint16(7))
	require.NoError(t, err)
	phaseAggregatorsCalldata, err := EncodePhaseAggregators(7)
	require.NoError(t, err)

	var wantCalldata, result []byte
	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		params, ok := e.Params.([]any)
		require.True(t, ok)
		require.Len(t, params, 2)
		call, ok := params[0].(*rpc.CallArgs)
		require.True(t, ok)
		require.Equal(t, feed.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(wantCalldata), call.Data)
		require.Equal(t, "0x1b4", params[1])
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
		return nil
	}).Times(4)
	a := NewAggregator(cli)

	wantCalldata, result = EncodeAggregator(), aggResult
	got, err := a.Aggregator(t.Context(), opts, NewAggregatorRequest(feed))
	require.NoError(t, err)
	require.Equal(t, agg, got)

	wantCalldata, result = EncodePhaseID(), phaseResult
	phase, err := a.PhaseID(t.Context(), opts, NewPhaseIDRequest(feed))
	require.NoError(t, err)
	require.Equal(t, uint16(7), phase)

	wantCalldata, result = phaseAggregatorsCalldata, aggResult
	got, err = a.PhaseAggregators(t.Context(), opts, NewPhaseAggregatorsRequest(feed, 7))
	require.NoError(t, err)
	require.Equal(t, agg, got)

	wantCalldata, result = EncodeProposedAggregator(), make([]byte, 32)
	got, err = a.ProposedAggregator(t.Context(), opts, NewProposedAggregatorRequest(feed))
	require.NoError(t, err)
	require.True(t, got.IsZero())
}

func TestProxyReadsFailures(t *testing.T) {
	feed := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")

	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x"`)}).Times(4)
	a := NewAggregatorProxyReader(cli)

	got, err := a.Aggregator(t.Context(), nil, NewAggregatorRequest(feed))
	require.Nil(t, got)
	require.ErrorIs(t, err, ErrReverted)
	require.ErrorContains(t, err, "chainlinkfeeds: aggregator: reverted: ")
	phase, err := a.PhaseID(t.Context(), nil, NewPhaseIDRequest(feed))
	require.Zero(t, phase)
	require.ErrorIs(t, err, ErrReverted)
	require.ErrorContains(t, err, "chainlinkfeeds: phaseId: reverted: ")
	got, err = a.PhaseAggregators(t.Context(), nil, NewPhaseAggregatorsRequest(feed, 1))
	require.Nil(t, got)
	require.ErrorIs(t, err, ErrReverted)
	require.ErrorContains(t, err, "chainlinkfeeds: phaseAggregators: reverted: ")
	got, err = a.ProposedAggregator(t.Context(), nil, NewProposedAggregatorRequest(feed))
	require.Nil(t, got)
	require.ErrorIs(t, err, ErrReverted)
	require.ErrorContains(t, err, "chainlinkfeeds: proposedAggregator: reverted: ")

	cli = mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).Return(errors.New("dial tcp: connection refused")).Once()
	phase, err = NewAggregatorProxyReader(cli).PhaseID(t.Context(), nil, NewPhaseIDRequest(feed))
	require.Zero(t, phase)
	require.EqualError(t, err, "chainlinkfeeds: phaseId: dial tcp: connection refused")

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		cli = mocks.NewClient(t)
		cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			*e.Result.(*string) = result
			return nil
		}).Times(4)
		a = NewAggregatorProxyReader(cli)

		got, err = a.Aggregator(t.Context(), nil, NewAggregatorRequest(feed))
		require.Nil(t, got)
		require.ErrorContains(t, err, "chainlinkfeeds: aggregator: ")
		phase, err = a.PhaseID(t.Context(), nil, NewPhaseIDRequest(feed))
		require.Zero(t, phase)
		require.ErrorContains(t, err, "chainlinkfeeds: phaseId: ")
		got, err = a.PhaseAggregators(t.Context(), nil, NewPhaseAggregatorsRequest(feed, 1))
		require.Nil(t, got)
		require.ErrorContains(t, err, "chainlinkfeeds: phaseAggregators: ")
		got, err = a.ProposedAggregator(t.Context(), nil, NewProposedAggregatorRequest(feed))
		require.Nil(t, got)
		require.ErrorContains(t, err, "chainlinkfeeds: proposedAggregator: ")
	}

	a = NewAggregatorProxyReader(mocks.NewClient(t))
	_, err = a.Aggregator(t.Context(), nil, &AggregatorRequest{})
	require.EqualError(t, err, "chainlinkfeeds: aggregator: invalid request: contract is nil")
	_, err = a.PhaseID(t.Context(), nil, nil)
	require.EqualError(t, err, "chainlinkfeeds: phaseId: invalid request: request is nil")
	_, err = a.PhaseAggregators(t.Context(), nil, &PhaseAggregatorsRequest{PhaseID: 1})
	require.EqualError(t, err, "chainlinkfeeds: phaseAggregators: invalid request: contract is nil")
	_, err = a.ProposedAggregator(t.Context(), nil, &ProposedAggregatorRequest{})
	require.EqualError(t, err, "chainlinkfeeds: proposedAggregator: invalid request: contract is nil")
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}

func TestBatchReadsKeepRowsWhenRequestChangesMidCall(t *testing.T) {
	multicall := types.MustNewAddressFromHex("0xcA11bde05977b3631167028862bE2a173976CA11")
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	b := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	high, err := latestRoundDataFn.EncodeReturn(big.NewInt(1), big.NewInt(300000000000), big.NewInt(1), big.NewInt(2), big.NewInt(1))
	require.NoError(t, err)
	low, err := latestRoundDataFn.EncodeReturn(big.NewInt(1), big.NewInt(100000000), big.NewInt(1), big.NewInt(2), big.NewInt(1))
	require.NoError(t, err)
	dec8, err := abi.Pack(abi.NewTypes(abi.Uint8), uint8(8))
	require.NoError(t, err)
	prices, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), []any{
		[]any{true, high}, []any{true, dec8},
		[]any{true, low}, []any{true, dec8},
	})
	require.NoError(t, err)

	req := NewPricesRequest(multicall, []types.Address{*a, *b}, false)
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		req.Proxies[0], req.Proxies[1] = req.Proxies[1], req.Proxies[0]
		req.Proxies = req.Proxies[:1]
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(prices)
		return nil
	}).Once()
	rows, err := NewAggregatorV3BatchReader(c).Prices(t.Context(), nil, req)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	require.True(t, rows[0].Proxy.Equal(a))
	require.Equal(t, "300000000000", rows[0].Price.Round.Answer.String())
	require.True(t, rows[1].Proxy.Equal(b))
	require.Equal(t, "100000000", rows[1].Price.Round.Answer.String())

	round7, err := getRoundDataFn.EncodeReturn(big.NewInt(7), big.NewInt(5), big.NewInt(1), big.NewInt(2), big.NewInt(7))
	require.NoError(t, err)
	rounds, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), []any{[]any{true, round7}})
	require.NoError(t, err)
	query := NewGetRoundDataBatchRequest(multicall, []RoundQuery{NewRoundQuery(a, big.NewInt(7))}, false)
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		query.Queries[0].RoundID.SetInt64(8)
		query.Queries[0].Proxy = *b
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(rounds)
		return nil
	}).Once()
	roundRows, err := NewAggregatorV3BatchReader(c).GetRoundDataBatch(t.Context(), nil, query)
	require.NoError(t, err)
	require.Len(t, roundRows, 1)
	require.NoError(t, roundRows[0].Err)
	require.True(t, roundRows[0].Proxy.Equal(a))
	require.Equal(t, "7", roundRows[0].Round.RoundID.String())
}
