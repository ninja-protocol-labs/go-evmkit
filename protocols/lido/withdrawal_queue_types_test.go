package lido

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestWithdrawalQueueRequestValidate(t *testing.T) {
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	owner := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	require.Equal(t, &WithdrawalQueueRequest{Contract: queue}, NewWithdrawalQueueRequest(queue))
	require.Equal(t, &WithdrawalRequestsRequest{Contract: queue, Owner: owner}, NewWithdrawalRequestsRequest(queue, owner))

	require.EqualError(t, (*WithdrawalQueueRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, (&WithdrawalQueueRequest{}).Validate(), "invalid request: contract is nil")
	require.NoError(t, NewWithdrawalQueueRequest(queue).Validate())

	require.EqualError(t, (*WithdrawalRequestsRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, (&WithdrawalRequestsRequest{}).Validate(), "invalid request: contract is nil")
	require.ErrorIs(t, NewWithdrawalRequestsRequest(queue, nil).Validate(), bind.ErrInvalidRequest)
	require.EqualError(t, NewWithdrawalRequestsRequest(queue, nil).Validate(), "invalid request: owner is nil")
	require.NoError(t, NewWithdrawalRequestsRequest(queue, owner).Validate())
}

func TestWithdrawalStatusRequestValidate(t *testing.T) {
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)

	require.Equal(t, &WithdrawalStatusRequest{Contract: queue, RequestIDs: []*big.Int{big.NewInt(7)}}, NewWithdrawalStatusRequest(queue, []*big.Int{big.NewInt(7)}))

	for _, tc := range []struct {
		req  *WithdrawalStatusRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&WithdrawalStatusRequest{}, "invalid request: contract is nil"},
		{NewWithdrawalStatusRequest(queue, nil), "invalid request: requestIds is empty"},
		{NewWithdrawalStatusRequest(queue, []*big.Int{big.NewInt(1), nil}), "invalid request: requestIds[1] is nil"},
		{NewWithdrawalStatusRequest(queue, []*big.Int{tooBig}), "invalid request: requestIds[0] is out of uint256 range"},
		{NewWithdrawalStatusRequest(queue, []*big.Int{big.NewInt(-1)}), "invalid request: requestIds[0] is out of uint256 range"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewWithdrawalStatusRequest(queue, []*big.Int{big.NewInt(0), big.NewInt(9)}).Validate())
}

func TestClaimableEtherRequestValidate(t *testing.T) {
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)
	one := []*big.Int{big.NewInt(1)}

	require.Equal(t, &ClaimableEtherRequest{Contract: queue, RequestIDs: one, Hints: one}, NewClaimableEtherRequest(queue, one, one))

	for _, tc := range []struct {
		req  *ClaimableEtherRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&ClaimableEtherRequest{}, "invalid request: contract is nil"},
		{NewClaimableEtherRequest(queue, nil, nil), "invalid request: requestIds is empty"},
		{NewClaimableEtherRequest(queue, []*big.Int{nil}, one), "invalid request: requestIds[0] is nil"},
		{NewClaimableEtherRequest(queue, []*big.Int{tooBig}, one), "invalid request: requestIds[0] is out of uint256 range"},
		{NewClaimableEtherRequest(queue, one, nil), "invalid request: 0 hints for 1 requestIds"},
		{NewClaimableEtherRequest(queue, one, []*big.Int{nil}), "invalid request: hints[0] is nil"},
		{NewClaimableEtherRequest(queue, one, []*big.Int{big.NewInt(-1)}), "invalid request: hints[0] is out of uint256 range"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewClaimableEtherRequest(queue, one, []*big.Int{big.NewInt(0)}).Validate())
}

func TestFindCheckpointHintsRequestValidate(t *testing.T) {
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)
	ids := []*big.Int{big.NewInt(7), big.NewInt(9)}

	require.Equal(t, &FindCheckpointHintsRequest{Contract: queue, RequestIDs: ids, FirstIndex: big.NewInt(1), LastIndex: big.NewInt(500)}, NewFindCheckpointHintsRequest(queue, ids, big.NewInt(1), big.NewInt(500)))

	for _, tc := range []struct {
		req  *FindCheckpointHintsRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&FindCheckpointHintsRequest{}, "invalid request: contract is nil"},
		{NewFindCheckpointHintsRequest(queue, nil, big.NewInt(1), big.NewInt(1)), "invalid request: requestIds is empty"},
		{NewFindCheckpointHintsRequest(queue, []*big.Int{nil}, big.NewInt(1), big.NewInt(1)), "invalid request: requestIds[0] is nil"},
		{NewFindCheckpointHintsRequest(queue, []*big.Int{tooBig}, big.NewInt(1), big.NewInt(1)), "invalid request: requestIds[0] is out of uint256 range"},
		{NewFindCheckpointHintsRequest(queue, ids, nil, big.NewInt(1)), "invalid request: firstIndex is nil"},
		{NewFindCheckpointHintsRequest(queue, ids, big.NewInt(-1), big.NewInt(1)), "invalid request: firstIndex is out of uint256 range"},
		{NewFindCheckpointHintsRequest(queue, ids, big.NewInt(1), nil), "invalid request: lastIndex is nil"},
		{NewFindCheckpointHintsRequest(queue, ids, big.NewInt(1), tooBig), "invalid request: lastIndex is out of uint256 range"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewFindCheckpointHintsRequest(queue, ids, big.NewInt(0), big.NewInt(0)).Validate())
}

func TestRequestWithdrawalsRequestValidate(t *testing.T) {
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)
	amounts := []*big.Int{big.NewInt(100), big.NewInt(200)}

	require.Equal(t, &RequestWithdrawalsRequest{Contract: queue, Amounts: amounts, Owner: zero}, NewRequestWithdrawalsRequest(queue, amounts, zero))

	for _, tc := range []struct {
		req  *RequestWithdrawalsRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&RequestWithdrawalsRequest{}, "invalid request: contract is nil"},
		{NewRequestWithdrawalsRequest(queue, []*big.Int{}, zero), "invalid request: amounts is empty"},
		{NewRequestWithdrawalsRequest(queue, []*big.Int{big.NewInt(1), nil}, zero), "invalid request: amounts[1] is nil"},
		{NewRequestWithdrawalsRequest(queue, []*big.Int{tooBig}, zero), "invalid request: amounts[0] is out of uint256 range"},
		{NewRequestWithdrawalsRequest(queue, amounts, nil), "invalid request: owner is nil"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewRequestWithdrawalsRequest(queue, []*big.Int{big.NewInt(0)}, zero).Validate())
}

func TestRequestWithdrawalsWithPermitRequestValidate(t *testing.T) {
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	owner := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)
	sig, err := types.NewSignatureFromRSV(big.NewInt(1), big.NewInt(1), 0)
	require.NoError(t, err)
	amounts := []*big.Int{big.NewInt(100)}
	permit := NewPermitInput(big.NewInt(100), big.NewInt(1767225600), sig)

	require.Equal(t, &PermitInput{Value: big.NewInt(100), Deadline: big.NewInt(1767225600), Signature: sig}, permit)
	require.Equal(t, &RequestWithdrawalsWithPermitRequest{Contract: queue, Amounts: amounts, Owner: owner, Permit: permit}, NewRequestWithdrawalsWithPermitRequest(queue, amounts, owner, permit))

	for _, tc := range []struct {
		req  *RequestWithdrawalsWithPermitRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&RequestWithdrawalsWithPermitRequest{}, "invalid request: contract is nil"},
		{NewRequestWithdrawalsWithPermitRequest(queue, nil, owner, permit), "invalid request: amounts is empty"},
		{NewRequestWithdrawalsWithPermitRequest(queue, []*big.Int{nil}, owner, permit), "invalid request: amounts[0] is nil"},
		{NewRequestWithdrawalsWithPermitRequest(queue, []*big.Int{big.NewInt(-1)}, owner, permit), "invalid request: amounts[0] is out of uint256 range"},
		{NewRequestWithdrawalsWithPermitRequest(queue, amounts, nil, permit), "invalid request: owner is nil"},
		{NewRequestWithdrawalsWithPermitRequest(queue, amounts, owner, nil), "invalid request: permit is nil"},
		{NewRequestWithdrawalsWithPermitRequest(queue, amounts, owner, NewPermitInput(nil, big.NewInt(1), sig)), "invalid request: permit value is nil"},
		{NewRequestWithdrawalsWithPermitRequest(queue, amounts, owner, NewPermitInput(tooBig, big.NewInt(1), sig)), "invalid request: permit value is out of uint256 range"},
		{NewRequestWithdrawalsWithPermitRequest(queue, amounts, owner, NewPermitInput(big.NewInt(1), nil, sig)), "invalid request: permit deadline is nil"},
		{NewRequestWithdrawalsWithPermitRequest(queue, amounts, owner, NewPermitInput(big.NewInt(1), big.NewInt(-1), sig)), "invalid request: permit deadline is out of uint256 range"},
		{NewRequestWithdrawalsWithPermitRequest(queue, amounts, owner, NewPermitInput(big.NewInt(1), big.NewInt(1), nil)), "invalid request: permit signature is nil or empty"},
		{NewRequestWithdrawalsWithPermitRequest(queue, amounts, owner, NewPermitInput(big.NewInt(1), big.NewInt(1), &types.Signature{})), "invalid request: permit signature is nil or empty"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewRequestWithdrawalsWithPermitRequest(queue, amounts, owner, permit).Validate())
}

func TestClaimRequestsValidate(t *testing.T) {
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	recipient := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)
	ids := []*big.Int{big.NewInt(7), big.NewInt(9)}
	hints := []*big.Int{big.NewInt(3), big.NewInt(3)}

	require.Equal(t, &ClaimWithdrawalRequest{Contract: queue, RequestID: big.NewInt(7)}, NewClaimWithdrawalRequest(queue, big.NewInt(7)))
	require.Equal(t, &ClaimWithdrawalsRequest{Contract: queue, RequestIDs: ids, Hints: hints}, NewClaimWithdrawalsRequest(queue, ids, hints))
	require.Equal(t, &ClaimWithdrawalsToRequest{Contract: queue, RequestIDs: ids, Hints: hints, Recipient: recipient}, NewClaimWithdrawalsToRequest(queue, ids, hints, recipient))

	for _, tc := range []struct {
		err  error
		want string
	}{
		{(*ClaimWithdrawalRequest)(nil).Validate(), "invalid request: request is nil"},
		{(&ClaimWithdrawalRequest{}).Validate(), "invalid request: contract is nil"},
		{NewClaimWithdrawalRequest(queue, nil).Validate(), "invalid request: requestId is nil"},
		{NewClaimWithdrawalRequest(queue, tooBig).Validate(), "invalid request: requestId is out of uint256 range"},
		{(*ClaimWithdrawalsRequest)(nil).Validate(), "invalid request: request is nil"},
		{(&ClaimWithdrawalsRequest{}).Validate(), "invalid request: contract is nil"},
		{NewClaimWithdrawalsRequest(queue, nil, nil).Validate(), "invalid request: requestIds is empty"},
		{NewClaimWithdrawalsRequest(queue, []*big.Int{nil}, hints[:1]).Validate(), "invalid request: requestIds[0] is nil"},
		{NewClaimWithdrawalsRequest(queue, []*big.Int{tooBig}, hints[:1]).Validate(), "invalid request: requestIds[0] is out of uint256 range"},
		{NewClaimWithdrawalsRequest(queue, ids, hints[:1]).Validate(), "invalid request: 1 hints for 2 requestIds"},
		{NewClaimWithdrawalsRequest(queue, ids, []*big.Int{big.NewInt(3), nil}).Validate(), "invalid request: hints[1] is nil"},
		{NewClaimWithdrawalsRequest(queue, ids, []*big.Int{big.NewInt(3), tooBig}).Validate(), "invalid request: hints[1] is out of uint256 range"},
		{(*ClaimWithdrawalsToRequest)(nil).Validate(), "invalid request: request is nil"},
		{(&ClaimWithdrawalsToRequest{}).Validate(), "invalid request: contract is nil"},
		{NewClaimWithdrawalsToRequest(queue, nil, nil, recipient).Validate(), "invalid request: requestIds is empty"},
		{NewClaimWithdrawalsToRequest(queue, []*big.Int{nil}, hints[:1], recipient).Validate(), "invalid request: requestIds[0] is nil"},
		{NewClaimWithdrawalsToRequest(queue, []*big.Int{big.NewInt(-1)}, hints[:1], recipient).Validate(), "invalid request: requestIds[0] is out of uint256 range"},
		{NewClaimWithdrawalsToRequest(queue, ids, nil, recipient).Validate(), "invalid request: 0 hints for 2 requestIds"},
		{NewClaimWithdrawalsToRequest(queue, ids, []*big.Int{nil, nil}, recipient).Validate(), "invalid request: hints[0] is nil"},
		{NewClaimWithdrawalsToRequest(queue, ids, []*big.Int{tooBig, tooBig}, recipient).Validate(), "invalid request: hints[0] is out of uint256 range"},
		{NewClaimWithdrawalsToRequest(queue, ids, hints, nil).Validate(), "invalid request: recipient is nil"},
	} {
		require.ErrorIs(t, tc.err, bind.ErrInvalidRequest, tc.want)
		require.EqualError(t, tc.err, tc.want)
	}

	require.NoError(t, NewClaimWithdrawalRequest(queue, big.NewInt(0)).Validate())
	require.NoError(t, NewClaimWithdrawalsRequest(queue, ids, hints).Validate())
	require.NoError(t, NewClaimWithdrawalsToRequest(queue, ids, hints, recipient).Validate())
}

func TestNewWithdrawalQueueResults(t *testing.T) {
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	owner := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	receiver := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")

	require.Equal(t, &WithdrawalRequestStatus{AmountOfStETH: big.NewInt(100), AmountOfShares: big.NewInt(79), Owner: owner, Timestamp: big.NewInt(1767000000), IsFinalized: true, IsClaimed: false}, NewWithdrawalRequestStatus(big.NewInt(100), big.NewInt(79), owner, big.NewInt(1767000000), true, false))
	require.Equal(t, &WithdrawalRequestedEvent{Contract: queue, RequestID: big.NewInt(7), Requestor: owner, Owner: receiver, AmountOfStETH: big.NewInt(100), AmountOfShares: big.NewInt(79)}, NewWithdrawalRequestedEvent(queue, big.NewInt(7), owner, receiver, big.NewInt(100), big.NewInt(79)))
	require.Equal(t, &WithdrawalsFinalizedEvent{Contract: queue, From: big.NewInt(1), To: big.NewInt(9), AmountOfETHLocked: big.NewInt(1000), SharesToBurn: big.NewInt(800), Timestamp: big.NewInt(1767000000)}, NewWithdrawalsFinalizedEvent(queue, big.NewInt(1), big.NewInt(9), big.NewInt(1000), big.NewInt(800), big.NewInt(1767000000)))
	require.Equal(t, &WithdrawalClaimedEvent{Contract: queue, RequestID: big.NewInt(7), Owner: owner, Receiver: receiver, AmountOfETH: big.NewInt(99)}, NewWithdrawalClaimedEvent(queue, big.NewInt(7), owner, receiver, big.NewInt(99)))
}
