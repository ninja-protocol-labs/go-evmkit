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

func TestTokenAdminRegistryReadsDecode(t *testing.T) {
	registry := types.MustNewAddressFromHex("0x95F29FEE11c5C55d26cCcf1DB6772DE953B37B82")
	token := types.MustNewAddressFromHex("0xFd57b4ddBf88a4e07fF4e34C487b99af2Fe82a05")
	pool := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")

	single, err := abi.Pack(getPoolFn.Outputs(), pool)
	require.NoError(t, err)
	many, err := abi.Pack(getPoolsFn.Outputs(), []any{pool, new(types.Address)})
	require.NoError(t, err)
	cfg, err := abi.Pack(getTokenConfigFn.Outputs(), []any{registry, new(types.Address), pool})
	require.NoError(t, err)
	tokens, err := abi.Pack(getAllConfiguredTokensFn.Outputs(), []any{token})
	require.NoError(t, err)
	yes, err := abi.Pack(isAdministratorFn.Outputs(), true)
	require.NoError(t, err)
	tv, err := abi.Pack(typeAndVersionFn.Outputs(), "TokenAdminRegistry 1.5.0")
	require.NoError(t, err)
	page, err := EncodeGetAllConfiguredTokens(10, 20)
	require.NoError(t, err)
	results := [][]byte{single, many, cfg, tokens, yes, tv}
	n := 0
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, registry.String(), call.To)
		if n == 3 {
			require.Equal(t, encoding.Hex.EncodePrefixed(page), call.Data)
		}
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(results[n])
		n++
		return nil
	}).Times(6)
	r := NewTokenAdminRegistry(c)
	ctx := t.Context()

	p, err := r.GetPool(ctx, nil, NewTokenRequest(registry, token))
	require.NoError(t, err)
	require.True(t, p.Equal(pool))
	ps, err := r.GetPools(ctx, nil, NewTokensRequest(registry, []types.Address{*token, *pool}))
	require.NoError(t, err)
	require.Len(t, ps, 2)
	require.True(t, (&ps[1]).IsZero())
	tc, err := r.GetTokenConfig(ctx, nil, NewTokenRequest(registry, token))
	require.NoError(t, err)
	require.True(t, tc.Administrator.Equal(registry))
	require.True(t, tc.PendingAdministrator.IsZero())
	require.True(t, tc.TokenPool.Equal(pool))
	all, err := r.GetAllConfiguredTokens(ctx, nil, NewConfiguredTokensRequest(registry, 10, 20))
	require.NoError(t, err)
	require.Len(t, all, 1)
	admin, err := r.IsAdministrator(ctx, nil, NewIsAdministratorRequest(registry, token, registry))
	require.NoError(t, err)
	require.True(t, admin)
	version, err := r.TypeAndVersion(ctx, nil, NewContractRequest(registry))
	require.NoError(t, err)
	require.Equal(t, "TokenAdminRegistry 1.5.0", version)
}

func TestTokenAdminRegistryRejectsInvalid(t *testing.T) {
	registry := types.MustNewAddressFromHex("0x95F29FEE11c5C55d26cCcf1DB6772DE953B37B82")
	r := NewTokenAdminRegistryReader(mocks.NewClient(t))
	ctx := t.Context()
	_, err := r.GetAllConfiguredTokens(ctx, nil, NewConfiguredTokensRequest(registry, 0, 0))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.IsAdministrator(ctx, nil, NewIsAdministratorRequest(registry, registry, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.GetPools(ctx, nil, NewTokensRequest(nil, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = DecodeGetTokenConfig([]byte{1})
	require.Error(t, err)
	_, err = DecodeAddresses([]byte{1})
	require.Error(t, err)
}
