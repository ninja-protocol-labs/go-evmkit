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
	require.True(t, p.Round == round)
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
