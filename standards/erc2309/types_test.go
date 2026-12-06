package erc2309

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
)

func TestEventConstructor(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	from := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	to := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")

	require.Equal(t, &ConsecutiveTransferEvent{Contract: token, FromTokenID: big.NewInt(1), ToTokenID: big.NewInt(9), From: from, To: to}, NewConsecutiveTransferEvent(token, big.NewInt(1), big.NewInt(9), from, to))
}

func TestMintAndBurnFollowTheZeroAddress(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	holder := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	for _, tc := range []struct {
		name   string
		event  *ConsecutiveTransferEvent
		isMint bool
		isBurn bool
	}{
		{"mint", NewConsecutiveTransferEvent(token, big.NewInt(1), big.NewInt(100000), zero, holder), true, false},
		{"transfer", NewConsecutiveTransferEvent(token, big.NewInt(1), big.NewInt(100000), holder, token), false, false},
		{"burn", NewConsecutiveTransferEvent(token, big.NewInt(1), big.NewInt(100000), holder, zero), false, true},
		{"nil from counts as mint", NewConsecutiveTransferEvent(token, big.NewInt(1), big.NewInt(1), nil, holder), true, false},
		{"nil event", nil, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.isMint, tc.event.IsMint())
			require.Equal(t, tc.isBurn, tc.event.IsBurn())
		})
	}
}

func TestContainsAndCount(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	holder := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	maxUint := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	single := NewConsecutiveTransferEvent(token, big.NewInt(1), big.NewInt(1), nil, holder)
	require.True(t, single.Contains(big.NewInt(1)))
	require.False(t, single.Contains(big.NewInt(0)))
	require.False(t, single.Contains(big.NewInt(2)))
	require.Equal(t, "1", single.Count().String())

	batch := NewConsecutiveTransferEvent(token, big.NewInt(100), big.NewInt(104), nil, holder)
	require.True(t, batch.Contains(big.NewInt(100)))
	require.True(t, batch.Contains(big.NewInt(104)))
	require.False(t, batch.Contains(big.NewInt(105)))
	require.Equal(t, "5", batch.Count().String())

	everything := NewConsecutiveTransferEvent(token, big.NewInt(0), maxUint, nil, holder)
	require.True(t, everything.Contains(maxUint))
	require.Zero(t, new(big.Int).Lsh(big.NewInt(1), 256).Cmp(everything.Count()))

	inverted := NewConsecutiveTransferEvent(token, big.NewInt(5), big.NewInt(4), nil, holder)
	require.False(t, inverted.Contains(big.NewInt(4)))
	require.False(t, inverted.Contains(big.NewInt(5)))
	require.Zero(t, inverted.Count().Sign())

	require.False(t, (*ConsecutiveTransferEvent)(nil).Contains(big.NewInt(1)))
	require.Zero(t, (*ConsecutiveTransferEvent)(nil).Count().Sign())
	require.False(t, batch.Contains(nil))
	require.False(t, NewConsecutiveTransferEvent(token, nil, big.NewInt(1), nil, holder).Contains(big.NewInt(1)))
	require.Zero(t, NewConsecutiveTransferEvent(token, big.NewInt(1), nil, nil, holder).Count().Sign())
}

func TestExpandYieldsOneTransferPerToken(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	holder := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	transfers, err := NewConsecutiveTransferEvent(token, big.NewInt(7), big.NewInt(10), zero, holder).Expand(4)
	require.NoError(t, err)
	require.Equal(t, []erc721.TransferEvent{
		*erc721.NewTransferEvent(token, zero, holder, big.NewInt(7)),
		*erc721.NewTransferEvent(token, zero, holder, big.NewInt(8)),
		*erc721.NewTransferEvent(token, zero, holder, big.NewInt(9)),
		*erc721.NewTransferEvent(token, zero, holder, big.NewInt(10)),
	}, transfers)

	event := NewConsecutiveTransferEvent(token, big.NewInt(7), big.NewInt(7), holder, zero)
	single, err := event.Expand(1)
	require.NoError(t, err)
	require.Len(t, single, 1)
	single[0].TokenId.SetInt64(99)
	require.Equal(t, int64(7), event.FromTokenID.Int64(), "expanded ids must not alias the event's range")
}

func TestExpandRejectsUnboundedOrInvalidRanges(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	holder := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	maxUint := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	for _, tc := range []struct {
		name  string
		event *ConsecutiveTransferEvent
		limit uint64
		want  string
	}{
		{"over limit", NewConsecutiveTransferEvent(token, big.NewInt(1), big.NewInt(5001), nil, holder), 5000, "erc2309: expand: range of 5001 tokens exceeds limit 5000"},
		{"zero limit", NewConsecutiveTransferEvent(token, big.NewInt(1), big.NewInt(1), nil, holder), 0, "erc2309: expand: range of 1 tokens exceeds limit 0"},
		{"beyond uint64", NewConsecutiveTransferEvent(token, big.NewInt(0), maxUint, nil, holder), ^uint64(0), "erc2309: expand: range of 115792089237316195423570985008687907853269984665640564039457584007913129639936 tokens exceeds limit 18446744073709551615"},
		{"inverted", NewConsecutiveTransferEvent(token, big.NewInt(5), big.NewInt(4), nil, holder), 10, "erc2309: expand: fromTokenId 5 is above toTokenId 4"},
		{"nil from", NewConsecutiveTransferEvent(token, nil, big.NewInt(4), nil, holder), 10, "erc2309: expand: event or token range is nil"},
		{"nil to", NewConsecutiveTransferEvent(token, big.NewInt(4), nil, nil, holder), 10, "erc2309: expand: event or token range is nil"},
		{"nil event", nil, 10, "erc2309: expand: event or token range is nil"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			transfers, err := tc.event.Expand(tc.limit)
			require.EqualError(t, err, tc.want)
			require.Nil(t, transfers)
		})
	}
}
