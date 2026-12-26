package v4

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestOracleRequests(t *testing.T) {
	oracle := types.MustNewAddressFromHex("0x5Ae9b4b1C6BE4f0D0e1A7aB6a9fA1F2E3C4D5e6F")
	id := big.NewInt(7)
	ids := []*big.Int{big.NewInt(0), big.NewInt(1), id}

	r := NewOracleRequest(oracle)
	require.Equal(t, oracle, r.Contract)
	require.NoError(t, r.Validate())
	rr := NewOracleReserveRequest(oracle, id)
	require.Equal(t, id, rr.ReserveID)
	require.NoError(t, rr.Validate())
	pr := NewGetReservesPricesRequest(oracle, ids)
	require.Equal(t, ids, pr.ReserveIDs)
	require.NoError(t, pr.Validate())
	require.NoError(t, NewGetReservesPricesRequest(oracle, nil).Validate())

	wide := new(big.Int).Lsh(big.NewInt(1), 256)
	negative := big.NewInt(-1)
	var nilReq *OracleRequest
	var nilReserve *OracleReserveRequest
	var nilPrices *GetReservesPricesRequest
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"nil request", nilReq.Validate(), "invalid request: request is nil"},
		{"nil contract", NewOracleRequest(nil).Validate(), "invalid request: contract is nil"},
		{"reserve nil request", nilReserve.Validate(), "invalid request: request is nil"},
		{"reserve nil contract", NewOracleReserveRequest(nil, id).Validate(), "invalid request: contract is nil"},
		{"reserve nil id", NewOracleReserveRequest(oracle, nil).Validate(), "invalid request: reserveId is nil"},
		{"reserve negative id", NewOracleReserveRequest(oracle, negative).Validate(), "invalid request: reserveId is out of uint256 range"},
		{"reserve wide id", NewOracleReserveRequest(oracle, wide).Validate(), "invalid request: reserveId is out of uint256 range"},
		{"prices nil request", nilPrices.Validate(), "invalid request: request is nil"},
		{"prices nil contract", NewGetReservesPricesRequest(nil, ids).Validate(), "invalid request: contract is nil"},
		{"prices nil id", NewGetReservesPricesRequest(oracle, []*big.Int{id, nil}).Validate(), "invalid request: reserveIds[1] is nil"},
		{"prices negative id", NewGetReservesPricesRequest(oracle, []*big.Int{negative}).Validate(), "invalid request: reserveIds[0] is out of uint256 range"},
		{"prices wide id", NewGetReservesPricesRequest(oracle, []*big.Int{id, id, wide}).Validate(), "invalid request: reserveIds[2] is out of uint256 range"},
	} {
		require.EqualError(t, tc.err, tc.want, tc.name)
	}
}
