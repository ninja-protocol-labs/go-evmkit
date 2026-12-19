package v3

import (
	"context"
	"fmt"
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

func TestPoolMathReadsSendCallAndDecode(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")

	index, ok := new(big.Int).SetString("1586238720929560496606578020", 10)
	require.True(t, ok)
	indexWord, err := abi.Pack(abi.NewTypes(abi.Uint256), index)
	require.NoError(t, err)
	revWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(10))
	require.NoError(t, err)
	incomeData, err := EncodeGetReserveNormalizedIncome(weth)
	require.NoError(t, err)
	debtData, err := EncodeGetReserveNormalizedVariableDebt(weth)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(p *Pool) (any, error)
		want     string
	}{
		{"getReserveNormalizedIncome", incomeData, indexWord, func(p *Pool) (any, error) {
			return p.GetReserveNormalizedIncome(t.Context(), opts, NewGetReserveNormalizedIncomeRequest(pool, weth))
		}, index.String()},
		{"getReserveNormalizedVariableDebt", debtData, indexWord, func(p *Pool) (any, error) {
			return p.GetReserveNormalizedVariableDebt(t.Context(), opts, NewGetReserveNormalizedVariableDebtRequest(pool, weth))
		}, index.String()},
		{"poolRevision", EncodePoolRevision(), revWord, func(p *Pool) (any, error) {
			return p.GetRevision(t.Context(), opts, NewGetRevisionRequest(pool))
		}, "10"},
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
				require.Equal(t, pool.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewPool(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestPoolMathReadsRejectInvalidRequestWithoutRPC(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	p := NewPoolReader(mocks.NewClient(t))
	ctx := t.Context()

	var nilIncome *GetReserveNormalizedIncomeRequest
	var nilDebt *GetReserveNormalizedVariableDebtRequest
	var nilRevision *GetRevisionRequest
	for _, tc := range []struct {
		name string
		call func() error
		want string
	}{
		{"getReserveNormalizedIncome", func() error { _, err := p.GetReserveNormalizedIncome(ctx, nil, nilIncome); return err }, "request is nil"},
		{"getReserveNormalizedIncome", func() error {
			_, err := p.GetReserveNormalizedIncome(ctx, nil, NewGetReserveNormalizedIncomeRequest(nil, pool))
			return err
		}, "contract is nil"},
		{"getReserveNormalizedIncome", func() error {
			_, err := p.GetReserveNormalizedIncome(ctx, nil, NewGetReserveNormalizedIncomeRequest(pool, nil))
			return err
		}, "asset is nil"},
		{"getReserveNormalizedVariableDebt", func() error {
			_, err := p.GetReserveNormalizedVariableDebt(ctx, nil, nilDebt)
			return err
		}, "request is nil"},
		{"getReserveNormalizedVariableDebt", func() error {
			_, err := p.GetReserveNormalizedVariableDebt(ctx, nil, NewGetReserveNormalizedVariableDebtRequest(nil, pool))
			return err
		}, "contract is nil"},
		{"getReserveNormalizedVariableDebt", func() error {
			_, err := p.GetReserveNormalizedVariableDebt(ctx, nil, NewGetReserveNormalizedVariableDebtRequest(pool, nil))
			return err
		}, "asset is nil"},
		{"poolRevision", func() error { _, err := p.GetRevision(ctx, nil, nilRevision); return err }, "request is nil"},
		{"poolRevision", func() error { _, err := p.GetRevision(ctx, nil, NewGetRevisionRequest(nil)); return err }, "contract is nil"},
	} {
		err := tc.call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, err, "aavev3: "+tc.name+": invalid request: "+tc.want)
	}
}
