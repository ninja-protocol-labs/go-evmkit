package v3

import (
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
)

func TestReserveConfigurationFields(t *testing.T) {
	word, ok := new(big.Int).SetString("100000030390000000050103e80001b7740000155cc005dced122904206c1f72", 16)
	require.True(t, ok)
	c := NewReserveConfiguration(word)

	require.Equal(t, "8050", c.LTV().String())
	require.Equal(t, "8300", c.LiquidationThreshold().String())
	require.Equal(t, "10500", c.LiquidationBonus().String())
	require.Equal(t, "18", c.Decimals().String())
	require.True(t, c.IsActive())
	require.False(t, c.IsFrozen())
	require.True(t, c.IsBorrowingEnabled())
	require.True(t, c.IsStableRateBorrowingEnabled())
	require.False(t, c.IsPaused())
	require.True(t, c.IsBorrowableInIsolation())
	require.True(t, c.IsSiloedBorrowing())
	require.True(t, c.IsFlashLoanEnabled())
	require.Equal(t, "1500", c.ReserveFactor().String())
	require.Equal(t, "1400000", c.BorrowCap().String())
	require.Equal(t, "1800000", c.SupplyCap().String())
	require.Equal(t, "1000", c.LiquidationProtocolFee().String())
	require.Equal(t, "1", c.EModeCategory().String())
	require.Equal(t, "5", c.UnbackedMintCap().String())
	require.Equal(t, "12345", c.DebtCeiling().String())
	require.True(t, c.IsVirtualAccActive())
}

func TestReserveConfigurationFieldBoundaries(t *testing.T) {
	full := NewReserveConfiguration(new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 253), big.NewInt(1)))
	require.Equal(t, "[65535 65535 65535 255 65535 68719476735 68719476735 65535 255 68719476735 1099511627775]", fmt.Sprint([]*big.Int{
		full.LTV(), full.LiquidationThreshold(), full.LiquidationBonus(), full.Decimals(), full.ReserveFactor(),
		full.BorrowCap(), full.SupplyCap(), full.LiquidationProtocolFee(), full.EModeCategory(), full.UnbackedMintCap(), full.DebtCeiling(),
	}))
	require.Equal(t, []bool{true, true, true, true, true, true, true, true, true}, []bool{
		full.IsActive(), full.IsFrozen(), full.IsBorrowingEnabled(), full.IsStableRateBorrowingEnabled(), full.IsPaused(),
		full.IsBorrowableInIsolation(), full.IsSiloedBorrowing(), full.IsFlashLoanEnabled(), full.IsVirtualAccActive(),
	})

	unused := NewReserveConfiguration(new(big.Int).Lsh(big.NewInt(7), 253))
	paused := NewReserveConfiguration(new(big.Int).Lsh(big.NewInt(1), 60))
	frozen := NewReserveConfiguration(new(big.Int).Lsh(big.NewInt(1), 57))
	var nilConfig *ReserveConfiguration
	for name, c := range map[string]*ReserveConfiguration{"unused bits": unused, "zero": NewReserveConfiguration(nil), "nil data": {}, "nil": nilConfig, "paused": paused, "frozen": frozen} {
		require.Equal(t, "[0 0 0 0 0 0 0 0 0 0 0]", fmt.Sprint([]*big.Int{
			c.LTV(), c.LiquidationThreshold(), c.LiquidationBonus(), c.Decimals(), c.ReserveFactor(),
			c.BorrowCap(), c.SupplyCap(), c.LiquidationProtocolFee(), c.EModeCategory(), c.UnbackedMintCap(), c.DebtCeiling(),
		}), name)
		require.False(t, c.IsActive(), name)
		require.False(t, c.IsBorrowingEnabled(), name)
		require.False(t, c.IsFlashLoanEnabled(), name)
		require.False(t, c.IsVirtualAccActive(), name)
		require.Equal(t, name == "paused", c.IsPaused(), name)
		require.Equal(t, name == "frozen", c.IsFrozen(), name)
	}
}

func TestReserveConfigurationCopiesItsWord(t *testing.T) {
	word := big.NewInt(8050)
	c := NewReserveConfiguration(word)
	word.SetInt64(1)
	require.Equal(t, "8050", c.LTV().String())

	c.LTV().SetInt64(2)
	c.Decimals().SetInt64(3)
	require.Equal(t, "8050", c.Data.String())
}

func TestParseReserveConfiguration(t *testing.T) {
	for _, tc := range []struct {
		name string
		data *big.Int
		want string
	}{
		{"nil", nil, "aavev3: parseReserveConfiguration: invalid request: data is nil"},
		{"negative", big.NewInt(-1), "aavev3: parseReserveConfiguration: invalid request: data -1: abi: integer out of range"},
		{"above uint256", new(big.Int).Lsh(big.NewInt(1), 256), "aavev3: parseReserveConfiguration: invalid request: data 115792089237316195423570985008687907853269984665640564039457584007913129639936: abi: integer out of range"},
	} {
		c, err := ParseReserveConfiguration(tc.data)
		require.Nil(t, c, tc.name)
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, err, tc.want, tc.name)
	}
	_, err := ParseReserveConfiguration(new(big.Int).Lsh(big.NewInt(1), 256))
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)

	zero, err := ParseReserveConfiguration(new(big.Int))
	require.NoError(t, err)
	require.Zero(t, zero.Data.Sign())
	require.Zero(t, zero.Decimals().Sign())

	top := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	full, err := ParseReserveConfiguration(top)
	require.NoError(t, err)
	require.Zero(t, full.Data.Cmp(top))
	require.NoError(t, full.Validate())

	word := big.NewInt(8050)
	c, err := ParseReserveConfiguration(word)
	require.NoError(t, err)
	word.SetInt64(1)
	require.Equal(t, "8050", c.LTV().String())
	require.Zero(t, NewReserveConfiguration(nil).Data.Sign(), "NewReserveConfiguration still reads nil as zero")
}

func TestUserConfigurationBits(t *testing.T) {
	word, ok := new(big.Int).SetString("c000000000000000000000000000000200000000000000000000000000000009", 16)
	require.True(t, ok)
	u := NewUserConfiguration(word)

	for _, tc := range []struct {
		id         uint16
		borrowing  bool
		collateral bool
	}{
		{0, true, false},
		{1, false, true},
		{2, false, false},
		{64, false, true},
		{126, false, false},
		{127, true, true},
	} {
		borrowing, err := u.IsBorrowing(tc.id)
		require.NoError(t, err)
		require.Equal(t, tc.borrowing, borrowing, tc.id)
		collateral, err := u.IsUsingAsCollateral(tc.id)
		require.NoError(t, err)
		require.Equal(t, tc.collateral, collateral, tc.id)
	}
	require.False(t, u.IsEmpty())
	require.Equal(t, []uint16{0, 127}, u.BorrowedReserveIDs())
	require.Equal(t, []uint16{1, 64, 127}, u.CollateralReserveIDs())

	for _, id := range []uint16{128, 129, 65535} {
		borrowing, err := u.IsBorrowing(id)
		require.False(t, borrowing)
		require.ErrorIs(t, err, ErrInvalidReserveIndex)
		require.EqualError(t, err, fmt.Sprintf("aavev3: isBorrowing: reserve id %d: invalid reserve index", id))
		collateral, err := u.IsUsingAsCollateral(id)
		require.False(t, collateral)
		require.ErrorIs(t, err, ErrInvalidReserveIndex)
		require.EqualError(t, err, fmt.Sprintf("aavev3: isUsingAsCollateral: reserve id %d: invalid reserve index", id))
	}

	word.SetInt64(0)
	require.False(t, u.IsEmpty())

	var nilConfig *UserConfiguration
	for name, empty := range map[string]*UserConfiguration{"zero": NewUserConfiguration(nil), "nil data": {}, "nil": nilConfig} {
		require.True(t, empty.IsEmpty(), name)
		require.Empty(t, empty.BorrowedReserveIDs(), name)
		require.Empty(t, empty.CollateralReserveIDs(), name)
		borrowing, err := empty.IsBorrowing(127)
		require.NoError(t, err, name)
		require.False(t, borrowing, name)
	}
}

func TestConfigurationsValidateUint256Word(t *testing.T) {
	maxWord := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	twoPow256 := new(big.Int).Lsh(big.NewInt(1), 256)

	require.NoError(t, (*ReserveConfiguration)(nil).Validate())
	require.NoError(t, (&ReserveConfiguration{}).Validate())
	require.NoError(t, NewReserveConfiguration(big.NewInt(0)).Validate())
	require.NoError(t, NewReserveConfiguration(maxWord).Validate())

	negative := NewReserveConfiguration(big.NewInt(-1))
	require.True(t, negative.IsActive())
	require.Equal(t, "65535", negative.LTV().String())
	err := negative.Validate()
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.EqualError(t, err, "aavev3: reserveConfiguration: data -1: abi: integer out of range")
	err = NewReserveConfiguration(twoPow256).Validate()
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.EqualError(t, err, "aavev3: reserveConfiguration: data 115792089237316195423570985008687907853269984665640564039457584007913129639936: abi: integer out of range")

	require.NoError(t, (*UserConfiguration)(nil).Validate())
	require.NoError(t, (&UserConfiguration{}).Validate())
	require.NoError(t, NewUserConfiguration(maxWord).Validate())

	overflow := NewUserConfiguration(twoPow256)
	require.False(t, overflow.IsEmpty())
	require.Empty(t, overflow.BorrowedReserveIDs())
	require.Empty(t, overflow.CollateralReserveIDs())
	err = overflow.Validate()
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.EqualError(t, err, "aavev3: userConfiguration: data 115792089237316195423570985008687907853269984665640564039457584007913129639936: abi: integer out of range")
	err = NewUserConfiguration(big.NewInt(-1)).Validate()
	require.EqualError(t, err, "aavev3: userConfiguration: data -1: abi: integer out of range")

	edited := NewUserConfiguration(big.NewInt(1))
	require.NoError(t, edited.Validate())
	edited.Data.Neg(edited.Data)
	require.ErrorIs(t, edited.Validate(), abi.ErrIntegerOutOfRange)
}

func TestEModeBitmapBits(t *testing.T) {
	word, ok := new(big.Int).SetString("80000000000000010000000000000019", 16)
	require.True(t, ok)
	b := NewEModeBitmap(word)

	for _, tc := range []struct {
		id      uint16
		enabled bool
	}{
		{0, true},
		{1, false},
		{2, false},
		{3, true},
		{4, true},
		{63, false},
		{64, true},
		{126, false},
		{127, true},
	} {
		enabled, err := b.IsReserveEnabled(tc.id)
		require.NoError(t, err)
		require.Equal(t, tc.enabled, enabled, tc.id)
	}
	require.Equal(t, []uint16{0, 3, 4, 64, 127}, b.ReserveIDs())

	for _, id := range []uint16{128, 129, 65535} {
		enabled, err := b.IsReserveEnabled(id)
		require.False(t, enabled)
		require.ErrorIs(t, err, ErrInvalidReserveIndex)
		require.EqualError(t, err, fmt.Sprintf("aavev3: isReserveEnabled: reserve id %d: invalid reserve index", id))
	}

	word.SetInt64(0)
	require.Equal(t, []uint16{0, 3, 4, 64, 127}, b.ReserveIDs())

	var nilBitmap *EModeBitmap
	for name, empty := range map[string]*EModeBitmap{"zero": NewEModeBitmap(nil), "nil data": {}, "nil": nilBitmap} {
		require.Empty(t, empty.ReserveIDs(), name)
		require.NoError(t, empty.Validate(), name)
		enabled, err := empty.IsReserveEnabled(127)
		require.NoError(t, err, name)
		require.False(t, enabled, name)
		_, err = empty.IsReserveEnabled(128)
		require.ErrorIs(t, err, ErrInvalidReserveIndex, name)
	}
}

func TestEModeBitmapValidateUint128(t *testing.T) {
	maxWord := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 128), big.NewInt(1))
	twoPow128 := new(big.Int).Lsh(big.NewInt(1), 128)

	require.NoError(t, NewEModeBitmap(maxWord).Validate())
	require.Len(t, NewEModeBitmap(maxWord).ReserveIDs(), 128)

	overflow := NewEModeBitmap(twoPow128)
	require.Empty(t, overflow.ReserveIDs())
	err := overflow.Validate()
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.EqualError(t, err, "aavev3: eModeBitmap: data 340282366920938463463374607431768211456: abi: integer out of range")

	err = NewEModeBitmap(big.NewInt(-1)).Validate()
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.EqualError(t, err, "aavev3: eModeBitmap: data -1: abi: integer out of range")
}
