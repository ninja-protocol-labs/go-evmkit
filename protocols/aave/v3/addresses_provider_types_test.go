package v3

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestAddressesProviderRequest(t *testing.T) {
	provider := types.MustNewAddressFromHex("0xE4C23309117Aa30342BFaae6c95c6478e0A4Ad00")

	r := NewAddressesProviderRequest(provider)
	require.Equal(t, provider, r.Contract)
	require.NoError(t, r.Validate())

	var nilReq *AddressesProviderRequest
	require.EqualError(t, nilReq.Validate(), "invalid request: request is nil")
	require.EqualError(t, NewAddressesProviderRequest(nil).Validate(), "invalid request: contract is nil")
}

func TestGetAddressRequest(t *testing.T) {
	provider := types.MustNewAddressFromHex("0xE4C23309117Aa30342BFaae6c95c6478e0A4Ad00")
	id, err := AddressID("POOL")
	require.NoError(t, err)

	r := NewGetAddressRequest(provider, id)
	require.Equal(t, provider, r.Contract)
	require.Equal(t, id, r.ID)
	require.NoError(t, r.Validate())

	for _, tc := range []struct {
		name string
		req  *GetAddressRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"nil contract", NewGetAddressRequest(nil, id), "invalid request: contract is nil"},
		{"nil id", NewGetAddressRequest(provider, nil), "invalid request: id is nil"},
	} {
		require.EqualError(t, tc.req.Validate(), tc.want, tc.name)
	}
}

func TestGetAddressesProviderRequest(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")

	r := NewGetAddressesProviderRequest(pool)
	require.Equal(t, pool, r.Contract)
	require.NoError(t, r.Validate())

	var nilReq *GetAddressesProviderRequest
	require.EqualError(t, nilReq.Validate(), "invalid request: request is nil")
	require.EqualError(t, NewGetAddressesProviderRequest(nil).Validate(), "invalid request: contract is nil")
}
