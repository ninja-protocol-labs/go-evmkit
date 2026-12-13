package erc3009

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractAuthorizationUsedAndCanceled(t *testing.T) {
	usdc := types.MustNewAddressFromHex("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913")
	other := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	transferData, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000f4240")
	require.NoError(t, err)
	logs := []core.Log{
		{
			Address: usdc,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x98de503528ee59b575ef0c0a2576a82497bfc029a5685b209e9ec333479b10a5"),
				types.MustNewHashFromHex("0x0000000000000000000000006667c8dc9fbfec411e7c1ee2b24de960149f930f"),
				types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132"),
			},
		},
		{
			Address: usdc,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"),
				types.MustNewHashFromHex("0x0000000000000000000000006667c8dc9fbfec411e7c1ee2b24de960149f930f"),
				types.MustNewHashFromHex("0x000000000000000000000000ba12222222228d8ba445958a75a0704d566bf2c8"),
			},
			Data: transferData,
		},
		{
			Address: other,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x1cdd46ff242716cdaa72d159d339a485b3438398348d68f09d7c8c0a59353d81"),
				types.MustNewHashFromHex("0x000000000000000000000000ba12222222228d8ba445958a75a0704d566bf2c8"),
				types.MustNewHashFromHex("0xffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"),
			},
		},
		{
			Address: other,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x98de503528ee59b575ef0c0a2576a82497bfc029a5685b209e9ec333479b10a5"),
				types.MustNewHashFromHex("0x000000000000000000000000ba12222222228d8ba445958a75a0704d566bf2c8"),
				types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000"),
			},
		},
		{Address: usdc},
		{Address: usdc, Topics: []*types.Hash{nil}},
	}

	used, err := ExtractAuthorizationUsed(logs)
	require.NoError(t, err)
	require.Len(t, used, 2)
	require.True(t, used[0].Contract.Equal(usdc))
	require.True(t, used[0].Authorizer.Equal(types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")))
	require.True(t, used[0].Nonce.Equal(types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")))
	require.True(t, used[1].Contract.Equal(other))
	require.True(t, used[1].Authorizer.Equal(types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")))
	require.True(t, used[1].Nonce.IsZero())

	canceled, err := ExtractAuthorizationCanceled(logs)
	require.NoError(t, err)
	require.Len(t, canceled, 1)
	require.True(t, canceled[0].Contract.Equal(other))
	require.True(t, canceled[0].Authorizer.Equal(types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")))
	require.True(t, canceled[0].Nonce.Equal(types.MustNewHashFromHex("0xffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff")))
}

func TestExtractEmptyAndUnrelatedLogs(t *testing.T) {
	used, err := ExtractAuthorizationUsed(nil)
	require.NoError(t, err)
	require.Empty(t, used)
	canceled, err := ExtractAuthorizationCanceled([]core.Log{})
	require.NoError(t, err)
	require.Empty(t, canceled)

	unrelated := []core.Log{{
		Address: types.MustNewAddressFromHex("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913"),
		Topics: []*types.Hash{
			types.MustNewHashFromHex("0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925"),
			types.MustNewHashFromHex("0x0000000000000000000000006667c8dc9fbfec411e7c1ee2b24de960149f930f"),
			types.MustNewHashFromHex("0x000000000000000000000000ba12222222228d8ba445958a75a0704d566bf2c8"),
		},
	}}
	used, err = ExtractAuthorizationUsed(unrelated)
	require.NoError(t, err)
	require.Empty(t, used)
	canceled, err = ExtractAuthorizationCanceled(unrelated)
	require.NoError(t, err)
	require.Empty(t, canceled)
}

func TestExtractSkipsOtherTopicCount(t *testing.T) {
	usdc := types.MustNewAddressFromHex("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913")
	logs := []core.Log{
		{
			Address: usdc,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x98de503528ee59b575ef0c0a2576a82497bfc029a5685b209e9ec333479b10a5"),
				types.MustNewHashFromHex("0x0000000000000000000000006667c8dc9fbfec411e7c1ee2b24de960149f930f"),
			},
		},
		{
			Address: usdc,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x1cdd46ff242716cdaa72d159d339a485b3438398348d68f09d7c8c0a59353d81"),
				types.MustNewHashFromHex("0x0000000000000000000000006667c8dc9fbfec411e7c1ee2b24de960149f930f"),
				types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132"),
				types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132"),
			},
		},
		{
			Address: usdc,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x98de503528ee59b575ef0c0a2576a82497bfc029a5685b209e9ec333479b10a5"),
			},
		},
	}

	used, err := ExtractAuthorizationUsed(logs)
	require.NoError(t, err)
	require.Empty(t, used)
	canceled, err := ExtractAuthorizationCanceled(logs)
	require.NoError(t, err)
	require.Empty(t, canceled)
}

func TestExtractRejectsDirtyAuthorizerTopic(t *testing.T) {
	usdc := types.MustNewAddressFromHex("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913")
	dirty := types.MustNewHashFromHex("0xff00000000000000000000006667c8dc9fbfec411e7c1ee2b24de960149f930f")
	nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")

	_, err := ExtractAuthorizationUsed([]core.Log{{}, {
		Address: usdc,
		Topics:  []*types.Hash{types.MustNewHashFromHex("0x98de503528ee59b575ef0c0a2576a82497bfc029a5685b209e9ec333479b10a5"), dirty, nonce},
	}})
	require.ErrorContains(t, err, "erc3009: extractAuthorizationUsed: logs[1]: ")

	_, err = ExtractAuthorizationCanceled([]core.Log{{
		Address: usdc,
		Topics:  []*types.Hash{types.MustNewHashFromHex("0x1cdd46ff242716cdaa72d159d339a485b3438398348d68f09d7c8c0a59353d81"), dirty, nonce},
	}})
	require.ErrorContains(t, err, "erc3009: extractAuthorizationCanceled: logs[0]: ")

	_, err = ExtractAuthorizationUsed([]core.Log{{
		Address: usdc,
		Topics:  []*types.Hash{types.MustNewHashFromHex("0x98de503528ee59b575ef0c0a2576a82497bfc029a5685b209e9ec333479b10a5"), types.MustNewHashFromHex("0x0000000000000000000000006667c8dc9fbfec411e7c1ee2b24de960149f930f"), nil},
	}})
	require.ErrorContains(t, err, "erc3009: extractAuthorizationUsed: logs[0]: ")
}

func TestExtractAuthorizationUsedRealBaseUSDCReceipt(t *testing.T) {
	usdc := types.MustNewAddressFromHex("0x833589fcd6edb6e08f4c7c32d4f71b54bda02913")
	transferData, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000003e8")
	require.NoError(t, err)
	logs := []core.Log{
		{
			Address: usdc,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0x98de503528ee59b575ef0c0a2576a82497bfc029a5685b209e9ec333479b10a5"),
				types.MustNewHashFromHex("0x00000000000000000000000052af3e6d13f7c13ec887a2e69058a1432aa5b768"),
				types.MustNewHashFromHex("0x83808926f1f1aa03ac1cc9df37fb07cbbf5fdfa1fdc91b94d918281c8c9039e1"),
			},
		},
		{
			Address: usdc,
			Topics: []*types.Hash{
				types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"),
				types.MustNewHashFromHex("0x00000000000000000000000052af3e6d13f7c13ec887a2e69058a1432aa5b768"),
				types.MustNewHashFromHex("0x00000000000000000000000044adc7d3199486730d6346f2dc2424de97124700"),
			},
			Data: transferData,
		},
	}

	used, err := ExtractAuthorizationUsed(logs)
	require.NoError(t, err)
	require.Len(t, used, 1)
	require.True(t, used[0].Contract.Equal(usdc))
	require.True(t, used[0].Authorizer.Equal(types.MustNewAddressFromHex("0x52af3E6D13f7C13EC887A2E69058A1432aa5B768")))
	require.Equal(t, "0x83808926f1f1aa03ac1cc9df37fb07cbbf5fdfa1fdc91b94d918281c8c9039e1", used[0].Nonce.String())

	canceled, err := ExtractAuthorizationCanceled(logs)
	require.NoError(t, err)
	require.Empty(t, canceled)
}
