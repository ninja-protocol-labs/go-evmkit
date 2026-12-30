package lido

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestWstETHRequestValidate(t *testing.T) {
	wsteth := types.MustNewAddressFromHex("0x7f39C581F595B53c5cb19bD0b3f8dA6c935E2Ca0")

	require.Equal(t, &WstETHRequest{Contract: wsteth}, NewWstETHRequest(wsteth))

	for _, tc := range []struct {
		req  *WstETHRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&WstETHRequest{}, "invalid request: contract is nil"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewWstETHRequest(wsteth).Validate())
}

func TestWrapRequestValidate(t *testing.T) {
	wsteth := types.MustNewAddressFromHex("0x7f39C581F595B53c5cb19bD0b3f8dA6c935E2Ca0")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	require.Equal(t, &WrapRequest{Contract: wsteth, Amount: big.NewInt(4)}, NewWrapRequest(wsteth, big.NewInt(4)))

	for _, tc := range []struct {
		req  *WrapRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&WrapRequest{}, "invalid request: contract is nil"},
		{NewWrapRequest(types.ZeroAddress(), big.NewInt(4)), "invalid request: contract is the zero address"},
		{NewWrapRequest(wsteth, nil), "invalid request: amount is nil"},
		{NewWrapRequest(wsteth, big.NewInt(-1)), "invalid request: amount is out of uint256 range"},
		{NewWrapRequest(wsteth, new(big.Int).Lsh(big.NewInt(1), 256)), "invalid request: amount is out of uint256 range"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewWrapRequest(wsteth, big.NewInt(0)).Validate())
	require.NoError(t, NewWrapRequest(wsteth, maxUint256).Validate())
}

func TestUnwrapRequestValidate(t *testing.T) {
	wsteth := types.MustNewAddressFromHex("0x7f39C581F595B53c5cb19bD0b3f8dA6c935E2Ca0")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	require.Equal(t, &UnwrapRequest{Contract: wsteth, Amount: big.NewInt(4)}, NewUnwrapRequest(wsteth, big.NewInt(4)))

	for _, tc := range []struct {
		req  *UnwrapRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&UnwrapRequest{}, "invalid request: contract is nil"},
		{NewUnwrapRequest(types.ZeroAddress(), big.NewInt(4)), "invalid request: contract is the zero address"},
		{NewUnwrapRequest(wsteth, nil), "invalid request: amount is nil"},
		{NewUnwrapRequest(wsteth, big.NewInt(-1)), "invalid request: amount is out of uint256 range"},
		{NewUnwrapRequest(wsteth, new(big.Int).Lsh(big.NewInt(1), 256)), "invalid request: amount is out of uint256 range"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewUnwrapRequest(wsteth, big.NewInt(0)).Validate())
	require.NoError(t, NewUnwrapRequest(wsteth, maxUint256).Validate())
}
