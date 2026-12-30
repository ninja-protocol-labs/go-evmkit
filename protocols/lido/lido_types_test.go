package lido

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestLidoRequestValidate(t *testing.T) {
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")

	require.Equal(t, &LidoRequest{Contract: steth}, NewLidoRequest(steth))

	for _, tc := range []struct {
		req  *LidoRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&LidoRequest{}, "invalid request: contract is nil"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewLidoRequest(steth).Validate())
}

func TestSharesOfRequestValidate(t *testing.T) {
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	account := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")

	require.Equal(t, &SharesOfRequest{Contract: steth, Account: account}, NewSharesOfRequest(steth, account))

	for _, tc := range []struct {
		req  *SharesOfRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&SharesOfRequest{}, "invalid request: contract is nil"},
		{NewSharesOfRequest(steth, nil), "invalid request: account is nil"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewSharesOfRequest(steth, account).Validate())
}

func TestPooledEthRequestValidate(t *testing.T) {
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	require.Equal(t, &PooledEthRequest{Contract: steth, EthAmount: big.NewInt(9)}, NewPooledEthRequest(steth, big.NewInt(9)))

	for _, tc := range []struct {
		req  *PooledEthRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&PooledEthRequest{}, "invalid request: contract is nil"},
		{NewPooledEthRequest(steth, nil), "invalid request: ethAmount is nil"},
		{NewPooledEthRequest(steth, big.NewInt(-1)), "invalid request: ethAmount is out of uint256 range"},
		{NewPooledEthRequest(steth, new(big.Int).Lsh(big.NewInt(1), 256)), "invalid request: ethAmount is out of uint256 range"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewPooledEthRequest(steth, big.NewInt(0)).Validate())
	require.NoError(t, NewPooledEthRequest(steth, maxUint256).Validate())
}

func TestSharesRequestValidate(t *testing.T) {
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	require.Equal(t, &SharesRequest{Contract: steth, SharesAmount: big.NewInt(9)}, NewSharesRequest(steth, big.NewInt(9)))

	for _, tc := range []struct {
		req  *SharesRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&SharesRequest{}, "invalid request: contract is nil"},
		{NewSharesRequest(steth, nil), "invalid request: sharesAmount is nil"},
		{NewSharesRequest(steth, big.NewInt(-1)), "invalid request: sharesAmount is out of uint256 range"},
		{NewSharesRequest(steth, new(big.Int).Lsh(big.NewInt(1), 256)), "invalid request: sharesAmount is out of uint256 range"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewSharesRequest(steth, big.NewInt(0)).Validate())
	require.NoError(t, NewSharesRequest(steth, maxUint256).Validate())
}

func TestSubmitRequestValidate(t *testing.T) {
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	require.Equal(t, &SubmitRequest{Contract: steth, Referral: zero, Amount: big.NewInt(1)}, NewSubmitRequest(steth, zero, big.NewInt(1)))

	for _, tc := range []struct {
		req  *SubmitRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&SubmitRequest{}, "invalid request: contract is nil"},
		{NewSubmitRequest(zero, zero, big.NewInt(40)), "invalid request: contract is the zero address"},
		{NewSubmitRequest(steth, nil, big.NewInt(1)), "invalid request: referral is nil"},
		{NewSubmitRequest(steth, zero, nil), "invalid request: amount is nil"},
		{NewSubmitRequest(steth, zero, big.NewInt(-1)), "invalid request: amount is out of uint256 range"},
		{NewSubmitRequest(steth, zero, new(big.Int).Lsh(big.NewInt(1), 256)), "invalid request: amount is out of uint256 range"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewSubmitRequest(steth, zero, big.NewInt(0)).Validate())
	require.NoError(t, NewSubmitRequest(steth, steth, maxUint256).Validate())
}

func TestTransferSharesRequestValidate(t *testing.T) {
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	recipient := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	require.Equal(t, &TransferSharesRequest{Contract: steth, Recipient: recipient, SharesAmount: big.NewInt(3)}, NewTransferSharesRequest(steth, recipient, big.NewInt(3)))

	for _, tc := range []struct {
		req  *TransferSharesRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&TransferSharesRequest{}, "invalid request: contract is nil"},
		{NewTransferSharesRequest(steth, nil, big.NewInt(1)), "invalid request: recipient is nil"},
		{NewTransferSharesRequest(steth, recipient, nil), "invalid request: sharesAmount is nil"},
		{NewTransferSharesRequest(steth, recipient, big.NewInt(-1)), "invalid request: sharesAmount is out of uint256 range"},
		{NewTransferSharesRequest(steth, recipient, new(big.Int).Lsh(big.NewInt(1), 256)), "invalid request: sharesAmount is out of uint256 range"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewTransferSharesRequest(steth, recipient, big.NewInt(0)).Validate())
	require.NoError(t, NewTransferSharesRequest(steth, recipient, maxUint256).Validate())
}

func TestTransferSharesFromRequestValidate(t *testing.T) {
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	sender := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	recipient := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	require.Equal(t, &TransferSharesFromRequest{Contract: steth, Sender: sender, Recipient: recipient, SharesAmount: big.NewInt(3)}, NewTransferSharesFromRequest(steth, sender, recipient, big.NewInt(3)))

	for _, tc := range []struct {
		req  *TransferSharesFromRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&TransferSharesFromRequest{}, "invalid request: contract is nil"},
		{NewTransferSharesFromRequest(steth, nil, recipient, big.NewInt(1)), "invalid request: sender is nil"},
		{NewTransferSharesFromRequest(steth, sender, nil, big.NewInt(1)), "invalid request: recipient is nil"},
		{NewTransferSharesFromRequest(steth, sender, recipient, nil), "invalid request: sharesAmount is nil"},
		{NewTransferSharesFromRequest(steth, sender, recipient, big.NewInt(-1)), "invalid request: sharesAmount is out of uint256 range"},
		{NewTransferSharesFromRequest(steth, sender, recipient, new(big.Int).Lsh(big.NewInt(1), 256)), "invalid request: sharesAmount is out of uint256 range"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewTransferSharesFromRequest(steth, sender, recipient, big.NewInt(0)).Validate())
	require.NoError(t, NewTransferSharesFromRequest(steth, sender, recipient, maxUint256).Validate())
}

func TestNewStakeLimitInfo(t *testing.T) {
	require.Equal(t, &StakeLimitInfo{
		IsStakingPaused:           true,
		IsStakingLimitSet:         false,
		CurrentStakeLimit:         big.NewInt(1),
		MaxStakeLimit:             big.NewInt(2),
		MaxStakeLimitGrowthBlocks: big.NewInt(3),
		PrevStakeLimit:            big.NewInt(4),
		PrevStakeBlockNumber:      big.NewInt(5),
	}, NewStakeLimitInfo(true, false, big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5)))
}

func TestNewLidoEvents(t *testing.T) {
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	from := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")

	require.Equal(t, &SubmittedEvent{Contract: steth, Sender: from, Amount: big.NewInt(7), Referral: to}, NewSubmittedEvent(steth, from, big.NewInt(7), to))
	require.Equal(t, &TransferSharesEvent{Contract: steth, From: from, To: to, SharesValue: big.NewInt(5)}, NewTransferSharesEvent(steth, from, to, big.NewInt(5)))
	require.Equal(t, &TokenRebasedEvent{
		Contract:           steth,
		ReportTimestamp:    big.NewInt(1),
		TimeElapsed:        big.NewInt(2),
		PreTotalShares:     big.NewInt(3),
		PreTotalEther:      big.NewInt(4),
		PostTotalShares:    big.NewInt(5),
		PostTotalEther:     big.NewInt(6),
		SharesMintedAsFees: big.NewInt(7),
	}, NewTokenRebasedEvent(steth, big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(6), big.NewInt(7)))
}
