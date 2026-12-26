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

func TestExtractSupplies(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	caller := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	topic0, ok := supplyEvent.Topic0()
	require.True(t, ok)
	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(999), big.NewInt(1_000))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: spoke, Topics: []types.Hash{*types.NewHashFromBytes([]byte(strings.Repeat("\x11", 32)))}, Data: data},
		{
			Address: spoke,
			Topics: []types.Hash{
				*types.NewHashFromBytes(topic0[:]),
				*types.NewHashFromBytes(new(big.Int).SetUint64(7).FillBytes(make([]byte, 32))),
				*types.NewHashFromBytes(caller.Bytes()),
				*types.NewHashFromBytes(user.Bytes()),
			},
			Data: data,
		},
		{Address: spoke, Topics: []types.Hash{*types.NewHashFromBytes(topic0[:]), *types.NewHashFromBytes(user.Bytes())}, Data: data},
		{Address: spoke},
	}

	got, err := ExtractSupplies(logs)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.True(t, got[0].Contract.Equal(spoke))
	require.Equal(t, "7", got[0].ReserveID.String())
	require.True(t, got[0].Caller.Equal(caller))
	require.True(t, got[0].User.Equal(user))
	require.Equal(t, "999", got[0].SuppliedShares.String())
	require.Equal(t, "1000", got[0].SuppliedAmount.String())

	logs[1].Data = data[:31]
	_, err = ExtractSupplies(logs)
	require.ErrorContains(t, err, "aavev4: extractSupplies: logs[1]: ")
}

func TestExtractWithdraws(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	caller := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	topic0, ok := withdrawEvent.Topic0()
	require.True(t, ok)
	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(999), big.NewInt(1_000))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: spoke, Topics: []types.Hash{*types.NewHashFromBytes([]byte(strings.Repeat("\x11", 32)))}, Data: data},
		{
			Address: spoke,
			Topics: []types.Hash{
				*types.NewHashFromBytes(topic0[:]),
				*types.NewHashFromBytes(new(big.Int).SetUint64(7).FillBytes(make([]byte, 32))),
				*types.NewHashFromBytes(caller.Bytes()),
				*types.NewHashFromBytes(user.Bytes()),
			},
			Data: data,
		},
		{Address: spoke, Topics: []types.Hash{*types.NewHashFromBytes(topic0[:]), *types.NewHashFromBytes(user.Bytes())}, Data: data},
		{Address: spoke},
	}

	got, err := ExtractWithdraws(logs)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.True(t, got[0].Contract.Equal(spoke))
	require.Equal(t, "7", got[0].ReserveID.String())
	require.True(t, got[0].Caller.Equal(caller))
	require.True(t, got[0].User.Equal(user))
	require.Equal(t, "999", got[0].WithdrawnShares.String())
	require.Equal(t, "1000", got[0].WithdrawnAmount.String())

	logs[1].Data = data[:31]
	_, err = ExtractWithdraws(logs)
	require.ErrorContains(t, err, "aavev4: extractWithdraws: logs[1]: ")
}

func TestExtractBorrows(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	caller := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	topic0, ok := borrowEvent.Topic0()
	require.True(t, ok)
	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(999), big.NewInt(1_000))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: spoke, Topics: []types.Hash{*types.NewHashFromBytes([]byte(strings.Repeat("\x11", 32)))}, Data: data},
		{
			Address: spoke,
			Topics: []types.Hash{
				*types.NewHashFromBytes(topic0[:]),
				*types.NewHashFromBytes(new(big.Int).SetUint64(7).FillBytes(make([]byte, 32))),
				*types.NewHashFromBytes(caller.Bytes()),
				*types.NewHashFromBytes(user.Bytes()),
			},
			Data: data,
		},
		{Address: spoke, Topics: []types.Hash{*types.NewHashFromBytes(topic0[:]), *types.NewHashFromBytes(user.Bytes())}, Data: data},
		{Address: spoke},
	}

	got, err := ExtractBorrows(logs)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.True(t, got[0].Contract.Equal(spoke))
	require.Equal(t, "7", got[0].ReserveID.String())
	require.True(t, got[0].Caller.Equal(caller))
	require.True(t, got[0].User.Equal(user))
	require.Equal(t, "999", got[0].DrawnShares.String())
	require.Equal(t, "1000", got[0].DrawnAmount.String())

	logs[1].Data = data[:31]
	_, err = ExtractBorrows(logs)
	require.ErrorContains(t, err, "aavev4: extractBorrows: logs[1]: ")
}

func TestExtractRepays(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	caller := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	topic0, ok := repayEvent.Topic0()
	require.True(t, ok)
	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, premiumDeltaTuple), big.NewInt(999), big.NewInt(1_000), []any{big.NewInt(-5), big.NewInt(-6), big.NewInt(7)})
	require.NoError(t, err)

	logs := []core.Log{
		{Address: spoke, Topics: []types.Hash{*types.NewHashFromBytes([]byte(strings.Repeat("\x11", 32)))}, Data: data},
		{
			Address: spoke,
			Topics: []types.Hash{
				*types.NewHashFromBytes(topic0[:]),
				*types.NewHashFromBytes(new(big.Int).SetUint64(7).FillBytes(make([]byte, 32))),
				*types.NewHashFromBytes(caller.Bytes()),
				*types.NewHashFromBytes(user.Bytes()),
			},
			Data: data,
		},
		{Address: spoke, Topics: []types.Hash{*types.NewHashFromBytes(topic0[:]), *types.NewHashFromBytes(user.Bytes())}, Data: data},
		{Address: spoke},
	}

	got, err := ExtractRepays(logs)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.True(t, got[0].Contract.Equal(spoke))
	require.Equal(t, "7", got[0].ReserveID.String())
	require.True(t, got[0].Caller.Equal(caller))
	require.True(t, got[0].User.Equal(user))
	require.Equal(t, "999", got[0].DrawnShares.String())
	require.Equal(t, "1000", got[0].TotalAmountRepaid.String())
	require.Equal(t, NewPremiumDelta(big.NewInt(-5), big.NewInt(-6), big.NewInt(7)), got[0].PremiumDelta)

	logs[1].Data = data[:31]
	_, err = ExtractRepays(logs)
	require.ErrorContains(t, err, "aavev4: extractRepays: logs[1]: ")
}

func TestExtractSetUsingAsCollaterals(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	caller := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	topic0, ok := setUsingAsCollateralEvent.Topic0()
	require.True(t, ok)
	data, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)

	logs := []core.Log{
		{Address: spoke, Topics: []types.Hash{*types.NewHashFromBytes([]byte(strings.Repeat("\x11", 32)))}, Data: data},
		{
			Address: spoke,
			Topics: []types.Hash{
				*types.NewHashFromBytes(topic0[:]),
				*types.NewHashFromBytes(new(big.Int).SetUint64(7).FillBytes(make([]byte, 32))),
				*types.NewHashFromBytes(caller.Bytes()),
				*types.NewHashFromBytes(user.Bytes()),
			},
			Data: data,
		},
		{Address: spoke, Topics: []types.Hash{*types.NewHashFromBytes(topic0[:]), *types.NewHashFromBytes(user.Bytes())}, Data: data},
		{Address: spoke},
	}

	got, err := ExtractSetUsingAsCollaterals(logs)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.True(t, got[0].Contract.Equal(spoke))
	require.Equal(t, "7", got[0].ReserveID.String())
	require.True(t, got[0].Caller.Equal(caller))
	require.True(t, got[0].User.Equal(user))
	require.True(t, got[0].UsingAsCollateral)

	logs[1].Data = data[:31]
	_, err = ExtractSetUsingAsCollaterals(logs)
	require.ErrorContains(t, err, "aavev4: extractSetUsingAsCollaterals: logs[1]: ")
}

func TestExtractSetUserPositionManagers(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	caller := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	topic0, ok := setUserPositionManagerEvent.Topic0()
	require.True(t, ok)
	data, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)

	logs := []core.Log{
		{Address: spoke, Topics: []types.Hash{*types.NewHashFromBytes([]byte(strings.Repeat("\x11", 32)))}, Data: data},
		{
			Address: spoke,
			Topics: []types.Hash{
				*types.NewHashFromBytes(topic0[:]),
				*types.NewHashFromBytes(user.Bytes()),
				*types.NewHashFromBytes(caller.Bytes()),
			},
			Data: data,
		},
		{Address: spoke, Topics: []types.Hash{*types.NewHashFromBytes(topic0[:]), *types.NewHashFromBytes(user.Bytes())}, Data: data},
		{Address: spoke},
	}

	got, err := ExtractSetUserPositionManagers(logs)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.True(t, got[0].Contract.Equal(spoke))
	require.True(t, got[0].User.Equal(user))
	require.True(t, got[0].PositionManager.Equal(caller))
	require.True(t, got[0].Approve)

	logs[1].Data = data[:31]
	_, err = ExtractSetUserPositionManagers(logs)
	require.ErrorContains(t, err, "aavev4: extractSetUserPositionManagers: logs[1]: ")
}

func TestExtractLiquidationCalls(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	liquidator := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	topic0, ok := liquidationCallEvent.Topic0()
	require.True(t, ok)
	data, err := abi.Pack(
		abi.NewTypes(abi.Address, abi.Bool, abi.Uint256, abi.Uint256, premiumDeltaTuple, abi.Uint256, abi.Uint256, abi.Uint256),
		liquidator, false, big.NewInt(100), big.NewInt(90), []any{big.NewInt(-1), big.NewInt(-2), big.NewInt(3)}, big.NewInt(110), big.NewInt(105), big.NewInt(104),
	)
	require.NoError(t, err)

	logs := []core.Log{{
		Address: spoke,
		Topics: []types.Hash{
			*types.NewHashFromBytes(topic0[:]),
			*types.NewHashFromBytes(new(big.Int).SetUint64(0).FillBytes(make([]byte, 32))),
			*types.NewHashFromBytes(new(big.Int).SetUint64(7).FillBytes(make([]byte, 32))),
			*types.NewHashFromBytes(user.Bytes()),
		},
		Data: data,
	}}

	got, err := ExtractLiquidationCalls(logs)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.True(t, got[0].Contract.Equal(spoke))
	require.Equal(t, "0", got[0].CollateralReserveID.String())
	require.Equal(t, "7", got[0].DebtReserveID.String())
	require.True(t, got[0].User.Equal(user))
	require.True(t, got[0].Liquidator.Equal(liquidator))
	require.False(t, got[0].ReceiveShares)
	require.Equal(t, "100", got[0].DebtAmountRestored.String())
	require.Equal(t, "90", got[0].DrawnSharesLiquidated.String())
	require.Equal(t, NewPremiumDelta(big.NewInt(-1), big.NewInt(-2), big.NewInt(3)), got[0].PremiumDelta)
	require.Equal(t, "110", got[0].CollateralAmountRemoved.String())
	require.Equal(t, "105", got[0].CollateralSharesLiquidated.String())
	require.Equal(t, "104", got[0].CollateralSharesToLiquidator.String())

	logs[0].Data = data[:64]
	_, err = ExtractLiquidationCalls(logs)
	require.ErrorContains(t, err, "aavev4: extractLiquidationCalls: logs[0]: ")
}

func TestExtractSpokeEventsEmpty(t *testing.T) {
	for name, extract := range map[string]func([]core.Log) (int, error){
		"supplies":                func(l []core.Log) (int, error) { e, err := ExtractSupplies(l); return len(e), err },
		"withdraws":               func(l []core.Log) (int, error) { e, err := ExtractWithdraws(l); return len(e), err },
		"borrows":                 func(l []core.Log) (int, error) { e, err := ExtractBorrows(l); return len(e), err },
		"repays":                  func(l []core.Log) (int, error) { e, err := ExtractRepays(l); return len(e), err },
		"setUsingAsCollaterals":   func(l []core.Log) (int, error) { e, err := ExtractSetUsingAsCollaterals(l); return len(e), err },
		"setUserPositionManagers": func(l []core.Log) (int, error) { e, err := ExtractSetUserPositionManagers(l); return len(e), err },
		"liquidationCalls":        func(l []core.Log) (int, error) { e, err := ExtractLiquidationCalls(l); return len(e), err },
	} {
		n, err := extract(nil)
		require.NoError(t, err, name)
		require.Zero(t, n, name)
	}
}
