package ethrenewerv1

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xf2ece44980778966b8a0fccb3a9e339440f6e045")
	addr := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	require.Equal(t, &SyncWrapperRequest{Contract: contract, Labels: []string{"test"}}, NewSyncWrapperRequest(contract, []string{"test"}))
	require.Equal(t, &SetRentPriceOracleRequest{Contract: contract, Oracle: addr}, NewSetRentPriceOracleRequest(contract, addr))
	require.Equal(t, &SetRegistrarResolverRequest{Contract: contract, Resolver: addr}, NewSetRegistrarResolverRequest(contract, addr))
	require.Equal(t, &TransferRegistrarOwnershipRequest{Contract: contract, NewOwner: addr}, NewTransferRegistrarOwnershipRequest(contract, addr))
}

func TestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xf2ece44980778966b8a0fccb3a9e339440f6e045")
	addr := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	tests := []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"SyncWrapperRequest nil", (*SyncWrapperRequest)(nil), "request is nil"},
		{"SyncWrapperRequest contract", &SyncWrapperRequest{Labels: []string{"test"}}, "contract is nil"},
		{"SetRentPriceOracleRequest nil", (*SetRentPriceOracleRequest)(nil), "request is nil"},
		{"SetRentPriceOracleRequest contract", &SetRentPriceOracleRequest{Oracle: addr}, "contract is nil"},
		{"SetRentPriceOracleRequest oracle", &SetRentPriceOracleRequest{Contract: contract}, "oracle is nil"},
		{"SetRegistrarResolverRequest nil", (*SetRegistrarResolverRequest)(nil), "request is nil"},
		{"SetRegistrarResolverRequest contract", &SetRegistrarResolverRequest{Resolver: addr}, "contract is nil"},
		{"SetRegistrarResolverRequest resolver", &SetRegistrarResolverRequest{Contract: contract}, "resolver is nil"},
		{"TransferRegistrarOwnershipRequest nil", (*TransferRegistrarOwnershipRequest)(nil), "request is nil"},
		{"TransferRegistrarOwnershipRequest contract", &TransferRegistrarOwnershipRequest{NewOwner: addr}, "contract is nil"},
		{"TransferRegistrarOwnershipRequest owner", &TransferRegistrarOwnershipRequest{Contract: contract}, "new owner is nil"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, "invalid request: "+tc.want)
		})
	}

	require.NoError(t, NewSyncWrapperRequest(contract, nil).Validate())
	require.NoError(t, NewSetRentPriceOracleRequest(contract, addr).Validate())
	require.NoError(t, NewSetRegistrarResolverRequest(contract, addr).Validate())
	require.NoError(t, NewTransferRegistrarOwnershipRequest(contract, addr).Validate())
}
