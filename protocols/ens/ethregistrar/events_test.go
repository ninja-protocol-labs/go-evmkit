package ethregistrar

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractNamesRegisteredSepoliaReceipt(t *testing.T) {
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

	registered, err := ExtractNamesRegistered(logs)
	require.NoError(t, err)
	require.Len(t, registered, 1)
	require.True(t, registered[0].Contract.Equal(types.MustNewAddressFromHex("0xf633e7FC17e2bbE0D0965D18ec1821dcB754a3d3")))
	require.Equal(t, "26561074693982588790181303877980380616157242561779433561062362624844986580992", registered[0].TokenID.String())
	require.Equal(t, "miilk", registered[0].Label)
	require.True(t, registered[0].Owner.Equal(types.MustNewAddressFromHex("0x00a2aDda53729A7e1FC77Bc001A836710F0f50f5")))
	require.True(t, registered[0].Subregistry.Equal(types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")))
	require.True(t, registered[0].Resolver.Equal(types.MustNewAddressFromHex("0xeEef3e194152b4AE160c3bdE7eEdE0be2D69c40a")))
	require.Equal(t, uint64(31557600), registered[0].Duration)
	require.True(t, registered[0].PaymentToken.Equal(types.MustNewAddressFromHex("0x240b0316Df57887DBBE58b586508b19e633a14aa")))
	require.True(t, registered[0].Referrer.IsZero())
	require.Equal(t, int64(8005501), registered[0].Base.Int64())
	require.Zero(t, registered[0].Premium.Sign())

	renewed, err := ExtractNamesRenewed(logs)
	require.NoError(t, err)
	require.Empty(t, renewed)
	commitments, err := ExtractCommitmentsMade(logs)
	require.NoError(t, err)
	require.Empty(t, commitments)
	updates, err := ExtractRentPriceOracleUpdates(logs)
	require.NoError(t, err)
	require.Empty(t, updates)
}

func TestExtractNamesRenewedSepoliaReceipt(t *testing.T) {
	logs := []core.Log{
		{
			Address: types.MustNewAddressFromHex("0xd4ebcbbdf463c9c45784603db0ddd499bc44a8b4"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x3260962d42d8f7ae0af25cbfdb2983c214a859cfa2ac6df8ea29b534c267d429"),
				types.MustNewHashFromHex("0x23208aea1b8d5e216ccc1cd5b21fa4fd27cf3bbbc938efcd388daa3c00000000"),
				types.MustNewHashFromHex("0x000000000000000000000000000000000000000000000000000000006b0b4580"),
				types.MustNewHashFromHex("0x000000000000000000000000f633e7fc17e2bbe0d0965d18ec1821dcb754a3d3"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xf633e7fc17e2bbe0d0965d18ec1821dcb754a3d3"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xbd0c01e5bf66003280556423db4a8bf79043c146ac57f657c30049dd43316649"),
				types.MustNewHashFromHex("0x23208aea1b8d5e216ccc1cd5b21fa4fd27cf3bbbc938efcd388daa3c00000000"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0x240b0316df57887dbbe58b586508b19e633a14aa"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"),
				types.MustNewHashFromHex("0x00000000000000000000000021984fe740e949482f455261594bca47ab19cc40"),
				types.MustNewHashFromHex("0x00000000000000000000000084d3a426d4e12e955d1df95db0b24fe26afe39d3"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xdb9b1e94b5b69df7e401ddbede43491141047db3"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x40dadaa36c6c2e3d7317e24757451ffb2d603d875f0ad5e92c5dd156573b1873"),
				types.MustNewHashFromHex("0x00000000000000000000000021984fe740e949482f455261594bca47ab19cc40"),
				types.MustNewHashFromHex("0x00000000000000000000000021984fe740e949482f455261594bca47ab19cc40"),
			},
		},
	}
	for i, hexData := range []string{
		"0x",
		"0x00000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000000000000000000000000000000000000024ea00000000000000000000000000000000000000000000000000000000006b0b4580000000000000000000000000240b0316df57887dbbe58b586508b19e633a14aa0000000000000000000000000000000000000000000000000000000000095d45000000000000000000000000000000000000000000000000000000000000000530336f6374000000000000000000000000000000000000000000000000000000",
		"0x0000000000000000000000000000000000000000000000000000000000095d45",
		"0x000000000000000000000000000000000000000000000000000000000000002000000000000000000000000021984fe740e949482f455261594bca47ab19cc4000000000000000000000000021984fe740e949482f455261594bca47ab19cc40ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00000000000000000000000000000000000000000000000000000000000000c034db20c00a65942f7ded348d7f1aca6ea5ea7ca899171c1f3bd099f8bcd05e580000000000000000000000000000000000000000000000000000000000000300000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000120000000000000000000000000bd7b277507723490cd50b12eaafe87c616be6880000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000c000000000000000000000000000000000000000000000000000000000000000350121984fe740e949482f455261594bca47ab19cc40000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000cdf6ab796408598cea671d79506d7d48e97a5437000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000e0000000000000000000000000000000000000000000000000000000000000004901240b0316df57887dbbe58b586508b19e633a14aa21984fe740e949482f455261594bca47ab19cc4000000000000000000000000000000000000000000000000000000000000a4cff000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000041705b3858e44ae9717f7259aa5b8291c566e537a0d197a1dabb8afa52418c6cf146f2c4e2197ff778b3012696e39487387085c7c812ba1ca88a4d64851f8ea2081b00000000000000000000000000000000000000000000000000000000000000",
	} {
		data, err := encoding.Hex.Decode(hexData)
		require.NoError(t, err)
		logs[i].Data = data
	}

	renewed, err := ExtractNamesRenewed(logs)
	require.NoError(t, err)
	require.Len(t, renewed, 1)
	require.True(t, renewed[0].Contract.Equal(types.MustNewAddressFromHex("0xf633e7FC17e2bbE0D0965D18ec1821dcB754a3d3")))
	require.Equal(t, "15888447559012196275350225642869750671037507679927814156372262102171635417088", renewed[0].TokenID.String())
	require.Equal(t, "03oct", renewed[0].Label)
	require.Equal(t, uint64(2419200), renewed[0].Duration)
	require.Equal(t, uint64(1795900800), renewed[0].NewExpiry)
	require.True(t, renewed[0].PaymentToken.Equal(types.MustNewAddressFromHex("0x240b0316Df57887DBBE58b586508b19e633a14aa")))
	require.True(t, renewed[0].Referrer.IsZero())
	require.Equal(t, int64(613701), renewed[0].Amount.Int64())

	registered, err := ExtractNamesRegistered(logs)
	require.NoError(t, err)
	require.Empty(t, registered)
}

func TestExtractCommitmentsMadeSepoliaReceipt(t *testing.T) {
	logs := []core.Log{
		{
			Address: types.MustNewAddressFromHex("0x4dd1545252ef7e3da09ad52d697595e40911a555"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b"),
				types.MustNewHashFromHex("0x000000000000000000000000c940e5c5bf263c0e097054aecf73826769a72cee"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xda70306c98e97ece36f997a21368e53298572991"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x0a2c575ff341b41da136c9ccae74ec230a927a024d18f0dccf46d123f28f5f54"),
				types.MustNewHashFromHex("0x0000000000000000000000006bad0176236e97b346b5dd13bcc8325b931ee8ab"),
				types.MustNewHashFromHex("0x0000000000000000000000004dd1545252ef7e3da09ad52d697595e40911a555"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0x6bad0176236e97b346b5dd13bcc8325b931ee8ab"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x2f6f28fd05c32050ef9075770f6272930a2c8f0001007bcbac54bbf1084a736b"),
				types.MustNewHashFromHex("0x0000000000000000000000004dd1545252ef7e3da09ad52d697595e40911a555"),
				types.MustNewHashFromHex("0x00000000000000000000000000a2adda53729a7e1fc77bc001a836710f0f50f5"),
				types.MustNewHashFromHex("0x000000000000000000000000c940e5c5bf263c0e097054aecf73826769a72cee"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0x240b0316df57887dbbe58b586508b19e633a14aa"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925"),
				types.MustNewHashFromHex("0x0000000000000000000000004dd1545252ef7e3da09ad52d697595e40911a555"),
				types.MustNewHashFromHex("0x0000000000000000000000001d7df6ddc7328ac827eb4d7f171c60afb7f9a599"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0x240b0316df57887dbbe58b586508b19e633a14aa"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925"),
				types.MustNewHashFromHex("0x00000000000000000000000000a2adda53729a7e1fc77bc001a836710f0f50f5"),
				types.MustNewHashFromHex("0x0000000000000000000000004dd1545252ef7e3da09ad52d697595e40911a555"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0x240b0316df57887dbbe58b586508b19e633a14aa"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"),
				types.MustNewHashFromHex("0x00000000000000000000000000a2adda53729a7e1fc77bc001a836710f0f50f5"),
				types.MustNewHashFromHex("0x0000000000000000000000004dd1545252ef7e3da09ad52d697595e40911a555"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xf633e7fc17e2bbe0d0965d18ec1821dcb754a3d3"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x561eb038a114723afa3c72b445add7b8602de546264da1e7e826af628316dbcb"),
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
		"0x",
		"0xd8900d0cc436c73780bf1e130b3eded1c2892e962d535bae9bbe95c417ae795b000000000000000000000000c940e5c5bf263c0e097054aecf73826769a72cee",
		"0x0000000000000000000000000000000000000000000000000000000000000000",
		"0x0000000000000000000000000000000000000000000000000000000000a31861",
		"0x0000000000000000000000000000000000000000000000000000000000c6d46f",
		"0x0000000000000000000000000000000000000000000000000000000000c6d46f",
		"0x21eb3859b274af1cf9b0a30d7e23cea1d7c66cb0843fdd271d98d9ebf00bbdeb",
		"0x0000000000000000000000004dd1545252ef7e3da09ad52d697595e40911a555000280778daaf21b8fbdee31efc9e7dfed775f4a9f0df0ac5c5e0f57cdb31b97",
		"0x00000000000000000000000000000000000000000000000000000000000c6692",
	} {
		data, err := encoding.Hex.Decode(hexData)
		require.NoError(t, err)
		logs[i].Data = data
	}

	commitments, err := ExtractCommitmentsMade(logs)
	require.NoError(t, err)
	require.Len(t, commitments, 1)
	require.True(t, commitments[0].Contract.Equal(types.MustNewAddressFromHex("0xf633e7FC17e2bbE0D0965D18ec1821dcB754a3d3")))
	require.Equal(t, "0x21eb3859b274af1cf9b0a30d7e23cea1d7c66cb0843fdd271d98d9ebf00bbdeb", commitments[0].Commitment.String())

	registered, err := ExtractNamesRegistered(logs)
	require.NoError(t, err)
	require.Empty(t, registered)
}

func TestExtractRentPriceOracleUpdatesSepoliaDeployReceipt(t *testing.T) {
	logs := []core.Log{
		{
			Address: types.MustNewAddressFromHex("0xf633e7fc17e2bbe0d0965d18ec1821dcb754a3d3"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000"),
				types.MustNewHashFromHex("0x00000000000000000000000084d3a426d4e12e955d1df95db0b24fe26afe39d3"),
			},
		},
		{
			Address: types.MustNewAddressFromHex("0xf633e7fc17e2bbe0d0965d18ec1821dcb754a3d3"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x1c7fc0b502196498c71ac9519a0d4b981ad9332bb9f67a3688f7beda68fb7ac9"),
			},
		},
	}
	for i, hexData := range []string{
		"0x",
		"0x0000000000000000000000008196665d4ca7488b6474a9ec8e7d2719fb42263a",
	} {
		data, err := encoding.Hex.Decode(hexData)
		require.NoError(t, err)
		logs[i].Data = data
	}

	updates, err := ExtractRentPriceOracleUpdates(logs)
	require.NoError(t, err)
	require.Len(t, updates, 1)
	require.True(t, updates[0].Contract.Equal(types.MustNewAddressFromHex("0xf633e7FC17e2bbE0D0965D18ec1821dcB754a3d3")))
	require.True(t, updates[0].Oracle.Equal(types.MustNewAddressFromHex("0x8196665D4ca7488B6474a9EC8E7d2719FB42263A")))

	commitments, err := ExtractCommitmentsMade(logs)
	require.NoError(t, err)
	require.Empty(t, commitments)
}

func TestExtractorsRejectOrSkipMalformedLogs(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xf633e7FC17e2bbE0D0965D18ec1821dcB754a3d3")
	word := types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001")

	tests := []struct {
		name    string
		topic0  string
		topics  int
		extract func([]core.Log) (int, error)
	}{
		{"CommitmentMade", "0x561eb038a114723afa3c72b445add7b8602de546264da1e7e826af628316dbcb", 1, func(logs []core.Log) (int, error) {
			got, err := ExtractCommitmentsMade(logs)
			return len(got), err
		}},
		{"NameRegistered", "0xebd3982eafd13b820e3edb2a4abd57a82ce3b8802e0cd45637a5de51383f9fac", 3, func(logs []core.Log) (int, error) {
			got, err := ExtractNamesRegistered(logs)
			return len(got), err
		}},
		{"NameRenewed", "0xbd0c01e5bf66003280556423db4a8bf79043c146ac57f657c30049dd43316649", 3, func(logs []core.Log) (int, error) {
			got, err := ExtractNamesRenewed(logs)
			return len(got), err
		}},
		{"RentPriceOracleUpdated", "0x1c7fc0b502196498c71ac9519a0d4b981ad9332bb9f67a3688f7beda68fb7ac9", 1, func(logs []core.Log) (int, error) {
			got, err := ExtractRentPriceOracleUpdates(logs)
			return len(got), err
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			topic0 := types.MustNewHashFromHex(tc.topic0)

			n, err := tc.extract(nil)
			require.NoError(t, err)
			require.Zero(t, n)

			n, err = tc.extract([]core.Log{{Address: contract}, {Address: contract, Topics: []*types.Hash{nil}}})
			require.NoError(t, err)
			require.Zero(t, n)

			wrongCount := []*types.Hash{topic0}
			for range tc.topics {
				wrongCount = append(wrongCount, word)
			}
			n, err = tc.extract([]core.Log{{Address: contract, Topics: wrongCount, Data: make([]byte, 1024)}})
			require.NoError(t, err)
			require.Zero(t, n)

			truncated := []*types.Hash{topic0}
			for range tc.topics - 1 {
				truncated = append(truncated, word)
			}
			_, err = tc.extract([]core.Log{{Address: contract, Topics: truncated, Data: []byte{0x01}}})
			require.ErrorContains(t, err, "ethregistrar: extract")
			require.ErrorContains(t, err, "logs[0]")

			if tc.topics > 1 {
				nilIndexed := []*types.Hash{topic0}
				for range tc.topics - 1 {
					nilIndexed = append(nilIndexed, nil)
				}
				_, err = tc.extract([]core.Log{{Address: contract, Topics: nilIndexed, Data: make([]byte, 1024)}})
				require.Error(t, err)
			}
		})
	}
}
