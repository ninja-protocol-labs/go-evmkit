package v4

import (
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractTakerApprovals(t *testing.T) {
	taker := types.MustNewAddressFromHex("0x6c044c0D3801499bCAbfAd458B70880bc518e9F7")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	owner := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	spender := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	withdrawTopic, ok := withdrawApprovalEvent.Topic0()
	require.True(t, ok)
	borrowTopic, ok := borrowApprovalEvent.Topic0()
	require.True(t, ok)
	data, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), spender, big.NewInt(500))
	require.NoError(t, err)
	reserve := *types.NewHashFromBytes(big.NewInt(7).FillBytes(make([]byte, 32)))

	logs := []core.Log{
		{Address: taker, Topics: []types.Hash{*types.NewHashFromBytes([]byte(strings.Repeat("\x11", 32)))}, Data: data},
		{
			Address: taker,
			Topics: []types.Hash{
				*types.NewHashFromBytes(withdrawTopic[:]),
				*types.NewHashFromBytes(spoke.Bytes()),
				reserve,
				*types.NewHashFromBytes(owner.Bytes()),
			},
			Data: data,
		},
		{
			Address: taker,
			Topics: []types.Hash{
				*types.NewHashFromBytes(borrowTopic[:]),
				*types.NewHashFromBytes(spoke.Bytes()),
				reserve,
				*types.NewHashFromBytes(owner.Bytes()),
			},
			Data: data,
		},
		{Address: taker, Topics: []types.Hash{*types.NewHashFromBytes(withdrawTopic[:]), *types.NewHashFromBytes(owner.Bytes())}, Data: data},
		{Address: taker},
	}

	withdraws, err := ExtractWithdrawApprovals(logs)
	require.NoError(t, err)
	require.Len(t, withdraws, 1)
	require.True(t, withdraws[0].Contract.Equal(taker))
	require.True(t, withdraws[0].Spoke.Equal(spoke))
	require.True(t, withdraws[0].Owner.Equal(owner))
	require.True(t, withdraws[0].Spender.Equal(spender))
	require.Equal(t, "7", withdraws[0].ReserveID.String())
	require.Equal(t, "500", withdraws[0].Amount.String())

	borrows, err := ExtractBorrowApprovals(logs)
	require.NoError(t, err)
	require.Len(t, borrows, 1)
	require.True(t, borrows[0].Owner.Equal(owner))
	require.True(t, borrows[0].Spender.Equal(spender))
	require.Equal(t, "7", borrows[0].ReserveID.String())
	require.Equal(t, "500", borrows[0].Amount.String())

	logs[1].Data = data[:63]
	_, err = ExtractWithdrawApprovals(logs)
	require.ErrorContains(t, err, "aavev4: extractWithdrawApprovals: logs[1]: ")
	logs[2].Data = nil
	_, err = ExtractBorrowApprovals(logs)
	require.ErrorContains(t, err, "aavev4: extractBorrowApprovals: logs[2]: ")
}

func TestExtractTakerOnBehalfOf(t *testing.T) {
	taker := types.MustNewAddressFromHex("0x6c044c0D3801499bCAbfAd458B70880bc518e9F7")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	caller := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	withdrawTopic, ok := withdrawOnBehalfOfEvent.Topic0()
	require.True(t, ok)
	borrowTopic, ok := borrowOnBehalfOfEvent.Topic0()
	require.True(t, ok)
	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(2), big.NewInt(999), big.NewInt(1_000))
	require.NoError(t, err)

	logs := []core.Log{
		{
			Address: taker,
			Topics: []types.Hash{
				*types.NewHashFromBytes(withdrawTopic[:]),
				*types.NewHashFromBytes(spoke.Bytes()),
				*types.NewHashFromBytes(caller.Bytes()),
				*types.NewHashFromBytes(user.Bytes()),
			},
			Data: data,
		},
		{
			Address: taker,
			Topics: []types.Hash{
				*types.NewHashFromBytes(borrowTopic[:]),
				*types.NewHashFromBytes(spoke.Bytes()),
				*types.NewHashFromBytes(caller.Bytes()),
				*types.NewHashFromBytes(user.Bytes()),
			},
			Data: data,
		},
	}

	withdraws, err := ExtractWithdrawsOnBehalfOf(logs)
	require.NoError(t, err)
	require.Len(t, withdraws, 1)
	require.True(t, withdraws[0].Contract.Equal(taker))
	require.True(t, withdraws[0].Spoke.Equal(spoke))
	require.True(t, withdraws[0].Caller.Equal(caller))
	require.True(t, withdraws[0].OnBehalfOf.Equal(user))
	require.Equal(t, "2", withdraws[0].ReserveID.String())
	require.Equal(t, "999", withdraws[0].WithdrawnShares.String())
	require.Equal(t, "1000", withdraws[0].WithdrawnAmount.String())

	borrows, err := ExtractBorrowsOnBehalfOf(logs)
	require.NoError(t, err)
	require.Len(t, borrows, 1)
	require.Equal(t, "999", borrows[0].DrawnShares.String())
	require.Equal(t, "1000", borrows[0].DrawnAmount.String())

	logs[0].Data = data[:95]
	_, err = ExtractWithdrawsOnBehalfOf(logs)
	require.ErrorContains(t, err, "aavev4: extractWithdrawsOnBehalfOf: logs[0]: ")
	logs[1].Data = data[:95]
	_, err = ExtractBorrowsOnBehalfOf(logs)
	require.ErrorContains(t, err, "aavev4: extractBorrowsOnBehalfOf: logs[1]: ")
}
