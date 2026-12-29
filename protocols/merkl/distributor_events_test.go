package merkl

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractDistributorEvents(t *testing.T) {
	distributor := types.MustNewAddressFromHex("0x3Ef3D8bA38EBe18DB133cEc108f4D14CE00Dd9Ae")
	claimedData, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000002c377012720f0c8c4")
	require.NoError(t, err)
	operatorToggledData, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	treeUpdatedData, err := encoding.Hex.Decode("0x4b71180d2c197c764795db3810e7f7a326774be7bec575197f883e34a19cb9170000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000006b33bce0")
	require.NoError(t, err)
	claimed := core.Log{Address: distributor, Topics: []types.Hash{*types.MustNewHashFromHex("0xf7a40077ff7a04c7e61f6f26fb13774259ddf1b6bce9ecf26a8276cdd3992683"), *types.MustNewHashFromHex("0x000000000000000000000000804528cbf2d6d27f3b0b35bddd7cbafbe06e83ba"), *types.MustNewHashFromHex("0x0000000000000000000000002c71f70e2ec720ae061ae7e0316fc9654d94f417")}, Data: claimedData}
	transfer := core.Log{Address: types.MustNewAddressFromHex("0x2c71f70e2ec720ae061ae7e0316fc9654d94f417"), Topics: []types.Hash{*types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"), *types.MustNewHashFromHex("0x0000000000000000000000003ef3d8ba38ebe18db133cec108f4d14ce00dd9ae"), *types.MustNewHashFromHex("0x000000000000000000000000804528cbf2d6d27f3b0b35bddd7cbafbe06e83ba")}, Data: claimedData}
	operatorToggled := core.Log{Address: distributor, Topics: []types.Hash{*types.MustNewHashFromHex("0x42343f44c66ea1eaffa334760d3da2cb731d2a0b3b3e30423df997faa36cc95c"), *types.MustNewHashFromHex("0x000000000000000000000000431ba6422f87a50555aee91ce85b07ded0945b69"), *types.MustNewHashFromHex("0x0000000000000000000000004f36c31144110bc94aa7acc067219e24fdbf16d0")}, Data: operatorToggledData}
	treeUpdated := core.Log{Address: distributor, Topics: []types.Hash{*types.MustNewHashFromHex("0x23aa2e4f757a7bd974085d3e11439a843b137b30905e3ffd51b2097c34aef62e")}, Data: treeUpdatedData}
	claimRecipientUpdated := core.Log{Address: distributor, Topics: []types.Hash{*types.MustNewHashFromHex("0x65e683f3800bc24dc7a30e42fb2e833290a4725be8b3658038a3f5d502f3d29f"), *types.MustNewHashFromHex("0x0000000000000000000000001111111111111111111111111111111111111111"), *types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000"), *types.MustNewHashFromHex("0x0000000000000000000000003333333333333333333333333333333333333333")}}
	logs := []core.Log{claimed, transfer, operatorToggled, treeUpdated, claimRecipientUpdated, {}}

	claims, err := ExtractClaims(logs)
	require.NoError(t, err)
	require.Len(t, claims, 1)
	require.True(t, claims[0].Contract.Equal(distributor))
	require.True(t, claims[0].User.Equal(types.MustNewAddressFromHex("0x804528Cbf2D6d27f3B0b35BDDd7CBaFBE06e83BA")))
	require.True(t, claims[0].Token.Equal(types.MustNewAddressFromHex("0x2c71f70e2Ec720AE061Ae7E0316fC9654d94f417")))
	require.Equal(t, "50978215774611622084", claims[0].Amount.String())

	toggles, err := ExtractOperatorToggles(logs)
	require.NoError(t, err)
	require.Len(t, toggles, 1)
	require.True(t, toggles[0].User.Equal(types.MustNewAddressFromHex("0x431ba6422f87a50555aee91ce85b07ded0945b69")))
	require.True(t, toggles[0].Operator.Equal(types.MustNewAddressFromHex("0x4f36c31144110bc94aa7acc067219e24fdbf16d0")))
	require.True(t, toggles[0].IsWhitelisted)

	trees, err := ExtractTreeUpdates(logs)
	require.NoError(t, err)
	require.Len(t, trees, 1)
	require.Equal(t, "0x4b71180d2c197c764795db3810e7f7a326774be7bec575197f883e34a19cb917", trees[0].MerkleRoot.String())
	require.True(t, trees[0].IPFSHash.IsZero())
	require.Equal(t, uint64(1_798_552_800), trees[0].EndOfDisputePeriod)

	recipients, err := ExtractClaimRecipientUpdates(logs)
	require.NoError(t, err)
	require.Len(t, recipients, 1)
	require.True(t, recipients[0].User.Equal(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")))
	require.True(t, recipients[0].Token.IsZero())
	require.True(t, recipients[0].Recipient.Equal(types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")))

	malformed := claimed
	malformed.Data = claimedData[:31]
	_, err = ExtractClaims([]core.Log{claimed, malformed})
	require.ErrorContains(t, err, "merkl: extractClaims: logs[1]: ")

	unindexed := operatorToggled
	unindexed.Topics = unindexed.Topics[:2]
	toggles, err = ExtractOperatorToggles([]core.Log{unindexed})
	require.NoError(t, err)
	require.Empty(t, toggles)
}
