package erc7579

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractSepoliaModuleLogs(t *testing.T) {
	account := types.MustNewAddressFromHex("0x8F7797dC1142aAbf32d2474E3827Ab3Cbe37484c")
	installedData, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000010000000000000000000000002abb8673e0465189486b912d04c4f8a0596053e4")
	require.NoError(t, err)
	executorData, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000b44d32a8c8335a64469fcd59ac3d15ff5469f728")
	require.NoError(t, err)
	fallbackData, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000030000000000000000000000009e74fa9e6560d6c1909f1381af803eeace507b1d")
	require.NoError(t, err)
	hookData, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000040000000000000000000000005bc15b779dc7048f897cf4d851ccba750714c796")
	require.NoError(t, err)

	logs := []core.Log{
		{Address: account, Topics: []types.Hash{*types.MustNewHashFromHex("0xd21d0b289f126c4b473ea641963e766833c2f13866e4ff480abd787c100ef123")}, Data: installedData},
		{Address: account, Topics: []types.Hash{*types.MustNewHashFromHex("0x341347516a9de374859dfda710fa4828b2d48cb57d4fbe4c1149612b8e02276e")}, Data: executorData},
		{Address: account, Topics: []types.Hash{*types.MustNewHashFromHex("0x341347516a9de374859dfda710fa4828b2d48cb57d4fbe4c1149612b8e02276e")}, Data: fallbackData},
		{Address: account, Topics: []types.Hash{*types.MustNewHashFromHex("0x341347516a9de374859dfda710fa4828b2d48cb57d4fbe4c1149612b8e02276e")}, Data: hookData},
	}

	installed, err := ExtractModulesInstalled(logs)
	require.NoError(t, err)
	require.Len(t, installed, 1)
	require.True(t, installed[0].Contract.Equal(account))
	require.Zero(t, installed[0].ModuleTypeID.Cmp(big.NewInt(ModuleTypeValidator)))
	require.True(t, installed[0].Module.Equal(types.MustNewAddressFromHex("0x2ABb8673E0465189486b912D04c4f8A0596053e4")))

	uninstalled, err := ExtractModulesUninstalled(logs)
	require.NoError(t, err)
	require.Len(t, uninstalled, 3)
	require.Zero(t, uninstalled[0].ModuleTypeID.Cmp(big.NewInt(ModuleTypeExecutor)))
	require.True(t, uninstalled[0].Module.Equal(types.MustNewAddressFromHex("0xb44d32a8c8335a64469fcd59ac3d15ff5469f728")))
	require.Zero(t, uninstalled[1].ModuleTypeID.Cmp(big.NewInt(ModuleTypeFallback)))
	require.True(t, uninstalled[1].Module.Equal(types.MustNewAddressFromHex("0x9e74fa9e6560d6c1909f1381af803eeace507b1d")))
	require.Zero(t, uninstalled[2].ModuleTypeID.Cmp(big.NewInt(ModuleTypeHook)))
	require.True(t, uninstalled[2].Module.Equal(types.MustNewAddressFromHex("0x5bc15b779dc7048f897cf4d851ccba750714c796")))

	fails, err := ExtractTryExecuteFails(logs)
	require.NoError(t, err)
	require.Empty(t, fails)
}

func TestExtractSepoliaTryExecuteFail(t *testing.T) {
	account := types.MustNewAddressFromHex("0x8F7797dC1142aAbf32d2474E3827Ab3Cbe37484c")
	data, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000002405d57b08000000000000000000000000000000000000000000000000000000000000000300000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	returnData, err := encoding.Hex.Decode("0x05d57b080000000000000000000000000000000000000000000000000000000000000003")
	require.NoError(t, err)

	fails, err := ExtractTryExecuteFails([]core.Log{
		{Address: types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), Topics: []types.Hash{*types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")}, Data: make([]byte, 32)},
		{Address: account, Topics: []types.Hash{*types.MustNewHashFromHex("0x2eea2f51f83910481f4b5ba28b7003a6e045d4b59f67dfff8d4c901194050089")}, Data: data},
	})
	require.NoError(t, err)
	require.Len(t, fails, 1)
	require.True(t, fails[0].Contract.Equal(account))
	require.Zero(t, fails[0].Index.Cmp(big.NewInt(1)))
	require.Equal(t, returnData, fails[0].ReturnData)
}

func TestExtractSkipsOrRejectsMalformedLogs(t *testing.T) {
	account := types.MustNewAddressFromHex("0x8F7797dC1142aAbf32d2474E3827Ab3Cbe37484c")
	installed := types.MustNewHashFromHex("0xd21d0b289f126c4b473ea641963e766833c2f13866e4ff480abd787c100ef123")
	uninstalled := types.MustNewHashFromHex("0x341347516a9de374859dfda710fa4828b2d48cb57d4fbe4c1149612b8e02276e")
	tryFail := types.MustNewHashFromHex("0x2eea2f51f83910481f4b5ba28b7003a6e045d4b59f67dfff8d4c901194050089")
	dirty := make([]byte, 64)
	dirty[32] = 0xff

	events, err := ExtractModulesInstalled(nil)
	require.NoError(t, err)
	require.Empty(t, events)
	events, err = ExtractModulesInstalled([]core.Log{{Address: account}, {Address: account, Topics: []types.Hash{{}}}, {Address: account, Topics: []types.Hash{*installed, *installed}, Data: make([]byte, 64)}})
	require.NoError(t, err)
	require.Empty(t, events)

	_, err = ExtractModulesInstalled([]core.Log{{Address: account, Topics: []types.Hash{*installed}, Data: make([]byte, 63)}})
	require.ErrorContains(t, err, "erc7579: extractModulesInstalled: logs[0]")
	_, err = ExtractModulesUninstalled([]core.Log{{Address: account, Topics: []types.Hash{*uninstalled}, Data: dirty}})
	require.ErrorContains(t, err, "erc7579: extractModulesUninstalled: logs[0]")
	_, err = ExtractTryExecuteFails([]core.Log{{Address: account, Topics: []types.Hash{*tryFail}, Data: make([]byte, 32)}})
	require.ErrorContains(t, err, "erc7579: extractTryExecuteFails: logs[0]")

	fails, err := ExtractTryExecuteFails([]core.Log{{Address: account, Topics: []types.Hash{*tryFail, *tryFail}, Data: make([]byte, 96)}})
	require.NoError(t, err)
	require.Empty(t, fails)
}
