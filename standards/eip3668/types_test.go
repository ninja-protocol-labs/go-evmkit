package eip3668

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestCallRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	require.Equal(t, &CallRequest{Contract: contract, Data: []byte{0x01}}, NewCallRequest(contract, []byte{0x01}))
	require.NoError(t, NewCallRequest(contract, nil).Validate())

	for _, tc := range []struct {
		req  *CallRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{NewCallRequest(nil, []byte{0x01}), "invalid request: contract is nil"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}
}
