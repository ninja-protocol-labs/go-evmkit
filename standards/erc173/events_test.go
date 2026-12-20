package erc173

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractOwnershipTransfers(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	other := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	ownershipTopic := types.MustNewHashFromHex("0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0")
	transferTopic := types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")
	zeroWord := types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000")
	holderWord := types.MustNewHashFromHex("0x000000000000000000000000000000000000000000000000000000000000b0b0")
	beefWord := types.MustNewHashFromHex("0x000000000000000000000000000000000000000000000000000000000000beef")

	transfers, err := ExtractOwnershipTransfers([]core.Log{
		{Address: contract, Topics: []types.Hash{*transferTopic, *zeroWord, *holderWord}},
		{Address: contract, Topics: []types.Hash{*ownershipTopic, *zeroWord, *holderWord}},
		{Address: contract, Topics: []types.Hash{*ownershipTopic, *holderWord}},
		{Address: contract, Topics: []types.Hash{*ownershipTopic, *holderWord, *beefWord, *zeroWord}},
		{Address: contract},
		{Address: contract, Topics: []types.Hash{{}}},
		{Address: other, Topics: []types.Hash{*ownershipTopic, *holderWord, *zeroWord}},
	})
	require.NoError(t, err)
	require.Len(t, transfers, 2, "a Transfer, two- and four-topic look-alikes and topic-less logs are skipped")
	require.True(t, transfers[0].Contract.Equal(contract))
	require.True(t, transfers[0].PreviousOwner.IsZero())
	require.Equal(t, "0x000000000000000000000000000000000000b0b0", transfers[0].NewOwner.String())
	require.True(t, transfers[0].IsInitial())
	require.True(t, transfers[1].Contract.Equal(other))
	require.True(t, transfers[1].IsRenounce())

	none, err := ExtractOwnershipTransfers(nil)
	require.NoError(t, err)
	require.Empty(t, none)

	dirty := types.MustNewHashFromHex("0x000000000000000000000001000000000000000000000000000000000000b0b0")
	_, err = ExtractOwnershipTransfers([]core.Log{{Address: contract, Topics: []types.Hash{*ownershipTopic, *dirty, *zeroWord}}})
	require.ErrorIs(t, err, abi.ErrDirtyPadding)
	require.ErrorContains(t, err, "erc173: extractOwnershipTransfers: logs[0]: ")
}

func TestExtractOwnershipTransfersFromRealMainnetDeploy(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x38930aae699c4cd99d1d794df9db41111b13092b")
	ownershipTopics := []types.Hash{
		*types.MustNewHashFromHex("0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0"),
		*types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000"),
		*types.MustNewHashFromHex("0x000000000000000000000000538c4f2afa012911851dadf0655cb61377e7a8eb"),
	}
	consecutiveTopics := []types.Hash{
		*types.MustNewHashFromHex("0xdeaa91b6123d068f5821d0fb0678463d1a8a6079fe8af5de3ce5e896dcf9133d"),
		*types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001"),
		*types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000"),
		*types.MustNewHashFromHex("0x0000000000000000000000004e142fe48c71092e78be1f1082fa8ce0cb15c354"),
	}
	consecutiveData, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000003e8")
	require.NoError(t, err)

	transfers, err := ExtractOwnershipTransfers([]core.Log{
		{Address: contract, Topics: ownershipTopics},
		{Address: contract, Topics: consecutiveTopics, Data: consecutiveData},
	})
	require.NoError(t, err)
	require.Len(t, transfers, 1)
	require.True(t, transfers[0].Contract.Equal(contract))
	require.True(t, transfers[0].IsInitial())
	require.False(t, transfers[0].IsRenounce())
	require.True(t, transfers[0].NewOwner.Equal(types.MustNewAddressFromHex("0x538c4f2afa012911851dadf0655cb61377e7a8eb")))
}
