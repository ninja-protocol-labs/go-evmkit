package staking

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestRequestsValidate(t *testing.T) {
	staking := types.MustNewAddressFromHex("0x0000000000000000000000000000000000001000")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.ZeroAddress()
	one := big.NewInt(1)
	wide := new(big.Int).Lsh(big.NewInt(1), 256)

	for _, tc := range []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"staking ok", NewStakingRequest(staking), ""},
		{"staking request nil", (*StakingRequest)(nil), "request is nil"},
		{"staking nil", NewStakingRequest(nil), "contract is nil"},
		{"staking zero", NewStakingRequest(zero), "contract is the zero address"},
		{"validator ok", NewValidatorRequest(staking, 0), ""},
		{"validator contract zero", NewValidatorRequest(zero, 1), "contract is the zero address"},
		{"delegator ok", NewDelegatorRequest(staking, 1, user), ""},
		{"delegator nil", NewDelegatorRequest(staking, 1, nil), "delegator is nil"},
		{"delegator zero", NewDelegatorRequest(staking, 1, zero), "delegator is the zero address"},
		{"withdrawal ok", NewWithdrawalIDRequest(staking, 1, user, 255), ""},
		{"withdrawal delegator zero", NewWithdrawalIDRequest(staking, 1, zero, 0), "delegator is the zero address"},
		{"set ok", NewValidatorSetRequest(staking, 0), ""},
		{"set contract nil", NewValidatorSetRequest(nil, 0), "contract is nil"},
		{"delegations ok", NewDelegationsRequest(staking, user, 0), ""},
		{"delegations delegator nil", NewDelegationsRequest(staking, nil, 0), "delegator is nil"},
		{"delegators ok from start", NewDelegatorsRequest(staking, 1, zero), ""},
		{"delegators start nil", NewDelegatorsRequest(staking, 1, nil), "startDelegator is nil"},
		{"delegate ok", NewDelegateRequest(staking, 1, one), ""},
		{"delegate amount nil", NewDelegateRequest(staking, 1, nil), "amount is nil"},
		{"delegate amount wide", NewDelegateRequest(staking, 1, wide), "amount is out of uint256 range"},
		{"undelegate ok", NewUndelegateRequest(staking, 1, one, 0), ""},
		{"undelegate negative", NewUndelegateRequest(staking, 1, big.NewInt(-1), 0), "amount is out of uint256 range"},
		{"withdraw ok", NewWithdrawRequest(staking, 1, 0), ""},
		{"withdraw request nil", (*WithdrawRequest)(nil), "request is nil"},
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
