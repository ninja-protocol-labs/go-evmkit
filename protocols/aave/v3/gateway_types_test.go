package v3

import (
	"bytes"
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestGatewayRequests(t *testing.T) {
	gateway := types.MustNewAddressFromHex("0x0568130e794429D2eEBC4dafE18f25Ff1a1ed8b6")
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	sig, err := types.NewSignatureFromBytes(append(append(bytes.Repeat([]byte{0x11}, 32), bytes.Repeat([]byte{0x22}, 32)...), 27))
	require.NoError(t, err)
	amount := big.NewInt(1_000)
	deadline := big.NewInt(1_800_000_000)

	r := NewGatewayRequest(gateway)
	require.Equal(t, gateway, r.Contract)
	require.NoError(t, r.Validate())

	d := NewDepositETHRequest(gateway, pool, user, amount, 7)
	require.Equal(t, &DepositETHRequest{Contract: gateway, Pool: pool, OnBehalfOf: user, Amount: amount, ReferralCode: 7}, d)
	require.NoError(t, d.Validate())

	w := NewWithdrawETHRequest(gateway, pool, MaxAmount(), user)
	require.Equal(t, &WithdrawETHRequest{Contract: gateway, Pool: pool, Amount: MaxAmount(), To: user}, w)
	require.NoError(t, w.Validate())

	rp := NewRepayETHRequest(gateway, pool, MaxAmount(), user)
	require.Equal(t, &RepayETHRequest{Contract: gateway, Pool: pool, Amount: MaxAmount(), OnBehalfOf: user}, rp)
	require.NoError(t, rp.Validate())

	b := NewBorrowETHRequest(gateway, pool, amount, 7)
	require.Equal(t, &BorrowETHRequest{Contract: gateway, Pool: pool, Amount: amount, ReferralCode: 7}, b)
	require.NoError(t, b.Validate())

	p := NewWithdrawETHWithPermitRequest(gateway, pool, amount, user, deadline, sig)
	require.Equal(t, &WithdrawETHWithPermitRequest{Contract: gateway, Pool: pool, Amount: amount, To: user, Deadline: deadline, Signature: sig}, p)
	require.NoError(t, p.Validate())
	require.NoError(t, NewWithdrawETHWithPermitRequest(gateway, pool, amount, user, big.NewInt(0), sig).Validate())
}

func TestGatewayRequestsRejectInvalidInput(t *testing.T) {
	gateway := types.MustNewAddressFromHex("0x0568130e794429D2eEBC4dafE18f25Ff1a1ed8b6")
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	sig, err := types.NewSignatureFromBytes(append(append(bytes.Repeat([]byte{0x11}, 32), bytes.Repeat([]byte{0x22}, 32)...), 27))
	require.NoError(t, err)
	one := big.NewInt(1)
	deadline := big.NewInt(1_800_000_000)
	wide := new(big.Int).Lsh(big.NewInt(1), 256)

	var nilGateway *GatewayRequest
	var nilDeposit *DepositETHRequest
	var nilWithdraw *WithdrawETHRequest
	var nilRepay *RepayETHRequest
	var nilBorrow *BorrowETHRequest
	var nilPermit *WithdrawETHWithPermitRequest
	for _, tc := range []struct {
		name   string
		err    error
		want   string
		amount bool
	}{
		{"gateway nil request", nilGateway.Validate(), "invalid request: request is nil", false},
		{"gateway nil contract", NewGatewayRequest(nil).Validate(), "invalid request: contract is nil", false},

		{"deposit nil request", nilDeposit.Validate(), "invalid request: request is nil", false},
		{"deposit nil contract", NewDepositETHRequest(nil, pool, user, one, 0).Validate(), "invalid request: contract is nil", false},
		{"deposit zero contract", NewDepositETHRequest(zero, pool, user, one, 0).Validate(), "invalid request: contract is the zero address", false},
		{"deposit nil pool", NewDepositETHRequest(gateway, nil, user, one, 0).Validate(), "invalid request: pool is nil", false},
		{"deposit zero pool", NewDepositETHRequest(gateway, zero, user, one, 0).Validate(), "invalid request: pool is the zero address", false},
		{"deposit nil onBehalfOf", NewDepositETHRequest(gateway, pool, nil, one, 0).Validate(), "invalid request: onBehalfOf is nil", false},
		{"deposit zero onBehalfOf", NewDepositETHRequest(gateway, pool, zero, one, 0).Validate(), "invalid request: onBehalfOf is the zero address", false},
		{"deposit nil amount", NewDepositETHRequest(gateway, pool, user, nil, 0).Validate(), "invalid request: amount is nil", false},
		{"deposit negative amount", NewDepositETHRequest(gateway, pool, user, big.NewInt(-1), 0).Validate(), "invalid request: amount is negative", false},
		{"deposit zero amount", NewDepositETHRequest(gateway, pool, user, big.NewInt(0), 0).Validate(), "invalid request: invalid amount: amount is zero", true},
		{"deposit wide amount", NewDepositETHRequest(gateway, pool, user, wide, 0).Validate(), "invalid request: amount exceeds uint256", false},

		{"withdraw nil request", nilWithdraw.Validate(), "invalid request: request is nil", false},
		{"withdraw nil contract", NewWithdrawETHRequest(nil, pool, one, user).Validate(), "invalid request: contract is nil", false},
		{"withdraw zero contract", NewWithdrawETHRequest(zero, pool, one, user).Validate(), "invalid request: contract is the zero address", false},
		{"withdraw nil pool", NewWithdrawETHRequest(gateway, nil, one, user).Validate(), "invalid request: pool is nil", false},
		{"withdraw zero pool", NewWithdrawETHRequest(gateway, zero, one, user).Validate(), "invalid request: pool is the zero address", false},
		{"withdraw nil amount", NewWithdrawETHRequest(gateway, pool, nil, user).Validate(), "invalid request: amount is nil", false},
		{"withdraw negative amount", NewWithdrawETHRequest(gateway, pool, big.NewInt(-1), user).Validate(), "invalid request: amount is negative", false},
		{"withdraw zero amount", NewWithdrawETHRequest(gateway, pool, big.NewInt(0), user).Validate(), "invalid request: invalid amount: amount is zero", true},
		{"withdraw wide amount", NewWithdrawETHRequest(gateway, pool, wide, user).Validate(), "invalid request: amount exceeds uint256", false},
		{"withdraw nil to", NewWithdrawETHRequest(gateway, pool, one, nil).Validate(), "invalid request: to is nil", false},
		{"withdraw zero to", NewWithdrawETHRequest(gateway, pool, one, zero).Validate(), "invalid request: to is the zero address", false},

		{"repay nil request", nilRepay.Validate(), "invalid request: request is nil", false},
		{"repay nil contract", NewRepayETHRequest(nil, pool, one, user).Validate(), "invalid request: contract is nil", false},
		{"repay zero contract", NewRepayETHRequest(zero, pool, one, user).Validate(), "invalid request: contract is the zero address", false},
		{"repay nil pool", NewRepayETHRequest(gateway, nil, one, user).Validate(), "invalid request: pool is nil", false},
		{"repay zero pool", NewRepayETHRequest(gateway, zero, one, user).Validate(), "invalid request: pool is the zero address", false},
		{"repay nil amount", NewRepayETHRequest(gateway, pool, nil, user).Validate(), "invalid request: amount is nil", false},
		{"repay negative amount", NewRepayETHRequest(gateway, pool, big.NewInt(-1), user).Validate(), "invalid request: amount is negative", false},
		{"repay zero amount", NewRepayETHRequest(gateway, pool, big.NewInt(0), user).Validate(), "invalid request: invalid amount: amount is zero", true},
		{"repay wide amount", NewRepayETHRequest(gateway, pool, wide, user).Validate(), "invalid request: amount exceeds uint256", false},
		{"repay nil onBehalfOf", NewRepayETHRequest(gateway, pool, one, nil).Validate(), "invalid request: onBehalfOf is nil", false},
		{"repay zero onBehalfOf", NewRepayETHRequest(gateway, pool, one, zero).Validate(), "invalid request: onBehalfOf is the zero address", false},

		{"borrow nil request", nilBorrow.Validate(), "invalid request: request is nil", false},
		{"borrow nil contract", NewBorrowETHRequest(nil, pool, one, 0).Validate(), "invalid request: contract is nil", false},
		{"borrow zero contract", NewBorrowETHRequest(zero, pool, one, 0).Validate(), "invalid request: contract is the zero address", false},
		{"borrow nil pool", NewBorrowETHRequest(gateway, nil, one, 0).Validate(), "invalid request: pool is nil", false},
		{"borrow zero pool", NewBorrowETHRequest(gateway, zero, one, 0).Validate(), "invalid request: pool is the zero address", false},
		{"borrow nil amount", NewBorrowETHRequest(gateway, pool, nil, 0).Validate(), "invalid request: amount is nil", false},
		{"borrow negative amount", NewBorrowETHRequest(gateway, pool, big.NewInt(-1), 0).Validate(), "invalid request: amount is negative", false},
		{"borrow zero amount", NewBorrowETHRequest(gateway, pool, big.NewInt(0), 0).Validate(), "invalid request: invalid amount: amount is zero", true},
		{"borrow wide amount", NewBorrowETHRequest(gateway, pool, wide, 0).Validate(), "invalid request: amount exceeds uint256", false},

		{"permit nil request", nilPermit.Validate(), "invalid request: request is nil", false},
		{"permit nil contract", NewWithdrawETHWithPermitRequest(nil, pool, one, user, deadline, sig).Validate(), "invalid request: contract is nil", false},
		{"permit zero contract", NewWithdrawETHWithPermitRequest(zero, pool, one, user, deadline, sig).Validate(), "invalid request: contract is the zero address", false},
		{"permit nil pool", NewWithdrawETHWithPermitRequest(gateway, nil, one, user, deadline, sig).Validate(), "invalid request: pool is nil", false},
		{"permit zero pool", NewWithdrawETHWithPermitRequest(gateway, zero, one, user, deadline, sig).Validate(), "invalid request: pool is the zero address", false},
		{"permit nil amount", NewWithdrawETHWithPermitRequest(gateway, pool, nil, user, deadline, sig).Validate(), "invalid request: amount is nil", false},
		{"permit negative amount", NewWithdrawETHWithPermitRequest(gateway, pool, big.NewInt(-1), user, deadline, sig).Validate(), "invalid request: amount is negative", false},
		{"permit zero amount", NewWithdrawETHWithPermitRequest(gateway, pool, big.NewInt(0), user, deadline, sig).Validate(), "invalid request: invalid amount: amount is zero", true},
		{"permit wide amount", NewWithdrawETHWithPermitRequest(gateway, pool, wide, user, deadline, sig).Validate(), "invalid request: amount exceeds uint256", false},
		{"permit nil to", NewWithdrawETHWithPermitRequest(gateway, pool, one, nil, deadline, sig).Validate(), "invalid request: to is nil", false},
		{"permit zero to", NewWithdrawETHWithPermitRequest(gateway, pool, one, zero, deadline, sig).Validate(), "invalid request: to is the zero address", false},
		{"permit nil deadline", NewWithdrawETHWithPermitRequest(gateway, pool, one, user, nil, sig).Validate(), "invalid request: deadline is nil", false},
		{"permit negative deadline", NewWithdrawETHWithPermitRequest(gateway, pool, one, user, big.NewInt(-1), sig).Validate(), "invalid request: deadline is out of uint256 range", false},
		{"permit wide deadline", NewWithdrawETHWithPermitRequest(gateway, pool, one, user, wide, sig).Validate(), "invalid request: deadline is out of uint256 range", false},
		{"permit nil signature", NewWithdrawETHWithPermitRequest(gateway, pool, one, user, deadline, nil).Validate(), "invalid request: signature is nil or empty", false},
		{"permit empty signature", NewWithdrawETHWithPermitRequest(gateway, pool, one, user, deadline, &types.Signature{}).Validate(), "invalid request: signature is nil or empty", false},
	} {
		require.ErrorIs(t, tc.err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, tc.err, tc.want, tc.name)
		require.Equal(t, tc.amount, errors.Is(tc.err, ErrInvalidAmount), tc.name)
	}
}
