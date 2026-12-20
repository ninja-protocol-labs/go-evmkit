package v3

import (
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractSupplies(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	onBehalfOf := types.MustNewAddressFromHex("0x0A985E1558491B44D2de10c4D212A501FfD6840E")
	topic0, ok := supplyEvent.Topic0()
	require.True(t, ok)
	data, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), user, big.NewInt(1_000))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: pool, Topics: []types.Hash{*types.NewHashFromBytes([]byte(strings.Repeat("\x11", 32)))}, Data: data},
		{
			Address: pool,
			Topics: []types.Hash{
				*types.NewHashFromBytes(topic0[:]),
				*types.NewHashFromBytes(weth.Bytes()),
				*types.NewHashFromBytes(onBehalfOf.Bytes()),
				*types.NewHashFromBytes(new(big.Int).SetUint64(7).FillBytes(make([]byte, 32))),
			},
			Data: data,
		},
		{Address: pool, Topics: []types.Hash{*types.NewHashFromBytes(topic0[:]), *types.NewHashFromBytes(weth.Bytes())}, Data: data},
		{Address: pool},
	}

	got, err := ExtractSupplies(logs)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.True(t, got[0].Contract.Equal(pool))
	require.True(t, got[0].Reserve.Equal(weth))
	require.True(t, got[0].User.Equal(user))
	require.True(t, got[0].OnBehalfOf.Equal(onBehalfOf))
	require.Equal(t, "1000", got[0].Amount.String())
	require.Equal(t, uint16(7), got[0].ReferralCode)

	logs[1].Data = data[:32]
	_, err = ExtractSupplies(logs)
	require.ErrorContains(t, err, "aavev3: extractSupplies: logs[1]: ")
}

func TestExtractWithdraws(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	to := types.MustNewAddressFromHex("0x0A985E1558491B44D2de10c4D212A501FfD6840E")
	topic0, ok := withdrawEvent.Topic0()
	require.True(t, ok)
	data, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(2_000))
	require.NoError(t, err)

	logs := []core.Log{
		{
			Address: pool,
			Topics: []types.Hash{
				*types.NewHashFromBytes(topic0[:]),
				*types.NewHashFromBytes(weth.Bytes()),
				*types.NewHashFromBytes(user.Bytes()),
				*types.NewHashFromBytes(to.Bytes()),
			},
			Data: data,
		},
		{Address: pool, Topics: []types.Hash{{}}},
	}

	got, err := ExtractWithdraws(logs)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.True(t, got[0].Contract.Equal(pool))
	require.True(t, got[0].Reserve.Equal(weth))
	require.True(t, got[0].User.Equal(user))
	require.True(t, got[0].To.Equal(to))
	require.Equal(t, "2000", got[0].Amount.String())

	logs[0].Data = nil
	_, err = ExtractWithdraws(logs)
	require.ErrorContains(t, err, "aavev3: extractWithdraws: logs[0]: ")
}

func TestExtractBorrows(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	onBehalfOf := types.MustNewAddressFromHex("0x0A985E1558491B44D2de10c4D212A501FfD6840E")
	topic0, ok := borrowEvent.Topic0()
	require.True(t, ok)
	data, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256, abi.Uint8, abi.Uint256), user, big.NewInt(3_000), uint8(2), big.NewInt(28_265_424))
	require.NoError(t, err)

	logs := []core.Log{
		{
			Address: pool,
			Topics: []types.Hash{
				*types.NewHashFromBytes(topic0[:]),
				*types.NewHashFromBytes(weth.Bytes()),
				*types.NewHashFromBytes(onBehalfOf.Bytes()),
				*types.NewHashFromBytes(make([]byte, 32)),
			},
			Data: data,
		},
	}

	got, err := ExtractBorrows(logs)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.True(t, got[0].Contract.Equal(pool))
	require.True(t, got[0].Reserve.Equal(weth))
	require.True(t, got[0].User.Equal(user))
	require.True(t, got[0].OnBehalfOf.Equal(onBehalfOf))
	require.Equal(t, "3000", got[0].Amount.String())
	require.Equal(t, InterestRateModeVariable, got[0].InterestRateMode)
	require.Equal(t, "28265424", got[0].BorrowRate.String())
	require.Equal(t, uint16(0), got[0].ReferralCode)

	logs[0].Data = data[:96]
	_, err = ExtractBorrows(logs)
	require.ErrorContains(t, err, "aavev3: extractBorrows: logs[0]: ")
}

func TestExtractRepays(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	repayer := types.MustNewAddressFromHex("0x0A985E1558491B44D2de10c4D212A501FfD6840E")
	topic0, ok := repayEvent.Topic0()
	require.True(t, ok)
	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Bool), big.NewInt(4_000), true)
	require.NoError(t, err)

	logs := []core.Log{
		{
			Address: pool,
			Topics: []types.Hash{
				*types.NewHashFromBytes(topic0[:]),
				*types.NewHashFromBytes(weth.Bytes()),
				*types.NewHashFromBytes(user.Bytes()),
				*types.NewHashFromBytes(repayer.Bytes()),
			},
			Data: data,
		},
	}

	got, err := ExtractRepays(logs)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.True(t, got[0].Contract.Equal(pool))
	require.True(t, got[0].Reserve.Equal(weth))
	require.True(t, got[0].User.Equal(user))
	require.True(t, got[0].Repayer.Equal(repayer))
	require.Equal(t, "4000", got[0].Amount.String())
	require.True(t, got[0].UseATokens)

	logs[0].Data = data[:32]
	_, err = ExtractRepays(logs)
	require.ErrorContains(t, err, "aavev3: extractRepays: logs[0]: ")
}

func TestExtractLiquidationCalls(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	usdc := types.MustNewAddressFromHex("0xba50Cd2A20f6DA35D788639E581bca8d0B5d4D5f")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	liquidator := types.MustNewAddressFromHex("0x0A985E1558491B44D2de10c4D212A501FfD6840E")
	topic0, ok := liquidationCallEvent.Topic0()
	require.True(t, ok)
	repayTopic, ok := repayEvent.Topic0()
	require.True(t, ok)
	data, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000005f5e10000000000000000000000000000000000000000000000000000038d7ea4c680000000000000000000000000000a985e1558491b44d2de10c4d212a501ffd6840e0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)

	logs := []core.Log{
		{
			Address: pool,
			Topics: []types.Hash{
				*types.NewHashFromBytes(topic0[:]),
				*types.NewHashFromBytes(weth.Bytes()),
				*types.NewHashFromBytes(usdc.Bytes()),
				*types.NewHashFromBytes(user.Bytes()),
			},
			Data: data,
		},
		{Address: pool, Topics: []types.Hash{*types.NewHashFromBytes(repayTopic[:]), *types.NewHashFromBytes(usdc.Bytes()), *types.NewHashFromBytes(user.Bytes()), *types.NewHashFromBytes(liquidator.Bytes())}},
		{Address: pool, Topics: []types.Hash{*types.NewHashFromBytes(topic0[:]), *types.NewHashFromBytes(weth.Bytes()), *types.NewHashFromBytes(usdc.Bytes())}, Data: data},
		{Address: pool},
	}

	got, err := ExtractLiquidationCalls(logs)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.True(t, got[0].Contract.Equal(pool))
	require.True(t, got[0].CollateralAsset.Equal(weth))
	require.True(t, got[0].DebtAsset.Equal(usdc))
	require.True(t, got[0].User.Equal(user))
	require.Equal(t, "100000000", got[0].DebtToCover.String())
	require.Equal(t, "1000000000000000", got[0].LiquidatedCollateralAmount.String())
	require.True(t, got[0].Liquidator.Equal(liquidator))
	require.True(t, got[0].ReceiveAToken)

	falseFlag := append([]byte(nil), data...)
	falseFlag[127] = 0
	logs[0].Data = falseFlag
	got, err = ExtractLiquidationCalls(logs[:1])
	require.NoError(t, err)
	require.False(t, got[0].ReceiveAToken)

	for _, tc := range []struct {
		name string
		data []byte
	}{
		{"short", data[:96]},
		{"dirty bool", append(append([]byte(nil), data[:127]...), 0x02)},
		{"dirty liquidator", append(append(append([]byte(nil), data[:64]...), 0x01), data[65:]...)},
	} {
		logs[0].Data = tc.data
		_, err = ExtractLiquidationCalls(logs[:1])
		require.ErrorContains(t, err, "aavev3: extractLiquidationCalls: logs[0]: ", tc.name)
	}

	logs[0].Data = data
	logs[0].Topics[1] = *types.NewHashFromBytes(append([]byte{0x01}, make([]byte, 31)...))
	_, err = ExtractLiquidationCalls(logs[:1])
	require.ErrorContains(t, err, "aavev3: extractLiquidationCalls: logs[0]: ")
}

func TestExtractReserveUsedAsCollateral(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	enabledTopic, ok := reserveUsedAsCollateralEnabledEvent.Topic0()
	require.True(t, ok)
	disabledTopic, ok := reserveUsedAsCollateralDisabledEvent.Topic0()
	require.True(t, ok)

	logs := []core.Log{
		{Address: pool, Topics: []types.Hash{*types.NewHashFromBytes(enabledTopic[:]), *types.NewHashFromBytes(weth.Bytes()), *types.NewHashFromBytes(user.Bytes())}},
		{Address: pool, Topics: []types.Hash{*types.NewHashFromBytes(disabledTopic[:]), *types.NewHashFromBytes(weth.Bytes()), *types.NewHashFromBytes(user.Bytes())}},
		{Address: pool, Topics: []types.Hash{*types.NewHashFromBytes(enabledTopic[:]), *types.NewHashFromBytes(weth.Bytes())}},
	}

	enabled, err := ExtractReserveUsedAsCollateralEnabled(logs)
	require.NoError(t, err)
	require.Len(t, enabled, 1)
	require.True(t, enabled[0].Contract.Equal(pool))
	require.True(t, enabled[0].Reserve.Equal(weth))
	require.True(t, enabled[0].User.Equal(user))

	disabled, err := ExtractReserveUsedAsCollateralDisabled(logs)
	require.NoError(t, err)
	require.Len(t, disabled, 1)
	require.True(t, disabled[0].Contract.Equal(pool))
	require.True(t, disabled[0].Reserve.Equal(weth))
	require.True(t, disabled[0].User.Equal(user))
}

func TestExtractUserEModeSets(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	topic, ok := userEModeSetEvent.Topic0()
	require.True(t, ok)
	one, err := abi.Pack(abi.NewTypes(abi.Uint8), uint8(1))
	require.NoError(t, err)
	zero, err := abi.Pack(abi.NewTypes(abi.Uint8), uint8(0))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: pool, Topics: []types.Hash{*types.NewHashFromBytes(topic[:]), *types.NewHashFromBytes(user.Bytes())}, Data: one},
		{Address: pool, Topics: []types.Hash{*types.NewHashFromBytes(topic[:])}, Data: one},
		{Address: pool, Topics: []types.Hash{}},
		{Address: pool, Topics: []types.Hash{{}}},
		{Address: user, Topics: []types.Hash{*types.NewHashFromBytes(topic[:]), *types.NewHashFromBytes(pool.Bytes())}, Data: zero},
	}

	got, err := ExtractUserEModeSets(logs)
	require.NoError(t, err)
	require.Len(t, got, 2)
	require.Equal(t, "{0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27 0x833e1D0b8Bc979D49d57b65dCF18364694B16D52 1}", fmt.Sprint(got[0]))
	require.Equal(t, "{0x833e1D0b8Bc979D49d57b65dCF18364694B16D52 0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27 0}", fmt.Sprint(got[1]))

	overflow := append([]byte(nil), one...)
	overflow[30] = 1
	_, err = ExtractUserEModeSets([]core.Log{{Address: pool, Topics: []types.Hash{*types.NewHashFromBytes(topic[:]), *types.NewHashFromBytes(user.Bytes())}, Data: overflow}})
	require.ErrorContains(t, err, "aavev3: extractUserEModeSets: logs[0]: ")

	_, err = ExtractUserEModeSets([]core.Log{logs[2], {Address: pool, Topics: []types.Hash{*types.NewHashFromBytes(topic[:]), *types.NewHashFromBytes(user.Bytes())}, Data: one[:31]}})
	require.ErrorContains(t, err, "aavev3: extractUserEModeSets: logs[1]: ")
}

func TestExtractPositionManagerEvents(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	manager := types.MustNewAddressFromHex("0x0A985E1558491B44D2de10c4D212A501FfD6840E")
	approvedTopic, ok := positionManagerApprovedEvent.Topic0()
	require.True(t, ok)
	revokedTopic, ok := positionManagerRevokedEvent.Topic0()
	require.True(t, ok)

	logs := []core.Log{
		{Address: pool, Topics: []types.Hash{*types.NewHashFromBytes(approvedTopic[:]), *types.NewHashFromBytes(user.Bytes()), *types.NewHashFromBytes(manager.Bytes())}},
		{Address: pool, Topics: []types.Hash{*types.NewHashFromBytes(revokedTopic[:]), *types.NewHashFromBytes(user.Bytes()), *types.NewHashFromBytes(manager.Bytes())}},
		{Address: pool, Topics: []types.Hash{*types.NewHashFromBytes(approvedTopic[:]), *types.NewHashFromBytes(user.Bytes())}},
		{Address: pool, Topics: []types.Hash{*types.NewHashFromBytes(revokedTopic[:]), *types.NewHashFromBytes(manager.Bytes()), *types.NewHashFromBytes(user.Bytes())}},
	}

	approved, err := ExtractPositionManagerApprovals(logs)
	require.NoError(t, err)
	require.Len(t, approved, 1)
	require.Equal(t, "{0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27 0x833e1D0b8Bc979D49d57b65dCF18364694B16D52 0x0A985E1558491B44D2de10c4D212A501FfD6840E}", fmt.Sprint(approved[0]))

	revoked, err := ExtractPositionManagerRevocations(logs)
	require.NoError(t, err)
	require.Len(t, revoked, 2)
	require.Equal(t, "{0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27 0x833e1D0b8Bc979D49d57b65dCF18364694B16D52 0x0A985E1558491B44D2de10c4D212A501FfD6840E}", fmt.Sprint(revoked[0]))
	require.Equal(t, "{0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27 0x0A985E1558491B44D2de10c4D212A501FfD6840E 0x833e1D0b8Bc979D49d57b65dCF18364694B16D52}", fmt.Sprint(revoked[1]))

	dirty := types.NewHashFromBytes(append([]byte{0xff}, make([]byte, 31)...))
	_, err = ExtractPositionManagerApprovals([]core.Log{{Address: pool, Topics: []types.Hash{*types.NewHashFromBytes(approvedTopic[:]), *dirty, *types.NewHashFromBytes(manager.Bytes())}}})
	require.ErrorContains(t, err, "aavev3: extractPositionManagerApprovals: logs[0]: ")
	_, err = ExtractPositionManagerRevocations([]core.Log{{Address: pool, Topics: []types.Hash{*types.NewHashFromBytes(revokedTopic[:]), *types.NewHashFromBytes(user.Bytes()), *dirty}}})
	require.ErrorContains(t, err, "aavev3: extractPositionManagerRevocations: logs[0]: ")
}

func TestExtractPoolEventsEmpty(t *testing.T) {
	supplies, err := ExtractSupplies(nil)
	require.NoError(t, err)
	require.Empty(t, supplies)
	withdraws, err := ExtractWithdraws(nil)
	require.NoError(t, err)
	require.Empty(t, withdraws)
	borrows, err := ExtractBorrows(nil)
	require.NoError(t, err)
	require.Empty(t, borrows)
	repays, err := ExtractRepays(nil)
	require.NoError(t, err)
	require.Empty(t, repays)
	enabled, err := ExtractReserveUsedAsCollateralEnabled(nil)
	require.NoError(t, err)
	require.Empty(t, enabled)
	disabled, err := ExtractReserveUsedAsCollateralDisabled(nil)
	require.NoError(t, err)
	require.Empty(t, disabled)
	liquidations, err := ExtractLiquidationCalls(nil)
	require.NoError(t, err)
	require.Empty(t, liquidations)
	modes, err := ExtractUserEModeSets(nil)
	require.NoError(t, err)
	require.Empty(t, modes)
	approvals, err := ExtractPositionManagerApprovals(nil)
	require.NoError(t, err)
	require.Empty(t, approvals)
	revocations, err := ExtractPositionManagerRevocations(nil)
	require.NoError(t, err)
	require.Empty(t, revocations)
}
