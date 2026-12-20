package erc4626

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractDepositsRealSDAILog(t *testing.T) {
	data, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000038273ba47fc43ad30000000000000000000000000000000000000000000000002f6fab721b3a4979476")
	require.NoError(t, err)
	logs := []core.Log{{
		Address: types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea"),
		Topics: []types.Hash{
			*types.MustNewHashFromHex("0xdcbc1c05240f31ff3ad067ef1ee35ce4997762752e3a095284754544f4c709d7"),
			*types.MustNewHashFromHex("0x00000000000000000000000042180d6de102232fa65f8b62d16d7e5c2154d759"),
			*types.MustNewHashFromHex("0x00000000000000000000000042180d6de102232fa65f8b62d16d7e5c2154d759"),
		},
		Data:        data,
		BlockNumber: 26554457,
		TxHash:      types.MustNewHashFromHex("0xc63f7c5892ba1aed9ecc0db1109612b95cbf9e71f87ae5e44b8fdf20819e2dd6"),
		LogIndex:    296,
	}}

	deposits, err := ExtractDeposits(logs)
	require.NoError(t, err)
	require.Len(t, deposits, 1)
	require.True(t, deposits[0].Contract.Equal(types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")))
	require.True(t, deposits[0].Sender.Equal(types.MustNewAddressFromHex("0x42180d6de102232fa65f8b62d16d7e5c2154d759")))
	require.True(t, deposits[0].Owner.Equal(types.MustNewAddressFromHex("0x42180d6de102232fa65f8b62d16d7e5c2154d759")))
	require.Equal(t, "16573515235000000000000", deposits[0].Assets.String())
	require.Equal(t, "14000697953357504418934", deposits[0].Shares.String())

	withdrawals, err := ExtractWithdrawals(logs)
	require.NoError(t, err)
	require.Empty(t, withdrawals)
}

func TestExtractWithdrawalsRealSDAILog(t *testing.T) {
	data, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000402c0ae34cecd348a400000000000000000000000000000000000000000000003635c9adc5dea00000")
	require.NoError(t, err)
	logs := []core.Log{{
		Address: types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea"),
		Topics: []types.Hash{
			*types.MustNewHashFromHex("0xfbde797d201c681b91056529119e0b02407c7bb96a4a2c75c01fc9667232c8db"),
			*types.MustNewHashFromHex("0x0000000000000000000000008f10b468b06c6fd214b65f87778827f7d113f996"),
			*types.MustNewHashFromHex("0x0000000000000000000000008f10b468b06c6fd214b65f87778827f7d113f996"),
			*types.MustNewHashFromHex("0x0000000000000000000000008f10b468b06c6fd214b65f87778827f7d113f996"),
		},
		Data:        data,
		BlockNumber: 26554763,
		TxHash:      types.MustNewHashFromHex("0x96974152aae44bfaad0bd49f38ebb4afe0f43ebf0ed5ba898e9170f504a6f21a"),
		LogIndex:    294,
	}}

	withdrawals, err := ExtractWithdrawals(logs)
	require.NoError(t, err)
	require.Len(t, withdrawals, 1)
	require.True(t, withdrawals[0].Contract.Equal(types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")))
	require.True(t, withdrawals[0].Sender.Equal(types.MustNewAddressFromHex("0x8f10b468b06c6fd214b65f87778827f7d113f996")))
	require.True(t, withdrawals[0].Receiver.Equal(types.MustNewAddressFromHex("0x8f10b468b06c6fd214b65f87778827f7d113f996")))
	require.True(t, withdrawals[0].Owner.Equal(types.MustNewAddressFromHex("0x8f10b468b06c6fd214b65f87778827f7d113f996")))
	require.Equal(t, "1183765219524377528484", withdrawals[0].Assets.String())
	require.Equal(t, "1000000000000000000000", withdrawals[0].Shares.String())

	deposits, err := ExtractDeposits(logs)
	require.NoError(t, err)
	require.Empty(t, deposits)
}

func TestExtractSkipsUnrelatedAndMisshapenLogs(t *testing.T) {
	word := make([]byte, 64)
	logs := []core.Log{
		{Address: types.ZeroAddress()},
		{Address: types.ZeroAddress(), Topics: []types.Hash{{}}},
		{
			Address: types.ZeroAddress(),
			Topics: []types.Hash{
				*types.MustNewHashFromHex("0xe1fffcc4923d04b559f4d29a8bfc6cda04eb5b0d3c460751c2402c5c5cc9109c"),
				*types.MustNewHashFromHex("0x0000000000000000000000004200000000000000000000000000000000000006"),
			},
			Data: word[:32],
		},
		{
			Address: types.ZeroAddress(),
			Topics: []types.Hash{
				*types.MustNewHashFromHex("0xdcbc1c05240f31ff3ad067ef1ee35ce4997762752e3a095284754544f4c709d7"),
				*types.MustNewHashFromHex("0x0000000000000000000000004200000000000000000000000000000000000006"),
			},
			Data: word,
		},
		{
			Address: types.ZeroAddress(),
			Topics: []types.Hash{
				*types.MustNewHashFromHex("0xfbde797d201c681b91056529119e0b02407c7bb96a4a2c75c01fc9667232c8db"),
				*types.MustNewHashFromHex("0x0000000000000000000000004200000000000000000000000000000000000006"),
				*types.MustNewHashFromHex("0x0000000000000000000000004200000000000000000000000000000000000006"),
			},
			Data: word,
		},
	}

	deposits, err := ExtractDeposits(logs)
	require.NoError(t, err)
	require.Empty(t, deposits)
	withdrawals, err := ExtractWithdrawals(logs)
	require.NoError(t, err)
	require.Empty(t, withdrawals)

	deposits, err = ExtractDeposits(nil)
	require.NoError(t, err)
	require.Empty(t, deposits)
}

func TestExtractRejectsMalformedData(t *testing.T) {
	short := []core.Log{{
		Address: types.ZeroAddress(),
		Topics: []types.Hash{
			*types.MustNewHashFromHex("0xdcbc1c05240f31ff3ad067ef1ee35ce4997762752e3a095284754544f4c709d7"),
			*types.MustNewHashFromHex("0x0000000000000000000000004200000000000000000000000000000000000006"),
			*types.MustNewHashFromHex("0x0000000000000000000000004200000000000000000000000000000000000006"),
		},
		Data: make([]byte, 63),
	}}
	_, err := ExtractDeposits(short)
	require.ErrorContains(t, err, "erc4626: extractDeposits: logs[0]: ")

	dirtyTopic := []core.Log{{
		Address: types.ZeroAddress(),
		Topics: []types.Hash{
			*types.MustNewHashFromHex("0xfbde797d201c681b91056529119e0b02407c7bb96a4a2c75c01fc9667232c8db"),
			*types.MustNewHashFromHex("0x0100000000000000000000004200000000000000000000000000000000000006"),
			*types.MustNewHashFromHex("0x0000000000000000000000004200000000000000000000000000000000000006"),
			*types.MustNewHashFromHex("0x0000000000000000000000004200000000000000000000000000000000000006"),
		},
		Data: make([]byte, 64),
	}}
	_, err = ExtractWithdrawals(dirtyTopic)
	require.ErrorContains(t, err, "erc4626: extractWithdrawals: logs[0]: ")
}

func TestExtractKeepsOrderAndContracts(t *testing.T) {
	vaultA := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
	vaultB := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	data := make([]byte, 64)
	data[31] = 7
	data[63] = 5
	topics := []types.Hash{
		*types.MustNewHashFromHex("0xdcbc1c05240f31ff3ad067ef1ee35ce4997762752e3a095284754544f4c709d7"),
		*types.MustNewHashFromHex("0x0000000000000000000000004200000000000000000000000000000000000006"),
		*types.MustNewHashFromHex("0x0000000000000000000000004200000000000000000000000000000000000006"),
	}

	deposits, err := ExtractDeposits([]core.Log{{Address: vaultA, Topics: topics, Data: data}, {Address: vaultB, Topics: topics, Data: data}})
	require.NoError(t, err)
	require.Len(t, deposits, 2)
	require.True(t, deposits[0].Contract.Equal(vaultA))
	require.True(t, deposits[1].Contract.Equal(vaultB))
	require.Zero(t, big.NewInt(7).Cmp(deposits[1].Assets))
	require.Zero(t, big.NewInt(5).Cmp(deposits[1].Shares))
}
