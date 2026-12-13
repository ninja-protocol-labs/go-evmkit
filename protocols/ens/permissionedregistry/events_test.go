package permissionedregistry

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractRegistriesCreatedSepoliaDeployReceipt(t *testing.T) {
	logs := []core.Log{
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xce2f8c55f0f6fbc489417a09291281b739419d412c063df417ab075e6f052687"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x0d35bf721a39b614de00ca5038e1deb0cb0c69a278645e83405a7226cf80ba3c"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000"),
				types.MustNewHashFromHex("0x00000000000000000000000084d3a426d4e12e955d1df95db0b24fe26afe39d3"),
			},
		},
	}
	for i, hexData := range map[int]string{
		1: "0x00000000000000000000000000000000000000000000000000000000000000000100000000000000000000100001011101000000000000000000001000000100",
	} {
		data, err := encoding.Hex.Decode(hexData)
		require.NoError(t, err)
		logs[i].Data = data
	}

	registry := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")

	created, err := ExtractRegistriesCreated(logs)
	require.NoError(t, err)
	require.Len(t, created, 1)
	require.True(t, created[0].Contract.Equal(registry))

	registered, err := ExtractLabelsRegistered(logs)
	require.NoError(t, err)
	require.Empty(t, registered)
}

func TestExtractParentAndURISepoliaSetupReceipts(t *testing.T) {
	logs := []core.Log{
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xe49f02c945e0ee4a8d961a371289bd054aa21d9ca1b73250ffd4880eb708cff4"),
				types.MustNewHashFromHex("0x000000000000000000000000b458d6a3a77919449d03e7a6903c26827c1ec43f"),
				types.MustNewHashFromHex("0x00000000000000000000000084d3a426d4e12e955d1df95db0b24fe26afe39d3"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xdf7e6d8d00864b80de2e2154ae6ccd74c37a89c700f024bda1d74d03406aafd5"),
				types.MustNewHashFromHex("0x00000000000000000000000084d3a426d4e12e955d1df95db0b24fe26afe39d3"),
			},
		},
	}
	for i, hexData := range map[int]string{
		0: "0x000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000036574680000000000000000000000000000000000000000000000000000000000",
		1: "0x00000000000000000000000000000000000000000000000000000000000000400000000000000000000000004d7f0349dffb8e7bed9ffba1b9e45f7ecbd4f0f80000000000000000000000000000000000000000000000000000000000000000",
	} {
		data, err := encoding.Hex.Decode(hexData)
		require.NoError(t, err)
		logs[i].Data = data
	}

	registry := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")

	parents, err := ExtractParentsUpdated(logs)
	require.NoError(t, err)
	require.Len(t, parents, 1)
	require.True(t, parents[0].Contract.Equal(registry))
	require.True(t, parents[0].Parent.Equal(types.MustNewAddressFromHex("0xb458d6a3a77919449d03e7a6903c26827c1ec43f")))
	require.Equal(t, "eth", parents[0].Label)
	require.True(t, parents[0].Sender.Equal(types.MustNewAddressFromHex("0x84d3a426d4e12e955d1df95db0b24fe26afe39d3")))

	uris, err := ExtractURIsUpdated(logs)
	require.NoError(t, err)
	require.Len(t, uris, 1)
	require.True(t, uris[0].Contract.Equal(registry))
	require.Empty(t, uris[0].URI)
	require.True(t, uris[0].Renderer.Equal(types.MustNewAddressFromHex("0x4d7f0349dffb8e7bed9ffba1b9e45f7ecbd4f0f8")))
	require.True(t, uris[0].Sender.Equal(types.MustNewAddressFromHex("0x84d3a426d4e12e955d1df95db0b24fe26afe39d3")))
}

func TestExtractLabelsReservedSepoliaPremigrationReceipt(t *testing.T) {
	logs := []core.Log{
		{
			Address: types.MustNewAddressFromHex("0xed8246ff02203a4d4cb262bd78beaa7408a57cae"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x4acabfe38b19342d926f219b03cae7c02831d64c4449ccd3d6726b8ef1f99630"),
				types.MustNewHashFromHex("0x0e14ebdd8e4d0c6cac3ff9997f83af27f8b98bd90171cbd875b6a7825ba9adfc"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x734822851860327a80c624af1471efac6bb0ac641852fc6c7bfeeee3202ae6a8"),
				types.MustNewHashFromHex("0x0e14ebdd8e4d0c6cac3ff9997f83af27f8b98bd90171cbd875b6a78200000000"),
				types.MustNewHashFromHex("0x0e14ebdd8e4d0c6cac3ff9997f83af27f8b98bd90171cbd875b6a7825ba9adfc"),
				types.MustNewHashFromHex("0x0000000000000000000000004a4c8b7cdab6b19dc2cdb417cdb53a2ccbaf5322"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x9b6b420ff87c91604d447e507cbeedda5df2fa669a6b6534375e41fd3905a8d5"),
				types.MustNewHashFromHex("0x0e14ebdd8e4d0c6cac3ff9997f83af27f8b98bd90171cbd875b6a78200000000"),
				types.MustNewHashFromHex("0x000000000000000000000000322b7581ca210a69c6d0e0d7c88a7688d2789cb0"),
				types.MustNewHashFromHex("0x0000000000000000000000004a4c8b7cdab6b19dc2cdb417cdb53a2ccbaf5322"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xed8246ff02203a4d4cb262bd78beaa7408a57cae"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x4acabfe38b19342d926f219b03cae7c02831d64c4449ccd3d6726b8ef1f99630"),
				types.MustNewHashFromHex("0x5117cb2b94e47808126f84c45e8539e9ecf5bd54c4cd57d431d5af989ce98080"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x734822851860327a80c624af1471efac6bb0ac641852fc6c7bfeeee3202ae6a8"),
				types.MustNewHashFromHex("0x5117cb2b94e47808126f84c45e8539e9ecf5bd54c4cd57d431d5af9800000000"),
				types.MustNewHashFromHex("0x5117cb2b94e47808126f84c45e8539e9ecf5bd54c4cd57d431d5af989ce98080"),
				types.MustNewHashFromHex("0x0000000000000000000000004a4c8b7cdab6b19dc2cdb417cdb53a2ccbaf5322"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x9b6b420ff87c91604d447e507cbeedda5df2fa669a6b6534375e41fd3905a8d5"),
				types.MustNewHashFromHex("0x5117cb2b94e47808126f84c45e8539e9ecf5bd54c4cd57d431d5af9800000000"),
				types.MustNewHashFromHex("0x000000000000000000000000322b7581ca210a69c6d0e0d7c88a7688d2789cb0"),
				types.MustNewHashFromHex("0x0000000000000000000000004a4c8b7cdab6b19dc2cdb417cdb53a2ccbaf5322"),
			},
		},
	}
	for i, hexData := range map[int]string{
		0: "0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000019626e6d69672d6c65672d706172656e742d303035342d72303300000000000000",
		1: "0x0000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000006cf103ec0000000000000000000000000000000000000000000000000000000000000019626e6d69672d6c65672d706172656e742d303035342d72303300000000000000",
		3: "0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000019626e6d69672d6c65672d706172656e742d303035352d72303300000000000000",
		4: "0x0000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000006cf103ec0000000000000000000000000000000000000000000000000000000000000019626e6d69672d6c65672d706172656e742d303035352d72303300000000000000",
	} {
		data, err := encoding.Hex.Decode(hexData)
		require.NoError(t, err)
		logs[i].Data = data
	}

	registry := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")

	reserved, err := ExtractLabelsReserved(logs)
	require.NoError(t, err)
	require.Len(t, reserved, 2)
	require.True(t, reserved[0].Contract.Equal(registry))
	require.Equal(t, "6369344704987047691670273554729304341070771960117438848082227946006643736576", reserved[0].TokenID.String())
	require.Equal(t, "0x0e14ebdd8e4d0c6cac3ff9997f83af27f8b98bd90171cbd875b6a7825ba9adfc", reserved[0].LabelHash.String())
	require.Equal(t, "bnmig-leg-parent-0054-r03", reserved[0].Label)
	require.Equal(t, uint64(1827734508), reserved[0].Expiry)
	require.True(t, reserved[0].Sender.Equal(types.MustNewAddressFromHex("0x4a4c8b7cdab6b19dc2cdb417cdb53a2ccbaf5322")))
	require.True(t, reserved[1].Contract.Equal(registry))
	require.Equal(t, "36679380447200791279693970659306547809260451777969427288221261613012516601856", reserved[1].TokenID.String())
	require.Equal(t, "0x5117cb2b94e47808126f84c45e8539e9ecf5bd54c4cd57d431d5af989ce98080", reserved[1].LabelHash.String())
	require.Equal(t, "bnmig-leg-parent-0055-r03", reserved[1].Label)
	require.Equal(t, uint64(1827734508), reserved[1].Expiry)
	require.True(t, reserved[1].Sender.Equal(types.MustNewAddressFromHex("0x4a4c8b7cdab6b19dc2cdb417cdb53a2ccbaf5322")))

	resolvers, err := ExtractResolversUpdated(logs)
	require.NoError(t, err)
	require.Len(t, resolvers, 2)
	require.Equal(t, "6369344704987047691670273554729304341070771960117438848082227946006643736576", resolvers[0].TokenID.String())
	require.True(t, resolvers[0].Resolver.Equal(types.MustNewAddressFromHex("0x322b7581ca210a69c6d0e0d7c88a7688d2789cb0")))
	require.True(t, resolvers[0].Sender.Equal(types.MustNewAddressFromHex("0x4a4c8b7cdab6b19dc2cdb417cdb53a2ccbaf5322")))
	require.Equal(t, "36679380447200791279693970659306547809260451777969427288221261613012516601856", resolvers[1].TokenID.String())
	require.True(t, resolvers[1].Resolver.Equal(types.MustNewAddressFromHex("0x322b7581ca210a69c6d0e0d7c88a7688d2789cb0")))
	require.True(t, resolvers[1].Sender.Equal(types.MustNewAddressFromHex("0x4a4c8b7cdab6b19dc2cdb417cdb53a2ccbaf5322")))
	require.Equal(t, reserved[0].TokenID, resolvers[0].TokenID)
	require.Equal(t, reserved[1].TokenID, resolvers[1].TokenID)
}

func TestExtractLabelsRegisteredSepoliaRegisterReceipt(t *testing.T) {
	logs := []core.Log{
		{
			Address: types.MustNewAddressFromHex("0x240b0316df57887dbbe58b586508b19e633a14aa"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"),
				types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"),
				types.MustNewHashFromHex("0x00000000000000000000000084d3a426d4e12e955d1df95db0b24fe26afe39d3"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xed8246ff02203a4d4cb262bd78beaa7408a57cae"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x4acabfe38b19342d926f219b03cae7c02831d64c4449ccd3d6726b8ef1f99630"),
				types.MustNewHashFromHex("0x7b1626f019b5208d4376c3c3104b472a159fb1b43222e9c42280f8801172f8dc"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x2fe093918572373e9f1f0368f414dffd0043a74ae8c9fd7b0e390b26a0d20b6e"),
				types.MustNewHashFromHex("0x7b1626f019b5208d4376c3c3104b472a159fb1b43222e9c42280f88000000000"),
				types.MustNewHashFromHex("0x7b1626f019b5208d4376c3c3104b472a159fb1b43222e9c42280f8801172f8dc"),
				types.MustNewHashFromHex("0x000000000000000000000000f633e7fc17e2bbe0d0965d18ec1821dcb754a3d3"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xc3d58168c5ae7397731d063d5bbf3d657854427343f4c083240f7aacaa2d0f62"),
				types.MustNewHashFromHex("0x000000000000000000000000f633e7fc17e2bbe0d0965d18ec1821dcb754a3d3"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000"),
				types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x35190fb7cb1f442974e3c68fa2be9cf56828d0043b1cfcfbd17b4efa85669296"),
				types.MustNewHashFromHex("0x7b1626f019b5208d4376c3c3104b472a159fb1b43222e9c42280f88000000000"),
				types.MustNewHashFromHex("0x7b1626f019b5208d4376c3c3104b472a159fb1b43222e9c42280f88000000000"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x0d35bf721a39b614de00ca5038e1deb0cb0c69a278645e83405a7226cf80ba3c"),
				types.MustNewHashFromHex("0x7b1626f019b5208d4376c3c3104b472a159fb1b43222e9c42280f88000000000"),
				types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xf633e7fc17e2bbe0d0965d18ec1821dcb754a3d3"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xebd3982eafd13b820e3edb2a4abd57a82ce3b8802e0cd45637a5de51383f9fac"),
				types.MustNewHashFromHex("0x7b1626f019b5208d4376c3c3104b472a159fb1b43222e9c42280f88000000000"),
				types.MustNewHashFromHex("0x6f97acaae1e6497cb5c3558f7b5acfe424b8d42195dd3b546d14d2fc41f66e25"),
			},
		},
	}
	for i, hexData := range map[int]string{
		0: "0x0000000000000000000000000000000000000000000000000000000000095d45",
		1: "0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000001365766d6b69742d63383037366237323633316400000000000000000000000000",
		2: "0x0000000000000000000000000000000000000000000000000000000000000060000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52000000000000000000000000000000000000000000000000000000006b3a2718000000000000000000000000000000000000000000000000000000000000001365766d6b69742d63383037366237323633316400000000000000000000000000",
		3: "0x7b1626f019b5208d4376c3c3104b472a159fb1b43222e9c42280f880000000000000000000000000000000000000000000000000000000000000000000000001",
		5: "0x00000000000000000000000000000000000000000000000000000000000000000000000000000000000000001110000000000000000000000000000001100000",
		6: "0x0000000000000000000000000000000000000000000000000000000000000100000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d5200000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000024ea00000000000000000000000000240b0316df57887dbbe58b586508b19e633a14aa0000000000000000000000000000000000000000000000000000000000095d450000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001365766d6b69742d63383037366237323633316400000000000000000000000000",
	} {
		data, err := encoding.Hex.Decode(hexData)
		require.NoError(t, err)
		logs[i].Data = data
	}

	registry := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")

	registered, err := ExtractLabelsRegistered(logs)
	require.NoError(t, err)
	require.Len(t, registered, 1)
	require.True(t, registered[0].Contract.Equal(registry))
	require.Equal(t, "55673619750622587064422863324951714168844578275664554054701224998161501650944", registered[0].TokenID.String())
	require.Equal(t, "0x7b1626f019b5208d4376c3c3104b472a159fb1b43222e9c42280f8801172f8dc", registered[0].LabelHash.String())
	require.Equal(t, "evmkit-c8076b72631d", registered[0].Label)
	require.True(t, registered[0].Owner.Equal(types.MustNewAddressFromHex("0x833e1d0b8bc979d49d57b65dcf18364694b16d52")))
	require.Equal(t, uint64(1798973208), registered[0].Expiry)
	require.True(t, registered[0].Sender.Equal(types.MustNewAddressFromHex("0xf633e7fc17e2bbe0d0965d18ec1821dcb754a3d3")))

	resources, err := ExtractTokenResources(logs)
	require.NoError(t, err)
	require.Len(t, resources, 1)
	require.True(t, resources[0].Contract.Equal(registry))
	require.Equal(t, registered[0].TokenID, resources[0].TokenID)
	require.Equal(t, "55673619750622587064422863324951714168844578275664554054701224998161501650944", resources[0].Resource.String())

	reserved, err := ExtractLabelsReserved(logs)
	require.NoError(t, err)
	require.Empty(t, reserved)
}

func TestExtractExpiriesUpdatedSepoliaRenewReceipt(t *testing.T) {
	logs := []core.Log{
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x3260962d42d8f7ae0af25cbfdb2983c214a859cfa2ac6df8ea29b534c267d429"),
				types.MustNewHashFromHex("0x7b1626f019b5208d4376c3c3104b472a159fb1b43222e9c42280f88000000000"),
				types.MustNewHashFromHex("0x000000000000000000000000000000000000000000000000000000006b3b86a8"),
				types.MustNewHashFromHex("0x000000000000000000000000f633e7fc17e2bbe0d0965d18ec1821dcb754a3d3"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xf633e7fc17e2bbe0d0965d18ec1821dcb754a3d3"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xbd0c01e5bf66003280556423db4a8bf79043c146ac57f657c30049dd43316649"),
				types.MustNewHashFromHex("0x7b1626f019b5208d4376c3c3104b472a159fb1b43222e9c42280f88000000000"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x3260962d42d8f7ae0af25cbfdb2983c214a859cfa2ac6df8ea29b534c267d429"),
				types.MustNewHashFromHex("0x7b1626f019b5208d4376c3c3104b472a159fb1b43222e9c42280f88000000000"),
				types.MustNewHashFromHex("0x000000000000000000000000000000000000000000000000000000006b3ba2c8"),
				types.MustNewHashFromHex("0x000000000000000000000000f633e7fc17e2bbe0d0965d18ec1821dcb754a3d3"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xf633e7fc17e2bbe0d0965d18ec1821dcb754a3d3"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xbd0c01e5bf66003280556423db4a8bf79043c146ac57f657c30049dd43316649"),
				types.MustNewHashFromHex("0x7b1626f019b5208d4376c3c3104b472a159fb1b43222e9c42280f88000000000"),
				types.MustNewHashFromHex("0x0100000000000000000000000000000000000000000000000000000000000000"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0x240b0316df57887dbbe58b586508b19e633a14aa"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"),
				types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"),
				types.MustNewHashFromHex("0x00000000000000000000000084d3a426d4e12e955d1df95db0b24fe26afe39d3"),
			},
		},
	}
	for i, hexData := range map[int]string{
		1: "0x00000000000000000000000000000000000000000000000000000000000000a00000000000000000000000000000000000000000000000000000000000000e10000000000000000000000000000000000000000000000000000000006b3b86a8000000000000000000000000240b0316df57887dbbe58b586508b19e633a14aa0000000000000000000000000000000000000000000000000000000000000392000000000000000000000000000000000000000000000000000000000000001365766d6b69742d63383037366237323633316400000000000000000000000000",
		3: "0x00000000000000000000000000000000000000000000000000000000000000a00000000000000000000000000000000000000000000000000000000000001c20000000000000000000000000000000000000000000000000000000006b3ba2c8000000000000000000000000240b0316df57887dbbe58b586508b19e633a14aa0000000000000000000000000000000000000000000000000000000000000723000000000000000000000000000000000000000000000000000000000000001365766d6b69742d63383037366237323633316400000000000000000000000000",
		4: "0x0000000000000000000000000000000000000000000000000000000000000ab5",
	} {
		data, err := encoding.Hex.Decode(hexData)
		require.NoError(t, err)
		logs[i].Data = data
	}

	registry := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")

	expiries, err := ExtractExpiriesUpdated(logs)
	require.NoError(t, err)
	require.Len(t, expiries, 2)
	require.True(t, expiries[0].Contract.Equal(registry))
	require.Equal(t, "55673619750622587064422863324951714168844578275664554054701224998161501650944", expiries[0].TokenID.String())
	require.Equal(t, uint64(1799063208), expiries[0].NewExpiry)
	require.True(t, expiries[0].Sender.Equal(types.MustNewAddressFromHex("0xf633e7fc17e2bbe0d0965d18ec1821dcb754a3d3")))
	require.True(t, expiries[1].Contract.Equal(registry))
	require.Equal(t, "55673619750622587064422863324951714168844578275664554054701224998161501650944", expiries[1].TokenID.String())
	require.Equal(t, uint64(1799070408), expiries[1].NewExpiry)
	require.True(t, expiries[1].Sender.Equal(types.MustNewAddressFromHex("0xf633e7fc17e2bbe0d0965d18ec1821dcb754a3d3")))
}

func TestExtractSubregistriesUpdatedSepoliaReceipt(t *testing.T) {
	logs := []core.Log{
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xca9c8d517128edd416adf5719242ca6ff93ce234442d95234da53c0ae8a10540"),
				types.MustNewHashFromHex("0x26cad4db1a82fab9e41bf5c0fbb4937a27b93786a4f27d3b9704805f00000000"),
				types.MustNewHashFromHex("0x0000000000000000000000002c89dceb9f23826267f8e1e5fda3ee9206f7ff5b"),
				types.MustNewHashFromHex("0x000000000000000000000000775c599edc5cd1eca91a41a44aa10cf8d70d50b1"),
			},
		},
	}

	registry := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")

	subregistries, err := ExtractSubregistriesUpdated(logs)
	require.NoError(t, err)
	require.Len(t, subregistries, 1)
	require.True(t, subregistries[0].Contract.Equal(registry))
	require.Equal(t, "17546260430495197481138728994048984836404547228069930205423255619023300198400", subregistries[0].TokenID.String())
	require.True(t, subregistries[0].Subregistry.Equal(types.MustNewAddressFromHex("0x2c89dceb9f23826267f8e1e5fda3ee9206f7ff5b")))
	require.True(t, subregistries[0].Sender.Equal(types.MustNewAddressFromHex("0x775c599edc5cd1eca91a41a44aa10cf8d70d50b1")))

	resolvers, err := ExtractResolversUpdated(logs)
	require.NoError(t, err)
	require.Empty(t, resolvers)
}

func TestExtractTokensRegeneratedSepoliaRevokeReceipt(t *testing.T) {
	logs := []core.Log{
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x0d35bf721a39b614de00ca5038e1deb0cb0c69a278645e83405a7226cf80ba3c"),
				types.MustNewHashFromHex("0xfc40f1058ccc6ad0d4ba427fb740fe6968b339a221082500fa146a7e00000000"),
				types.MustNewHashFromHex("0x00000000000000000000000027b7764d901caa0f74bd38da51a15f9c61726e31"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xc3d58168c5ae7397731d063d5bbf3d657854427343f4c083240f7aacaa2d0f62"),
				types.MustNewHashFromHex("0x00000000000000000000000027b7764d901caa0f74bd38da51a15f9c61726e31"),
				types.MustNewHashFromHex("0x00000000000000000000000027b7764d901caa0f74bd38da51a15f9c61726e31"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x4adeae13ec8831392865da923fda1c23d6894f7acb41defa2472480cd4b47d58"),
				types.MustNewHashFromHex("0xfc40f1058ccc6ad0d4ba427fb740fe6968b339a221082500fa146a7e00000000"),
				types.MustNewHashFromHex("0xfc40f1058ccc6ad0d4ba427fb740fe6968b339a221082500fa146a7e00000001"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xc3d58168c5ae7397731d063d5bbf3d657854427343f4c083240f7aacaa2d0f62"),
				types.MustNewHashFromHex("0x00000000000000000000000027b7764d901caa0f74bd38da51a15f9c61726e31"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000"),
				types.MustNewHashFromHex("0x00000000000000000000000027b7764d901caa0f74bd38da51a15f9c61726e31"),
			},
		},
	}
	for i, hexData := range map[int]string{
		0: "0x00000000000000000000000011100000000000000000000000000000011000000000000000000000000000001100000000000000000000000000000001000000",
		1: "0xfc40f1058ccc6ad0d4ba427fb740fe6968b339a221082500fa146a7e000000000000000000000000000000000000000000000000000000000000000000000001",
		3: "0xfc40f1058ccc6ad0d4ba427fb740fe6968b339a221082500fa146a7e000000010000000000000000000000000000000000000000000000000000000000000001",
	} {
		data, err := encoding.Hex.Decode(hexData)
		require.NoError(t, err)
		logs[i].Data = data
	}

	registry := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")

	regenerated, err := ExtractTokensRegenerated(logs)
	require.NoError(t, err)
	require.Len(t, regenerated, 1)
	require.True(t, regenerated[0].Contract.Equal(registry))
	require.Equal(t, "114097579525626069541104295232198051876791287370788030321526203171840609746944", regenerated[0].OldTokenID.String())
	require.Equal(t, "114097579525626069541104295232198051876791287370788030321526203171840609746945", regenerated[0].NewTokenID.String())
	require.Equal(t, uint64(1), new(big.Int).Sub(regenerated[0].NewTokenID, regenerated[0].OldTokenID).Uint64())
}

func TestExtractLabelsUnregistered(t *testing.T) {
	registry := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	logs := []core.Log{
		{
			Address: registry,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x5293e83951c7b759c1ef192ceed240dc2caa652e29ddbd95cafe1d88e5a9cea8"),
				types.MustNewHashFromHex("0x3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000"),
				types.MustNewHashFromHex("0x0000000000000000000000001111111111111111111111111111111111111111"),
			},
		},
	}

	unregistered, err := ExtractLabelsUnregistered(logs)
	require.NoError(t, err)
	require.Len(t, unregistered, 1)
	require.True(t, unregistered[0].Contract.Equal(registry))
	require.Equal(t, "3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000", unregistered[0].TokenID.Text(16))
	require.True(t, unregistered[0].Sender.Equal(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")))
}

func TestExtractRejectsOrSkipsMalformedLogs(t *testing.T) {
	registry := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	labelRegistered := types.MustNewHashFromHex("0x2fe093918572373e9f1f0368f414dffd0043a74ae8c9fd7b0e390b26a0d20b6e")
	expiryUpdated := types.MustNewHashFromHex("0x3260962d42d8f7ae0af25cbfdb2983c214a859cfa2ac6df8ea29b534c267d429")
	uriUpdated := types.MustNewHashFromHex("0xdf7e6d8d00864b80de2e2154ae6ccd74c37a89c700f024bda1d74d03406aafd5")
	word := types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001")
	dirtyAddress := types.MustNewHashFromHex("0x0000000000000000000000010000000000000000000000000000000000000001")
	dirtyUint64 := types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000010000000000000000")

	registered, err := ExtractLabelsRegistered(nil)
	require.NoError(t, err)
	require.Empty(t, registered)

	registered, err = ExtractLabelsRegistered([]core.Log{{Address: registry}, {Address: registry, Topics: []*types.Hash{nil}}})
	require.NoError(t, err)
	require.Empty(t, registered)

	registered, err = ExtractLabelsRegistered([]core.Log{{Address: registry, Topics: []*types.Hash{labelRegistered, word, word}, Data: make([]byte, 160)}})
	require.NoError(t, err)
	require.Empty(t, registered)

	_, err = ExtractLabelsRegistered([]core.Log{{Address: registry, Topics: []*types.Hash{labelRegistered, word, word, word}, Data: make([]byte, 95)}})
	require.ErrorContains(t, err, "permissionedregistry: extractLabelsRegistered: logs[0]")

	_, err = ExtractLabelsRegistered([]core.Log{{Address: registry, Topics: []*types.Hash{labelRegistered, word, word, dirtyAddress}, Data: make([]byte, 160)}})
	require.ErrorContains(t, err, "permissionedregistry: extractLabelsRegistered: logs[0]")

	_, err = ExtractExpiriesUpdated([]core.Log{{Address: registry, Topics: []*types.Hash{expiryUpdated, word, dirtyUint64, word}}})
	require.ErrorContains(t, err, "permissionedregistry: extractExpiriesUpdated: logs[0]")

	_, err = ExtractExpiriesUpdated([]core.Log{{Address: registry, Topics: []*types.Hash{expiryUpdated, word, nil, word}}})
	require.ErrorContains(t, err, "permissionedregistry: extractExpiriesUpdated: logs[0]")

	_, err = ExtractURIsUpdated([]core.Log{{Address: registry, Topics: []*types.Hash{uriUpdated, word}, Data: make([]byte, 63)}})
	require.ErrorContains(t, err, "permissionedregistry: extractURIsUpdated: logs[0]")
}
