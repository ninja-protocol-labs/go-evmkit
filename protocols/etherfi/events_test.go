package etherfi

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractDepositAndWithdraw(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x308861A430be4cce5502d0A12724771Fc6DaF216")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	referral := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	deposit := types.MustNewHashFromHex("0xa241faf62e66ce518d1934ce4c936d806a02289ba483fac23beb8c15755be90d")
	withdraw := types.MustNewHashFromHex("0xb9da3f3df62c28aca604806cc6ee9678189d7591ef511a77bb040fa8361e9e02")
	userTopic := types.NewHashFromBytes(user.Bytes())
	depositData, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint8, abi.Address), big.NewInt(1e15), uint8(1), referral)
	require.NoError(t, err)
	withdrawData, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256, abi.Uint8), referral, big.NewInt(1e15), uint8(1))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: pool},
		{Address: pool, Topics: []types.Hash{*deposit, *userTopic}, Data: depositData},
		{Address: pool, Topics: []types.Hash{*deposit}, Data: depositData},
		{Address: pool, Topics: []types.Hash{*withdraw, *userTopic}, Data: withdrawData},
	}

	deposits, err := ExtractDeposit(logs)
	require.NoError(t, err)
	require.Len(t, deposits, 1)
	require.Equal(t, *NewDepositEvent(pool, user, big.NewInt(1e15), 1, referral), deposits[0])

	withdraws, err := ExtractWithdraw(logs)
	require.NoError(t, err)
	require.Len(t, withdraws, 1)
	require.Equal(t, *NewWithdrawEvent(pool, user, referral, big.NewInt(1e15), 1), withdraws[0])

	none, err := ExtractDeposit(nil)
	require.NoError(t, err)
	require.Empty(t, none)

	_, err = ExtractDeposit([]core.Log{{Address: pool, Topics: []types.Hash{*deposit, *userTopic}, Data: depositData[:64]}})
	require.ErrorContains(t, err, "etherfi: extractDeposit: logs[0]: ")
	_, err = ExtractWithdraw([]core.Log{{Address: pool, Topics: []types.Hash{*withdraw, *userTopic}, Data: withdrawData[:64]}})
	require.ErrorContains(t, err, "etherfi: extractWithdraw: logs[0]: ")
}

func TestExtractWithdrawRequestCreatedAndClaimed(t *testing.T) {
	nft := types.MustNewAddressFromHex("0x7d5706f6ef3F89B3951E23e557CDFBC3239D4E2c")
	owner := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	created := types.MustNewHashFromHex("0xe8c5062a529781e00d69c769270eb1f1ae6feb921aa80d238bb7b4b919b1ab22")
	claimed := types.MustNewHashFromHex("0x31712d805743a128cf0ab8cdf453da51797d2e6f674bd1e5d77d92e1518e4921")
	idTopic := types.NewHashFromBytes(big.NewInt(85700).FillBytes(make([]byte, 32)))
	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Address), big.NewInt(1e15), big.NewInt(899385668891928), owner)
	require.NoError(t, err)

	logs := []core.Log{
		{Address: nft, Topics: []types.Hash{*created, *idTopic}, Data: data},
		{Address: nft, Topics: []types.Hash{*claimed, *idTopic}, Data: data},
		{Address: nft, Topics: []types.Hash{*claimed}, Data: data},
	}

	creations, err := ExtractWithdrawRequestCreated(logs)
	require.NoError(t, err)
	require.Len(t, creations, 1)
	require.Equal(t, *NewWithdrawRequestCreatedEvent(nft, big.NewInt(85700), big.NewInt(1e15), big.NewInt(899385668891928), owner), creations[0])

	claims, err := ExtractWithdrawRequestClaimed(logs)
	require.NoError(t, err)
	require.Len(t, claims, 1)
	require.Equal(t, *NewWithdrawRequestClaimedEvent(nft, big.NewInt(85700), big.NewInt(1e15), big.NewInt(899385668891928), owner), claims[0])

	_, err = ExtractWithdrawRequestCreated([]core.Log{{Address: nft, Topics: []types.Hash{*created, *idTopic}, Data: data[:64]}})
	require.ErrorContains(t, err, "etherfi: extractWithdrawRequestCreated: logs[0]: ")
	_, err = ExtractWithdrawRequestClaimed([]core.Log{{Address: nft, Topics: []types.Hash{*claimed, *idTopic}, Data: data[:64]}})
	require.ErrorContains(t, err, "etherfi: extractWithdrawRequestClaimed: logs[0]: ")
}
