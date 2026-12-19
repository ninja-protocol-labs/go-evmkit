package v3

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzGatewayRequestsValidate$' -fuzztime=10s ./protocols/aave/v3
func FuzzGatewayRequestsValidate(f *testing.F) {
	f.Add([]byte{0x01}, false)
	f.Add([]byte{}, false)
	f.Add(make([]byte, 33), true)
	f.Add(append([]byte{0x01}, make([]byte, 32)...), false)

	f.Fuzz(func(t *testing.T, amountRaw []byte, negative bool) {
		gateway := types.MustNewAddressFromHex("0x0568130e794429D2eEBC4dafE18f25Ff1a1ed8b6")
		pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
		user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
		amount := new(big.Int).SetBytes(amountRaw)
		if negative {
			amount.Neg(amount)
		}

		errs := []error{
			NewDepositETHRequest(gateway, pool, user, amount, 0).Validate(),
			NewWithdrawETHRequest(gateway, pool, amount, user).Validate(),
			NewRepayETHRequest(gateway, pool, amount, user).Validate(),
			NewBorrowETHRequest(gateway, pool, amount, 0).Validate(),
		}
		for _, err := range errs {
			switch {
			case amount.Sign() < 0:
				require.EqualError(t, err, "invalid request: amount is negative")
			case amount.Sign() == 0:
				require.ErrorIs(t, err, ErrInvalidAmount)
				require.EqualError(t, err, "invalid request: invalid amount: amount is zero")
			case amount.BitLen() > 256:
				require.EqualError(t, err, "invalid request: amount exceeds uint256")
			default:
				require.NoError(t, err)
			}
		}
		if amount.Sign() <= 0 || amount.BitLen() > 256 {
			return
		}

		withdraw, err := EncodeWithdrawETH(pool, amount, user)
		require.NoError(t, err)
		vals, err := gatewayWithdrawETHFn.DecodeCall(withdraw)
		require.NoError(t, err)
		require.Zero(t, amount.Cmp(vals[1].(*big.Int)))
		repay, err := EncodeRepayETH(pool, amount, user)
		require.NoError(t, err)
		require.Equal(t, withdraw[4:], repay[4:])
		borrow, err := EncodeBorrowETH(pool, amount, 0)
		require.NoError(t, err)
		require.Equal(t, withdraw[4:68], borrow[4:68])
	})
}

// go test -run '^$' -fuzz '^FuzzGatewayEncodeWithdrawETHWithPermitRoundTrip$' -fuzztime=10s ./protocols/aave/v3
func FuzzGatewayEncodeWithdrawETHWithPermitRoundTrip(f *testing.F) {
	f.Add(make([]byte, 20), []byte{0x01}, make([]byte, 20), []byte{0x6b, 0x49, 0xd2, 0x00}, make([]byte, 32), make([]byte, 32), uint16(7), false)
	f.Add([]byte{0x42}, make([]byte, 40), []byte{0xff}, make([]byte, 33), []byte{0x11}, []byte{0x22}, uint16(65535), true)

	f.Fuzz(func(t *testing.T, poolRaw, amountRaw, toRaw, deadlineRaw, rRaw, sRaw []byte, referral uint16, odd bool) {
		if len(amountRaw) > 32 {
			amountRaw = amountRaw[len(amountRaw)-32:]
		}
		if len(deadlineRaw) > 32 {
			deadlineRaw = deadlineRaw[len(deadlineRaw)-32:]
		}
		r, s := make([]byte, 32), make([]byte, 32)
		copy(r[32-min(len(rRaw), 32):], rRaw)
		copy(s[32-min(len(sRaw), 32):], sRaw)
		r[31] |= 0x01
		s[31] |= 0x01
		s[0] &= 0x7f
		v := byte(0)
		if odd {
			v = 1
		}
		sig, err := types.NewSignatureFromBytes(append(append(append([]byte{}, r...), s...), v))
		if err != nil {
			t.Skip()
		}
		pool := types.NewAddressFromBytes(poolRaw)
		to := types.NewAddressFromBytes(toRaw)
		amount := new(big.Int).SetBytes(amountRaw)
		deadline := new(big.Int).SetBytes(deadlineRaw)

		data, err := EncodeWithdrawETHWithPermit(pool, amount, to, deadline, sig)
		require.NoError(t, err)
		sel := gatewayWithdrawETHWithPermitFn.Selector()
		require.Equal(t, sel[:], data[:4])
		vals, err := gatewayWithdrawETHWithPermitFn.DecodeCall(data)
		require.NoError(t, err)
		require.True(t, vals[0].(*types.Address).Equal(pool))
		require.Zero(t, amount.Cmp(vals[1].(*big.Int)))
		require.True(t, vals[2].(*types.Address).Equal(to))
		require.Zero(t, deadline.Cmp(vals[3].(*big.Int)))
		require.Equal(t, uint8(27+v), vals[4].(uint8))
		require.Equal(t, sig.R().Bytes(), new(big.Int).SetBytes(vals[5].([]byte)).Bytes())
		require.Equal(t, sig.S().Bytes(), new(big.Int).SetBytes(vals[6].([]byte)).Bytes())

		deposit, err := EncodeDepositETH(pool, to, referral)
		require.NoError(t, err)
		depositVals, err := gatewayDepositETHFn.DecodeCall(deposit)
		require.NoError(t, err)
		require.True(t, depositVals[0].(*types.Address).Equal(pool))
		require.True(t, depositVals[1].(*types.Address).Equal(to))
		require.Equal(t, referral, depositVals[2].(uint16))
	})
}

// go test -run '^$' -fuzz '^FuzzGatewayDecodeAddressNeverPanics$' -fuzztime=10s ./protocols/aave/v3
func FuzzGatewayDecodeAddressNeverPanics(f *testing.F) {
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 31))
	f.Add(append([]byte{0x01}, make([]byte, 31)...))

	f.Fuzz(func(t *testing.T, data []byte) {
		weth, err := DecodeGatewayWETH(data)
		if err != nil {
			require.Nil(t, weth)
		}
		other, err2 := DecodeGetWETHAddress(data)
		require.Equal(t, err == nil, err2 == nil)
		if err == nil {
			require.GreaterOrEqual(t, len(data), 32)
			require.True(t, weth.Equal(other))
		}
	})
}
