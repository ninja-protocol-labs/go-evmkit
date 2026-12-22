package ops

import (
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFormatUnits(t *testing.T) {
	cases := []struct {
		raw   *big.Int
		d     uint8
		short string
		fixed string
	}{
		{big.NewInt(0), 6, "0", "0.000000"},
		{big.NewInt(0), 0, "0", "0"},
		{big.NewInt(100), 0, "100", "100"},
		{big.NewInt(1), 18, "0.000000000000000001", "0.000000000000000001"},
		{big.NewInt(100000000), 6, "100", "100.000000"},
		{big.NewInt(-5), 2, "-0.05", "-0.05"},
		{big.NewInt(-500), 2, "-5", "-5.00"},
		{big.NewInt(300012345678), 8, "3000.12345678", "3000.12345678"},
		{big.NewInt(1230000), 6, "1.23", "1.230000"},
		{big.NewInt(1000000), 6, "1", "1.000000"},
		{big.NewInt(1), 0, "1", "1"},
		{big.NewInt(1), 1, "0.1", "0.1"},
		{big.NewInt(10), 1, "1", "1.0"},
		{MaxUint(256), 18, "115792089237316195423570985008687907853269984665640564039457.584007913129639935", "115792089237316195423570985008687907853269984665640564039457.584007913129639935"},
		{MaxUint(256), 0, "115792089237316195423570985008687907853269984665640564039457584007913129639935", "115792089237316195423570985008687907853269984665640564039457584007913129639935"},
		{new(big.Int).Neg(Pow2(300)), 0, "-" + Pow2(300).String(), "-" + Pow2(300).String()},
	}
	for _, tc := range cases {
		short, err := FormatUnits(tc.raw, tc.d)
		require.NoError(t, err)
		require.Equal(t, tc.short, short, "%v d=%d", tc.raw, tc.d)
		fixed, err := FormatUnitsFixed(tc.raw, tc.d)
		require.NoError(t, err)
		require.Equal(t, tc.fixed, fixed, "%v d=%d", tc.raw, tc.d)
	}
}

func TestFormatUnitsMaxDecimals(t *testing.T) {
	short, err := FormatUnits(big.NewInt(1), 255)
	require.NoError(t, err)
	require.Equal(t, "0."+strings.Repeat("0", 254)+"1", short)
	fixed, err := FormatUnitsFixed(big.NewInt(0), 255)
	require.NoError(t, err)
	require.Equal(t, "0."+strings.Repeat("0", 255), fixed)
	fixed, err = FormatUnitsFixed(big.NewInt(-7), 255)
	require.NoError(t, err)
	require.Equal(t, "-0."+strings.Repeat("0", 254)+"7", fixed)
}

func TestFormatUnitsDoesNotChangeInput(t *testing.T) {
	raw := big.NewInt(-1234567)
	_, err := FormatUnits(raw, 3)
	require.NoError(t, err)
	_, err = FormatUnitsFixed(raw, 3)
	require.NoError(t, err)
	require.Equal(t, "-1234567", raw.String())
}

func TestFormatUnitsNil(t *testing.T) {
	_, err := FormatUnits(nil, 6)
	require.ErrorIs(t, err, ErrNilAmount)
	_, err = FormatUnitsFixed(nil, 6)
	require.ErrorIs(t, err, ErrNilAmount)
	_, err = ToRat(nil, 6)
	require.ErrorIs(t, err, ErrNilAmount)
}

func TestToRat(t *testing.T) {
	cases := []struct {
		raw  *big.Int
		d    uint8
		want string
	}{
		{big.NewInt(1230000), 6, "123/100"},
		{big.NewInt(0), 18, "0/1"},
		{big.NewInt(-5), 2, "-1/20"},
		{big.NewInt(100), 0, "100/1"},
	}
	for _, tc := range cases {
		r, err := ToRat(tc.raw, tc.d)
		require.NoError(t, err)
		require.Equal(t, tc.want, r.String())
	}
}

func TestToRatDoesNotAliasInput(t *testing.T) {
	raw := big.NewInt(1230000)
	r, err := ToRat(raw, 6)
	require.NoError(t, err)
	r.Mul(r, big.NewRat(7, 3))
	r.Num().SetInt64(99)
	require.Equal(t, "1230000", raw.String())
	raw.SetInt64(5)
	again, err := ToRat(big.NewInt(1230000), 6)
	require.NoError(t, err)
	require.Equal(t, "123/100", again.String())
}

func TestParseUnits(t *testing.T) {
	cases := []struct {
		s    string
		d    uint8
		want string
	}{
		{"0", 6, "0"},
		{"0.01", 6, "10000"},
		{"1.230000", 6, "1230000"},
		{"1.23", 6, "1230000"},
		{"100", 0, "100"},
		{"0.000000000000000001", 18, "1"},
		{"3000.12345678", 8, "300012345678"},
		{"0.0", 1, "0"},
		{"115792089237316195423570985008687907853269984665640564039457584007913129639935", 0, MaxUint(256).String()},
		{"115792089237316195423570985008687907853269984665640564039457.584007913129639935", 18, MaxUint(256).String()},
		{"0." + strings.Repeat("0", 254) + "1", 255, "1"},
	}
	for _, tc := range cases {
		x, err := ParseUnits(tc.s, tc.d)
		require.NoError(t, err, "%q d=%d", tc.s, tc.d)
		require.Equal(t, tc.want, x.String(), "%q d=%d", tc.s, tc.d)
	}
}

func TestParseUnitsErrors(t *testing.T) {
	cases := []struct {
		s    string
		d    uint8
		want error
	}{
		{"1.2300", 2, ErrUnitsPrecision},
		{"1.0", 0, ErrUnitsPrecision},
		{"0.0000001", 6, ErrUnitsPrecision},
		{"", 6, ErrUnitsSyntax},
		{"01", 6, ErrUnitsSyntax},
		{"00", 6, ErrUnitsSyntax},
		{"00.1", 6, ErrUnitsSyntax},
		{".1", 6, ErrUnitsSyntax},
		{"1.", 6, ErrUnitsSyntax},
		{".", 6, ErrUnitsSyntax},
		{"-0", 6, ErrUnitsSyntax},
		{"-1", 6, ErrUnitsSyntax},
		{"+1", 6, ErrUnitsSyntax},
		{" 1", 6, ErrUnitsSyntax},
		{"1 ", 6, ErrUnitsSyntax},
		{"1e9", 6, ErrUnitsSyntax},
		{"1,000", 6, ErrUnitsSyntax},
		{"1_000", 6, ErrUnitsSyntax},
		{"1.2.3", 6, ErrUnitsSyntax},
		{"0x10", 6, ErrUnitsSyntax},
		{"１", 6, ErrUnitsSyntax},
		{"1.\u0661", 6, ErrUnitsSyntax},
		{"115792089237316195423570985008687907853269984665640564039457584007913129639936", 0, ErrUnitsRange},
		{"115792089237316195423570985008687907853269984665640564039457.584007913129639936", 18, ErrUnitsRange},
		{"115792089237316195423570985008687907853269984665640564039458", 18, ErrUnitsRange},
		{"1" + strings.Repeat("0", 78), 0, ErrUnitsRange},
		{"1" + strings.Repeat("0", 78) + ".5", 1, ErrUnitsRange},
		{strings.Repeat("1", 335), 0, ErrUnitsRange},
		{"1." + strings.Repeat("0", 255), 255, ErrUnitsRange},
	}
	for _, tc := range cases {
		x, err := ParseUnits(tc.s, tc.d)
		require.ErrorIs(t, err, tc.want, "%q d=%d", tc.s, tc.d)
		require.Nil(t, x)
	}
}

func TestRoundTripAllScales(t *testing.T) {
	values := []*big.Int{big.NewInt(0), big.NewInt(1), big.NewInt(100), MaxUint(256)}
	for d := 0; d <= 255; d++ {
		for _, v := range values {
			short, err := FormatUnits(v, uint8(d))
			require.NoError(t, err)
			back, err := ParseUnits(short, uint8(d))
			require.NoError(t, err, "%s d=%d", short, d)
			require.Zero(t, v.Cmp(back), "%s d=%d", short, d)
			fixed, err := FormatUnitsFixed(v, uint8(d))
			require.NoError(t, err)
			back, err = ParseUnits(fixed, uint8(d))
			require.NoError(t, err, "%s d=%d", fixed, d)
			require.Zero(t, v.Cmp(back), "%s d=%d", fixed, d)
			r, err := ToRat(v, uint8(d))
			require.NoError(t, err)
			require.Zero(t, r.Cmp(new(big.Rat).SetFrac(v, Pow10(uint(d)))))
		}
	}
}
