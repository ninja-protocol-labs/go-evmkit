package v3

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestATokenRequests(t *testing.T) {
	aToken := types.MustNewAddressFromHex("0x96e32dE4B1d1617B8c2AE13a88B9cC287239b13f")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	r := NewATokenRequest(aToken)
	require.Equal(t, aToken, r.Contract)
	require.NoError(t, r.Validate())
	u := NewATokenUserRequest(aToken, user)
	require.Equal(t, aToken, u.Contract)
	require.Equal(t, user, u.User)
	require.NoError(t, u.Validate())

	var nilReq *ATokenRequest
	var nilUser *ATokenUserRequest
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"nil request", nilReq.Validate(), "invalid request: request is nil"},
		{"nil contract", NewATokenRequest(nil).Validate(), "invalid request: contract is nil"},
		{"nil user request", nilUser.Validate(), "invalid request: request is nil"},
		{"user nil contract", NewATokenUserRequest(nil, user).Validate(), "invalid request: contract is nil"},
		{"nil user", NewATokenUserRequest(aToken, nil).Validate(), "invalid request: user is nil"},
	} {
		require.EqualError(t, tc.err, tc.want, tc.name)
	}
}
