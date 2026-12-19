package v3

import (
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestUiPoolDataProviderRequest(t *testing.T) {
	ui := types.MustNewAddressFromHex("0x3cB7B00B6C09B71998124196691e8bF2694De863")

	r := NewUiPoolDataProviderRequest(ui)
	require.Equal(t, ui, r.Contract)
	require.NoError(t, r.Validate())

	for _, tc := range []struct {
		name string
		req  *UiPoolDataProviderRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"nil contract", NewUiPoolDataProviderRequest(nil), "invalid request: contract is nil"},
	} {
		require.EqualError(t, tc.req.Validate(), tc.want, tc.name)
	}
}

func TestUiMarketRequest(t *testing.T) {
	ui := types.MustNewAddressFromHex("0x3cB7B00B6C09B71998124196691e8bF2694De863")
	provider := types.MustNewAddressFromHex("0xE4C23309117Aa30342BFaae6c95c6478e0A4Ad00")

	r := NewUiMarketRequest(ui, provider)
	require.Equal(t, ui, r.Contract)
	require.Equal(t, provider, r.Provider)
	require.NoError(t, r.Validate())
	require.NoError(t, NewUiMarketRequest(types.ZeroAddress(), types.ZeroAddress()).Validate())

	for _, tc := range []struct {
		name string
		req  *UiMarketRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"nil contract", NewUiMarketRequest(nil, provider), "invalid request: contract is nil"},
		{"nil provider", NewUiMarketRequest(ui, nil), "invalid request: provider is nil"},
	} {
		require.EqualError(t, tc.req.Validate(), tc.want, tc.name)
	}
}

func TestUiUserReservesRequest(t *testing.T) {
	ui := types.MustNewAddressFromHex("0x3cB7B00B6C09B71998124196691e8bF2694De863")
	provider := types.MustNewAddressFromHex("0xE4C23309117Aa30342BFaae6c95c6478e0A4Ad00")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	r := NewUiUserReservesRequest(ui, provider, user)
	require.Equal(t, ui, r.Contract)
	require.Equal(t, provider, r.Provider)
	require.Equal(t, user, r.User)
	require.NoError(t, r.Validate())
	require.NoError(t, NewUiUserReservesRequest(ui, provider, types.ZeroAddress()).Validate())

	for _, tc := range []struct {
		name string
		req  *UiUserReservesRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"nil contract", NewUiUserReservesRequest(nil, provider, user), "invalid request: contract is nil"},
		{"nil provider", NewUiUserReservesRequest(ui, nil, user), "invalid request: provider is nil"},
		{"nil user", NewUiUserReservesRequest(ui, provider, nil), "invalid request: user is nil"},
	} {
		require.EqualError(t, tc.req.Validate(), tc.want, tc.name)
	}
}

func TestNewUiPoolDataProviderResults(t *testing.T) {
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")

	user := NewUiUserReserveData(weth, big.NewInt(1000), true, big.NewInt(7))
	require.Equal(t, "&{0x4200000000000000000000000000000000000006 1000 true 7}", fmt.Sprint(user))
	users := NewUiUserReservesData([]UiUserReserveData{*user}, 2)
	require.Equal(t, "&{[{0x4200000000000000000000000000000000000006 1000 true 7}] 2}", fmt.Sprint(users))

	base := NewUiBaseCurrencyInfo(big.NewInt(100_000_000), big.NewInt(100_000_000), big.NewInt(-1), 8)
	require.Equal(t, "&{100000000 100000000 -1 8}", fmt.Sprint(base))
	reserves := NewUiReservesData(nil, *base)
	require.Empty(t, reserves.Reserves)
	require.Equal(t, "{100000000 100000000 -1 8}", fmt.Sprint(reserves.BaseCurrency))

	category := NewEModeCategory(9300, 9500, 10250, NewEModeBitmap(big.NewInt(24)), true, "ETH correlated", NewEModeBitmap(big.NewInt(8)), NewEModeBitmap(nil))
	mode := NewUiEMode(1, *category)
	require.Equal(t, uint8(1), mode.ID)
	require.Equal(t, "ETH correlated", mode.EMode.Label)
	require.True(t, mode.EMode.Isolated)
	require.Equal(t, []uint16{3, 4}, mode.EMode.CollateralBitmap.ReserveIDs())
	require.Equal(t, []uint16{3}, mode.EMode.BorrowableBitmap.ReserveIDs())
	require.Empty(t, mode.EMode.LtvzeroBitmap.ReserveIDs())

	r := NewUiAggregatedReserveData(weth, "Wrapped Ether", "WETH", big.NewInt(18), big.NewInt(8350), big.NewInt(8500), big.NewInt(10500), big.NewInt(1500), true, true, true, false,
		big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4), 1_767_225_600, weth, weth, weth, big.NewInt(5), big.NewInt(6), big.NewInt(7), weth,
		big.NewInt(8), big.NewInt(9), big.NewInt(10), big.NewInt(11), false, false, big.NewInt(12), big.NewInt(0), true, big.NewInt(0), big.NewInt(0), big.NewInt(1200), big.NewInt(2000), false, big.NewInt(13), big.NewInt(14))
	require.Equal(t, "WETH", r.Symbol)
	require.Equal(t, uint64(1_767_225_600), r.LastUpdateTimestamp)
	require.Equal(t, "14", r.Deficit.String())
	require.Equal(t, "13", r.VirtualUnderlyingBalance.String())
	require.Equal(t, "2000", r.SupplyCap.String())
}
