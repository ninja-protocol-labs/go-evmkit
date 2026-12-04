package universalrouter

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	v4 "github.com/ninja-protocol-labs/go-evmkit/protocols/uniswap/v4"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// https://github.com/ninja-protocol-labs/go-evmkit/issues/120
func TestV4SwapExactOutRoute3MatchesReferenceSDK(t *testing.T) {
	raw, err := os.ReadFile("testdata/v4-sdk/exact_out_route3.json")
	require.NoError(t, err)

	var fixture struct {
		Path []struct {
			IntermediateCurrency string `json:"intermediateCurrency"`
			Fee                  int64  `json:"fee"`
			TickSpacing          int64  `json:"tickSpacing"`
			Hooks                string `json:"hooks"`
			HookData             string `json:"hookData"`
		} `json:"path"`
		Swap struct {
			Input           string `json:"input"`
			Output          string `json:"output"`
			AmountOut       string `json:"amountOut"`
			AmountInMaximum string `json:"amountInMaximum"`
		} `json:"swap"`
		Source         string   `json:"source"`
		MinHopPriceX36 []string `json:"minHopPriceX36"`
		PlanV211       string   `json:"planV211"`
		CalldataV211   string   `json:"calldataV211"`
	}
	require.NoError(t, json.Unmarshal(raw, &fixture))
	require.Len(t, fixture.Path, 3)
	require.Len(t, fixture.MinHopPriceX36, len(fixture.Path))
	t.Logf("fixture: %s", fixture.Source)
	t.Logf("swap: %s -> %s, exact out %s, amountInMaximum %s", fixture.Swap.Input, fixture.Swap.Output, fixture.Swap.AmountOut, fixture.Swap.AmountInMaximum)

	path := make([]*v4.PathKey, len(fixture.Path))
	for i, key := range fixture.Path {
		hookData, err := encoding.Hex.Decode(key.HookData)
		require.NoError(t, err)
		path[i] = v4.NewPathKey(types.MustNewAddressFromHex(key.IntermediateCurrency), big.NewInt(key.Fee), big.NewInt(key.TickSpacing), types.MustNewAddressFromHex(key.Hooks), hookData)
		t.Logf("path[%d]: intermediateCurrency %s, fee %d, tickSpacing %d, hooks %s, hookData %s", i, key.IntermediateCurrency, key.Fee, key.TickSpacing, key.Hooks, key.HookData)
	}
	minHopPriceX36 := make([]*big.Int, len(fixture.MinHopPriceX36))
	for i, price := range fixture.MinHopPriceX36 {
		value, ok := new(big.Int).SetString(price, 10)
		require.True(t, ok)
		minHopPriceX36[i] = value
	}
	amountOut, ok := new(big.Int).SetString(fixture.Swap.AmountOut, 10)
	require.True(t, ok)
	amountInMaximum, ok := new(big.Int).SetString(fixture.Swap.AmountInMaximum, 10)
	require.True(t, ok)
	input := types.MustNewAddressFromHex(fixture.Swap.Input)
	output := types.MustNewAddressFromHex(fixture.Swap.Output)

	plan := v4.NewPlanner()
	require.NoError(t, plan.AppendSwapExactOut(v4.NewExactOutputParams(output, path, minHopPriceX36, amountOut, amountInMaximum)))
	require.NoError(t, plan.AppendSettleAll(input, amountInMaximum))
	require.NoError(t, plan.AppendTakeAll(output, big.NewInt(0)))
	t.Logf("v4 actions: %s (SWAP_EXACT_OUT, SETTLE_ALL %s, TAKE_ALL 0), minHopPriceX36 %v", encoding.Hex.EncodePrefixed(plan.Actions()), amountInMaximum, fixture.MinHopPriceX36)

	swap := NewV4SwapInputFromPlanner(plan)
	encoded, err := swap.Encode()
	require.NoError(t, err)
	wantPlan, err := encoding.Hex.Decode(fixture.PlanV211)
	require.NoError(t, err)
	t.Logf("V4_SWAP input: got %d bytes keccak %s, reference %d bytes keccak %s", len(encoded), core.Keccak256(encoded), len(wantPlan), core.Keccak256(wantPlan))
	require.Equal(t, wantPlan, encoded)

	calldata, err := NewPlanner().Append(swap).Calldata(nil)
	require.NoError(t, err)
	wantCalldata, err := encoding.Hex.Decode(fixture.CalldataV211)
	require.NoError(t, err)
	t.Logf("execute calldata: got %d bytes keccak %s, reference %d bytes keccak %s", len(calldata), core.Keccak256(calldata), len(wantCalldata), core.Keccak256(wantCalldata))
	words := make([]string, 0, len(calldata)/32)
	for offset := 4; offset < len(calldata); offset += 32 {
		words = append(words, fmt.Sprintf("  0x%04x: %x", offset-4, calldata[offset:min(offset+32, len(calldata))]))
	}
	t.Logf("execute calldata:\n  selector: %x\n%s", calldata[:4], strings.Join(words, "\n"))
	require.Equal(t, wantCalldata, calldata)
}
