package nodeinterface

import (
	"context"
	jsonv2 "encoding/json/v2"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// go test -run '^$' -fuzz '^FuzzPosterGasDifference$' -fuzztime=10s ./protocols/arbitrum/nodeinterface
func FuzzPosterGasDifference(f *testing.F) {
	f.Add(uint64(0), uint64(0))
	f.Add(uint64(63_440), uint64(135_440))
	f.Add(uint64(1), uint64(^uint64(0)))
	f.Add(uint64(^uint64(0)), uint64(0))

	f.Fuzz(func(t *testing.T, base, withAuth uint64) {
		got, err := PosterGasDifference(base, withAuth)
		if withAuth <= base {
			require.NoError(t, err)
			require.Zero(t, got)
			return
		}
		want := new(big.Int).SetUint64(withAuth - base)
		want.Mul(want, big.NewInt(8))
		want.Add(want, big.NewInt(6))
		want.Div(want, big.NewInt(7))
		if !want.IsUint64() {
			require.ErrorContains(t, err, "nodeinterface: posterGasDifference: ")
			return
		}
		require.NoError(t, err)
		require.Equal(t, want.Uint64(), got)
		require.GreaterOrEqual(t, got, withAuth-base)
		require.GreaterOrEqual(t, new(big.Int).Mul(new(big.Int).SetUint64(got), big.NewInt(7)).Cmp(new(big.Int).Mul(new(big.Int).SetUint64(withAuth-base), big.NewInt(8))), 0)
	})
}

// go test -run '^$' -fuzz '^FuzzEncodeRoundTrip$' -fuzztime=10s ./protocols/arbitrum/nodeinterface
func FuzzEncodeRoundTrip(f *testing.F) {
	f.Add(make([]byte, 20), false, []byte{})
	f.Add([]byte{0xde, 0xad}, true, make([]byte, 300))

	f.Fuzz(func(t *testing.T, toRaw []byte, contractCreation bool, data []byte) {
		to := types.NewAddressFromBytes(toRaw)

		components, err := EncodeGasEstimateComponents(to, contractCreation, data)
		require.NoError(t, err)
		l1, err := EncodeGasEstimateL1Component(to, contractCreation, data)
		require.NoError(t, err)
		require.Equal(t, components[4:], l1[4:])

		vals, err := gasEstimateL1ComponentFn.DecodeCall(l1)
		require.NoError(t, err)
		require.True(t, vals[0].(*types.Address).Equal(to))
		require.Equal(t, contractCreation, vals[1])
		require.Equal(t, len(data), len(vals[2].([]byte)))
		require.Equal(t, append([]byte{}, data...), append([]byte{}, vals[2].([]byte)...))
	})
}

// go test -run '^$' -fuzz '^FuzzDecodersDoNotPanic$' -fuzztime=10s ./protocols/arbitrum/nodeinterface
func FuzzDecodersDoNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 96))
	f.Add(make([]byte, 128))
	f.Add(append(make([]byte, 31), 0x01))

	f.Fuzz(func(t *testing.T, data []byte) {
		components, err := DecodeGasEstimateComponents(data)
		if err == nil {
			require.NotNil(t, components.BaseFee)
			require.NotNil(t, components.L1BaseFeeEstimate)
			require.GreaterOrEqual(t, len(data), 128)
		}
		l1, err := DecodeGasEstimateL1Component(data)
		if err == nil {
			require.NotNil(t, l1.BaseFee)
			require.GreaterOrEqual(t, len(data), 96)
		}
		var target GasEstimateL1Component
		err = jsonv2.Unmarshal([]byte(`"`+encoding.Hex.EncodePrefixed(data)+`"`), &target)
		if err == nil {
			require.Equal(t, l1.GasEstimateForL1, target.GasEstimateForL1)
		}
		outbox, err := DecodeConstructOutboxProof(data)
		if err == nil {
			require.NotNil(t, outbox.Send)
			require.NotNil(t, outbox.Root)
			for _, h := range outbox.Proof {
				require.NotNil(t, h)
			}
		}
		legacy, err := DecodeLegacyLookupMessageBatchProof(data)
		if err == nil {
			require.NotNil(t, legacy.Path)
			require.NotNil(t, legacy.L2Sender)
			require.NotNil(t, legacy.Amount)
		}
		genesis, err := DecodeNitroGenesisBlock(data)
		if err == nil {
			require.NotNil(t, genesis)
		}
		blockRange, err := DecodeL2BlockRangeForL1(data)
		if err == nil {
			require.NotNil(t, blockRange)
		}
		_, _ = DecodeFindBatchContainingBlock(data)
		_, _ = DecodeGetL1Confirmations(data)
		_, _ = DecodeBlockL1Num(data)
	})
}

// go test -run '^$' -fuzz '^FuzzOutboxProofRoundTrip$' -fuzztime=10s ./protocols/arbitrum/nodeinterface
func FuzzOutboxProofRoundTrip(f *testing.F) {
	f.Add(make([]byte, 32), make([]byte, 32), uint8(0), []byte{0x01})
	f.Add([]byte{0xff}, []byte{0xee}, uint8(9), make([]byte, 64))

	f.Fuzz(func(t *testing.T, sendRaw, rootRaw []byte, count uint8, seed []byte) {
		send := types.NewHashFromBytes(sendRaw)
		root := types.NewHashFromBytes(rootRaw)
		branches := make([]any, count%20)
		want := make([]*types.Hash, len(branches))
		for i := range branches {
			want[i] = core.Keccak256(append(append([]byte{}, seed...), byte(i)))
			branches[i] = want[i].Bytes()
		}
		data, err := abi.Pack(constructOutboxProofFn.Outputs(), send.Bytes(), root.Bytes(), branches)
		require.NoError(t, err)

		got, err := DecodeConstructOutboxProof(data)
		require.NoError(t, err)
		require.True(t, got.Send.Equal(send))
		require.True(t, got.Root.Equal(root))
		require.Len(t, got.Proof, len(want))
		for i := range want {
			require.True(t, got.Proof[i].Equal(want[i]))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzRequestsValidate$' -fuzztime=10s ./protocols/arbitrum/nodeinterface
func FuzzRequestsValidate(f *testing.F) {
	f.Add(true, uint64(2), uint64(1), true, true)
	f.Add(false, uint64(0), uint64(0), false, false)

	f.Fuzz(func(t *testing.T, hasContract bool, size, leaf uint64, hasHash, hasBatch bool) {
		var contract *types.Address
		if hasContract {
			contract = DefaultNodeInterfaceAddress()
		}
		var hash *types.Hash
		if hasHash {
			hash = types.NewHashFromBytes([]byte{0x01})
		}
		var batch *big.Int
		if hasBatch {
			batch = big.NewInt(1)
		}

		outboxErr := NewConstructOutboxProofRequest(contract, size, leaf).Validate()
		switch {
		case !hasContract:
			require.EqualError(t, outboxErr, "invalid request: contract is nil")
		case leaf >= size:
			require.EqualError(t, outboxErr, fmt.Sprintf("invalid request: leaf %d is not below size %d", leaf, size))
		default:
			require.NoError(t, outboxErr)
		}

		confirmationsErr := NewGetL1ConfirmationsRequest(contract, hash).Validate()
		legacyErr := NewLegacyLookupMessageBatchProofRequest(contract, batch, leaf).Validate()
		switch {
		case !hasContract:
			require.EqualError(t, confirmationsErr, "invalid request: contract is nil")
			require.EqualError(t, legacyErr, "invalid request: contract is nil")
		default:
			if hasHash {
				require.NoError(t, confirmationsErr)
			} else {
				require.EqualError(t, confirmationsErr, "invalid request: blockHash is nil")
			}
			if hasBatch {
				require.NoError(t, legacyErr)
			} else {
				require.EqualError(t, legacyErr, "invalid request: batchNum is nil")
			}
		}
		for _, err := range []error{outboxErr, confirmationsErr, legacyErr} {
			if err != nil {
				require.ErrorIs(t, err, bind.ErrInvalidRequest)
			}
		}
	})
}

// go test -run '^$' -fuzz '^FuzzAuthorizationPosterGasThroughClient$' -fuzztime=10s ./protocols/arbitrum/nodeinterface
func FuzzAuthorizationPosterGasThroughClient(f *testing.F) {
	f.Add(uint64(63_440), uint64(135_440), uint8(2), []byte{0xca, 0xfe})
	f.Add(uint64(9), uint64(1), uint8(1), []byte{})

	f.Fuzz(func(t *testing.T, base, withAuth uint64, count uint8, data []byte) {
		count = count%4 + 1
		to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
		auths := make([]core.Authorization, count)
		for i := range auths {
			key, err := types.NewPrivateKeyFromBig(big.NewInt(int64(0xa11ce + i)))
			require.NoError(t, err)
			auths[i] = core.Authorization{ChainID: big.NewInt(int64(i)), Address: to, Nonce: uint64(i) * 7}
			require.NoError(t, auths[i].Sign(key))
		}
		authBytes, err := core.EncodeAuthorizationList(auths)
		require.NoError(t, err)

		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			require.Equal(t, 2, elems.Len())
			for i, want := range [][]byte{data, append(append([]byte{}, data...), authBytes...)} {
				raw, err := encoding.Hex.Decode(elems.GetParams(i).([]any)[0].(*rpc.CallArgs).Data)
				require.NoError(t, err)
				vals, err := gasEstimateL1ComponentFn.DecodeCall(raw)
				require.NoError(t, err)
				require.Equal(t, append([]byte{}, want...), append([]byte{}, vals[2].([]byte)...))
			}
			baseWord, err := abi.Pack(gasEstimateL1ComponentFn.Outputs(), base, big.NewInt(1), big.NewInt(1))
			require.NoError(t, err)
			authWord, err := abi.Pack(gasEstimateL1ComponentFn.Outputs(), withAuth, big.NewInt(1), big.NewInt(1))
			require.NoError(t, err)
			require.NoError(t, jsonv2.Unmarshal([]byte(`"`+encoding.Hex.EncodePrefixed(baseWord)+`"`), elems.GetResult(0)))
			return jsonv2.Unmarshal([]byte(`"`+encoding.Hex.EncodePrefixed(authWord)+`"`), elems.GetResult(1))
		}).Once()

		got, err := NewNodeInterfaceReader(c).AuthorizationPosterGas(t.Context(), nil, NewAuthorizationPosterGasRequest(DefaultNodeInterfaceAddress(), to, data, auths))
		want, wantErr := PosterGasDifference(base, withAuth)
		if wantErr != nil {
			require.Error(t, err)
			return
		}
		require.NoError(t, err)
		require.Equal(t, want, got)
	})
}

// go test -run '^$' -fuzz '^FuzzSetCodeBuilderGas$' -fuzztime=10s ./protocols/arbitrum/nodeinterface
func FuzzSetCodeBuilderGas(f *testing.F) {
	f.Add(uint64(128_224), uint64(63_440), uint64(135_440), uint64(0), uint64(130))
	f.Add(uint64(21_000), uint64(5), uint64(1), uint64(7), uint64(0))
	f.Add(uint64(16_000_000), uint64(0), uint64(70_000), uint64(0), uint64(130))

	f.Fuzz(func(t *testing.T, estimate, base, withAuth, extra, buffer uint64) {
		estimate %= 1 << 40
		base %= 1 << 32
		withAuth %= 1 << 32
		extra %= 1 << 32
		buffer %= 1_000
		from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
		to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
		key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
		require.NoError(t, err)
		auth := core.Authorization{ChainID: big.NewInt(1), Address: to, Nonce: 0}
		require.NoError(t, auth.Sign(key))

		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			calls := 0
			for i := range elems.Len() {
				var result string
				switch elems.GetMethod(i) {
				case rpc.MethodETHChainID:
					result = `"0x1"`
				case rpc.MethodETHGetTransactionCount:
					result = `"0x0"`
				case rpc.MethodETHMaxPriorityFeePerGas:
					result = `"0x1"`
				case rpc.MethodETHFeeHistory:
					result = `{"oldestBlock":"0x1","baseFeePerGas":["0x7","0x7"],"gasUsedRatio":[0.5],"reward":[["0x1"]]}`
				case rpc.MethodETHEstimateGas:
					result = `"` + encoding.Hex.EncodeUint64(estimate) + `"`
				case rpc.MethodETHCall:
					calls++
					gas := base
					if calls == 2 {
						gas = withAuth
					}
					word, err := abi.Pack(gasEstimateL1ComponentFn.Outputs(), gas, big.NewInt(1), big.NewInt(1))
					require.NoError(t, err)
					result = `"` + encoding.Hex.EncodePrefixed(word) + `"`
				}
				require.NoError(t, jsonv2.Unmarshal([]byte(result), elems.GetResult(i)))
			}
			return nil
		}).Twice()

		cfg := tx.NewSetCodeTxConfigurator(from, to, nil, nil, []core.Authorization{auth}).
			WithGasLimitBuffer(buffer).
			WithExtraGas(extra)
		var builder tx.Builder = NewSetCodeTxBuilder(DefaultNodeInterfaceAddress())
		packed, err := builder.Build(t.Context(), cfg, c)
		require.NoError(t, err)

		posterGas, err := PosterGasDifference(base, withAuth)
		require.NoError(t, err)
		sum := estimate + posterGas + extra
		want := sum
		if buffer != 0 && buffer != 100 {
			want = sum * buffer / 100
			if sum <= tx.MaxTxGas && want > tx.MaxTxGas {
				want = tx.MaxTxGas
			}
		}
		require.Equal(t, want, packed.Gas())
		require.GreaterOrEqual(t, sum, estimate)
	})
}

// go test -run '^$' -fuzz '^FuzzAuthorizationPosterGasPriceConsistency$' -fuzztime=10s ./protocols/arbitrum/nodeinterface
func FuzzAuthorizationPosterGasPriceConsistency(f *testing.F) {
	f.Add(uint64(10), uint64(20), uint64(10), uint64(20), uint64(10), uint64(20), uint64(1_000), uint64(2_000))
	f.Add(uint64(10), uint64(20), uint64(11), uint64(20), uint64(10), uint64(20), uint64(1_000), uint64(2_000))
	f.Add(uint64(10), uint64(20), uint64(11), uint64(20), uint64(12), uint64(20), uint64(1_000), uint64(2_000))
	f.Add(uint64(0), uint64(0), uint64(0), uint64(1), uint64(0), uint64(0), uint64(5), uint64(1))
	f.Fuzz(func(t *testing.T, baseFee, l1Price, firstAuthFee, firstAuthL1, secondAuthFee, secondAuthL1, baseGas, authGas uint64) {
		to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
		key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
		require.NoError(t, err)
		auth := core.Authorization{ChainID: big.NewInt(1), Address: to}
		require.NoError(t, auth.Sign(key))

		firstSame := baseFee == firstAuthFee && l1Price == firstAuthL1
		secondSame := baseFee == secondAuthFee && l1Price == secondAuthL1
		wantCalls := 1
		if !firstSame {
			wantCalls = 2
		}

		calls := 0
		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			calls++
			authFee, authL1 := firstAuthFee, firstAuthL1
			if calls == 2 {
				authFee, authL1 = secondAuthFee, secondAuthL1
			}
			baseWord, err := abi.Pack(gasEstimateL1ComponentFn.Outputs(), baseGas, new(big.Int).SetUint64(baseFee), new(big.Int).SetUint64(l1Price))
			require.NoError(t, err)
			authWord, err := abi.Pack(gasEstimateL1ComponentFn.Outputs(), authGas, new(big.Int).SetUint64(authFee), new(big.Int).SetUint64(authL1))
			require.NoError(t, err)
			require.NoError(t, jsonv2.Unmarshal([]byte(`"`+encoding.Hex.EncodePrefixed(baseWord)+`"`), elems.GetResult(0)))
			return jsonv2.Unmarshal([]byte(`"`+encoding.Hex.EncodePrefixed(authWord)+`"`), elems.GetResult(1))
		}).Times(wantCalls)

		got, err := NewNodeInterfaceReader(c).AuthorizationPosterGas(t.Context(), nil, NewAuthorizationPosterGasRequest(DefaultNodeInterfaceAddress(), to, nil, []core.Authorization{auth}))
		require.Equal(t, wantCalls, calls)
		if !firstSame && !secondSame {
			require.ErrorIs(t, err, ErrPriceMoved)
			require.Zero(t, got)
			return
		}
		want, wantErr := PosterGasDifference(baseGas, authGas)
		require.NoError(t, wantErr)
		require.NoError(t, err)
		require.Equal(t, want, got)
	})
}
