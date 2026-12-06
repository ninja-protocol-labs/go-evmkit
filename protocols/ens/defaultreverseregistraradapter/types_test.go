package defaultreverseregistraradapter

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x36f97328e843e37520cbf530e9402791c2754066")
	account := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	namer := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	require.Equal(t, &ContractRequest{Contract: contract}, NewContractRequest(contract))
	require.Equal(t, &NamerRequest{Contract: contract, Namer: namer}, NewNamerRequest(contract, namer))
	require.Equal(t, &SetNameRequest{Contract: contract, Account: account, Name: "alice.eth"}, NewSetNameRequest(contract, account, "alice.eth"))
	require.Equal(t, &AddressError{Err: ErrUnauthorizedNamer, Address: namer}, NewAddressError(ErrUnauthorizedNamer, namer))
	require.Equal(t, &HCAOwnerMismatchError{Account: account, HCAOwner: namer}, NewHCAOwnerMismatchError(account, namer))
}

func TestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x36f97328e843e37520cbf530e9402791c2754066")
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
		{"SetNameRequest nil", (*SetNameRequest)(nil), "request is nil"},
		{"SetNameRequest contract", &SetNameRequest{Account: account, Name: "alice.eth"}, "contract is nil"},
		{"SetNameRequest account", &SetNameRequest{Contract: contract, Name: "alice.eth"}, "account is nil"},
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
	require.NoError(t, NewSetNameRequest(contract, account, "alice.eth").Validate())
	require.NoError(t, NewSetNameRequest(contract, account, "").Validate())
}
