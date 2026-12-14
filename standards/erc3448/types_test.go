package erc3448

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestGetMetaProxyRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	var nilRequest *GetMetaProxyRequest

	require.Equal(t, &GetMetaProxyRequest{Contract: contract}, NewGetMetaProxyRequest(contract))
	require.NoError(t, NewGetMetaProxyRequest(contract).Validate())

	err := nilRequest.Validate()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "invalid request: request is nil")
	err = NewGetMetaProxyRequest(nil).Validate()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "invalid request: contract is nil")
}

func TestNewMetaProxy(t *testing.T) {
	target := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	require.Equal(t, &MetaProxy{Target: target, Metadata: []byte{0x01}}, NewMetaProxy(target, []byte{0x01}))
}
