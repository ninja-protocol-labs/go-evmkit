package v3

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestMathReadSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"getReserveNormalizedIncomeFn", getReserveNormalizedIncomeFn, "0xd15e0053"},
		{"getReserveNormalizedDebtFn", getReserveNormalizedDebtFn, "0x386497fd"},
		{"poolRevisionFn", poolRevisionFn, "0x0148170e"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestMathReadCalldata(t *testing.T) {
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	word := "0000000000000000000000004200000000000000000000000000000000000006"

	data, err := EncodeGetReserveNormalizedIncome(weth)
	require.NoError(t, err)
	require.Equal(t, "0xd15e0053"+word, encoding.Hex.EncodePrefixed(data))
	data, err = EncodeGetReserveNormalizedVariableDebt(weth)
	require.NoError(t, err)
	require.Equal(t, "0x386497fd"+word, encoding.Hex.EncodePrefixed(data))
	require.Equal(t, "0x0148170e", encoding.Hex.EncodePrefixed(EncodePoolRevision()))

	for name, encode := range map[string]func(*types.Address) ([]byte, error){
		"encodeGetReserveNormalizedIncome":       EncodeGetReserveNormalizedIncome,
		"encodeGetReserveNormalizedVariableDebt": EncodeGetReserveNormalizedVariableDebt,
	} {
		data, err := encode(nil)
		require.Nil(t, data, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
	}
}

func TestDecodeMathReads(t *testing.T) {
	index, ok := new(big.Int).SetString("1481875222799473705018141792", 10)
	require.True(t, ok)
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), index)
	require.NoError(t, err)

	income, err := DecodeGetReserveNormalizedIncome(word)
	require.NoError(t, err)
	require.Zero(t, index.Cmp(income))
	debt, err := DecodeGetReserveNormalizedVariableDebt(word)
	require.NoError(t, err)
	require.Zero(t, index.Cmp(debt))

	for _, rev := range []uint64{1, 10, 12} {
		data, err := abi.Pack(abi.NewTypes(abi.Uint256), new(big.Int).SetUint64(rev))
		require.NoError(t, err)
		got, err := DecodePoolRevision(data)
		require.NoError(t, err)
		require.Equal(t, rev, got)
	}
	wide, err := abi.Pack(abi.NewTypes(abi.Uint256), new(big.Int).Lsh(big.NewInt(1), 64))
	require.NoError(t, err)
	rev, err := DecodePoolRevision(wide)
	require.Zero(t, rev)
	require.EqualError(t, err, "aavev3: decodePoolRevision: revision 18446744073709551616 does not fit uint64")

	for _, data := range [][]byte{nil, word[:31]} {
		income, err := DecodeGetReserveNormalizedIncome(data)
		require.Nil(t, income)
		require.ErrorContains(t, err, "aavev3: decodeGetReserveNormalizedIncome: ")
		debt, err := DecodeGetReserveNormalizedVariableDebt(data)
		require.Nil(t, debt)
		require.ErrorContains(t, err, "aavev3: decodeGetReserveNormalizedVariableDebt: ")
		rev, err := DecodePoolRevision(data)
		require.Zero(t, rev)
		require.ErrorContains(t, err, "aavev3: decodePoolRevision: ")
	}
}
