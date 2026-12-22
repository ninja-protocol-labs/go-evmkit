package bind

import (
	"context"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// go test -run '^$' -fuzz '^FuzzPinBlockKeepsFixedBlock$' -fuzztime=10s ./bind
func FuzzPinBlockKeepsFixedBlock(f *testing.F) {
	for _, s := range []string{"0x0", "0x1b4", "0xffffffffffffffff", "0x88e96d4537bea4d9c05d12549907b32561d3bf31f45aae734cdc119f13406cb6", "latest", "pending", "", "0x", "1b4"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		switch s {
		case "", rpc.BlockTagLatest, rpc.BlockTagSafe, rpc.BlockTagFinalized:
			return
		}
		pinned, err := PinBlock(t.Context(), mocks.NewClient(t), NewCallOptions().WithBlock(s))
		_, hashErr := types.NewHashFromHex(s)
		switch {
		case s == rpc.BlockTagEarliest:
			require.NoError(t, err)
			require.Equal(t, "0x0", pinned.Block)
		case ops.IsHexUint[uint64](s) || (len(s) == 66 && s[:2] == "0x" && hashErr == nil):
			require.NoError(t, err)
			require.Equal(t, s, pinned.Block)
		default:
			require.Nil(t, pinned)
			require.ErrorIs(t, err, ErrInvalidOptions)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzPinBlockResolvesTags$' -fuzztime=10s ./bind
func FuzzPinBlockResolvesTags(f *testing.F) {
	f.Add(uint8(0), "0x1b4", uint64(437), true)
	f.Add(uint8(1), "", uint64(0), false)
	f.Add(uint8(2), "1b4", ^uint64(0), true)
	f.Add(uint8(3), "0x", uint64(21000000), true)
	f.Fuzz(func(t *testing.T, which uint8, number string, height uint64, found bool) {
		tag := []string{"", rpc.BlockTagLatest, rpc.BlockTagSafe, rpc.BlockTagFinalized}[which%4]
		from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
		opts := NewCallOptions().WithFrom(from).WithBlock(tag)
		cli := mocks.NewClient(t)
		cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			switch e.Method {
			case rpc.MethodETHBlockNumber:
				*e.Result.(*string) = number
			case rpc.MethodETHGetBlockByNumber:
				require.Equal(t, []any{tag, false}, e.Params)
				if found {
					*e.Result.(*core.Block) = core.Block{Number: height, Hash: types.MustNewHashFromHex("0x88e96d4537bea4d9c05d12549907b32561d3bf31f45aae734cdc119f13406cb6")}
				}
			default:
				t.Fatalf("unexpected method %s", e.Method)
			}
			return nil
		}).Once()

		pinned, err := PinBlock(t.Context(), cli, opts)
		require.Equal(t, tag, opts.Block)
		switch {
		case tag == rpc.BlockTagSafe || tag == rpc.BlockTagFinalized:
			if !found {
				require.Nil(t, pinned)
				require.ErrorIs(t, err, rpc.ErrInvalidResponse)
				return
			}
			require.NoError(t, err)
			require.True(t, ops.IsHexUint[uint64](pinned.Block))
			require.Equal(t, encoding.Hex.EncodeUint64(height), pinned.Block)
		case ops.IsHexUint[uint64](number):
			require.NoError(t, err)
			require.Equal(t, number, pinned.Block)
		default:
			require.Nil(t, pinned)
			require.ErrorIs(t, err, rpc.ErrInvalidResponse)
			return
		}
		require.Same(t, from, pinned.From)
		require.NotSame(t, opts, pinned)
	})
}

// go test -run '^$' -fuzz '^FuzzPinBlockHash$' -fuzztime=10s ./bind
func FuzzPinBlockHash(f *testing.F) {
	for _, s := range []string{"", "latest", "safe", "finalized", "earliest", "pending", "0x0", "0x00", "0x1b4", "0x88e96d4537bea4d9c05d12549907b32561d3bf31f45aae734cdc119f13406cb6", "0x", "1b4"} {
		f.Add(s, uint64(437), true, false)
	}
	f.Fuzz(func(t *testing.T, s string, height uint64, found, shifted bool) {
		hash := types.MustNewHashFromHex("0x88e96d4537bea4d9c05d12549907b32561d3bf31f45aae734cdc119f13406cb6")
		from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
		opts := NewCallOptions().WithFrom(from).WithBlock(s)
		isNumber := ops.IsHexUint[uint64](s)
		if isNumber {
			height, _ = encoding.Hex.DecodeUint64(s)
			if shifted {
				height++
			}
		}
		cli := mocks.NewClient(t)
		var called bool
		cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			called = true
			require.Equal(t, rpc.MethodETHGetBlockByNumber, e.Method)
			if found {
				*e.Result.(*core.Block) = core.Block{Number: height, Hash: hash}
			}
			return nil
		}).Maybe()

		pinned, err := PinBlockHash(t.Context(), cli, opts)
		require.Equal(t, s, opts.Block)
		_, hashErr := types.NewHashFromHex(s)
		isHash := len(s) == 66 && s[:2] == "0x" && hashErr == nil
		switch {
		case isHash:
			require.NoError(t, err)
			require.False(t, called)
			require.Equal(t, s, pinned.Block)
		case s == "" || s == rpc.BlockTagLatest || s == rpc.BlockTagSafe || s == rpc.BlockTagFinalized || s == rpc.BlockTagEarliest || isNumber:
			require.True(t, called)
			if !found || (isNumber && shifted) {
				require.Nil(t, pinned)
				require.ErrorIs(t, err, rpc.ErrInvalidResponse)
				return
			}
			require.NoError(t, err)
			require.Equal(t, hash.String(), pinned.Block)
		default:
			require.False(t, called)
			require.Nil(t, pinned)
			require.ErrorIs(t, err, ErrInvalidOptions)
			return
		}
		require.Same(t, from, pinned.From)
		require.NotSame(t, opts, pinned)
	})
}

// go test -run '^$' -fuzz '^FuzzCheckChainID$' -fuzztime=10s ./bind
func FuzzCheckChainID(f *testing.F) {
	f.Add("0x1", uint64(1))
	f.Add("0xa4b1", uint64(1))
	f.Add("", uint64(0))
	f.Add("0x10000000000000000", uint64(0))
	f.Fuzz(func(t *testing.T, got string, want uint64) {
		cli := mocks.NewClient(t)
		cli.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			*e.Result.(*string) = got
			return nil
		}).Once()
		err := CheckChainID(t.Context(), cli, want)
		if !ops.IsHexUint[uint64](got) {
			require.ErrorIs(t, err, rpc.ErrInvalidResponse)
			return
		}
		id, decErr := encoding.Hex.DecodeUint64(got)
		require.NoError(t, decErr)
		if id == want {
			require.NoError(t, err)
			return
		}
		require.ErrorIs(t, err, ErrChainMismatch)
		require.NotErrorIs(t, err, rpc.ErrInvalidResponse)
	})
}
