package universalresolver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip3668"
	eip3668mocks "github.com/ninja-protocol-labs/go-evmkit/standards/eip3668/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestClientGetters(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	address := "0x000000000000000000000000d1e3fac3837b85437530b8b5244e4def43219c04"
	answers := map[string]string{
		"0x1a6cc9f0": "0x0000000000000000000000000000000000000000000000000000000000000001",
		"0x02cf2578": address,
		"0xc92cc49a": address,
		"0x48ee1bcc": address,
		"0x5c60da1b": address,
		"0xf851a440": address,
		"0x6f3ff726000000000000000000000000d8da6bf26964af9d7eed9e03e53415d37aa96045": "0x0000000000000000000000000000000000000000000000000000000000000001",
		"0x01ffc9a76cd2d09b00000000000000000000000000000000000000000000000000000000": "0x0000000000000000000000000000000000000000000000000000000000000001",
	}
	var seen []string
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		call := e.Params.([]any)[0].(map[string]any)
		require.Equal(t, contract.String(), call["to"])
		require.Equal(t, "latest", e.Params.([]any)[1])
		answer, ok := answers[call["data"].(string)]
		require.True(t, ok, call["data"])
		seen = append(seen, call["data"].(string))
		*e.Result.(*string) = answer
		return nil
	}).Times(8)

	var client IUniversalResolver = New(c)
	ctx := t.Context()
	req := NewContractRequest(contract)

	isV2, err := client.IsENSv2(ctx, nil, req)
	require.NoError(t, err)
	require.True(t, isV2)
	provider, err := client.BatchGatewayProvider(ctx, nil, req)
	require.NoError(t, err)
	require.Equal(t, "0xd1E3FAc3837b85437530B8B5244E4deF43219C04", provider.String())
	root, err := client.RootRegistry(ctx, nil, req)
	require.NoError(t, err)
	require.Equal(t, provider.String(), root.String())
	namer, err := client.ContractNamer(ctx, nil, req)
	require.NoError(t, err)
	require.Equal(t, provider.String(), namer.String())
	implementation, err := client.Implementation(ctx, nil, req)
	require.NoError(t, err)
	require.Equal(t, provider.String(), implementation.String())
	admin, err := client.Admin(ctx, nil, req)
	require.NoError(t, err)
	require.Equal(t, provider.String(), admin.String())
	isNamer, err := client.IsContractNamer(ctx, nil, NewIsContractNamerRequest(contract, types.MustNewAddressFromHex("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045")))
	require.NoError(t, err)
	require.True(t, isNamer)
	supported, err := client.SupportsInterface(ctx, nil, erc165.NewSupportsInterfaceRequest(contract, IUniversalResolverID))
	require.NoError(t, err)
	require.True(t, supported)
	require.Len(t, seen, 8)
}

func TestClientNameLookups(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	name, err := encoding.Hex.Decode("0x07766974616c696b0365746800")
	require.NoError(t, err)
	block := "0x16c5f2a"
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, block, e.Params.([]any)[1])
		switch e.Params.([]any)[0].(map[string]any)["data"] {
		case "0xa1cbcbaf0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000d07766974616c696b036574680000000000000000000000000000000000000000":
			*e.Result.(*string) = "0x000000000000000000000000231b0ee14048e9dccd1d247744d114a4eb5e8e63ee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a534758350000000000000000000000000000000000000000000000000000000000000000"
		case "0xc285238a0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000d07766974616c696b036574680000000000000000000000000000000000000000":
			*e.Result.(*string) = "0x000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000a00000000000000000000000000000000000000000000000000000000000000000ee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835000000000000000000000000231b0ee14048e9dccd1d247744d114a4eb5e8e630000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000d07766974616c696b036574680000000000000000000000000000000000000000"
		case "0x649a7ed8000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000e1515000000000000000000000000000000000000000000000000000000000000000d07766974616c696b036574680000000000000000000000000000000000000000":
			*e.Result.(*string) = "0x00000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000000d07766974616c696b036574680000000000000000000000000000000000000000"
		default:
			t.Fatalf("unexpected calldata %v", e.Params.([]any)[0].(map[string]any)["data"])
		}
		return nil
	}).Times(3)

	client := New(c)
	opts := bind.NewCallOptions().WithBlock(block)
	found, err := client.FindResolver(t.Context(), opts, NewNameRequest(contract, name))
	require.NoError(t, err)
	require.Equal(t, "0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63", found.Resolver.String())
	require.Equal(t, "0xee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835", found.Node.String())
	require.Zero(t, found.ResolverOffset.Sign())
	info, err := client.RequireResolver(t.Context(), opts, NewNameRequest(contract, name))
	require.NoError(t, err)
	require.Equal(t, name, info.Name)
	require.Zero(t, info.Offset.Sign())
	require.Equal(t, found.Node.String(), info.Node.String())
	require.True(t, found.Resolver.Equal(info.Resolver))
	require.False(t, info.Extended)
	normalized, err := client.Normalize(t.Context(), opts, NewNormalizeRequest(contract, name, types.MustNewAddressFromHex("0x00000000000000000000000000000000000E1515")))
	require.NoError(t, err)
	require.True(t, normalized.WasNormalized)
	require.Equal(t, name, normalized.NormalizedName)
}

func TestClientResolveVariants(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	resolver := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	ensip15 := types.MustNewAddressFromHex("0x00000000000000000000000000000000000E1515")
	name, err := encoding.Hex.Decode("0x07766974616c696b0365746800")
	require.NoError(t, err)
	data, err := encoding.Hex.Decode("0x3b3b57deee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835")
	require.NoError(t, err)
	both := []string{"https://ccip-v3.ens.xyz", LocalBatchGatewayURL}
	local := []string{LocalBatchGatewayURL}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		switch e.Params.([]any)[0].(map[string]any)["data"] {
		case "0x9061b92300000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000000d07766974616c696b03657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000243b3b57deee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a5347583500000000000000000000000000000000000000000000000000000000", "0xa1472844000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000a00000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000000d07766974616c696b03657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000243b3b57deee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a5347583500000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000001768747470733a2f2f636369702d76332e656e732e78797a0000000000000000000000000000000000000000000000000000000000000000000000000000000014782d62617463682d676174657761793a74727565000000000000000000000000", "0xc5d8f5dd000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000e1515000000000000000000000000000000000000000000000000000000000000000d07766974616c696b03657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000243b3b57deee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a5347583500000000000000000000000000000000000000000000000000000000", "0x6166ddf2000000000000000000000000000000000000000000000000000000000000008000000000000000000000000000000000000000000000000000000000000000c0000000000000000000000000000000000000000000000000000000000000012000000000000000000000000000000000000000000000000000000000000e1515000000000000000000000000000000000000000000000000000000000000000d07766974616c696b03657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000243b3b57deee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a5347583500000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000014782d62617463682d676174657761793a74727565000000000000000000000000":
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000040000000000000000000000000394d8eb4a4fdf599384deab25f31d111d755c3980000000000000000000000000000000000000000000000000000000000000020000000000000000000000000d8da6bf26964af9d7eed9e03e53415d37aa96045"
		case "0x4a3e3994000000000000000000000000231b0ee14048e9dccd1d247744d114a4eb5e8e63000000000000000000000000000000000000000000000000000000000000008000000000000000000000000000000000000000000000000000000000000000c00000000000000000000000000000000000000000000000000000000000000120000000000000000000000000000000000000000000000000000000000000000d07766974616c696b03657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000243b3b57deee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a5347583500000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000014782d62617463682d676174657761793a74727565000000000000000000000000":
			*e.Result.(*string) = "0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000020000000000000000000000000d8da6bf26964af9d7eed9e03e53415d37aa96045"
		default:
			t.Fatalf("unexpected calldata %v", e.Params.([]any)[0].(map[string]any)["data"])
		}
		return nil
	}).Times(5)

	client := New(c)
	want := "0x000000000000000000000000d8da6bf26964af9d7eed9e03e53415d37aa96045"
	result, err := client.Resolve(t.Context(), nil, NewResolveRequest(contract, name, data))
	require.NoError(t, err)
	require.Equal(t, want, encoding.Hex.EncodePrefixed(result.Result))
	require.Equal(t, "0x394D8EB4a4fDF599384DeAb25F31d111d755c398", result.Resolver.String())
	require.Zero(t, result.Lookups)
	result, err = client.ResolveWithGateways(t.Context(), nil, NewResolveWithGatewaysRequest(contract, name, data, both))
	require.NoError(t, err)
	require.Equal(t, want, encoding.Hex.EncodePrefixed(result.Result))
	result, err = client.ResolveWithResolver(t.Context(), nil, NewResolveWithResolverRequest(contract, resolver, name, data, local))
	require.NoError(t, err)
	require.Equal(t, want, encoding.Hex.EncodePrefixed(result.Result))
	require.Same(t, resolver, result.Resolver)
	result, err = client.ResolveWithNormalization(t.Context(), nil, NewResolveWithNormalizationRequest(contract, name, data, ensip15))
	require.NoError(t, err)
	require.Equal(t, want, encoding.Hex.EncodePrefixed(result.Result))
	result, err = client.ResolveWithGatewaysAndNormalization(t.Context(), nil, NewResolveWithGatewaysAndNormalizationRequest(contract, name, data, local, ensip15))
	require.NoError(t, err)
	require.Equal(t, want, encoding.Hex.EncodePrefixed(result.Result))
}

func TestClientReverseVariants(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	ensip15 := types.MustNewAddressFromHex("0x00000000000000000000000000000000000E1515")
	vitalik := types.MustNewAddressFromHex("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045")
	local := []string{LocalBatchGatewayURL}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		switch e.Params.([]any)[0].(map[string]any)["data"] {
		case "0x5d78a2170000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000003c0000000000000000000000000000000000000000000000000000000000000014d8da6bf26964af9d7eed9e03e53415d37aa96045000000000000000000000000", "0xb7d6ca640000000000000000000000000000000000000000000000000000000000000060000000000000000000000000000000000000000000000000000000008000210500000000000000000000000000000000000000000000000000000000000000a00000000000000000000000000000000000000000000000000000000000000014d8da6bf26964af9d7eed9e03e53415d37aa96045000000000000000000000000000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000014782d62617463682d676174657761793a74727565000000000000000000000000", "0x4525ef230000000000000000000000000000000000000000000000000000000000000060000000000000000000000000000000000000000000000000000000000000003c00000000000000000000000000000000000000000000000000000000000e15150000000000000000000000000000000000000000000000000000000000000014d8da6bf26964af9d7eed9e03e53415d37aa96045000000000000000000000000", "0x76abcf2b0000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000003c00000000000000000000000000000000000000000000000000000000000000c000000000000000000000000000000000000000000000000000000000000e15150000000000000000000000000000000000000000000000000000000000000014d8da6bf26964af9d7eed9e03e53415d37aa96045000000000000000000000000000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000014782d62617463682d676174657761793a74727565000000000000000000000000":
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000060000000000000000000000000394d8eb4a4fdf599384deab25f31d111d755c398000000000000000000000000394d8eb4a4fdf599384deab25f31d111d755c398000000000000000000000000000000000000000000000000000000000000000b766974616c696b2e657468000000000000000000000000000000000000000000"
		default:
			t.Fatalf("unexpected calldata %v", e.Params.([]any)[0].(map[string]any)["data"])
		}
		return nil
	}).Times(4)

	client := New(c)
	want := NewReverseResult("vitalik.eth", types.MustNewAddressFromHex("0x394D8EB4a4fDF599384DeAb25F31d111d755c398"), types.MustNewAddressFromHex("0x394D8EB4a4fDF599384DeAb25F31d111d755c398"), 0)
	got, err := client.Reverse(t.Context(), nil, NewReverseRequest(contract, vitalik.Bytes(), big.NewInt(60)))
	require.NoError(t, err)
	require.Equal(t, fmt.Sprint(want), fmt.Sprint(got))
	got, err = client.ReverseWithGateways(t.Context(), nil, NewReverseWithGatewaysRequest(contract, vitalik.Bytes(), big.NewInt(2147492101), local))
	require.NoError(t, err)
	require.Equal(t, fmt.Sprint(want), fmt.Sprint(got))
	got, err = client.ReverseWithNormalization(t.Context(), nil, NewReverseWithNormalizationRequest(contract, vitalik.Bytes(), big.NewInt(60), ensip15))
	require.NoError(t, err)
	require.Equal(t, fmt.Sprint(want), fmt.Sprint(got))
	got, err = client.ReverseWithGatewaysAndNormalization(t.Context(), nil, NewReverseWithGatewaysAndNormalizationRequest(contract, vitalik.Bytes(), big.NewInt(60), local, ensip15))
	require.NoError(t, err)
	require.Equal(t, fmt.Sprint(want), fmt.Sprint(got))
}

func TestClientResolvesThroughTheLocalBatchGateway(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	resolver := types.MustNewAddressFromHex("0x231b0Ee14048e9dCcD1d247744d114a4EB5E8E63")
	name, err := encoding.Hex.Decode("0x056a6573736504626173650365746800")
	require.NoError(t, err)
	data, err := encoding.Hex.Decode("0x3b3b57deee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835")
	require.NoError(t, err)

	var gatewayPaths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gatewayPaths = append(gatewayPaths, r.Method+" "+r.URL.Path)
		_, _ = io.WriteString(w, `{"data":"0xfeed"}`)
	}))
	defer server.Close()

	query, err := EncodeBatchQuery([]*BatchRequest{NewBatchRequest(resolver, []string{server.URL + "/{sender}/{data}.json"}, []byte{0xab})})
	require.NoError(t, err)
	lookup := eip3668.NewOffchainLookup(contract, []string{"https://ccip-v3.ens.xyz", LocalBatchGatewayURL}, query, [4]byte{0x11, 0x22, 0x33, 0x44}, []byte{0x99})
	revert, err := eip3668.EncodeOffchainLookup(lookup)
	require.NoError(t, err)
	batchAnswer, err := EncodeBatchResponse([]bool{false}, [][]byte{{0xfe, 0xed}})
	require.NoError(t, err)
	callback, err := eip3668.EncodeCallback(lookup, batchAnswer)
	require.NoError(t, err)
	resolveCall, err := EncodeResolve(name, data)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		switch e.Params.([]any)[0].(map[string]any)["data"] {
		case encoding.Hex.EncodePrefixed(resolveCall):
			return &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"` + encoding.Hex.EncodePrefixed(revert) + `"`)}
		case encoding.Hex.EncodePrefixed(callback):
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000040000000000000000000000000394d8eb4a4fdf599384deab25f31d111d755c3980000000000000000000000000000000000000000000000000000000000000020000000000000000000000000d8da6bf26964af9d7eed9e03e53415d37aa96045"
			return nil
		}
		t.Fatalf("unexpected calldata %v", e.Params.([]any)[0].(map[string]any)["data"])
		return nil
	}).Times(2)

	result, err := New(c).Resolve(t.Context(), nil, NewResolveRequest(contract, name, data))
	require.NoError(t, err)
	require.Equal(t, 1, result.Lookups)
	require.Equal(t, "0x394D8EB4a4fDF599384DeAb25F31d111d755c398", result.Resolver.String())
	require.Equal(t, []string{"GET /0x231b0ee14048e9dccd1d247744d114a4eb5e8e63/0xab.json"}, gatewayPaths)
}

func TestClientWithGatewayAndMaxLookups(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	lookup := eip3668.NewOffchainLookup(contract, []string{"https://gateway.example/{sender}"}, []byte{0x01}, [4]byte{0x11, 0x22, 0x33, 0x44}, nil)
	revert, err := eip3668.EncodeOffchainLookup(lookup)
	require.NoError(t, err)
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"` + encoding.Hex.EncodePrefixed(revert) + `"`)}).Times(2)
	gateway := eip3668mocks.NewGateway(t)
	gateway.EXPECT().Query(mock.Anything, mock.MatchedBy(func(got *eip3668.OffchainLookup) bool {
		return got.Sender.Equal(contract) && got.URLs[0] == "https://gateway.example/{sender}"
	})).Return([]byte{0x02}, nil).Once()

	_, err = New(c, WithGateway(gateway), WithMaxLookups(1)).Resolve(t.Context(), nil, NewResolveRequest(contract, []byte{0}, []byte{0x01}))
	require.ErrorIs(t, err, eip3668.ErrTooManyLookups)
	require.ErrorContains(t, err, "universalresolver: resolve: ")
}

func TestClientMapsReverts(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	tests := []struct {
		name string
		data string
		run  func(client *UniversalResolver) error
		want error
	}{
		{
			"resolve ResolverNotFound",
			"0x77209fe8",
			func(client *UniversalResolver) error {
				_, err := client.Resolve(t.Context(), nil, NewResolveRequest(contract, []byte{0}, []byte{0x01}))
				return err
			},
			ErrResolverNotFound,
		},
		{
			"reverse ReverseAddressMismatch",
			"0xef9c03ce00000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000000b766974616c696b2e6574680000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000014d8da6bf26964af9d7eed9e03e53415d37aa96045000000000000000000000000",
			func(client *UniversalResolver) error {
				_, err := client.Reverse(t.Context(), nil, NewReverseRequest(contract, []byte{0x01}, big.NewInt(60)))
				return err
			},
			ErrReverseAddressMismatch,
		},
		{
			"reverseWithNormalization PrimaryNameNotNormalized",
			"0x28c6aa0c0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000b566974616c696b2e657468000000000000000000000000000000000000000000",
			func(client *UniversalResolver) error {
				_, err := client.ReverseWithNormalization(t.Context(), nil, NewReverseWithNormalizationRequest(contract, []byte{0x01}, big.NewInt(60), contract))
				return err
			},
			ErrPrimaryNameNotNormalized,
		},
		{
			"normalize CannotNormalize",
			"0xb9954af7",
			func(client *UniversalResolver) error {
				_, err := client.Normalize(t.Context(), nil, NewNormalizeRequest(contract, []byte{0}, contract))
				return err
			},
			ErrCannotNormalize,
		},
		{
			"requireResolver ResolverNotContract",
			"0x1e9535f2",
			func(client *UniversalResolver) error {
				_, err := client.RequireResolver(t.Context(), nil, NewNameRequest(contract, []byte{0}))
				return err
			},
			ErrResolverNotContract,
		},
		{
			"resolveWithGateways HttpError",
			"0x0180015200000000000000000000000000000000000000000000000000000000000001940000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000000e6e6f2073756368207265636f7264000000000000000000000000000000000000",
			func(client *UniversalResolver) error {
				_, err := client.ResolveWithGateways(t.Context(), nil, NewResolveWithGatewaysRequest(contract, []byte{0}, []byte{0x01}, []string{LocalBatchGatewayURL}))
				return err
			},
			ErrHTTPError,
		},
		{
			"isENSv2 unknown",
			"0xdeadbeef",
			func(client *UniversalResolver) error {
				_, err := client.IsENSv2(t.Context(), nil, NewContractRequest(contract))
				return err
			},
			ErrUnknown,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"` + tc.data + `"`)}
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(revert).Once()
			err := tc.run(New(c))
			require.ErrorIs(t, err, tc.want)
			require.ErrorIs(t, err, revert)
		})
	}
}

func TestClientPassesTransportErrorsThrough(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	boom := errors.New("dial tcp: connection refused")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(boom).Times(3)
	client := New(c)

	_, err := client.Resolve(t.Context(), nil, NewResolveRequest(contract, []byte{0}, []byte{0x01}))
	require.ErrorIs(t, err, boom)
	require.NotErrorIs(t, err, ErrUnknown)
	_, err = client.FindResolver(t.Context(), nil, NewNameRequest(contract, []byte{0}))
	require.ErrorIs(t, err, boom)
	_, err = client.Admin(t.Context(), nil, NewContractRequest(contract))
	require.EqualError(t, err, "universalresolver: admin: dial tcp: connection refused")
}

func TestClientRejectsMalformedResults(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	ensip15 := types.MustNewAddressFromHex("0x00000000000000000000000000000000000E1515")
	local := []string{LocalBatchGatewayURL}
	tests := []struct {
		name   string
		run    func(client *UniversalResolver) error
		prefix string
	}{
		{"findResolver", func(client *UniversalResolver) error {
			_, err := client.FindResolver(t.Context(), nil, NewNameRequest(contract, []byte{0}))
			return err
		}, "universalresolver: decodeFindResolver: "},
		{"requireResolver", func(client *UniversalResolver) error {
			_, err := client.RequireResolver(t.Context(), nil, NewNameRequest(contract, []byte{0}))
			return err
		}, "universalresolver: decodeRequireResolver: "},
		{"resolve", func(client *UniversalResolver) error {
			_, err := client.Resolve(t.Context(), nil, NewResolveRequest(contract, []byte{0}, []byte{0x01}))
			return err
		}, "universalresolver: decodeResolve: "},
		{"resolveWithGateways", func(client *UniversalResolver) error {
			_, err := client.ResolveWithGateways(t.Context(), nil, NewResolveWithGatewaysRequest(contract, []byte{0}, []byte{0x01}, local))
			return err
		}, "universalresolver: decodeResolve: "},
		{"resolveWithResolver", func(client *UniversalResolver) error {
			_, err := client.ResolveWithResolver(t.Context(), nil, NewResolveWithResolverRequest(contract, contract, []byte{0}, []byte{0x01}, local))
			return err
		}, "universalresolver: decodeResolveWithResolver: "},
		{"resolveWithNormalization", func(client *UniversalResolver) error {
			_, err := client.ResolveWithNormalization(t.Context(), nil, NewResolveWithNormalizationRequest(contract, []byte{0}, []byte{0x01}, ensip15))
			return err
		}, "universalresolver: decodeResolve: "},
		{"resolveWithGatewaysAndNormalization", func(client *UniversalResolver) error {
			_, err := client.ResolveWithGatewaysAndNormalization(t.Context(), nil, NewResolveWithGatewaysAndNormalizationRequest(contract, []byte{0}, []byte{0x01}, local, ensip15))
			return err
		}, "universalresolver: decodeResolve: "},
		{"reverse", func(client *UniversalResolver) error {
			_, err := client.Reverse(t.Context(), nil, NewReverseRequest(contract, []byte{0x01}, big.NewInt(60)))
			return err
		}, "universalresolver: decodeReverse: "},
		{"reverseWithGateways", func(client *UniversalResolver) error {
			_, err := client.ReverseWithGateways(t.Context(), nil, NewReverseWithGatewaysRequest(contract, []byte{0x01}, big.NewInt(60), local))
			return err
		}, "universalresolver: decodeReverse: "},
		{"reverseWithNormalization", func(client *UniversalResolver) error {
			_, err := client.ReverseWithNormalization(t.Context(), nil, NewReverseWithNormalizationRequest(contract, []byte{0x01}, big.NewInt(60), ensip15))
			return err
		}, "universalresolver: decodeReverse: "},
		{"reverseWithGatewaysAndNormalization", func(client *UniversalResolver) error {
			_, err := client.ReverseWithGatewaysAndNormalization(t.Context(), nil, NewReverseWithGatewaysAndNormalizationRequest(contract, []byte{0x01}, big.NewInt(60), local, ensip15))
			return err
		}, "universalresolver: decodeReverse: "},
		{"normalize", func(client *UniversalResolver) error {
			_, err := client.Normalize(t.Context(), nil, NewNormalizeRequest(contract, []byte{0}, ensip15))
			return err
		}, "universalresolver: decodeNormalize: "},
		{"isENSv2", func(client *UniversalResolver) error {
			_, err := client.IsENSv2(t.Context(), nil, NewContractRequest(contract))
			return err
		}, "universalresolver: decodeIsENSv2: "},
		{"batchGatewayProvider", func(client *UniversalResolver) error {
			_, err := client.BatchGatewayProvider(t.Context(), nil, NewContractRequest(contract))
			return err
		}, "universalresolver: decodeAddress: "},
		{"rootRegistry", func(client *UniversalResolver) error {
			_, err := client.RootRegistry(t.Context(), nil, NewContractRequest(contract))
			return err
		}, "universalresolver: decodeAddress: "},
		{"contractNamer", func(client *UniversalResolver) error {
			_, err := client.ContractNamer(t.Context(), nil, NewContractRequest(contract))
			return err
		}, "universalresolver: decodeAddress: "},
		{"isContractNamer", func(client *UniversalResolver) error {
			_, err := client.IsContractNamer(t.Context(), nil, NewIsContractNamerRequest(contract, contract))
			return err
		}, "universalresolver: decodeIsContractNamer: "},
		{"implementation", func(client *UniversalResolver) error {
			_, err := client.Implementation(t.Context(), nil, NewContractRequest(contract))
			return err
		}, "universalresolver: decodeAddress: "},
		{"admin", func(client *UniversalResolver) error {
			_, err := client.Admin(t.Context(), nil, NewContractRequest(contract))
			return err
		}, "universalresolver: decodeAddress: "},
	}
	for _, tc := range tests {
		for _, answer := range []string{"0x", "0x01"} {
			t.Run(tc.name+" "+answer, func(t *testing.T) {
				c := mocks.NewClient(t)
				c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
					*e.Result.(*string) = answer
					return nil
				}).Once()
				err := tc.run(New(c))
				require.Error(t, err)
				require.ErrorContains(t, err, tc.prefix)
			})
		}
	}
}

func TestClientForwardsCallOptionsOnEveryRound(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe")
	from := types.MustNewAddressFromHex("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045")
	override := rpc.NewStateOverride().WithCode(types.MustNewAddressFromHex("0x00000000000000000000000000000000000E1135"), []byte{0x00})
	opts := bind.NewCallOptions().WithFrom(from).WithBlock("0x16c5f2a").WithStateOverride(override)
	lookup := eip3668.NewOffchainLookup(contract, []string{"https://gateway.example/{sender}"}, []byte{0x01}, [4]byte{0x11, 0x22, 0x33, 0x44}, []byte{0x99})
	revert, err := eip3668.EncodeOffchainLookup(lookup)
	require.NoError(t, err)
	callback, err := eip3668.EncodeCallback(lookup, []byte{0x02})
	require.NoError(t, err)
	resolveCall, err := EncodeResolve([]byte{0}, []byte{0x01})
	require.NoError(t, err)
	findCall, err := EncodeFindResolver([]byte{0})
	require.NoError(t, err)

	var seen []string
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		params := e.Params.([]any)
		require.Len(t, params, 3)
		call := params[0].(map[string]any)
		require.Equal(t, contract.String(), call["to"])
		require.Equal(t, from.String(), call["from"])
		require.Equal(t, "0x16c5f2a", params[1])
		require.Same(t, override, params[2])
		seen = append(seen, call["data"].(string))
		switch call["data"] {
		case encoding.Hex.EncodePrefixed(resolveCall):
			return &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"` + encoding.Hex.EncodePrefixed(revert) + `"`)}
		case encoding.Hex.EncodePrefixed(callback):
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000040000000000000000000000000394d8eb4a4fdf599384deab25f31d111d755c3980000000000000000000000000000000000000000000000000000000000000020000000000000000000000000d8da6bf26964af9d7eed9e03e53415d37aa96045"
		case encoding.Hex.EncodePrefixed(findCall):
			*e.Result.(*string) = "0x000000000000000000000000f4f1007ea430848f2fad60e405a54fc100fec341e3d81fd7b7e26b124642b4f160ea05f65a28ecfac48ab767c02530f7865e1c4c0000000000000000000000000000000000000000000000000000000000000004"
		default:
			*e.Result.(*string) = "0x000000000000000000000000d1e3fac3837b85437530b8b5244e4def43219c04"
		}
		return nil
	}).Times(4)
	gateway := eip3668mocks.NewGateway(t)
	gateway.EXPECT().Query(mock.Anything, mock.Anything).Return([]byte{0x02}, nil).Once()
	client := New(c, WithGateway(gateway))

	result, err := client.Resolve(t.Context(), opts, NewResolveRequest(contract, []byte{0}, []byte{0x01}))
	require.NoError(t, err)
	require.Equal(t, 1, result.Lookups)
	_, err = client.FindResolver(t.Context(), opts, NewNameRequest(contract, []byte{0}))
	require.NoError(t, err)
	_, err = client.Admin(t.Context(), opts, NewContractRequest(contract))
	require.NoError(t, err)
	require.Equal(t, []string{encoding.Hex.EncodePrefixed(resolveCall), encoding.Hex.EncodePrefixed(callback), encoding.Hex.EncodePrefixed(findCall), "0xf851a440"}, seen)
}

func TestClientRejectsInvalidRequestsWithoutRPC(t *testing.T) {
	client := New(mocks.NewClient(t))
	ctx := t.Context()
	tests := []struct {
		name   string
		run    func() error
		prefix string
	}{
		{"findResolver", func() error { _, err := client.FindResolver(ctx, nil, &NameRequest{}); return err }, "universalresolver: findResolver: "},
		{"requireResolver", func() error { _, err := client.RequireResolver(ctx, nil, &NameRequest{}); return err }, "universalresolver: requireResolver: "},
		{"resolve", func() error { _, err := client.Resolve(ctx, nil, &ResolveRequest{}); return err }, "universalresolver: resolve: "},
		{"resolveWithGateways", func() error {
			_, err := client.ResolveWithGateways(ctx, nil, &ResolveWithGatewaysRequest{})
			return err
		}, "universalresolver: resolveWithGateways: "},
		{"resolveWithResolver", func() error {
			_, err := client.ResolveWithResolver(ctx, nil, &ResolveWithResolverRequest{})
			return err
		}, "universalresolver: resolveWithResolver: "},
		{"resolveWithNormalization", func() error {
			_, err := client.ResolveWithNormalization(ctx, nil, &ResolveWithNormalizationRequest{})
			return err
		}, "universalresolver: resolveWithNormalization: "},
		{"resolveWithGatewaysAndNormalization", func() error {
			_, err := client.ResolveWithGatewaysAndNormalization(ctx, nil, &ResolveWithGatewaysAndNormalizationRequest{})
			return err
		}, "universalresolver: resolveWithGatewaysAndNormalization: "},
		{"reverse", func() error { _, err := client.Reverse(ctx, nil, &ReverseRequest{}); return err }, "universalresolver: reverse: "},
		{"reverseWithGateways", func() error {
			_, err := client.ReverseWithGateways(ctx, nil, &ReverseWithGatewaysRequest{})
			return err
		}, "universalresolver: reverseWithGateways: "},
		{"reverseWithNormalization", func() error {
			_, err := client.ReverseWithNormalization(ctx, nil, &ReverseWithNormalizationRequest{})
			return err
		}, "universalresolver: reverseWithNormalization: "},
		{"reverseWithGatewaysAndNormalization", func() error {
			_, err := client.ReverseWithGatewaysAndNormalization(ctx, nil, &ReverseWithGatewaysAndNormalizationRequest{})
			return err
		}, "universalresolver: reverseWithGatewaysAndNormalization: "},
		{"normalize", func() error { _, err := client.Normalize(ctx, nil, &NormalizeRequest{}); return err }, "universalresolver: normalize: "},
		{"isENSv2", func() error { _, err := client.IsENSv2(ctx, nil, &ContractRequest{}); return err }, "universalresolver: isENSv2: "},
		{"batchGatewayProvider", func() error { _, err := client.BatchGatewayProvider(ctx, nil, &ContractRequest{}); return err }, "universalresolver: batchGatewayProvider: "},
		{"rootRegistry", func() error { _, err := client.RootRegistry(ctx, nil, &ContractRequest{}); return err }, "universalresolver: rootRegistry: "},
		{"contractNamer", func() error { _, err := client.ContractNamer(ctx, nil, &ContractRequest{}); return err }, "universalresolver: contractNamer: "},
		{"isContractNamer", func() error { _, err := client.IsContractNamer(ctx, nil, &IsContractNamerRequest{}); return err }, "universalresolver: isContractNamer: "},
		{"implementation", func() error { _, err := client.Implementation(ctx, nil, &ContractRequest{}); return err }, "universalresolver: implementation: "},
		{"admin", func() error { _, err := client.Admin(ctx, nil, &ContractRequest{}); return err }, "universalresolver: admin: "},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.run()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.prefix+"invalid request: contract is nil")
		})
	}
}
