package l2reverseregistrar

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractBaseLogs(t *testing.T) {
	registrar := types.MustNewAddressFromHex("0x0000000000D8e504002cC26E3Ec46D81971C1664")
	first, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000011636f6f6b7266756e2e626173652e657468000000000000000000000000000000")
	require.NoError(t, err)
	second, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000136d6967687479746f6d622e626173652e65746800000000000000000000000000")
	require.NoError(t, err)

	logs := []core.Log{
		{
			Address: registrar,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x8af7a4c7007a33f680904f3b64733396b730fef22d79555dee29801ca2e479a9"),
				types.MustNewHashFromHex("0x00000000000000000000000023a1c807f71ab7469f079de0beeb6e3b89a13b30"),
			},
			Data: first,
		},
		{
			Address: types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006"),
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"),
				types.MustNewHashFromHex("0x00000000000000000000000023a1c807f71ab7469f079de0beeb6e3b89a13b30"),
				types.MustNewHashFromHex("0x000000000000000000000000e093bc05ad95fa83d8595a815dbfa0b881e0f740"),
			},
			Data: make([]byte, 32),
		},
		{
			Address: registrar,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x8af7a4c7007a33f680904f3b64733396b730fef22d79555dee29801ca2e479a9"),
				types.MustNewHashFromHex("0x000000000000000000000000e093bc05ad95fa83d8595a815dbfa0b881e0f740"),
			},
			Data: second,
		},
	}

	names, err := ExtractNamesForAddrChanged(logs)
	require.NoError(t, err)
	require.Len(t, names, 2)
	require.True(t, names[0].Contract.Equal(registrar))
	require.True(t, names[0].Addr.Equal(types.MustNewAddressFromHex("0x23a1c807f71ab7469f079de0beeb6e3b89a13b30")))
	require.Equal(t, "cookrfun.base.eth", names[0].Name)
	require.True(t, names[1].Addr.Equal(types.MustNewAddressFromHex("0xe093bc05ad95fa83d8595a815dbfa0b881e0f740")))
	require.Equal(t, "mightytomb.base.eth", names[1].Name)
}

func TestExtractRejectsOrSkipsMalformedLogs(t *testing.T) {
	registrar := types.MustNewAddressFromHex("0x0000000000D8e504002cC26E3Ec46D81971C1664")
	nameChanged := types.MustNewHashFromHex("0x8af7a4c7007a33f680904f3b64733396b730fef22d79555dee29801ca2e479a9")
	word := types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001")
	dirty := types.MustNewHashFromHex("0xff00000000000000000000001111111111111111111111111111111111111111")

	names, err := ExtractNamesForAddrChanged(nil)
	require.NoError(t, err)
	require.Empty(t, names)

	names, err = ExtractNamesForAddrChanged([]core.Log{{Address: registrar}, {Address: registrar, Topics: []*types.Hash{nil}}})
	require.NoError(t, err)
	require.Empty(t, names)

	names, err = ExtractNamesForAddrChanged([]core.Log{{Address: registrar, Topics: []*types.Hash{nameChanged}, Data: make([]byte, 64)}})
	require.NoError(t, err)
	require.Empty(t, names)

	names, err = ExtractNamesForAddrChanged([]core.Log{{Address: registrar, Topics: []*types.Hash{nameChanged, word, word}, Data: make([]byte, 64)}})
	require.NoError(t, err)
	require.Empty(t, names)

	_, err = ExtractNamesForAddrChanged([]core.Log{{Address: registrar, Topics: []*types.Hash{nameChanged, word}, Data: make([]byte, 31)}})
	require.ErrorContains(t, err, "l2reverseregistrar: extractNamesForAddrChanged: logs[0]")

	_, err = ExtractNamesForAddrChanged([]core.Log{{Address: registrar, Topics: []*types.Hash{nameChanged, nil}, Data: make([]byte, 64)}})
	require.ErrorContains(t, err, "l2reverseregistrar: extractNamesForAddrChanged: logs[0]")

	_, err = ExtractNamesForAddrChanged([]core.Log{{Address: registrar, Topics: []*types.Hash{nameChanged, dirty}, Data: make([]byte, 64)}})
	require.ErrorContains(t, err, "l2reverseregistrar: extractNamesForAddrChanged: logs[0]")
}
