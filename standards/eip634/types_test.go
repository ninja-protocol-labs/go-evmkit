package eip634

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestTextRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	node := types.MustNewHashFromHex("0xee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835")

	require.Equal(t, &TextRequest{Contract: contract, Node: node, Key: "url"}, NewTextRequest(contract, node, "url"))
	require.NoError(t, NewTextRequest(contract, node, "url").Validate())
	require.NoError(t, NewTextRequest(contract, node, "").Validate())

	for _, tc := range []struct {
		req  *TextRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{NewTextRequest(nil, node, "url"), "invalid request: contract is nil"},
		{NewTextRequest(contract, nil, "url"), "invalid request: node is nil"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}
}
