package l2reverseregistrar

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestRequestAndEventConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x00000BeEF055f7934784D6d81b6BC86665630dbA")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	owned := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	coinTypes := []*big.Int{big.NewInt(2147568180)}
	signature := make([]byte, 65)

	require.Equal(t, &ContractRequest{Contract: contract}, NewContractRequest(contract))
	require.Equal(t, &AddrRequest{Contract: contract, Addr: addr}, NewAddrRequest(contract, addr))
	require.Equal(t, &SetNameRequest{Contract: contract, Name: "evmkit.eth"}, NewSetNameRequest(contract, "evmkit.eth"))
	require.Equal(t, &SetNameForAddrRequest{Contract: contract, Addr: addr, Name: "evmkit.eth"}, NewSetNameForAddrRequest(contract, addr, "evmkit.eth"))
	require.Equal(t, &SetNameForAddrWithSignatureRequest{Contract: contract, Addr: addr, SignatureExpiry: 1700000000, Name: "evmkit.eth", CoinTypes: coinTypes, Signature: signature}, NewSetNameForAddrWithSignatureRequest(contract, addr, 1700000000, "evmkit.eth", coinTypes, signature))
	require.Equal(t, &SetNameForOwnableWithSignatureRequest{Contract: contract, ContractAddr: owned, Owner: addr, SignatureExpiry: 1700000000, Name: "evmkit.eth", CoinTypes: coinTypes, Signature: signature}, NewSetNameForOwnableWithSignatureRequest(contract, owned, addr, 1700000000, "evmkit.eth", coinTypes, signature))
	require.Equal(t, &NameForAddrChangedEvent{Contract: contract, Addr: addr, Name: "evmkit.eth"}, NewNameForAddrChangedEvent(contract, addr, "evmkit.eth"))
}

func TestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x00000BeEF055f7934784D6d81b6BC86665630dbA")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	coinTypes := []*big.Int{big.NewInt(2147568180)}
	signature := make([]byte, 65)
	huge := new(big.Int).Lsh(big.NewInt(1), 256)

	tests := []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"ContractRequest nil", (*ContractRequest)(nil), "request is nil"},
		{"ContractRequest contract", &ContractRequest{}, "contract is nil"},
		{"AddrRequest nil", (*AddrRequest)(nil), "request is nil"},
		{"AddrRequest contract", &AddrRequest{Addr: addr}, "contract is nil"},
		{"AddrRequest addr", &AddrRequest{Contract: contract}, "addr is nil"},
		{"SetNameRequest nil", (*SetNameRequest)(nil), "request is nil"},
		{"SetNameRequest contract", &SetNameRequest{Name: "x"}, "contract is nil"},
		{"SetNameForAddrRequest nil", (*SetNameForAddrRequest)(nil), "request is nil"},
		{"SetNameForAddrRequest contract", &SetNameForAddrRequest{Addr: addr}, "contract is nil"},
		{"SetNameForAddrRequest addr", &SetNameForAddrRequest{Contract: contract}, "addr is nil"},
		{"SetNameForAddrWithSignatureRequest nil", (*SetNameForAddrWithSignatureRequest)(nil), "request is nil"},
		{"SetNameForAddrWithSignatureRequest contract", &SetNameForAddrWithSignatureRequest{Addr: addr, Signature: signature}, "contract is nil"},
		{"SetNameForAddrWithSignatureRequest addr", &SetNameForAddrWithSignatureRequest{Contract: contract, Signature: signature}, "addr is nil"},
		{"SetNameForAddrWithSignatureRequest nil coin types", &SetNameForAddrWithSignatureRequest{Contract: contract, Addr: addr, Signature: signature}, "coinTypes is empty"},
		{"SetNameForAddrWithSignatureRequest empty coin types", &SetNameForAddrWithSignatureRequest{Contract: contract, Addr: addr, CoinTypes: []*big.Int{}, Signature: signature}, "coinTypes is empty"},
		{"SetNameForAddrWithSignatureRequest nil coin type", &SetNameForAddrWithSignatureRequest{Contract: contract, Addr: addr, CoinTypes: []*big.Int{coinTypes[0], nil}, Signature: signature}, "coinTypes[1] is not a uint256"},
		{"SetNameForAddrWithSignatureRequest negative coin type", &SetNameForAddrWithSignatureRequest{Contract: contract, Addr: addr, CoinTypes: []*big.Int{big.NewInt(-1)}, Signature: signature}, "coinTypes[0] is not a uint256"},
		{"SetNameForAddrWithSignatureRequest huge coin type", &SetNameForAddrWithSignatureRequest{Contract: contract, Addr: addr, CoinTypes: []*big.Int{huge}, Signature: signature}, "coinTypes[0] is not a uint256"},
		{"SetNameForAddrWithSignatureRequest empty signature", &SetNameForAddrWithSignatureRequest{Contract: contract, Addr: addr, CoinTypes: coinTypes}, "signature is shorter than 32 bytes"},
		{"SetNameForAddrWithSignatureRequest short signature", &SetNameForAddrWithSignatureRequest{Contract: contract, Addr: addr, CoinTypes: coinTypes, Signature: make([]byte, 31)}, "signature is shorter than 32 bytes"},
		{"SetNameForOwnableWithSignatureRequest nil", (*SetNameForOwnableWithSignatureRequest)(nil), "request is nil"},
		{"SetNameForOwnableWithSignatureRequest contract", &SetNameForOwnableWithSignatureRequest{ContractAddr: addr, Owner: addr, Signature: signature}, "contract is nil"},
		{"SetNameForOwnableWithSignatureRequest contractAddr", &SetNameForOwnableWithSignatureRequest{Contract: contract, Owner: addr, Signature: signature}, "contractAddr is nil"},
		{"SetNameForOwnableWithSignatureRequest owner", &SetNameForOwnableWithSignatureRequest{Contract: contract, ContractAddr: addr, Signature: signature}, "owner is nil"},
		{"SetNameForOwnableWithSignatureRequest nil coin types", &SetNameForOwnableWithSignatureRequest{Contract: contract, ContractAddr: addr, Owner: addr, Signature: signature}, "coinTypes is empty"},
		{"SetNameForOwnableWithSignatureRequest empty coin types", &SetNameForOwnableWithSignatureRequest{Contract: contract, ContractAddr: addr, Owner: addr, CoinTypes: []*big.Int{}, Signature: signature}, "coinTypes is empty"},
		{"SetNameForOwnableWithSignatureRequest nil coin type", &SetNameForOwnableWithSignatureRequest{Contract: contract, ContractAddr: addr, Owner: addr, CoinTypes: []*big.Int{nil}, Signature: signature}, "coinTypes[0] is not a uint256"},
		{"SetNameForOwnableWithSignatureRequest short signature", &SetNameForOwnableWithSignatureRequest{Contract: contract, ContractAddr: addr, Owner: addr, CoinTypes: coinTypes, Signature: make([]byte, 31)}, "signature is shorter than 32 bytes"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, "invalid request: "+tc.want)
		})
	}

	require.NoError(t, NewContractRequest(contract).Validate())
	require.NoError(t, NewAddrRequest(contract, addr).Validate())
	require.NoError(t, NewSetNameRequest(contract, "").Validate())
	require.NoError(t, NewSetNameForAddrRequest(contract, addr, "").Validate())
	require.NoError(t, NewSetNameForAddrWithSignatureRequest(contract, addr, 0, "", coinTypes, make([]byte, 32)).Validate())
	require.NoError(t, NewSetNameForOwnableWithSignatureRequest(contract, addr, addr, 0, "", coinTypes, make([]byte, 32)).Validate())
}
