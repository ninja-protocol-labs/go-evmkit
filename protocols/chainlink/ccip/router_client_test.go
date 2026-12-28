package ccip

import (
	"context"
	"encoding/json/jsontext"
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

func TestRouterReadsSendCallAndDecode(t *testing.T) {
	router := types.MustNewAddressFromHex("0x0BF3dE8c5D3e8A2B34D2BEeB17ABfCeBaf363A59")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	offRamp := types.MustNewAddressFromHex("0xa137536A3BFd81aD6f090981268b8C2818451d41")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	receiver, err := EncodeEVMAddress(user)
	require.NoError(t, err)
	msg := NewEVM2AnyMessage(receiver, []byte("hi"), nil, nil, nil)

	word := big.NewInt(9).FillBytes(make([]byte, 32))
	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), offRamp)
	require.NoError(t, err)
	boolWord, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	tv, err := abi.Pack(typeAndVersionFn.Outputs(), "Router 1.2.0")
	require.NoError(t, err)
	offRamps, err := abi.Pack(getOffRampsFn.Outputs(), []any{[]any{uint64(7), offRamp}})
	require.NoError(t, err)
	fee, err := EncodeRouterGetFee(10344971235874465080, msg)
	require.NoError(t, err)
	supported, err := EncodeIsChainSupported(10344971235874465080)
	require.NoError(t, err)
	onRamp, err := EncodeGetOnRamp(10344971235874465080)
	require.NoError(t, err)
	isOffRamp, err := EncodeIsOffRamp(7, offRamp)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(r *Router) (any, error)
		want     string
	}{
		{"getFee", fee, word, func(r *Router) (any, error) {
			return r.GetFee(t.Context(), opts, NewGetFeeRequest(router, 10344971235874465080, msg))
		}, "9"},
		{"isChainSupported", supported, boolWord, func(r *Router) (any, error) {
			return r.IsChainSupported(t.Context(), opts, NewChainRequest(router, 10344971235874465080))
		}, "true"},
		{"getOnRamp", onRamp, addrWord, func(r *Router) (any, error) {
			return r.GetOnRamp(t.Context(), opts, NewChainRequest(router, 10344971235874465080))
		}, offRamp.String()},
		{"getWrappedNative", EncodeGetWrappedNative(), addrWord, func(r *Router) (any, error) {
			return r.GetWrappedNative(t.Context(), opts, NewContractRequest(router))
		}, offRamp.String()},
		{"getArmProxy", EncodeGetArmProxy(), addrWord, func(r *Router) (any, error) {
			return r.GetArmProxy(t.Context(), opts, NewContractRequest(router))
		}, offRamp.String()},
		{"getOffRamps", EncodeGetOffRamps(), offRamps, func(r *Router) (any, error) {
			out, err := r.GetOffRamps(t.Context(), opts, NewContractRequest(router))
			if err != nil || len(out) != 1 {
				return out, err
			}
			return fmt.Sprint(out[0].SourceChainSelector, " ", (&out[0].OffRamp).String()), nil
		}, "7 " + offRamp.String()},
		{"isOffRamp", isOffRamp, boolWord, func(r *Router) (any, error) {
			return r.IsOffRamp(t.Context(), opts, NewIsOffRampRequest(router, 7, offRamp))
		}, "true"},
		{"typeAndVersion", EncodeTypeAndVersion(), tv, func(r *Router) (any, error) {
			return r.TypeAndVersion(t.Context(), opts, NewContractRequest(router))
		}, "Router 1.2.0"},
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
				require.Equal(t, router.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewRouter(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestRouterGetFeeCalldataMatchesSolidity(t *testing.T) {
	receiver := types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52").Bytes()
	token := types.MustNewAddressFromHex("0xFd57b4ddBf88a4e07fF4e34C487b99af2Fe82a05")
	link := types.MustNewAddressFromHex("0x779877A7B0D9E8603169DdbD7836e478b4624789")
	extraArgs, err := EncodeGenericExtraArgsV3(NewBasicGenericExtraArgsV3(200000, FinalityWaitForFinality()))
	require.NoError(t, err)
	calldata, err := EncodeRouterGetFee(10344971235874465080, NewEVM2AnyMessage(receiver, []byte{0xab}, []EVMTokenAmount{*NewEVMTokenAmount(token, big.NewInt(1000))}, link, extraArgs))
	require.NoError(t, err)
	require.Equal(t, "0x20487ded", encoding.Hex.EncodePrefixed(calldata[:4]))
	require.Equal(t, "0x20487ded0000000000000000000000000000000000000000000000008f90b8876dee6538000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000e00000000000000000000000000000000000000000000000000000000000000120000000000000000000000000779877a7b0d9e8603169ddbd7836e478b462478900000000000000000000000000000000000000000000000000000000000001800000000000000000000000000000000000000000000000000000000000000020000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d520000000000000000000000000000000000000000000000000000000000000001ab000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001000000000000000000000000fd57b4ddbf88a4e07ff4e34c487b99af2fe82a0500000000000000000000000000000000000000000000000000000000000003e80000000000000000000000000000000000000000000000000000000000000013a69dd4aa00030d40000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(calldata))
	send, err := EncodeCCIPSend(10344971235874465080, NewEVM2AnyMessage(receiver, nil, nil, nil, nil))
	require.NoError(t, err)
	require.Equal(t, "0x96f4e9f9", encoding.Hex.EncodePrefixed(send[:4]))
	_, err = EncodeCCIPSend(1, NewEVM2AnyMessage(nil, nil, nil, nil, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}

func TestRouterCCIPSendValueAndReverts(t *testing.T) {
	router := types.MustNewAddressFromHex("0x0BF3dE8c5D3e8A2B34D2BEeB17ABfCeBaf363A59")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	link := types.MustNewAddressFromHex("0x779877A7B0D9E8603169DdbD7836e478b4624789")
	receiver, err := EncodeEVMAddress(user)
	require.NoError(t, err)
	native := NewCCIPSendRequest(router, 10344971235874465080, NewEVM2AnyMessage(receiver, nil, nil, nil, nil), big.NewInt(1_000_000))
	calldata, err := EncodeCCIPSend(native.DestChainSelector, native.Message)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
		require.Equal(t, "0xf4240", call.Value)
		require.Equal(t, user.String(), call.From)
		*e.Result.(*string) = "0x6bcaeeed69846ce4df17f60a10f72e950696d630902d5499fabc8e58caaa808e"
		return nil
	}).Once()
	id, err := NewRouterReader(c).CallCCIPSend(t.Context(), bind.NewCallOptions().WithFrom(user), native)
	require.NoError(t, err)
	require.Equal(t, "0x6bcaeeed69846ce4df17f60a10f72e950696d630902d5499fabc8e58caaa808e", id.String())

	_, err = NewRouterReader(mocks.NewClient(t)).CallCCIPSend(t.Context(), nil, native)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	_, err = NewRouterReader(mocks.NewClient(t)).CallCCIPSend(t.Context(), bind.NewCallOptions(), native)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	_, err = NewRouterReader(mocks.NewClient(t)).CallCCIPSend(t.Context(), bind.NewCallOptions().WithFrom(new(types.Address)), native)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.ErrorContains(t, err, "opts.From is unset")
	_, err = NewRouterReader(mocks.NewClient(t)).CallCCIPSend(t.Context(), bind.NewCallOptions().WithFrom(user).WithValue(big.NewInt(1)), native)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.ErrorContains(t, err, "value must be nil")
	err = NewCCIPSendRequest(router, 1, NewEVM2AnyMessage(receiver, nil, nil, nil, nil), new(big.Int).Lsh(big.NewInt(1), 256)).Validate()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "is not a positive uint256")
	require.NoError(t, NewCCIPSendRequest(router, 1, NewEVM2AnyMessage(receiver, nil, nil, nil, nil), new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))).Validate())
	_, err = NewRouterWriter(mocks.NewClient(t)).CCIPSend(t.Context(), nil, native)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	_, err = NewRouterWriter(mocks.NewClient(t)).CCIPSend(t.Context(), bind.NewTransactOptions(nil, nil).WithValue(big.NewInt(1)), native)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)

	_, err = NewRouterWriter(mocks.NewClient(t)).CCIPSend(t.Context(), nil, NewCCIPSendRequest(router, 1, NewEVM2AnyMessage(receiver, nil, nil, nil, nil), nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = NewRouterWriter(mocks.NewClient(t)).CCIPSend(t.Context(), nil, NewCCIPSendRequest(router, 1, NewEVM2AnyMessage(receiver, nil, nil, link, nil), big.NewInt(1)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)

	unsupported, err := errUnsupportedDestinationChain.Encode(uint64(1))
	require.NoError(t, err)
	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(unsupported) + `"`)}
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", revert)).Once()
	_, err = NewRouterReader(c).GetFee(t.Context(), nil, NewGetFeeRequest(router, 1, NewEVM2AnyMessage(receiver, nil, nil, link, nil)))
	require.ErrorIs(t, err, ErrUnsupportedDestinationChain)
	require.ErrorContains(t, err, "ccip: getFee: ")
}

func TestRouterReadsRejectInvalidRequests(t *testing.T) {
	r := NewRouter(mocks.NewClient(t))
	ctx := t.Context()
	router := types.MustNewAddressFromHex("0x0BF3dE8c5D3e8A2B34D2BEeB17ABfCeBaf363A59")

	_, err := r.GetFee(ctx, nil, nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.GetFee(ctx, nil, NewGetFeeRequest(router, 0, NewEVM2AnyMessage([]byte{1}, nil, nil, nil, nil)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.GetFee(ctx, nil, NewGetFeeRequest(router, 1, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.IsChainSupported(ctx, nil, NewChainRequest(new(types.Address), 1))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.GetOnRamp(ctx, nil, NewChainRequest(router, 0))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.GetWrappedNative(ctx, nil, NewContractRequest(nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.GetArmProxy(ctx, nil, nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.GetOffRamps(ctx, nil, nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.IsOffRamp(ctx, nil, NewIsOffRampRequest(router, 1, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.IsOffRamp(ctx, nil, NewIsOffRampRequest(router, 0, router))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.TypeAndVersion(ctx, nil, nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}

func TestRouterReadsRejectMalformedResult(t *testing.T) {
	router := types.MustNewAddressFromHex("0x0BF3dE8c5D3e8A2B34D2BEeB17ABfCeBaf363A59")
	receiver := make([]byte, 32)
	for _, result := range []string{"0x", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(8)
			r := NewRouterReader(c)
			ctx := t.Context()
			_, err := r.GetFee(ctx, nil, NewGetFeeRequest(router, 1, NewEVM2AnyMessage(receiver, nil, nil, nil, nil)))
			require.Error(t, err)
			_, err = r.IsChainSupported(ctx, nil, NewChainRequest(router, 1))
			require.Error(t, err)
			_, err = r.GetOnRamp(ctx, nil, NewChainRequest(router, 1))
			require.Error(t, err)
			_, err = r.GetWrappedNative(ctx, nil, NewContractRequest(router))
			require.Error(t, err)
			_, err = r.GetArmProxy(ctx, nil, NewContractRequest(router))
			require.Error(t, err)
			_, err = r.GetOffRamps(ctx, nil, NewContractRequest(router))
			require.Error(t, err)
			_, err = r.IsOffRamp(ctx, nil, NewIsOffRampRequest(router, 1, router))
			require.Error(t, err)
			_, err = r.TypeAndVersion(ctx, nil, NewContractRequest(router))
			require.Error(t, err)
		})
	}
}
