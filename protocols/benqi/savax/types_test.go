package savax

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestRequestsValidate(t *testing.T) {
	savax := types.MustNewAddressFromHex("0x2b2C81e08f1Af8835a78Bb2A90AE924ACE0eA4bE")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.ZeroAddress()
	one := big.NewInt(1)
	wide := new(big.Int).Lsh(big.NewInt(1), 256)

	for _, tc := range []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"contract ok", NewStakedAvaxRequest(savax), ""},
		{"contract request nil", (*StakedAvaxRequest)(nil), "request is nil"},
		{"contract nil", NewStakedAvaxRequest(nil), "contract is nil"},
		{"contract zero", NewStakedAvaxRequest(zero), "contract is the zero address"},
		{"avax ok", NewAvaxAmountRequest(savax, one), ""},
		{"avax nil", NewAvaxAmountRequest(savax, nil), "amount is nil"},
		{"shares wide", NewSharesRequest(savax, wide), "shares is out of uint256 range"},
		{"shares negative", NewSharesRequest(savax, big.NewInt(-1)), "shares is out of uint256 range"},
		{"user zero", NewUserRequest(savax, zero), "user is the zero address"},
		{"index ok", NewUserIndexRequest(savax, user, big.NewInt(0)), ""},
		{"index nil", NewUserIndexRequest(savax, user, nil), "index is nil"},
		{"index user nil", NewUserIndexRequest(savax, nil, one), "user is nil"},
		{"range ok", NewWithdrawalRequestsRequest(savax, user, big.NewInt(0), big.NewInt(10)), ""},
		{"range from nil", NewWithdrawalRequestsRequest(savax, user, nil, one), "from is nil"},
		{"range to wide", NewWithdrawalRequestsRequest(savax, user, one, wide), "to is out of uint256 range"},
		{"submit ok", NewSubmitRequest(savax, one), ""},
		{"submit nil", NewSubmitRequest(savax, nil), "amount is nil"},
		{"redeem ok", NewRedeemRequest(savax, big.NewInt(0)), ""},
		{"redeem nil", NewRedeemRequest(savax, nil), "unlockIndex is nil"},
	} {
		err := tc.req.Validate()
		if tc.want == "" {
			require.NoError(t, err, tc.name)
			continue
		}
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.name)
		require.ErrorContains(t, err, tc.want, tc.name)
	}
}
