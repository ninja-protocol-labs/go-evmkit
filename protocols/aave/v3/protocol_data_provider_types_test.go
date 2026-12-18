package v3

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestDataProviderRequests(t *testing.T) {
	dp := types.MustNewAddressFromHex("0xBc9f5b7E248451CdD7cA54e717a2BFe1F32b566b")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	r := NewDataProviderRequest(dp)
	require.Equal(t, dp, r.Contract)
	require.NoError(t, r.Validate())
	a := NewDataProviderAssetRequest(dp, weth)
	require.Equal(t, dp, a.Contract)
	require.Equal(t, weth, a.Asset)
	require.NoError(t, a.Validate())
	u := NewGetUserReserveDataRequest(dp, weth, user)
	require.Equal(t, dp, u.Contract)
	require.Equal(t, weth, u.Asset)
	require.Equal(t, user, u.User)
	require.NoError(t, u.Validate())

	var nilReq *DataProviderRequest
	var nilAsset *DataProviderAssetRequest
	var nilUser *GetUserReserveDataRequest
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"nil request", nilReq.Validate(), "invalid request: request is nil"},
		{"nil contract", NewDataProviderRequest(nil).Validate(), "invalid request: contract is nil"},
		{"nil asset request", nilAsset.Validate(), "invalid request: request is nil"},
		{"asset nil contract", NewDataProviderAssetRequest(nil, weth).Validate(), "invalid request: contract is nil"},
		{"nil asset", NewDataProviderAssetRequest(dp, nil).Validate(), "invalid request: asset is nil"},
		{"nil user request", nilUser.Validate(), "invalid request: request is nil"},
		{"user nil contract", NewGetUserReserveDataRequest(nil, weth, user).Validate(), "invalid request: contract is nil"},
		{"user nil asset", NewGetUserReserveDataRequest(dp, nil, user).Validate(), "invalid request: asset is nil"},
		{"nil user", NewGetUserReserveDataRequest(dp, weth, nil).Validate(), "invalid request: user is nil"},
	} {
		require.EqualError(t, tc.err, tc.want, tc.name)
	}
}
