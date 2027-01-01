package etherfi

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestReadRequestsValidate(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x308861A430be4cce5502d0A12724771Fc6DaF216")
	account := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)

	require.Equal(t, &EtherFiRequest{Contract: pool}, NewEtherFiRequest(pool))
	require.Equal(t, &AccountRequest{Contract: pool, Account: account}, NewAccountRequest(pool, account))
	require.Equal(t, &AmountRequest{Contract: pool, Amount: big.NewInt(4)}, NewAmountRequest(pool, big.NewInt(4)))
	require.Equal(t, &RequestIDRequest{Contract: pool, RequestID: big.NewInt(4)}, NewRequestIDRequest(pool, big.NewInt(4)))

	for _, tc := range []struct {
		validate func() error
		want     string
	}{
		{(*EtherFiRequest)(nil).Validate, "invalid request: request is nil"},
		{(&EtherFiRequest{}).Validate, "invalid request: contract is nil"},
		{(*AccountRequest)(nil).Validate, "invalid request: request is nil"},
		{(&AccountRequest{}).Validate, "invalid request: contract is nil"},
		{NewAccountRequest(pool, nil).Validate, "invalid request: account is nil"},
		{(*AmountRequest)(nil).Validate, "invalid request: request is nil"},
		{(&AmountRequest{}).Validate, "invalid request: contract is nil"},
		{NewAmountRequest(pool, nil).Validate, "invalid request: amount is nil"},
		{NewAmountRequest(pool, big.NewInt(-1)).Validate, "invalid request: amount is out of uint256 range"},
		{NewAmountRequest(pool, tooBig).Validate, "invalid request: amount is out of uint256 range"},
		{(*RequestIDRequest)(nil).Validate, "invalid request: request is nil"},
		{(&RequestIDRequest{}).Validate, "invalid request: contract is nil"},
		{NewRequestIDRequest(pool, nil).Validate, "invalid request: requestId is nil"},
		{NewRequestIDRequest(pool, big.NewInt(-1)).Validate, "invalid request: requestId is out of uint256 range"},
		{NewRequestIDRequest(pool, tooBig).Validate, "invalid request: requestId is out of uint256 range"},
	} {
		err := tc.validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewEtherFiRequest(types.ZeroAddress()).Validate())
	require.NoError(t, NewAccountRequest(pool, types.ZeroAddress()).Validate())
	require.NoError(t, NewAmountRequest(types.ZeroAddress(), big.NewInt(0)).Validate())
	require.NoError(t, NewAmountRequest(pool, maxUint256).Validate())
	require.NoError(t, NewRequestIDRequest(pool, maxUint256).Validate())
}

func TestPermitInputValidate(t *testing.T) {
	r, ok := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	require.True(t, ok)
	sig, err := types.NewSignatureFromRSV(r, r, 0)
	require.NoError(t, err)
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)

	require.Equal(t, &PermitInput{Value: big.NewInt(1), Deadline: big.NewInt(2), Signature: sig}, NewPermitInput(big.NewInt(1), big.NewInt(2), sig))

	for _, tc := range []struct {
		permit *PermitInput
		want   string
	}{
		{nil, "invalid request: permit is nil"},
		{NewPermitInput(nil, big.NewInt(1), sig), "invalid request: permit value is nil"},
		{NewPermitInput(tooBig, big.NewInt(1), sig), "invalid request: permit value is out of uint256 range"},
		{NewPermitInput(big.NewInt(1), nil, sig), "invalid request: permit deadline is nil"},
		{NewPermitInput(big.NewInt(1), big.NewInt(-1), sig), "invalid request: permit deadline is out of uint256 range"},
		{NewPermitInput(big.NewInt(1), big.NewInt(1), nil), "invalid request: permit signature is nil or empty"},
		{NewPermitInput(big.NewInt(1), big.NewInt(1), &types.Signature{}), "invalid request: permit signature is nil or empty"},
	} {
		err := tc.permit.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewPermitInput(big.NewInt(0), big.NewInt(0), sig).Validate())
}

func TestWriteRequestsValidate(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x308861A430be4cce5502d0A12724771Fc6DaF216")
	account := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.ZeroAddress()
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)
	r, ok := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	require.True(t, ok)
	sig, err := types.NewSignatureFromRSV(r, r, 0)
	require.NoError(t, err)
	permit := NewPermitInput(big.NewInt(1), big.NewInt(1), sig)

	require.Equal(t, &DepositRequest{Contract: pool, Amount: big.NewInt(4), Referral: account}, NewDepositRequest(pool, big.NewInt(4), account))
	require.Equal(t, &RequestWithdrawRequest{Contract: pool, Recipient: account, Amount: big.NewInt(4)}, NewRequestWithdrawRequest(pool, account, big.NewInt(4)))
	require.Equal(t, &RequestWithdrawWithPermitRequest{Contract: pool, Recipient: account, Amount: big.NewInt(4), Permit: permit}, NewRequestWithdrawWithPermitRequest(pool, account, big.NewInt(4), permit))
	require.Equal(t, &WrapRequest{Contract: pool, EETHAmount: big.NewInt(4)}, NewWrapRequest(pool, big.NewInt(4)))
	require.Equal(t, &WrapWithPermitRequest{Contract: pool, EETHAmount: big.NewInt(4), Permit: permit}, NewWrapWithPermitRequest(pool, big.NewInt(4), permit))
	require.Equal(t, &UnwrapRequest{Contract: pool, WeETHAmount: big.NewInt(4)}, NewUnwrapRequest(pool, big.NewInt(4)))
	require.Equal(t, &ClaimWithdrawRequest{Contract: pool, RequestID: big.NewInt(4)}, NewClaimWithdrawRequest(pool, big.NewInt(4)))
	require.Equal(t, &BatchClaimWithdrawRequest{Contract: pool, RequestIDs: []*big.Int{big.NewInt(4)}}, NewBatchClaimWithdrawRequest(pool, []*big.Int{big.NewInt(4)}))

	for _, tc := range []struct {
		validate func() error
		want     string
	}{
		{(*DepositRequest)(nil).Validate, "invalid request: request is nil"},
		{(&DepositRequest{}).Validate, "invalid request: contract is nil"},
		{NewDepositRequest(zero, big.NewInt(4), nil).Validate, "invalid request: contract is the zero address"},
		{NewDepositRequest(pool, nil, nil).Validate, "invalid request: amount is nil"},
		{NewDepositRequest(pool, tooBig, nil).Validate, "invalid request: amount is out of uint256 range"},
		{(*RequestWithdrawRequest)(nil).Validate, "invalid request: request is nil"},
		{(&RequestWithdrawRequest{}).Validate, "invalid request: contract is nil"},
		{NewRequestWithdrawRequest(zero, account, big.NewInt(4)).Validate, "invalid request: contract is the zero address"},
		{NewRequestWithdrawRequest(pool, nil, big.NewInt(4)).Validate, "invalid request: recipient is nil"},
		{NewRequestWithdrawRequest(pool, account, nil).Validate, "invalid request: amount is nil"},
		{NewRequestWithdrawRequest(pool, account, big.NewInt(-1)).Validate, "invalid request: amount is out of uint256 range"},
		{(*RequestWithdrawWithPermitRequest)(nil).Validate, "invalid request: request is nil"},
		{(&RequestWithdrawWithPermitRequest{}).Validate, "invalid request: contract is nil"},
		{NewRequestWithdrawWithPermitRequest(zero, account, big.NewInt(4), permit).Validate, "invalid request: contract is the zero address"},
		{NewRequestWithdrawWithPermitRequest(pool, nil, big.NewInt(4), permit).Validate, "invalid request: recipient is nil"},
		{NewRequestWithdrawWithPermitRequest(pool, account, nil, permit).Validate, "invalid request: amount is nil"},
		{NewRequestWithdrawWithPermitRequest(pool, account, tooBig, permit).Validate, "invalid request: amount is out of uint256 range"},
		{NewRequestWithdrawWithPermitRequest(pool, account, big.NewInt(4), nil).Validate, "invalid request: permit is nil"},
		{(*WrapRequest)(nil).Validate, "invalid request: request is nil"},
		{(&WrapRequest{}).Validate, "invalid request: contract is nil"},
		{NewWrapRequest(zero, big.NewInt(4)).Validate, "invalid request: contract is the zero address"},
		{NewWrapRequest(pool, nil).Validate, "invalid request: eETHAmount is nil"},
		{NewWrapRequest(pool, tooBig).Validate, "invalid request: eETHAmount is out of uint256 range"},
		{(*WrapWithPermitRequest)(nil).Validate, "invalid request: request is nil"},
		{(&WrapWithPermitRequest{}).Validate, "invalid request: contract is nil"},
		{NewWrapWithPermitRequest(zero, big.NewInt(4), permit).Validate, "invalid request: contract is the zero address"},
		{NewWrapWithPermitRequest(pool, nil, permit).Validate, "invalid request: eETHAmount is nil"},
		{NewWrapWithPermitRequest(pool, big.NewInt(-1), permit).Validate, "invalid request: eETHAmount is out of uint256 range"},
		{NewWrapWithPermitRequest(pool, big.NewInt(4), NewPermitInput(nil, big.NewInt(1), sig)).Validate, "invalid request: permit value is nil"},
		{(*UnwrapRequest)(nil).Validate, "invalid request: request is nil"},
		{(&UnwrapRequest{}).Validate, "invalid request: contract is nil"},
		{NewUnwrapRequest(zero, big.NewInt(4)).Validate, "invalid request: contract is the zero address"},
		{NewUnwrapRequest(pool, nil).Validate, "invalid request: weETHAmount is nil"},
		{NewUnwrapRequest(pool, tooBig).Validate, "invalid request: weETHAmount is out of uint256 range"},
		{(*ClaimWithdrawRequest)(nil).Validate, "invalid request: request is nil"},
		{(&ClaimWithdrawRequest{}).Validate, "invalid request: contract is nil"},
		{NewClaimWithdrawRequest(zero, big.NewInt(4)).Validate, "invalid request: contract is the zero address"},
		{NewClaimWithdrawRequest(pool, nil).Validate, "invalid request: requestId is nil"},
		{NewClaimWithdrawRequest(pool, tooBig).Validate, "invalid request: requestId is out of uint256 range"},
		{(*BatchClaimWithdrawRequest)(nil).Validate, "invalid request: request is nil"},
		{(&BatchClaimWithdrawRequest{}).Validate, "invalid request: contract is nil"},
		{NewBatchClaimWithdrawRequest(zero, []*big.Int{big.NewInt(4)}).Validate, "invalid request: contract is the zero address"},
		{NewBatchClaimWithdrawRequest(pool, nil).Validate, "invalid request: requestIds is empty"},
		{NewBatchClaimWithdrawRequest(pool, []*big.Int{big.NewInt(4), nil}).Validate, "invalid request: requestIds[1] is nil"},
		{NewBatchClaimWithdrawRequest(pool, []*big.Int{big.NewInt(-1)}).Validate, "invalid request: requestIds[0] is out of uint256 range"},
	} {
		err := tc.validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewDepositRequest(pool, big.NewInt(0), nil).Validate())
	require.NoError(t, NewDepositRequest(pool, maxUint256, zero).Validate())
	require.NoError(t, NewRequestWithdrawRequest(pool, zero, big.NewInt(0)).Validate())
	require.NoError(t, NewRequestWithdrawWithPermitRequest(pool, account, maxUint256, permit).Validate())
	require.NoError(t, NewWrapRequest(pool, big.NewInt(0)).Validate())
	require.NoError(t, NewWrapWithPermitRequest(pool, maxUint256, permit).Validate())
	require.NoError(t, NewUnwrapRequest(pool, maxUint256).Validate())
	require.NoError(t, NewClaimWithdrawRequest(pool, big.NewInt(0)).Validate())
	require.NoError(t, NewBatchClaimWithdrawRequest(pool, []*big.Int{big.NewInt(0), maxUint256}).Validate())
}
