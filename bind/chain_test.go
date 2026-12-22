package bind

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
)

func TestCheckChainID(t *testing.T) {
	for _, tc := range []struct {
		got  string
		want uint64
		err  error
	}{
		{"0x1", 1, nil},
		{"0xa4b1", 42161, nil},
		{"0xffffffffffffffff", ^uint64(0), nil},
		{"0x1", 10, ErrChainMismatch},
		{"0xa", 1, ErrChainMismatch},
		{"", 1, rpc.ErrInvalidResponse},
		{"1", 1, rpc.ErrInvalidResponse},
		{"0x", 1, rpc.ErrInvalidResponse},
		{"0x10000000000000000", 1, rpc.ErrInvalidResponse},
	} {
		cli := mocks.NewClient(t)
		cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			require.Equal(t, rpc.MethodETHChainID, e.Method)
			*e.Result.(*string) = tc.got
			return nil
		}).Once()
		err := CheckChainID(t.Context(), cli, tc.want)
		if tc.err == nil {
			require.NoError(t, err, tc.got)
			continue
		}
		require.ErrorIs(t, err, tc.err, tc.got)
		require.ErrorContains(t, err, "bind: checkChainID: ")
	}

	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0xa"
		return nil
	}).Once()
	require.ErrorContains(t, CheckChainID(t.Context(), cli, 1), "client is on chain 10, not 1")

	boom := errors.New("dial tcp: refused")
	cli = mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).Return(boom).Once()
	err := CheckChainID(t.Context(), cli, 1)
	require.ErrorIs(t, err, boom)
	require.NotErrorIs(t, err, ErrChainMismatch)
}
