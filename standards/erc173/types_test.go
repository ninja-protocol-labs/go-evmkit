package erc173

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	previous := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	next := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")

	require.Equal(t, &TransferOwnershipRequest{Contract: contract, NewOwner: next}, NewTransferOwnershipRequest(contract, next))
	require.Equal(t, &OwnershipTransferredEvent{Contract: contract, PreviousOwner: previous, NewOwner: next}, NewOwnershipTransferredEvent(contract, previous, next))
}

func TestTransferOwnershipRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	next := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")

	for _, tc := range []struct {
		name string
		req  *TransferOwnershipRequest
		want string
	}{
		{"nil", nil, "invalid request: request is nil"},
		{"nil contract", NewTransferOwnershipRequest(nil, next), "invalid request: contract is nil"},
		{"nil new owner", NewTransferOwnershipRequest(contract, nil), "invalid request: newOwner is nil"},
		{"zero new owner renounces", NewTransferOwnershipRequest(contract, zero), ""},
		{"valid", NewTransferOwnershipRequest(contract, next), ""},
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

func TestInitialAndRenounceFollowTheZeroAddress(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	holder := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	for _, tc := range []struct {
		name       string
		event      *OwnershipTransferredEvent
		isInitial  bool
		isRenounce bool
	}{
		{"initial", NewOwnershipTransferredEvent(contract, zero, holder), true, false},
		{"transfer", NewOwnershipTransferredEvent(contract, holder, contract), false, false},
		{"renounce", NewOwnershipTransferredEvent(contract, holder, zero), false, true},
		{"created renounced", NewOwnershipTransferredEvent(contract, zero, zero), true, true},
		{"nil owners count as zero", NewOwnershipTransferredEvent(contract, nil, nil), true, true},
		{"nil event", nil, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.isInitial, tc.event.IsInitial())
			require.Equal(t, tc.isRenounce, tc.event.IsRenounce())
		})
	}
}
