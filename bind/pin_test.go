package bind

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
)

func TestPinBlockResolvesLatest(t *testing.T) {
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	for _, opts := range []*CallOptions{nil, NewCallOptions(), NewCallOptions().WithFrom(from).WithBlock(rpc.BlockTagLatest)} {
		cli := mocks.NewClient(t)
		cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			require.Equal(t, rpc.MethodETHBlockNumber, e.Method)
			*e.Result.(*string) = "0x1b4"
			return nil
		}).Once()

		var before CallOptions
		if opts != nil {
			before = *opts
		}
		pinned, err := PinBlock(t.Context(), cli, opts)
		require.NoError(t, err)
		require.Equal(t, "0x1b4", pinned.Block)
		require.NotSame(t, opts, pinned)
		if opts != nil {
			require.Equal(t, before, *opts)
			require.Same(t, opts.From, pinned.From)
		}
	}
}

func TestPinBlockResolvesSafeAndFinalized(t *testing.T) {
	hash := types.MustNewHashFromHex("0x88e96d4537bea4d9c05d12549907b32561d3bf31f45aae734cdc119f13406cb6")
	for _, tag := range []string{rpc.BlockTagSafe, rpc.BlockTagFinalized} {
		cli := mocks.NewClient(t)
		cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			require.Equal(t, rpc.MethodETHGetBlockByNumber, e.Method)
			require.Equal(t, []any{tag, false}, e.Params)
			*e.Result.(*core.Block) = core.Block{Number: 21000000, Hash: hash}
			return nil
		}).Once()
		pinned, err := PinBlock(t.Context(), cli, NewCallOptions().WithBlock(tag))
		require.NoError(t, err)
		require.Equal(t, "0x1406f40", pinned.Block)
	}

	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).Return(nil).Once()
	pinned, err := PinBlock(t.Context(), cli, NewCallOptions().WithBlock(rpc.BlockTagSafe))
	require.Nil(t, pinned)
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
	require.ErrorContains(t, err, "no safe block")
}

func TestPinBlockKeepsFixedBlocks(t *testing.T) {
	hash := "0x88e96d4537bea4d9c05d12549907b32561d3bf31f45aae734cdc119f13406cb6"
	for _, tc := range []struct {
		in, want string
	}{
		{"0x0", "0x0"},
		{"0x1b4", "0x1b4"},
		{hash, hash},
		{rpc.BlockTagEarliest, "0x0"},
	} {
		pinned, err := PinBlock(t.Context(), mocks.NewClient(t), NewCallOptions().WithBlock(tc.in))
		require.NoError(t, err)
		require.Equal(t, tc.want, pinned.Block)
	}
}

func TestPinBlockRejects(t *testing.T) {
	for _, tag := range []string{
		rpc.BlockTagPending,
		"Latest",
		"1b4",
		"0x",
		"0xzz",
		"0x10000000000000000",
		"0x88e96d4537bea4d9c05d12549907b32561d3bf31f45aae734cdc119f13406czz",
	} {
		pinned, err := PinBlock(t.Context(), mocks.NewClient(t), NewCallOptions().WithBlock(tag))
		require.Nil(t, pinned, tag)
		require.ErrorIs(t, err, ErrInvalidOptions, tag)
		require.ErrorContains(t, err, "bind: pinBlock: ")
	}
}

func TestPinBlockRPCFailures(t *testing.T) {
	boom := errors.New("dial tcp: refused")
	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).Return(boom).Once()
	pinned, err := PinBlock(t.Context(), cli, nil)
	require.Nil(t, pinned)
	require.ErrorIs(t, err, boom)

	cli = mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).Return(boom).Once()
	pinned, err = PinBlock(t.Context(), cli, NewCallOptions().WithBlock(rpc.BlockTagFinalized))
	require.Nil(t, pinned)
	require.ErrorIs(t, err, boom)

	for _, bad := range []string{"", "0x", "1b4", "0xzz"} {
		cli = mocks.NewClient(t)
		cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			*e.Result.(*string) = bad
			return nil
		}).Once()
		pinned, err = PinBlock(t.Context(), cli, nil)
		require.Nil(t, pinned)
		require.ErrorIs(t, err, rpc.ErrInvalidResponse)
	}
}
