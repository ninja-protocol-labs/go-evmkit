package permissionedresolver

import (
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractSepoliaRegisterReceipt(t *testing.T) {
	logs := []core.Log{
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
	}
	for i, hexData := range map[int]string{
		2:  "0x00000000000000000000000000000000000000000000000000000000000000001111111111111111111111111111111111111111111111111111111111111111",
		3:  "0x00000000000000000000000000000000000000000000000000000000000000001111111111111111111111111111111111111111111111111111111111111111",
		4:  "0x0000000000000000000000000000000000000000000000000000000000000001",
		5:  "0x000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000a2adda53729a7e1fc77bc001a836710f0f50f5000000000000000000000000000000000000000000000000000000006ca1202000000000000000000000000000000000000000000000000000000000000000056d69696c6b000000000000000000000000000000000000000000000000000000",
		6:  "0x3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d000000000000000000000000000000000000000000000000000000000000000000000001",
		8:  "0x00000000000000000000000000000000000000000000000000000000000000000000000000000000000000001110000000000000000000000000000001100000",
		10: "0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000b056d69696c6b0365746800000000000000000000000000000000000000000000",
		11: "0x000000000000000000000000000000000000000000000000000000000000003c0000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000001400a2adda53729a7e1fc77bc001a836710f0f50f5000000000000000000000000",
	} {
		data, err := encoding.Hex.Decode(hexData)
		require.NoError(t, err)
		logs[i].Data = data
	}

	resolver := types.MustNewAddressFromHex("0xeEef3e194152b4AE160c3bdE7eEdE0be2D69c40a")

	created, err := ExtractResolversCreated(logs)
	require.NoError(t, err)
	require.Len(t, created, 1)
	require.True(t, created[0].Contract.Equal(resolver))

	links, err := ExtractLinks(logs)
	require.NoError(t, err)
	require.Len(t, links, 1)
	require.True(t, links[0].Contract.Equal(resolver))
	require.Equal(t, int64(1), links[0].RecordID.Int64())
	require.Equal(t, "0x918a68aff75a4ad9651cf2b2480062ef9c4a9cf947f35afe1a6cc9060ac39c79", links[0].Node.String())
	require.Equal(t, []byte("\x05miilk\x03eth\x00"), links[0].Name)
	node, err := Namehash(links[0].Name)
	require.NoError(t, err)
	require.True(t, node.Equal(links[0].Node))

	addresses, err := ExtractAddressesUpdated(logs)
	require.NoError(t, err)
	require.Len(t, addresses, 1)
	require.True(t, addresses[0].Contract.Equal(resolver))
	require.Equal(t, int64(1), addresses[0].RecordID.Int64())
	require.Equal(t, int64(60), addresses[0].CoinType.Int64())
	require.Equal(t, "0x00a2adda53729a7e1fc77bc001a836710f0f50f5", encoding.Hex.EncodePrefixed(addresses[0].Address))

	texts, err := ExtractTextsUpdated(logs)
	require.NoError(t, err)
	require.Empty(t, texts)

	resources, err := ExtractResourceArguments(logs)
	require.NoError(t, err)
	require.Empty(t, resources)
}

func TestExtractRecordUpdates(t *testing.T) {
	resolver := types.MustNewAddressFromHex("0xeEef3e194152b4AE160c3bdE7eEdE0be2D69c40a")
	logs := []core.Log{
		{
			Address: resolver,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x14cf4389d9a790cb32a054e033d7e3d3b78119dee4fea3c0983aac1db3f54015"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000002"),
				types.MustNewHashFromHex("0xb68b5f5089998f2978a1dcc681e8ef27962b90d5c26c4c0b9c1945814ffa5ef0"),
			},
		},
		{
			Address: resolver,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xdbde59187c9a9313f0304849d2ec5200e67fb37bf090416487dae4b601ec3db5"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000002"),
				types.MustNewHashFromHex("0xd1f86c93d831119ad98fe983e643a7431e4ac992e3ead6e3007f4dd1adf66343"),
			},
		},
		{
			Address: resolver,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x70a8f52a5cc7cf2d25e71645299888cb2ed1590225e7fca72f35ac61cf61d324"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000002"),
			},
		},
		{
			Address: resolver,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x68b7ae5ba2c25f241afa460c505b3434dda69fa5d410efc6e0854ee62361950d"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000002"),
			},
		},
		{
			Address: resolver,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xf83617dd316efef30b8a8ad3bb258faba2a53bdfac3b18c462b9ce7a82cbfd31"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000002"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000004"),
			},
		},
		{
			Address: resolver,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x9bd94a259bca9da62eb1385d381c134ad632eda9e7e60d2abfd5c47f5590ee97"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000002"),
				types.MustNewHashFromHex("0x01ffc9a700000000000000000000000000000000000000000000000000000000"),
			},
		},
		{
			Address: resolver,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x92e004abe10c8757cf5990633f6f6e2a40d9b458d29c9dace3fc41c953b46fc2"),
				types.MustNewHashFromHex("0xb68b5f5089998f2978a1dcc681e8ef27962b90d5c26c4c0b9c1945814ffa5ef0"),
			},
		},
		{
			Address: resolver,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x6aa9b75b5139e8cd8f6d74d4d4d43cdd80d70cfc892d2f19dbd27539d3241661"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000002"),
			},
		},
	}
	for i, hexData := range map[int]string{
		0: "0x00000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000000375726c0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001268747470733a2f2f65766d6b69742e6465760000000000000000000000000000",
		1: "0x00000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000000661766174617200000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000002cafe000000000000000000000000000000000000000000000000000000000000",
		2: "0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e65746800000000000000000000000000000000000000000000",
		3: "0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000004e301017000000000000000000000000000000000000000000000000000000000",
		5: "0x0000000000000000000000003333333333333333333333333333333333333333",
		6: "0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000375726c0000000000000000000000000000000000000000000000000000000000",
	} {
		data, err := encoding.Hex.Decode(hexData)
		require.NoError(t, err)
		logs[i].Data = data
	}

	texts, err := ExtractTextsUpdated(logs)
	require.NoError(t, err)
	require.Len(t, texts, 1)
	require.True(t, texts[0].Contract.Equal(resolver))
	require.Equal(t, int64(2), texts[0].RecordID.Int64())
	require.Equal(t, "0xb68b5f5089998f2978a1dcc681e8ef27962b90d5c26c4c0b9c1945814ffa5ef0", texts[0].KeyHash.String())
	require.Equal(t, "url", texts[0].Key)
	require.Equal(t, "https://evmkit.dev", texts[0].Value)

	data, err := ExtractDataUpdated(logs)
	require.NoError(t, err)
	require.Len(t, data, 1)
	require.Equal(t, "0xd1f86c93d831119ad98fe983e643a7431e4ac992e3ead6e3007f4dd1adf66343", data[0].KeyHash.String())
	require.Equal(t, "avatar", data[0].Key)
	require.Equal(t, []byte{0xca, 0xfe}, data[0].Value)

	names, err := ExtractNamesUpdated(logs)
	require.NoError(t, err)
	require.Len(t, names, 1)
	require.Equal(t, "evmkit.eth", names[0].PrimaryName)

	hashes, err := ExtractContenthashesUpdated(logs)
	require.NoError(t, err)
	require.Len(t, hashes, 1)
	require.Equal(t, []byte{0xe3, 0x01, 0x01, 0x70}, hashes[0].Hash)

	abis, err := ExtractABIsUpdated(logs)
	require.NoError(t, err)
	require.Len(t, abis, 1)
	require.Equal(t, int64(2), abis[0].RecordID.Int64())
	require.Equal(t, int64(4), abis[0].ContentType.Int64())

	interfaces, err := ExtractInterfacesUpdated(logs)
	require.NoError(t, err)
	require.Len(t, interfaces, 1)
	require.Equal(t, erc165.IERC165ID, interfaces[0].InterfaceID)
	require.True(t, interfaces[0].Implementer.Equal(types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")))

	resources, err := ExtractResourceArguments(logs)
	require.NoError(t, err)
	require.Len(t, resources, 1)
	require.Equal(t, KeyResource("url"), resources[0].Resource)
	require.Equal(t, []byte("url"), resources[0].Arg)

	cleared, err := ExtractClears(logs)
	require.NoError(t, err)
	require.Len(t, cleared, 1)
	require.Equal(t, int64(2), cleared[0].RecordID.Int64())

	links, err := ExtractLinks(logs)
	require.NoError(t, err)
	require.Empty(t, links)
}

func TestExtractRejectsOrSkipsMalformedLogs(t *testing.T) {
	resolver := types.MustNewAddressFromHex("0xeEef3e194152b4AE160c3bdE7eEdE0be2D69c40a")
	textUpdated := types.MustNewHashFromHex("0x14cf4389d9a790cb32a054e033d7e3d3b78119dee4fea3c0983aac1db3f54015")
	interfaceUpdated := types.MustNewHashFromHex("0x9bd94a259bca9da62eb1385d381c134ad632eda9e7e60d2abfd5c47f5590ee97")
	linked := types.MustNewHashFromHex("0x66fd1d4edf16fc35ee08adaecfdf6fd5f75283da903b50f642558d6e0ba630ff")
	word := types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001")

	texts, err := ExtractTextsUpdated(nil)
	require.NoError(t, err)
	require.Empty(t, texts)

	texts, err = ExtractTextsUpdated([]core.Log{{Address: resolver}, {Address: resolver, Topics: []*types.Hash{nil}}})
	require.NoError(t, err)
	require.Empty(t, texts)

	texts, err = ExtractTextsUpdated([]core.Log{{Address: resolver, Topics: []*types.Hash{textUpdated, word}, Data: make([]byte, 128)}})
	require.NoError(t, err)
	require.Empty(t, texts)

	_, err = ExtractTextsUpdated([]core.Log{{Address: resolver, Topics: []*types.Hash{textUpdated, word, word}, Data: make([]byte, 63)}})
	require.ErrorContains(t, err, "permissionedresolver: extractTextsUpdated: logs[0]")

	_, err = ExtractTextsUpdated([]core.Log{{Address: resolver, Topics: []*types.Hash{textUpdated, nil, word}, Data: make([]byte, 128)}})
	require.ErrorContains(t, err, "permissionedresolver: extractTextsUpdated: logs[0]")

	_, err = ExtractInterfacesUpdated([]core.Log{{Address: resolver, Topics: []*types.Hash{interfaceUpdated, word, word}, Data: make([]byte, 31)}})
	require.ErrorContains(t, err, "permissionedresolver: extractInterfacesUpdated: logs[0]")

	_, err = ExtractLinks([]core.Log{{Address: resolver, Topics: []*types.Hash{linked, word, word}, Data: make([]byte, 31)}})
	require.ErrorContains(t, err, "permissionedresolver: extractLinks: logs[0]")
}
