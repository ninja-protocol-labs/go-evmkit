package v3

import (
	"math/big"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzPoolEncodeBorrowRoundTrip$' -fuzztime=10s ./protocols/aave/v3
func FuzzPoolEncodeBorrowRoundTrip(f *testing.F) {
	f.Add(make([]byte, 20), []byte{0x01}, uint8(2), uint16(0), make([]byte, 20))
	f.Add([]byte{0x42}, make([]byte, 32), uint8(1), uint16(65535), []byte{0xff})

	f.Fuzz(func(t *testing.T, assetRaw, amountRaw []byte, mode uint8, referral uint16, onBehalfRaw []byte) {
		if len(amountRaw) > 32 {
			amountRaw = amountRaw[len(amountRaw)-32:]
		}
		asset := types.NewAddressFromBytes(assetRaw)
		onBehalfOf := types.NewAddressFromBytes(onBehalfRaw)
		amount := new(big.Int).SetBytes(amountRaw)

		data, err := EncodeBorrow(asset, amount, InterestRateMode(mode), referral, onBehalfOf)
		require.NoError(t, err)
		sel := borrowFn.Selector()
		require.Equal(t, sel[:], data[:4])

		vals, err := borrowFn.DecodeCall(data)
		require.NoError(t, err)
		require.True(t, vals[0].(*types.Address).Equal(asset))
		require.Zero(t, amount.Cmp(vals[1].(*big.Int)))
		require.Equal(t, uint64(mode), vals[2].(*big.Int).Uint64())
		require.Equal(t, referral, vals[3].(uint16))
		require.True(t, vals[4].(*types.Address).Equal(onBehalfOf))
	})
}

// go test -run '^$' -fuzz '^FuzzPoolDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/aave/v3
func FuzzPoolDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0x2c, 0x52, 0x11, 0xc6})
	f.Add([]byte{0xd2, 0xf9, 0x3f, 0x12, 0x00})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, data []byte) {
		require.Error(t, DecodeError(data))
	})
}

// go test -run '^$' -fuzz '^FuzzPoolDecodeGetReserveDataNeverPanics$' -fuzztime=10s ./protocols/aave/v3
func FuzzPoolDecodeGetReserveDataNeverPanics(f *testing.F) {
	f.Add(make([]byte, 480))
	f.Add(make([]byte, 479))
	f.Add([]byte{0x01})

	f.Fuzz(func(t *testing.T, data []byte) {
		d, err := DecodeGetReserveData(data)
		if err != nil {
			require.Nil(t, d)
			return
		}
		require.NotNil(t, d.Configuration)
		require.NotNil(t, d.ATokenAddress)
	})
}

// go test -run '^$' -fuzz '^FuzzPoolDecodeGetReservesListNeverPanics$' -fuzztime=10s ./protocols/aave/v3
func FuzzPoolDecodeGetReservesListNeverPanics(f *testing.F) {
	f.Add(append(append(make([]byte, 31), 0x20), make([]byte, 32)...))
	f.Add([]byte{0x01})

	f.Fuzz(func(t *testing.T, data []byte) {
		list, err := DecodeGetReservesList(data)
		if err != nil {
			require.Nil(t, list)
			return
		}
		for i := range list {
			require.NotNil(t, list[i])
		}
	})
}

// go test -run '^$' -fuzz '^FuzzPoolSupplyRequestValidate$' -fuzztime=10s ./protocols/aave/v3
func FuzzPoolSupplyRequestValidate(f *testing.F) {
	f.Add([]byte{0x01}, false)
	f.Add(make([]byte, 33), true)

	f.Fuzz(func(t *testing.T, amountRaw []byte, negative bool) {
		weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
		amount := new(big.Int).SetBytes(amountRaw)
		if negative {
			amount.Neg(amount)
		}

		err := NewSupplyRequest(weth, weth, amount, weth, 0).Validate()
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
			_, err = EncodeSupply(weth, amount, weth, 0)
			require.NoError(t, err)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzPoolEncodeRepayWithPermitRoundTrip$' -fuzztime=10s ./protocols/aave/v3
func FuzzPoolEncodeRepayWithPermitRoundTrip(f *testing.F) {
	f.Add(make([]byte, 20), []byte{0x01}, uint8(2), make([]byte, 20), []byte{0x69, 0x55, 0xb9, 0x00}, make([]byte, 32), make([]byte, 32), false)
	f.Add([]byte{0x42}, make([]byte, 40), uint8(255), []byte{0xff}, make([]byte, 33), []byte{0x11}, []byte{0x22}, true)

	f.Fuzz(func(t *testing.T, assetRaw, amountRaw []byte, mode uint8, onBehalfRaw, deadlineRaw, rRaw, sRaw []byte, odd bool) {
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
		asset := types.NewAddressFromBytes(assetRaw)
		onBehalfOf := types.NewAddressFromBytes(onBehalfRaw)
		amount := new(big.Int).SetBytes(amountRaw)
		deadline := new(big.Int).SetBytes(deadlineRaw)

		data, err := EncodeRepayWithPermit(asset, amount, InterestRateMode(mode), onBehalfOf, deadline, sig)
		require.NoError(t, err)
		sel := repayWithPermitFn.Selector()
		require.Equal(t, sel[:], data[:4])

		vals, err := repayWithPermitFn.DecodeCall(data)
		require.NoError(t, err)
		require.True(t, vals[0].(*types.Address).Equal(asset))
		require.Zero(t, amount.Cmp(vals[1].(*big.Int)))
		require.Equal(t, uint64(mode), vals[2].(*big.Int).Uint64())
		require.True(t, vals[3].(*types.Address).Equal(onBehalfOf))
		require.Zero(t, deadline.Cmp(vals[4].(*big.Int)))
		require.Equal(t, uint8(27+v), vals[5].(uint8))
		require.Equal(t, sig.R().Bytes(), new(big.Int).SetBytes(vals[6].([]byte)).Bytes())
		require.Equal(t, sig.S().Bytes(), new(big.Int).SetBytes(vals[7].([]byte)).Bytes())

		supplyData, err := EncodeSupplyWithPermit(asset, amount, onBehalfOf, uint16(mode), deadline, sig)
		require.NoError(t, err)
		supplyVals, err := supplyWithPermitFn.DecodeCall(supplyData)
		require.NoError(t, err)
		require.Equal(t, vals[4:], supplyVals[4:])
	})
}

// go test -run '^$' -fuzz '^FuzzPoolRepayWithATokensRequestValidate$' -fuzztime=10s ./protocols/aave/v3
func FuzzPoolRepayWithATokensRequestValidate(f *testing.F) {
	f.Add([]byte{0x01}, false, uint8(2))
	f.Add(make([]byte, 33), true, uint8(1))
	f.Add([]byte{}, false, uint8(0))

	f.Fuzz(func(t *testing.T, amountRaw []byte, negative bool, mode uint8) {
		weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
		amount := new(big.Int).SetBytes(amountRaw)
		if negative {
			amount.Neg(amount)
		}

		err := NewRepayWithATokensRequest(weth, weth, amount, InterestRateMode(mode)).Validate()
		switch {
		case amount.Sign() < 0:
			require.EqualError(t, err, "invalid request: amount is negative")
		case amount.Sign() == 0:
			require.ErrorIs(t, err, ErrInvalidAmount)
		case amount.BitLen() > 256:
			require.EqualError(t, err, "invalid request: amount exceeds uint256")
		case InterestRateMode(mode) != InterestRateModeVariable:
			require.ErrorIs(t, err, ErrInvalidInterestRateModeSelected)
		default:
			require.NoError(t, err)
			data, err := EncodeRepayWithATokens(weth, amount, InterestRateMode(mode))
			require.NoError(t, err)
			vals, err := repayWithATokensFn.DecodeCall(data)
			require.NoError(t, err)
			require.Zero(t, amount.Cmp(vals[1].(*big.Int)))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzPoolDecodeEModeCategoryNeverPanics$' -fuzztime=10s ./protocols/aave/v3
func FuzzPoolDecodeEModeCategoryNeverPanics(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 96))
	f.Add(append(append(make([]byte, 31), 0x20), make([]byte, 160)...))

	f.Fuzz(func(t *testing.T, data []byte) {
		legacy, err := DecodeGetEModeCategoryData(data)
		if err == nil {
			require.NotNil(t, legacy.PriceSource)
		}
		config, err := DecodeGetEModeCategoryCollateralConfig(data)
		if err == nil {
			require.NotNil(t, config)
		}
		_, _ = DecodeGetEModeCategoryLabel(data)
		_, _ = DecodeGetIsEModeCategoryIsolated(data)
		bitmap, err := DecodeGetEModeCategoryCollateralBitmap(data)
		if err == nil {
			require.NoError(t, bitmap.Validate())
			for _, id := range bitmap.ReserveIDs() {
				enabled, err := bitmap.IsReserveEnabled(id)
				require.NoError(t, err)
				require.True(t, enabled)
			}
		}
	})
}

// go test -run '^$' -fuzz '^FuzzPoolEModeBitmapMatchesBits$' -fuzztime=10s ./protocols/aave/v3
func FuzzPoolEModeBitmapMatchesBits(f *testing.F) {
	f.Add([]byte{}, uint16(0))
	f.Add([]byte{0x18}, uint16(3))
	f.Add(make([]byte, 17), uint16(128))

	f.Fuzz(func(t *testing.T, raw []byte, id uint16) {
		if len(raw) > 32 {
			raw = raw[len(raw)-32:]
		}
		word := new(big.Int).SetBytes(raw)
		b := NewEModeBitmap(word)
		require.Equal(t, word.BitLen() > MaxReservesCount, b.Validate() != nil)

		enabled, err := b.IsReserveEnabled(id)
		if id >= MaxReservesCount {
			require.ErrorIs(t, err, ErrInvalidReserveIndex)
			require.False(t, enabled)
			return
		}
		require.NoError(t, err)
		require.Equal(t, word.Bit(int(id)) == 1, enabled)
		require.Equal(t, enabled, slices.Contains(b.ReserveIDs(), id))
	})
}

// go test -run '^$' -fuzz '^FuzzPoolExtractEModeEventsNeverPanics$' -fuzztime=10s ./protocols/aave/v3
func FuzzPoolExtractEModeEventsNeverPanics(f *testing.F) {
	f.Add(uint8(0), []byte{}, []byte{})
	f.Add(uint8(1), make([]byte, 32), make([]byte, 32))
	f.Add(uint8(2), make([]byte, 20), []byte{0x01})

	f.Fuzz(func(t *testing.T, kind uint8, topicRaw, data []byte) {
		events := []*abi.Event{userEModeSetEvent, positionManagerApprovedEvent, positionManagerRevokedEvent}
		topic0, ok := events[int(kind)%len(events)].Topic0()
		require.True(t, ok)
		topics := []types.Hash{*types.NewHashFromBytes(topic0[:]), *types.NewHashFromBytes(topicRaw)}
		if kind%2 == 1 {
			topics = append(topics, *types.NewHashFromBytes(data))
		}
		logs := []core.Log{{Address: types.ZeroAddress(), Topics: topics, Data: data}}

		modes, err := ExtractUserEModeSets(logs)
		if err == nil {
			require.LessOrEqual(t, len(modes), 1)
		}
		approvals, err := ExtractPositionManagerApprovals(logs)
		if err == nil {
			require.LessOrEqual(t, len(approvals), 1)
		}
		revocations, err := ExtractPositionManagerRevocations(logs)
		if err == nil {
			require.LessOrEqual(t, len(revocations), 1)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzPoolEModeRequestsValidate$' -fuzztime=10s ./protocols/aave/v3
func FuzzPoolEModeRequestsValidate(f *testing.F) {
	f.Add(make([]byte, 20), make([]byte, 20), uint8(0), true)
	f.Add([]byte{0x01}, []byte{0x02}, uint8(255), false)

	f.Fuzz(func(t *testing.T, contractRaw, userRaw []byte, category uint8, flag bool) {
		contract := types.NewAddressFromBytes(contractRaw)
		user := types.NewAddressFromBytes(userRaw)
		contractOK := !contract.IsZero()
		both := contractOK && !user.IsZero()

		require.Equal(t, contractOK, NewSetUserEModeRequest(contract, category).Validate() == nil)
		require.Equal(t, both, NewSetUserEModeOnBehalfOfRequest(contract, category, user).Validate() == nil)
		require.Equal(t, both, NewApprovePositionManagerRequest(contract, user, flag).Validate() == nil)
		require.Equal(t, both, NewRenouncePositionManagerRoleRequest(contract, user).Validate() == nil)
		require.Equal(t, both, NewSetUserUseReserveAsCollateralOnBehalfOfRequest(contract, user, flag, user).Validate() == nil)
		require.NoError(t, NewGetEModeCategoryRequest(contract, category).Validate())
		require.NoError(t, NewIsApprovedPositionManagerRequest(contract, user, user).Validate())
	})
}

// go test -run '^$' -fuzz '^FuzzUiPoolDataProviderDecodersNeverPanic$' -fuzztime=10s ./protocols/aave/v3
func FuzzUiPoolDataProviderDecodersNeverPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(append(append(make([]byte, 31), 0x40), make([]byte, 64)...))
	f.Add(append(append(make([]byte, 31), 0xa0), make([]byte, 160)...))
	f.Add(append(append(make([]byte, 31), 0x20), make([]byte, 32)...))

	f.Fuzz(func(t *testing.T, data []byte) {
		reserves, err := DecodeUiGetReservesData(data)
		if err == nil {
			require.LessOrEqual(t, len(reserves.Reserves), MaxReservesCount)
		}
		users, err := DecodeUiGetUserReservesData(data)
		if err == nil {
			require.LessOrEqual(t, len(users.Reserves), MaxReservesCount)
		}
		modes, err := DecodeUiGetEModes(data)
		if err == nil {
			require.LessOrEqual(t, len(modes), 255)
			for _, m := range modes {
				require.NoError(t, m.EMode.CollateralBitmap.Validate())
			}
		}
		list, err := DecodeUiGetReservesList(data)
		if err == nil {
			require.LessOrEqual(t, len(list), MaxReservesCount)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzUiGetUserReservesDataRoundTrip$' -fuzztime=10s ./protocols/aave/v3
func FuzzUiGetUserReservesDataRoundTrip(f *testing.F) {
	f.Add(uint8(0), []byte{}, uint8(0))
	f.Add(uint8(3), []byte{0x01, 0xff}, uint8(1))
	f.Add(uint8(128), make([]byte, 40), uint8(255))

	f.Fuzz(func(t *testing.T, count uint8, seed []byte, category uint8) {
		if len(seed) > 32 {
			seed = seed[:32]
		}
		n := int(count) % (MaxReservesCount + 1)
		elems := make([]any, n)
		for i := range n {
			b := byte(i)
			if len(seed) > 0 {
				b ^= seed[i%len(seed)]
			}
			elems[i] = []any{types.NewAddressFromBytes([]byte{b, byte(i)}), new(big.Int).SetBytes(seed), b%2 == 1, big.NewInt(int64(b))}
		}
		data, err := abi.Pack(abi.NewTypes(abi.Slice(uiUserReserveDataTuple), abi.Uint8), elems, category)
		require.NoError(t, err)

		got, err := DecodeUiGetUserReservesData(data)
		require.NoError(t, err)
		require.Len(t, got.Reserves, n)
		require.Equal(t, category, got.EModeCategory)
		for i := range n {
			want := elems[i].([]any)
			require.True(t, (&got.Reserves[i]).UnderlyingAsset.Equal(want[0].(*types.Address)))
			require.Zero(t, (&got.Reserves[i]).ScaledATokenBalance.Cmp(want[1].(*big.Int)))
			require.Equal(t, want[2].(bool), (&got.Reserves[i]).UsageAsCollateralEnabledOnUser)
			require.Zero(t, (&got.Reserves[i]).ScaledVariableDebt.Cmp(want[3].(*big.Int)))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzExtractLiquidationCallsRoundTrip$' -fuzztime=10s ./protocols/aave/v3
func FuzzExtractLiquidationCallsRoundTrip(f *testing.F) {
	f.Add(make([]byte, 20), make([]byte, 20), make([]byte, 20), make([]byte, 20), []byte{}, []byte{}, false)
	f.Add([]byte{0x42}, []byte{0xba}, []byte{0x83}, []byte{0x0a}, []byte{0x05, 0xf5, 0xe1, 0x00}, []byte{0xff}, true)

	f.Fuzz(func(t *testing.T, collateralRaw, debtRaw, userRaw, liquidatorRaw, debtToCoverRaw, collateralAmountRaw []byte, receiveAToken bool) {
		if len(debtToCoverRaw) > 32 {
			debtToCoverRaw = debtToCoverRaw[:32]
		}
		if len(collateralAmountRaw) > 32 {
			collateralAmountRaw = collateralAmountRaw[:32]
		}
		collateral := types.NewAddressFromBytes(collateralRaw)
		debt := types.NewAddressFromBytes(debtRaw)
		user := types.NewAddressFromBytes(userRaw)
		liquidator := types.NewAddressFromBytes(liquidatorRaw)
		debtToCover := new(big.Int).SetBytes(debtToCoverRaw)
		collateralAmount := new(big.Int).SetBytes(collateralAmountRaw)
		topic0, ok := liquidationCallEvent.Topic0()
		require.True(t, ok)
		data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Address, abi.Bool), debtToCover, collateralAmount, liquidator, receiveAToken)
		require.NoError(t, err)
		logs := []core.Log{{
			Address: user,
			Topics:  []types.Hash{*types.NewHashFromBytes(topic0[:]), *types.NewHashFromBytes(collateral.Bytes()), *types.NewHashFromBytes(debt.Bytes()), *types.NewHashFromBytes(user.Bytes())},
			Data:    data,
		}}

		got, err := ExtractLiquidationCalls(logs)
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.True(t, got[0].CollateralAsset.Equal(collateral))
		require.True(t, got[0].DebtAsset.Equal(debt))
		require.True(t, got[0].User.Equal(user))
		require.Zero(t, got[0].DebtToCover.Cmp(debtToCover))
		require.Zero(t, got[0].LiquidatedCollateralAmount.Cmp(collateralAmount))
		require.True(t, got[0].Liquidator.Equal(liquidator))
		require.Equal(t, receiveAToken, got[0].ReceiveAToken)

		logs[0].Data = append(data[:len(data)-1:len(data)-1], 0x02)
		_, err = ExtractLiquidationCalls(logs)
		require.Error(t, err)
	})
}
