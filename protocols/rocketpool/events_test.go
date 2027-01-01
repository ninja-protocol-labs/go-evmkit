package rocketpool

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractDepositReceived(t *testing.T) {
	pool := types.MustNewAddressFromHex("0xCE15294273CFb9D9b628F4D61636623decDF4fdC")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	topic0 := types.MustNewHashFromHex("0x7aa1a8eb998c779420645fc14513bf058edb347d95c2fc2e6845bdc22f888631")
	userTopic := types.NewHashFromBytes(user.Bytes())
	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(1e16), big.NewInt(1767225600))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: pool},
		{Address: pool, Topics: []types.Hash{*topic0, *userTopic}, Data: data},
		{Address: pool, Topics: []types.Hash{*topic0}, Data: data},
		{Address: pool, Topics: []types.Hash{*types.MustNewHashFromHex("0xef51b4c870b8b0100eae2072e91db01222a303072af3728e58c9d4d2da33127f"), *userTopic}, Data: data},
	}

	events, err := ExtractDepositReceived(logs)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, *NewDepositReceivedEvent(pool, user, big.NewInt(1e16), big.NewInt(1767225600)), events[0])

	none, err := ExtractDepositReceived(nil)
	require.NoError(t, err)
	require.Empty(t, none)

	_, err = ExtractDepositReceived([]core.Log{{Address: pool, Topics: []types.Hash{*topic0, *userTopic}, Data: []byte{0x01}}})
	require.ErrorContains(t, err, "rocketpool: extractDepositReceived: logs[0]: ")
}

func TestExtractTokensMintedAndBurned(t *testing.T) {
	reth := types.MustNewAddressFromHex("0xae78736Cd615f374D3085123A210448E74Fc6393")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	minted := types.MustNewHashFromHex("0x6155cfd0fd028b0ca77e8495a60cbe563e8bce8611f0aad6fedbdaafc05d44a2")
	burned := types.MustNewHashFromHex("0x19783b34589160c168487dc7f9c51ae0bcefe67a47d6708fba90f6ce0366d3d1")
	userTopic := types.NewHashFromBytes(user.Bytes())
	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(8477891234), big.NewInt(9995000000), big.NewInt(1767225600))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: reth, Topics: []types.Hash{*minted, *userTopic}, Data: data},
		{Address: reth, Topics: []types.Hash{*burned, *userTopic}, Data: data},
	}

	mints, err := ExtractTokensMinted(logs)
	require.NoError(t, err)
	require.Len(t, mints, 1)
	require.Equal(t, *NewTokensMintedEvent(reth, user, big.NewInt(8477891234), big.NewInt(9995000000), big.NewInt(1767225600)), mints[0])

	burns, err := ExtractTokensBurned(logs)
	require.NoError(t, err)
	require.Len(t, burns, 1)
	require.Equal(t, *NewTokensBurnedEvent(reth, user, big.NewInt(8477891234), big.NewInt(9995000000), big.NewInt(1767225600)), burns[0])

	short := data[:64]
	_, err = ExtractTokensMinted([]core.Log{{Address: reth, Topics: []types.Hash{*minted, *userTopic}, Data: short}})
	require.ErrorContains(t, err, "rocketpool: extractTokensMinted: logs[0]: ")
	_, err = ExtractTokensBurned([]core.Log{{Address: reth, Topics: []types.Hash{*burned, *userTopic}, Data: short}})
	require.ErrorContains(t, err, "rocketpool: extractTokensBurned: logs[0]: ")
}
