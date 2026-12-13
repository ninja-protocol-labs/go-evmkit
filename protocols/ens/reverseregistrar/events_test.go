package reverseregistrar

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractSepoliaLogs(t *testing.T) {
	registrar := types.MustNewAddressFromHex("0xA0a1AbcDAe1a2a4A2EF8e9113Ff0e02DD81DC0C6")
	enabled, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)

	logs := []core.Log{
		{
			Address: registrar,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000"),
				types.MustNewHashFromHex("0x0000000000000000000000004fe4e666be5752f1fdd210f4ab5de2cc26e3e0e8"),
			},
		},
		{
			Address: registrar,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x4c97694570a07277810af7e5669ffd5f6a2d6b74b6e9a274b8b870fd5114cf87"),
				types.MustNewHashFromHex("0x0000000000000000000000007e02892cfc2bfd53a75275451d73cf620e793fc0"),
			},
			Data: enabled,
		},
		{
			Address: registrar,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xeae17a84d9eb83d8c8eb317f9e7d64857bc363fa51674d996c023f4340c577cf"),
				types.MustNewHashFromHex("0x0000000000000000000000008fade66b79cc9f707ab26799354482eb93a5b7dd"),
			},
		},
		{
			Address: registrar,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x6ada868dd3058cf77a48a74489fd7963688e5464b2b0fa957ace976243270e92"),
				types.MustNewHashFromHex("0x00000000000000000000000097e5f53a048d0842467e5fa5a43bea4b626e3467"),
				types.MustNewHashFromHex("0x1802dc3e5132e3131acfb8c740df4a742816f38ae7920e1971ffbaa4c00d3058"),
			},
		},
	}

	claims, err := ExtractReverseClaims(logs)
	require.NoError(t, err)
	require.Len(t, claims, 1)
	require.True(t, claims[0].Contract.Equal(registrar))
	require.True(t, claims[0].Addr.Equal(types.MustNewAddressFromHex("0x97e5f53a048d0842467e5fa5a43bea4b626e3467")))
	require.Equal(t, "0x1802dc3e5132e3131acfb8c740df4a742816f38ae7920e1971ffbaa4c00d3058", claims[0].Node.String())

	resolvers, err := ExtractDefaultResolversChanged(logs)
	require.NoError(t, err)
	require.Len(t, resolvers, 1)
	require.True(t, resolvers[0].Resolver.Equal(types.MustNewAddressFromHex("0x8fade66b79cc9f707ab26799354482eb93a5b7dd")))

	controllers, err := ExtractControllersChanged(logs)
	require.NoError(t, err)
	require.Len(t, controllers, 1)
	require.True(t, controllers[0].Controller.Equal(types.MustNewAddressFromHex("0x7e02892cfc2bfd53a75275451d73cf620e793fc0")))
	require.True(t, controllers[0].Enabled)
}

func TestExtractRejectsOrSkipsMalformedLogs(t *testing.T) {
	registrar := types.MustNewAddressFromHex("0xA0a1AbcDAe1a2a4A2EF8e9113Ff0e02DD81DC0C6")
	claimed := types.MustNewHashFromHex("0x6ada868dd3058cf77a48a74489fd7963688e5464b2b0fa957ace976243270e92")
	resolverChanged := types.MustNewHashFromHex("0xeae17a84d9eb83d8c8eb317f9e7d64857bc363fa51674d996c023f4340c577cf")
	controllerChanged := types.MustNewHashFromHex("0x4c97694570a07277810af7e5669ffd5f6a2d6b74b6e9a274b8b870fd5114cf87")
	word := types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001")
	dirty := types.MustNewHashFromHex("0xff00000000000000000000001111111111111111111111111111111111111111")

	claims, err := ExtractReverseClaims(nil)
	require.NoError(t, err)
	require.Empty(t, claims)

	claims, err = ExtractReverseClaims([]core.Log{{Address: registrar}, {Address: registrar, Topics: []*types.Hash{nil}}, {Address: registrar, Topics: []*types.Hash{claimed, word}}})
	require.NoError(t, err)
	require.Empty(t, claims)

	_, err = ExtractReverseClaims([]core.Log{{Address: registrar, Topics: []*types.Hash{claimed, dirty, word}}})
	require.ErrorContains(t, err, "reverseregistrar: extractReverseClaims: logs[0]")
	_, err = ExtractReverseClaims([]core.Log{{Address: registrar, Topics: []*types.Hash{claimed, word, nil}}})
	require.ErrorContains(t, err, "reverseregistrar: extractReverseClaims: logs[0]")

	resolvers, err := ExtractDefaultResolversChanged([]core.Log{{Address: registrar, Topics: []*types.Hash{resolverChanged}}})
	require.NoError(t, err)
	require.Empty(t, resolvers)
	_, err = ExtractDefaultResolversChanged([]core.Log{{Address: registrar, Topics: []*types.Hash{resolverChanged, dirty}}})
	require.ErrorContains(t, err, "reverseregistrar: extractDefaultResolversChanged: logs[0]")

	_, err = ExtractControllersChanged([]core.Log{{Address: registrar, Topics: []*types.Hash{controllerChanged, word}, Data: make([]byte, 31)}})
	require.ErrorContains(t, err, "reverseregistrar: extractControllersChanged: logs[0]")
	two := make([]byte, 32)
	two[31] = 2
	_, err = ExtractControllersChanged([]core.Log{{Address: registrar, Topics: []*types.Hash{controllerChanged, word}, Data: two}})
	require.ErrorContains(t, err, "reverseregistrar: extractControllersChanged: logs[0]")
}
