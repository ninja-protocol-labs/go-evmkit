package lido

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestWithdrawalQueueScalarReadsSendCallAndDecode(t *testing.T) {
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("latest")
	req := NewWithdrawalQueueRequest(queue)
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(145110))
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata string
		call     func(r *WithdrawalQueueReader) (*big.Int, error)
	}{
		{"getLastRequestId", "0x19c2b4c3", func(r *WithdrawalQueueReader) (*big.Int, error) { return r.GetLastRequestID(t.Context(), opts, req) }},
		{"getLastFinalizedRequestId", "0x4f069a13", func(r *WithdrawalQueueReader) (*big.Int, error) {
			return r.GetLastFinalizedRequestID(t.Context(), opts, req)
		}},
		{"getLastCheckpointIndex", "0x526eae3e", func(r *WithdrawalQueueReader) (*big.Int, error) {
			return r.GetLastCheckpointIndex(t.Context(), opts, req)
		}},
		{"getLockedEtherAmount", "0xf6fa8a47", func(r *WithdrawalQueueReader) (*big.Int, error) {
			return r.GetLockedEtherAmount(t.Context(), opts, req)
		}},
		{"unfinalizedRequestNumber", "0xc2fc7aff", func(r *WithdrawalQueueReader) (*big.Int, error) {
			return r.UnfinalizedRequestNumber(t.Context(), opts, req)
		}},
		{"unfinalizedStETH", "0xd0fb84e8", func(r *WithdrawalQueueReader) (*big.Int, error) { return r.UnfinalizedStETH(t.Context(), opts, req) }},
		{"bunkerModeSinceTimestamp", "0x9b36be58", func(r *WithdrawalQueueReader) (*big.Int, error) {
			return r.BunkerModeSinceTimestamp(t.Context(), opts, req)
		}},
		{"MIN_STETH_WITHDRAWAL_AMOUNT", "0x0d25a957", func(r *WithdrawalQueueReader) (*big.Int, error) {
			return r.MinStETHWithdrawalAmount(t.Context(), opts, req)
		}},
		{"MAX_STETH_WITHDRAWAL_AMOUNT", "0xdb2296cd", func(r *WithdrawalQueueReader) (*big.Int, error) {
			return r.MaxStETHWithdrawalAmount(t.Context(), opts, req)
		}},
		{"getContractVersion", "0x8aa10435", func(r *WithdrawalQueueReader) (*big.Int, error) { return r.GetContractVersion(t.Context(), opts, req) }},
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
				require.Equal(t, queue.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, tc.calldata, call.Data)
				require.Equal(t, "latest", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
				return nil
			}).Once()

			out, err := tc.call(NewWithdrawalQueueReader(c))
			require.NoError(t, err)
			require.Equal(t, "145110", out.String())
		})
	}
}

func TestWithdrawalQueueBoolAndAddressReads(t *testing.T) {
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	req := NewWithdrawalQueueRequest(queue)
	yes, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	addr, err := abi.Pack(abi.NewTypes(abi.Address), steth)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	for _, tc := range []struct {
		calldata string
		result   []byte
	}{
		{"0x2b95b781", yes},
		{"0xb187bd26", yes},
		{"0xe00bfe50", addr},
		{"0xd9fb643a", addr},
	} {
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			call := e.Params.([]any)[0].(*rpc.CallArgs)
			require.Equal(t, queue.String(), call.To)
			require.Equal(t, tc.calldata, call.Data)
			*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
			return nil
		}).Once()
	}
	r := NewWithdrawalQueueReader(c)

	bunker, err := r.IsBunkerModeActive(t.Context(), nil, req)
	require.NoError(t, err)
	require.True(t, bunker)
	paused, err := r.IsPaused(t.Context(), nil, req)
	require.NoError(t, err)
	require.True(t, paused)
	stETH, err := r.StETH(t.Context(), nil, req)
	require.NoError(t, err)
	require.True(t, stETH.Equal(steth))
	wstETH, err := r.WstETH(t.Context(), nil, req)
	require.NoError(t, err)
	require.True(t, wstETH.Equal(steth))
}

func TestWithdrawalQueueListReadsSendCallAndDecode(t *testing.T) {
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	owner := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	ids := []*big.Int{big.NewInt(7), big.NewInt(9)}
	list, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Uint256)), []*big.Int{big.NewInt(3), big.NewInt(4)})
	require.NoError(t, err)
	statuses, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Uint256, abi.Uint256, abi.Address, abi.Uint256, abi.Bool, abi.Bool))), []any{
		[]any{big.NewInt(100), big.NewInt(79), owner, big.NewInt(1767000000), true, false},
		[]any{big.NewInt(200), big.NewInt(159), owner, big.NewInt(1767000012), false, false},
	})
	require.NoError(t, err)
	requestsData, err := EncodeGetWithdrawalRequests(owner)
	require.NoError(t, err)
	statusData, err := EncodeGetWithdrawalStatus(ids)
	require.NoError(t, err)
	claimableData, err := EncodeGetClaimableEther(ids, []*big.Int{big.NewInt(3), big.NewInt(3)})
	require.NoError(t, err)
	hintsData, err := EncodeFindCheckpointHints(ids, big.NewInt(1), big.NewInt(500))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	for _, tc := range []struct {
		calldata []byte
		result   []byte
	}{
		{requestsData, list},
		{statusData, statuses},
		{claimableData, list},
		{hintsData, list},
	} {
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			call := e.Params.([]any)[0].(*rpc.CallArgs)
			require.Equal(t, queue.String(), call.To)
			require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
			*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
			return nil
		}).Once()
	}
	r := NewWithdrawalQueueReader(c)

	requests, err := r.GetWithdrawalRequests(t.Context(), nil, NewWithdrawalRequestsRequest(queue, owner))
	require.NoError(t, err)
	require.Equal(t, []*big.Int{big.NewInt(3), big.NewInt(4)}, requests)
	status, err := r.GetWithdrawalStatus(t.Context(), nil, NewWithdrawalStatusRequest(queue, ids))
	require.NoError(t, err)
	require.Equal(t, []WithdrawalRequestStatus{
		*NewWithdrawalRequestStatus(big.NewInt(100), big.NewInt(79), owner, big.NewInt(1767000000), true, false),
		*NewWithdrawalRequestStatus(big.NewInt(200), big.NewInt(159), owner, big.NewInt(1767000012), false, false),
	}, status)
	claimable, err := r.GetClaimableEther(t.Context(), nil, NewClaimableEtherRequest(queue, ids, []*big.Int{big.NewInt(3), big.NewInt(3)}))
	require.NoError(t, err)
	require.Equal(t, []*big.Int{big.NewInt(3), big.NewInt(4)}, claimable)
	hints, err := r.FindCheckpointHints(t.Context(), nil, NewFindCheckpointHintsRequest(queue, ids, big.NewInt(1), big.NewInt(500)))
	require.NoError(t, err)
	require.Equal(t, []*big.Int{big.NewInt(3), big.NewInt(4)}, hints)
}

func TestWithdrawalQueueListReadsRejectLengthMismatch(t *testing.T) {
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	owner := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	ids := []*big.Int{big.NewInt(7), big.NewInt(9)}
	one, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Uint256)), []*big.Int{big.NewInt(3)})
	require.NoError(t, err)
	oneStatus, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Uint256, abi.Uint256, abi.Address, abi.Uint256, abi.Bool, abi.Bool))), []any{
		[]any{big.NewInt(100), big.NewInt(79), owner, big.NewInt(1767000000), true, false},
	})
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(oneStatus)
		return nil
	}).Once()
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(one)
		return nil
	}).Times(6)
	r := NewWithdrawalQueueReader(c)
	sig, err := types.NewSignatureFromRSV(big.NewInt(1), big.NewInt(1), 0)
	require.NoError(t, err)

	_, err = r.GetWithdrawalStatus(t.Context(), nil, NewWithdrawalStatusRequest(queue, ids))
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
	require.EqualError(t, err, "lido: getWithdrawalStatus: rpc: invalid response: 1 statuses, not 2")
	_, err = r.GetClaimableEther(t.Context(), nil, NewClaimableEtherRequest(queue, ids, ids))
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
	require.EqualError(t, err, "lido: getClaimableEther: rpc: invalid response: 1 values, not 2")
	_, err = r.FindCheckpointHints(t.Context(), nil, NewFindCheckpointHintsRequest(queue, ids, big.NewInt(1), big.NewInt(1)))
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
	require.EqualError(t, err, "lido: findCheckpointHints: rpc: invalid response: 1 hints, not 2")
	_, err = r.CallRequestWithdrawals(t.Context(), bind.NewCallOptions().WithFrom(owner), NewRequestWithdrawalsRequest(queue, ids, owner))
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
	require.EqualError(t, err, "lido: requestWithdrawals: rpc: invalid response: 1 request ids, not 2")
	_, err = r.CallRequestWithdrawalsWstETH(t.Context(), bind.NewCallOptions().WithFrom(owner), NewRequestWithdrawalsRequest(queue, ids, owner))
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
	require.EqualError(t, err, "lido: requestWithdrawalsWstETH: rpc: invalid response: 1 request ids, not 2")
	_, err = r.CallRequestWithdrawalsWithPermit(t.Context(), bind.NewCallOptions().WithFrom(owner), NewRequestWithdrawalsWithPermitRequest(queue, ids, owner, NewPermitInput(big.NewInt(1), big.NewInt(1), sig)))
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
	require.EqualError(t, err, "lido: requestWithdrawalsWithPermit: rpc: invalid response: 1 request ids, not 2")
	_, err = r.CallRequestWithdrawalsWstETHWithPermit(t.Context(), bind.NewCallOptions().WithFrom(owner), NewRequestWithdrawalsWithPermitRequest(queue, ids, owner, NewPermitInput(big.NewInt(1), big.NewInt(1), sig)))
	require.ErrorIs(t, err, rpc.ErrInvalidResponse)
	require.EqualError(t, err, "lido: requestWithdrawalsWstETHWithPermit: rpc: invalid response: 1 request ids, not 2")
}

func TestWithdrawalQueueCallRequestsReturnIDs(t *testing.T) {
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	owner := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	amounts := []*big.Int{big.NewInt(1000)}
	sig, err := types.NewSignatureFromRSV(big.NewInt(1), big.NewInt(1), 0)
	require.NoError(t, err)
	permit := NewPermitInput(big.NewInt(1000), big.NewInt(1767225600), sig)
	ids, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Uint256)), []*big.Int{big.NewInt(145111)})
	require.NoError(t, err)
	plain, err := EncodeRequestWithdrawals(amounts, owner)
	require.NoError(t, err)
	wst, err := EncodeRequestWithdrawalsWstETH(amounts, owner)
	require.NoError(t, err)
	withPermit, err := EncodeRequestWithdrawalsWithPermit(amounts, owner, permit)
	require.NoError(t, err)
	wstWithPermit, err := EncodeRequestWithdrawalsWstETHWithPermit(amounts, owner, permit)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		call     func(r *WithdrawalQueueReader) ([]*big.Int, error)
	}{
		{"requestWithdrawals", plain, func(r *WithdrawalQueueReader) ([]*big.Int, error) {
			return r.CallRequestWithdrawals(t.Context(), bind.NewCallOptions().WithFrom(owner), NewRequestWithdrawalsRequest(queue, amounts, owner))
		}},
		{"requestWithdrawalsWstETH", wst, func(r *WithdrawalQueueReader) ([]*big.Int, error) {
			return r.CallRequestWithdrawalsWstETH(t.Context(), bind.NewCallOptions().WithFrom(owner), NewRequestWithdrawalsRequest(queue, amounts, owner))
		}},
		{"requestWithdrawalsWithPermit", withPermit, func(r *WithdrawalQueueReader) ([]*big.Int, error) {
			return r.CallRequestWithdrawalsWithPermit(t.Context(), bind.NewCallOptions().WithFrom(owner), NewRequestWithdrawalsWithPermitRequest(queue, amounts, owner, permit))
		}},
		{"requestWithdrawalsWstETHWithPermit", wstWithPermit, func(r *WithdrawalQueueReader) ([]*big.Int, error) {
			return r.CallRequestWithdrawalsWstETHWithPermit(t.Context(), bind.NewCallOptions().WithFrom(owner), NewRequestWithdrawalsWithPermitRequest(queue, amounts, owner, permit))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				call := e.Params.([]any)[0].(*rpc.CallArgs)
				require.Equal(t, queue.String(), call.To)
				require.Equal(t, owner.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(ids)
				return nil
			}).Once()

			out, err := tc.call(NewWithdrawalQueueReader(c))
			require.NoError(t, err)
			require.Equal(t, []*big.Int{big.NewInt(145111)}, out)
		})
	}
}

func TestWithdrawalQueueReadsRejectInvalidRequestWithoutRPC(t *testing.T) {
	r := NewWithdrawalQueueReader(mocks.NewClient(t))
	ctx := t.Context()

	for name, call := range map[string]func() (any, error){
		"getWithdrawalRequests":       func() (any, error) { return r.GetWithdrawalRequests(ctx, nil, &WithdrawalRequestsRequest{}) },
		"getWithdrawalStatus":         func() (any, error) { return r.GetWithdrawalStatus(ctx, nil, &WithdrawalStatusRequest{}) },
		"getClaimableEther":           func() (any, error) { return r.GetClaimableEther(ctx, nil, &ClaimableEtherRequest{}) },
		"findCheckpointHints":         func() (any, error) { return r.FindCheckpointHints(ctx, nil, &FindCheckpointHintsRequest{}) },
		"getLastRequestId":            func() (any, error) { return r.GetLastRequestID(ctx, nil, &WithdrawalQueueRequest{}) },
		"getLastFinalizedRequestId":   func() (any, error) { return r.GetLastFinalizedRequestID(ctx, nil, &WithdrawalQueueRequest{}) },
		"getLastCheckpointIndex":      func() (any, error) { return r.GetLastCheckpointIndex(ctx, nil, &WithdrawalQueueRequest{}) },
		"getLockedEtherAmount":        func() (any, error) { return r.GetLockedEtherAmount(ctx, nil, &WithdrawalQueueRequest{}) },
		"unfinalizedRequestNumber":    func() (any, error) { return r.UnfinalizedRequestNumber(ctx, nil, &WithdrawalQueueRequest{}) },
		"unfinalizedStETH":            func() (any, error) { return r.UnfinalizedStETH(ctx, nil, &WithdrawalQueueRequest{}) },
		"bunkerModeSinceTimestamp":    func() (any, error) { return r.BunkerModeSinceTimestamp(ctx, nil, &WithdrawalQueueRequest{}) },
		"MIN_STETH_WITHDRAWAL_AMOUNT": func() (any, error) { return r.MinStETHWithdrawalAmount(ctx, nil, &WithdrawalQueueRequest{}) },
		"MAX_STETH_WITHDRAWAL_AMOUNT": func() (any, error) { return r.MaxStETHWithdrawalAmount(ctx, nil, &WithdrawalQueueRequest{}) },
		"getContractVersion":          func() (any, error) { return r.GetContractVersion(ctx, nil, &WithdrawalQueueRequest{}) },
		"isBunkerModeActive":          func() (any, error) { return r.IsBunkerModeActive(ctx, nil, &WithdrawalQueueRequest{}) },
		"isPaused":                    func() (any, error) { return r.IsPaused(ctx, nil, &WithdrawalQueueRequest{}) },
		"STETH":                       func() (any, error) { return r.StETH(ctx, nil, &WithdrawalQueueRequest{}) },
		"WSTETH":                      func() (any, error) { return r.WstETH(ctx, nil, &WithdrawalQueueRequest{}) },
		"requestWithdrawals":          func() (any, error) { return r.CallRequestWithdrawals(ctx, nil, &RequestWithdrawalsRequest{}) },
		"requestWithdrawalsWstETH":    func() (any, error) { return r.CallRequestWithdrawalsWstETH(ctx, nil, &RequestWithdrawalsRequest{}) },
		"requestWithdrawalsWithPermit": func() (any, error) {
			return r.CallRequestWithdrawalsWithPermit(ctx, nil, &RequestWithdrawalsWithPermitRequest{})
		},
		"requestWithdrawalsWstETHWithPermit": func() (any, error) {
			return r.CallRequestWithdrawalsWstETHWithPermit(ctx, nil, &RequestWithdrawalsWithPermitRequest{})
		},
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.EqualError(t, err, "lido: "+name+": invalid request: contract is nil", name)
	}
}

func TestWithdrawalQueueReadsRejectMalformedResult(t *testing.T) {
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	owner := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(4)
			r := NewWithdrawalQueueReader(c)

			for name, call := range map[string]func() (any, error){
				"getWithdrawalRequests": func() (any, error) {
					return r.GetWithdrawalRequests(t.Context(), nil, NewWithdrawalRequestsRequest(queue, owner))
				},
				"getWithdrawalStatus": func() (any, error) {
					return r.GetWithdrawalStatus(t.Context(), nil, NewWithdrawalStatusRequest(queue, []*big.Int{big.NewInt(1)}))
				},
				"isPaused":         func() (any, error) { return r.IsPaused(t.Context(), nil, NewWithdrawalQueueRequest(queue)) },
				"getLastRequestId": func() (any, error) { return r.GetLastRequestID(t.Context(), nil, NewWithdrawalQueueRequest(queue)) },
			} {
				_, err := call()
				require.ErrorContains(t, err, "lido: "+name+": ", name)
			}
		})
	}
}

func TestWithdrawalQueueReadsMapRevertAndKeepTransportErrors(t *testing.T) {
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	data, err := errInvalidHint.Encode(big.NewInt(3))
	require.NoError(t, err)

	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(data) + `"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", revert)).Once()
	values, err := NewWithdrawalQueueReader(c).GetClaimableEther(t.Context(), nil, NewClaimableEtherRequest(queue, []*big.Int{big.NewInt(7)}, []*big.Int{big.NewInt(3)}))
	require.Nil(t, values)
	require.ErrorIs(t, err, ErrInvalidHint)
	require.ErrorIs(t, err, revert)
	require.ErrorContains(t, err, "lido: getClaimableEther: invalid checkpoint hint: 0xcee778e2")

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	last, err := NewWithdrawalQueueReader(c).GetLastRequestID(t.Context(), nil, NewWithdrawalQueueRequest(queue))
	require.Nil(t, last)
	require.ErrorIs(t, err, dial)
	require.NotErrorIs(t, err, ErrUnknown)
}

func TestWithdrawalQueueWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	recipient := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	amounts := []*big.Int{big.NewInt(1000), big.NewInt(2000)}
	ids := []*big.Int{big.NewInt(7), big.NewInt(9)}
	hints := []*big.Int{big.NewInt(3), big.NewInt(3)}
	sig, err := types.NewSignatureFromRSV(big.NewInt(1), big.NewInt(1), 0)
	require.NoError(t, err)
	permit := NewPermitInput(big.NewInt(3000), big.NewInt(1767225600), sig)
	plain, err := EncodeRequestWithdrawals(amounts, sender)
	require.NoError(t, err)
	wst, err := EncodeRequestWithdrawalsWstETH(amounts, sender)
	require.NoError(t, err)
	withPermit, err := EncodeRequestWithdrawalsWithPermit(amounts, sender, permit)
	require.NoError(t, err)
	wstWithPermit, err := EncodeRequestWithdrawalsWstETHWithPermit(amounts, sender, permit)
	require.NoError(t, err)
	claim, err := EncodeClaimWithdrawal(big.NewInt(7))
	require.NoError(t, err)
	claims, err := EncodeClaimWithdrawals(ids, hints)
	require.NoError(t, err)
	claimsTo, err := EncodeClaimWithdrawalsTo(ids, hints, recipient)
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(6).
		WithGasLimit(300_000).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	for _, tc := range []struct {
		name string
		data []byte
		send func(q *WithdrawalQueue) (core.Transaction, error)
	}{
		{"requestWithdrawals", plain, func(q *WithdrawalQueue) (core.Transaction, error) {
			return q.RequestWithdrawals(t.Context(), bind.NewTransactOptions(key, tmpl), NewRequestWithdrawalsRequest(queue, amounts, sender))
		}},
		{"requestWithdrawalsWstETH", wst, func(q *WithdrawalQueue) (core.Transaction, error) {
			return q.RequestWithdrawalsWstETH(t.Context(), bind.NewTransactOptions(key, tmpl), NewRequestWithdrawalsRequest(queue, amounts, sender))
		}},
		{"requestWithdrawalsWithPermit", withPermit, func(q *WithdrawalQueue) (core.Transaction, error) {
			return q.RequestWithdrawalsWithPermit(t.Context(), bind.NewTransactOptions(key, tmpl), NewRequestWithdrawalsWithPermitRequest(queue, amounts, sender, permit))
		}},
		{"requestWithdrawalsWstETHWithPermit", wstWithPermit, func(q *WithdrawalQueue) (core.Transaction, error) {
			return q.RequestWithdrawalsWstETHWithPermit(t.Context(), bind.NewTransactOptions(key, tmpl), NewRequestWithdrawalsWithPermitRequest(queue, amounts, sender, permit))
		}},
		{"claimWithdrawal", claim, func(q *WithdrawalQueue) (core.Transaction, error) {
			return q.ClaimWithdrawal(t.Context(), bind.NewTransactOptions(key, tmpl), NewClaimWithdrawalRequest(queue, big.NewInt(7)))
		}},
		{"claimWithdrawals", claims, func(q *WithdrawalQueue) (core.Transaction, error) {
			return q.ClaimWithdrawals(t.Context(), bind.NewTransactOptions(key, tmpl), NewClaimWithdrawalsRequest(queue, ids, hints))
		}},
		{"claimWithdrawalsTo", claimsTo, func(q *WithdrawalQueue) (core.Transaction, error) {
			return q.ClaimWithdrawalsTo(t.Context(), bind.NewTransactOptions(key, tmpl), NewClaimWithdrawalsToRequest(queue, ids, hints, recipient))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var raw []byte
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
				raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
				require.NoError(t, err)
				*e.Result.(*string) = core.Keccak256(raw).String()
				return nil
			}).Once()

			signed, err := tc.send(NewWithdrawalQueue(c))
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(queue))
			require.Equal(t, "0", dyn.Value.String())
			require.Equal(t, tc.data, dyn.Data)
			from, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, from.Equal(sender))
		})
	}
}

func TestWithdrawalQueueWritesRejectWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	owner := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	w := NewWithdrawalQueueWriter(mocks.NewClient(t))
	ctx := t.Context()
	paying := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(1))
	one := []*big.Int{big.NewInt(1)}

	for _, tc := range []struct {
		send func() (core.Transaction, error)
		is   error
		want string
	}{
		{func() (core.Transaction, error) {
			return w.RequestWithdrawals(ctx, nil, NewRequestWithdrawalsRequest(queue, nil, owner))
		}, bind.ErrInvalidRequest, "lido: requestWithdrawals: invalid request: amounts is empty"},
		{func() (core.Transaction, error) {
			return w.RequestWithdrawals(ctx, paying, NewRequestWithdrawalsRequest(queue, one, owner))
		}, bind.ErrInvalidRequest, "lido: requestWithdrawals: invalid request: value 1 sent to a nonpayable function"},
		{func() (core.Transaction, error) {
			return w.RequestWithdrawals(ctx, nil, NewRequestWithdrawalsRequest(queue, one, owner))
		}, bind.ErrInvalidOptions, "lido: requestWithdrawals: bind: transact: invalid options: options is nil"},
		{func() (core.Transaction, error) {
			return w.RequestWithdrawalsWstETH(ctx, paying, NewRequestWithdrawalsRequest(queue, one, owner))
		}, bind.ErrInvalidRequest, "lido: requestWithdrawalsWstETH: invalid request: value 1 sent to a nonpayable function"},
		{func() (core.Transaction, error) {
			return w.RequestWithdrawalsWithPermit(ctx, nil, NewRequestWithdrawalsWithPermitRequest(queue, one, owner, nil))
		}, bind.ErrInvalidRequest, "lido: requestWithdrawalsWithPermit: invalid request: permit is nil"},
		{func() (core.Transaction, error) {
			return w.RequestWithdrawalsWstETHWithPermit(ctx, nil, nil)
		}, bind.ErrInvalidRequest, "lido: requestWithdrawalsWstETHWithPermit: invalid request: request is nil"},
		{func() (core.Transaction, error) {
			return w.ClaimWithdrawal(ctx, paying, NewClaimWithdrawalRequest(queue, big.NewInt(7)))
		}, bind.ErrInvalidRequest, "lido: claimWithdrawal: invalid request: value 1 sent to a nonpayable function"},
		{func() (core.Transaction, error) {
			return w.ClaimWithdrawals(ctx, nil, NewClaimWithdrawalsRequest(queue, one, nil))
		}, bind.ErrInvalidRequest, "lido: claimWithdrawals: invalid request: 0 hints for 1 requestIds"},
		{func() (core.Transaction, error) {
			return w.ClaimWithdrawalsTo(ctx, nil, NewClaimWithdrawalsToRequest(queue, one, one, nil))
		}, bind.ErrInvalidRequest, "lido: claimWithdrawalsTo: invalid request: recipient is nil"},
	} {
		signed, err := tc.send()
		require.Nil(t, signed, tc.want)
		require.ErrorIs(t, err, tc.is, tc.want)
		require.EqualError(t, err, tc.want)
	}
}

func TestWithdrawalQueueWritesMapEstimateRevert(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	owner := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	small, err := errRequestAmountTooSmall.Encode(big.NewInt(99))
	require.NoError(t, err)
	notOwner, err := errNotOwner.Encode(sender, owner)
	require.NoError(t, err)
	paused, err := errResumedExpected.Encode()
	require.NoError(t, err)
	packed, err := abi.Pack(abi.NewTypes(abi.String), "ALLOWANCE_EXCEEDED")
	require.NoError(t, err)
	allowance := append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(7).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	for _, tc := range []struct {
		name string
		data []byte
		want error
		send func(w *WithdrawalQueueWriter) (core.Transaction, error)
	}{
		{"too small", small, ErrRequestAmountTooSmall, func(w *WithdrawalQueueWriter) (core.Transaction, error) {
			return w.RequestWithdrawals(t.Context(), bind.NewTransactOptions(key, tmpl), NewRequestWithdrawalsRequest(queue, []*big.Int{big.NewInt(99)}, sender))
		}},
		{"stETH allowance", allowance, erc20.ErrInsufficientAllowance, func(w *WithdrawalQueueWriter) (core.Transaction, error) {
			return w.RequestWithdrawals(t.Context(), bind.NewTransactOptions(key, tmpl), NewRequestWithdrawalsRequest(queue, []*big.Int{big.NewInt(1000)}, sender))
		}},
		{"paused", paused, ErrPaused, func(w *WithdrawalQueueWriter) (core.Transaction, error) {
			return w.RequestWithdrawalsWstETH(t.Context(), bind.NewTransactOptions(key, tmpl), NewRequestWithdrawalsRequest(queue, []*big.Int{big.NewInt(1000)}, sender))
		}},
		{"not owner", notOwner, ErrNotOwner, func(w *WithdrawalQueueWriter) (core.Transaction, error) {
			return w.ClaimWithdrawal(t.Context(), bind.NewTransactOptions(key, tmpl), NewClaimWithdrawalRequest(queue, big.NewInt(7)))
		}},
	} {
		revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(tc.data) + `"`)}
		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
			return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, revert)
		}).Once()

		signed, err := tc.send(NewWithdrawalQueueWriter(c))
		require.Nil(t, signed, tc.name)
		require.ErrorIs(t, err, tc.want, tc.name)
		require.ErrorIs(t, err, revert, tc.name)
	}
}

func TestWithdrawalQueueReturnsSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(11).
		WithGasLimit(150_000).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "nonce too low"}).Twice()

	signed, err := NewWithdrawalQueueWriter(c).ClaimWithdrawal(t.Context(), bind.NewTransactOptions(key, tmpl), NewClaimWithdrawalRequest(queue, big.NewInt(7)))
	require.ErrorContains(t, err, "lido: claimWithdrawal: ")
	require.ErrorContains(t, err, "nonce too low")
	require.NotNil(t, signed)
	require.Equal(t, uint64(11), signed.AddressNonce())
}

func TestWithdrawalQueuePromotesERC721(t *testing.T) {
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	owner := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	ownerOfData, err := erc721.EncodeOwnerOf(big.NewInt(145111))
	require.NoError(t, err)
	word, err := abi.Pack(abi.NewTypes(abi.Address), owner)
	require.NoError(t, err)
	claimed, err := errRequestAlreadyClaimed.Encode(big.NewInt(145110))
	require.NoError(t, err)
	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(claimed) + `"`)}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, queue.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(ownerOfData), call.Data)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
		return nil
	}).Once()
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", revert)).Once()
	q := NewWithdrawalQueue(c)

	got, err := q.OwnerOf(t.Context(), nil, erc721.NewOwnerOfRequest(queue, big.NewInt(145111)))
	require.NoError(t, err)
	require.True(t, got.Equal(owner))
	_, err = q.OwnerOf(t.Context(), nil, erc721.NewOwnerOfRequest(queue, big.NewInt(145110)))
	require.ErrorIs(t, err, erc721.ErrUnknown)
	require.ErrorIs(t, MapRevertError(err), ErrRequestAlreadyClaimed)
}
