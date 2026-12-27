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
		{"requestDeposit assets negative", NewRequestDepositRequest(vault, neg, a, a).Validate(), "invalid request: assets is out of uint256 range"},
		{"requestDeposit controller", NewRequestDepositRequest(vault, one, nil, a).Validate(), "invalid request: controller is nil"},
		{"requestDeposit owner", NewRequestDepositRequest(vault, one, a, nil).Validate(), "invalid request: owner is nil"},
		{"requestRedeem shares negative", NewRequestRedeemRequest(vault, neg, a, a).Validate(), "invalid request: shares is out of uint256 range"},
		{"requestRedeem owner", NewRequestRedeemRequest(vault, one, a, nil).Validate(), "invalid request: owner is nil"},
		{"pendingDeposit requestId", NewPendingDepositRequestRequest(vault, nil, a).Validate(), "invalid request: requestId is nil"},
		{"pendingDeposit requestId negative", NewPendingDepositRequestRequest(vault, neg, a).Validate(), "invalid request: requestId is out of uint256 range"},
		{"claimableDeposit controller", NewClaimableDepositRequestRequest(vault, one, nil).Validate(), "invalid request: controller is nil"},
		{"pendingRedeem ok", NewPendingRedeemRequestRequest(vault, big.NewInt(0), a).Validate(), ""},
		{"claimableRedeem contract", NewClaimableRedeemRequestRequest(nil, one, a).Validate(), "invalid request: contract is nil"},
		{"depositWithController receiver", NewDepositWithControllerRequest(vault, one, nil, a).Validate(), "invalid request: receiver is nil"},
		{"depositWithController controller", NewDepositWithControllerRequest(vault, one, a, nil).Validate(), "invalid request: controller is nil"},
		{"mintWithController shares nil", NewMintWithControllerRequest(vault, nil, a, a).Validate(), "invalid request: shares is nil"},
		{"setOperator operator", NewSetOperatorRequest(vault, nil, true).Validate(), "invalid request: operator is nil"},
		{"setOperator revoke ok", NewSetOperatorRequest(vault, a, false).Validate(), ""},
		{"isOperator operator", NewIsOperatorRequest(vault, a, nil).Validate(), "invalid request: operator is nil"},
		{"requestRedeem ok", NewRequestRedeemRequest(vault, big.NewInt(0), a, a).Validate(), ""},
		{"requestRedeem contract", NewRequestRedeemRequest(nil, one, a, a).Validate(), "invalid request: contract is nil"},
		{"requestRedeem shares nil", NewRequestRedeemRequest(vault, nil, a, a).Validate(), "invalid request: shares is nil"},
		{"requestRedeem controller", NewRequestRedeemRequest(vault, one, nil, a).Validate(), "invalid request: controller is nil"},
		{"pendingDeposit ok", NewPendingDepositRequestRequest(vault, big.NewInt(0), a).Validate(), ""},
		{"pendingDeposit contract", NewPendingDepositRequestRequest(nil, one, a).Validate(), "invalid request: contract is nil"},
		{"pendingDeposit controller", NewPendingDepositRequestRequest(vault, one, nil).Validate(), "invalid request: controller is nil"},
		{"claimableDeposit ok", NewClaimableDepositRequestRequest(vault, one, a).Validate(), ""},
		{"claimableDeposit contract", NewClaimableDepositRequestRequest(nil, one, a).Validate(), "invalid request: contract is nil"},
		{"claimableDeposit requestId", NewClaimableDepositRequestRequest(vault, nil, a).Validate(), "invalid request: requestId is nil"},
		{"pendingRedeem contract", NewPendingRedeemRequestRequest(nil, one, a).Validate(), "invalid request: contract is nil"},
		{"pendingRedeem requestId", NewPendingRedeemRequestRequest(vault, nil, a).Validate(), "invalid request: requestId is nil"},
		{"pendingRedeem controller", NewPendingRedeemRequestRequest(vault, one, nil).Validate(), "invalid request: controller is nil"},
		{"claimableRedeem ok", NewClaimableRedeemRequestRequest(vault, one, a).Validate(), ""},
		{"claimableRedeem requestId", NewClaimableRedeemRequestRequest(vault, nil, a).Validate(), "invalid request: requestId is nil"},
		{"claimableRedeem controller", NewClaimableRedeemRequestRequest(vault, one, nil).Validate(), "invalid request: controller is nil"},
		{"depositWithController ok", NewDepositWithControllerRequest(vault, one, a, a).Validate(), ""},
		{"depositWithController contract", NewDepositWithControllerRequest(nil, one, a, a).Validate(), "invalid request: contract is nil"},
		{"depositWithController assets nil", NewDepositWithControllerRequest(vault, nil, a, a).Validate(), "invalid request: assets is nil"},
		{"mintWithController ok", NewMintWithControllerRequest(vault, one, a, a).Validate(), ""},
		{"mintWithController contract", NewMintWithControllerRequest(nil, one, a, a).Validate(), "invalid request: contract is nil"},
		{"mintWithController receiver", NewMintWithControllerRequest(vault, one, nil, a).Validate(), "invalid request: receiver is nil"},
		{"mintWithController controller", NewMintWithControllerRequest(vault, one, a, nil).Validate(), "invalid request: controller is nil"},
		{"setOperator contract", NewSetOperatorRequest(nil, a, true).Validate(), "invalid request: contract is nil"},
		{"isOperator ok", NewIsOperatorRequest(vault, a, a).Validate(), ""},
		{"isOperator contract", NewIsOperatorRequest(nil, a, a).Validate(), "invalid request: contract is nil"},
		{"isOperator controller", NewIsOperatorRequest(vault, nil, a).Validate(), "invalid request: controller is nil"},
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
	var nilRedeem *RequestRedeemRequest
	require.ErrorIs(t, nilRedeem.Validate(), bind.ErrInvalidRequest)
	var nilPendingDeposit *PendingDepositRequestRequest
	require.ErrorIs(t, nilPendingDeposit.Validate(), bind.ErrInvalidRequest)
	var nilClaimableDeposit *ClaimableDepositRequestRequest
	require.ErrorIs(t, nilClaimableDeposit.Validate(), bind.ErrInvalidRequest)
	var nilPendingRedeem *PendingRedeemRequestRequest
	require.ErrorIs(t, nilPendingRedeem.Validate(), bind.ErrInvalidRequest)
	var nilClaimableRedeem *ClaimableRedeemRequestRequest
	require.ErrorIs(t, nilClaimableRedeem.Validate(), bind.ErrInvalidRequest)
	var nilDeposit *DepositWithControllerRequest
	require.ErrorIs(t, nilDeposit.Validate(), bind.ErrInvalidRequest)
	var nilMint *MintWithControllerRequest
	require.ErrorIs(t, nilMint.Validate(), bind.ErrInvalidRequest)
	var nilIsOperator *IsOperatorRequest
	require.ErrorIs(t, nilIsOperator.Validate(), bind.ErrInvalidRequest)
}

func TestRequestsRejectOutOfRangeAmounts(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	top := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	over := new(big.Int).Lsh(big.NewInt(1), 256)

	for _, tc := range []struct {
		msg   string
		build func(x *big.Int) interface{ Validate() error }
	}{
		{"invalid request: assets is out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewRequestDepositRequest(contract, x, to, to) }},
		{"invalid request: requestId is out of uint256 range", func(x *big.Int) interface{ Validate() error } {
			return NewPendingDepositRequestRequest(contract, x, to)
		}},
		{"invalid request: requestId is out of uint256 range", func(x *big.Int) interface{ Validate() error } {
			return NewClaimableDepositRequestRequest(contract, x, to)
		}},
		{"invalid request: assets is out of uint256 range", func(x *big.Int) interface{ Validate() error } {
			return NewDepositWithControllerRequest(contract, x, to, to)
		}},
		{"invalid request: shares is out of uint256 range", func(x *big.Int) interface{ Validate() error } {
			return NewMintWithControllerRequest(contract, x, to, to)
		}},
		{"invalid request: shares is out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewRequestRedeemRequest(contract, x, to, to) }},
		{"invalid request: requestId is out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewPendingRedeemRequestRequest(contract, x, to) }},
		{"invalid request: requestId is out of uint256 range", func(x *big.Int) interface{ Validate() error } {
			return NewClaimableRedeemRequestRequest(contract, x, to)
		}},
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
