package v3

import (
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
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
		{Address: pool, Topics: []*types.Hash{types.NewHashFromBytes([]byte(strings.Repeat("\x11", 32)))}, Data: data},
		{
			Address: pool,
			Topics: []*types.Hash{
				types.NewHashFromBytes(topic0[:]),
				types.NewHashFromBytes(weth.Bytes()),
				types.NewHashFromBytes(onBehalfOf.Bytes()),
				types.NewHashFromBytes(new(big.Int).SetUint64(7).FillBytes(make([]byte, 32))),
			},
			Data: data,
		},
		{Address: pool, Topics: []*types.Hash{types.NewHashFromBytes(topic0[:]), types.NewHashFromBytes(weth.Bytes())}, Data: data},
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
			Topics: []*types.Hash{
				types.NewHashFromBytes(topic0[:]),
				types.NewHashFromBytes(weth.Bytes()),
				types.NewHashFromBytes(user.Bytes()),
				types.NewHashFromBytes(to.Bytes()),
			},
			Data: data,
		},
		{Address: pool, Topics: []*types.Hash{nil}},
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
			Topics: []*types.Hash{
				types.NewHashFromBytes(topic0[:]),
				types.NewHashFromBytes(weth.Bytes()),
				types.NewHashFromBytes(onBehalfOf.Bytes()),
				types.NewHashFromBytes(make([]byte, 32)),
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
			Topics: []*types.Hash{
				types.NewHashFromBytes(topic0[:]),
				types.NewHashFromBytes(weth.Bytes()),
				types.NewHashFromBytes(user.Bytes()),
				types.NewHashFromBytes(repayer.Bytes()),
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

func TestExtractReserveUsedAsCollateral(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	enabledTopic, ok := reserveUsedAsCollateralEnabledEvent.Topic0()
	require.True(t, ok)
	disabledTopic, ok := reserveUsedAsCollateralDisabledEvent.Topic0()
	require.True(t, ok)

	logs := []core.Log{
		{Address: pool, Topics: []*types.Hash{types.NewHashFromBytes(enabledTopic[:]), types.NewHashFromBytes(weth.Bytes()), types.NewHashFromBytes(user.Bytes())}},
		{Address: pool, Topics: []*types.Hash{types.NewHashFromBytes(disabledTopic[:]), types.NewHashFromBytes(weth.Bytes()), types.NewHashFromBytes(user.Bytes())}},
		{Address: pool, Topics: []*types.Hash{types.NewHashFromBytes(enabledTopic[:]), types.NewHashFromBytes(weth.Bytes())}},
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
}
