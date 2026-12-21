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
		{"negative token id", NewRoyaltyInfoRequest(contract, neg, one).Validate(), "invalid request: token id is out of uint256 range"},
		{"nil sale price", NewRoyaltyInfoRequest(contract, one, nil).Validate(), "invalid request: sale price is nil"},
		{"negative sale price", NewRoyaltyInfoRequest(contract, one, neg).Validate(), "invalid request: sale price is out of uint256 range"},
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

func TestRequestsRejectOutOfRangeAmounts(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	one := big.NewInt(1)
	top := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	over := new(big.Int).Lsh(big.NewInt(1), 256)

	for _, tc := range []struct {
		msg   string
		build func(x *big.Int) interface{ Validate() error }
	}{
		{"invalid request: token id is out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewRoyaltyInfoRequest(contract, x, one) }},
		{"invalid request: sale price is out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewRoyaltyInfoRequest(contract, one, x) }},
	} {
		for _, x := range []*big.Int{big.NewInt(-1), over} {
			r := tc.build(x)
			err := r.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest, "%T %s", r, x)
			require.EqualError(t, err, tc.msg, "%T %s", r, x)
		}
		require.NoError(t, tc.build(top).Validate(), tc.msg)
	}
}
