package ccip

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// go test -run '^$' -fuzz '^FuzzDecodeGenericExtraArgsV3RoundTrip$' -fuzztime=10s ./protocols/chainlink/ccip
func FuzzDecodeGenericExtraArgsV3RoundTrip(f *testing.F) {
	full, err := encoding.Hex.Decode("0xa69dd4aa0001e24000000007021411111111111111111111111111111111111111110003aabbcc0000001422222222222222222222222222222222222222220002beef143333333333333333333333333333333333333333000101")
	require.NoError(f, err)
	basic, err := encoding.Hex.Decode("0xa69dd4aa00030d400000000000000000000000")
	require.NoError(f, err)
	f.Add(full)
	f.Add(basic)
	f.Add(full[:40])
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, data []byte) {
		args, err := DecodeGenericExtraArgsV3(data)
		if err != nil {
			return
		}
		again, err := EncodeGenericExtraArgsV3(args)
		require.NoError(t, err)
		decoded, err := DecodeGenericExtraArgsV3(again)
		require.NoError(t, err)
		require.Equal(t, args, decoded)
		require.LessOrEqual(t, len(again), len(data))
	})
}

// go test -run '^$' -fuzz '^FuzzEncodeGenericExtraArgsV3RoundTrip$' -fuzztime=10s ./protocols/chainlink/ccip
func FuzzEncodeGenericExtraArgsV3RoundTrip(f *testing.F) {
	f.Add(uint32(200000), uint32(0), []byte{0x11}, []byte{0xaa}, []byte{0x22}, []byte{0xbe, 0xef}, []byte{0x33}, []byte{0x01})
	f.Add(uint32(0), uint32(1<<16), []byte{}, []byte{}, []byte{}, []byte{}, []byte{}, []byte{})

	f.Fuzz(func(t *testing.T, gasLimit, finality uint32, ccv, ccvArgs, executor, executorArgs, tokenReceiver, tokenArgs []byte) {
		args := &GenericExtraArgsV3{
			GasLimit:                gasLimit,
			RequestedFinalityConfig: FinalityConfig(new(big.Int).SetUint64(uint64(finality)).FillBytes(make([]byte, 4))),
			CCVs:                    []types.Address{*types.NewAddressFromBytes(ccv)},
			CCVArgs:                 [][]byte{ccvArgs},
			Executor:                *types.NewAddressFromBytes(executor),
			ExecutorArgs:            executorArgs,
			TokenReceiver:           tokenReceiver,
			TokenArgs:               tokenArgs,
		}
		encoded, err := EncodeGenericExtraArgsV3(args)
		if len(tokenReceiver) > 255 || len(ccvArgs) > 65535 || len(executorArgs) > 65535 || len(tokenArgs) > 65535 {
			require.ErrorIs(t, err, ErrInvalidDataLength)
			return
		}
		require.NoError(t, err)
		decoded, err := DecodeGenericExtraArgsV3(encoded)
		require.NoError(t, err)
		require.Equal(t, args.GasLimit, decoded.GasLimit)
		require.Equal(t, args.RequestedFinalityConfig, decoded.RequestedFinalityConfig)
		require.True(t, (&decoded.CCVs[0]).Equal(&args.CCVs[0]))
		require.Equal(t, args.CCVArgs[0], decoded.CCVArgs[0])
		require.True(t, decoded.Executor.Equal(&args.Executor))
		require.Equal(t, args.ExecutorArgs, decoded.ExecutorArgs)
		require.Equal(t, args.TokenReceiver, decoded.TokenReceiver)
		require.Equal(t, args.TokenArgs, decoded.TokenArgs)
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeMessageV1RoundTrip$' -fuzztime=10s ./protocols/chainlink/ccip
func FuzzDecodeMessageV1RoundTrip(f *testing.F) {
	msg, err := encoding.Hex.Decode("0x01de41ba4fc9d91ad98f90b8876dee6538000000000000002a0003d09000030d40000000007521d1cadbcfa91eec65aa16715b94ffc1c9654ba57ea2ef1a2127bca1127a83200000000000000000000000008dcf17f298c881a547d91ca4aa3c2ad7568c677714a137536a3bfd81ad6f090981268b8c2818451d4120000000000000000000000000999999999999999999999999999999999999999914aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa000000af010000000000000000000000000000000000000000000000000de0b6b3a764000020000000000000000000000000444444444444444444444444444444444444444420000000000000000000000000555555555555555555555555555555555555555514666666666666666666666666666666666666666614777777777777777777777777777777777777777700200000000000000000000000000000000000000000000000000000000000000012000a68656c6c6f2063636970")
	require.NoError(f, err)
	f.Add(msg)
	f.Add(msg[:100])
	f.Add(make([]byte, MessageV1BaseSize))

	f.Fuzz(func(t *testing.T, data []byte) {
		m, err := DecodeMessageV1(data)
		if err != nil {
			return
		}
		again, err := EncodeMessageV1(m)
		require.NoError(t, err)
		require.Equal(t, data, again)
		require.Equal(t, MessageID(data).String(), MessageID(again).String())
	})
}

// go test -run '^$' -fuzz '^FuzzConvertAmount$' -fuzztime=10s ./protocols/chainlink/ccip
func FuzzConvertAmount(f *testing.F) {
	f.Add([]byte{1}, uint8(6), uint8(18))
	f.Add([]byte{0xff, 0xff}, uint8(18), uint8(6))
	f.Add(make([]byte, 32), uint8(0), uint8(77))

	f.Fuzz(func(t *testing.T, raw []byte, remote, local uint8) {
		if len(raw) > 32 {
			raw = raw[:32]
		}
		amount := new(big.Int).SetBytes(raw)
		out, err := ConvertAmount(amount, remote, local)
		if err != nil {
			require.ErrorIs(t, err, ErrOverflowDetected)
			return
		}
		require.LessOrEqual(t, out.BitLen(), 256)
		if remote <= local {
			back, err := ConvertAmount(out, local, remote)
			require.NoError(t, err)
			require.Zero(t, back.Cmp(amount))
		}
	})
}
