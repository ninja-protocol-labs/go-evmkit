package erc5313

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestOwnerRequestConstructorAndValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	require.Equal(t, &OwnerRequest{Contract: contract}, NewOwnerRequest(contract))
	require.NoError(t, NewOwnerRequest(contract).Validate())

	require.ErrorIs(t, NewOwnerRequest(nil).Validate(), bind.ErrInvalidRequest)
	require.EqualError(t, NewOwnerRequest(nil).Validate(), "invalid request: contract is nil")
	require.ErrorIs(t, (*OwnerRequest)(nil).Validate(), bind.ErrInvalidRequest)
	require.EqualError(t, (*OwnerRequest)(nil).Validate(), "invalid request: request is nil")
}
