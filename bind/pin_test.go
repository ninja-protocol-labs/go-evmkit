package bind

import (
	"context"
	"errors"
	"math/big"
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

func TestPinBlockHashResolvesBlocks(t *testing.T) {
	hash := types.MustNewHashFromHex("0x88e96d4537bea4d9c05d12549907b32561d3bf31f45aae734cdc119f13406cb6")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	for _, tc := range []struct {
		in, sent string
		number   uint64
	}{
		{"", rpc.BlockTagLatest, 21000000},
		{rpc.BlockTagLatest, rpc.BlockTagLatest, 21000000},
		{rpc.BlockTagSafe, rpc.BlockTagSafe, 20999968},
		{rpc.BlockTagFinalized, rpc.BlockTagFinalized, 20999936},
		{rpc.BlockTagEarliest, rpc.BlockTagEarliest, 0},
		{"0x1406f40", "0x1406f40", 21000000},
		{"0x0", "0x0", 0},
	} {
		cli := mocks.NewClient(t)
		cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			require.Equal(t, rpc.MethodETHGetBlockByNumber, e.Method)
			require.Equal(t, []any{tc.sent, false}, e.Params)
			*e.Result.(*core.Block) = core.Block{Number: tc.number, Hash: hash}
			return nil
		}).Once()
		opts := NewCallOptions().WithFrom(from).WithBlock(tc.in)
		pinned, err := PinBlockHash(t.Context(), cli, opts)
		require.NoError(t, err, tc.in)
		require.Equal(t, hash.String(), pinned.Block)
		require.Equal(t, tc.in, opts.Block)
		require.Same(t, from, pinned.From)
		require.NotSame(t, opts, pinned)
	}

	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).Return(nil).Once()
	pinned, err := PinBlockHash(t.Context(), cli, nil)
	require.Nil(t, pinned)
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
	require.ErrorContains(t, err, "no latest block")
}

func TestPinBlockHashKeepsHash(t *testing.T) {
	hash := "0x88E96d4537bea4d9c05d12549907b32561d3bf31f45aae734cdc119f13406cb6"
	opts := NewCallOptions().WithBlock(hash)
	pinned, err := PinBlockHash(t.Context(), mocks.NewClient(t), opts)
	require.NoError(t, err)
	require.Equal(t, hash, pinned.Block)
	require.NotSame(t, opts, pinned)
}

func TestPinBlockHashRejects(t *testing.T) {
	for _, tag := range []string{
		rpc.BlockTagPending,
		"Latest",
		"1b4",
		"0x",
		"0xzz",
		"0x10000000000000000",
		"0x88e96d4537bea4d9c05d12549907b32561d3bf31f45aae734cdc119f13406czz",
	} {
		pinned, err := PinBlockHash(t.Context(), mocks.NewClient(t), NewCallOptions().WithBlock(tag))
		require.Nil(t, pinned, tag)
		require.ErrorIs(t, err, ErrInvalidOptions, tag)
		require.ErrorContains(t, err, "bind: pinBlockHash: ")
	}
}

func TestPinsKeepRequireCanonical(t *testing.T) {
	hash := types.MustNewHashFromHex("0x88e96d4537bea4d9c05d12549907b32561d3bf31f45aae734cdc119f13406cb6")
	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHGetBlockByNumber, e.Method)
		*e.Result.(*core.Block) = core.Block{Number: 437, Hash: hash}
		return nil
	}).Once()
	pinned, err := PinBlockHash(t.Context(), cli, NewCallOptions().WithRequireCanonical())
	require.NoError(t, err)
	require.Equal(t, hash.String(), pinned.Block)
	require.True(t, pinned.RequireCanonical)
	b, err := pinned.BlockParam()
	require.NoError(t, err)
	require.Equal(t, rpc.NewCanonicalBlockRef(hash.String()), b)

	pinned, err = PinBlock(t.Context(), mocks.NewClient(t), NewCallOptions().WithBlock(hash.String()).WithRequireCanonical())
	require.NoError(t, err)
	require.Equal(t, hash.String(), pinned.Block)
	require.True(t, pinned.RequireCanonical)

	for _, tag := range []string{"", rpc.BlockTagLatest, rpc.BlockTagSafe, "0x1b4"} {
		pinned, err = PinBlock(t.Context(), mocks.NewClient(t), NewCallOptions().WithBlock(tag).WithRequireCanonical())
		require.Nil(t, pinned, tag)
		require.ErrorIs(t, err, ErrInvalidOptions, tag)
		require.ErrorContains(t, err, "bind: pinBlock: invalid options: requireCanonical needs a block hash, so pin with PinBlockHash", tag)
	}
}

func TestPinBlockHashRPCFailures(t *testing.T) {
	boom := errors.New("dial tcp: refused")
	cli := mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).Return(boom).Once()
	pinned, err := PinBlockHash(t.Context(), cli, nil)
	require.Nil(t, pinned)
	require.ErrorIs(t, err, boom)

	cli = mocks.NewClient(t)
	cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*core.Block) = core.Block{Number: 437, Hash: types.MustNewHashFromHex("0x88e96d4537bea4d9c05d12549907b32561d3bf31f45aae734cdc119f13406cb6")}
		return nil
	}).Once()
	pinned, err = PinBlockHash(t.Context(), cli, NewCallOptions().WithBlock("0x1b4"))
	require.Nil(t, pinned)
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
	require.ErrorContains(t, err, "block 0x1b4 resolved to block 437")
}

func TestPinBlockSharesFieldsUnlessCloned(t *testing.T) {
	from, err := types.NewAddressFromHex("0x2222222222222222222222222222222222222201")
	require.NoError(t, err)
	hash := "0x88e96d4537bea4d9c05d12549907b32561d3bf31f45aae734cdc119f13406cb6"
	opts := NewCallOptions().WithFrom(from).WithBlock("0x1b4").WithValue(big.NewInt(1))

	shared, err := PinBlock(t.Context(), mocks.NewClient(t), opts)
	require.NoError(t, err)
	sharedHash, err := PinBlockHash(t.Context(), mocks.NewClient(t), NewCallOptions().WithFrom(from).WithBlock(hash).WithValue(opts.Value))
	require.NoError(t, err)
	kept, err := PinBlock(t.Context(), mocks.NewClient(t), opts.Clone())
	require.NoError(t, err)
	keptHash, err := PinBlockHash(t.Context(), mocks.NewClient(t), opts.Clone().WithBlock(hash))
	require.NoError(t, err)

	opts.From.SetBytes(append(make([]byte, 19), 0x05))
	opts.Value.SetInt64(7)

	require.Equal(t, "7", shared.Value.String())
	require.Equal(t, byte(0x05), shared.From.Bytes()[19])
	require.Equal(t, "7", sharedHash.Value.String())
	require.Equal(t, "1", kept.Value.String())
	require.Equal(t, byte(0x01), kept.From.Bytes()[19])
	require.Equal(t, "1", keptHash.Value.String())
	require.Equal(t, hash, keptHash.Block)
}
