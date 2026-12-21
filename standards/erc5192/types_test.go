package erc5192

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	require.Equal(t, &LockedRequest{Contract: contract, TokenID: big.NewInt(7)}, NewLockedRequest(contract, big.NewInt(7)))
	require.Equal(t, &LockedEvent{Contract: contract, TokenID: big.NewInt(7)}, NewLockedEvent(contract, big.NewInt(7)))
	require.Equal(t, &UnlockedEvent{Contract: contract, TokenID: big.NewInt(7)}, NewUnlockedEvent(contract, big.NewInt(7)))
}

func TestLockedRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"nil request", (*LockedRequest)(nil).Validate(), "invalid request: request is nil"},
		{"nil contract", NewLockedRequest(nil, big.NewInt(1)).Validate(), "invalid request: contract is nil"},
		{"nil token id", NewLockedRequest(contract, nil).Validate(), "invalid request: token id is nil"},
		{"negative token id", NewLockedRequest(contract, big.NewInt(-1)).Validate(), "invalid request: token id is out of uint256 range"},
		{"token id zero", NewLockedRequest(contract, big.NewInt(0)).Validate(), ""},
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
	top := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	over := new(big.Int).Lsh(big.NewInt(1), 256)

	for _, tc := range []struct {
		msg   string
		build func(x *big.Int) interface{ Validate() error }
	}{
		{"invalid request: token id is out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewLockedRequest(contract, x) }},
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
