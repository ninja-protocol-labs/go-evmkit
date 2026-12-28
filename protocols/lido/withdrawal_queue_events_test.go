package lido

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractWithdrawalRequested(t *testing.T) {
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	requestor := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	owner := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	topic0 := types.MustNewHashFromHex("0xf0cb471f23fb74ea44b8252eb1881a2dca546288d9f6e90d1a0e82fe0ed342ab")
	id := types.NewHashFromBytes(big.NewInt(145111).Bytes())
	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(100_000_000_000_000), big.NewInt(79_794_876_193_641))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: queue},
		{Address: queue, Topics: []types.Hash{*topic0, *id, *types.NewHashFromBytes(requestor.Bytes()), *types.NewHashFromBytes(owner.Bytes())}, Data: data},
		{Address: queue, Topics: []types.Hash{*topic0, *id}, Data: data},
		{Address: queue, Topics: []types.Hash{*types.MustNewHashFromHex("0x6ad26c5e238e7d002799f9a5db07e81ef14e37386ae03496d7a7ef04713e145b"), *id, *types.NewHashFromBytes(requestor.Bytes()), *types.NewHashFromBytes(owner.Bytes())}, Data: data[:32]},
	}

	events, err := ExtractWithdrawalRequested(logs)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, *NewWithdrawalRequestedEvent(queue, big.NewInt(145111), requestor, owner, big.NewInt(100_000_000_000_000), big.NewInt(79_794_876_193_641)), events[0])

	none, err := ExtractWithdrawalRequested(nil)
	require.NoError(t, err)
	require.Empty(t, none)

	_, err = ExtractWithdrawalRequested([]core.Log{{Address: queue, Topics: []types.Hash{*topic0, {}, {}, {}}, Data: []byte{0x01}}})
	require.ErrorContains(t, err, "lido: extractWithdrawalRequested: logs[0]: ")
}

func TestExtractWithdrawalsFinalized(t *testing.T) {
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	topic0 := types.MustNewHashFromHex("0x197874c72af6a06fb0aa4fab45fd39c7cb61ac0992159872dc3295207da7e9eb")
	from := types.NewHashFromBytes(big.NewInt(144066).Bytes())
	to := types.NewHashFromBytes(big.NewInt(144500).Bytes())
	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(5_000_000_000_000_000_000), big.NewInt(4_000_000_000_000_000_000), big.NewInt(1767000000))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: queue, Topics: []types.Hash{*topic0, *from, *to}, Data: data},
		{Address: queue, Topics: []types.Hash{*topic0, *from}, Data: data},
	}

	events, err := ExtractWithdrawalsFinalized(logs)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, *NewWithdrawalsFinalizedEvent(queue, big.NewInt(144066), big.NewInt(144500), big.NewInt(5_000_000_000_000_000_000), big.NewInt(4_000_000_000_000_000_000), big.NewInt(1767000000)), events[0])

	_, err = ExtractWithdrawalsFinalized([]core.Log{{Address: queue, Topics: []types.Hash{*topic0, {}, {}}, Data: data[:64]}})
	require.ErrorContains(t, err, "lido: extractWithdrawalsFinalized: logs[0]: ")
}

func TestExtractWithdrawalClaimed(t *testing.T) {
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	owner := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	receiver := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	topic0 := types.MustNewHashFromHex("0x6ad26c5e238e7d002799f9a5db07e81ef14e37386ae03496d7a7ef04713e145b")
	id := types.NewHashFromBytes(big.NewInt(145111).Bytes())
	data, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(99_999_999_999_999))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: queue, Topics: []types.Hash{*topic0, *id, *types.NewHashFromBytes(owner.Bytes()), *types.NewHashFromBytes(receiver.Bytes())}, Data: data},
		{Address: queue, Topics: []types.Hash{*topic0, *id, *types.NewHashFromBytes(owner.Bytes())}, Data: data},
	}

	events, err := ExtractWithdrawalClaimed(logs)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, *NewWithdrawalClaimedEvent(queue, big.NewInt(145111), owner, receiver, big.NewInt(99_999_999_999_999)), events[0])

	_, err = ExtractWithdrawalClaimed([]core.Log{{Address: queue, Topics: []types.Hash{*topic0, {}, {}, {}}, Data: nil}})
	require.ErrorContains(t, err, "lido: extractWithdrawalClaimed: logs[0]: ")
}
