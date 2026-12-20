package erc7540

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractRequests(t *testing.T) {
	vault := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	data, err := encoding.Hex.Decode("0x000000000000000000000000444444444444444444444444444444444444444400000000000000000000000000000000000000000000000000000000000003e8")
	require.NoError(t, err)
	topics := func(topic0 string) []types.Hash {
		return []types.Hash{
			*types.MustNewHashFromHex(topic0),
			*types.MustNewHashFromHex("0x0000000000000000000000002222222222222222222222222222222222222222"),
			*types.MustNewHashFromHex("0x0000000000000000000000003333333333333333333333333333333333333333"),
			*types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000007"),
		}
	}
	logs := []core.Log{
		{Address: vault, Topics: topics("0xbb58420bb8ce44e11b84e214cc0de10ce5e7c24d0355b2815c3d758b514cae72"), Data: data},
		{Address: vault, Topics: topics("0x1fdc681a13d8c5da54e301c7ce6542dcde4581e4725043fdab2db12ddc574506"), Data: data},
	}

	deposits, err := ExtractDepositRequests(logs)
	require.NoError(t, err)
	require.Len(t, deposits, 1)
	require.True(t, deposits[0].Contract.Equal(vault))
	require.True(t, deposits[0].Controller.Equal(types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")))
	require.True(t, deposits[0].Owner.Equal(types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")))
	require.Equal(t, int64(7), deposits[0].RequestID.Int64())
	require.True(t, deposits[0].Sender.Equal(types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")))
	require.Equal(t, int64(1000), deposits[0].Assets.Int64())

	redeems, err := ExtractRedeemRequests(logs)
	require.NoError(t, err)
	require.Len(t, redeems, 1)
	require.True(t, redeems[0].Controller.Equal(types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")))
	require.Equal(t, int64(7), redeems[0].RequestID.Int64())
	require.Equal(t, int64(1000), redeems[0].Shares.Int64())

	operators, err := ExtractOperatorSets(logs)
	require.NoError(t, err)
	require.Empty(t, operators)
}

func TestExtractOperatorSets(t *testing.T) {
	vault := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	for _, tc := range []struct {
		data string
		want bool
	}{
		{"0x0000000000000000000000000000000000000000000000000000000000000001", true},
		{"0x0000000000000000000000000000000000000000000000000000000000000000", false},
	} {
		data, err := encoding.Hex.Decode(tc.data)
		require.NoError(t, err)
		sets, err := ExtractOperatorSets([]core.Log{{
			Address: vault,
			Topics: []types.Hash{
				*types.MustNewHashFromHex("0xceb576d9f15e4e200fdb5096d64d5dfd667e16def20c1eefd14256d8e3faa267"),
				*types.MustNewHashFromHex("0x0000000000000000000000002222222222222222222222222222222222222222"),
				*types.MustNewHashFromHex("0x0000000000000000000000003333333333333333333333333333333333333333"),
			},
			Data: data,
		}})
		require.NoError(t, err)
		require.Len(t, sets, 1)
		require.True(t, sets[0].Contract.Equal(vault))
		require.True(t, sets[0].Controller.Equal(types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")))
		require.True(t, sets[0].Operator.Equal(types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")))
		require.Equal(t, tc.want, sets[0].Approved)
	}
}

func TestExtractSkipsMisshapenAndRejectsMalformed(t *testing.T) {
	topic0 := types.MustNewHashFromHex("0xbb58420bb8ce44e11b84e214cc0de10ce5e7c24d0355b2815c3d758b514cae72")
	addr := types.MustNewHashFromHex("0x0000000000000000000000002222222222222222222222222222222222222222")

	skipped, err := ExtractDepositRequests([]core.Log{
		{Topics: nil},
		{Topics: []types.Hash{{}}},
		{Topics: []types.Hash{*topic0, *addr, *addr}},
	})
	require.NoError(t, err)
	require.Empty(t, skipped)

	malformed, err := ExtractDepositRequests([]core.Log{{Topics: []types.Hash{*topic0, *addr, *addr, *addr}, Data: []byte{0x01}}})
	require.ErrorContains(t, err, "erc7540: extractDepositRequests: logs[0]: ")
	require.Nil(t, malformed)
}
