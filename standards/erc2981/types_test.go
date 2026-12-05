package erc2981

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestNewRoyaltyInfoRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	id := big.NewInt(7)
	price := big.NewInt(1000)
	require.Equal(t, &RoyaltyInfoRequest{Contract: contract, TokenID: id, SalePrice: price}, NewRoyaltyInfoRequest(contract, id, price))
}

func TestRoyaltyInfoRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	one := big.NewInt(1)
	zero := big.NewInt(0)
	neg := big.NewInt(-1)

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"nil request", (*RoyaltyInfoRequest)(nil).Validate(), "invalid request: request is nil"},
		{"nil contract", NewRoyaltyInfoRequest(nil, one, one).Validate(), "invalid request: contract is nil"},
		{"nil token id", NewRoyaltyInfoRequest(contract, nil, one).Validate(), "invalid request: token id is nil"},
		{"negative token id", NewRoyaltyInfoRequest(contract, neg, one).Validate(), "invalid request: token id is negative"},
		{"nil sale price", NewRoyaltyInfoRequest(contract, one, nil).Validate(), "invalid request: sale price is nil"},
		{"negative sale price", NewRoyaltyInfoRequest(contract, one, neg).Validate(), "invalid request: sale price is negative"},
		{"zero id and price", NewRoyaltyInfoRequest(contract, zero, zero).Validate(), ""},
	} {
		if tc.want == "" {
			require.NoError(t, tc.err, tc.name)
			continue
		}
		require.ErrorIs(t, tc.err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, tc.err, tc.want, tc.name)
	}
}
