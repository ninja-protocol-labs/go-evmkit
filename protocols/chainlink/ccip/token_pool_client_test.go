package ccip

import (
	"context"
	"math/big"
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

func TestTokenPoolReadsDecode(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	token := types.MustNewAddressFromHex("0xFd57b4ddBf88a4e07fF4e34C487b99af2Fe82a05")
	remote, err := EncodeEVMAddress(token)
	require.NoError(t, err)
	bucket := []any{big.NewInt(100), uint32(7), true, big.NewInt(1000), big.NewInt(3)}
	off := []any{big.NewInt(0), uint32(0), false, big.NewInt(0), big.NewInt(0)}

	tv, err := abi.Pack(typeAndVersionFn.Outputs(), "BurnMintTokenPool 2.0.0")
	require.NoError(t, err)
	addr, err := abi.Pack(getTokenFn.Outputs(), token)
	require.NoError(t, err)
	dec, err := abi.Pack(getTokenDecimalsFn.Outputs(), uint8(18))
	require.NoError(t, err)
	yes, err := abi.Pack(isSupportedTokenFn.Outputs(), true)
	require.NoError(t, err)
	chains, err := abi.Pack(getSupportedChainsFn.Outputs(), []any{uint64(1), uint64(2)})
	require.NoError(t, err)
	remoteToken, err := abi.Pack(getRemoteTokenFn.Outputs(), remote)
	require.NoError(t, err)
	pools, err := abi.Pack(getRemotePoolsFn.Outputs(), []any{remote})
	require.NoError(t, err)
	finality, err := abi.Pack(getAllowedFinalityConfigFn.Outputs(), []byte{0, 1, 0, 0})
	require.NoError(t, err)
	limits, err := abi.Pack(getCurrentRateLimiterStateFn.Outputs(), bucket, off)
	require.NoError(t, err)
	single, err := abi.Pack(getCurrentOutboundRateLimiterStateFn.Outputs(), bucket)
	require.NoError(t, err)
	fee, err := abi.Pack(getTokenTransferFeeConfigFn.Outputs(), []any{uint32(1), uint32(2), uint32(3), uint32(4), uint16(5), uint16(6), true})
	require.NoError(t, err)
	results := [][]byte{tv, addr, dec, yes, yes, chains, remoteToken, pools, finality, limits, single, single, fee}
	n := 0
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, pool.String(), e.Params.([]any)[0].(*rpc.CallArgs).To)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(results[n])
		n++
		return nil
	}).Times(13)
	r := NewTokenPool(c)
	ctx := t.Context()

	version, err := r.TypeAndVersion(ctx, nil, NewContractRequest(pool))
	require.NoError(t, err)
	require.Equal(t, "BurnMintTokenPool 2.0.0", version)
	got, err := r.GetToken(ctx, nil, NewContractRequest(pool))
	require.NoError(t, err)
	require.True(t, got.Equal(token))
	decimals, err := r.GetTokenDecimals(ctx, nil, NewContractRequest(pool))
	require.NoError(t, err)
	require.Equal(t, uint8(18), decimals)
	ok, err := r.IsSupportedToken(ctx, nil, NewTokenRequest(pool, token))
	require.NoError(t, err)
	require.True(t, ok)
	ok, err = r.IsSupportedChain(ctx, nil, NewChainRequest(pool, 1))
	require.NoError(t, err)
	require.True(t, ok)
	selectors, err := r.GetSupportedChains(ctx, nil, NewContractRequest(pool))
	require.NoError(t, err)
	require.Equal(t, []uint64{1, 2}, selectors)
	rt, err := r.GetRemoteToken(ctx, nil, NewChainRequest(pool, 1))
	require.NoError(t, err)
	require.Equal(t, remote, rt)
	rp, err := r.GetRemotePools(ctx, nil, NewChainRequest(pool, 1))
	require.NoError(t, err)
	require.Equal(t, [][]byte{remote}, rp)
	f, err := r.GetAllowedFinalityConfig(ctx, nil, NewContractRequest(pool))
	require.NoError(t, err)
	require.Equal(t, FinalityWaitForSafe(), f)
	state, err := r.GetCurrentRateLimiterState(ctx, nil, NewRateLimiterStateRequest(pool, 1, false))
	require.NoError(t, err)
	require.Equal(t, "100", state.Outbound.Tokens.String())
	require.Equal(t, uint32(7), state.Outbound.LastUpdated)
	require.True(t, state.Outbound.IsEnabled)
	require.Equal(t, "1000", state.Outbound.Capacity.String())
	require.Equal(t, "3", state.Outbound.Rate.String())
	require.False(t, state.Inbound.IsEnabled)
	out, err := r.GetCurrentOutboundRateLimiterState(ctx, nil, NewChainRequest(pool, 1))
	require.NoError(t, err)
	require.Equal(t, "1000", out.Capacity.String())
	in, err := r.GetCurrentInboundRateLimiterState(ctx, nil, NewChainRequest(pool, 1))
	require.NoError(t, err)
	require.True(t, in.IsEnabled)
	cfg, err := r.GetTokenTransferFeeConfig(ctx, nil, NewTokenTransferFeeConfigRequest(pool, token, 1, FinalityWaitForFinality(), nil))
	require.NoError(t, err)
	require.Equal(t, TokenTransferFeeConfig{DestGasOverhead: 1, DestBytesOverhead: 2, FinalityFeeUSDCents: 3, FastFinalityFeeUSDCents: 4, FinalityTransferFeeBps: 5, FastFinalityTransferFeeBps: 6, IsEnabled: true}, *cfg)
}

func TestTokenPoolRejectsInvalid(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	r := NewTokenPoolReader(mocks.NewClient(t))
	ctx := t.Context()
	_, err := r.IsSupportedToken(ctx, nil, NewTokenRequest(pool, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.GetCurrentRateLimiterState(ctx, nil, NewRateLimiterStateRequest(pool, 0, false))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.GetTokenTransferFeeConfig(ctx, nil, NewTokenTransferFeeConfigRequest(pool, pool, 0, FinalityWaitForFinality(), nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.GetTokenTransferFeeConfig(ctx, nil, NewTokenTransferFeeConfigRequest(pool, nil, 1, FinalityWaitForFinality(), nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = DecodeGetCurrentRateLimiterState(make([]byte, 64))
	require.Error(t, err)
	_, err = DecodeTokenBucket([]byte{1})
	require.Error(t, err)
	_, err = DecodeGetTokenTransferFeeConfig([]byte{1})
	require.Error(t, err)
	_, err = DecodeGetAllowedFinalityConfig([]byte{1})
	require.Error(t, err)
	_, err = DecodeGetSupportedChains([]byte{1})
	require.Error(t, err)
	_, err = DecodeGetRemotePools([]byte{1})
	require.Error(t, err)
}
