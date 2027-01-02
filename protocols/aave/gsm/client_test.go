package gsm

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestUintReadsSendCallAndDecode(t *testing.T) {
	gsm := types.MustNewAddressFromHex("0x882285E62656b9623AF136Ce3078c6BdCc33F5E3")
	owner := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	for _, tc := range []struct {
		name     string
		calldata string
		call     func(c rpc.Client) (*big.Int, error)
	}{
		{"revision", "0x78cf12b2", func(c rpc.Client) (*big.Int, error) {
			return NewGSM(c).Revision(t.Context(), nil, NewGSMRequest(gsm))
		}},
		{"availableLiquidity", "0x9b745aec", func(c rpc.Client) (*big.Int, error) {
			return NewGSM(c).AvailableLiquidity(t.Context(), nil, NewGSMRequest(gsm))
		}},
		{"availableUnderlyingExposure", "0x110934d6", func(c rpc.Client) (*big.Int, error) {
			return NewGSM(c).AvailableUnderlyingExposure(t.Context(), nil, NewGSMRequest(gsm))
		}},
		{"exposureCap", "0x8fa46890", func(c rpc.Client) (*big.Int, error) {
			return NewGSM(c).ExposureCap(t.Context(), nil, NewGSMRequest(gsm))
		}},
		{"limit", "0xb295a00e", func(c rpc.Client) (*big.Int, error) {
			return NewGSM(c).Limit(t.Context(), nil, NewGSMRequest(gsm))
		}},
		{"used", "0x9abeb940", func(c rpc.Client) (*big.Int, error) {
			return NewGSM(c).Used(t.Context(), nil, NewGSMRequest(gsm))
		}},
		{"accruedFees", "0x1f3da150", func(c rpc.Client) (*big.Int, error) {
			return NewGSM(c).AccruedFees(t.Context(), nil, NewGSMRequest(gsm))
		}},
		{"nonces", "0x7ecebe00000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", func(c rpc.Client) (*big.Int, error) {
			return NewGSM(c).Nonces(t.Context(), nil, NewNoncesRequest(gsm, owner))
		}},
		{"gsmListLength", "0xf8145d62", func(c rpc.Client) (*big.Int, error) {
			return NewRegistry(c).GsmListLength(t.Context(), nil, NewRegistryRequest(gsm))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				require.Len(t, params, 2)
				call, ok := params[0].(*rpc.CallArgs)
				require.True(t, ok)
				require.Equal(t, gsm.String(), call.To)
				require.Equal(t, tc.calldata, call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "latest", params[1])
				*e.Result.(*string) = "0x00000000000000000000000000000000000000000000000000000000000004d2"
				return nil
			}).Once()

			got, err := tc.call(c)
			require.NoError(t, err)
			require.Equal(t, "1234", got.String())
		})
	}
}

func TestOtherReadsSendCallAndDecode(t *testing.T) {
	gsm := types.MustNewAddressFromHex("0x882285E62656b9623AF136Ce3078c6BdCc33F5E3")
	stata := types.MustNewAddressFromHex("0x7Bc3485026Ac48b6cf9BaF0A377477Fff5703Af8")
	quote, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(1_000_000), big.NewInt(1_001_000_000_000_000_000), big.NewInt(1_000_000_000_000_000_000), big.NewInt(1_000_000_000_000_000))
	require.NoError(t, err)
	backing, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(77), big.NewInt(0))
	require.NoError(t, err)
	list, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Address)), []types.Address{*gsm})
	require.NoError(t, err)
	var calls []string
	results := []string{
		"0x0000000000000000000000007bc3485026ac48b6cf9baf0a377477fff5703af8",
		"0x0000000000000000000000000000000000000000000000000000000000000001",
		"0x0000000000000000000000000000000000000000000000000000000000000000",
		"0xcfb9ac928a9a202b47d70fc2e62c0dade955274336ca821ed60aeb2142af92e6",
		encoding.Hex.EncodePrefixed(backing),
		encoding.Hex.EncodePrefixed(quote),
		encoding.Hex.EncodePrefixed(quote),
		encoding.Hex.EncodePrefixed(list),
		"0x000000000000000000000000882285e62656b9623af136ce3078c6bdcc33f5e3",
	}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call, ok := e.Params.([]any)[0].(*rpc.CallArgs)
		require.True(t, ok)
		require.Equal(t, gsm.String(), call.To)
		calls = append(calls, call.Data)
		*e.Result.(*string) = results[len(calls)-1]
		return nil
	}).Times(9)
	g := NewGSM(c)
	reg := NewRegistry(c)

	underlying, err := g.UnderlyingAsset(t.Context(), nil, NewGSMRequest(gsm))
	require.NoError(t, err)
	require.True(t, underlying.Equal(stata))
	canSwap, err := g.CanSwap(t.Context(), nil, NewGSMRequest(gsm))
	require.NoError(t, err)
	require.True(t, canSwap)
	frozen, err := g.IsFrozen(t.Context(), nil, NewGSMRequest(gsm))
	require.NoError(t, err)
	require.False(t, frozen)
	typehash, err := g.BuyAssetWithSigTypehash(t.Context(), nil, NewGSMRequest(gsm))
	require.NoError(t, err)
	require.Equal(t, "0xcfb9ac928a9a202b47d70fc2e62c0dade955274336ca821ed60aeb2142af92e6", encoding.Hex.EncodePrefixed(typehash))
	gotBacking, err := g.CurrentBacking(t.Context(), nil, NewGSMRequest(gsm))
	require.NoError(t, err)
	require.Equal(t, "77", gotBacking.Excess.String())
	require.Zero(t, gotBacking.Deficit.Sign())
	buyQuote, err := g.GhoAmountForBuyAsset(t.Context(), nil, NewQuoteRequest(gsm, big.NewInt(1_000_000)))
	require.NoError(t, err)
	require.Equal(t, NewQuote(big.NewInt(1_000_000), big.NewInt(1_001_000_000_000_000_000), big.NewInt(1_000_000_000_000_000_000), big.NewInt(1_000_000_000_000_000)), buyQuote)
	sellQuote, err := g.AssetAmountForSellAsset(t.Context(), nil, NewQuoteRequest(gsm, big.NewInt(1_000_000_000_000_000_000)))
	require.NoError(t, err)
	require.Equal(t, buyQuote, sellQuote)
	gsms, err := reg.GsmList(t.Context(), nil, NewRegistryRequest(gsm))
	require.NoError(t, err)
	require.Equal(t, []types.Address{*gsm}, gsms)
	first, err := reg.GsmAtIndex(t.Context(), nil, NewGsmAtIndexRequest(gsm, big.NewInt(0)))
	require.NoError(t, err)
	require.True(t, first.Equal(gsm))
	require.Equal(t, []string{
		"0xe6025393",
		"0x10ce0516",
		"0x236fc8ad",
		"0x8a96e304",
		"0x476cce03",
		"0xcea4621300000000000000000000000000000000000000000000000000000000000f4240",
		"0xa9c3ebda0000000000000000000000000000000000000000000000000de0b6b3a7640000",
		"0xdc150b2e",
		"0x409662000000000000000000000000000000000000000000000000000000000000000000",
	}, calls)
}

func TestSellAssetSimulatesAndSends(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	gsm := types.MustNewAddressFromHex("0x882285E62656b9623AF136Ce3078c6BdCc33F5E3")
	receiver := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	req := NewSwapRequest(gsm, big.NewInt(1_000_000), receiver)
	want := "0xaa443ac000000000000000000000000000000000000000000000000000000000000f4240000000000000000000000000000000000000000000000000000000000000dead"
	swap, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(1_000_000), big.NewInt(999_000_000_000_000_000))
	require.NoError(t, err)
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(4).
		WithGasLimit(250_000).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call, ok := e.Params.([]any)[0].(*rpc.CallArgs)
		require.True(t, ok)
		require.Equal(t, sender.String(), call.From)
		require.Equal(t, want, call.Data)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(swap)
		return nil
	}).Once()
	got, err := NewGSM(c).CallSellAsset(t.Context(), bind.NewCallOptions().WithFrom(sender), req)
	require.NoError(t, err)
	require.Equal(t, NewSwap(big.NewInt(1_000_000), big.NewInt(999_000_000_000_000_000)), got)

	_, err = NewGSM(mocks.NewClient(t)).CallSellAsset(t.Context(), nil, req)
	require.EqualError(t, err, "gsm: callSellAsset: invalid request: opts.From is unset, and the sender pays the trade")
	_, err = NewGSM(mocks.NewClient(t)).CallBuyAsset(t.Context(), bind.NewCallOptions().WithFrom(types.ZeroAddress()), req)
	require.EqualError(t, err, "gsm: callBuyAsset: invalid request: opts.From is unset, and the sender pays the trade")
	_, err = NewGSM(mocks.NewClient(t)).CallSellAsset(t.Context(), bind.NewCallOptions().WithFrom(sender).WithValue(big.NewInt(1)), req)
	require.EqualError(t, err, "gsm: callSellAsset: invalid request: value 1 sent to a nonpayable function")

	var raw []byte
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Once()
	signed, err := NewGSM(c).SellAsset(t.Context(), bind.NewTransactOptions(key, tmpl), req)
	require.NoError(t, err)
	require.Equal(t, uint64(4), signed.AddressNonce())
	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(gsm))
	require.Equal(t, "0", dyn.Value.String())
	require.Equal(t, want, encoding.Hex.EncodePrefixed(dyn.Data))
	from, err := decoded.Sender()
	require.NoError(t, err)
	require.True(t, from.Equal(sender))

	signed, err = NewGSM(mocks.NewClient(t)).BuyAsset(t.Context(), bind.NewTransactOptions(key, tmpl).WithValue(big.NewInt(1)), req)
	require.Nil(t, signed)
	require.EqualError(t, err, "gsm: buyAsset: invalid request: value 1 sent to a nonpayable function")
	signed, err = NewGSM(mocks.NewClient(t)).SellAsset(t.Context(), nil, req)
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
}

func TestWithSigSimulatesAndSends(t *testing.T) {
	relayer, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	originator := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	gsm := types.MustNewAddressFromHex("0x882285E62656b9623AF136Ce3078c6BdCc33F5E3")
	receiver := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	r, _ := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	sv, _ := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
	sig, err := types.NewSignatureFromRSV(r, sv, 0)
	require.NoError(t, err)
	req := NewSwapWithSigRequest(gsm, originator, big.NewInt(1_000_000), receiver, big.NewInt(1800000000), sig)
	want := "0x954c1c0d000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d5200000000000000000000000000000000000000000000000000000000000f4240000000000000000000000000000000000000000000000000000000000000dead000000000000000000000000000000000000000000000000000000006b49d20000000000000000000000000000000000000000000000000000000000000000a00000000000000000000000000000000000000000000000000000000000000041111111111111111111111111111111111111111111111111111111111111111122222222222222222222222222222222222222222222222222222222222222221b00000000000000000000000000000000000000000000000000000000000000"
	swap, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(1_000_000), big.NewInt(1_001_500_000_000_000_000))
	require.NoError(t, err)
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(42161)).
		WithNonce(9).
		WithGasLimit(300_000).
		WithGasFeeCap(big.NewInt(20_000_000)).
		WithGasTipCap(big.NewInt(0))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call, ok := e.Params.([]any)[0].(*rpc.CallArgs)
		require.True(t, ok)
		require.Empty(t, call.From)
		require.Equal(t, want, call.Data)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(swap)
		return nil
	}).Once()
	got, err := NewGSM(c).CallBuyAssetWithSig(t.Context(), nil, req)
	require.NoError(t, err)
	require.Equal(t, NewSwap(big.NewInt(1_000_000), big.NewInt(1_001_500_000_000_000_000)), got)

	_, err = NewGSM(mocks.NewClient(t)).CallSellAssetWithSig(t.Context(), bind.NewCallOptions().WithValue(big.NewInt(1)), req)
	require.EqualError(t, err, "gsm: callSellAssetWithSig: invalid request: value 1 sent to a nonpayable function")

	var raw []byte
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Once()
	_, err = NewGSM(c).BuyAssetWithSig(t.Context(), bind.NewTransactOptions(relayer, tmpl), req)
	require.NoError(t, err)
	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(gsm))
	require.Equal(t, want, encoding.Hex.EncodePrefixed(dyn.Data))

	signed, err := NewGSM(mocks.NewClient(t)).SellAssetWithSig(t.Context(), bind.NewTransactOptions(relayer, tmpl).WithValue(big.NewInt(1)), req)
	require.Nil(t, signed)
	require.EqualError(t, err, "gsm: sellAssetWithSig: invalid request: value 1 sent to a nonpayable function")
}

func TestRequestsRejectedWithoutRPC(t *testing.T) {
	gsm := types.MustNewAddressFromHex("0x882285E62656b9623AF136Ce3078c6BdCc33F5E3")
	c := mocks.NewClient(t)

	_, err := NewGSM(c).CanSwap(t.Context(), nil, nil)
	require.EqualError(t, err, "gsm: canSwap: invalid request: request is nil")
	_, err = NewGSM(c).Nonces(t.Context(), nil, NewNoncesRequest(gsm, nil))
	require.EqualError(t, err, "gsm: nonces: invalid request: owner is nil")
	_, err = NewGSM(c).GhoAmountForSellAsset(t.Context(), nil, NewQuoteRequest(gsm, nil))
	require.EqualError(t, err, "gsm: ghoAmountForSellAsset: invalid request: amount is nil")
	_, err = NewGSM(c).CallBuyAssetWithSig(t.Context(), nil, NewSwapWithSigRequest(gsm, nil, big.NewInt(1), gsm, big.NewInt(1), nil))
	require.EqualError(t, err, "gsm: callBuyAssetWithSig: invalid request: originator is nil")
	signed, err := NewGSM(c).BuyAsset(t.Context(), nil, NewSwapRequest(gsm, big.NewInt(1), nil))
	require.Nil(t, signed)
	require.EqualError(t, err, "gsm: buyAsset: invalid request: receiver is nil")
	_, err = NewRegistry(c).GsmAtIndex(t.Context(), nil, NewGsmAtIndexRequest(gsm, nil))
	require.EqualError(t, err, "gsm: gsmAtIndex: invalid request: index is nil")
}

func TestReadsRejectMalformedResult(t *testing.T) {
	gsm := types.MustNewAddressFromHex("0x882285E62656b9623AF136Ce3078c6BdCc33F5E3")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x01"
		return nil
	}).Times(3)

	_, err := NewGSM(c).CurrentBacking(t.Context(), nil, NewGSMRequest(gsm))
	require.ErrorContains(t, err, "gsm: currentBacking: gsm: decodeCurrentBacking: ")
	_, err = NewGSM(c).AssetAmountForBuyAsset(t.Context(), nil, NewQuoteRequest(gsm, big.NewInt(1)))
	require.ErrorContains(t, err, "gsm: assetAmountForBuyAsset: gsm: decodeAssetAmountForBuyAsset: ")
	_, err = NewRegistry(c).GsmList(t.Context(), nil, NewRegistryRequest(gsm))
	require.ErrorContains(t, err, "gsm: gsmList: gsm: decodeGsmList: ")
}

func TestReadsAndWritesMapReverts(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	gsm := types.MustNewAddressFromHex("0x1aEe7A618B0CC687cCED9aB796e464062f1508CA")
	receiver := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	req := NewSwapRequest(gsm, big.NewInt(1), receiver)
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(42161)).
		WithNonce(5).
		WithGasFeeCap(big.NewInt(20_000_000)).
		WithGasTipCap(big.NewInt(0))
	reason, err := abi.Pack(abi.NewTypes(abi.String), "GSM_FROZEN")
	require.NoError(t, err)
	frozen := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x08c379a0` + encoding.Hex.Encode(reason) + `"`)}
	short, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256), gsm, big.NewInt(0), big.NewInt(1))
	require.NoError(t, err)
	allowance := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xfb8f41b2` + encoding.Hex.Encode(short) + `"`)}
	index, err := abi.Pack(abi.NewTypes(abi.String), "INVALID_INDEX")
	require.NoError(t, err)
	past := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x08c379a0` + encoding.Hex.Encode(index) + `"`)}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("bind: call: %w", frozen)).Once()
	_, err = NewGSM(c).CallSellAsset(t.Context(), bind.NewCallOptions().WithFrom(receiver), req)
	require.ErrorIs(t, err, ErrFrozen)
	require.ErrorIs(t, err, frozen)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("bind: call: %w", past)).Once()
	_, err = NewRegistry(c).GsmAtIndex(t.Context(), nil, NewGsmAtIndexRequest(gsm, big.NewInt(9)))
	require.ErrorIs(t, err, ErrInvalidIndex)

	c = mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
		return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, allowance)
	}).Once()
	signed, err := NewGSM(c).SellAsset(t.Context(), bind.NewTransactOptions(key, tmpl), req)
	require.Nil(t, signed)
	require.ErrorIs(t, err, erc20.ErrInsufficientAllowance)
	require.ErrorIs(t, err, allowance)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "insufficient funds for gas * price + value"}).Twice()
	signed, err = NewGSM(c).BuyAsset(t.Context(), bind.NewTransactOptions(key, tmpl.WithGasLimit(250_000)), req)
	require.ErrorContains(t, err, "gsm: buyAsset: ")
	require.ErrorContains(t, err, "insufficient funds")
	require.NotErrorIs(t, err, ErrUnknown)
	require.NotNil(t, signed)
}
