package erc7598

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc3009"
)

func TestConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	a := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	nonce := types.MustNewHashFromHex("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	signature := []byte{0x01, 0x02, 0x03}
	transfer := erc3009.NewTransferWithAuthorization(a, a, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce)
	receive := erc3009.NewReceiveWithAuthorization(a, a, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce)
	cancel := erc3009.NewCancelAuthorization(a, nonce)

	require.Equal(t, &TransferWithAuthorizationTypehashRequest{Contract: contract}, NewTransferWithAuthorizationTypehashRequest(contract))
	require.Equal(t, &ReceiveWithAuthorizationTypehashRequest{Contract: contract}, NewReceiveWithAuthorizationTypehashRequest(contract))
	require.Equal(t, &CancelAuthorizationTypehashRequest{Contract: contract}, NewCancelAuthorizationTypehashRequest(contract))
	require.Equal(t, &TransferWithSignatureRequest{Contract: contract, Authorization: transfer, Signature: signature}, NewTransferWithSignatureRequest(contract, transfer, signature))
	require.Equal(t, &ReceiveWithSignatureRequest{Contract: contract, Authorization: receive, Signature: signature}, NewReceiveWithSignatureRequest(contract, receive, signature))
	require.Equal(t, &CancelWithSignatureRequest{Contract: contract, Authorization: cancel, Signature: signature}, NewCancelWithSignatureRequest(contract, cancel, signature))
}

func TestRequestsValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	a := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	nonce := types.MustNewHashFromHex("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	signature := []byte{0x01}
	transfer := erc3009.NewTransferWithAuthorization(a, a, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce)
	receive := erc3009.NewReceiveWithAuthorization(a, a, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce)
	cancel := erc3009.NewCancelAuthorization(a, nonce)

	for _, tc := range []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"transfer typehash nil", (*TransferWithAuthorizationTypehashRequest)(nil), "invalid request: request is nil"},
		{"transfer typehash nil contract", NewTransferWithAuthorizationTypehashRequest(nil), "invalid request: contract is nil"},
		{"transfer typehash valid", NewTransferWithAuthorizationTypehashRequest(contract), ""},
		{"receive typehash nil", (*ReceiveWithAuthorizationTypehashRequest)(nil), "invalid request: request is nil"},
		{"receive typehash nil contract", NewReceiveWithAuthorizationTypehashRequest(nil), "invalid request: contract is nil"},
		{"receive typehash valid", NewReceiveWithAuthorizationTypehashRequest(contract), ""},
		{"cancel typehash nil", (*CancelAuthorizationTypehashRequest)(nil), "invalid request: request is nil"},
		{"cancel typehash nil contract", NewCancelAuthorizationTypehashRequest(nil), "invalid request: contract is nil"},
		{"cancel typehash valid", NewCancelAuthorizationTypehashRequest(contract), ""},
		{"transfer nil", (*TransferWithSignatureRequest)(nil), "invalid request: request is nil"},
		{"transfer nil contract", NewTransferWithSignatureRequest(nil, transfer, signature), "invalid request: contract is nil"},
		{"transfer nil authorization", NewTransferWithSignatureRequest(contract, nil, signature), "invalid request: authorization is nil"},
		{"transfer invalid authorization", NewTransferWithSignatureRequest(contract, erc3009.NewTransferWithAuthorization(a, nil, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce), signature), "invalid request: to is nil"},
		{"transfer nil signature", NewTransferWithSignatureRequest(contract, transfer, nil), "invalid request: signature is empty"},
		{"transfer empty signature", NewTransferWithSignatureRequest(contract, transfer, []byte{}), "invalid request: signature is empty"},
		{"transfer one byte signature", NewTransferWithSignatureRequest(contract, transfer, signature), ""},
		{"receive nil", (*ReceiveWithSignatureRequest)(nil), "invalid request: request is nil"},
		{"receive nil contract", NewReceiveWithSignatureRequest(nil, receive, signature), "invalid request: contract is nil"},
		{"receive nil authorization", NewReceiveWithSignatureRequest(contract, nil, signature), "invalid request: authorization is nil"},
		{"receive invalid authorization", NewReceiveWithSignatureRequest(contract, erc3009.NewReceiveWithAuthorization(a, a, big.NewInt(1), big.NewInt(3), big.NewInt(1), nonce), signature), "invalid request: validAfter 3 is not before validBefore 1"},
		{"receive nil signature", NewReceiveWithSignatureRequest(contract, receive, nil), "invalid request: signature is empty"},
		{"receive empty signature", NewReceiveWithSignatureRequest(contract, receive, []byte{}), "invalid request: signature is empty"},
		{"receive valid", NewReceiveWithSignatureRequest(contract, receive, signature), ""},
		{"cancel nil", (*CancelWithSignatureRequest)(nil), "invalid request: request is nil"},
		{"cancel nil contract", NewCancelWithSignatureRequest(nil, cancel, signature), "invalid request: contract is nil"},
		{"cancel nil authorization", NewCancelWithSignatureRequest(contract, nil, signature), "invalid request: authorization is nil"},
		{"cancel invalid authorization", NewCancelWithSignatureRequest(contract, erc3009.NewCancelAuthorization(nil, nonce), signature), "invalid request: authorizer is nil"},
		{"cancel nil signature", NewCancelWithSignatureRequest(contract, cancel, nil), "invalid request: signature is empty"},
		{"cancel empty signature", NewCancelWithSignatureRequest(contract, cancel, []byte{}), "invalid request: signature is empty"},
		{"cancel valid", NewCancelWithSignatureRequest(contract, cancel, signature), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}
