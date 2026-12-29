package morpho

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractForceDeallocate(t *testing.T) {
	vault := types.MustNewAddressFromHex("0xBEEF01735c132Ada46AA9aA4c54623cAA92A64CB")
	sender := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	adapter := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	id := types.MustNewHashFromHex("0x00000000000000000000000000000000000000000000000000000000000000ff")
	topic, ok := forceDeallocateV2Event.Topic0()
	require.True(t, ok)
	require.Equal(t, "0xb98216be0267fa550428a584fe6ac1ef0f39788e0198372100e813444afecd29", encoding.Hex.EncodePrefixed(topic[:]))

	data, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256, abi.Slice(abi.Bytes32), abi.Uint256), adapter, big.NewInt(500), []any{id.Bytes(), id.Bytes()}, big.NewInt(3))
	require.NoError(t, err)
	senderTopic, err := abi.Pack(abi.NewTypes(abi.Address), sender)
	require.NoError(t, err)
	log := core.Log{
		Address: vault,
		Topics:  []types.Hash{*types.NewHashFromBytes(topic[:]), *types.NewHashFromBytes(senderTopic), *types.NewHashFromBytes(senderTopic)},
		Data:    data,
	}
	other := core.Log{Address: vault, Topics: []types.Hash{*types.NewHashFromBytes(make([]byte, 32))}}

	events, err := ExtractForceDeallocate([]core.Log{other, log, {}})
	require.NoError(t, err)
	require.Len(t, events, 1)
	e := events[0]
	require.True(t, e.Contract.Equal(vault))
	require.True(t, e.Sender.Equal(sender))
	require.True(t, e.Adapter.Equal(adapter))
	require.True(t, e.OnBehalf.Equal(sender))
	require.Equal(t, "500", e.Assets.String())
	require.Equal(t, []types.Hash{*id, *id}, e.IDs)
	require.Equal(t, "3", e.PenaltyAssets.String())

	log.Data = data[:64]
	_, err = ExtractForceDeallocate([]core.Log{log})
	require.ErrorContains(t, err, "morpho: extractForceDeallocate: logs[0]: ")
}

func TestExtractAccrueInterest(t *testing.T) {
	vault := types.MustNewAddressFromHex("0xBEEF01735c132Ada46AA9aA4c54623cAA92A64CB")
	topic, ok := accrueInterestV2Event.Topic0()
	require.True(t, ok)
	require.Equal(t, "0x4dec04e750ca11537cabcd8a9eab06494de08da3735bc8871cd41250e190bc04", encoding.Hex.EncodePrefixed(topic[:]))

	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(100), big.NewInt(105), big.NewInt(2), big.NewInt(1))
	require.NoError(t, err)
	log := core.Log{Address: vault, Topics: []types.Hash{*types.NewHashFromBytes(topic[:])}, Data: data}

	events, err := ExtractAccrueInterest([]core.Log{log})
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.True(t, events[0].Contract.Equal(vault))
	require.Equal(t, []string{"100", "105", "2", "1"}, []string{events[0].PreviousTotalAssets.String(), events[0].NewTotalAssets.String(), events[0].PerformanceFeeShares.String(), events[0].ManagementFeeShares.String()})

	log.Data = data[:96]
	_, err = ExtractAccrueInterest([]core.Log{log})
	require.ErrorContains(t, err, "morpho: extractAccrueInterest: logs[0]: ")
}
