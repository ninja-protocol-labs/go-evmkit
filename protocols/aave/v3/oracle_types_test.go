package v3

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestOracleRequests(t *testing.T) {
	oracle := types.MustNewAddressFromHex("0x2Da88497588bf89281816106C7259e31AF45a663")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")

	r := NewOracleRequest(oracle)
	require.Equal(t, oracle, r.Contract)
	require.NoError(t, r.Validate())
	a := NewOracleAssetRequest(oracle, weth)
	require.Equal(t, oracle, a.Contract)
	require.Equal(t, weth, a.Asset)
	require.NoError(t, a.Validate())
	p := NewGetAssetsPricesRequest(oracle, []*types.Address{weth})
	require.Equal(t, oracle, p.Contract)
	require.Equal(t, []*types.Address{weth}, p.Assets)
	require.NoError(t, p.Validate())
	require.NoError(t, NewGetAssetsPricesRequest(oracle, nil).Validate())

	var nilReq *OracleRequest
	var nilAsset *OracleAssetRequest
	var nilPrices *GetAssetsPricesRequest
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"nil request", nilReq.Validate(), "invalid request: request is nil"},
		{"nil contract", NewOracleRequest(nil).Validate(), "invalid request: contract is nil"},
		{"nil asset request", nilAsset.Validate(), "invalid request: request is nil"},
		{"asset nil contract", NewOracleAssetRequest(nil, weth).Validate(), "invalid request: contract is nil"},
		{"nil asset", NewOracleAssetRequest(oracle, nil).Validate(), "invalid request: asset is nil"},
		{"nil prices request", nilPrices.Validate(), "invalid request: request is nil"},
		{"prices nil contract", NewGetAssetsPricesRequest(nil, nil).Validate(), "invalid request: contract is nil"},
		{"nil assets entry", NewGetAssetsPricesRequest(oracle, []*types.Address{weth, nil}).Validate(), "invalid request: assets[1] is nil"},
	} {
		require.EqualError(t, tc.err, tc.want, tc.name)
	}
}
