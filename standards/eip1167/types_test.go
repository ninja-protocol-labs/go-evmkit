package eip1167

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestGetCloneRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	var nilRequest *GetCloneRequest

	require.Equal(t, &GetCloneRequest{Contract: contract}, NewGetCloneRequest(contract))
	require.NoError(t, NewGetCloneRequest(contract).Validate())

	err := nilRequest.Validate()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "invalid request: request is nil")
	err = NewGetCloneRequest(nil).Validate()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "invalid request: contract is nil")
}

func TestNewClone(t *testing.T) {
	implementation := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	require.Equal(t, &Clone{Implementation: implementation, Args: []byte{0x01}}, NewClone(implementation, []byte{0x01}))
}
