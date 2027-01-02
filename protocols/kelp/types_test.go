package kelp

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestRequestsValidate(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x036676389e48133B63a802f8635AD39E752D375D")
	eth := types.MustNewAddressFromHex("0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.ZeroAddress()
	one := big.NewInt(1)
	wide := new(big.Int).Lsh(big.NewInt(1), 256)

	for _, tc := range []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"pool ok", NewDepositPoolRequest(pool), ""},
		{"pool request nil", (*DepositPoolRequest)(nil), "request is nil"},
		{"pool nil", NewDepositPoolRequest(nil), "contract is nil"},
		{"manager zero", NewWithdrawalManagerRequest(zero), "contract is the zero address"},
		{"oracle ok", NewOracleRequest(pool), ""},
		{"config nil", NewConfigRequest(nil), "contract is nil"},
		{"rseth zero", NewRSETHRequest(zero), "contract is the zero address"},
		{"asset ok", NewAssetRequest(pool, eth), ""},
		{"asset nil", NewAssetRequest(pool, nil), "asset is nil"},
		{"asset zero", NewAssetRequest(pool, zero), "asset is the zero address"},
		{"asset amount ok", NewAssetAmountRequest(pool, eth, one), ""},
		{"asset amount nil", NewAssetAmountRequest(pool, eth, nil), "amount is nil"},
		{"asset amount wide", NewAssetAmountRequest(pool, eth, wide), "amount is out of uint256 range"},
		{"user asset ok", NewUserAssetRequest(pool, eth, user), ""},
		{"user asset user nil", NewUserAssetRequest(pool, eth, nil), "user is nil"},
		{"index ok", NewUserWithdrawalIndexRequest(pool, eth, user, big.NewInt(0)), ""},
		{"index nil", NewUserWithdrawalIndexRequest(pool, eth, user, nil), "index is nil"},
		{"index negative", NewUserWithdrawalIndexRequest(pool, eth, user, big.NewInt(-1)), "index is out of uint256 range"},
		{"request id nil", NewRequestIDRequest(pool, nil), "requestID is nil"},
		{"key nil", NewContractKeyRequest(pool, nil), "key is nil"},
		{"user zero", NewUserRequest(pool, zero), "user is the zero address"},
		{"deposit eth ok", NewDepositETHRequest(pool, one, big.NewInt(0), ""), ""},
		{"deposit eth amount nil", NewDepositETHRequest(pool, nil, one, ""), "amount is nil"},
		{"deposit eth min nil", NewDepositETHRequest(pool, one, nil, "ninja"), "minRSETHAmountExpected is nil"},
		{"deposit asset ok", NewDepositAssetRequest(pool, eth, one, one, "ninja"), ""},
		{"deposit asset zero", NewDepositAssetRequest(pool, zero, one, one, ""), "asset is the zero address"},
		{"deposit asset min wide", NewDepositAssetRequest(pool, eth, one, wide, ""), "minRSETHAmountExpected is out of uint256 range"},
		{"withdraw ok", NewWithdrawRequest(pool, eth, one, ""), ""},
		{"withdraw amount nil", NewWithdrawRequest(pool, eth, nil, ""), "rsETHAmount is nil"},
		{"complete ok", NewCompleteWithdrawalRequest(pool, eth, "ninja"), ""},
		{"complete asset nil", NewCompleteWithdrawalRequest(pool, nil, ""), "asset is nil"},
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
