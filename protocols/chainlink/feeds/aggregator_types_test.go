package feeds

import (
	"math/big"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestAggregatorRequestsValidate(t *testing.T) {
	feed := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")
	maxRoundID := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 80), big.NewInt(1))

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"decimals nil", (*DecimalsRequest)(nil).Validate(), "invalid request: request is nil"},
		{"decimals empty", (&DecimalsRequest{}).Validate(), "invalid request: contract is nil"},
		{"decimals valid", (&DecimalsRequest{Contract: feed}).Validate(), ""},
		{"description nil", (*DescriptionRequest)(nil).Validate(), "invalid request: request is nil"},
		{"description empty", (&DescriptionRequest{}).Validate(), "invalid request: contract is nil"},
		{"description valid", (&DescriptionRequest{Contract: feed}).Validate(), ""},
		{"version nil", (*VersionRequest)(nil).Validate(), "invalid request: request is nil"},
		{"version empty", (&VersionRequest{}).Validate(), "invalid request: contract is nil"},
		{"version valid", (&VersionRequest{Contract: feed}).Validate(), ""},
		{"getRoundData nil", (*GetRoundDataRequest)(nil).Validate(), "invalid request: request is nil"},
		{"getRoundData empty", (&GetRoundDataRequest{}).Validate(), "invalid request: contract is nil"},
		{"getRoundData nil contract", (&GetRoundDataRequest{RoundID: big.NewInt(1)}).Validate(), "invalid request: contract is nil"},
		{"getRoundData nil roundId", (&GetRoundDataRequest{Contract: feed}).Validate(), "invalid request: roundId is nil"},
		{"getRoundData negative roundId", (&GetRoundDataRequest{Contract: feed, RoundID: big.NewInt(-1)}).Validate(), "invalid request: roundId is negative"},
		{"getRoundData roundId over uint80", (&GetRoundDataRequest{Contract: feed, RoundID: new(big.Int).Lsh(big.NewInt(1), 80)}).Validate(), "invalid request: roundId exceeds uint80"},
		{"getRoundData zero roundId", (&GetRoundDataRequest{Contract: feed, RoundID: big.NewInt(0)}).Validate(), ""},
		{"getRoundData max roundId", (&GetRoundDataRequest{Contract: feed, RoundID: maxRoundID}).Validate(), ""},
		{"latestRoundData nil", (*LatestRoundDataRequest)(nil).Validate(), "invalid request: request is nil"},
		{"latestRoundData empty", (&LatestRoundDataRequest{}).Validate(), "invalid request: contract is nil"},
		{"latestRoundData valid", (&LatestRoundDataRequest{Contract: feed}).Validate(), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.want == "" {
				require.NoError(t, tc.err)
				return
			}
			require.ErrorIs(t, tc.err, bind.ErrInvalidRequest)
			require.EqualError(t, tc.err, tc.want)
		})
	}
}

func TestNewAggregatorRequestsSetFields(t *testing.T) {
	feed := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")

	require.Equal(t, &DecimalsRequest{Contract: feed}, NewDecimalsRequest(feed))
	require.Equal(t, &DescriptionRequest{Contract: feed}, NewDescriptionRequest(feed))
	require.Equal(t, &VersionRequest{Contract: feed}, NewVersionRequest(feed))
	require.Equal(t, &GetRoundDataRequest{Contract: feed, RoundID: big.NewInt(9)}, NewGetRoundDataRequest(feed, big.NewInt(9)))
	require.Equal(t, &LatestRoundDataRequest{Contract: feed}, NewLatestRoundDataRequest(feed))
}

func TestNewRoundData(t *testing.T) {
	got := NewRoundData(big.NewInt(1), big.NewInt(-2), big.NewInt(3), big.NewInt(4), big.NewInt(5))
	require.Equal(t, &RoundData{
		RoundID:         big.NewInt(1),
		Answer:          big.NewInt(-2),
		StartedAt:       big.NewInt(3),
		UpdatedAt:       big.NewInt(4),
		AnsweredInRound: big.NewInt(5),
	}, got)
}

func TestNewPrice(t *testing.T) {
	round := NewRoundData(big.NewInt(7), big.NewInt(99980000), big.NewInt(1767225500), big.NewInt(1767225570), big.NewInt(7))
	p, err := NewPrice(round, 8)
	require.NoError(t, err)
	require.NotSame(t, round, p.Round)
	require.Equal(t, round, p.Round)
	require.Equal(t, uint8(8), p.Decimals)

	s, err := p.DecimalString()
	require.NoError(t, err)
	require.Equal(t, "0.9998", s)
	r, err := p.Rat()
	require.NoError(t, err)
	require.Equal(t, "4999/5000", r.String())
	r.Mul(r, big.NewRat(3, 1))
	require.Equal(t, "99980000", round.Answer.String())
}

func TestPriceValues(t *testing.T) {
	cases := []struct {
		answer   *big.Int
		decimals uint8
		want     string
		rat      string
	}{
		{big.NewInt(300012345678), 8, "3000.12345678", "150006172839/50000000"},
		{big.NewInt(6_000_000_000_000), 12, "6", "6/1"},
		{big.NewInt(0), 8, "0", "0/1"},
		{big.NewInt(-5), 2, "-0.05", "-1/20"},
		{big.NewInt(100), 0, "100", "100/1"},
		{ops.MaxUint(255), 18, "57896044618658097711785492504343953926634992332820282019728.792003956564819967", "57896044618658097711785492504343953926634992332820282019728792003956564819967/1000000000000000000"},
		{new(big.Int).Neg(ops.Pow2(255)), 0, "-" + ops.Pow2(255).String(), "-" + ops.Pow2(255).String() + "/1"},
	}
	for _, tc := range cases {
		p, err := NewPrice(NewRoundData(big.NewInt(1), tc.answer, big.NewInt(1), big.NewInt(1), big.NewInt(1)), tc.decimals)
		require.NoError(t, err)
		s, err := p.DecimalString()
		require.NoError(t, err)
		require.Equal(t, tc.want, s)
		r, err := p.Rat()
		require.NoError(t, err)
		require.Equal(t, tc.rat, r.String())
	}
}

func TestNewPriceRejects(t *testing.T) {
	_, err := NewPrice(nil, 8)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)

	_, err = NewPrice(NewRoundData(big.NewInt(1), nil, big.NewInt(1), big.NewInt(1), big.NewInt(1)), 8)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)

	_, err = NewPrice(NewRoundData(big.NewInt(1), ops.Pow2(255), big.NewInt(1), big.NewInt(1), big.NewInt(1)), 8)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)

	_, err = NewPrice(NewRoundData(big.NewInt(1), new(big.Int).Sub(new(big.Int).Neg(ops.Pow2(255)), big.NewInt(1)), big.NewInt(1), big.NewInt(1), big.NewInt(1)), 8)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)

	_, err = NewPrice(NewRoundData(big.NewInt(1), big.NewInt(1), big.NewInt(1), nil, big.NewInt(1)), 8)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)

	_, err = NewPrice(NewRoundData(big.NewInt(1), big.NewInt(1), big.NewInt(1), big.NewInt(-1), big.NewInt(1)), 8)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)

	_, err = NewPrice(NewRoundData(big.NewInt(1), big.NewInt(1), big.NewInt(1), ops.Pow2(256), big.NewInt(1)), 8)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)

	_, err = NewPrice(NewRoundData(big.NewInt(1), big.NewInt(1), big.NewInt(1), big.NewInt(0), big.NewInt(1)), 8)
	require.ErrorIs(t, err, ErrNoDataPresent)
}

func TestPriceNilReceiver(t *testing.T) {
	var p *Price
	_, err := p.Rat()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = p.DecimalString()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)

	empty := &Price{Decimals: 8}
	_, err = empty.Rat()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = empty.DecimalString()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)

	noAnswer := &Price{Round: &RoundData{}, Decimals: 8}
	_, err = noAnswer.Rat()
	require.ErrorIs(t, err, ops.ErrNilAmount)
	_, err = noAnswer.DecimalString()
	require.ErrorIs(t, err, ops.ErrNilAmount)
}

func TestNewSequencerStatus(t *testing.T) {
	uint256Max := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	for _, tc := range []struct {
		name  string
		round *RoundData
		err   error
		up    bool
	}{
		{"up", NewRoundData(big.NewInt(1), big.NewInt(0), big.NewInt(1713187535), big.NewInt(1713187535), big.NewInt(1)), nil, true},
		{"down", NewRoundData(big.NewInt(2), big.NewInt(1), big.NewInt(1713190000), big.NewInt(1713190000), big.NewInt(2)), nil, false},
		{"max started at", NewRoundData(big.NewInt(1), big.NewInt(0), uint256Max, big.NewInt(1), big.NewInt(1)), nil, true},
		{"zero updated at is fine", NewRoundData(big.NewInt(1), big.NewInt(0), big.NewInt(5), big.NewInt(0), big.NewInt(1)), nil, true},
		{"nil round", nil, bind.ErrInvalidRequest, false},
		{"nil answer", NewRoundData(big.NewInt(1), nil, big.NewInt(5), big.NewInt(5), big.NewInt(1)), bind.ErrInvalidRequest, false},
		{"nil started at", NewRoundData(big.NewInt(1), big.NewInt(0), nil, big.NewInt(5), big.NewInt(1)), bind.ErrInvalidRequest, false},
		{"negative started at", NewRoundData(big.NewInt(1), big.NewInt(0), big.NewInt(-1), big.NewInt(5), big.NewInt(1)), bind.ErrInvalidRequest, false},
		{"started at above uint256", NewRoundData(big.NewInt(1), big.NewInt(0), new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(5), big.NewInt(1)), bind.ErrInvalidRequest, false},
		{"answer two", NewRoundData(big.NewInt(1), big.NewInt(2), big.NewInt(5), big.NewInt(5), big.NewInt(1)), ErrUnknownSequencerStatus, false},
		{"answer negative", NewRoundData(big.NewInt(1), big.NewInt(-1), big.NewInt(5), big.NewInt(5), big.NewInt(1)), ErrUnknownSequencerStatus, false},
		{"answer huge", NewRoundData(big.NewInt(1), new(big.Int).Lsh(big.NewInt(1), 64), big.NewInt(5), big.NewInt(5), big.NewInt(1)), ErrUnknownSequencerStatus, false},
		{"not initialized", NewRoundData(big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(0)), ErrSequencerNotInitialized, false},
		{"down and not initialized", NewRoundData(big.NewInt(1), big.NewInt(1), big.NewInt(0), big.NewInt(0), big.NewInt(1)), ErrSequencerNotInitialized, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := NewSequencerStatus(tc.round)
			if tc.err != nil {
				require.Nil(t, s)
				require.ErrorIs(t, err, tc.err)
				require.ErrorContains(t, err, "chainlinkfeeds: newSequencerStatus: ")
				return
			}
			require.NoError(t, err)
			require.NotSame(t, tc.round, s.Round)
			require.Equal(t, tc.round, s.Round)
			require.Equal(t, tc.up, s.Up())
		})
	}
}

func TestSequencerStatusReady(t *testing.T) {
	up := &SequencerStatus{Round: NewRoundData(big.NewInt(1), big.NewInt(0), big.NewInt(1000), big.NewInt(1000), big.NewInt(1))}
	down := &SequencerStatus{Round: NewRoundData(big.NewInt(1), big.NewInt(1), big.NewInt(1000), big.NewInt(1000), big.NewInt(1))}
	maxStart := &SequencerStatus{Round: NewRoundData(big.NewInt(1), big.NewInt(0), new(big.Int).SetUint64(^uint64(0)), big.NewInt(1), big.NewInt(1))}

	require.False(t, up.Ready(4600, 3600))
	require.True(t, up.Ready(4601, 3600))
	require.False(t, up.Ready(999, 0))
	require.False(t, up.Ready(1000, 0))
	require.True(t, up.Ready(1001, 0))
	require.False(t, up.Ready(^uint64(0), ^uint64(0)))
	require.True(t, up.Ready(^uint64(0), ^uint64(0)-1001))
	require.False(t, up.Ready(^uint64(0), ^uint64(0)-1000))
	require.False(t, down.Ready(1_000_000, 0))
	require.False(t, maxStart.Ready(^uint64(0), 0))

	var nilStatus *SequencerStatus
	require.False(t, nilStatus.Up())
	require.False(t, nilStatus.Ready(1_000_000, 0))
	require.False(t, (&SequencerStatus{}).Ready(1_000_000, 0))
	require.False(t, (&SequencerStatus{Round: &RoundData{Answer: big.NewInt(0)}}).Ready(1_000_000, 0))
	require.False(t, (&SequencerStatus{Round: NewRoundData(big.NewInt(1), big.NewInt(0), big.NewInt(0), big.NewInt(1), big.NewInt(1))}).Ready(1_000_000, 0))
	require.False(t, (&SequencerStatus{Round: NewRoundData(big.NewInt(1), big.NewInt(0), big.NewInt(-1), big.NewInt(1), big.NewInt(1))}).Ready(1_000_000, 0))
	zeroed := &SequencerStatus{Round: NewRoundData(big.NewInt(1), big.NewInt(0), big.NewInt(1000), big.NewInt(1000), big.NewInt(1))}
	require.True(t, zeroed.Ready(1001, 0))
	zeroed.Round.StartedAt.SetInt64(0)
	require.False(t, zeroed.Ready(1001, 0))
	require.Equal(t, "1000", up.Round.StartedAt.String())
}

func TestSequencerStatusRequestValidate(t *testing.T) {
	seq := types.MustNewAddressFromHex("0xFdB631F5EE196F0ed6FAa767959853A9F217697D")
	require.NoError(t, NewSequencerStatusRequest(seq).Validate())
	var nilReq *SequencerStatusRequest
	require.ErrorIs(t, nilReq.Validate(), bind.ErrInvalidRequest)
	require.ErrorIs(t, NewSequencerStatusRequest(nil).Validate(), bind.ErrInvalidRequest)
}

func TestPhaseRoundID(t *testing.T) {
	id, ok := new(big.Int).SetString("129127208515966899234", 10)
	require.True(t, ok)

	phase, round, err := SplitRoundID(id)
	require.NoError(t, err)
	require.Equal(t, uint16(7), phase)
	require.Equal(t, uint64(37_922), round)
	require.Zero(t, id.Cmp(PhaseRoundID(phase, round)))

	require.Zero(t, PhaseRoundID(0, 0).Sign())
	require.Zero(t, ops.MaxUint(80).Cmp(PhaseRoundID(0xffff, ^uint64(0))))
	require.Equal(t, "18446744073709860427", PhaseRoundID(1, 308811).String())

	phase, round, err = SplitRoundID(ops.MaxUint(80))
	require.NoError(t, err)
	require.Equal(t, uint16(0xffff), phase)
	require.Equal(t, ^uint64(0), round)
}

func TestSplitRoundIDRejects(t *testing.T) {
	for _, tc := range []struct {
		id   *big.Int
		want string
	}{
		{nil, "chainlinkfeeds: splitRoundId: invalid request: roundId is nil"},
		{big.NewInt(-1), "chainlinkfeeds: splitRoundId: invalid request: roundId is negative"},
		{new(big.Int).Lsh(big.NewInt(1), 80), "chainlinkfeeds: splitRoundId: invalid request: roundId exceeds uint80"},
	} {
		phase, round, err := SplitRoundID(tc.id)
		require.Zero(t, phase)
		require.Zero(t, round)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}
}

func TestProxyRequestsValidate(t *testing.T) {
	feed := types.MustNewAddressFromHex("0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419")

	require.Equal(t, &AggregatorRequest{Contract: feed}, NewAggregatorRequest(feed))
	require.Equal(t, &PhaseIDRequest{Contract: feed}, NewPhaseIDRequest(feed))
	require.Equal(t, &PhaseAggregatorsRequest{Contract: feed, PhaseID: 7}, NewPhaseAggregatorsRequest(feed, 7))
	require.Equal(t, &ProposedAggregatorRequest{Contract: feed}, NewProposedAggregatorRequest(feed))

	for _, err := range []error{
		(*AggregatorRequest)(nil).Validate(),
		(*PhaseIDRequest)(nil).Validate(),
		(*PhaseAggregatorsRequest)(nil).Validate(),
		(*ProposedAggregatorRequest)(nil).Validate(),
	} {
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, "invalid request: request is nil")
	}

	for _, err := range []error{
		(&AggregatorRequest{}).Validate(),
		(&PhaseIDRequest{}).Validate(),
		(&PhaseAggregatorsRequest{PhaseID: 7}).Validate(),
		(&ProposedAggregatorRequest{}).Validate(),
	} {
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, "invalid request: contract is nil")
	}

	require.NoError(t, NewAggregatorRequest(feed).Validate())
	require.NoError(t, NewPhaseIDRequest(feed).Validate())
	require.NoError(t, NewPhaseAggregatorsRequest(feed, 0).Validate())
	require.NoError(t, NewProposedAggregatorRequest(feed).Validate())
}

func TestPriceIgnoresLaterInputEdits(t *testing.T) {
	round := NewRoundData(big.NewInt(1), big.NewInt(123), big.NewInt(10), big.NewInt(20), big.NewInt(1))
	price, err := NewPrice(round, 2)
	require.NoError(t, err)
	cached := price.Copy()

	round.Answer.SetInt64(308)
	round.UpdatedAt.SetInt64(0)
	round.RoundID.SetInt64(9)

	live, err := price.DecimalString()
	require.NoError(t, err)
	require.Equal(t, "1.23", live)
	require.Equal(t, "20", price.Round.UpdatedAt.String())
	require.Equal(t, "1", price.Round.RoundID.String())
	kept, err := cached.DecimalString()
	require.NoError(t, err)
	require.Equal(t, "1.23", kept)
	require.Equal(t, uint8(2), cached.Decimals)

	price.Round.Answer.SetInt64(-5)
	kept, err = cached.DecimalString()
	require.NoError(t, err)
	require.Equal(t, "1.23", kept)

	status := NewRoundData(big.NewInt(2), big.NewInt(0), big.NewInt(1000), big.NewInt(1000), big.NewInt(2))
	seq, err := NewSequencerStatus(status)
	require.NoError(t, err)
	status.Answer.SetInt64(1)
	status.StartedAt.SetInt64(0)
	require.True(t, seq.Up())
	require.Equal(t, "1000", seq.Round.StartedAt.String())

	var nilPrice *Price
	require.Nil(t, nilPrice.Copy())
	var nilRound *RoundData
	require.Nil(t, nilRound.Copy())
	require.Nil(t, (&Price{Decimals: 8}).Copy().Round)
	require.Nil(t, (&RoundData{}).Copy().Answer)
}
