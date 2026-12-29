package morpho

import (
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractBlueEvents(t *testing.T) {
	blue := types.MustNewAddressFromHex("0xBBBBBbbBBb9cC5e90e3b3Af64bdAF62C37EEFFCb")
	caller := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	onBehalf := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	receiver := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	id := types.MustNewHashFromHex("0x8793cf302b8ffd655ab97bd1c695dbd967807e8367a65cb2f4edaf1380ba1bda")
	callerWord, err := abi.Pack(abi.NewTypes(abi.Address), caller)
	require.NoError(t, err)
	onBehalfWord, err := abi.Pack(abi.NewTypes(abi.Address), onBehalf)
	require.NoError(t, err)
	receiverWord, err := abi.Pack(abi.NewTypes(abi.Address), receiver)
	require.NoError(t, err)
	callerTopic := types.NewHashFromBytes(callerWord)
	onBehalfTopic := types.NewHashFromBytes(onBehalfWord)
	receiverTopic := types.NewHashFromBytes(receiverWord)

	topics := map[string]types.Hash{}
	for name, e := range map[string]*abi.Event{
		"supply":             blueSupplyEvent,
		"withdraw":           blueWithdrawEvent,
		"borrow":             blueBorrowEvent,
		"repay":              blueRepayEvent,
		"supplyCollateral":   blueSupplyCollateralEvent,
		"withdrawCollateral": blueWithdrawCollateralEvent,
		"liquidate":          blueLiquidateEvent,
		"setAuthorization":   blueSetAuthorizationEvent,
		"accrueInterest":     blueAccrueInterestEvent,
	} {
		t0, ok := e.Topic0()
		require.True(t, ok)
		topics[name] = *types.NewHashFromBytes(t0[:])
	}
	two, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(100), big.NewInt(200))
	require.NoError(t, err)
	callerAndTwo, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256), caller, big.NewInt(100), big.NewInt(200))
	require.NoError(t, err)
	hundred, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(100))
	require.NoError(t, err)
	callerAndHundred, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), caller, big.NewInt(100))
	require.NoError(t, err)
	five, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5))
	require.NoError(t, err)
	yes, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	three, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(7), big.NewInt(8), big.NewInt(9))
	require.NoError(t, err)

	supply := core.Log{Address: blue, Topics: []types.Hash{topics["supply"], *id, *callerTopic, *onBehalfTopic}, Data: two}
	withdraw := core.Log{Address: blue, Topics: []types.Hash{topics["withdraw"], *id, *onBehalfTopic, *receiverTopic}, Data: callerAndTwo}
	borrow := core.Log{Address: blue, Topics: []types.Hash{topics["borrow"], *id, *onBehalfTopic, *receiverTopic}, Data: callerAndTwo}
	repay := core.Log{Address: blue, Topics: []types.Hash{topics["repay"], *id, *callerTopic, *onBehalfTopic}, Data: two}
	supplyCollateral := core.Log{Address: blue, Topics: []types.Hash{topics["supplyCollateral"], *id, *callerTopic, *onBehalfTopic}, Data: hundred}
	withdrawCollateral := core.Log{Address: blue, Topics: []types.Hash{topics["withdrawCollateral"], *id, *onBehalfTopic, *receiverTopic}, Data: callerAndHundred}
	logs := []core.Log{supply, withdraw, borrow, repay, supplyCollateral, withdrawCollateral, {}}

	for _, tc := range []struct {
		name    string
		extract func([]core.Log) ([]BlueMarketEvent, error)
		want    string
	}{
		{"supply", ExtractBlueSupplies, fmt.Sprint(caller, onBehalf, nil, 100, 200)},
		{"withdraw", ExtractBlueWithdrawals, fmt.Sprint(caller, onBehalf, receiver, 100, 200)},
		{"borrow", ExtractBlueBorrows, fmt.Sprint(caller, onBehalf, receiver, 100, 200)},
		{"repay", ExtractBlueRepays, fmt.Sprint(caller, onBehalf, nil, 100, 200)},
		{"supplyCollateral", ExtractBlueSupplyCollaterals, fmt.Sprint(caller, onBehalf, nil, 100, nil)},
		{"withdrawCollateral", ExtractBlueWithdrawCollaterals, fmt.Sprint(caller, onBehalf, receiver, 100, nil)},
	} {
		events, err := tc.extract(logs)
		require.NoError(t, err, tc.name)
		require.Len(t, events, 1, tc.name)
		e := events[0]
		require.True(t, e.Contract.Equal(blue), tc.name)
		require.True(t, e.ID.Equal(id), tc.name)
		var r, s any
		if e.Receiver != nil {
			r = e.Receiver
		}
		if e.Shares != nil {
			s = e.Shares
		}
		require.Equal(t, tc.want, fmt.Sprint(e.Caller, e.OnBehalf, r, e.Assets, s), tc.name)
	}

	liquidate := core.Log{Address: blue, Topics: []types.Hash{topics["liquidate"], *id, *callerTopic, *onBehalfTopic}, Data: five}
	liquidations, err := ExtractBlueLiquidations([]core.Log{supply, liquidate})
	require.NoError(t, err)
	require.Len(t, liquidations, 1)
	l := liquidations[0]
	require.True(t, l.Borrower.Equal(onBehalf))
	require.Equal(t, "[1 2 3 4 5]", fmt.Sprint([]*big.Int{l.RepaidAssets, l.RepaidShares, l.SeizedAssets, l.BadDebtAssets, l.BadDebtShares}))

	authorization := core.Log{Address: blue, Topics: []types.Hash{topics["setAuthorization"], *callerTopic, *callerTopic, *receiverTopic}, Data: yes}
	authorizations, err := ExtractBlueSetAuthorizations([]core.Log{authorization})
	require.NoError(t, err)
	require.Len(t, authorizations, 1)
	require.True(t, authorizations[0].Authorized.Equal(receiver))
	require.True(t, authorizations[0].IsAuthorized)

	accrue := core.Log{Address: blue, Topics: []types.Hash{topics["accrueInterest"], *id}, Data: three}
	accruals, err := ExtractBlueAccrueInterest([]core.Log{accrue})
	require.NoError(t, err)
	require.Len(t, accruals, 1)
	require.Equal(t, "[7 8 9]", fmt.Sprint([]*big.Int{accruals[0].PrevBorrowRate, accruals[0].Interest, accruals[0].FeeShares}))

	supplyTopic := topics["supply"]
	require.Equal(t, "0xedf8870433c83823eb071d3df1caa8d008f12f6440918c20d75a3602cda30fe0", encoding.Hex.EncodePrefixed(supplyTopic.Bytes()))
	supply.Data = two[:32]
	_, err = ExtractBlueSupplies([]core.Log{supply})
	require.ErrorContains(t, err, "morpho: extractBlueSupplies: logs[0]: ")
	withdraw.Topics = withdraw.Topics[:3]
	none, err := ExtractBlueWithdrawals([]core.Log{withdraw})
	require.NoError(t, err)
	require.Empty(t, none)
}
