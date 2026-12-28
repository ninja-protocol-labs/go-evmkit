package gaspriceoracle

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorsMatchGasPriceOracle(t *testing.T) {
	for _, tc := range []struct {
		fn        *abi.Function
		signature string
		selector  string
	}{
		{getL1FeeFn, "getL1Fee(bytes)", "0x49948e0e"},
		{getL1FeeUpperBoundFn, "getL1FeeUpperBound(uint256)", "0xf1c7a58b"},
		{getOperatorFeeFn, "getOperatorFee(uint256)", "0x275aedd2"},
		{isFjordFn, "isFjord()", "0x960e3a23"},
		{isIsthmusFn, "isIsthmus()", "0xb54501bc"},
		{isJovianFn, "isJovian()", "0x105d0b81"},
	} {
		require.Equal(t, tc.signature, tc.fn.Signature())
		require.Equal(t, tc.selector, encoding.Hex.EncodePrefixed(tc.fn.SelectorBytes()))
		require.Equal(t, core.Keccak256([]byte(tc.signature)).Bytes()[:4], tc.fn.SelectorBytes())
	}
	require.Equal(t, "0x420000000000000000000000000000000000000f", encoding.Hex.EncodePrefixed(DefaultGasPriceOracleAddress().Bytes()))
}

func TestEncodeCallsMatchCast(t *testing.T) {
	l1Fee, err := EncodeGetL1Fee([]byte{0x02, 0xc0})
	require.NoError(t, err)
	require.Equal(t, "0x49948e0e"+
		"0000000000000000000000000000000000000000000000000000000000000020"+
		"0000000000000000000000000000000000000000000000000000000000000002"+
		"02c0000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(l1Fee))

	upperBound, err := EncodeGetL1FeeUpperBound(200)
	require.NoError(t, err)
	require.Equal(t, "0xf1c7a58b00000000000000000000000000000000000000000000000000000000000000c8", encoding.Hex.EncodePrefixed(upperBound))

	operatorFee, err := EncodeGetOperatorFee(^uint64(0))
	require.NoError(t, err)
	require.Equal(t, "0x275aedd2000000000000000000000000000000000000000000000000ffffffffffffffff", encoding.Hex.EncodePrefixed(operatorFee))

	operatorFeeZero, err := EncodeGetOperatorFee(0)
	require.NoError(t, err)
	require.Equal(t, "0x275aedd20000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(operatorFeeZero))

	require.Equal(t, "0x960e3a23", encoding.Hex.EncodePrefixed(EncodeIsFjord()))
	require.Equal(t, "0xb54501bc", encoding.Hex.EncodePrefixed(EncodeIsIsthmus()))
	require.Equal(t, "0x105d0b81", encoding.Hex.EncodePrefixed(EncodeIsJovian()))
}

func TestDecodeFeesFromBaseSepolia(t *testing.T) {
	upperBoundWord, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000018a7191783")
	require.NoError(t, err)
	upperBound, err := DecodeGetL1FeeUpperBound(upperBoundWord)
	require.NoError(t, err)
	require.Equal(t, "105882654595", upperBound.String())

	l1FeeWord, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000c96f57411")
	require.NoError(t, err)
	l1Fee, err := DecodeGetL1Fee(l1FeeWord)
	require.NoError(t, err)
	require.Equal(t, "54072275985", l1Fee.String())

	operatorFee, err := DecodeGetOperatorFee(make([]byte, 32))
	require.NoError(t, err)
	require.Zero(t, operatorFee.Sign())

	mx := make([]byte, 32)
	for i := range mx {
		mx[i] = 0xff
	}
	maxFee, err := DecodeGetOperatorFee(mx)
	require.NoError(t, err)
	require.Equal(t, new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1)), maxFee)
}

func TestDecodeForkFlags(t *testing.T) {
	trueWord := make([]byte, 32)
	trueWord[31] = 1
	falseWord := make([]byte, 32)

	for _, decode := range []func([]byte) (bool, error){DecodeIsFjord, DecodeIsIsthmus, DecodeIsJovian} {
		active, err := decode(trueWord)
		require.NoError(t, err)
		require.True(t, active)

		active, err = decode(falseWord)
		require.NoError(t, err)
		require.False(t, active)

		badWord := make([]byte, 32)
		badWord[31] = 2
		_, err = decode(badWord)
		require.Error(t, err)

		_, err = decode(nil)
		require.Error(t, err)
	}
}

func TestDecodeRejectsShortReturnData(t *testing.T) {
	for name, decode := range map[string]func([]byte) (*big.Int, error){
		"gaspriceoracle: decodeGetL1Fee: ":           DecodeGetL1Fee,
		"gaspriceoracle: decodeGetL1FeeUpperBound: ": DecodeGetL1FeeUpperBound,
		"gaspriceoracle: decodeGetOperatorFee: ":     DecodeGetOperatorFee,
	} {
		_, err := decode(nil)
		require.ErrorContains(t, err, name)
		_, err = decode(make([]byte, 31))
		require.ErrorContains(t, err, name)
	}
}

func TestConstantsReturnCopies(t *testing.T) {
	defaultGasPriceOracleAddressCopy := DefaultGasPriceOracleAddress()
	*defaultGasPriceOracleAddressCopy = types.Address{}
	require.NotEqual(t, defaultGasPriceOracleAddressCopy.String(), DefaultGasPriceOracleAddress().String())
}
