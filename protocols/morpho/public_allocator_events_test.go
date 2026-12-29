package morpho

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractPublicAllocations(t *testing.T) {
	allocator := types.MustNewAddressFromHex("0xAED282B8aD9257BB1272e93aE63A32A53621e412")
	sender := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	vault := types.MustNewAddressFromHex("0xbeef0e0834849aCC03f0089F01f4F1Eeb06873C9")
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	fromID := types.MustNewHashFromHex("0x8793cf302b8ffd655ab97bd1c695dbd967807e8367a65cb2f4edaf1380ba1bda")
	toID := types.MustNewHashFromHex("0x9458ae5bae717f315b889d5951bd47a3b46af573f47785cf26095d2a40ba800c")
	senderWord, err := abi.Pack(abi.NewTypes(abi.Address), sender)
	require.NoError(t, err)
	vaultWord, err := abi.Pack(abi.NewTypes(abi.Address), vault)
	require.NoError(t, err)
	reallocateTopic, ok := allocatorReallocateEvent.Topic0()
	require.True(t, ok)
	idleTopic, ok := allocatorAllocateFromIdleEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0x813a174ef9435466c79f45c3051c14bab72e0c8f5d0f265105e33c3d6d5ddcf7", types.NewHashFromBytes(reallocateTopic[:]).String())
	require.Equal(t, "0x141dc311848af2dd1094d09b33fbf388787803a6f8d59038c066adf920300cff", types.NewHashFromBytes(idleTopic[:]).String())

	reallocateData, err := abi.Pack(abi.NewTypes(abi.Address, abi.Address, abi.Address, abi.Uint128, abi.Uint256), sender, from, to, big.NewInt(1000), big.NewInt(1))
	require.NoError(t, err)
	idleData, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint128, abi.Uint256), to, big.NewInt(2000), big.NewInt(2))
	require.NoError(t, err)

	events, err := ExtractPublicAllocations([]core.Log{
		{Address: allocator, Topics: []types.Hash{*types.NewHashFromBytes(reallocateTopic[:]), *types.NewHashFromBytes(vaultWord), *fromID, *toID}, Data: reallocateData},
		{Address: allocator, Topics: []types.Hash{*types.NewHashFromBytes(idleTopic[:]), *types.NewHashFromBytes(senderWord), *types.NewHashFromBytes(vaultWord), *toID}, Data: idleData},
		{Address: allocator, Topics: []types.Hash{*types.NewHashFromBytes(idleTopic[:])}, Data: idleData},
		{Address: allocator},
	})
	require.NoError(t, err)
	require.Equal(t, []PublicAllocationEvent{
		*NewPublicAllocationEvent(allocator, sender, vault, from, fromID, to, toID, big.NewInt(1000), big.NewInt(1)),
		*NewPublicAllocationEvent(allocator, sender, vault, nil, nil, to, toID, big.NewInt(2000), big.NewInt(2)),
	}, events)

	_, err = ExtractPublicAllocations([]core.Log{{Address: allocator, Topics: []types.Hash{*types.NewHashFromBytes(reallocateTopic[:]), *types.NewHashFromBytes(vaultWord), *fromID, *toID}, Data: reallocateData[:32]}})
	require.ErrorContains(t, err, "morpho: extractPublicAllocations: logs[0]: ")
}
