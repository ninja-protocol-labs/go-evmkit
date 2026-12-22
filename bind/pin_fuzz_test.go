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
