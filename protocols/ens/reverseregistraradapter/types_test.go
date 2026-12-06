package reverseregistraradapter

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x56bce5e727faa9d237341bb5b9e8a03d5919779d")
	account := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	namer := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	resolver := types.MustNewAddressFromHex("0xE99638b40E4Fff0129D56f03b55b6bbC4BBE49b5")

	require.Equal(t, &ContractRequest{Contract: contract}, NewContractRequest(contract))
	require.Equal(t, &NamerRequest{Contract: contract, Namer: namer}, NewNamerRequest(contract, namer))
	require.Equal(t, &ClaimRequest{Contract: contract, Account: account, Resolver: resolver}, NewClaimRequest(contract, account, resolver))
	require.Equal(t, &AddressError{Err: ErrUnauthorizedNamer, Address: namer}, NewAddressError(ErrUnauthorizedNamer, namer))
	require.Equal(t, &HCAOwnerMismatchError{Account: account, HCAOwner: namer}, NewHCAOwnerMismatchError(account, namer))
}

func TestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x56bce5e727faa9d237341bb5b9e8a03d5919779d")
	account := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")

	tests := []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"ContractRequest nil", (*ContractRequest)(nil), "request is nil"},
		{"ContractRequest contract", &ContractRequest{}, "contract is nil"},
		{"NamerRequest nil", (*NamerRequest)(nil), "request is nil"},
		{"NamerRequest contract", &NamerRequest{Namer: account}, "contract is nil"},
		{"NamerRequest namer", &NamerRequest{Contract: contract}, "namer is nil"},
		{"ClaimRequest nil", (*ClaimRequest)(nil), "request is nil"},
		{"ClaimRequest contract", &ClaimRequest{Account: account, Resolver: account}, "contract is nil"},
		{"ClaimRequest account", &ClaimRequest{Contract: contract, Resolver: account}, "account is nil"},
		{"ClaimRequest resolver", &ClaimRequest{Contract: contract, Account: account}, "resolver is nil"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, "invalid request: "+tc.want)
		})
	}

	require.NoError(t, NewContractRequest(contract).Validate())
	require.NoError(t, NewNamerRequest(contract, account).Validate())
	require.NoError(t, NewClaimRequest(contract, account, account).Validate())
}
