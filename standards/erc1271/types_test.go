package erc1271

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestNewIsValidSignatureRequest(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	require.Equal(t, &IsValidSignatureRequest{Account: account, Hash: [32]byte{0x01}, Signature: []byte{0x02}}, NewIsValidSignatureRequest(account, [32]byte{0x01}, []byte{0x02}))
}

func TestIsValidSignatureRequestValidate(t *testing.T) {
	for _, tc := range []struct {
		name string
		req  *IsValidSignatureRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"nil account", NewIsValidSignatureRequest(nil, [32]byte{}, []byte{0x01}), "invalid request: account is nil"},
		{"empty signature", NewIsValidSignatureRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), [32]byte{}, nil), ""},
		{"zero address", NewIsValidSignatureRequest(types.ZeroAddress(), [32]byte{0x01}, []byte{0x01}), ""},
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
