package ccip

import (
	"context"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestOnRampReadsDecode(t *testing.T) {
	onRamp := types.MustNewAddressFromHex("0x8dcf17f298c881A547D91ca4aA3C2AD7568C6777")
	rmn := types.MustNewAddressFromHex("0xba3f6251de62dED61Ff98590cB2fDf6871FbB991")
	registry := types.MustNewAddressFromHex("0x95F29FEE11c5C55d26cCcf1DB6772DE953B37B82")
	ccv := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	offRamp := types.MustNewAddressFromHex("0xa137536A3BFd81aD6f090981268b8C2818451d41")
	opts := bind.NewCallOptions().WithBlock("0x10")

	static, err := abi.Pack(onRampGetStaticConfigFn.Outputs(), []any{uint64(16015286601757825753), rmn, uint32(1_000_000), registry})
	require.NoError(t, err)
	dynamic, err := abi.Pack(onRampGetDynamicConfigFn.Outputs(), []any{registry, true, rmn})
	require.NoError(t, err)
	dest := []any{onRamp, uint64(41), uint8(20), true, uint16(10), uint16(25), uint32(90000), rmn, []any{ccv}, []any{ccv, rmn}, offRamp.Bytes()}
	destData, err := abi.Pack(getDestChainConfigFn.Outputs(), dest)
	require.NoError(t, err)
	all, err := abi.Pack(getAllDestChainConfigsFn.Outputs(), []any{uint64(10344971235874465080)}, []any{dest})
	require.NoError(t, err)
	next, err := abi.Pack(getExpectedNextMessageNumberFn.Outputs(), uint64(42))
	require.NoError(t, err)
	pool, err := abi.Pack(getPoolBySourceTokenFn.Outputs(), ccv)
	require.NoError(t, err)
	tv, err := abi.Pack(typeAndVersionFn.Outputs(), "OnRamp 2.0.0")
	require.NoError(t, err)

	c := mocks.NewClient(t)
	results := []string{encoding.Hex.EncodePrefixed(static), encoding.Hex.EncodePrefixed(dynamic), encoding.Hex.EncodePrefixed(destData), encoding.Hex.EncodePrefixed(all), encoding.Hex.EncodePrefixed(next), encoding.Hex.EncodePrefixed(pool), encoding.Hex.EncodePrefixed(tv)}
	n := 0
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, onRamp.String(), call.To)
		require.Equal(t, "0x10", e.Params.([]any)[1])
		*e.Result.(*string) = results[n]
		n++
		return nil
	}).Times(7)
	r := NewOnRamp(c)
	ctx := t.Context()

	sc, err := r.GetStaticConfig(ctx, opts, NewContractRequest(onRamp))
	require.NoError(t, err)
	require.Equal(t, uint64(16015286601757825753), sc.ChainSelector)
	require.True(t, sc.RMNRemote.Equal(rmn))
	require.Equal(t, uint32(1_000_000), sc.MaxUSDCentsPerMessage)
	require.True(t, sc.TokenAdminRegistry.Equal(registry))

	dc, err := r.GetDynamicConfig(ctx, opts, NewContractRequest(onRamp))
	require.NoError(t, err)
	require.True(t, dc.FeeQuoter.Equal(registry))
	require.True(t, dc.ReentrancyGuardEntered)
	require.True(t, dc.FeeAggregator.Equal(rmn))

	cfg, err := r.GetDestChainConfig(ctx, opts, NewChainRequest(onRamp, 10344971235874465080))
	require.NoError(t, err)
	require.True(t, cfg.Router.Equal(onRamp))
	require.Equal(t, uint64(41), cfg.MessageNumber)
	require.Equal(t, uint8(20), cfg.AddressBytesLength)
	require.True(t, cfg.TokenReceiverAllowed)
	require.Equal(t, uint16(10), cfg.MessageNetworkFeeUSDCents)
	require.Equal(t, uint16(25), cfg.TokenNetworkFeeUSDCents)
	require.Equal(t, uint32(90000), cfg.BaseExecutionGasCost)
	require.True(t, cfg.DefaultExecutor.Equal(rmn))
	require.Len(t, cfg.LaneMandatedCCVs, 1)
	require.Len(t, cfg.DefaultCCVs, 2)
	require.Equal(t, offRamp.Bytes(), cfg.OffRamp)

	selectors, configs, err := r.GetAllDestChainConfigs(ctx, opts, NewContractRequest(onRamp))
	require.NoError(t, err)
	require.Equal(t, []uint64{10344971235874465080}, selectors)
	require.Len(t, configs, 1)
	require.Equal(t, cfg.OffRamp, configs[0].OffRamp)
	require.True(t, (&configs[0].DefaultCCVs[1]).Equal(rmn))

	num, err := r.GetExpectedNextMessageNumber(ctx, opts, NewChainRequest(onRamp, 10344971235874465080))
	require.NoError(t, err)
	require.Equal(t, uint64(42), num)

	p, err := r.GetPoolBySourceToken(ctx, opts, NewPoolBySourceTokenRequest(onRamp, 10344971235874465080, registry))
	require.NoError(t, err)
	require.True(t, p.Equal(ccv))

	version, err := r.TypeAndVersion(ctx, opts, NewContractRequest(onRamp))
	require.NoError(t, err)
	require.Equal(t, "OnRamp 2.0.0", version)
}

func TestOnRampReadsRejectInvalid(t *testing.T) {
	onRamp := types.MustNewAddressFromHex("0x8dcf17f298c881A547D91ca4aA3C2AD7568C6777")
	r := NewOnRampReader(mocks.NewClient(t))
	ctx := t.Context()
	_, err := r.GetStaticConfig(ctx, nil, nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.GetDynamicConfig(ctx, nil, NewContractRequest(new(types.Address)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.GetDestChainConfig(ctx, nil, NewChainRequest(onRamp, 0))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, _, err = r.GetAllDestChainConfigs(ctx, nil, nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.GetExpectedNextMessageNumber(ctx, nil, nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.GetPoolBySourceToken(ctx, nil, NewPoolBySourceTokenRequest(onRamp, 1, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)

	_, err = DecodeOnRampGetStaticConfig([]byte{1})
	require.Error(t, err)
	_, err = DecodeGetDestChainConfig(make([]byte, 32))
	require.Error(t, err)
	_, _, err = DecodeGetAllDestChainConfigs(make([]byte, 32))
	require.Error(t, err)
	mismatch, err := abi.Pack(getAllDestChainConfigsFn.Outputs(), []any{uint64(1)}, []any{})
	require.NoError(t, err)
	_, _, err = DecodeGetAllDestChainConfigs(mismatch)
	require.ErrorContains(t, err, "1 selectors, not 0")
}
