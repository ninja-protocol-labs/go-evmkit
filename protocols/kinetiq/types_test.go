package kinetiq

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestRequestsValidate(t *testing.T) {
	manager := types.MustNewAddressFromHex("0x393D0B87Ed38fc779FD9611144aE649BA6082109")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.ZeroAddress()
	one := big.NewInt(1)
	wide := new(big.Int).Lsh(big.NewInt(1), 256)

	for _, tc := range []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"manager ok", NewStakingManagerRequest(manager), ""},
		{"manager request nil", (*StakingManagerRequest)(nil), "request is nil"},
		{"manager nil", NewStakingManagerRequest(nil), "contract is nil"},
		{"manager zero", NewStakingManagerRequest(zero), "contract is the zero address"},
		{"user ok", NewUserRequest(manager, user), ""},
		{"user nil", NewUserRequest(manager, nil), "user is nil"},
		{"user zero", NewUserRequest(manager, zero), "user is the zero address"},
		{"withdrawal ok", NewWithdrawalIDRequest(manager, user, big.NewInt(0)), ""},
		{"withdrawal id nil", NewWithdrawalIDRequest(manager, user, nil), "withdrawalID is nil"},
		{"withdrawal id wide", NewWithdrawalIDRequest(manager, user, wide), "withdrawalID is out of uint256 range"},
		{"stake ok", NewStakeRequest(manager, one), ""},
		{"stake nil", NewStakeRequest(manager, nil), "amount is nil"},
		{"stake negative", NewStakeRequest(manager, big.NewInt(-1)), "amount is out of uint256 range"},
		{"validator ok", NewStakeToValidatorRequest(manager, user, one), ""},
		{"validator zero", NewStakeToValidatorRequest(manager, zero, one), "validator is the zero address"},
		{"validator amount nil", NewStakeToValidatorRequest(manager, user, nil), "amount is nil"},
		{"queue ok", NewQueueWithdrawalRequest(manager, one), ""},
		{"queue wide", NewQueueWithdrawalRequest(manager, wide), "amount is out of uint256 range"},
		{"confirm ok", NewConfirmWithdrawalRequest(manager, big.NewInt(0)), ""},
		{"confirm nil", NewConfirmWithdrawalRequest(manager, nil), "withdrawalID is nil"},
		{"batch ok", NewBatchConfirmWithdrawalsRequest(manager, []*big.Int{big.NewInt(0), one}), ""},
		{"batch empty", NewBatchConfirmWithdrawalsRequest(manager, nil), "withdrawalIDs is empty"},
		{"batch nil id", NewBatchConfirmWithdrawalsRequest(manager, []*big.Int{one, nil}), "withdrawalIDs[1] is nil or out of uint256 range"},
		{"batch wide id", NewBatchConfirmWithdrawalsRequest(manager, []*big.Int{wide}), "withdrawalIDs[0] is nil or out of uint256 range"},
		{"instant ok", NewInstantUnstakeRequest(manager, one, big.NewInt(0)), ""},
		{"instant amount nil", NewInstantUnstakeRequest(manager, nil, one), "amount is nil"},
		{"instant min nil", NewInstantUnstakeRequest(manager, one, nil), "minHYPEOut is nil"},
		{"accountant zero", NewStakingAccountantRequest(zero), "contract is the zero address"},
		{"pool nil", NewInstantUnstakePoolRequest(nil), "contract is nil"},
		{"amount ok", NewAmountRequest(manager, one), ""},
		{"amount wide", NewAmountRequest(manager, wide), "amount is out of uint256 range"},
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
