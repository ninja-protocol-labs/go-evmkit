package enhancedaccesscontrol

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractRolesChangedSepoliaRegisterReceipt(t *testing.T) {
	logs := []core.Log{
		{
			Address: types.MustNewAddressFromHex("0x240b0316df57887dbbe58b586508b19e633a14aa"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925"),
				types.MustNewHashFromHex("0x0000000000000000000000004dd1545252ef7e3da09ad52d697595e40911a555"),
				types.MustNewHashFromHex("0x0000000000000000000000001d7df6ddc7328ac827eb4d7f171c60afb7f9a599"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xeeef3e194152b4ae160c3bde7eede0be2d69c40a"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b"),
				types.MustNewHashFromHex("0x000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xeeef3e194152b4ae160c3bde7eede0be2d69c40a"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xc565120216610bc78c877fe30511bff4fa0ef4ec2fa200861306d601ce9fe65b"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xeeef3e194152b4ae160c3bde7eede0be2d69c40a"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x0d35bf721a39b614de00ca5038e1deb0cb0c69a278645e83405a7226cf80ba3c"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000"),
				types.MustNewHashFromHex("0x0000000000000000000000004dd1545252ef7e3da09ad52d697595e40911a555"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xeeef3e194152b4ae160c3bde7eede0be2d69c40a"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x0d35bf721a39b614de00ca5038e1deb0cb0c69a278645e83405a7226cf80ba3c"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000"),
				types.MustNewHashFromHex("0x00000000000000000000000000a2adda53729a7e1fc77bc001a836710f0f50f5"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xeeef3e194152b4ae160c3bde7eede0be2d69c40a"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xda70306c98e97ece36f997a21368e53298572991"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x0a2c575ff341b41da136c9ccae74ec230a927a024d18f0dccf46d123f28f5f54"),
				types.MustNewHashFromHex("0x0000000000000000000000004dd1545252ef7e3da09ad52d697595e40911a555"),
				types.MustNewHashFromHex("0x000000000000000000000000eeef3e194152b4ae160c3bde7eede0be2d69c40a"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0x240b0316df57887dbbe58b586508b19e633a14aa"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925"),
				types.MustNewHashFromHex("0x0000000000000000000000004dd1545252ef7e3da09ad52d697595e40911a555"),
				types.MustNewHashFromHex("0x000000000000000000000000f633e7fc17e2bbe0d0965d18ec1821dcb754a3d3"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0x240b0316df57887dbbe58b586508b19e633a14aa"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"),
				types.MustNewHashFromHex("0x0000000000000000000000004dd1545252ef7e3da09ad52d697595e40911a555"),
				types.MustNewHashFromHex("0x00000000000000000000000084d3a426d4e12e955d1df95db0b24fe26afe39d3"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xed8246ff02203a4d4cb262bd78beaa7408a57cae"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x4acabfe38b19342d926f219b03cae7c02831d64c4449ccd3d6726b8ef1f99630"),
				types.MustNewHashFromHex("0x3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d4f3c46fb"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x2fe093918572373e9f1f0368f414dffd0043a74ae8c9fd7b0e390b26a0d20b6e"),
				types.MustNewHashFromHex("0x3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000"),
				types.MustNewHashFromHex("0x3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d4f3c46fb"),
				types.MustNewHashFromHex("0x000000000000000000000000f633e7fc17e2bbe0d0965d18ec1821dcb754a3d3"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xc3d58168c5ae7397731d063d5bbf3d657854427343f4c083240f7aacaa2d0f62"),
				types.MustNewHashFromHex("0x000000000000000000000000f633e7fc17e2bbe0d0965d18ec1821dcb754a3d3"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000"),
				types.MustNewHashFromHex("0x00000000000000000000000000a2adda53729a7e1fc77bc001a836710f0f50f5"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x35190fb7cb1f442974e3c68fa2be9cf56828d0043b1cfcfbd17b4efa85669296"),
				types.MustNewHashFromHex("0x3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000"),
				types.MustNewHashFromHex("0x3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x0d35bf721a39b614de00ca5038e1deb0cb0c69a278645e83405a7226cf80ba3c"),
				types.MustNewHashFromHex("0x3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000"),
				types.MustNewHashFromHex("0x00000000000000000000000000a2adda53729a7e1fc77bc001a836710f0f50f5"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x9b6b420ff87c91604d447e507cbeedda5df2fa669a6b6534375e41fd3905a8d5"),
				types.MustNewHashFromHex("0x3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000"),
				types.MustNewHashFromHex("0x000000000000000000000000eeef3e194152b4ae160c3bde7eede0be2d69c40a"),
				types.MustNewHashFromHex("0x000000000000000000000000f633e7fc17e2bbe0d0965d18ec1821dcb754a3d3"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xf633e7fc17e2bbe0d0965d18ec1821dcb754a3d3"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xebd3982eafd13b820e3edb2a4abd57a82ce3b8802e0cd45637a5de51383f9fac"),
				types.MustNewHashFromHex("0x3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xeeef3e194152b4ae160c3bde7eede0be2d69c40a"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x66fd1d4edf16fc35ee08adaecfdf6fd5f75283da903b50f642558d6e0ba630ff"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001"),
				types.MustNewHashFromHex("0x918a68aff75a4ad9651cf2b2480062ef9c4a9cf947f35afe1a6cc9060ac39c79"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xeeef3e194152b4ae160c3bde7eede0be2d69c40a"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x5856fffa4d8f7605f45813e1cc223ac63a6fa1f09ca60f0e6a6525317bc7fa41"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0x4f382928805ba0e23b30cfb75fc9e848e82dfd47"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x8af7a4c7007a33f680904f3b64733396b730fef22d79555dee29801ca2e479a9"),
				types.MustNewHashFromHex("0x00000000000000000000000000a2adda53729a7e1fc77bc001a836710f0f50f5"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0x00000000005ad9ce1f5035fd62ca96cef16adaaf"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x890728096aa1a0adb39ad882bdff9998ea919a8f490e4d6f2d895566deb39594"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0x240b0316df57887dbbe58b586508b19e633a14aa"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"),
				types.MustNewHashFromHex("0x0000000000000000000000004dd1545252ef7e3da09ad52d697595e40911a555"),
				types.MustNewHashFromHex("0x000000000000000000000000000000000050a4bbbc2e57804395a0c209353e1c"),
			},
		},
	}
	for i, hexData := range []string{
		"0x000000000000000000000000000000000000000000000000000000000094581e",
		"0x",
		"0x",
		"0x00000000000000000000000000000000000000000000000000000000000000001111111111111111111111111111111111111111111111111111111111111111",
		"0x00000000000000000000000000000000000000000000000000000000000000001111111111111111111111111111111111111111111111111111111111111111",
		"0x0000000000000000000000000000000000000000000000000000000000000001",
		"0xb3fb8e9a492cd4ec123ef5b403ede45ad439dfe72c1793e1d20d5844ff4a7416000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c",
		"0x00000000000000000000000000000000000000000000000000000000007a277d",
		"0x00000000000000000000000000000000000000000000000000000000007a277d",
		"0x000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000056d69696c6b000000000000000000000000000000000000000000000000000000",
		"0x000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000a2adda53729a7e1fc77bc001a836710f0f50f5000000000000000000000000000000000000000000000000000000006ca1202000000000000000000000000000000000000000000000000000000000000000056d69696c6b000000000000000000000000000000000000000000000000000000",
		"0x3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d000000000000000000000000000000000000000000000000000000000000000000000001",
		"0x",
		"0x00000000000000000000000000000000000000000000000000000000000000000000000000000000000000001110000000000000000000000000000001100000",
		"0x",
		"0x000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000a2adda53729a7e1fc77bc001a836710f0f50f50000000000000000000000000000000000000000000000000000000000000000000000000000000000000000eeef3e194152b4ae160c3bde7eede0be2d69c40a0000000000000000000000000000000000000000000000000000000001e187e0000000000000000000000000240b0316df57887dbbe58b586508b19e633a14aa00000000000000000000000000000000000000000000000000000000007a277d000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000056d69696c6b000000000000000000000000000000000000000000000000000000",
		"0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000b056d69696c6b0365746800000000000000000000000000000000000000000000",
		"0x000000000000000000000000000000000000000000000000000000000000003c0000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000001400a2adda53729a7e1fc77bc001a836710f0f50f5000000000000000000000000",
		"0x000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000096d69696c6b2e6574680000000000000000000000000000000000000000000000",
		"0x0000000000000000000000004dd1545252ef7e3da09ad52d697595e40911a555000043a2f19c26e5f5ebdab1b3bbcebd8cd9f0cd21a823dd9a8a9554890c4e46",
		"0x00000000000000000000000000000000000000000000000000000000001ffc69",
	} {
		data, err := encoding.Hex.Decode(hexData)
		require.NoError(t, err)
		logs[i].Data = data
	}

	events, err := ExtractRolesChanged(logs)
	require.NoError(t, err)
	require.Len(t, events, 3)

	resolver := types.MustNewAddressFromHex("0xeEef3e194152b4AE160c3bdE7eEdE0be2D69c40a")
	registry := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	owner := types.MustNewAddressFromHex("0x00a2aDda53729A7e1FC77Bc001A836710F0f50f5")
	require.True(t, events[0].Contract.Equal(resolver))
	require.Zero(t, events[0].Resource.Sign())
	require.True(t, events[0].Account.Equal(types.MustNewAddressFromHex("0x4dd1545252ef7e3da09ad52d697595e40911a555")))
	require.Zero(t, events[0].OldRoleBitmap.Sign())
	require.Equal(t, "1111111111111111111111111111111111111111111111111111111111111111", events[0].NewRoleBitmap.Text(16))
	require.True(t, events[1].Contract.Equal(resolver))
	require.Zero(t, events[1].Resource.Sign())
	require.True(t, events[1].Account.Equal(owner))
	require.Zero(t, events[1].OldRoleBitmap.Sign())
	require.Equal(t, "1111111111111111111111111111111111111111111111111111111111111111", events[1].NewRoleBitmap.Text(16))
	require.True(t, events[2].Contract.Equal(registry))
	require.Equal(t, "26561074693982588790181303877980380616157242561779433561062362624844986580992", events[2].Resource.String())
	require.True(t, events[2].Account.Equal(owner))
	require.Zero(t, events[2].OldRoleBitmap.Sign())
	require.Equal(t, "1110000000000000000000000000000001100000", events[2].NewRoleBitmap.Text(16))
}

func TestExtractRolesChangedSepoliaPartialRevokeReceipt(t *testing.T) {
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
	for i, hexData := range []string{
		"0x00000000000000000000000011100000000000000000000000000000011000000000000000000000000000001100000000000000000000000000000001000000",
		"0xfc40f1058ccc6ad0d4ba427fb740fe6968b339a221082500fa146a7e000000000000000000000000000000000000000000000000000000000000000000000001",
		"0x",
		"0xfc40f1058ccc6ad0d4ba427fb740fe6968b339a221082500fa146a7e000000010000000000000000000000000000000000000000000000000000000000000001",
	} {
		data, err := encoding.Hex.Decode(hexData)
		require.NoError(t, err)
		logs[i].Data = data
	}

	events, err := ExtractRolesChanged(logs)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.True(t, events[0].Contract.Equal(types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")))
	require.Equal(t, "fc40f1058ccc6ad0d4ba427fb740fe6968b339a221082500fa146a7e00000000", events[0].Resource.Text(16))
	require.True(t, events[0].Account.Equal(types.MustNewAddressFromHex("0x27b7764d901caa0f74bd38da51a15f9c61726e31")))
	require.Equal(t, "1110000000000000000000000000000001100000", events[0].OldRoleBitmap.Text(16))
	require.Equal(t, "1100000000000000000000000000000001000000", events[0].NewRoleBitmap.Text(16))
}

func TestExtractRolesChangedRejectsOrSkipsMalformedLogs(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	topic0 := types.MustNewHashFromHex("0x0d35bf721a39b614de00ca5038e1deb0cb0c69a278645e83405a7226cf80ba3c")
	word := types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001")
	dirtyAccount := types.MustNewHashFromHex("0x0000000000000000000000010000000000000000000000000000000000000001")

	events, err := ExtractRolesChanged(nil)
	require.NoError(t, err)
	require.Empty(t, events)

	events, err = ExtractRolesChanged([]core.Log{{Address: contract}, {Address: contract, Topics: []*types.Hash{nil}}})
	require.NoError(t, err)
	require.Empty(t, events)

	events, err = ExtractRolesChanged([]core.Log{{Address: contract, Topics: []*types.Hash{topic0, word, word, word}, Data: make([]byte, 64)}})
	require.NoError(t, err)
	require.Empty(t, events)

	events, err = ExtractRolesChanged([]core.Log{{Address: contract, Topics: []*types.Hash{topic0, word}, Data: make([]byte, 64)}})
	require.NoError(t, err)
	require.Empty(t, events)

	_, err = ExtractRolesChanged([]core.Log{{Address: contract, Topics: []*types.Hash{topic0, word, word}, Data: make([]byte, 63)}})
	require.ErrorContains(t, err, "enhancedaccesscontrol: extractRolesChanged: logs[0]")

	_, err = ExtractRolesChanged([]core.Log{{Address: contract, Topics: []*types.Hash{topic0, word, nil}, Data: make([]byte, 64)}})
	require.ErrorContains(t, err, "enhancedaccesscontrol: extractRolesChanged: logs[0]")

	_, err = ExtractRolesChanged([]core.Log{{Address: contract, Topics: []*types.Hash{topic0, word, dirtyAccount}, Data: make([]byte, 64)}})
	require.ErrorContains(t, err, "enhancedaccesscontrol: extractRolesChanged: logs[0]")
}
