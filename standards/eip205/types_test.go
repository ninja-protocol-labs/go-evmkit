package eip205

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestABIRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	node := types.MustNewHashFromHex("0xee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835")

	require.Equal(t, &ABIRequest{Contract: contract, Node: node, ContentTypes: 5}, NewABIRequest(contract, node, ContentTypeJSON|ContentTypeCBOR))
	require.NoError(t, NewABIRequest(contract, node, ContentTypeURI).Validate())
	require.NoError(t, NewABIRequest(contract, node, ^uint64(0)).Validate())

	for _, tc := range []struct {
		req  *ABIRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{NewABIRequest(nil, node, ContentTypeJSON), "invalid request: contract is nil"},
		{NewABIRequest(contract, nil, ContentTypeJSON), "invalid request: node is nil"},
		{NewABIRequest(contract, node, 0), "invalid request: contentTypes is zero"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}
}
