package morpho

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzVaultBundlesDepositRoundTrip$' -fuzztime=10s ./protocols/morpho
func FuzzVaultBundlesDepositRoundTrip(f *testing.F) {
	f.Add([]byte{0x0f, 0x42, 0x40}, []byte{0x03, 0x8d, 0x7e, 0xa4, 0xc6, 0x80, 0x00}, []byte{0x5a, 0xf3, 0x10, 0x7a, 0x40, 0x00}, []byte{0x71, 0x3f, 0xb3, 0x00}, uint8(1), []byte{0xaa}, false)
	f.Add([]byte{}, []byte{0x01}, []byte{}, []byte{}, uint8(0), []byte{}, false)
	f.Add(make([]byte, 33), make([]byte, 33), []byte{0x0d, 0xe0, 0xb6, 0xb3, 0xa7, 0x64, 0x00, 0x00}, make([]byte, 33), uint8(3), make([]byte, 64), true)

	f.Fuzz(func(t *testing.T, assetsRaw, priceRaw, pctRaw, deadlineRaw []byte, kind uint8, data []byte, negative bool) {
		if len(assetsRaw) > 33 {
			assetsRaw = assetsRaw[:33]
		}
		if len(priceRaw) > 33 {
			priceRaw = priceRaw[:33]
		}
		if len(pctRaw) > 32 {
			pctRaw = pctRaw[:32]
		}
		if len(deadlineRaw) > 33 {
			deadlineRaw = deadlineRaw[:33]
		}
		if len(data) > 256 {
			data = data[:256]
		}
		contract := types.MustNewAddressFromHex("0x2B08A911f48dE25A7e305D910Afb5597aBE8ea7B")
		vault := types.MustNewAddressFromHex("0xbeef0e0834849aCC03f0089F01f4F1Eeb06873C9")
		recipient := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
		assets := new(big.Int).SetBytes(assetsRaw)
		if negative {
			assets.Neg(assets)
		}
		price := new(big.Int).SetBytes(priceRaw)
		pct := new(big.Int).SetBytes(pctRaw)
		deadline := new(big.Int).SetBytes(deadlineRaw)
		permit := &TokenPermit{Kind: PermitKind(kind % 4), Data: data}
		fee := NewReferralFee(pct, recipient)

		err := NewVaultBundlesDepositRequest(contract, vault, assets, price, permit, fee, deadline).Validate()
		if !ops.IsUint(assets, 256) || assets.Sign() == 0 || !ops.IsUint(price, 256) || price.Sign() == 0 || !ops.IsUint(deadline, 256) || pct.Cmp(wad) >= 0 || permit.Kind > PermitKindPermit2 {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		calldata, err := EncodeVaultBundlesDeposit(vault, assets, price, permit, fee, deadline)
		require.NoError(t, err)
		vals, err := vaultBundlesDepositFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.True(t, vault.Equal(vals[0].(*types.Address)))
		require.Zero(t, assets.Cmp(vals[1].(*big.Int)))
		require.Zero(t, price.Cmp(vals[2].(*big.Int)))
		tp := vals[3].([]any)
		require.Equal(t, uint8(permit.Kind), tp[0].(uint8))
		require.Equal(t, append([]byte{}, data...), append([]byte{}, tp[1].([]byte)...))
		require.Zero(t, pct.Cmp(vals[4].(*big.Int)))
		require.True(t, recipient.Equal(vals[5].(*types.Address)))
		require.Zero(t, deadline.Cmp(vals[6].(*big.Int)))
	})
}

// go test -run '^$' -fuzz '^FuzzVaultBundlesWithdrawRoundTrip$' -fuzztime=10s ./protocols/morpho
func FuzzVaultBundlesWithdrawRoundTrip(f *testing.F) {
	f.Add([]byte{0x0f, 0x42, 0x40}, []byte{}, []byte{0x4c, 0x4b, 0x40}, []byte{0x02}, []byte{0x5a, 0xf3, 0x10, 0x7a, 0x40, 0x00}, true)
	f.Add([]byte{}, []byte{0x01}, []byte{}, []byte{}, []byte{}, false)
	f.Add([]byte{0x01}, []byte{0x01}, make([]byte, 33), make([]byte, 33), []byte{0x0d, 0xe0, 0xb6, 0xb3, 0xa7, 0x64, 0x00, 0x00}, true)

	f.Fuzz(func(t *testing.T, assetsRaw, sharesRaw, valueRaw, nonceRaw, pctRaw []byte, signed bool) {
		if len(assetsRaw) > 33 {
			assetsRaw = assetsRaw[:33]
		}
		if len(sharesRaw) > 33 {
			sharesRaw = sharesRaw[:33]
		}
		if len(valueRaw) > 33 {
			valueRaw = valueRaw[:33]
		}
		if len(nonceRaw) > 33 {
			nonceRaw = nonceRaw[:33]
		}
		if len(pctRaw) > 32 {
			pctRaw = pctRaw[:32]
		}
		contract := types.MustNewAddressFromHex("0x2B08A911f48dE25A7e305D910Afb5597aBE8ea7B")
		vault := types.MustNewAddressFromHex("0xbeef0e0834849aCC03f0089F01f4F1Eeb06873C9")
		recipient := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
		r, ok := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
		require.True(t, ok)
		s, ok := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
		require.True(t, ok)
		sig, err := types.NewSignatureFromRSV(r, s, 1)
		require.NoError(t, err)
		if !signed {
			sig = nil
		}
		assets := new(big.Int).SetBytes(assetsRaw)
		shares := new(big.Int).SetBytes(sharesRaw)
		value := new(big.Int).SetBytes(valueRaw)
		nonce := new(big.Int).SetBytes(nonceRaw)
		pct := new(big.Int).SetBytes(pctRaw)
		deadline := big.NewInt(1_900_000_000)
		permit := NewSharesPermit(value, nonce, deadline, sig)
		fee := NewReferralFee(pct, recipient)

		err = NewVaultBundlesWithdrawRequest(contract, vault, assets, shares, permit, fee, deadline).Validate()
		if !ops.IsUint(assets, 256) || !ops.IsUint(shares, 256) || (assets.Sign() == 0) == (shares.Sign() == 0) || !ops.IsUint(value, 256) || !ops.IsUint(nonce, 256) || pct.Cmp(wad) >= 0 {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		calldata, err := EncodeVaultBundlesWithdraw(vault, assets, shares, permit, fee, deadline)
		require.NoError(t, err)
		vals, err := vaultBundlesWithdrawFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.True(t, vault.Equal(vals[0].(*types.Address)))
		require.Zero(t, assets.Cmp(vals[1].(*big.Int)))
		require.Zero(t, shares.Cmp(vals[2].(*big.Int)))
		sp := vals[3].([]any)
		require.Zero(t, value.Cmp(sp[0].(*big.Int)))
		require.Zero(t, nonce.Cmp(sp[1].(*big.Int)))
		require.Zero(t, deadline.Cmp(sp[2].(*big.Int)))
		if signed {
			rb, sb := sig.RBytes(), sig.SBytes()
			require.Equal(t, sig.LegacyVByte(), sp[3].(uint8))
			require.Equal(t, rb[:], sp[4].([]byte))
			require.Equal(t, sb[:], sp[5].([]byte))
		} else {
			require.Equal(t, uint8(0), sp[3].(uint8))
			require.Equal(t, make([]byte, 32), sp[4].([]byte))
			require.Equal(t, make([]byte, 32), sp[5].([]byte))
		}
		require.Zero(t, pct.Cmp(vals[4].(*big.Int)))
		require.True(t, recipient.Equal(vals[5].(*types.Address)))
		require.Zero(t, deadline.Cmp(vals[6].(*big.Int)))
	})
}

// go test -run '^$' -fuzz '^FuzzVaultExitForceWithdrawRoundTrip$' -fuzztime=10s ./protocols/morpho
func FuzzVaultExitForceWithdrawRoundTrip(f *testing.F) {
	f.Add([]byte{0x0f, 0x42, 0x40}, []byte{0x03, 0x8d, 0x7e, 0xa4, 0xc6, 0x80, 0x00}, []byte{0x11}, false, false)
	f.Add([]byte{}, []byte{}, []byte{}, true, false)
	f.Add(make([]byte, 33), make([]byte, 33), make([]byte, 20), false, true)

	f.Fuzz(func(t *testing.T, exitRaw, priceRaw, adapterRaw []byte, noPermit, negative bool) {
		if len(exitRaw) > 33 {
			exitRaw = exitRaw[:33]
		}
		if len(priceRaw) > 33 {
			priceRaw = priceRaw[:33]
		}
		if len(adapterRaw) > 20 {
			adapterRaw = adapterRaw[:20]
		}
		contract := types.MustNewAddressFromHex("0xE52E169C342C096C4949ABb944DC9f30E3F5Ea84")
		vault := types.MustNewAddressFromHex("0xbeef0e0834849aCC03f0089F01f4F1Eeb06873C9")
		adapter := types.NewAddressFromBytes(adapterRaw)
		exit := new(big.Int).SetBytes(exitRaw)
		price := new(big.Int).SetBytes(priceRaw)
		if negative {
			price.Neg(price)
		}
		deadline := big.NewInt(1_900_000_000)
		permit := NewSharesPermit(big.NewInt(7), big.NewInt(0), deadline, nil)
		if noPermit {
			permit = nil
		}

		err := NewVaultExitForceWithdrawRequest(contract, vault, adapter, exit, price, permit, nil, deadline).Validate()
		if adapter.IsZero() || !ops.IsUint(exit, 256) || exit.Sign() == 0 || !ops.IsUint(price, 256) {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		calldata, err := EncodeVaultExitForceWithdraw(vault, adapter, exit, price, permit, nil, deadline)
		require.NoError(t, err)
		vals, err := vaultExitForceWithdrawFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.True(t, vault.Equal(vals[0].(*types.Address)))
		require.True(t, adapter.Equal(vals[1].(*types.Address)))
		require.Zero(t, exit.Cmp(vals[2].(*big.Int)))
		require.Zero(t, price.Cmp(vals[3].(*big.Int)))
		sp := vals[4].([]any)
		if noPermit {
			require.Zero(t, sp[0].(*big.Int).Sign())
			require.Zero(t, sp[2].(*big.Int).Sign())
		} else {
			require.Zero(t, sp[0].(*big.Int).Cmp(big.NewInt(7)))
			require.Zero(t, sp[2].(*big.Int).Cmp(deadline))
		}
		require.Zero(t, vals[5].(*big.Int).Sign())
		require.True(t, vals[6].(*types.Address).IsZero())
		require.Zero(t, deadline.Cmp(vals[7].(*big.Int)))
	})
}

// go test -run '^$' -fuzz '^FuzzBlueBundlesSupplyRoundTrip$' -fuzztime=10s ./protocols/morpho
func FuzzBlueBundlesSupplyRoundTrip(f *testing.F) {
	f.Add([]byte{0x27, 0x10}, []byte{0x0b, 0xef, 0x55, 0xa4, 0xc2, 0x65, 0x80, 0x00}, []byte{0x5a, 0xf3, 0x10, 0x7a, 0x40, 0x00}, uint8(2), []byte{0x01, 0x02})
	f.Add([]byte{}, []byte{}, []byte{}, uint8(0), []byte{})
	f.Add(make([]byte, 33), make([]byte, 33), []byte{0x0d, 0xe0, 0xb6, 0xb3, 0xa7, 0x64, 0x00, 0x00}, uint8(7), make([]byte, 96))

	f.Fuzz(func(t *testing.T, assetsRaw, lltvRaw, pctRaw []byte, kind uint8, data []byte) {
		if len(assetsRaw) > 33 {
			assetsRaw = assetsRaw[:33]
		}
		if len(lltvRaw) > 33 {
			lltvRaw = lltvRaw[:33]
		}
		if len(pctRaw) > 32 {
			pctRaw = pctRaw[:32]
		}
		if len(data) > 256 {
			data = data[:256]
		}
		contract := types.MustNewAddressFromHex("0x4D28D900e381eCE4B351302f1Abe588496793A2b")
		loan := types.MustNewAddressFromHex("0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913")
		collateral := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
		oracle := types.MustNewAddressFromHex("0xFEa2D58cEfCb9fcb597723c6bAE66fFE4193aFE4")
		irm := types.MustNewAddressFromHex("0x46415998764C29aB2a25CbeA6254146D50D22687")
		recipient := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
		lltv := new(big.Int).SetBytes(lltvRaw)
		params := NewMarketParams(loan, collateral, oracle, irm, lltv)
		assets := new(big.Int).SetBytes(assetsRaw)
		pct := new(big.Int).SetBytes(pctRaw)
		deadline := big.NewInt(1_900_000_000)
		permit := &TokenPermit{Kind: PermitKind(kind), Data: data}
		fee := NewReferralFee(pct, recipient)

		err := NewBlueBundlesSupplyRequest(contract, params, assets, permit, fee, deadline).Validate()
		if params.Validate() != nil || !ops.IsUint(assets, 256) || assets.Sign() == 0 || pct.Cmp(wad) >= 0 || permit.Kind > PermitKindPermit2 {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		calldata, err := EncodeBlueBundlesSupply(params, assets, permit, fee, deadline)
		require.NoError(t, err)
		vals, err := blueBundlesSupplyFn.DecodeCall(calldata)
		require.NoError(t, err)
		mp := vals[0].([]any)
		require.True(t, loan.Equal(mp[0].(*types.Address)))
		require.True(t, collateral.Equal(mp[1].(*types.Address)))
		require.True(t, oracle.Equal(mp[2].(*types.Address)))
		require.True(t, irm.Equal(mp[3].(*types.Address)))
		require.Zero(t, lltv.Cmp(mp[4].(*big.Int)))
		require.Zero(t, assets.Cmp(vals[1].(*big.Int)))
		tp := vals[2].([]any)
		require.Equal(t, uint8(permit.Kind), tp[0].(uint8))
		require.Equal(t, append([]byte{}, data...), append([]byte{}, tp[1].([]byte)...))
		require.Zero(t, pct.Cmp(vals[3].(*big.Int)))
		require.True(t, recipient.Equal(vals[4].(*types.Address)))
		require.Zero(t, deadline.Cmp(vals[5].(*big.Int)))
	})
}

// go test -run '^$' -fuzz '^FuzzBlueBundlesWithdrawRoundTrip$' -fuzztime=10s ./protocols/morpho
func FuzzBlueBundlesWithdrawRoundTrip(f *testing.F) {
	f.Add([]byte{0x27, 0x10}, []byte{}, []byte{0x0f, 0x42, 0x40}, uint64(1_000_000_000_000_000), []byte{0x03}, true, false, false)
	f.Add([]byte{}, []byte{0x01}, []byte{}, uint64(0), []byte{}, false, true, false)
	f.Add([]byte{0x01}, []byte{}, make([]byte, 17), uint64(1), make([]byte, 33), true, false, true)

	f.Fuzz(func(t *testing.T, assetsRaw, sharesRaw, moveRaw []byte, penalty uint64, nonceRaw []byte, signed, fromIdle, otherLoan bool) {
		if len(assetsRaw) > 33 {
			assetsRaw = assetsRaw[:33]
		}
		if len(sharesRaw) > 33 {
			sharesRaw = sharesRaw[:33]
		}
		if len(moveRaw) > 17 {
			moveRaw = moveRaw[:17]
		}
		if len(nonceRaw) > 33 {
			nonceRaw = nonceRaw[:33]
		}
		contract := types.MustNewAddressFromHex("0x4D28D900e381eCE4B351302f1Abe588496793A2b")
		loan := types.MustNewAddressFromHex("0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913")
		other := types.MustNewAddressFromHex("0x50c5725949A6F0c72E6C4a641F24049A917DB0Cb")
		collateral := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
		oracle := types.MustNewAddressFromHex("0xFEa2D58cEfCb9fcb597723c6bAE66fFE4193aFE4")
		irm := types.MustNewAddressFromHex("0x46415998764C29aB2a25CbeA6254146D50D22687")
		vault := types.MustNewAddressFromHex("0xbeef0e0834849aCC03f0089F01f4F1Eeb06873C9")
		adapter := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
		sourceAdapter := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
		r, ok := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
		require.True(t, ok)
		s, ok := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
		require.True(t, ok)
		sig, err := types.NewSignatureFromRSV(r, s, 0)
		require.NoError(t, err)
		if !signed {
			sig = nil
		}
		params := NewMarketParams(loan, collateral, oracle, irm, big.NewInt(860_000_000_000_000_000))
		target := NewMarketParams(loan, collateral, oracle, irm, big.NewInt(915_000_000_000_000_000))
		if otherLoan {
			target = NewMarketParams(other, collateral, oracle, irm, big.NewInt(915_000_000_000_000_000))
		}
		source := NewMarketParams(loan, other, oracle, irm, big.NewInt(770_000_000_000_000_000))
		move := new(big.Int).SetBytes(moveRaw)
		allocation := NewReallocation(vault, sourceAdapter, source, adapter, target, move, penalty)
		if fromIdle {
			allocation = NewIdleAllocation(vault, adapter, target, move, penalty)
		}
		reallocations := []PublicAllocation{*allocation}
		assets := new(big.Int).SetBytes(assetsRaw)
		shares := new(big.Int).SetBytes(sharesRaw)
		nonce := new(big.Int).SetBytes(nonceRaw)
		deadline := big.NewInt(1_900_000_000)
		authorization := NewSignedAuthorization(nonce, deadline, sig)

		err = NewBlueBundlesWithdrawRequest(contract, params, assets, shares, authorization, reallocations, nil, deadline).Validate()
		penaltyAssets := new(big.Int).Div(new(big.Int).Add(new(big.Int).Mul(move, new(big.Int).SetUint64(penalty)), new(big.Int).Sub(wad, big.NewInt(1))), wad)
		if !ops.IsUint(assets, 256) || !ops.IsUint(shares, 256) || (assets.Sign() == 0) == (shares.Sign() == 0) || !ops.IsUint(nonce, 256) || !ops.IsUint(move, 128) || penalty > 1_000_000_000_000_000_000 || otherLoan || (assets.Sign() > 0 && penaltyAssets.Cmp(assets) > 0) {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		calldata, err := EncodeBlueBundlesWithdraw(params, assets, shares, authorization, reallocations, nil, deadline)
		require.NoError(t, err)
		vals, err := blueBundlesWithdrawFn.DecodeCall(calldata)
		require.NoError(t, err)
		mp := vals[0].([]any)
		require.True(t, loan.Equal(mp[0].(*types.Address)))
		require.Zero(t, params.Lltv.Cmp(mp[4].(*big.Int)))
		require.Zero(t, assets.Cmp(vals[1].(*big.Int)))
		require.Zero(t, shares.Cmp(vals[2].(*big.Int)))
		auth := vals[3].([]any)
		sv := auth[0].([]any)
		if signed {
			rb, sb := sig.RBytes(), sig.SBytes()
			require.Equal(t, sig.LegacyVByte(), sv[0].(uint8))
			require.Equal(t, rb[:], sv[1].([]byte))
			require.Equal(t, sb[:], sv[2].([]byte))
		} else {
			require.Equal(t, uint8(0), sv[0].(uint8))
			require.Equal(t, make([]byte, 32), sv[1].([]byte))
		}
		require.Zero(t, nonce.Cmp(auth[1].(*big.Int)))
		require.Zero(t, deadline.Cmp(auth[2].(*big.Int)))
		allocations := vals[4].([]any)
		require.Len(t, allocations, 1)
		a := allocations[0].([]any)
		require.True(t, vault.Equal(a[0].(*types.Address)))
		require.True(t, adapter.Equal(a[1].(*types.Address)))
		require.Zero(t, target.Lltv.Cmp(a[2].([]any)[4].(*big.Int)))
		require.Equal(t, fromIdle, a[3].(bool))
		if fromIdle {
			require.True(t, a[4].(*types.Address).IsZero())
			require.True(t, a[5].([]any)[0].(*types.Address).IsZero())
			require.Zero(t, a[5].([]any)[4].(*big.Int).Sign())
		} else {
			require.True(t, sourceAdapter.Equal(a[4].(*types.Address)))
			require.True(t, other.Equal(a[5].([]any)[1].(*types.Address)))
			require.Zero(t, source.Lltv.Cmp(a[5].([]any)[4].(*big.Int)))
		}
		require.Zero(t, move.Cmp(a[6].(*big.Int)))
		require.Equal(t, penalty, a[7].(uint64))
		require.Zero(t, vals[5].(*big.Int).Sign())
		require.True(t, vals[6].(*types.Address).IsZero())
		require.Zero(t, deadline.Cmp(vals[7].(*big.Int)))
	})
}

// go test -run '^$' -fuzz '^FuzzBlueBundlesBorrowRoundTrip$' -fuzztime=10s ./protocols/morpho
func FuzzBlueBundlesBorrowRoundTrip(f *testing.F) {
	f.Add([]byte{0x5a, 0xf3, 0x10, 0x7a, 0x40, 0x00}, []byte{0x27, 0x10}, []byte{0x0b, 0xef, 0x55, 0xa4, 0xc2, 0x65, 0x80, 0x00}, []byte{0x5a, 0xf3, 0x10, 0x7a, 0x40, 0x00}, true)
	f.Add([]byte{}, []byte{}, []byte{}, []byte{}, false)
	f.Add([]byte{0x01}, []byte{}, make([]byte, 33), []byte{0x0d, 0xe0, 0xb6, 0xb3, 0xa7, 0x64, 0x00, 0x00}, true)

	f.Fuzz(func(t *testing.T, collateralRaw, borrowRaw, ltvRaw, pctRaw []byte, withReallocation bool) {
		if len(collateralRaw) > 33 {
			collateralRaw = collateralRaw[:33]
		}
		if len(borrowRaw) > 33 {
			borrowRaw = borrowRaw[:33]
		}
		if len(ltvRaw) > 33 {
			ltvRaw = ltvRaw[:33]
		}
		if len(pctRaw) > 32 {
			pctRaw = pctRaw[:32]
		}
		contract := types.MustNewAddressFromHex("0x4D28D900e381eCE4B351302f1Abe588496793A2b")
		loan := types.MustNewAddressFromHex("0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913")
		collateralToken := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
		oracle := types.MustNewAddressFromHex("0xFEa2D58cEfCb9fcb597723c6bAE66fFE4193aFE4")
		irm := types.MustNewAddressFromHex("0x46415998764C29aB2a25CbeA6254146D50D22687")
		vault := types.MustNewAddressFromHex("0xbeef0e0834849aCC03f0089F01f4F1Eeb06873C9")
		adapter := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
		recipient := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
		params := NewMarketParams(loan, collateralToken, oracle, irm, big.NewInt(860_000_000_000_000_000))
		var reallocations []PublicAllocation
		if withReallocation {
			reallocations = []PublicAllocation{*NewIdleAllocation(vault, adapter, params, big.NewInt(5_000), 0)}
		}
		collateral := new(big.Int).SetBytes(collateralRaw)
		borrow := new(big.Int).SetBytes(borrowRaw)
		ltv := new(big.Int).SetBytes(ltvRaw)
		pct := new(big.Int).SetBytes(pctRaw)
		deadline := big.NewInt(1_900_000_000)
		fee := NewReferralFee(pct, recipient)

		err := NewBlueBundlesBorrowRequest(contract, params, collateral, borrow, ltv, nil, nil, reallocations, fee, deadline).Validate()
		if !ops.IsUint(collateral, 256) || !ops.IsUint(borrow, 256) || (collateral.Sign() == 0 && borrow.Sign() == 0) || (borrow.Sign() == 0 && withReallocation) || !ops.IsUint(ltv, 256) || pct.Cmp(wad) >= 0 {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		calldata, err := EncodeBlueBundlesSupplyCollateralAndBorrow(params, collateral, borrow, ltv, nil, nil, reallocations, fee, deadline)
		require.NoError(t, err)
		vals, err := blueBundlesSupplyCollateralAndBorrowFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.True(t, loan.Equal(vals[0].([]any)[0].(*types.Address)))
		require.Zero(t, collateral.Cmp(vals[1].(*big.Int)))
		require.Zero(t, borrow.Cmp(vals[2].(*big.Int)))
		require.Zero(t, ltv.Cmp(vals[3].(*big.Int)))
		tp := vals[4].([]any)
		require.Equal(t, uint8(PermitKindNone), tp[0].(uint8))
		require.Empty(t, tp[1].([]byte))
		auth := vals[5].([]any)
		require.Zero(t, auth[1].(*big.Int).Sign())
		require.Zero(t, auth[2].(*big.Int).Sign())
		require.Len(t, vals[6].([]any), len(reallocations))
		require.Zero(t, pct.Cmp(vals[7].(*big.Int)))
		require.True(t, recipient.Equal(vals[8].(*types.Address)))
		require.Zero(t, deadline.Cmp(vals[9].(*big.Int)))
	})
}

// go test -run '^$' -fuzz '^FuzzBundlesMathMatchesReference$' -fuzztime=10s ./protocols/morpho
func FuzzBundlesMathMatchesReference(f *testing.F) {
	f.Add([]byte{0x0f, 0x42, 0x40}, []byte{0x0d, 0xe0, 0xb6, 0xb3, 0xa7, 0x64, 0x00, 0x00}, uint64(1_000_000_000_000_000), []byte{0x5a, 0xf3, 0x10, 0x7a, 0x40, 0x00})
	f.Add([]byte{}, []byte{0x01}, uint64(0), []byte{})
	f.Add(make([]byte, 16), make([]byte, 32), uint64(1)<<63, []byte{0x0d, 0xe0, 0xb6, 0xb3, 0xa7, 0x63, 0xff, 0xff})

	f.Fuzz(func(t *testing.T, assetsRaw, sharesRaw []byte, penalty uint64, pctRaw []byte) {
		if len(assetsRaw) > 16 {
			assetsRaw = assetsRaw[:16]
		}
		if len(sharesRaw) > 32 {
			sharesRaw = sharesRaw[:32]
		}
		if len(pctRaw) > 8 {
			pctRaw = pctRaw[:8]
		}
		assets := new(big.Int).SetBytes(assetsRaw)
		shares := new(big.Int).SetBytes(sharesRaw)
		pct := new(big.Int).Mod(new(big.Int).SetBytes(pctRaw), wad)
		fee := NewReferralFee(pct, types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333"))

		deducted, err := fee.Deduct(assets)
		require.NoError(t, err)
		require.Zero(t, deducted.Cmp(new(big.Int).Div(new(big.Int).Mul(assets, pct), wad)))
		require.LessOrEqual(t, deducted.Cmp(assets), 0)
		onTop, err := fee.OnTop(assets)
		require.NoError(t, err)
		require.Zero(t, onTop.Cmp(new(big.Int).Div(new(big.Int).Mul(assets, pct), new(big.Int).Sub(wad, pct))))
		require.GreaterOrEqual(t, onTop.Cmp(deducted), 0)

		allocations := []PublicAllocation{{Assets: assets, Penalty: penalty}, {Assets: assets, Penalty: penalty}}
		total, err := PenaltyAssets(allocations)
		require.NoError(t, err)
		product := new(big.Int).Mul(assets, new(big.Int).SetUint64(penalty))
		each, rem := new(big.Int).QuoRem(product, wad, new(big.Int))
		if rem.Sign() > 0 {
			each.Add(each, big.NewInt(1))
		}
		require.Zero(t, total.Cmp(new(big.Int).Mul(each, big.NewInt(2))))

		scaled := new(big.Int).Mul(assets, ops.Pow10(27))
		deposit, err := DepositSharePriceE27(assets, shares)
		exit, exitErr := ExitSharePriceE27(assets, shares)
		if shares.Sign() == 0 {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.ErrorIs(t, exitErr, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, exitErr)
		if new(big.Int).Sub(new(big.Int).Add(scaled, shares), big.NewInt(1)).BitLen() > 256 {
			require.ErrorIs(t, err, ErrMathReverts)
			return
		}
		require.NoError(t, err)
		floor, rem := new(big.Int).QuoRem(scaled, shares, new(big.Int))
		require.Zero(t, exit.Cmp(floor))
		if rem.Sign() > 0 {
			floor.Add(floor, big.NewInt(1))
		}
		require.Zero(t, deposit.Cmp(floor))
		require.LessOrEqual(t, new(big.Int).Sub(deposit, exit).Int64(), int64(1))
	})
}

// go test -run '^$' -fuzz '^FuzzAdapterMarketIDIsDeterministic$' -fuzztime=10s ./protocols/morpho
func FuzzAdapterMarketIDIsDeterministic(f *testing.F) {
	f.Add([]byte{0x11}, []byte{0x83, 0x35}, []byte{0x0b, 0xef, 0x55, 0xa4, 0xc2, 0x65, 0x80, 0x00})
	f.Add([]byte{}, []byte{}, []byte{})
	f.Add(make([]byte, 20), make([]byte, 20), make([]byte, 33))

	f.Fuzz(func(t *testing.T, adapterRaw, loanRaw, lltvRaw []byte) {
		if len(adapterRaw) > 20 {
			adapterRaw = adapterRaw[:20]
		}
		if len(loanRaw) > 20 {
			loanRaw = loanRaw[:20]
		}
		if len(lltvRaw) > 33 {
			lltvRaw = lltvRaw[:33]
		}
		adapter := types.NewAddressFromBytes(adapterRaw)
		loan := types.NewAddressFromBytes(loanRaw)
		collateral := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
		oracle := types.MustNewAddressFromHex("0xFEa2D58cEfCb9fcb597723c6bAE66fFE4193aFE4")
		irm := types.MustNewAddressFromHex("0x46415998764C29aB2a25CbeA6254146D50D22687")
		lltv := new(big.Int).SetBytes(lltvRaw)
		params := NewMarketParams(loan, collateral, oracle, irm, lltv)

		id, err := AdapterMarketID(adapter, params)
		if !ops.IsUint(lltv, 256) {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)
		again, err := AdapterMarketID(adapter, NewMarketParams(loan, collateral, oracle, irm, new(big.Int).Set(lltv)))
		require.NoError(t, err)
		require.Equal(t, id, again)

		encoded, err := abi.Pack(abi.NewTypes(abi.String, abi.Address, abi.Tuple(abi.Address, abi.Address, abi.Address, abi.Address, abi.Uint256)), "this/marketParams", adapter, []any{loan, collateral, oracle, irm, lltv})
		require.NoError(t, err)
		require.Equal(t, core.Keccak256(encoded), id)

		other, err := AdapterMarketID(types.NewAddressFromBytes(append([]byte{0x01}, make([]byte, 19)...)), params)
		require.NoError(t, err)
		if !adapter.Equal(types.NewAddressFromBytes(append([]byte{0x01}, make([]byte, 19)...))) {
			require.NotEqual(t, id, other)
		}
	})
}
