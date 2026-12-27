package v3

import (
	"bytes"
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

func TestDebtTokenReadsSendCallAndDecode(t *testing.T) {
	debt := types.MustNewAddressFromHex("0x562abf6562d6A2b165aDa02b5946bc3E7b4dD653")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	gateway := types.MustNewAddressFromHex("0x0568130e794429D2eEBC4dafE18f25Ff1a1ed8b6")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	req := NewDebtTokenRequest(debt)
	userReq := NewDebtTokenUserRequest(debt, user)

	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), weth)
	require.NoError(t, err)
	intWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(42))
	require.NoError(t, err)
	pair, err := abi.Pack(getScaledUserBalanceAndSupplyFn.Outputs(), big.NewInt(5), big.NewInt(9))
	require.NoError(t, err)
	separator, err := encoding.Hex.Decode("4d887c5744a917e2ccb846988ee4c0f119f3b8bb3c3052d5ab356f67f92ac54d")
	require.NoError(t, err)
	scaledData, err := EncodeScaledBalanceOf(user)
	require.NoError(t, err)
	pairData, err := EncodeGetScaledUserBalanceAndSupply(user)
	require.NoError(t, err)
	indexData, err := EncodeGetPreviousIndex(user)
	require.NoError(t, err)
	allowanceData, err := EncodeBorrowAllowance(user, gateway)
	require.NoError(t, err)
	noncesData, err := encoding.Hex.Decode("7ecebe00000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52")
	require.NoError(t, err)
	separatorData, err := encoding.Hex.Decode("3644e515")
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(v *VariableDebtToken) (any, error)
		want     string
	}{
		{"underlyingAssetAddress", EncodeUnderlyingAssetAddress(), addrWord, func(v *VariableDebtToken) (any, error) { return v.UnderlyingAssetAddress(t.Context(), opts, req) }, weth.String()},
		{"pool", EncodeProtocolPool(), addrWord, func(v *VariableDebtToken) (any, error) { return v.Pool(t.Context(), opts, req) }, weth.String()},
		{"getIncentivesController", EncodeGetIncentivesController(), addrWord, func(v *VariableDebtToken) (any, error) { return v.GetIncentivesController(t.Context(), opts, req) }, weth.String()},
		{"scaledBalanceOf", scaledData, intWord, func(v *VariableDebtToken) (any, error) { return v.ScaledBalanceOf(t.Context(), opts, userReq) }, "42"},
		{"getScaledUserBalanceAndSupply", pairData, pair, func(v *VariableDebtToken) (any, error) {
			got, err := v.GetScaledUserBalanceAndSupply(t.Context(), opts, userReq)
			if err != nil {
				return nil, err
			}
			return fmt.Sprint(got.ScaledBalance, got.ScaledTotalSupply), nil
		}, "5 9"},
		{"scaledTotalSupply", EncodeScaledTotalSupply(), intWord, func(v *VariableDebtToken) (any, error) { return v.ScaledTotalSupply(t.Context(), opts, req) }, "42"},
		{"getPreviousIndex", indexData, intWord, func(v *VariableDebtToken) (any, error) { return v.GetPreviousIndex(t.Context(), opts, userReq) }, "42"},
		{"borrowAllowance", allowanceData, intWord, func(v *VariableDebtToken) (any, error) {
			return v.BorrowAllowance(t.Context(), opts, NewBorrowAllowanceRequest(debt, user, gateway))
		}, "42"},
		{"nonces", noncesData, intWord, func(v *VariableDebtToken) (any, error) { return v.Nonces(t.Context(), opts, userReq) }, "42"},
		{"domainSeparator", separatorData, separator, func(v *VariableDebtToken) (any, error) { return v.DomainSeparator(t.Context(), opts, req) }, "0x4d887c5744a917e2ccb846988ee4c0f119f3b8bb3c3052d5ab356f67f92ac54d"},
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
				require.Equal(t, debt.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewVariableDebtToken(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestDebtTokenReadsRejectInvalidRequestWithoutRPC(t *testing.T) {
	debt := types.MustNewAddressFromHex("0x562abf6562d6A2b165aDa02b5946bc3E7b4dD653")
	v := NewVariableDebtTokenReader(mocks.NewClient(t))
	ctx := t.Context()

	for name, call := range map[string]func() (any, error){
		"underlyingAssetAddress":        func() (any, error) { return v.UnderlyingAssetAddress(ctx, nil, nil) },
		"pool":                          func() (any, error) { return v.Pool(ctx, nil, &DebtTokenRequest{}) },
		"getIncentivesController":       func() (any, error) { return v.GetIncentivesController(ctx, nil, &DebtTokenRequest{}) },
		"scaledBalanceOf":               func() (any, error) { return v.ScaledBalanceOf(ctx, nil, NewDebtTokenUserRequest(debt, nil)) },
		"getScaledUserBalanceAndSupply": func() (any, error) { return v.GetScaledUserBalanceAndSupply(ctx, nil, &DebtTokenUserRequest{}) },
		"scaledTotalSupply":             func() (any, error) { return v.ScaledTotalSupply(ctx, nil, nil) },
		"getPreviousIndex":              func() (any, error) { return v.GetPreviousIndex(ctx, nil, NewDebtTokenUserRequest(nil, debt)) },
		"borrowAllowance":               func() (any, error) { return v.BorrowAllowance(ctx, nil, NewBorrowAllowanceRequest(debt, debt, nil)) },
		"nonces":                        func() (any, error) { return v.Nonces(ctx, nil, &DebtTokenUserRequest{}) },
		"domainSeparator":               func() (any, error) { return v.DomainSeparator(ctx, nil, &DebtTokenRequest{}) },
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
	}
}

func TestDebtTokenReadsRejectMalformedResult(t *testing.T) {
	debt := types.MustNewAddressFromHex("0x562abf6562d6A2b165aDa02b5946bc3E7b4dD653")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(10)
			v := NewVariableDebtTokenReader(c)
			ctx := t.Context()
			req := NewDebtTokenRequest(debt)
			userReq := NewDebtTokenUserRequest(debt, user)

			for name, call := range map[string]func() (any, error){
				"underlyingAssetAddress":        func() (any, error) { return v.UnderlyingAssetAddress(ctx, nil, req) },
				"pool":                          func() (any, error) { return v.Pool(ctx, nil, req) },
				"getIncentivesController":       func() (any, error) { return v.GetIncentivesController(ctx, nil, req) },
				"scaledBalanceOf":               func() (any, error) { return v.ScaledBalanceOf(ctx, nil, userReq) },
				"getScaledUserBalanceAndSupply": func() (any, error) { return v.GetScaledUserBalanceAndSupply(ctx, nil, userReq) },
				"scaledTotalSupply":             func() (any, error) { return v.ScaledTotalSupply(ctx, nil, req) },
				"getPreviousIndex":              func() (any, error) { return v.GetPreviousIndex(ctx, nil, userReq) },
				"borrowAllowance":               func() (any, error) { return v.BorrowAllowance(ctx, nil, NewBorrowAllowanceRequest(debt, user, user)) },
				"nonces":                        func() (any, error) { return v.Nonces(ctx, nil, userReq) },
				"domainSeparator":               func() (any, error) { return v.DomainSeparator(ctx, nil, req) },
			} {
				got, err := call()
				require.ErrorContains(t, err, "aavev3: "+name+": ", name)
				require.Equal(t, "<nil>", fmt.Sprint(got), name)
			}
		})
	}
}

func TestDebtTokenWritesMapReverts(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa70))
	require.NoError(t, err)
	debt := types.MustNewAddressFromHex("0x562abf6562d6A2b165aDa02b5946bc3E7b4dD653")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	sig, err := types.NewSignatureFromBytes(append(append(bytes.Repeat([]byte{0x11}, 32), bytes.Repeat([]byte{0x22}, 32)...), 27))
	require.NoError(t, err)

	for _, tc := range []struct {
		name   string
		data   string
		target error
		send   func(v *VariableDebtToken, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"delegationWithSig", "0x8baa579f", ErrInvalidSignature, func(v *VariableDebtToken, opts *bind.TransactOptions) (core.Transaction, error) {
			return v.DelegationWithSig(t.Context(), opts, NewDelegationWithSigRequest(debt, user, user, big.NewInt(1), big.NewInt(1), sig))
		}},
		{"delegationWithSig", "0xfb2a6752", ErrInvalidExpiration, func(v *VariableDebtToken, opts *bind.TransactOptions) (core.Transaction, error) {
			return v.DelegationWithSig(t.Context(), opts, NewDelegationWithSigRequest(debt, user, user, big.NewInt(1), big.NewInt(1), sig))
		}},
		{"approveDelegation", "0xdeadbeef", ErrUnknown, func(v *VariableDebtToken, opts *bind.TransactOptions) (core.Transaction, error) {
			return v.ApproveDelegation(t.Context(), opts, NewApproveDelegationRequest(debt, user, big.NewInt(1)))
		}},
		{"renounceDelegation", "0x01020304", ErrUnknown, func(v *VariableDebtToken, opts *bind.TransactOptions) (core.Transaction, error) {
			return v.RenounceDelegation(t.Context(), opts, NewRenounceDelegationRequest(debt, user))
		}},
	} {
		t.Run(tc.name+" "+tc.data, func(t *testing.T) {
			revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + tc.data + `"`)}
			c := mocks.NewClient(t)
			c.EXPECT().Batch(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: batch: %w", revert)).Once()
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithChainID(big.NewInt(84532)).WithNonce(3)

			signed, err := tc.send(NewVariableDebtToken(c), bind.NewTransactOptions(key, tmpl))
			require.Nil(t, signed)
			require.ErrorIs(t, err, tc.target)
			require.ErrorContains(t, err, "aavev3: "+tc.name+": ")
			var rpcErr *rpc.ResponseError
			require.ErrorAs(t, err, &rpcErr)
		})
	}
}

func TestDebtTokenReadsKeepRevertAndTransportErrors(t *testing.T) {
	debt := types.MustNewAddressFromHex("0x562abf6562d6A2b165aDa02b5946bc3E7b4dD653")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", revert)).Once()
	allowance, err := NewVariableDebtTokenReader(c).BorrowAllowance(t.Context(), nil, NewBorrowAllowanceRequest(debt, user, user))
	require.Nil(t, allowance)
	require.ErrorIs(t, err, ErrUnknown)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	separator, err := NewVariableDebtTokenReader(c).DomainSeparator(t.Context(), nil, NewDebtTokenRequest(debt))
	require.Nil(t, separator)
	require.ErrorIs(t, err, dial)
	require.False(t, errors.Is(err, ErrUnknown))
}
