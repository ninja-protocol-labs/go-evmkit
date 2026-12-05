package erc7540

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestRequestConstructors(t *testing.T) {
	vault := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	a := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	b := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	n := big.NewInt(5)

	require.Equal(t, &RequestDepositRequest{Contract: vault, Assets: n, Controller: a, Owner: b}, NewRequestDepositRequest(vault, n, a, b))
	require.Equal(t, &RequestRedeemRequest{Contract: vault, Shares: n, Controller: a, Owner: b}, NewRequestRedeemRequest(vault, n, a, b))
	require.Equal(t, &PendingDepositRequestRequest{Contract: vault, RequestID: n, Controller: a}, NewPendingDepositRequestRequest(vault, n, a))
	require.Equal(t, &ClaimableDepositRequestRequest{Contract: vault, RequestID: n, Controller: a}, NewClaimableDepositRequestRequest(vault, n, a))
	require.Equal(t, &PendingRedeemRequestRequest{Contract: vault, RequestID: n, Controller: a}, NewPendingRedeemRequestRequest(vault, n, a))
	require.Equal(t, &ClaimableRedeemRequestRequest{Contract: vault, RequestID: n, Controller: a}, NewClaimableRedeemRequestRequest(vault, n, a))
	require.Equal(t, &DepositWithControllerRequest{Contract: vault, Assets: n, Receiver: a, Controller: b}, NewDepositWithControllerRequest(vault, n, a, b))
	require.Equal(t, &MintWithControllerRequest{Contract: vault, Shares: n, Receiver: a, Controller: b}, NewMintWithControllerRequest(vault, n, a, b))
	require.Equal(t, &SetOperatorRequest{Contract: vault, Operator: a, Approved: true}, NewSetOperatorRequest(vault, a, true))
	require.Equal(t, &IsOperatorRequest{Contract: vault, Controller: a, Operator: b}, NewIsOperatorRequest(vault, a, b))
}

func TestRequestValidate(t *testing.T) {
	vault := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	a := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	one := big.NewInt(1)
	neg := big.NewInt(-1)

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"requestDeposit ok", NewRequestDepositRequest(vault, one, a, a).Validate(), ""},
		{"requestDeposit contract", NewRequestDepositRequest(nil, one, a, a).Validate(), "invalid request: contract is nil"},
		{"requestDeposit assets nil", NewRequestDepositRequest(vault, nil, a, a).Validate(), "invalid request: assets is nil"},
		{"requestDeposit assets negative", NewRequestDepositRequest(vault, neg, a, a).Validate(), "invalid request: assets is negative"},
		{"requestDeposit controller", NewRequestDepositRequest(vault, one, nil, a).Validate(), "invalid request: controller is nil"},
		{"requestDeposit owner", NewRequestDepositRequest(vault, one, a, nil).Validate(), "invalid request: owner is nil"},
		{"requestRedeem shares negative", NewRequestRedeemRequest(vault, neg, a, a).Validate(), "invalid request: shares is negative"},
		{"requestRedeem owner", NewRequestRedeemRequest(vault, one, a, nil).Validate(), "invalid request: owner is nil"},
		{"pendingDeposit requestId", NewPendingDepositRequestRequest(vault, nil, a).Validate(), "invalid request: requestId is nil"},
		{"pendingDeposit requestId negative", NewPendingDepositRequestRequest(vault, neg, a).Validate(), "invalid request: requestId is negative"},
		{"claimableDeposit controller", NewClaimableDepositRequestRequest(vault, one, nil).Validate(), "invalid request: controller is nil"},
		{"pendingRedeem ok", NewPendingRedeemRequestRequest(vault, big.NewInt(0), a).Validate(), ""},
		{"claimableRedeem contract", NewClaimableRedeemRequestRequest(nil, one, a).Validate(), "invalid request: contract is nil"},
		{"depositWithController receiver", NewDepositWithControllerRequest(vault, one, nil, a).Validate(), "invalid request: receiver is nil"},
		{"depositWithController controller", NewDepositWithControllerRequest(vault, one, a, nil).Validate(), "invalid request: controller is nil"},
		{"mintWithController shares nil", NewMintWithControllerRequest(vault, nil, a, a).Validate(), "invalid request: shares is nil"},
		{"setOperator operator", NewSetOperatorRequest(vault, nil, true).Validate(), "invalid request: operator is nil"},
		{"setOperator revoke ok", NewSetOperatorRequest(vault, a, false).Validate(), ""},
		{"isOperator operator", NewIsOperatorRequest(vault, a, nil).Validate(), "invalid request: operator is nil"},
	} {
		if tc.want == "" {
			require.NoError(t, tc.err, tc.name)
			continue
		}
		require.ErrorIs(t, tc.err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, tc.err, tc.want, tc.name)
	}

	var nilReq *RequestDepositRequest
	require.ErrorIs(t, nilReq.Validate(), bind.ErrInvalidRequest)
	var nilOperator *SetOperatorRequest
	require.ErrorIs(t, nilOperator.Validate(), bind.ErrInvalidRequest)
}
