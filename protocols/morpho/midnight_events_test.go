package morpho

import (
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractMidnightEvents(t *testing.T) {
	midnight := types.MustNewAddressFromHex("0xAdedD8ab6dE832766Fedf0FaC4992E5C4D3EA18A")
	marketCreatedData, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000002105000000000000000000000000adedd8ab6de832766fedf0fac4992e5c4d3ea18a000000000000000000000000833589fcd6edb6e08f4c7c32d4f71b54bda029130000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000006b1183f000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000b469cb9b4b863a0a6bb46e0c7cfbd427ef29a71b0000000000000000000000000000000000000000000000000000000000000001000000000000000000000000cbb7c0000ab88b473b1f5afd9ef808440eed33bf0000000000000000000000000000000000000000000000000bef55718ad600000000000000000000000000000000000000000000000000000429d069189e0000000000000000000000000000dfe43fd09981741f7b91eb51cf759d71a1407b9c")
	require.NoError(t, err)
	repayData, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000001b0000000000000000000000000091183d729be9f808c212b475e387a12e67850a7")
	require.NoError(t, err)
	withdrawData, err := encoding.Hex.Decode("0x0000000000000000000000000c9285a787922f5495601cd836ee2364f957a5b500000000000000000000000000000000000000000000000000000000000001b70000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	supplyCollateralData, err := encoding.Hex.Decode("0x000000000000000000000000091183d729be9f808c212b475e387a12e67850a7000000000000000000000000000000000000000000000000000000000000cfb6")
	require.NoError(t, err)
	withdrawCollateralData, err := encoding.Hex.Decode("0x000000000000000000000000c26e966dca75d8aab00e7f15e6bb5fb663f7975c000000000000000000000000000000000000000000000000000000000003dbd5000000000000000000000000c26e966dca75d8aab00e7f15e6bb5fb663f7975c")
	require.NoError(t, err)
	setIsAuthorizedData, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	updatePositionData, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	takeData, err := encoding.Hex.Decode("0x000000000000000000000000d930e055ed112c86d78d3cf7f22b8a12000115092e1908ccce8160863cf669f87e0033c5cbf6d0eb9d1bb9ac8b63a8336ce1f23c000000000000000000000000000000000000000000000000000000000000000174656e6f72e0949d4be33e0267a8609a0a5bcc80a3c1d0282f556c42ca34d60e000000000000000000000000ba51eccba5552837e0745c168044db821d19a93100000000000000000000000000000000000000000000000000000000000001e000000000000000000000000000000000000000000000000000000000000188090000000000000000000000000000000000000000000000000000000000018809000000000000000000000000000000000000000000000000000000000001880900000000000000000000000000000000000000000000000000000000caac853a000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000d930e055ed112c86d78d3cf7f22b8a1200011509000000000000000000000000ba51eccba5552837e0745c168044db821d19a9310000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	liquidateData, err := encoding.Hex.Decode("0x000000000000000000000000a12770bc74943f9b04ca525fd8b8edcfaaab6aa700000000000000000000000000000000000000000000000000000000000000b6000000000000000000000000000000000000000000000000000000000001881f0000000000000000000000000000000000000000000000000000000000000001000000000000000000000000073a3ee4882bc28dcd53653665b75b1338d90c0f000000000000000000000000073a3ee4882bc28dcd53653665b75b1338d90c0f000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	marketCreated := core.Log{Address: midnight, Topics: []types.Hash{*types.MustNewHashFromHex("0xdbf3e95a2290945645820c722294f678e0b3522a7dcf3cf2e2870268bf6c9472"), *types.MustNewHashFromHex("0x4fce236e824a4af04bd6af195b175b2fb49c30638a6a716644586b14c9609581")}, Data: marketCreatedData}
	repay := core.Log{Address: midnight, Topics: []types.Hash{*types.MustNewHashFromHex("0x8b2d9c5b5a1393c4a278da77a782a77bfd7ef753c26429830b006487d3167088"), *types.MustNewHashFromHex("0x000000000000000000000000091183d729be9f808c212b475e387a12e67850a7"), *types.MustNewHashFromHex("0x6cb9f4a081803895ee5f8cb611c9a7ad7ccadd88d8a8343f478d9e5646efecac"), *types.MustNewHashFromHex("0x0000000000000000000000001759698ae766b9525ff5c22a458a53e54a3d6d7e")}, Data: repayData}
	withdraw := core.Log{Address: midnight, Topics: []types.Hash{*types.MustNewHashFromHex("0x7a5e8e1731f88cf0c25f88fc7d5618e481e87be4d83f614e601850c2ff082fd7"), *types.MustNewHashFromHex("0x9593c3a6dba45b6106af8dc8b45ba8c505d90d3d68a3d33f7c278dd921b637da"), *types.MustNewHashFromHex("0x0000000000000000000000007196fe66377c74bf805f2373b7aea2d0d6d3fd4b"), *types.MustNewHashFromHex("0x0000000000000000000000007196fe66377c74bf805f2373b7aea2d0d6d3fd4b")}, Data: withdrawData}
	supplyCollateral := core.Log{Address: midnight, Topics: []types.Hash{*types.MustNewHashFromHex("0x968f3d07613cff19e0b1a7b034a330cfc3c90e73c1112e14495b79f436a4a074"), *types.MustNewHashFromHex("0x9593c3a6dba45b6106af8dc8b45ba8c505d90d3d68a3d33f7c278dd921b637da"), *types.MustNewHashFromHex("0x000000000000000000000000cbb7c0000ab88b473b1f5afd9ef808440eed33bf"), *types.MustNewHashFromHex("0x000000000000000000000000b0d09e6af10613b5c132fb262c6f24c780e57dda")}, Data: supplyCollateralData}
	withdrawCollateral := core.Log{Address: midnight, Topics: []types.Hash{*types.MustNewHashFromHex("0x626c0b2bb9d8e812f145a6a7bdb09fe8fb92c53781755f343d5fd65c7e27949a"), *types.MustNewHashFromHex("0x6cb9f4a081803895ee5f8cb611c9a7ad7ccadd88d8a8343f478d9e5646efecac"), *types.MustNewHashFromHex("0x000000000000000000000000cbb7c0000ab88b473b1f5afd9ef808440eed33bf"), *types.MustNewHashFromHex("0x000000000000000000000000c26e966dca75d8aab00e7f15e6bb5fb663f7975c")}, Data: withdrawCollateralData}
	setIsAuthorized := core.Log{Address: midnight, Topics: []types.Hash{*types.MustNewHashFromHex("0x50b9eb33249282f66c7ee7f45c0e4f22a839f9b8026310efa855ee7abab13827"), *types.MustNewHashFromHex("0x000000000000000000000000b0d09e6af10613b5c132fb262c6f24c780e57dda"), *types.MustNewHashFromHex("0x000000000000000000000000091183d729be9f808c212b475e387a12e67850a7"), *types.MustNewHashFromHex("0x000000000000000000000000b0d09e6af10613b5c132fb262c6f24c780e57dda")}, Data: setIsAuthorizedData}
	updatePosition := core.Log{Address: midnight, Topics: []types.Hash{*types.MustNewHashFromHex("0x8fd212bc8fa18d807a9b47aa2de07104bf036cfcef8ea259157085a1b618a77c"), *types.MustNewHashFromHex("0x9593c3a6dba45b6106af8dc8b45ba8c505d90d3d68a3d33f7c278dd921b637da"), *types.MustNewHashFromHex("0x0000000000000000000000002eb5263dc25a9d8d8e8c6379a9c87f8f309b8f59")}, Data: updatePositionData}
	take := core.Log{Address: midnight, Topics: []types.Hash{*types.MustNewHashFromHex("0xbd88656d0ee14d32d4f74f814f6ccb5c750a4c542d6fdf83ee00ddca4edebff0"), *types.MustNewHashFromHex("0x9489f29b589b92d28733ab15135ce6d9c4b5e64413db4326956447a3de1fc098"), *types.MustNewHashFromHex("0x000000000000000000000000ba51eccba5552837e0745c168044db821d19a931"), *types.MustNewHashFromHex("0x000000000000000000000000d930e055ed112c86d78d3cf7f22b8a1200011509")}, Data: takeData}
	liquidate := core.Log{Address: midnight, Topics: []types.Hash{*types.MustNewHashFromHex("0xb137b989b9fd54b984273db8f16364f52f383aaca56076a320c1896e9fc2dad9"), *types.MustNewHashFromHex("0x0b79ea453c7a0ab78e8629460e991ca7e2c04cb4a6ea374064d76a19954ed6ef"), *types.MustNewHashFromHex("0x000000000000000000000000cbb7c0000ab88b473b1f5afd9ef808440eed33bf"), *types.MustNewHashFromHex("0x0000000000000000000000006c5707f50d7a4a4c4053ab845c322918d253e301")}, Data: liquidateData}
	logs := []core.Log{marketCreated, repay, withdraw, supplyCollateral, withdrawCollateral, setIsAuthorized, updatePosition, take, liquidate, {}}

	created, err := ExtractMidnightMarketsCreated(logs)
	require.NoError(t, err)
	require.Len(t, created, 1)
	require.True(t, created[0].Contract.Equal(midnight))
	require.Equal(t, "0x4fce236e824a4af04bd6af195b175b2fb49c30638a6a716644586b14c9609581", created[0].ID.String())
	require.Equal(t, "8453 1796310000 0", fmt.Sprint(created[0].Market.ChainID, " ", created[0].Market.Maturity, " ", created[0].Market.RcfThreshold))
	require.True(t, created[0].Market.LiquidatorGate.Equal(types.MustNewAddressFromHex("0xB469cb9B4B863A0a6bB46E0c7cfbd427eF29a71B")))
	require.True(t, (&created[0].Market.CollateralParams[0]).Oracle.Equal(types.MustNewAddressFromHex("0xDfE43FD09981741F7B91Eb51Cf759d71A1407b9C")))
	id, err := created[0].Market.ID()
	require.NoError(t, err)
	require.True(t, id.Equal(created[0].ID))

	repays, err := ExtractMidnightRepays(logs)
	require.NoError(t, err)
	require.Len(t, repays, 1)
	require.Equal(t, "0x6cb9f4a081803895ee5f8cb611c9a7ad7ccadd88d8a8343f478d9e5646efecac", repays[0].ID.String())
	require.True(t, repays[0].Caller.Equal(types.MustNewAddressFromHex("0x091183d729BE9f808c212b475E387A12E67850A7")))
	require.True(t, repays[0].OnBehalf.Equal(types.MustNewAddressFromHex("0x1759698ae766b9525ff5c22a458a53e54a3d6d7e")))
	require.True(t, repays[0].Payer.Equal(types.MustNewAddressFromHex("0x091183d729BE9f808c212b475E387A12E67850A7")))
	require.Equal(t, "432", repays[0].Units.String())

	withdrawals, err := ExtractMidnightWithdrawals(logs)
	require.NoError(t, err)
	require.Len(t, withdrawals, 1)
	require.Equal(t, "0x9593c3a6dba45b6106af8dc8b45ba8c505d90d3d68a3d33f7c278dd921b637da", withdrawals[0].ID.String())
	require.True(t, withdrawals[0].Caller.Equal(types.MustNewAddressFromHex("0x0c9285A787922f5495601Cd836eE2364f957a5b5")))
	require.True(t, withdrawals[0].OnBehalf.Equal(types.MustNewAddressFromHex("0x7196fe66377c74bf805f2373b7aea2d0d6d3fd4b")))
	require.True(t, withdrawals[0].Receiver.Equal(types.MustNewAddressFromHex("0x7196fe66377c74bf805f2373b7aea2d0d6d3fd4b")))
	require.Equal(t, "[439 0]", fmt.Sprint([]*big.Int{withdrawals[0].Units, withdrawals[0].PendingFeeDecrease}))

	supplies, err := ExtractMidnightCollateralSupplies(logs)
	require.NoError(t, err)
	require.Len(t, supplies, 1)
	require.True(t, supplies[0].Collateral.Equal(types.MustNewAddressFromHex("0xcbB7C0000aB88B473b1f5aFd9ef808440eed33Bf")))
	require.True(t, supplies[0].OnBehalf.Equal(types.MustNewAddressFromHex("0xb0d09e6af10613b5c132fb262c6f24c780e57dda")))
	require.True(t, supplies[0].Caller.Equal(types.MustNewAddressFromHex("0x091183d729BE9f808c212b475E387A12E67850A7")))
	require.Nil(t, supplies[0].Receiver)
	require.Equal(t, "53174", supplies[0].Assets.String())

	collateralWithdrawals, err := ExtractMidnightCollateralWithdrawals(logs)
	require.NoError(t, err)
	require.Len(t, collateralWithdrawals, 1)
	require.True(t, collateralWithdrawals[0].Receiver.Equal(types.MustNewAddressFromHex("0xc26e966dCA75D8AAB00e7F15e6Bb5FB663f7975c")))
	require.True(t, collateralWithdrawals[0].OnBehalf.Equal(types.MustNewAddressFromHex("0xc26e966dCA75D8AAB00e7F15e6Bb5FB663f7975c")))
	require.Equal(t, "252885", collateralWithdrawals[0].Assets.String())

	authorizations, err := ExtractMidnightAuthorizations(logs)
	require.NoError(t, err)
	require.Len(t, authorizations, 1)
	require.True(t, authorizations[0].Caller.Equal(types.MustNewAddressFromHex("0xb0d09e6af10613b5c132fb262c6f24c780e57dda")))
	require.True(t, authorizations[0].Authorized.Equal(types.MustNewAddressFromHex("0x091183d729BE9f808c212b475E387A12E67850A7")))
	require.True(t, authorizations[0].OnBehalf.Equal(types.MustNewAddressFromHex("0xb0d09e6af10613b5c132fb262c6f24c780e57dda")))
	require.True(t, authorizations[0].IsAuthorized)

	updates, err := ExtractMidnightPositionUpdates(logs)
	require.NoError(t, err)
	require.Len(t, updates, 1)
	require.True(t, updates[0].User.Equal(types.MustNewAddressFromHex("0x2eb5263dc25a9d8d8e8c6379a9c87f8f309b8f59")))
	require.Equal(t, "[0 0 0]", fmt.Sprint([]*big.Int{updates[0].CreditDecrease, updates[0].PendingFeeDecrease, updates[0].AccruedFee}))

	takes, err := ExtractMidnightTakes(logs)
	require.NoError(t, err)
	require.Len(t, takes, 1)
	tk := takes[0]
	require.Equal(t, "0x9489f29b589b92d28733ab15135ce6d9c4b5e64413db4326956447a3de1fc098", tk.ID.String())
	require.Equal(t, "0x2e1908ccce8160863cf669f87e0033c5cbf6d0eb9d1bb9ac8b63a8336ce1f23c", tk.OfferHash.String())
	require.Equal(t, "0x74656e6f72e0949d4be33e0267a8609a0a5bcc80a3c1d0282f556c42ca34d60e", tk.Group.String())
	require.True(t, tk.OfferIsBuy)
	require.True(t, tk.Maker.Equal(types.MustNewAddressFromHex("0xba51eCCbA5552837e0745C168044db821D19A931")))
	require.True(t, tk.Taker.Equal(types.MustNewAddressFromHex("0xd930e055Ed112C86d78D3Cf7F22B8A1200011509")))
	require.True(t, tk.Ratifier.Equal(types.MustNewAddressFromHex("0xba51eCCbA5552837e0745C168044db821D19A931")))
	require.Empty(t, tk.RatifierData)
	require.Equal(t, "[100361 100361 100361 3400303930 0 0 0]", fmt.Sprint([]*big.Int{tk.Units, tk.BuyerAssets, tk.SellerAssets, tk.Consumed, tk.BuyerPendingFeeIncrease, tk.SellerPendingFeeDecrease, tk.TotalUnitsDelta}))
	require.True(t, tk.Payer.Equal(types.MustNewAddressFromHex("0xba51eCCbA5552837e0745C168044db821D19A931")))

	liquidations, err := ExtractMidnightLiquidations(logs)
	require.NoError(t, err)
	require.Len(t, liquidations, 1)
	l := liquidations[0]
	require.True(t, l.Borrower.Equal(types.MustNewAddressFromHex("0x6c5707f50d7a4a4c4053ab845c322918d253e301")))
	require.True(t, l.Collateral.Equal(types.MustNewAddressFromHex("0xcbB7C0000aB88B473b1f5aFd9ef808440eed33Bf")))
	require.True(t, l.PostMaturityMode)
	require.True(t, l.Receiver.Equal(types.MustNewAddressFromHex("0x073a3eE4882Bc28Dcd53653665B75B1338D90c0F")))
	require.Equal(t, "[182 100383 0 0 0]", fmt.Sprint([]*big.Int{l.SeizedAssets, l.RepaidUnits, l.BadDebt, l.LatestLossFactor, l.LatestContinuousFeeCredit}))

	repay.Data = repayData[:32]
	_, err = ExtractMidnightRepays([]core.Log{repay})
	require.ErrorContains(t, err, "morpho: extractMidnightRepays: logs[0]: ")
	withdraw.Topics = withdraw.Topics[:3]
	none, err := ExtractMidnightWithdrawals([]core.Log{withdraw})
	require.NoError(t, err)
	require.Empty(t, none)
	marketCreated.Data = marketCreatedData[:64]
	_, err = ExtractMidnightMarketsCreated([]core.Log{marketCreated})
	require.ErrorContains(t, err, "morpho: extractMidnightMarketsCreated: logs[0]: ")
}
