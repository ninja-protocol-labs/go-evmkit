package kelp

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzDepositETHRoundTrip$' -fuzztime=10s ./protocols/kelp
func FuzzDepositETHRoundTrip(f *testing.F) {
	f.Add([]byte{0x05, 0x54, 0x3d, 0xf7, 0x29, 0xc0, 0x00}, []byte{0x01}, "ninja", false)
	f.Add(make([]byte, 32), []byte{}, "", false)
	f.Add(append([]byte{0x01}, make([]byte, 32)...), []byte{0x01}, "x", false)
	f.Add([]byte{0x01}, []byte{0x02}, "referral with spaces", true)

	f.Fuzz(func(t *testing.T, amountRaw, minRaw []byte, referral string, negative bool) {
		if len(amountRaw) > 40 {
			amountRaw = amountRaw[:40]
		}
		if len(minRaw) > 40 {
			minRaw = minRaw[:40]
		}
		if len(referral) > 256 {
			referral = referral[:256]
		}
		pool := types.MustNewAddressFromHex("0x036676389e48133B63a802f8635AD39E752D375D")
		amount := new(big.Int).SetBytes(amountRaw)
		minOut := new(big.Int).SetBytes(minRaw)
		if negative {
			minOut.Neg(minOut)
		}

		err := NewDepositETHRequest(pool, amount, minOut, referral).Validate()
		if amount.BitLen() > 256 || minOut.Sign() < 0 || minOut.BitLen() > 256 {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		data, err := EncodeDepositETH(minOut, referral)
		require.NoError(t, err)
		vals, err := depositETHFn.DecodeCall(data)
		require.NoError(t, err)
		require.Zero(t, minOut.Cmp(vals[0].(*big.Int)))
		require.Equal(t, referral, vals[1].(string))
	})
}

// go test -run '^$' -fuzz '^FuzzWithdrawRoundTrip$' -fuzztime=10s ./protocols/kelp
func FuzzWithdrawRoundTrip(f *testing.F) {
	f.Add([]byte{0xee, 0xee}, []byte{0x03, 0x8d, 0x7e, 0xa4, 0xc6, 0x80, 0x00}, "ninja")
	f.Add([]byte{}, []byte{}, "")
	f.Add(make([]byte, 20), append([]byte{0x01}, make([]byte, 32)...), "x")

	f.Fuzz(func(t *testing.T, assetRaw, amountRaw []byte, referral string) {
		if len(assetRaw) > 20 {
			assetRaw = assetRaw[:20]
		}
		if len(amountRaw) > 40 {
			amountRaw = amountRaw[:40]
		}
		if len(referral) > 256 {
			referral = referral[:256]
		}
		manager := types.MustNewAddressFromHex("0x62De59c08eB5dAE4b7E6F7a8cAd3006d6965ec16")
		asset := types.NewAddressFromBytes(assetRaw)
		amount := new(big.Int).SetBytes(amountRaw)

		err := NewWithdrawRequest(manager, asset, amount, referral).Validate()
		if asset.IsZero() || amount.BitLen() > 256 {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		data, err := EncodeInitiateWithdrawal(asset, amount, referral)
		require.NoError(t, err)
		vals, err := initiateWithdrawalFn.DecodeCall(data)
		require.NoError(t, err)
		require.True(t, vals[0].(*types.Address).Equal(asset))
		require.Zero(t, amount.Cmp(vals[1].(*big.Int)))
		require.Equal(t, referral, vals[2].(string))
		id, err := RequestID(asset, amount)
		require.NoError(t, err)
		require.Equal(t, core.Keccak256(append(asset.Bytes(), amount.FillBytes(make([]byte, 32))...)).String(), id.String())
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeReturnsNeverPanic$' -fuzztime=10s ./protocols/kelp
func FuzzDecodeReturnsNeverPanic(f *testing.F) {
	four, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4))
	require.NoError(f, err)
	list, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Address)), []any{types.MustNewAddressFromHex("0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE")})
	require.NoError(f, err)
	f.Add(four)
	f.Add(list)
	f.Add(make([]byte, 192))
	f.Add([]byte{0x01})
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1024 {
			data = data[:1024]
		}
		if spread, err := DecodeETHDistributionData(data); err == nil {
			require.NotNil(t, spread.InUnstakingVault)
		}
		if nonces, err := DecodeUserAssociatedNonces(data); err == nil {
			require.LessOrEqual(t, nonces.End.BitLen(), 128)
		}
		if user, err := DecodeUserWithdrawal(data); err == nil {
			require.NotNil(t, user.UserNonce)
		}
		if assets, err := DecodeSupportedAssetList(data); err == nil {
			require.LessOrEqual(t, len(assets)*32, len(data))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/kelp
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	packed, err := abi.Pack(abi.NewTypes(abi.String), "ERC20: insufficient allowance")
	require.NoError(f, err)
	f.Add(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...))
	f.Add([]byte{0x32, 0x11, 0x16, 0xdc})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1024 {
			data = data[:1024]
		}
		err := DecodeError(data)
		require.Error(t, err)
		if errors.Is(err, ErrUnknown) {
			return
		}
		if len(data) >= 4 {
			if _, ok := customErrors[abi.Selector(data[:4])]; ok {
				return
			}
		}
		reason, derr := abi.DecodeRevert(data)
		require.NoError(t, derr)
		require.Contains(t, revertReasons, reason)
	})
}

// go test -run '^$' -fuzz '^FuzzExtractEventsNeverPanic$' -fuzztime=10s ./protocols/kelp
func FuzzExtractEventsNeverPanic(f *testing.F) {
	f.Add([]byte{0x01}, uint8(2), make([]byte, 160))
	f.Add([]byte{}, uint8(1), []byte{0x01})
	f.Add([]byte{0xff}, uint8(4), make([]byte, 64))

	f.Fuzz(func(t *testing.T, topicRaw []byte, count uint8, data []byte) {
		if len(data) > 512 {
			data = data[:512]
		}
		n := int(count % 5)
		topics := make([]types.Hash, n)
		for i := range topics {
			(&topics[i]).SetBytes(topicRaw)
		}
		if n > 0 {
			topics[0] = *types.MustNewHashFromHex("0x8b0422d41caf5eb583695377e98b5041a1d241a7c80483cf182b1311c48c93b7")
		}
		logs := []core.Log{{Address: types.MustNewAddressFromHex("0x036676389e48133B63a802f8635AD39E752D375D"), Topics: topics, Data: data}}

		if events, err := ExtractETHDeposit(logs); err == nil {
			for i := range events {
				require.NotNil(t, (&events[i]).RSETHMintAmount)
			}
		}
		if events, err := ExtractAssetDeposit(logs); err == nil {
			require.Empty(t, events)
		}
		_, _ = ExtractReferralIDEmitted(logs)
		_, _ = ExtractAssetWithdrawalQueued(logs)
	})
}
