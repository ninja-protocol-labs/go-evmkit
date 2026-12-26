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

func TestSignatureGatewayReadsSendCallAndDecode(t *testing.T) {
	gateway := types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	id := big.NewInt(7)
	amount := big.NewInt(2_000)
	nonce, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	deadline := big.NewInt(1_800_000_000)
	sig := []byte{0xab, 0xcd}

	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), user)
	require.NoError(t, err)
	boolWord, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	hashWord, err := encoding.Hex.Decode("0x3c7baa1c06681d0d29e1d7e37e76ff96a7edf56825668b110f5ead519af9c44b")
	require.NoError(t, err)
	nonceWord, err := abi.Pack(abi.NewTypes(abi.Uint256), nonce)
	require.NoError(t, err)
	pair, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(1_990), amount)
	require.NoError(t, err)
	registered, err := EncodeIsSpokeRegistered(spoke)
	require.NoError(t, err)
	nonces, err := EncodeNonces(user, big.NewInt(5))
	require.NoError(t, err)
	supply, err := EncodeSupplyWithSig(NewSupplyIntent(spoke, id, amount, user, nonce, deadline), sig)
	require.NoError(t, err)
	withdraw, err := EncodeWithdrawWithSig(NewWithdrawIntent(spoke, id, amount, user, nonce, deadline), sig)
	require.NoError(t, err)
	borrow, err := EncodeBorrowWithSig(NewBorrowIntent(spoke, id, amount, user, nonce, deadline), sig)
	require.NoError(t, err)
	repay, err := EncodeRepayWithSig(NewRepayIntent(spoke, id, amount, user, nonce, deadline), sig)
	require.NoError(t, err)
	hashText := "0x3c7baa1c06681d0d29e1d7e37e76ff96a7edf56825668b110f5ead519af9c44b"

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(g *SignatureGateway) (any, error)
		want     string
	}{
		{"rescueGuardian", EncodeRescueGuardian(), addrWord, func(g *SignatureGateway) (any, error) {
			return g.GetRescueGuardian(t.Context(), opts, NewPositionManagerRequest(gateway))
		}, user.String()},
		{"isSpokeRegistered", registered, boolWord, func(g *SignatureGateway) (any, error) {
			return g.IsSpokeRegistered(t.Context(), opts, NewIsSpokeRegisteredRequest(gateway, spoke))
		}, "true"},
		{"domainSeparator", EncodeDomainSeparator(), hashWord, func(g *SignatureGateway) (any, error) {
			return g.GetDomainSeparator(t.Context(), opts, NewPositionManagerRequest(gateway))
		}, hashText},
		{"supplyTypehash", EncodeSupplyTypehash(), hashWord, func(g *SignatureGateway) (any, error) {
			return g.GetSupplyTypehash(t.Context(), opts, NewPositionManagerRequest(gateway))
		}, hashText},
		{"withdrawTypehash", EncodeWithdrawTypehash(), hashWord, func(g *SignatureGateway) (any, error) {
			return g.GetWithdrawTypehash(t.Context(), opts, NewPositionManagerRequest(gateway))
		}, hashText},
		{"borrowTypehash", EncodeBorrowTypehash(), hashWord, func(g *SignatureGateway) (any, error) {
			return g.GetBorrowTypehash(t.Context(), opts, NewPositionManagerRequest(gateway))
		}, hashText},
		{"repayTypehash", EncodeRepayTypehash(), hashWord, func(g *SignatureGateway) (any, error) {
			return g.GetRepayTypehash(t.Context(), opts, NewPositionManagerRequest(gateway))
		}, hashText},
		{"setUsingAsCollateralTypehash", EncodeSetUsingAsCollateralTypehash(), hashWord, func(g *SignatureGateway) (any, error) {
			return g.GetSetUsingAsCollateralTypehash(t.Context(), opts, NewPositionManagerRequest(gateway))
		}, hashText},
		{"updateUserRiskPremiumTypehash", EncodeUpdateUserRiskPremiumTypehash(), hashWord, func(g *SignatureGateway) (any, error) {
			return g.GetUpdateUserRiskPremiumTypehash(t.Context(), opts, NewPositionManagerRequest(gateway))
		}, hashText},
		{"updateUserDynamicConfigTypehash", EncodeUpdateUserDynamicConfigTypehash(), hashWord, func(g *SignatureGateway) (any, error) {
			return g.GetUpdateUserDynamicConfigTypehash(t.Context(), opts, NewPositionManagerRequest(gateway))
		}, hashText},
		{"nonces", nonces, nonceWord, func(g *SignatureGateway) (any, error) {
			return g.GetNonces(t.Context(), opts, NewKeyedNonceRequest(gateway, user, big.NewInt(5)))
		}, "92233720368547758083"},
		{"callSupplyWithSig", supply, pair, func(g *SignatureGateway) (any, error) {
			return g.CallSupplyWithSig(t.Context(), opts, NewSupplyWithSigRequest(gateway, NewSupplyIntent(spoke, id, amount, user, nonce, deadline), sig))
		}, "&{1990 2000}"},
		{"callWithdrawWithSig", withdraw, pair, func(g *SignatureGateway) (any, error) {
			return g.CallWithdrawWithSig(t.Context(), opts, NewWithdrawWithSigRequest(gateway, NewWithdrawIntent(spoke, id, amount, user, nonce, deadline), sig))
		}, "&{1990 2000}"},
		{"callBorrowWithSig", borrow, pair, func(g *SignatureGateway) (any, error) {
			return g.CallBorrowWithSig(t.Context(), opts, NewBorrowWithSigRequest(gateway, NewBorrowIntent(spoke, id, amount, user, nonce, deadline), sig))
		}, "&{1990 2000}"},
		{"callRepayWithSig", repay, pair, func(g *SignatureGateway) (any, error) {
			return g.CallRepayWithSig(t.Context(), opts, NewRepayWithSigRequest(gateway, NewRepayIntent(spoke, id, amount, user, nonce, deadline), sig))
		}, "&{1990 2000}"},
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
				require.Equal(t, gateway.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewSignatureGateway(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestSignatureGatewayReadsRejectMalformedResult(t *testing.T) {
	gateway := types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	one := big.NewInt(1)
	sig := []byte{1}

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(10)
			g := NewSignatureGatewayReader(c)
			ctx := t.Context()

			for name, call := range map[string]func() (any, error){
				"rescueGuardian": func() (any, error) { return g.GetRescueGuardian(ctx, nil, NewPositionManagerRequest(gateway)) },
				"isSpokeRegistered": func() (any, error) {
					return g.IsSpokeRegistered(ctx, nil, NewIsSpokeRegisteredRequest(gateway, spoke))
				},
				"domainSeparator": func() (any, error) { return g.GetDomainSeparator(ctx, nil, NewPositionManagerRequest(gateway)) },
				"supplyTypehash":  func() (any, error) { return g.GetSupplyTypehash(ctx, nil, NewPositionManagerRequest(gateway)) },
				"updateUserDynamicConfigTypehash": func() (any, error) {
					return g.GetUpdateUserDynamicConfigTypehash(ctx, nil, NewPositionManagerRequest(gateway))
				},
				"nonces": func() (any, error) { return g.GetNonces(ctx, nil, NewKeyedNonceRequest(gateway, user, one)) },
				"callSupplyWithSig": func() (any, error) {
					return g.CallSupplyWithSig(ctx, nil, NewSupplyWithSigRequest(gateway, NewSupplyIntent(spoke, one, one, user, one, one), sig))
				},
				"callWithdrawWithSig": func() (any, error) {
					return g.CallWithdrawWithSig(ctx, nil, NewWithdrawWithSigRequest(gateway, NewWithdrawIntent(spoke, one, one, user, one, one), sig))
				},
				"callBorrowWithSig": func() (any, error) {
					return g.CallBorrowWithSig(ctx, nil, NewBorrowWithSigRequest(gateway, NewBorrowIntent(spoke, one, one, user, one, one), sig))
				},
				"callRepayWithSig": func() (any, error) {
					return g.CallRepayWithSig(ctx, nil, NewRepayWithSigRequest(gateway, NewRepayIntent(spoke, one, one, user, one, one), sig))
				},
			} {
				_, err := call()
				require.ErrorContains(t, err, "aavev4: "+name+": ", name)
			}
		})
	}
}

func TestSignatureGatewayReadsMapRevertAndTransportErrors(t *testing.T) {
	gateway := types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	one := big.NewInt(1)

	args, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), user, big.NewInt(4))
	require.NoError(t, err)
	sel := errInvalidAccountNonce.Selector()
	nonceErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(append(sel[:], args...)) + `"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", nonceErr)).Once()
	out, err := NewSignatureGatewayReader(c).CallSupplyWithSig(t.Context(), nil, NewSupplyWithSigRequest(gateway, NewSupplyIntent(spoke, one, one, user, one, one), []byte{1}))
	require.Nil(t, out)
	require.ErrorIs(t, err, ErrInvalidAccountNonce)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)
	require.ErrorContains(t, err, "aavev4: callSupplyWithSig: ")

	sel = errInvalidSignature.Selector()
	sigErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(sel[:]) + `"`)}
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", sigErr)).Once()
	out, err = NewSignatureGatewayReader(c).CallRepayWithSig(t.Context(), nil, NewRepayWithSigRequest(gateway, NewRepayIntent(spoke, one, one, user, one, one), []byte{1}))
	require.Nil(t, out)
	require.ErrorIs(t, err, ErrInvalidSignature)
	require.ErrorContains(t, err, "aavev4: callRepayWithSig: ")

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	n, err := NewSignatureGatewayReader(c).GetNonces(t.Context(), nil, NewKeyedNonceRequest(gateway, user, one))
	require.Nil(t, n)
	require.ErrorIs(t, err, dial)
	require.False(t, errors.Is(err, ErrUnknown))
}

func TestSignatureGatewayWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	gateway := types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	id := big.NewInt(7)
	amount := big.NewInt(1_000_000)
	nonce, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	deadline := big.NewInt(1_800_000_000)
	sig := []byte{0xab, 0xcd}

	supply, err := EncodeSupplyWithSig(NewSupplyIntent(spoke, id, amount, user, nonce, deadline), sig)
	require.NoError(t, err)
	withdraw, err := EncodeWithdrawWithSig(NewWithdrawIntent(spoke, id, MaxAmount(), user, nonce, deadline), sig)
	require.NoError(t, err)
	borrow, err := EncodeBorrowWithSig(NewBorrowIntent(spoke, id, amount, user, nonce, deadline), sig)
	require.NoError(t, err)
	repay, err := EncodeRepayWithSig(NewRepayIntent(spoke, id, amount, user, nonce, deadline), sig)
	require.NoError(t, err)
	collateral, err := EncodeSetUsingAsCollateralWithSig(NewSetUsingAsCollateralIntent(spoke, id, true, user, nonce, deadline), sig)
	require.NoError(t, err)
	riskPremium, err := EncodeUpdateUserRiskPremiumWithSig(NewUpdateUserRiskPremiumIntent(spoke, user, nonce, deadline), sig)
	require.NoError(t, err)
	dynamicConfig, err := EncodeUpdateUserDynamicConfigWithSig(NewUpdateUserDynamicConfigIntent(spoke, user, nonce, deadline), sig)
	require.NoError(t, err)
	useNonce, err := EncodeUseNonce(big.NewInt(5))
	require.NoError(t, err)
	setSelf, err := EncodeSetSelfAsUserPositionManagerWithSig(spoke, user, true, nonce, deadline, sig)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(g *SignatureGateway, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"supplyWithSig", supply, func(g *SignatureGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SupplyWithSig(t.Context(), opts, NewSupplyWithSigRequest(gateway, NewSupplyIntent(spoke, id, amount, user, nonce, deadline), sig))
		}},
		{"withdrawWithSig", withdraw, func(g *SignatureGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.WithdrawWithSig(t.Context(), opts, NewWithdrawWithSigRequest(gateway, NewWithdrawIntent(spoke, id, MaxAmount(), user, nonce, deadline), sig))
		}},
		{"borrowWithSig", borrow, func(g *SignatureGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.BorrowWithSig(t.Context(), opts, NewBorrowWithSigRequest(gateway, NewBorrowIntent(spoke, id, amount, user, nonce, deadline), sig))
		}},
		{"repayWithSig", repay, func(g *SignatureGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.RepayWithSig(t.Context(), opts, NewRepayWithSigRequest(gateway, NewRepayIntent(spoke, id, amount, user, nonce, deadline), sig))
		}},
		{"setUsingAsCollateralWithSig", collateral, func(g *SignatureGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SetUsingAsCollateralWithSig(t.Context(), opts, NewSetUsingAsCollateralWithSigRequest(gateway, NewSetUsingAsCollateralIntent(spoke, id, true, user, nonce, deadline), sig))
		}},
		{"updateUserRiskPremiumWithSig", riskPremium, func(g *SignatureGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.UpdateUserRiskPremiumWithSig(t.Context(), opts, NewUpdateUserRiskPremiumWithSigRequest(gateway, NewUpdateUserRiskPremiumIntent(spoke, user, nonce, deadline), sig))
		}},
		{"updateUserDynamicConfigWithSig", dynamicConfig, func(g *SignatureGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.UpdateUserDynamicConfigWithSig(t.Context(), opts, NewUpdateUserDynamicConfigWithSigRequest(gateway, NewUpdateUserDynamicConfigIntent(spoke, user, nonce, deadline), sig))
		}},
		{"useNonce", useNonce, func(g *SignatureGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.UseNonce(t.Context(), opts, NewUseNonceRequest(gateway, big.NewInt(5)))
		}},
		{"setSelfAsUserPositionManagerWithSig", setSelf, func(g *SignatureGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SetSelfAsUserPositionManagerWithSig(t.Context(), opts, NewSetSelfAsUserPositionManagerWithSigRequest(gateway, spoke, user, true, nonce, deadline, sig))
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

			signed, err := tc.send(NewSignatureGateway(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(gateway))
			require.Zero(t, dyn.Value.Sign())
			require.Equal(t, tc.calldata, dyn.Data)
			got, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, got.Equal(sender))
		})
	}
}

func TestSignatureGatewayWritesMapEstimateRevertToSentinel(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	gateway := types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	one := big.NewInt(1)
	sig := []byte{1}

	for _, tc := range []struct {
		name string
		err  *abi.Error
		send func(g *SignatureGateway, opts *bind.TransactOptions) (core.Transaction, error)
		want error
	}{
		{"supply bad signature", errInvalidSignature, func(g *SignatureGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SupplyWithSig(t.Context(), opts, NewSupplyWithSigRequest(gateway, NewSupplyIntent(spoke, one, one, user, one, one), sig))
		}, ErrInvalidSignature},
		{"borrow unregistered", errSpokeNotRegistered, func(g *SignatureGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.BorrowWithSig(t.Context(), opts, NewBorrowWithSigRequest(gateway, NewBorrowIntent(spoke, one, one, user, one, one), sig))
		}, ErrSpokeNotRegistered},
		{"collateral unauthorized", errUnauthorized, func(g *SignatureGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.SetUsingAsCollateralWithSig(t.Context(), opts, NewSetUsingAsCollateralWithSigRequest(gateway, NewSetUsingAsCollateralIntent(spoke, one, true, user, one, one), sig))
		}, ErrUnauthorized},
		{"risk premium unauthorized", errUnauthorized, func(g *SignatureGateway, opts *bind.TransactOptions) (core.Transaction, error) {
			return g.UpdateUserRiskPremiumWithSig(t.Context(), opts, NewUpdateUserRiskPremiumWithSigRequest(gateway, NewUpdateUserRiskPremiumIntent(spoke, user, one, one), sig))
		}, ErrUnauthorized},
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

			signed, err := tc.send(NewSignatureGateway(c), bind.NewTransactOptions(key, tmpl))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "aavev4: ")
			require.Nil(t, signed)
		})
	}
}

func TestSignatureGatewayMethodsRejectInvalidRequestWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	gateway := types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	g := NewSignatureGateway(mocks.NewClient(t))
	ctx := t.Context()
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	one := big.NewInt(1)
	sig := []byte{1}

	for name, call := range map[string]func() (any, error){
		"rescueGuardian":    func() (any, error) { return g.GetRescueGuardian(ctx, nil, NewPositionManagerRequest(nil)) },
		"isSpokeRegistered": func() (any, error) { return g.IsSpokeRegistered(ctx, nil, nil) },
		"domainSeparator":   func() (any, error) { return g.GetDomainSeparator(ctx, nil, nil) },
		"withdrawTypehash":  func() (any, error) { return g.GetWithdrawTypehash(ctx, nil, NewPositionManagerRequest(nil)) },
		"borrowTypehash":    func() (any, error) { return g.GetBorrowTypehash(ctx, nil, nil) },
		"repayTypehash":     func() (any, error) { return g.GetRepayTypehash(ctx, nil, nil) },
		"setUsingAsCollateralTypehash": func() (any, error) {
			return g.GetSetUsingAsCollateralTypehash(ctx, nil, nil)
		},
		"updateUserRiskPremiumTypehash": func() (any, error) {
			return g.GetUpdateUserRiskPremiumTypehash(ctx, nil, nil)
		},
		"nonces": func() (any, error) { return g.GetNonces(ctx, nil, NewKeyedNonceRequest(gateway, nil, one)) },
		"callSupplyWithSig": func() (any, error) {
			return g.CallSupplyWithSig(ctx, nil, NewSupplyWithSigRequest(gateway, NewSupplyIntent(spoke, one, big.NewInt(0), user, one, one), sig))
		},
		"callWithdrawWithSig": func() (any, error) { return g.CallWithdrawWithSig(ctx, nil, nil) },
		"callBorrowWithSig": func() (any, error) {
			return g.CallBorrowWithSig(ctx, nil, NewBorrowWithSigRequest(gateway, NewBorrowIntent(spoke, one, one, user, one, one), nil))
		},
		"callRepayWithSig": func() (any, error) { return g.CallRepayWithSig(ctx, nil, NewRepayWithSigRequest(nil, nil, sig)) },
		"supplyWithSig": func() (any, error) {
			return g.SupplyWithSig(ctx, opts, NewSupplyWithSigRequest(gateway, nil, sig))
		},
		"withdrawWithSig": func() (any, error) {
			return g.WithdrawWithSig(ctx, opts, NewWithdrawWithSigRequest(gateway, NewWithdrawIntent(nil, one, one, user, one, one), sig))
		},
		"borrowWithSig": func() (any, error) {
			return g.BorrowWithSig(ctx, opts, NewBorrowWithSigRequest(gateway, NewBorrowIntent(spoke, one, one, user, one, one), []byte{}))
		},
		"repayWithSig": func() (any, error) {
			return g.RepayWithSig(ctx, opts, NewRepayWithSigRequest(gateway, NewRepayIntent(spoke, one, big.NewInt(-1), user, one, one), sig))
		},
		"setUsingAsCollateralWithSig": func() (any, error) {
			return g.SetUsingAsCollateralWithSig(ctx, opts, NewSetUsingAsCollateralWithSigRequest(gateway, NewSetUsingAsCollateralIntent(spoke, one, true, nil, one, one), sig))
		},
		"updateUserRiskPremiumWithSig": func() (any, error) {
			return g.UpdateUserRiskPremiumWithSig(ctx, opts, NewUpdateUserRiskPremiumWithSigRequest(gateway, NewUpdateUserRiskPremiumIntent(spoke, user, nil, one), sig))
		},
		"updateUserDynamicConfigWithSig": func() (any, error) {
			return g.UpdateUserDynamicConfigWithSig(ctx, opts, NewUpdateUserDynamicConfigWithSigRequest(types.NewAddressFromBytes(nil), NewUpdateUserDynamicConfigIntent(spoke, user, one, one), sig))
		},
		"useNonce": func() (any, error) { return g.UseNonce(ctx, opts, NewUseNonceRequest(gateway, nil)) },
		"setSelfAsUserPositionManagerWithSig": func() (any, error) {
			return g.SetSelfAsUserPositionManagerWithSig(ctx, opts, NewSetSelfAsUserPositionManagerWithSigRequest(gateway, spoke, user, true, one, one, nil))
		},
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}
}

func TestSignatureGatewayRejectsValueWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	gateway := types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	ctx := t.Context()
	g := NewSignatureGateway(mocks.NewClient(t))
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(1))
	from := bind.NewCallOptions().WithValue(big.NewInt(1))
	one := big.NewInt(1)
	sig := []byte{1}

	for name, send := range map[string]func() (any, error){
		"supplyWithSig": func() (any, error) {
			return g.SupplyWithSig(ctx, opts, NewSupplyWithSigRequest(gateway, NewSupplyIntent(spoke, one, one, user, one, one), sig))
		},
		"withdrawWithSig": func() (any, error) {
			return g.WithdrawWithSig(ctx, opts, NewWithdrawWithSigRequest(gateway, NewWithdrawIntent(spoke, one, one, user, one, one), sig))
		},
		"borrowWithSig": func() (any, error) {
			return g.BorrowWithSig(ctx, opts, NewBorrowWithSigRequest(gateway, NewBorrowIntent(spoke, one, one, user, one, one), sig))
		},
		"repayWithSig": func() (any, error) {
			return g.RepayWithSig(ctx, opts, NewRepayWithSigRequest(gateway, NewRepayIntent(spoke, one, one, user, one, one), sig))
		},
		"setUsingAsCollateralWithSig": func() (any, error) {
			return g.SetUsingAsCollateralWithSig(ctx, opts, NewSetUsingAsCollateralWithSigRequest(gateway, NewSetUsingAsCollateralIntent(spoke, one, true, user, one, one), sig))
		},
		"updateUserRiskPremiumWithSig": func() (any, error) {
			return g.UpdateUserRiskPremiumWithSig(ctx, opts, NewUpdateUserRiskPremiumWithSigRequest(gateway, NewUpdateUserRiskPremiumIntent(spoke, user, one, one), sig))
		},
		"updateUserDynamicConfigWithSig": func() (any, error) {
			return g.UpdateUserDynamicConfigWithSig(ctx, opts, NewUpdateUserDynamicConfigWithSigRequest(gateway, NewUpdateUserDynamicConfigIntent(spoke, user, one, one), sig))
		},
		"useNonce": func() (any, error) { return g.UseNonce(ctx, opts, NewUseNonceRequest(gateway, one)) },
		"setSelfAsUserPositionManagerWithSig": func() (any, error) {
			return g.SetSelfAsUserPositionManagerWithSig(ctx, opts, NewSetSelfAsUserPositionManagerWithSigRequest(gateway, spoke, user, true, one, one, sig))
		},
		"callSupplyWithSig": func() (any, error) {
			return g.CallSupplyWithSig(ctx, from, NewSupplyWithSigRequest(gateway, NewSupplyIntent(spoke, one, one, user, one, one), sig))
		},
		"callWithdrawWithSig": func() (any, error) {
			return g.CallWithdrawWithSig(ctx, from, NewWithdrawWithSigRequest(gateway, NewWithdrawIntent(spoke, one, one, user, one, one), sig))
		},
		"callBorrowWithSig": func() (any, error) {
			return g.CallBorrowWithSig(ctx, from, NewBorrowWithSigRequest(gateway, NewBorrowIntent(spoke, one, one, user, one, one), sig))
		},
		"callRepayWithSig": func() (any, error) {
			return g.CallRepayWithSig(ctx, from, NewRepayWithSigRequest(gateway, NewRepayIntent(spoke, one, one, user, one, one), sig))
		},
	} {
		_, err := send()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.EqualError(t, err, "aavev4: "+name+": invalid request: value 1 sent to a nonpayable function", name)
	}
}
