package defaultreverseregistrar

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractSepoliaLogs(t *testing.T) {
	registrar := types.MustNewAddressFromHex("0x4F382928805ba0e23B30cFB75fC9E848e82DFD47")
	resolver := types.MustNewAddressFromHex("0x495c1ec2c219ea271fc1fb16034c7cf4e1568bcb")
	nameData, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000009726f68616e2e6574680000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	addrData, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000003c000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000148b8f72201ca8c532f05e805bda83bdd2adecb349000000000000000000000000")
	require.NoError(t, err)
	enabledData, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)

	logs := []core.Log{
		{
			Address: resolver,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x5856fffa4d8f7605f45813e1cc223ac63a6fa1f09ca60f0e6a6525317bc7fa41"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001"),
			},
			Data: addrData,
		},
		{
			Address: registrar,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x8af7a4c7007a33f680904f3b64733396b730fef22d79555dee29801ca2e479a9"),
				types.MustNewHashFromHex("0x0000000000000000000000008b8f72201ca8c532f05e805bda83bdd2adecb349"),
			},
			Data: nameData,
		},
		{
			Address: registrar,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x4c97694570a07277810af7e5669ffd5f6a2d6b74b6e9a274b8b870fd5114cf87"),
				types.MustNewHashFromHex("0x000000000000000000000000fb3ce5d01e0f33f41dbb39035db9745962f1f968"),
			},
			Data: enabledData,
		},
	}

	names, err := ExtractNamesForAddrChanged(logs)
	require.NoError(t, err)
	require.Len(t, names, 1)
	require.True(t, names[0].Contract.Equal(registrar))
	require.True(t, names[0].Addr.Equal(types.MustNewAddressFromHex("0x8b8f72201ca8c532f05e805bda83bdd2adecb349")))
	require.Equal(t, "rohan.eth", names[0].Name)

	controllers, err := ExtractControllersChanged(logs)
	require.NoError(t, err)
	require.Len(t, controllers, 1)
	require.True(t, controllers[0].Contract.Equal(registrar))
	require.True(t, controllers[0].Controller.Equal(types.MustNewAddressFromHex("0xfb3ce5d01e0f33f41dbb39035db9745962f1f968")))
	require.True(t, controllers[0].Enabled)
}

func TestExtractRejectsOrSkipsMalformedLogs(t *testing.T) {
	registrar := types.MustNewAddressFromHex("0x4F382928805ba0e23B30cFB75fC9E848e82DFD47")
	nameChanged := types.MustNewHashFromHex("0x8af7a4c7007a33f680904f3b64733396b730fef22d79555dee29801ca2e479a9")
	controllerChanged := types.MustNewHashFromHex("0x4c97694570a07277810af7e5669ffd5f6a2d6b74b6e9a274b8b870fd5114cf87")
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
	require.ErrorContains(t, err, "defaultreverseregistrar: extractNamesForAddrChanged: logs[0]")

	_, err = ExtractNamesForAddrChanged([]core.Log{{Address: registrar, Topics: []*types.Hash{nameChanged, nil}, Data: make([]byte, 64)}})
	require.ErrorContains(t, err, "defaultreverseregistrar: extractNamesForAddrChanged: logs[0]")

	_, err = ExtractNamesForAddrChanged([]core.Log{{Address: registrar, Topics: []*types.Hash{nameChanged, dirty}, Data: make([]byte, 64)}})
	require.ErrorContains(t, err, "defaultreverseregistrar: extractNamesForAddrChanged: logs[0]")

	controllers, err := ExtractControllersChanged([]core.Log{{Address: registrar, Topics: []*types.Hash{controllerChanged}, Data: make([]byte, 32)}})
	require.NoError(t, err)
	require.Empty(t, controllers)

	_, err = ExtractControllersChanged([]core.Log{{Address: registrar, Topics: []*types.Hash{controllerChanged, word}, Data: make([]byte, 31)}})
	require.ErrorContains(t, err, "defaultreverseregistrar: extractControllersChanged: logs[0]")

	two := make([]byte, 32)
	two[31] = 2
	_, err = ExtractControllersChanged([]core.Log{{Address: registrar, Topics: []*types.Hash{controllerChanged, word}, Data: two}})
	require.ErrorContains(t, err, "defaultreverseregistrar: extractControllersChanged: logs[0]")
}
