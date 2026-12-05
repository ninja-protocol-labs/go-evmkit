package erc6372

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestRequestConstructorsAndValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	require.Equal(t, &ClockRequest{Contract: contract}, NewClockRequest(contract))
	require.Equal(t, &ClockModeRequest{Contract: contract}, NewClockModeRequest(contract))
	require.NoError(t, NewClockRequest(contract).Validate())
	require.NoError(t, NewClockModeRequest(contract).Validate())

	require.EqualError(t, NewClockRequest(nil).Validate(), "invalid request: contract is nil")
	require.EqualError(t, NewClockModeRequest(nil).Validate(), "invalid request: contract is nil")

	var nilClock *ClockRequest
	require.ErrorIs(t, nilClock.Validate(), bind.ErrInvalidRequest)
	var nilMode *ClockModeRequest
	require.ErrorIs(t, nilMode.Validate(), bind.ErrInvalidRequest)
}

func TestParseClockMode(t *testing.T) {
	for _, tc := range []struct {
		in          string
		mode        string
		from        string
		blockNumber bool
		timestamp   bool
	}{
		{"mode=blocknumber&from=default", ModeBlockNumber, FromDefault, true, false},
		{"from=default&mode=blocknumber", ModeBlockNumber, FromDefault, true, false},
		{"mode=blocknumber&from=eip155:1", ModeBlockNumber, "eip155:1", false, false},
		{"mode=blocknumber&from=eip155%3A42161", ModeBlockNumber, "eip155:42161", false, false},
		{"mode=timestamp", ModeTimestamp, "", false, true},
		{"mode=epoch&from=beacon", "epoch", "beacon", false, false},
	} {
		got, err := ParseClockMode(tc.in)
		require.NoError(t, err, tc.in)
		require.Equal(t, NewClockMode(tc.mode, tc.from), got, tc.in)
		require.Equal(t, tc.blockNumber, got.IsBlockNumber(), tc.in)
		require.Equal(t, tc.timestamp, got.IsTimestamp(), tc.in)
	}

	for _, in := range []string{"", "from=default", "mode=", "mode=blocknumber", "mode=%zz", "mode=timestamp;from=default"} {
		got, err := ParseClockMode(in)
		require.ErrorIs(t, err, ErrInvalidClockMode, in)
		require.ErrorContains(t, err, "erc6372: parseClockMode: ", in)
		require.Nil(t, got, in)
	}
}
