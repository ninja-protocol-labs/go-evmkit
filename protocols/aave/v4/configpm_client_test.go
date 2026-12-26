package v4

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
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestConfigReadsSendCallAndDecode(t *testing.T) {
	config := types.MustNewAddressFromHex("0x51305839CE822a7b4b12AA7D86eA7005052d575c")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	opts := bind.NewCallOptions().WithBlock("0x1b4")

	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), user)
	require.NoError(t, err)
	boolWord, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	perms, err := abi.Pack(abi.NewTypes(abi.Bool, abi.Bool, abi.Bool), true, false, true)
	require.NoError(t, err)
	registered, err := EncodeIsSpokeRegistered(spoke)
	require.NoError(t, err)
	get, err := EncodeConfigPermissions(spoke, user, user)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(g *ConfigPositionManager) (any, error)
		want     string
	}{
		{"rescueGuardian", EncodeRescueGuardian(), addrWord, func(g *ConfigPositionManager) (any, error) {
			return g.GetRescueGuardian(t.Context(), opts, NewPositionManagerRequest(config))
		}, user.String()},
		{"isSpokeRegistered", registered, boolWord, func(g *ConfigPositionManager) (any, error) {
			return g.IsSpokeRegistered(t.Context(), opts, NewIsSpokeRegisteredRequest(config, spoke))
		}, "true"},
		{"getConfigPermissions", get, perms, func(g *ConfigPositionManager) (any, error) {
			return g.GetConfigPermissions(t.Context(), opts, NewGetConfigPermissionsRequest(config, spoke, user, user))
		}, "&{true false true}"},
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
				require.Equal(t, config.String(), call.To)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewConfigPositionManager(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestConfigReadsRejectMalformedResultAndMapErrors(t *testing.T) {
	config := types.MustNewAddressFromHex("0x51305839CE822a7b4b12AA7D86eA7005052d575c")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(3)
			g := NewConfigPositionManagerReader(c)
			ctx := t.Context()

			for name, call := range map[string]func() (any, error){
				"rescueGuardian": func() (any, error) { return g.GetRescueGuardian(ctx, nil, NewPositionManagerRequest(config)) },
				"isSpokeRegistered": func() (any, error) {
					return g.IsSpokeRegistered(ctx, nil, NewIsSpokeRegisteredRequest(config, spoke))
				},
				"getConfigPermissions": func() (any, error) {
					return g.GetConfigPermissions(ctx, nil, NewGetConfigPermissionsRequest(config, spoke, user, user))
				},
			} {
				_, err := call()
				require.ErrorContains(t, err, "aavev4: "+name+": ", name)
			}
		})
	}

	unregistered := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x94918724"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", unregistered)).Once()
	out, err := NewConfigPositionManagerReader(c).GetConfigPermissions(t.Context(), nil, NewGetConfigPermissionsRequest(config, spoke, user, user))
	require.Nil(t, out)
	require.ErrorIs(t, err, ErrSpokeNotRegistered)
	require.ErrorContains(t, err, "aavev4: getConfigPermissions: ")

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	out, err = NewConfigPositionManagerReader(c).GetConfigPermissions(t.Context(), nil, NewGetConfigPermissionsRequest(config, spoke, user, user))
	require.Nil(t, out)
	require.ErrorIs(t, err, dial)
	require.False(t, errors.Is(err, ErrUnknown))
}

func TestConfigWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	config := types.MustNewAddressFromHex("0x51305839CE822a7b4b12AA7D86eA7005052d575c")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	id := big.NewInt(7)

	setGlobal, err := EncodeSetGlobalPermission(spoke, user, true)
	require.NoError(t, err)
	setCollateral, err := EncodeSetCanSetUsingAsCollateralPermission(spoke, user, false)
	require.NoError(t, err)
	setRisk, err := EncodeSetCanUpdateUserRiskPremiumPermission(spoke, user, true)
	require.NoError(t, err)
	setDynamic, err := EncodeSetCanUpdateUserDynamicConfigPermission(spoke, user, true)
	require.NoError(t, err)
	renounceGlobal, err := EncodeRenounceGlobalPermission(spoke, user)
	require.NoError(t, err)
	renounceCollateral, err := EncodeRenounceCanUpdateUsingAsCollateralPermission(spoke, user)
	require.NoError(t, err)
	renounceRisk, err := EncodeRenounceCanUpdateUserRiskPremiumPermission(spoke, user)
	require.NoError(t, err)
	renounceDynamic, err := EncodeRenounceCanUpdateUserDynamicConfigPermission(spoke, user)
	require.NoError(t, err)
	collateral, err := EncodeSetUsingAsCollateralOnBehalfOf(spoke, id, true, user)
	require.NoError(t, err)
	risk, err := EncodeUpdateUserRiskPremiumOnBehalfOf(spoke, user)
	require.NoError(t, err)
	dynamic, err := EncodeUpdateUserDynamicConfigOnBehalfOf(spoke, user)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(g *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"setGlobalPermission", setGlobal, func(g *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SetGlobalPermission(t.Context(), opts, NewSetGlobalPermissionRequest(config, spoke, user, true))
		}},
		{"setCanSetUsingAsCollateralPermission", setCollateral, func(g *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SetCanSetUsingAsCollateralPermission(t.Context(), opts, NewSetCanSetUsingAsCollateralPermissionRequest(config, spoke, user, false))
		}},
		{"setCanUpdateUserRiskPremiumPermission", setRisk, func(g *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SetCanUpdateUserRiskPremiumPermission(t.Context(), opts, NewSetCanUpdateUserRiskPremiumPermissionRequest(config, spoke, user, true))
		}},
		{"setCanUpdateUserDynamicConfigPermission", setDynamic, func(g *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SetCanUpdateUserDynamicConfigPermission(t.Context(), opts, NewSetCanUpdateUserDynamicConfigPermissionRequest(config, spoke, user, true))
		}},
		{"renounceGlobalPermission", renounceGlobal, func(g *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.RenounceGlobalPermission(t.Context(), opts, NewRenounceGlobalPermissionRequest(config, spoke, user))
		}},
		{"renounceCanUpdateUsingAsCollateralPermission", renounceCollateral, func(g *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.RenounceCanUpdateUsingAsCollateralPermission(t.Context(), opts, NewRenounceCanUpdateUsingAsCollateralPermissionRequest(config, spoke, user))
		}},
		{"renounceCanUpdateUserRiskPremiumPermission", renounceRisk, func(g *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.RenounceCanUpdateUserRiskPremiumPermission(t.Context(), opts, NewRenounceCanUpdateUserRiskPremiumPermissionRequest(config, spoke, user))
		}},
		{"renounceCanUpdateUserDynamicConfigPermission", renounceDynamic, func(g *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.RenounceCanUpdateUserDynamicConfigPermission(t.Context(), opts, NewRenounceCanUpdateUserDynamicConfigPermissionRequest(config, spoke, user))
		}},
		{"setUsingAsCollateralOnBehalfOf", collateral, func(g *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SetUsingAsCollateralOnBehalfOf(t.Context(), opts, NewSetUsingAsCollateralOnBehalfOfRequest(config, spoke, id, true, user))
		}},
		{"updateUserRiskPremiumOnBehalfOf", risk, func(g *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.UpdateUserRiskPremiumOnBehalfOf(t.Context(), opts, NewUpdateUserRiskPremiumOnBehalfOfRequest(config, spoke, user))
		}},
		{"updateUserDynamicConfigOnBehalfOf", dynamic, func(g *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.UpdateUserDynamicConfigOnBehalfOf(t.Context(), opts, NewUpdateUserDynamicConfigOnBehalfOfRequest(config, spoke, user))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(1)).
				WithNonce(7).
				WithGasLimit(400_000).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			var raw []byte
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
				raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
				require.NoError(t, err)
				*e.Result.(*string) = core.Keccak256(raw).String()
				return nil
			}).Once()

			signed, err := tc.send(NewConfigPositionManager(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(config))
			require.Zero(t, dyn.Value.Sign())
			require.Equal(t, tc.calldata, dyn.Data)
			got, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, got.Equal(sender))
		})
	}
}

func TestConfigWritesMapEstimateRevertToSentinel(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	config := types.MustNewAddressFromHex("0x51305839CE822a7b4b12AA7D86eA7005052d575c")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	for _, tc := range []struct {
		name string
		err  *abi.Error
		send func(g *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error)
		want error
	}{
		{"set unregistered", errSpokeNotRegistered, func(g *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SetGlobalPermission(t.Context(), opts, NewSetGlobalPermissionRequest(config, spoke, user, true))
		}, ErrSpokeNotRegistered},
		{"collateral not allowed", errDelegateeNotAllowed, func(g *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SetUsingAsCollateralOnBehalfOf(t.Context(), opts, NewSetUsingAsCollateralOnBehalfOfRequest(config, spoke, big.NewInt(0), true, user))
		}, ErrDelegateeNotAllowed},
		{"risk premium not allowed", errDelegateeNotAllowed, func(g *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.UpdateUserRiskPremiumOnBehalfOf(t.Context(), opts, NewUpdateUserRiskPremiumOnBehalfOfRequest(config, spoke, user))
		}, ErrDelegateeNotAllowed},
		{"dynamic config unhealthy", errHealthFactorBelowThreshold, func(g *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.UpdateUserDynamicConfigOnBehalfOf(t.Context(), opts, NewUpdateUserDynamicConfigOnBehalfOfRequest(config, spoke, user))
		}, ErrHealthFactorBelowThreshold},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sel := tc.err.Selector()
			data := jsontext.Value(`"` + encoding.Hex.EncodePrefixed(sel[:]) + `"`)

			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(1)).
				WithNonce(7).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			c := mocks.NewClient(t)
			c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
				require.Equal(t, 1, elems.Len())
				require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
				return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: data})
			}).Once()

			signed, err := tc.send(NewConfigPositionManager(c), bind.NewTransactOptions(key, tmpl))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "aavev4: ")
			require.Nil(t, signed)
		})
	}
}

func TestConfigMethodsRejectInvalidRequestAndValueWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	config := types.MustNewAddressFromHex("0x51305839CE822a7b4b12AA7D86eA7005052d575c")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.NewAddressFromBytes(nil)
	g := NewConfigPositionManager(mocks.NewClient(t))
	ctx := t.Context()
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)
	opts := bind.NewTransactOptions(key, tmpl)
	id := big.NewInt(0)

	for name, call := range map[string]func() (any, error){
		"rescueGuardian":    func() (any, error) { return g.GetRescueGuardian(ctx, nil, nil) },
		"isSpokeRegistered": func() (any, error) { return g.IsSpokeRegistered(ctx, nil, NewIsSpokeRegisteredRequest(nil, spoke)) },
		"getConfigPermissions": func() (any, error) {
			return g.GetConfigPermissions(ctx, nil, NewGetConfigPermissionsRequest(config, spoke, nil, user))
		},
		"setGlobalPermission": func() (any, error) {
			return g.SetGlobalPermission(ctx, opts, NewSetGlobalPermissionRequest(config, spoke, zero, true))
		},
		"setCanSetUsingAsCollateralPermission": func() (any, error) {
			return g.SetCanSetUsingAsCollateralPermission(ctx, opts, NewSetCanSetUsingAsCollateralPermissionRequest(config, nil, user, true))
		},
		"setCanUpdateUserRiskPremiumPermission": func() (any, error) {
			return g.SetCanUpdateUserRiskPremiumPermission(ctx, opts, nil)
		},
		"setCanUpdateUserDynamicConfigPermission": func() (any, error) {
			return g.SetCanUpdateUserDynamicConfigPermission(ctx, opts, NewSetCanUpdateUserDynamicConfigPermissionRequest(zero, spoke, user, true))
		},
		"renounceGlobalPermission": func() (any, error) {
			return g.RenounceGlobalPermission(ctx, opts, NewRenounceGlobalPermissionRequest(config, spoke, nil))
		},
		"renounceCanUpdateUsingAsCollateralPermission": func() (any, error) {
			return g.RenounceCanUpdateUsingAsCollateralPermission(ctx, opts, NewRenounceCanUpdateUsingAsCollateralPermissionRequest(config, zero, user))
		},
		"renounceCanUpdateUserRiskPremiumPermission": func() (any, error) {
			return g.RenounceCanUpdateUserRiskPremiumPermission(ctx, opts, NewRenounceCanUpdateUserRiskPremiumPermissionRequest(nil, spoke, user))
		},
		"renounceCanUpdateUserDynamicConfigPermission": func() (any, error) {
			return g.RenounceCanUpdateUserDynamicConfigPermission(ctx, opts, nil)
		},
		"setUsingAsCollateralOnBehalfOf": func() (any, error) {
			return g.SetUsingAsCollateralOnBehalfOf(ctx, opts, NewSetUsingAsCollateralOnBehalfOfRequest(config, spoke, nil, true, user))
		},
		"updateUserRiskPremiumOnBehalfOf": func() (any, error) {
			return g.UpdateUserRiskPremiumOnBehalfOf(ctx, opts, NewUpdateUserRiskPremiumOnBehalfOfRequest(config, spoke, zero))
		},
		"updateUserDynamicConfigOnBehalfOf": func() (any, error) {
			return g.UpdateUserDynamicConfigOnBehalfOf(ctx, opts, NewUpdateUserDynamicConfigOnBehalfOfRequest(config, nil, user))
		},
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}

	signed, err := g.SetUsingAsCollateralOnBehalfOf(ctx, bind.NewTransactOptions(key, tmpl).WithValue(big.NewInt(1)), NewSetUsingAsCollateralOnBehalfOfRequest(config, spoke, id, false, user))
	require.Nil(t, signed)
	require.EqualError(t, err, "aavev4: setUsingAsCollateralOnBehalfOf: invalid request: value 1 sent to a nonpayable function")
	signed, err = g.SetGlobalPermission(ctx, bind.NewTransactOptions(key, tmpl).WithValue(big.NewInt(2)), NewSetGlobalPermissionRequest(config, spoke, user, false))
	require.Nil(t, signed)
	require.EqualError(t, err, "aavev4: setGlobalPermission: invalid request: value 2 sent to a nonpayable function")
}

func TestConfigIntentReadsSendCallAndDecode(t *testing.T) {
	config := types.MustNewAddressFromHex("0x51305839CE822a7b4b12AA7D86eA7005052d575c")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	nonce, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	hashWord, err := encoding.Hex.Decode("0x0827743ae0ea5f18b91b4e7825e1e7b0ea9c936a1dbb0759f610f64b2c8139de")
	require.NoError(t, err)
	nonceWord, err := abi.Pack(abi.NewTypes(abi.Uint256), nonce)
	require.NoError(t, err)
	nonces, err := EncodeNonces(user, big.NewInt(5))
	require.NoError(t, err)
	hashText := "0x0827743ae0ea5f18b91b4e7825e1e7b0ea9c936a1dbb0759f610f64b2c8139de"

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(x *ConfigPositionManager) (any, error)
		want     string
	}{
		{"domainSeparator", EncodeDomainSeparator(), hashWord, func(x *ConfigPositionManager) (any, error) {
			return x.GetDomainSeparator(t.Context(), opts, NewPositionManagerRequest(config))
		}, hashText},
		{"setGlobalPermissionPermitTypehash", EncodeSetGlobalPermissionPermitTypehash(), hashWord, func(x *ConfigPositionManager) (any, error) {
			return x.GetSetGlobalPermissionPermitTypehash(t.Context(), opts, NewPositionManagerRequest(config))
		}, hashText},
		{"setCanSetUsingAsCollateralPermissionPermitTypehash", EncodeSetCanSetUsingAsCollateralPermissionPermitTypehash(), hashWord, func(x *ConfigPositionManager) (any, error) {
			return x.GetSetCanSetUsingAsCollateralPermissionPermitTypehash(t.Context(), opts, NewPositionManagerRequest(config))
		}, hashText},
		{"setCanUpdateUserRiskPremiumPermissionPermitTypehash", EncodeSetCanUpdateUserRiskPremiumPermissionPermitTypehash(), hashWord, func(x *ConfigPositionManager) (any, error) {
			return x.GetSetCanUpdateUserRiskPremiumPermissionPermitTypehash(t.Context(), opts, NewPositionManagerRequest(config))
		}, hashText},
		{"setCanUpdateUserDynamicConfigPermissionPermitTypehash", EncodeSetCanUpdateUserDynamicConfigPermissionPermitTypehash(), hashWord, func(x *ConfigPositionManager) (any, error) {
			return x.GetSetCanUpdateUserDynamicConfigPermissionPermitTypehash(t.Context(), opts, NewPositionManagerRequest(config))
		}, hashText},
		{"nonces", nonces, nonceWord, func(x *ConfigPositionManager) (any, error) {
			return x.GetNonces(t.Context(), opts, NewKeyedNonceRequest(config, user, big.NewInt(5)))
		}, "92233720368547758083"},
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
				require.Equal(t, config.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewConfigPositionManager(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x01"
		return nil
	}).Times(6)
	x := NewConfigPositionManager(c)
	_, err = x.GetDomainSeparator(t.Context(), nil, NewPositionManagerRequest(config))
	require.ErrorContains(t, err, "aavev4: domainSeparator: ")
	_, err = x.GetSetGlobalPermissionPermitTypehash(t.Context(), nil, NewPositionManagerRequest(config))
	require.ErrorContains(t, err, "aavev4: setGlobalPermissionPermitTypehash: ")
	_, err = x.GetSetCanSetUsingAsCollateralPermissionPermitTypehash(t.Context(), nil, NewPositionManagerRequest(config))
	require.ErrorContains(t, err, "aavev4: setCanSetUsingAsCollateralPermissionPermitTypehash: ")
	_, err = x.GetSetCanUpdateUserRiskPremiumPermissionPermitTypehash(t.Context(), nil, NewPositionManagerRequest(config))
	require.ErrorContains(t, err, "aavev4: setCanUpdateUserRiskPremiumPermissionPermitTypehash: ")
	_, err = x.GetSetCanUpdateUserDynamicConfigPermissionPermitTypehash(t.Context(), nil, NewPositionManagerRequest(config))
	require.ErrorContains(t, err, "aavev4: setCanUpdateUserDynamicConfigPermissionPermitTypehash: ")
	_, err = x.GetNonces(t.Context(), nil, NewKeyedNonceRequest(config, user, big.NewInt(5)))
	require.ErrorContains(t, err, "aavev4: nonces: ")

	sel := errInvalidAccountNonce.Selector()
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(sel[:]) + `"`)})).Once()
	_, err = NewConfigPositionManager(c).GetNonces(t.Context(), nil, NewKeyedNonceRequest(config, user, big.NewInt(5)))
	require.ErrorIs(t, err, ErrInvalidAccountNonce)

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	_, err = NewConfigPositionManager(c).GetDomainSeparator(t.Context(), nil, NewPositionManagerRequest(config))
	require.ErrorIs(t, err, dial)
}

func TestConfigIntentWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	config := types.MustNewAddressFromHex("0x51305839CE822a7b4b12AA7D86eA7005052d575c")
	spoke := types.MustNewAddressFromHex("0x435272CefF93a1E657E8ABfdf0A13e95900A3a56")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	spender := types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F")
	nonce, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	deadline := big.NewInt(1_800_000_000)
	sig := []byte{0xab, 0xcd}
	calldata0, err := EncodeSetGlobalPermissionWithSig(NewSetGlobalPermissionPermit(spoke, user, spender, true, nonce, deadline), sig)
	require.NoError(t, err)
	calldata1, err := EncodeSetCanSetUsingAsCollateralPermissionWithSig(NewSetCanSetUsingAsCollateralPermissionPermit(spoke, user, spender, true, nonce, deadline), sig)
	require.NoError(t, err)
	calldata2, err := EncodeSetCanUpdateUserRiskPremiumPermissionWithSig(NewSetCanUpdateUserRiskPremiumPermissionPermit(spoke, user, spender, true, nonce, deadline), sig)
	require.NoError(t, err)
	calldata3, err := EncodeSetCanUpdateUserDynamicConfigPermissionWithSig(NewSetCanUpdateUserDynamicConfigPermissionPermit(spoke, user, spender, true, nonce, deadline), sig)
	require.NoError(t, err)
	calldata4, err := EncodeUseNonce(big.NewInt(5))
	require.NoError(t, err)
	calldata5, err := EncodeSetSelfAsUserPositionManagerWithSig(spoke, user, true, nonce, deadline, sig)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(x *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"setGlobalPermissionWithSig", calldata0, func(x *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return x.SetGlobalPermissionWithSig(t.Context(), opts, NewSetGlobalPermissionWithSigRequest(config, NewSetGlobalPermissionPermit(spoke, user, spender, true, nonce, deadline), sig))
		}},
		{"setCanSetUsingAsCollateralPermissionWithSig", calldata1, func(x *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return x.SetCanSetUsingAsCollateralPermissionWithSig(t.Context(), opts, NewSetCanSetUsingAsCollateralPermissionWithSigRequest(config, NewSetCanSetUsingAsCollateralPermissionPermit(spoke, user, spender, true, nonce, deadline), sig))
		}},
		{"setCanUpdateUserRiskPremiumPermissionWithSig", calldata2, func(x *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return x.SetCanUpdateUserRiskPremiumPermissionWithSig(t.Context(), opts, NewSetCanUpdateUserRiskPremiumPermissionWithSigRequest(config, NewSetCanUpdateUserRiskPremiumPermissionPermit(spoke, user, spender, true, nonce, deadline), sig))
		}},
		{"setCanUpdateUserDynamicConfigPermissionWithSig", calldata3, func(x *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return x.SetCanUpdateUserDynamicConfigPermissionWithSig(t.Context(), opts, NewSetCanUpdateUserDynamicConfigPermissionWithSigRequest(config, NewSetCanUpdateUserDynamicConfigPermissionPermit(spoke, user, spender, true, nonce, deadline), sig))
		}},
		{"useNonce", calldata4, func(x *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return x.UseNonce(t.Context(), opts, NewUseNonceRequest(config, big.NewInt(5)))
		}},
		{"setSelfAsUserPositionManagerWithSig", calldata5, func(x *ConfigPositionManager, opts *bind.TransactOptions) (core.Transaction, error) {
			return x.SetSelfAsUserPositionManagerWithSig(t.Context(), opts, NewSetSelfAsUserPositionManagerWithSigRequest(config, spoke, user, true, nonce, deadline, sig))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(1)).
				WithNonce(7).
				WithGasLimit(400_000).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			var raw []byte
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
				raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
				require.NoError(t, err)
				*e.Result.(*string) = core.Keccak256(raw).String()
				return nil
			}).Once()

			signed, err := tc.send(NewConfigPositionManager(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(config))
			require.Zero(t, dyn.Value.Sign())
			require.Equal(t, tc.calldata, dyn.Data)
			got, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, got.Equal(sender))
		})
	}
}

func TestConfigIntentMethodsRejectInvalidRequestAndValueWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	config := types.MustNewAddressFromHex("0x51305839CE822a7b4b12AA7D86eA7005052d575c")
	spoke := types.MustNewAddressFromHex("0x435272CefF93a1E657E8ABfdf0A13e95900A3a56")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	spender := types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F")
	sig := []byte{0xab, 0xcd}
	x := NewConfigPositionManager(mocks.NewClient(t))
	ctx := t.Context()
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	one := big.NewInt(1)

	for name, call := range map[string]func() (any, error){
		"setGlobalPermissionWithSig": func() (any, error) {
			return x.SetGlobalPermissionWithSig(ctx, opts, NewSetGlobalPermissionWithSigRequest(config, nil, sig))
		},
		"setCanSetUsingAsCollateralPermissionWithSig": func() (any, error) {
			return x.SetCanSetUsingAsCollateralPermissionWithSig(ctx, opts, NewSetCanSetUsingAsCollateralPermissionWithSigRequest(config, NewSetCanSetUsingAsCollateralPermissionPermit(spoke, nil, spender, true, one, one), sig))
		},
		"setCanUpdateUserRiskPremiumPermissionWithSig": func() (any, error) {
			return x.SetCanUpdateUserRiskPremiumPermissionWithSig(ctx, opts, NewSetCanUpdateUserRiskPremiumPermissionWithSigRequest(nil, NewSetCanUpdateUserRiskPremiumPermissionPermit(spoke, user, spender, true, one, one), sig))
		},
		"setCanUpdateUserDynamicConfigPermissionWithSig": func() (any, error) {
			return x.SetCanUpdateUserDynamicConfigPermissionWithSig(ctx, opts, NewSetCanUpdateUserDynamicConfigPermissionWithSigRequest(config, NewSetCanUpdateUserDynamicConfigPermissionPermit(spoke, user, spender, true, one, nil), sig))
		},
		"domainSeparator": func() (any, error) {
			return x.GetDomainSeparator(ctx, nil, nil)
		},
		"nonces": func() (any, error) {
			return x.GetNonces(ctx, nil, NewKeyedNonceRequest(config, user, new(big.Int).Lsh(one, 192)))
		},
		"setGlobalPermissionPermitTypehash": func() (any, error) {
			return x.GetSetGlobalPermissionPermitTypehash(ctx, nil, nil)
		},
		"setCanSetUsingAsCollateralPermissionPermitTypehash": func() (any, error) {
			return x.GetSetCanSetUsingAsCollateralPermissionPermitTypehash(ctx, nil, nil)
		},
		"setCanUpdateUserRiskPremiumPermissionPermitTypehash": func() (any, error) {
			return x.GetSetCanUpdateUserRiskPremiumPermissionPermitTypehash(ctx, nil, nil)
		},
		"setCanUpdateUserDynamicConfigPermissionPermitTypehash": func() (any, error) {
			return x.GetSetCanUpdateUserDynamicConfigPermissionPermitTypehash(ctx, nil, nil)
		},
		"useNonce": func() (any, error) {
			return x.UseNonce(ctx, opts, NewUseNonceRequest(config, big.NewInt(-1)))
		},
		"setSelfAsUserPositionManagerWithSig": func() (any, error) {
			return x.SetSelfAsUserPositionManagerWithSig(ctx, opts, NewSetSelfAsUserPositionManagerWithSigRequest(config, nil, user, true, one, one, sig))
		},
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}

	opts = opts.WithValue(one)
	for name, send := range map[string]func() (any, error){
		"setGlobalPermissionWithSig": func() (any, error) {
			return x.SetGlobalPermissionWithSig(ctx, opts, NewSetGlobalPermissionWithSigRequest(config, NewSetGlobalPermissionPermit(spoke, user, spender, false, one, one), sig))
		},
		"setCanSetUsingAsCollateralPermissionWithSig": func() (any, error) {
			return x.SetCanSetUsingAsCollateralPermissionWithSig(ctx, opts, NewSetCanSetUsingAsCollateralPermissionWithSigRequest(config, NewSetCanSetUsingAsCollateralPermissionPermit(spoke, user, spender, false, one, one), sig))
		},
		"setCanUpdateUserRiskPremiumPermissionWithSig": func() (any, error) {
			return x.SetCanUpdateUserRiskPremiumPermissionWithSig(ctx, opts, NewSetCanUpdateUserRiskPremiumPermissionWithSigRequest(config, NewSetCanUpdateUserRiskPremiumPermissionPermit(spoke, user, spender, false, one, one), sig))
		},
		"setCanUpdateUserDynamicConfigPermissionWithSig": func() (any, error) {
			return x.SetCanUpdateUserDynamicConfigPermissionWithSig(ctx, opts, NewSetCanUpdateUserDynamicConfigPermissionWithSigRequest(config, NewSetCanUpdateUserDynamicConfigPermissionPermit(spoke, user, spender, false, one, one), sig))
		},
		"useNonce": func() (any, error) {
			return x.UseNonce(ctx, opts, NewUseNonceRequest(config, one))
		},
		"setSelfAsUserPositionManagerWithSig": func() (any, error) {
			return x.SetSelfAsUserPositionManagerWithSig(ctx, opts, NewSetSelfAsUserPositionManagerWithSigRequest(config, spoke, user, true, one, one, sig))
		},
	} {
		_, err := send()
		require.EqualError(t, err, "aavev4: "+name+": invalid request: value 1 sent to a nonpayable function", name)
	}
}
