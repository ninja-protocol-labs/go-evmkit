package v3

import (
	"context"
	"encoding/json/jsontext"
	"errors"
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

func TestPoolConfigurationReadsSendCallAndDecode(t *testing.T) {
	pool := types.MustNewAddressFromHex("0xA238Dd80C259a72e81d7e4664a9801593F98d1c5")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")

	confWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(0x0100_0000_0000_1f72))
	require.NoError(t, err)
	userWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(0b1001))
	require.NoError(t, err)
	emodeWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1))
	require.NoError(t, err)
	confData, err := EncodeGetConfiguration(weth)
	require.NoError(t, err)
	userData, err := EncodeGetUserConfiguration(user)
	require.NoError(t, err)
	emodeData, err := EncodeGetUserEMode(user)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(p *Pool) (any, error)
		want     string
	}{
		{"getConfiguration", confData, confWord, func(p *Pool) (any, error) {
			c, err := p.GetConfiguration(t.Context(), opts, NewGetConfigurationRequest(pool, weth))
			if err != nil {
				return nil, err
			}
			return fmt.Sprint(c.LTV(), c.IsActive()), nil
		}, "8050 true"},
		{"getUserConfiguration", userData, userWord, func(p *Pool) (any, error) {
			u, err := p.GetUserConfiguration(t.Context(), opts, NewGetUserConfigurationRequest(pool, user))
			if err != nil {
				return nil, err
			}
			return fmt.Sprint(u.BorrowedReserveIDs(), u.CollateralReserveIDs()), nil
		}, "[0] [1]"},
		{"getUserEMode", emodeData, emodeWord, func(p *Pool) (any, error) {
			return p.GetUserEMode(t.Context(), opts, NewGetUserEModeRequest(pool, user))
		}, "1"},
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

func TestPoolConfigurationReadsRejectInvalidRequestWithoutRPC(t *testing.T) {
	pool := types.MustNewAddressFromHex("0xA238Dd80C259a72e81d7e4664a9801593F98d1c5")
	p := NewPoolReader(mocks.NewClient(t))
	ctx := t.Context()

	var nilConf *GetConfigurationRequest
	var nilUser *GetUserConfigurationRequest
	var nilEMode *GetUserEModeRequest
	for _, tc := range []struct {
		name string
		call func() error
		want string
	}{
		{"getConfiguration", func() error { _, err := p.GetConfiguration(ctx, nil, nilConf); return err }, "request is nil"},
		{"getConfiguration", func() error {
			_, err := p.GetConfiguration(ctx, nil, NewGetConfigurationRequest(nil, pool))
			return err
		}, "contract is nil"},
		{"getConfiguration", func() error {
			_, err := p.GetConfiguration(ctx, nil, NewGetConfigurationRequest(pool, nil))
			return err
		}, "asset is nil"},
		{"getUserConfiguration", func() error { _, err := p.GetUserConfiguration(ctx, nil, nilUser); return err }, "request is nil"},
		{"getUserConfiguration", func() error {
			_, err := p.GetUserConfiguration(ctx, nil, NewGetUserConfigurationRequest(nil, pool))
			return err
		}, "contract is nil"},
		{"getUserConfiguration", func() error {
			_, err := p.GetUserConfiguration(ctx, nil, NewGetUserConfigurationRequest(pool, nil))
			return err
		}, "user is nil"},
		{"getUserEMode", func() error { _, err := p.GetUserEMode(ctx, nil, nilEMode); return err }, "request is nil"},
		{"getUserEMode", func() error { _, err := p.GetUserEMode(ctx, nil, NewGetUserEModeRequest(nil, pool)); return err }, "contract is nil"},
		{"getUserEMode", func() error { _, err := p.GetUserEMode(ctx, nil, NewGetUserEModeRequest(pool, nil)); return err }, "user is nil"},
	} {
		err := tc.call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, err, "aavev3: "+tc.name+": invalid request: "+tc.want)
	}
}

func TestPoolConfigurationReadsRejectMalformedResult(t *testing.T) {
	pool := types.MustNewAddressFromHex("0xA238Dd80C259a72e81d7e4664a9801593F98d1c5")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	wide, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(256))
	require.NoError(t, err)

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex", encoding.Hex.EncodePrefixed(wide)} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Maybe()
			p := NewPoolReader(c)

			category, err := p.GetUserEMode(t.Context(), nil, NewGetUserEModeRequest(pool, weth))
			require.Nil(t, category)
			require.ErrorContains(t, err, "aavev3: getUserEMode: ")
			if len(result) == 66 {
				return
			}
			conf, err := p.GetConfiguration(t.Context(), nil, NewGetConfigurationRequest(pool, weth))
			require.Nil(t, conf)
			require.ErrorContains(t, err, "aavev3: getConfiguration: ")
			user, err := p.GetUserConfiguration(t.Context(), nil, NewGetUserConfigurationRequest(pool, weth))
			require.Nil(t, user)
			require.ErrorContains(t, err, "aavev3: getUserConfiguration: ")
		})
	}
}

func TestPoolConfigurationReadsKeepRevertAndTransportErrors(t *testing.T) {
	pool := types.MustNewAddressFromHex("0xA238Dd80C259a72e81d7e4664a9801593F98d1c5")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")

	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", revert)).Once()
	conf, err := NewPoolReader(c).GetConfiguration(t.Context(), nil, NewGetConfigurationRequest(pool, weth))
	require.Nil(t, conf)
	require.ErrorIs(t, err, ErrUnknown)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	user, err := NewPoolReader(c).GetUserConfiguration(t.Context(), nil, NewGetUserConfigurationRequest(pool, weth))
	require.Nil(t, user)
	require.ErrorIs(t, err, dial)
	require.False(t, errors.Is(err, ErrUnknown))
}
