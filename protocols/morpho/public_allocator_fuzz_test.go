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

// go test -run '^$' -fuzz '^FuzzPublicAllocationRoundTrip$' -fuzztime=10s ./protocols/morpho
func FuzzPublicAllocationRoundTrip(f *testing.F) {
	f.Add([]byte{0x0f, 0x42, 0x40}, uint64(1_000_000_000_000_000), []byte{0x11}, false, false)
	f.Add([]byte{}, uint64(0), []byte{}, true, false)
	f.Add(make([]byte, 17), uint64(1)<<63, make([]byte, 20), false, true)

	f.Fuzz(func(t *testing.T, assetsRaw []byte, penalty uint64, adapterRaw []byte, fromIdle, otherLoan bool) {
		if len(assetsRaw) > 17 {
			assetsRaw = assetsRaw[:17]
		}
		if len(adapterRaw) > 20 {
			adapterRaw = adapterRaw[:20]
		}
		contract := types.MustNewAddressFromHex("0xA090dD1a701408Df1d4d0B85b716c87565f90467")
		vault := types.MustNewAddressFromHex("0xbeef0e0834849aCC03f0089F01f4F1Eeb06873C9")
		sourceAdapter := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
		loan := types.MustNewAddressFromHex("0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913")
		other := types.MustNewAddressFromHex("0x50c5725949A6F0c72E6C4a641F24049A917DB0Cb")
		collateral := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
		oracle := types.MustNewAddressFromHex("0xFEa2D58cEfCb9fcb597723c6bAE66fFE4193aFE4")
		irm := types.MustNewAddressFromHex("0x46415998764C29aB2a25CbeA6254146D50D22687")
		adapter := types.NewAddressFromBytes(adapterRaw)
		params := NewMarketParams(loan, collateral, oracle, irm, big.NewInt(860_000_000_000_000_000))
		source := NewMarketParams(loan, other, oracle, irm, big.NewInt(770_000_000_000_000_000))
		if otherLoan {
			source = NewMarketParams(other, collateral, oracle, irm, big.NewInt(770_000_000_000_000_000))
		}
		assets := new(big.Int).SetBytes(assetsRaw)
		allocation := NewReallocation(vault, sourceAdapter, source, adapter, params, assets, penalty)
		if fromIdle {
			allocation = NewIdleAllocation(vault, adapter, params, assets, penalty)
		}

		err := NewPublicAllocationRequest(contract, allocation).Validate()
		if adapter.IsZero() || !ops.IsUint(assets, 128) || penalty > 1_000_000_000_000_000_000 || (otherLoan && !fromIdle) {
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, err)

		calldata, err := EncodePublicAllocatorReallocate(allocation)
		require.NoError(t, err)
		if fromIdle {
			vals, err := allocatorAllocateFromIdleFn.DecodeCall(calldata)
			require.NoError(t, err)
			require.True(t, vault.Equal(vals[0].(*types.Address)))
			require.True(t, adapter.Equal(vals[1].(*types.Address)))
			mp := vals[2].([]any)
			require.True(t, loan.Equal(mp[0].(*types.Address)))
			require.True(t, collateral.Equal(mp[1].(*types.Address)))
			require.True(t, oracle.Equal(mp[2].(*types.Address)))
			require.True(t, irm.Equal(mp[3].(*types.Address)))
			require.Zero(t, params.Lltv.Cmp(mp[4].(*big.Int)))
			require.Zero(t, assets.Cmp(vals[3].(*big.Int)))
			require.Equal(t, penalty, vals[4].(uint64))
			return
		}
		vals, err := allocatorReallocateFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.True(t, vault.Equal(vals[0].(*types.Address)))
		require.True(t, sourceAdapter.Equal(vals[1].(*types.Address)))
		sp := vals[2].([]any)
		require.True(t, loan.Equal(sp[0].(*types.Address)))
		require.True(t, other.Equal(sp[1].(*types.Address)))
		require.Zero(t, source.Lltv.Cmp(sp[4].(*big.Int)))
		require.True(t, adapter.Equal(vals[3].(*types.Address)))
		mp := vals[4].([]any)
		require.True(t, loan.Equal(mp[0].(*types.Address)))
		require.True(t, collateral.Equal(mp[1].(*types.Address)))
		require.Zero(t, params.Lltv.Cmp(mp[4].(*big.Int)))
		require.Zero(t, assets.Cmp(vals[5].(*big.Int)))
		require.Equal(t, penalty, vals[6].(uint64))
	})
}

// go test -run '^$' -fuzz '^FuzzPublicAllocatorDecodersNeverPanic$' -fuzztime=10s ./protocols/morpho
func FuzzPublicAllocatorDecodersNeverPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(append(append(make([]byte, 31), 0x01), make([]byte, 32)...))
	f.Add(append(make([]byte, 31), 0x02))

	f.Fuzz(func(t *testing.T, data []byte) {
		cp, err := DecodePublicAllocatorAbsoluteCap(data)
		if err == nil {
			require.True(t, ops.IsUint(cp, 256))
		}
		_, _ = DecodePublicAllocatorCanPullFromMarket(data)
		_, _ = DecodePublicAllocatorIsActiveAdapter(data)
		vd, err := DecodePublicAllocatorVaultData(data)
		if err == nil {
			require.NotNil(t, vd)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzExtractPublicAllocations$' -fuzztime=10s ./protocols/morpho
func FuzzExtractPublicAllocations(f *testing.F) {
	f.Add([]byte{0x03, 0xe8}, []byte{0x01}, []byte{}, uint8(0), false)
	f.Add([]byte{}, []byte{}, make([]byte, 96), uint8(4), true)
	f.Add(make([]byte, 16), make([]byte, 32), make([]byte, 160), uint8(3), false)

	f.Fuzz(func(t *testing.T, assetsRaw, penaltyRaw, junk []byte, topicCount uint8, idle bool) {
		if len(assetsRaw) > 16 {
			assetsRaw = assetsRaw[:16]
		}
		if len(penaltyRaw) > 32 {
			penaltyRaw = penaltyRaw[:32]
		}
		if len(junk) > 512 {
			junk = junk[:512]
		}
		allocator := types.MustNewAddressFromHex("0xA090dD1a701408Df1d4d0B85b716c87565f90467")
		sender := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
		vault := types.MustNewAddressFromHex("0xbeef0e0834849aCC03f0089F01f4F1Eeb06873C9")
		from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
		to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
		fromID := types.MustNewHashFromHex("0x8793cf302b8ffd655ab97bd1c695dbd967807e8367a65cb2f4edaf1380ba1bda")
		toID := types.MustNewHashFromHex("0x9458ae5bae717f315b889d5951bd47a3b46af573f47785cf26095d2a40ba800c")
		assets := new(big.Int).SetBytes(assetsRaw)
		penaltyAssets := new(big.Int).SetBytes(penaltyRaw)
		senderWord, err := abi.Pack(abi.NewTypes(abi.Address), sender)
		require.NoError(t, err)
		vaultWord, err := abi.Pack(abi.NewTypes(abi.Address), vault)
		require.NoError(t, err)
		reallocateTopic, ok := allocatorReallocateEvent.Topic0()
		require.True(t, ok)
		idleTopic, ok := allocatorAllocateFromIdleEvent.Topic0()
		require.True(t, ok)

		log := core.Log{Address: allocator}
		expected := *NewPublicAllocationEvent(allocator, sender, vault, from, fromID, to, toID, assets, penaltyAssets)
		if idle {
			data, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint128, abi.Uint256), to, assets, penaltyAssets)
			require.NoError(t, err)
			log.Topics = []types.Hash{*types.NewHashFromBytes(idleTopic[:]), *types.NewHashFromBytes(senderWord), *types.NewHashFromBytes(vaultWord), *toID}
			log.Data = data
			expected = *NewPublicAllocationEvent(allocator, sender, vault, nil, nil, to, toID, assets, penaltyAssets)
		} else {
			data, err := abi.Pack(abi.NewTypes(abi.Address, abi.Address, abi.Address, abi.Uint128, abi.Uint256), sender, from, to, assets, penaltyAssets)
			require.NoError(t, err)
			log.Topics = []types.Hash{*types.NewHashFromBytes(reallocateTopic[:]), *types.NewHashFromBytes(vaultWord), *fromID, *toID}
			log.Data = data
		}
		events, err := ExtractPublicAllocations([]core.Log{log})
		require.NoError(t, err)
		require.Len(t, events, 1)
		require.True(t, expected.Contract.Equal((&events[0]).Contract))
		require.True(t, expected.Sender.Equal((&events[0]).Sender))
		require.True(t, expected.Vault.Equal((&events[0]).Vault))
		require.True(t, expected.DeallocateAdapter.Equal((&events[0]).DeallocateAdapter))
		require.Equal(t, expected.DeallocateID, (&events[0]).DeallocateID)
		require.True(t, expected.AllocateAdapter.Equal((&events[0]).AllocateAdapter))
		require.Equal(t, expected.AllocateID, (&events[0]).AllocateID)
		require.Zero(t, expected.Assets.Cmp((&events[0]).Assets))
		require.Zero(t, expected.PenaltyAssets.Cmp((&events[0]).PenaltyAssets))

		topics := []types.Hash{*types.NewHashFromBytes(reallocateTopic[:])}
		if idle {
			topics = []types.Hash{*types.NewHashFromBytes(idleTopic[:])}
		}
		for i := 0; i < int(topicCount%6) && (i+1)*32 <= len(junk); i++ {
			topics = append(topics, *types.NewHashFromBytes(junk[i*32 : (i+1)*32]))
		}
		_, _ = ExtractPublicAllocations([]core.Log{{Address: allocator, Topics: topics, Data: junk}})
		_, _ = ExtractPublicAllocations([]core.Log{{Address: allocator, Topics: []types.Hash{*types.NewHashFromBytes(junk)}, Data: junk}})
	})
}
