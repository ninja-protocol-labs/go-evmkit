package feeds

import (
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/multicall3"
)

type AggregatorSuite struct {
	suite.Suite

	RPCURL       string
	ChainID      uint64
	ETHUSDHex    string
	BTCUSDHex    string
	USDCUSDHex   string
	LINKUSDHex   string
	LINKETHHex   string
	MulticallHex string
	SequencerHex string

	client     rpc.Client
	aggregator *Aggregator
	ethUSD     *types.Address
	btcUSD     *types.Address
	usdcUSD    *types.Address
	linkUSD    *types.Address
	linkETH    *types.Address
	multicall  *types.Address
	feeds      []types.Address
	sequencer  *types.Address
}

func TestAggregatorSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Chainlink.Feeds.ETHUSD == "" {
		t.Skip("testenv: no Chainlink ETH/USD feed configured for this network")
	}

	suite.Run(t, &AggregatorSuite{
		RPCURL:       c.RPCURL,
		ChainID:      uint64(c.Constant.ChainID),
		ETHUSDHex:    c.Addresses.Protocol.Chainlink.Feeds.ETHUSD,
		BTCUSDHex:    c.Addresses.Protocol.Chainlink.Feeds.BTCUSD,
		USDCUSDHex:   c.Addresses.Protocol.Chainlink.Feeds.USDCUSD,
		LINKUSDHex:   c.Addresses.Protocol.Chainlink.Feeds.LINKUSD,
		LINKETHHex:   c.Addresses.Protocol.Chainlink.Feeds.LINKETH,
		MulticallHex: c.Addresses.Standard.Multicall,
		SequencerHex: c.Addresses.Protocol.Chainlink.Feeds.SequencerUptime,
	})
}

func (s *AggregatorSuite) SetupSuite() {
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.aggregator = NewAggregator(s.client)

	var err error
	s.ethUSD, err = types.NewAddressFromHex(s.ETHUSDHex)
	s.Require().NoError(err)
	if s.BTCUSDHex != "" {
		s.btcUSD, err = types.NewAddressFromHex(s.BTCUSDHex)
		s.Require().NoError(err)
	}
	if s.USDCUSDHex != "" {
		s.usdcUSD, err = types.NewAddressFromHex(s.USDCUSDHex)
		s.Require().NoError(err)
	}
	if s.LINKUSDHex != "" {
		s.linkUSD, err = types.NewAddressFromHex(s.LINKUSDHex)
		s.Require().NoError(err)
	}
	if s.LINKETHHex != "" {
		s.linkETH, err = types.NewAddressFromHex(s.LINKETHHex)
		s.Require().NoError(err)
	}
	if s.MulticallHex != "" {
		s.multicall, err = types.NewAddressFromHex(s.MulticallHex)
		s.Require().NoError(err)
	}
	if s.SequencerHex != "" {
		s.sequencer, err = types.NewAddressFromHex(s.SequencerHex)
		s.Require().NoError(err)
	}
	for _, feed := range []*types.Address{s.ethUSD, s.btcUSD, s.usdcUSD, s.linkUSD, s.linkETH} {
		if feed != nil {
			s.feeds = append(s.feeds, *feed)
		}
	}
}

func (s *AggregatorSuite) Test01ETHUSD() {
	description, err := s.aggregator.Description(s.T().Context(), nil, NewDescriptionRequest(s.ethUSD))
	s.Require().NoError(err)
	s.Require().Equal("ETH / USD", description)
	decimals, err := s.aggregator.Decimals(s.T().Context(), nil, NewDecimalsRequest(s.ethUSD))
	s.Require().NoError(err)
	version, err := s.aggregator.Version(s.T().Context(), nil, NewVersionRequest(s.ethUSD))
	s.Require().NoError(err)
	s.Require().Positive(version.Sign())
	round, err := s.aggregator.LatestRoundData(s.T().Context(), nil, NewLatestRoundDataRequest(s.ethUSD))
	s.Require().NoError(err)
	s.Require().Positive(round.Answer.Sign())
	s.Require().Positive(round.UpdatedAt.Sign())
	s.Require().LessOrEqual(round.StartedAt.Cmp(round.UpdatedAt), 0)
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	price := new(big.Float).Quo(new(big.Float).SetInt(round.Answer), new(big.Float).SetInt(scale))

	s.T().Logf("AggregatorV3 %s Test01ETHUSD Result", s.ethUSD)
	s.T().Logf("\tDescription: %s", description)
	s.T().Logf("\tDecimals: %d", decimals)
	s.T().Logf("\tVersion: %s", version)
	phase := new(big.Int).Rsh(round.RoundID, 64)
	aggregatorRound := new(big.Int).And(round.RoundID, new(big.Int).SetUint64(^uint64(0)))
	s.T().Logf("\tRoundID: %s (phase=%s aggregatorRound=%s)", round.RoundID, phase, aggregatorRound)
	s.T().Logf("\tAnswer: %s (%s)", round.Answer, price.Text('f', int(decimals)))
	s.T().Logf("\tStartedAt: %s", time.Unix(round.StartedAt.Int64(), 0).UTC())
	s.T().Logf("\tUpdatedAt: %s", time.Unix(round.UpdatedAt.Int64(), 0).UTC())
}

func (s *AggregatorSuite) Test02BTCUSD() {
	if s.btcUSD == nil {
		s.T().Skip("testenv: no Chainlink BTC/USD feed configured for this network")
	}

	description, err := s.aggregator.Description(s.T().Context(), nil, NewDescriptionRequest(s.btcUSD))
	s.Require().NoError(err)
	s.Require().Equal("BTC / USD", description)
	decimals, err := s.aggregator.Decimals(s.T().Context(), nil, NewDecimalsRequest(s.btcUSD))
	s.Require().NoError(err)
	round, err := s.aggregator.LatestRoundData(s.T().Context(), nil, NewLatestRoundDataRequest(s.btcUSD))
	s.Require().NoError(err)
	s.Require().Positive(round.Answer.Sign())
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	price := new(big.Float).Quo(new(big.Float).SetInt(round.Answer), new(big.Float).SetInt(scale))

	s.T().Logf("AggregatorV3 %s Test02BTCUSD Result", s.btcUSD)
	s.T().Logf("\tDescription: %s", description)
	s.T().Logf("\tDecimals: %d", decimals)
	s.T().Logf("\tRoundID: %s", round.RoundID)
	s.T().Logf("\tAnswer: %s (%s)", round.Answer, price.Text('f', int(decimals)))
	s.T().Logf("\tUpdatedAt: %s", time.Unix(round.UpdatedAt.Int64(), 0).UTC())
}

func (s *AggregatorSuite) Test03USDCUSDIsNearOne() {
	if s.usdcUSD == nil {
		s.T().Skip("testenv: no Chainlink USDC/USD feed configured for this network")
	}

	description, err := s.aggregator.Description(s.T().Context(), nil, NewDescriptionRequest(s.usdcUSD))
	s.Require().NoError(err)
	s.Require().Equal("USDC / USD", description)
	decimals, err := s.aggregator.Decimals(s.T().Context(), nil, NewDecimalsRequest(s.usdcUSD))
	s.Require().NoError(err)
	round, err := s.aggregator.LatestRoundData(s.T().Context(), nil, NewLatestRoundDataRequest(s.usdcUSD))
	s.Require().NoError(err)
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	lower := new(big.Int).Div(new(big.Int).Mul(scale, big.NewInt(9)), big.NewInt(10))
	upper := new(big.Int).Div(new(big.Int).Mul(scale, big.NewInt(11)), big.NewInt(10))
	s.Require().Positive(round.Answer.Cmp(lower))
	s.Require().Negative(round.Answer.Cmp(upper))
	price := new(big.Float).Quo(new(big.Float).SetInt(round.Answer), new(big.Float).SetInt(scale))

	s.T().Logf("AggregatorV3 %s Test03USDCUSDIsNearOne Result", s.usdcUSD)
	s.T().Logf("\tDescription: %s", description)
	s.T().Logf("\tDecimals: %d", decimals)
	s.T().Logf("\tAnswer: %s (%s)", round.Answer, price.Text('f', int(decimals)))
	s.T().Logf("\tBounds: (%s, %s)", lower, upper)
	s.T().Logf("\tUpdatedAt: %s", time.Unix(round.UpdatedAt.Int64(), 0).UTC())
}

func (s *AggregatorSuite) Test04LINKUSD() {
	if s.linkUSD == nil {
		s.T().Skip("testenv: no Chainlink LINK/USD feed configured for this network")
	}

	description, err := s.aggregator.Description(s.T().Context(), nil, NewDescriptionRequest(s.linkUSD))
	s.Require().NoError(err)
	s.Require().Equal("LINK / USD", description)
	decimals, err := s.aggregator.Decimals(s.T().Context(), nil, NewDecimalsRequest(s.linkUSD))
	s.Require().NoError(err)
	round, err := s.aggregator.LatestRoundData(s.T().Context(), nil, NewLatestRoundDataRequest(s.linkUSD))
	s.Require().NoError(err)
	s.Require().Positive(round.Answer.Sign())
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	price := new(big.Float).Quo(new(big.Float).SetInt(round.Answer), new(big.Float).SetInt(scale))

	s.T().Logf("AggregatorV3 %s Test04LINKUSD Result", s.linkUSD)
	s.T().Logf("\tDescription: %s", description)
	s.T().Logf("\tDecimals: %d", decimals)
	s.T().Logf("\tAnswer: %s (%s)", round.Answer, price.Text('f', int(decimals)))
	s.T().Logf("\tUpdatedAt: %s", time.Unix(round.UpdatedAt.Int64(), 0).UTC())
}

func (s *AggregatorSuite) Test05LINKETHMatchesUSDCrossRate() {
	if s.linkETH == nil || s.linkUSD == nil {
		s.T().Skip("testenv: no Chainlink LINK/ETH and LINK/USD feeds configured for this network")
	}

	description, err := s.aggregator.Description(s.T().Context(), nil, NewDescriptionRequest(s.linkETH))
	s.Require().NoError(err)
	s.Require().Equal("LINK / ETH", description)
	linkETHDecimals, err := s.aggregator.Decimals(s.T().Context(), nil, NewDecimalsRequest(s.linkETH))
	s.Require().NoError(err)
	linkUSDDecimals, err := s.aggregator.Decimals(s.T().Context(), nil, NewDecimalsRequest(s.linkUSD))
	s.Require().NoError(err)
	ethUSDDecimals, err := s.aggregator.Decimals(s.T().Context(), nil, NewDecimalsRequest(s.ethUSD))
	s.Require().NoError(err)
	linkETH, err := s.aggregator.LatestRoundData(s.T().Context(), nil, NewLatestRoundDataRequest(s.linkETH))
	s.Require().NoError(err)
	linkUSD, err := s.aggregator.LatestRoundData(s.T().Context(), nil, NewLatestRoundDataRequest(s.linkUSD))
	s.Require().NoError(err)
	ethUSD, err := s.aggregator.LatestRoundData(s.T().Context(), nil, NewLatestRoundDataRequest(s.ethUSD))
	s.Require().NoError(err)

	linkETHScale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(linkETHDecimals)), nil)
	linkUSDScale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(linkUSDDecimals)), nil)
	ethUSDScale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(ethUSDDecimals)), nil)
	direct := new(big.Float).Quo(new(big.Float).SetInt(linkETH.Answer), new(big.Float).SetInt(linkETHScale))
	linkPrice := new(big.Float).Quo(new(big.Float).SetInt(linkUSD.Answer), new(big.Float).SetInt(linkUSDScale))
	ethPrice := new(big.Float).Quo(new(big.Float).SetInt(ethUSD.Answer), new(big.Float).SetInt(ethUSDScale))
	cross := new(big.Float).Quo(linkPrice, ethPrice)
	ratio, _ := new(big.Float).Quo(direct, cross).Float64()
	s.Require().InDelta(1.0, ratio, 0.05)

	s.T().Logf("AggregatorV3 %s Test05LINKETHMatchesUSDCrossRate Result", s.linkETH)
	s.T().Logf(
		"\tLINK/ETH: answer=%s decimals=%d (%s)",
		linkETH.Answer,
		linkETHDecimals,
		direct.Text('f', int(linkETHDecimals)),
	)
	s.T().Logf(
		"\tLINK/USD ÷ ETH/USD: %s ÷ %s = %s",
		linkPrice.Text('f', int(linkUSDDecimals)),
		ethPrice.Text('f', int(ethUSDDecimals)),
		cross.Text('f', 18),
	)
	s.T().Logf("\tDirect/Cross: %.6f", ratio)
}

func (s *AggregatorSuite) Test06GetRoundDataMatchesLatest() {
	latest, err := s.aggregator.LatestRoundData(s.T().Context(), nil, NewLatestRoundDataRequest(s.ethUSD))
	s.Require().NoError(err)
	round, err := s.aggregator.GetRoundData(s.T().Context(), nil, NewGetRoundDataRequest(s.ethUSD, latest.RoundID))
	s.Require().NoError(err)
	s.Require().Zero(latest.RoundID.Cmp(round.RoundID))
	s.Require().Zero(latest.Answer.Cmp(round.Answer))
	s.Require().Zero(latest.StartedAt.Cmp(round.StartedAt))
	s.Require().Zero(latest.UpdatedAt.Cmp(round.UpdatedAt))

	s.T().Logf("AggregatorV3 %s Test06GetRoundDataMatchesLatest Result", s.ethUSD)
	s.T().Logf("\tLatestRoundData: roundId=%s answer=%s updatedAt=%s", latest.RoundID, latest.Answer, latest.UpdatedAt)
	s.T().Logf("\tGetRoundData: roundId=%s answer=%s updatedAt=%s", round.RoundID, round.Answer, round.UpdatedAt)
}

func (s *AggregatorSuite) Test07GetRoundDataPreviousRound() {
	latest, err := s.aggregator.LatestRoundData(s.T().Context(), nil, NewLatestRoundDataRequest(s.ethUSD))
	s.Require().NoError(err)
	s.Require().Positive(new(big.Int).And(latest.RoundID, new(big.Int).SetUint64(^uint64(0))).Cmp(big.NewInt(1)))
	previousID := new(big.Int).Sub(latest.RoundID, big.NewInt(1))
	previous, err := s.aggregator.GetRoundData(s.T().Context(), nil, NewGetRoundDataRequest(s.ethUSD, previousID))
	s.Require().NoError(err)
	s.Require().Zero(previousID.Cmp(previous.RoundID))
	s.Require().Positive(previous.Answer.Sign())
	s.Require().LessOrEqual(previous.UpdatedAt.Cmp(latest.UpdatedAt), 0)

	s.T().Logf("AggregatorV3 %s Test07GetRoundDataPreviousRound Result", s.ethUSD)
	latestAt := time.Unix(latest.UpdatedAt.Int64(), 0).UTC()
	previousAt := time.Unix(previous.UpdatedAt.Int64(), 0).UTC()
	s.T().Logf("\tLatest: roundId=%s answer=%s updatedAt=%s", latest.RoundID, latest.Answer, latestAt)
	s.T().Logf("\tPrevious: roundId=%s answer=%s updatedAt=%s", previous.RoundID, previous.Answer, previousAt)
	s.T().Logf("\tGap: %s", time.Duration(new(big.Int).Sub(latest.UpdatedAt, previous.UpdatedAt).Int64())*time.Second)
}

func (s *AggregatorSuite) Test08GetRoundDataFutureRoundHasNoData() {
	latest, err := s.aggregator.LatestRoundData(s.T().Context(), nil, NewLatestRoundDataRequest(s.ethUSD))
	s.Require().NoError(err)
	futureID := new(big.Int).Add(latest.RoundID, big.NewInt(1_000_000))
	round, err := s.aggregator.GetRoundData(s.T().Context(), nil, NewGetRoundDataRequest(s.ethUSD, futureID))
	s.Require().Nil(round)
	s.Require().ErrorIs(err, ErrNoDataPresent)

	s.T().Logf("AggregatorV3 %s Test08GetRoundDataFutureRoundHasNoData Result", s.ethUSD)
	s.T().Logf("\tLatest RoundID: %s", latest.RoundID)
	s.T().Logf("\tFuture RoundID: %s", futureID)
	s.T().Logf("\tError: %v", err)
}

func (s *AggregatorSuite) Test09GetRoundDataBeyondUint32RoundHasNoData() {
	latest, err := s.aggregator.LatestRoundData(s.T().Context(), nil, NewLatestRoundDataRequest(s.ethUSD))
	s.Require().NoError(err)
	phase := new(big.Int).Rsh(latest.RoundID, 64)
	beyondID := new(big.Int).Or(new(big.Int).Lsh(phase, 64), new(big.Int).Lsh(big.NewInt(1), 33))
	round, err := s.aggregator.GetRoundData(s.T().Context(), nil, NewGetRoundDataRequest(s.ethUSD, beyondID))
	s.Require().Nil(round)
	s.Require().ErrorIs(err, ErrNoDataPresent)

	s.T().Logf("AggregatorV3 %s Test09GetRoundDataBeyondUint32RoundHasNoData Result", s.ethUSD)
	s.T().Logf("\tRoundID: %s (phase=%s aggregatorRound=2^33)", beyondID, phase)
	s.T().Logf("\tError: %v", err)
}

func (s *AggregatorSuite) Test10GetRoundDataUnknownPhaseReverts() {
	unknownID := new(big.Int).Or(new(big.Int).Lsh(big.NewInt(0xffff), 64), big.NewInt(1))
	round, err := s.aggregator.GetRoundData(s.T().Context(), nil, NewGetRoundDataRequest(s.ethUSD, unknownID))
	s.Require().Nil(round)
	s.Require().ErrorIs(err, ErrReverted)

	s.T().Logf("AggregatorV3 %s Test10GetRoundDataUnknownPhaseReverts Result", s.ethUSD)
	s.T().Logf("\tRoundID: %s (phase=0xffff aggregatorRound=1)", unknownID)
	s.T().Logf("\tError: %v", err)
}

func (s *AggregatorSuite) Test11LatestRoundDataAtPinnedBlock() {
	opts, err := bind.PinBlock(s.T().Context(), s.client, nil)
	s.Require().NoError(err)
	blockHex := opts.Block
	first, err := s.aggregator.LatestRoundData(s.T().Context(), opts, NewLatestRoundDataRequest(s.ethUSD))
	s.Require().NoError(err)
	second, err := s.aggregator.LatestRoundData(s.T().Context(), opts, NewLatestRoundDataRequest(s.ethUSD))
	s.Require().NoError(err)
	s.Require().Zero(first.RoundID.Cmp(second.RoundID))
	s.Require().Zero(first.Answer.Cmp(second.Answer))
	s.Require().Zero(first.UpdatedAt.Cmp(second.UpdatedAt))

	s.T().Logf("AggregatorV3 %s Test11LatestRoundDataAtPinnedBlock Result", s.ethUSD)
	s.T().Logf("\tBlock: %s", blockHex)
	s.T().Logf("\tRoundID: %s", first.RoundID)
	s.T().Logf("\tAnswer: %s", first.Answer)
}

func (s *AggregatorSuite) Test12PricesMatchSingleReadsAtPinnedBlock() {
	if s.multicall == nil {
		s.T().Skip("testenv: no Multicall3 configured for this network")
	}
	opts, err := bind.PinBlock(s.T().Context(), s.client, nil)
	s.Require().NoError(err)
	blockHex := opts.Block

	rows, err := s.aggregator.Prices(s.T().Context(), opts, NewPricesRequest(s.multicall, s.feeds, false))
	s.Require().NoError(err)
	s.Require().Len(rows, len(s.feeds))

	s.T().Logf("AggregatorV3 Test12PricesMatchSingleReadsAtPinnedBlock Result")
	s.T().Logf("\tBlock: %s", blockHex)
	for i, row := range rows {
		s.Require().NoError(row.Err)
		s.Require().True(row.Proxy.Equal(&s.feeds[i]))
		round, err := s.aggregator.LatestRoundData(s.T().Context(), opts, NewLatestRoundDataRequest(&s.feeds[i]))
		s.Require().NoError(err)
		decimals, err := s.aggregator.Decimals(s.T().Context(), opts, NewDecimalsRequest(&s.feeds[i]))
		s.Require().NoError(err)
		s.Require().Zero(round.RoundID.Cmp(row.Price.Round.RoundID))
		s.Require().Zero(round.Answer.Cmp(row.Price.Round.Answer))
		s.Require().Zero(round.StartedAt.Cmp(row.Price.Round.StartedAt))
		s.Require().Zero(round.UpdatedAt.Cmp(row.Price.Round.UpdatedAt))
		s.Require().Zero(round.AnsweredInRound.Cmp(row.Price.Round.AnsweredInRound))
		s.Require().Equal(decimals, row.Price.Decimals)
		s.Require().Positive(row.Price.Round.Answer.Sign())
		text, err := row.Price.DecimalString()
		s.Require().NoError(err)
		r, err := row.Price.Rat()
		s.Require().NoError(err)
		parsed, ok := new(big.Rat).SetString(text)
		s.Require().True(ok)
		s.Require().Zero(r.Cmp(parsed))
		s.T().Logf("\t%s: %s (decimals=%d updatedAt=%s)", row.Proxy, text, row.Price.Decimals, time.Unix(row.Price.Round.UpdatedAt.Int64(), 0).UTC())
	}
}

func (s *AggregatorSuite) Test13LatestRoundDataBatchMatchesPrices() {
	if s.multicall == nil {
		s.T().Skip("testenv: no Multicall3 configured for this network")
	}
	opts, err := bind.PinBlock(s.T().Context(), s.client, nil)
	s.Require().NoError(err)
	blockHex := opts.Block

	prices, err := s.aggregator.Prices(s.T().Context(), opts, NewPricesRequest(s.multicall, s.feeds, true))
	s.Require().NoError(err)
	rounds, err := s.aggregator.LatestRoundDataBatch(s.T().Context(), opts, NewLatestRoundDataBatchRequest(s.multicall, s.feeds, true))
	s.Require().NoError(err)
	s.Require().Len(rounds, len(prices))
	for i := range rounds {
		s.Require().NoError(rounds[i].Err)
		s.Require().NoError(prices[i].Err)
		s.Require().Equal(prices[i].Price.Round, rounds[i].Round)
		p, err := NewPrice(rounds[i].Round, prices[i].Price.Decimals)
		s.Require().NoError(err)
		s.Require().Equal(prices[i].Price, p)
	}

	s.T().Logf("AggregatorV3 Test13LatestRoundDataBatchMatchesPrices Result")
	s.T().Logf("\tBlock: %s", blockHex)
	s.T().Logf("\tFeeds: %d", len(rounds))
}

func (s *AggregatorSuite) Test14PricesIsolateFailingProxy() {
	if s.multicall == nil {
		s.T().Skip("testenv: no Multicall3 configured for this network")
	}
	proxies := []types.Address{*s.ethUSD, *s.multicall, *s.ethUSD}

	rows, err := s.aggregator.Prices(s.T().Context(), nil, NewPricesRequest(s.multicall, proxies, true))
	s.Require().NoError(err)
	s.Require().Len(rows, 3)
	s.Require().NoError(rows[0].Err)
	s.Require().Nil(rows[1].Price)
	s.Require().ErrorIs(rows[1].Err, ErrReverted)
	s.Require().NoError(rows[2].Err)
	s.Require().Equal(rows[0].Price, rows[2].Price)

	strict, err := s.aggregator.Prices(s.T().Context(), nil, NewPricesRequest(s.multicall, proxies, false))
	s.Require().Nil(strict)
	s.Require().ErrorIs(err, ErrReverted)

	s.T().Logf("AggregatorV3 Test14PricesIsolateFailingProxy Result")
	s.T().Logf("\tFailing row: %v", rows[1].Err)
	s.T().Logf("\tStrict batch: %v", err)
}

func (s *AggregatorSuite) Test15FeedMetadataMatchesSingleReads() {
	if s.multicall == nil {
		s.T().Skip("testenv: no Multicall3 configured for this network")
	}
	opts, err := bind.PinBlock(s.T().Context(), s.client, nil)
	s.Require().NoError(err)
	blockHex := opts.Block
	proxies := append(append([]types.Address{}, s.feeds...), *s.multicall)

	rows, err := s.aggregator.FeedMetadata(s.T().Context(), opts, NewFeedMetadataRequest(s.multicall, proxies, true))
	s.Require().NoError(err)
	s.Require().Len(rows, len(proxies))

	s.T().Logf("AggregatorV3 Test15FeedMetadataMatchesSingleReads Result")
	s.T().Logf("\tBlock: %s", blockHex)
	for i, row := range rows[:len(s.feeds)] {
		s.Require().NoError(row.DecimalsErr)
		s.Require().NoError(row.DescriptionErr)
		s.Require().NoError(row.VersionErr)
		decimals, err := s.aggregator.Decimals(s.T().Context(), opts, NewDecimalsRequest(&s.feeds[i]))
		s.Require().NoError(err)
		description, err := s.aggregator.Description(s.T().Context(), opts, NewDescriptionRequest(&s.feeds[i]))
		s.Require().NoError(err)
		version, err := s.aggregator.Version(s.T().Context(), opts, NewVersionRequest(&s.feeds[i]))
		s.Require().NoError(err)
		s.Require().Equal(decimals, row.Decimals)
		s.Require().Equal(description, row.Description)
		s.Require().Zero(version.Cmp(row.Version))
		s.T().Logf("\t%s: %q decimals=%d version=%s", row.Proxy, row.Description, row.Decimals, row.Version)
	}
	s.Require().Equal("ETH / USD", rows[0].Description)

	last := rows[len(rows)-1]
	s.Require().ErrorIs(last.DecimalsErr, ErrReverted)
	s.Require().ErrorIs(last.DescriptionErr, ErrReverted)
	s.Require().ErrorIs(last.VersionErr, ErrReverted)
	s.Require().Nil(last.Version)
	s.T().Logf("\tNon-feed row: %v", last.DecimalsErr)
}

func (s *AggregatorSuite) Test16SequencerStatusMatchesLatestRound() {
	if s.sequencer == nil {
		s.T().Skip("testenv: no sequencer uptime feed configured for this network")
	}
	opts, err := bind.PinBlock(s.T().Context(), s.client, nil)
	s.Require().NoError(err)
	blockHex := opts.Block

	status, err := s.aggregator.SequencerStatus(s.T().Context(), opts, NewSequencerStatusRequest(s.sequencer))
	s.Require().NoError(err)
	round, err := s.aggregator.LatestRoundData(s.T().Context(), opts, NewLatestRoundDataRequest(s.sequencer))
	s.Require().NoError(err)
	s.Require().Equal(round, status.Round)
	s.Require().True(status.Up())
	s.Require().Positive(status.Round.StartedAt.Sign())

	data, err := bind.Call(s.T().Context(), s.client, opts, s.multicall, multicall3.EncodeGetCurrentBlockTimestamp())
	s.Require().NoError(err)
	now, err := multicall3.DecodeGetCurrentBlockTimestamp(data)
	s.Require().NoError(err)
	s.Require().LessOrEqual(status.Round.StartedAt.Cmp(now), 0)
	s.Require().True(status.Ready(now.Uint64(), 0) || status.Round.StartedAt.Cmp(now) == 0)

	description, err := s.aggregator.Description(s.T().Context(), opts, NewDescriptionRequest(s.sequencer))
	s.Require().NoError(err)

	s.T().Logf("AggregatorV3 Test16SequencerStatusMatchesLatestRound Result")
	s.T().Logf("\tBlock: %s", blockHex)
	s.T().Logf("\tFeed: %s %q", s.sequencer, description)
	s.T().Logf("\tUp: %t, StartedAt: %s, BlockTimestamp: %s, UpFor: %ss", status.Up(), status.Round.StartedAt, now, new(big.Int).Sub(now, status.Round.StartedAt))
	s.T().Logf("\tReady(grace=3600): %t", status.Ready(now.Uint64(), 3600))
}

func (s *AggregatorSuite) Test17SequencerAndPricesInOneAggregate() {
	if s.sequencer == nil || s.multicall == nil {
		s.T().Skip("testenv: no sequencer uptime feed or Multicall3 configured for this network")
	}
	pricesData, err := EncodePrices(s.feeds, true)
	s.Require().NoError(err)
	calls := multicall3.NewNestedCalls(s.multicall, pricesData, multicall3.EncodeGetCurrentBlockTimestamp())
	calls.Add(s.sequencer, EncodeLatestRoundData())

	opts, err := bind.PinBlock(s.T().Context(), s.client, nil)
	s.Require().NoError(err)
	blockHex := opts.Block
	res, err := multicall3.New(s.client).CallAggregate(s.T().Context(), opts, multicall3.NewAggregateRequest(s.multicall, calls))
	s.Require().NoError(err)
	s.Require().Len(res.ReturnData, 3)
	prices, err := DecodePrices(s.feeds, res.ReturnData[0])
	s.Require().NoError(err)
	now, err := multicall3.DecodeGetCurrentBlockTimestamp(res.ReturnData[1])
	s.Require().NoError(err)
	status, err := DecodeSequencerStatus(res.ReturnData[2])
	s.Require().NoError(err)

	single, err := s.aggregator.SequencerStatus(s.T().Context(), opts, NewSequencerStatusRequest(s.sequencer))
	s.Require().NoError(err)
	s.Require().Equal(single.Round, status.Round)
	wantPrices, err := s.aggregator.Prices(s.T().Context(), opts, NewPricesRequest(s.multicall, s.feeds, true))
	s.Require().NoError(err)
	s.Require().Equal(wantPrices, prices)

	s.T().Logf("AggregatorV3 Test17SequencerAndPricesInOneAggregate Result")
	s.T().Logf("\tBlock: %s, Multicall3 block.number: %s, Timestamp: %s", blockHex, res.BlockNumber, now)
	s.T().Logf("\tSequencer up: %t, Ready(grace=3600): %t", status.Up(), status.Ready(now.Uint64(), 3600))
	for _, p := range prices {
		s.Require().NoError(p.Err)
		v, err := p.Price.DecimalString()
		s.Require().NoError(err)
		s.T().Logf("\t%s: %s", p.Proxy, v)
	}
}

func (s *AggregatorSuite) Test18GetRoundDataBatchMatchesSingleReads() {
	if s.multicall == nil {
		s.T().Skip("testenv: no Multicall3 configured for this network")
	}
	opts, err := bind.PinBlock(s.T().Context(), s.client, nil)
	s.Require().NoError(err)

	latest, err := s.aggregator.LatestRoundDataBatch(s.T().Context(), opts, NewLatestRoundDataBatchRequest(s.multicall, s.feeds, false))
	s.Require().NoError(err)
	queries := make([]RoundQuery, 0, 2*len(latest)+2)
	for _, row := range latest {
		s.Require().NoError(row.Err)
		queries = append(queries, NewRoundQuery(row.Proxy, row.Round.RoundID))
		queries = append(queries, NewRoundQuery(row.Proxy, new(big.Int).Sub(row.Round.RoundID, big.NewInt(1))))
	}
	futureID := new(big.Int).Add(latest[0].Round.RoundID, big.NewInt(1_000_000))
	unknownID := new(big.Int).Or(new(big.Int).Lsh(big.NewInt(0xffff), 64), big.NewInt(1))
	queries = append(queries, NewRoundQuery(s.ethUSD, futureID), NewRoundQuery(s.ethUSD, unknownID))

	rows, err := s.aggregator.GetRoundDataBatch(s.T().Context(), opts, NewGetRoundDataBatchRequest(s.multicall, queries, true))
	s.Require().NoError(err)
	s.Require().Len(rows, len(queries))
	for i := range latest {
		s.Require().NoError(rows[2*i].Err)
		s.Require().Equal(latest[i].Round, rows[2*i].Round)
		s.Require().NoError(rows[2*i+1].Err)
		single, err := s.aggregator.GetRoundData(s.T().Context(), opts, NewGetRoundDataRequest(&queries[2*i+1].Proxy, queries[2*i+1].RoundID))
		s.Require().NoError(err)
		s.Require().Equal(single, rows[2*i+1].Round)
		s.Require().LessOrEqual(rows[2*i+1].Round.UpdatedAt.Cmp(rows[2*i].Round.UpdatedAt), 0)
	}
	future := rows[len(rows)-2]
	s.Require().Nil(future.Round)
	s.Require().ErrorIs(future.Err, ErrNoDataPresent)
	unknown := rows[len(rows)-1]
	s.Require().Nil(unknown.Round)
	s.Require().ErrorIs(unknown.Err, ErrReverted)

	strict, err := s.aggregator.GetRoundDataBatch(s.T().Context(), opts, NewGetRoundDataBatchRequest(s.multicall, queries[len(queries)-1:], false))
	s.Require().Nil(strict)
	s.Require().ErrorIs(err, ErrReverted)

	s.T().Logf("AggregatorV3 Test18GetRoundDataBatchMatchesSingleReads Result")
	s.T().Logf("\tBlock: %s", opts.Block)
	for i := range latest {
		s.T().Logf("\t%s: latest=%s answer=%s previous=%s answer=%s", latest[i].Proxy, rows[2*i].Round.RoundID, rows[2*i].Round.Answer, rows[2*i+1].Round.RoundID, rows[2*i+1].Round.Answer)
	}
	s.T().Logf("\tFuture: %v", future.Err)
	s.T().Logf("\tUnknown phase: %v", unknown.Err)
}

func (s *AggregatorSuite) Test19HashPinMatchesNumberPinOnTheRightChain() {
	s.Require().NoError(bind.CheckChainID(s.T().Context(), s.client, s.ChainID))
	mismatch := bind.CheckChainID(s.T().Context(), s.client, s.ChainID+1)
	s.Require().ErrorIs(mismatch, bind.ErrChainMismatch)

	byNumber, err := bind.PinBlock(s.T().Context(), s.client, nil)
	s.Require().NoError(err)
	byHash, err := bind.PinBlockHash(s.T().Context(), s.client, byNumber)
	s.Require().NoError(err)
	s.Require().Len(byHash.Block, 66)
	latestHash, err := bind.PinBlockHash(s.T().Context(), s.client, nil)
	s.Require().NoError(err)
	s.Require().Len(latestHash.Block, 66)

	numberRound, err := s.aggregator.LatestRoundData(s.T().Context(), byNumber, NewLatestRoundDataRequest(s.ethUSD))
	s.Require().NoError(err)
	hashRound, err := s.aggregator.LatestRoundData(s.T().Context(), byHash, NewLatestRoundDataRequest(s.ethUSD))
	s.Require().NoError(err)
	s.Require().Equal(numberRound, hashRound)
	if s.multicall != nil {
		numberPrices, err := s.aggregator.Prices(s.T().Context(), byNumber, NewPricesRequest(s.multicall, s.feeds, true))
		s.Require().NoError(err)
		hashPrices, err := s.aggregator.Prices(s.T().Context(), byHash, NewPricesRequest(s.multicall, s.feeds, true))
		s.Require().NoError(err)
		s.Require().Equal(numberPrices, hashPrices)
	}

	s.T().Logf("AggregatorV3 Test19HashPinMatchesNumberPinOnTheRightChain Result")
	s.T().Logf("\tChain: %d, mismatch: %v", s.ChainID, mismatch)
	s.T().Logf("\tBlock %s = %s", byNumber.Block, byHash.Block)
	s.T().Logf("\tLatest hash: %s", latestHash.Block)
	s.T().Logf("\tETH/USD: roundId=%s answer=%s", hashRound.RoundID, hashRound.Answer)
}

func (s *AggregatorSuite) Test20ProxyPhaseMatchesLatestRound() {
	opts, err := bind.PinBlock(s.T().Context(), s.client, nil)
	s.Require().NoError(err)
	phase, err := s.aggregator.PhaseID(s.T().Context(), opts, NewPhaseIDRequest(s.ethUSD))
	s.Require().NoError(err)
	s.Require().Positive(phase)
	agg, err := s.aggregator.Aggregator(s.T().Context(), opts, NewAggregatorRequest(s.ethUSD))
	s.Require().NoError(err)
	s.Require().False(agg.IsZero())
	phaseAgg, err := s.aggregator.PhaseAggregators(s.T().Context(), opts, NewPhaseAggregatorsRequest(s.ethUSD, phase))
	s.Require().NoError(err)
	s.Require().Equal(agg, phaseAgg)
	next, err := s.aggregator.PhaseAggregators(s.T().Context(), opts, NewPhaseAggregatorsRequest(s.ethUSD, phase+1))
	s.Require().NoError(err)
	s.Require().True(next.IsZero())
	proposed, err := s.aggregator.ProposedAggregator(s.T().Context(), opts, NewProposedAggregatorRequest(s.ethUSD))
	s.Require().NoError(err)

	latest, err := s.aggregator.LatestRoundData(s.T().Context(), opts, NewLatestRoundDataRequest(s.ethUSD))
	s.Require().NoError(err)
	roundPhase, aggRound, err := SplitRoundID(latest.RoundID)
	s.Require().NoError(err)
	s.Require().Equal(phase, roundPhase)
	direct, err := s.aggregator.GetRoundData(s.T().Context(), opts, NewGetRoundDataRequest(agg, ops.BigFromUint(aggRound)))
	s.Require().NoError(err)
	s.Require().Zero(direct.Answer.Cmp(latest.Answer))
	s.Require().Zero(direct.UpdatedAt.Cmp(latest.UpdatedAt))
	s.Require().Zero(PhaseRoundID(phase, direct.RoundID.Uint64()).Cmp(latest.RoundID))

	s.T().Logf("AggregatorProxy %s Test20ProxyPhaseMatchesLatestRound Result", s.ethUSD)
	s.T().Logf("\tBlock: %s", opts.Block)
	s.T().Logf("\tPhaseID: %d", phase)
	s.T().Logf("\tAggregator: %s", agg)
	s.T().Logf("\tPhaseAggregators(%d): %s", phase+1, next)
	s.T().Logf("\tProposedAggregator: %s", proposed)
	s.T().Logf("\tProxy round: %s (phase=%d aggregatorRound=%d)", latest.RoundID, roundPhase, aggRound)
	s.T().Logf("\tAggregator round: %s answer=%s", direct.RoundID, direct.Answer)
}

func (s *AggregatorSuite) Test21PhaseAggregatorsHistory() {
	opts, err := bind.PinBlock(s.T().Context(), s.client, nil)
	s.Require().NoError(err)
	phase, err := s.aggregator.PhaseID(s.T().Context(), opts, NewPhaseIDRequest(s.ethUSD))
	s.Require().NoError(err)
	zero, err := s.aggregator.PhaseAggregators(s.T().Context(), opts, NewPhaseAggregatorsRequest(s.ethUSD, 0))
	s.Require().NoError(err)
	s.Require().True(zero.IsZero())

	s.T().Logf("AggregatorProxy %s Test21PhaseAggregatorsHistory Result", s.ethUSD)
	s.T().Logf("\tPhaseAggregators(0): %s", zero)
	for p := uint16(1); p <= phase; p++ {
		agg, err := s.aggregator.PhaseAggregators(s.T().Context(), opts, NewPhaseAggregatorsRequest(s.ethUSD, p))
		s.Require().NoError(err)
		s.Require().False(agg.IsZero())
		s.T().Logf("\tPhaseAggregators(%d): %s", p, agg)
	}
}
