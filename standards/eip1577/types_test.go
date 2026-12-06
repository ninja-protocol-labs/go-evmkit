package eip1577

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestContenthashRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	node := types.MustNewHashFromHex("0xee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835")

	require.Equal(t, &ContenthashRequest{Contract: contract, Node: node}, NewContenthashRequest(contract, node))
	require.NoError(t, NewContenthashRequest(contract, node).Validate())

	for _, tc := range []struct {
		req  *ContenthashRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{NewContenthashRequest(nil, node), "invalid request: contract is nil"},
		{NewContenthashRequest(contract, nil), "invalid request: node is nil"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}
}
