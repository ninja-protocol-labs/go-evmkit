package v4

import (
	"math/big"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

type OracleSuite struct {
	suite.Suite

	RPCURL    string
	Label     string
	SpokeHex  string
	OracleHex string

	client   rpc.Client
	o        *AaveOracle
	s        *Spoke
	erc      *erc20.ERC20
	oracle   *types.Address
	spoke    *types.Address
	opts     *bind.CallOptions
	block    uint64
	reserves []*Reserve
	symbols  []string
}

func TestOracleSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	if len(c.Addresses.Protocol.Aave.V4) == 0 {
		t.Skip("testenv: no Aave V4 deployment configured for this network")
	}
	for _, d := range c.Addresses.Protocol.Aave.V4 {
		for _, sp := range d.Spokes {
			if sp.Oracle == "" {
				continue
			}
			t.Run(d.Deployment+"/"+sp.Name, func(t *testing.T) {
				suite.Run(t, &OracleSuite{
					RPCURL:    c.RPCURL,
					Label:     d.Deployment + "/" + sp.Name,
					SpokeHex:  sp.Spoke,
					OracleHex: sp.Oracle,
				})
			})
		}
	}
}

func (s *OracleSuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.o = NewAaveOracle(s.client)
	s.s = NewSpoke(s.client)
	s.erc = erc20.New(s.client)
	s.oracle = types.MustNewAddressFromHex(s.OracleHex)
	s.spoke = types.MustNewAddressFromHex(s.SpokeHex)

	var head string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHBlockNumber("1", &head)))
	s.opts = bind.NewCallOptions().WithBlock(head)
	n, err := strconv.ParseUint(head, 0, 64)
	s.Require().NoError(err)
	s.block = n

	count, err := s.s.GetReserveCount(ctx, s.opts, NewSpokeRequest(s.spoke))
	s.Require().NoError(err)
	s.Require().Positive(count.Sign())
	for i := range count.Int64() {
		r, err := s.s.GetReserve(ctx, s.opts, NewSpokeReserveRequest(s.spoke, big.NewInt(i)))
		s.Require().NoError(err, "reserve %d", i)
		symbol, err := s.erc.Symbol(ctx, s.opts, erc20.NewSymbolRequest(r.Underlying))
		if err != nil {
			s.T().Logf("reserve %d symbol unreadable: %v", i, err)
			symbol = r.Underlying.String()
		}
		s.reserves = append(s.reserves, r)
		s.symbols = append(s.symbols, symbol)
	}
	s.T().Logf("%s oracle %s for spoke %s, %d reserves at block %d", s.Label, s.oracle, s.spoke, len(s.reserves), s.block)
}

func (s *OracleSuite) Test01SpokeAndDecimals() {
	ctx := s.T().Context()
	req := NewOracleRequest(s.oracle)

	spoke, err := s.o.GetSpoke(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().True(spoke.Equal(s.spoke), "oracle spoke %s", spoke)
	decimals, err := s.o.GetDecimals(ctx, s.opts, req)
	s.Require().NoError(err)
	s.Require().Equal(uint8(8), decimals)
	oracle, err := s.s.GetOracle(ctx, s.opts, NewSpokeRequest(s.spoke))
	s.Require().NoError(err)
	s.Require().True(oracle.Equal(s.oracle), "spoke oracle %s", oracle)

	s.T().Logf("Oracle %s Test01SpokeAndDecimals Result", s.oracle)
	s.T().Logf("\tspoke() %s decimals() %d spoke.ORACLE() %s", spoke, decimals, oracle)
	s.T().Logf("\tsummary: %s oracle and spoke point at each other, prices use %d decimals", s.Label, decimals)
}

func (s *OracleSuite) Test02PricesMatchPerReserve() {
	ctx := s.T().Context()
	ids := make([]*big.Int, len(s.reserves))
	for i := range ids {
		ids[i] = big.NewInt(int64(i))
	}

	prices, err := s.o.GetReservesPrices(ctx, s.opts, NewGetReservesPricesRequest(s.oracle, ids))
	s.Require().NoError(err)
	s.Require().Len(prices, len(s.reserves))

	s.T().Logf("Oracle %s Test02PricesMatchPerReserve Result", s.oracle)
	for i, p := range prices {
		rr := NewOracleReserveRequest(s.oracle, ids[i])
		price, err := s.o.GetReservePrice(ctx, s.opts, rr)
		s.Require().NoError(err)
		s.Require().Zero(price.Cmp(p), "reserve %d batch %s vs single %s", i, p, price)
		s.Require().Positive(price.Sign(), "reserve %d price", i)
		source, err := s.o.GetReserveSource(ctx, s.opts, rr)
		s.Require().NoError(err)
		s.Require().False(source.IsZero(), "reserve %d source", i)

		usd, _ := ops.FormatUnits(price, 8)
		s.T().Logf("\t[%d] %s %s hub %s asset %d price %s source %s", i, s.symbols[i], s.reserves[i].Underlying, s.reserves[i].Hub, s.reserves[i].AssetID, price, source)
		s.T().Logf("\t    summary: 1 %s = $%s", s.symbols[i], usd)
	}
	s.T().Logf("\tsummary: getReservesPrices matches getReservePrice for all %d reserves, every source set", len(prices))
}

func (s *OracleSuite) Test03UnknownReserveReverts() {
	ctx := s.T().Context()
	past := big.NewInt(int64(len(s.reserves)))

	_, invalid := s.o.GetReservePrice(ctx, s.opts, NewOracleReserveRequest(s.oracle, past))
	s.Require().ErrorIs(invalid, ErrInvalidSource)
	source, err := s.o.GetReserveSource(ctx, s.opts, NewOracleReserveRequest(s.oracle, past))
	s.Require().NoError(err)
	s.Require().True(source.IsZero())
	_, batch := s.o.GetReservesPrices(ctx, s.opts, NewGetReservesPricesRequest(s.oracle, []*big.Int{big.NewInt(0), past}))
	s.Require().ErrorIs(batch, ErrInvalidSource)
	none, err := s.o.GetReservesPrices(ctx, s.opts, NewGetReservesPricesRequest(s.oracle, nil))
	s.Require().NoError(err)
	s.Require().Empty(none)

	s.T().Logf("Oracle %s Test03UnknownReserveReverts Result", s.oracle)
	s.T().Logf("\tgetReservePrice(%s) -> %v", past, invalid)
	s.T().Logf("\tgetReservesPrices([0, %s]) -> %v", past, batch)
	s.T().Logf("\tsummary: reserve %s has no source and reverts with ErrInvalidSource, empty batch returns no prices", past)
}
