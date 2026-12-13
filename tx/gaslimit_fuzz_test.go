package tx

import (
	"context"
	"math"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// go test -run '^$' -fuzz '^FuzzGasLimitBufferMatchesBigMath$' -fuzztime=10s ./tx
func FuzzGasLimitBufferMatchesBigMath(f *testing.F) {
	f.Add(uint64(21_000), uint64(130), uint8(0))
	f.Add(uint64(16_000_000), uint64(130), uint8(1))
	f.Add(^uint64(0), uint64(101), uint8(2))
	f.Add(^uint64(0), uint64(50), uint8(0))
	f.Add(uint64(1)<<24, ^uint64(0), uint8(1))
	f.Add(uint64(1)<<56, ^uint64(0), uint8(2))
	f.Add(uint64(0), uint64(0), uint8(0))
	f.Fuzz(func(t *testing.T, estimate, pct uint64, kind uint8) {
		from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
		to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
		key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
		require.NoError(t, err)
		auth := core.Authorization{ChainID: big.NewInt(1), Address: to}
		require.NoError(t, auth.Sign(key))

		var b Builder
		var cfg Configurator
		switch kind % 3 {
		case 0:
			b = NewLegacyTxBuilder()
			cfg = NewLegacyTxConfigurator(from, to, big.NewInt(0), nil).
				WithChainID(big.NewInt(1)).
				WithNonce(5).
				WithGasPrice(big.NewInt(2)).
				WithGasLimitBuffer(pct)
		case 1:
			b = NewDynamicFeeTxBuilder()
			cfg = NewDynamicFeeTxConfigurator(from, to, big.NewInt(0), nil).
				WithChainID(big.NewInt(1)).
				WithNonce(5).
				WithGasFeeCap(big.NewInt(2)).
				WithGasTipCap(big.NewInt(1)).
				WithGasLimitBuffer(pct)
		default:
			b = NewSetCodeTxBuilder()
			cfg = NewSetCodeTxConfigurator(from, to, big.NewInt(0), nil, []core.Authorization{auth}).
				WithChainID(big.NewInt(1)).
				WithNonce(5).
				WithGasFeeCap(big.NewInt(2)).
				WithGasTipCap(big.NewInt(1)).
				WithGasLimitBuffer(pct)
		}

		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			require.Equal(t, 1, elems.Len())
			require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
			*elems.GetResult(0).(*string) = encoding.Hex.EncodeUint64(estimate)
			return nil
		}).Once()

		packed, err := b.Build(t.Context(), cfg, c)

		want := new(big.Int).SetUint64(estimate)
		if pct != 0 && pct != 100 {
			want.Mul(want, new(big.Int).SetUint64(pct))
			want.Div(want, big.NewInt(100))
		}
		if estimate <= MaxTxGas && want.Cmp(new(big.Int).SetUint64(MaxTxGas)) > 0 {
			want.SetUint64(MaxTxGas)
		}
		if want.Cmp(new(big.Int).SetUint64(math.MaxUint64)) > 0 {
			require.ErrorContains(t, err, "overflows uint64")
			return
		}
		require.NoError(t, err)
		require.Equal(t, want.Uint64(), packed.Gas())
	})
}
