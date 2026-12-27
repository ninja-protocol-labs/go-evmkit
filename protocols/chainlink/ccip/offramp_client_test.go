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

func TestOffRampReadsDecode(t *testing.T) {
	offRamp := types.MustNewAddressFromHex("0xa137536A3BFd81aD6f090981268b8C2818451d41")
	rmn := types.MustNewAddressFromHex("0x99360767a4705f68CcCb9533195B761648d6d807")
	ccv := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	id := types.MustNewHashFromHex("0x6bcaeeed69846ce4df17f60a10f72e950696d630902d5499fabc8e58caaa808e")
	encoded := make([]byte, MessageV1BaseSize)
	encoded[0] = 1

	state, err := abi.Pack(getExecutionStateFn.Outputs(), uint8(2))
	require.NoError(t, err)
	ccvs, err := abi.Pack(getCCVsForMessageFn.Outputs(), []any{ccv}, []any{rmn, ccv}, uint8(1))
	require.NoError(t, err)
	static, err := abi.Pack(offRampGetStaticConfigFn.Outputs(), []any{uint64(10344971235874465080), uint16(5000), rmn, ccv, uint32(12000)})
	require.NoError(t, err)
	source, err := abi.Pack(getSourceChainConfigFn.Outputs(), []any{rmn, true, []any{offRamp.Bytes()}, []any{ccv}, []any{}})
	require.NoError(t, err)
	tv, err := abi.Pack(typeAndVersionFn.Outputs(), "OffRamp 2.0.0")
	require.NoError(t, err)
	stateCall, err := EncodeGetExecutionState(id)
	require.NoError(t, err)
	ccvsCall, err := EncodeGetCCVsForMessage(encoded)
	require.NoError(t, err)
	sourceCall, err := EncodeGetSourceChainConfig(16015286601757825753)
	require.NoError(t, err)

	calls := []string{encoding.Hex.EncodePrefixed(stateCall), encoding.Hex.EncodePrefixed(ccvsCall), encoding.Hex.EncodePrefixed(EncodeOffRampGetStaticConfig()), encoding.Hex.EncodePrefixed(sourceCall), encoding.Hex.EncodePrefixed(EncodeTypeAndVersion())}
	results := []string{encoding.Hex.EncodePrefixed(state), encoding.Hex.EncodePrefixed(ccvs), encoding.Hex.EncodePrefixed(static), encoding.Hex.EncodePrefixed(source), encoding.Hex.EncodePrefixed(tv)}
	n := 0
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, offRamp.String(), call.To)
		require.Equal(t, calls[n], call.Data)
		*e.Result.(*string) = results[n]
		n++
		return nil
	}).Times(5)
	r := NewOffRamp(c)
	ctx := t.Context()

	s, err := r.GetExecutionState(ctx, nil, NewMessageIDRequest(offRamp, id))
	require.NoError(t, err)
	require.Equal(t, ExecutionStateSuccess, s)
	require.Equal(t, "SUCCESS", s.String())

	m, err := r.GetCCVsForMessage(ctx, nil, NewEncodedMessageRequest(offRamp, encoded))
	require.NoError(t, err)
	require.Len(t, m.RequiredCCVs, 1)
	require.Len(t, m.OptionalCCVs, 2)
	require.Equal(t, uint8(1), m.Threshold)

	sc, err := r.GetStaticConfig(ctx, nil, NewContractRequest(offRamp))
	require.NoError(t, err)
	require.Equal(t, uint64(10344971235874465080), sc.LocalChainSelector)
	require.Equal(t, uint16(5000), sc.GasForCallExactCheck)
	require.True(t, sc.RMNRemote.Equal(rmn))
	require.True(t, sc.TokenAdminRegistry.Equal(ccv))
	require.Equal(t, uint32(12000), sc.MaxGasBufferToUpdateState)

	src, err := r.GetSourceChainConfig(ctx, nil, NewChainRequest(offRamp, 16015286601757825753))
	require.NoError(t, err)
	require.True(t, src.Router.Equal(rmn))
	require.True(t, src.IsEnabled)
	require.Equal(t, [][]byte{offRamp.Bytes()}, src.OnRamps)
	require.Len(t, src.DefaultCCVs, 1)
	require.Empty(t, src.LaneMandatedCCVs)

	version, err := r.TypeAndVersion(ctx, nil, NewContractRequest(offRamp))
	require.NoError(t, err)
	require.Equal(t, "OffRamp 2.0.0", version)
}

func TestOffRampValidationAndStates(t *testing.T) {
	offRamp := types.MustNewAddressFromHex("0xa137536A3BFd81aD6f090981268b8C2818451d41")
	r := NewOffRamp(mocks.NewClient(t))
	ctx := t.Context()
	_, err := r.GetExecutionState(ctx, nil, NewMessageIDRequest(offRamp, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.GetCCVsForMessage(ctx, nil, NewEncodedMessageRequest(offRamp, []byte{1}))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.GetSourceChainConfig(ctx, nil, NewChainRequest(offRamp, 0))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.Execute(ctx, nil, NewExecuteRequest(offRamp, make([]byte, MessageV1BaseSize), make([]types.Address, 1), nil, 0))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.Execute(ctx, nil, NewExecuteRequest(nil, make([]byte, MessageV1BaseSize), nil, nil, 0))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)

	bad, err := abi.Pack(getExecutionStateFn.Outputs(), uint8(4))
	require.NoError(t, err)
	_, err = DecodeGetExecutionState(bad)
	require.ErrorContains(t, err, "state 4, not at most 3")
	require.Equal(t, "UNTOUCHED", ExecutionStateUntouched.String())
	require.Equal(t, "IN_PROGRESS", ExecutionStateInProgress.String())
	require.Equal(t, "FAILURE", ExecutionStateFailure.String())
	require.Equal(t, "MessageExecutionState(9)", MessageExecutionState(9).String())

	execute, err := EncodeExecute([]byte{1}, []types.Address{*offRamp}, [][]byte{{2}}, 7)
	require.NoError(t, err)
	require.Equal(t, "0x3b81ab9b", encoding.Hex.EncodePrefixed(execute[:4]))
	vals, err := executeFn.DecodeCall(execute)
	require.NoError(t, err)
	require.Len(t, vals, 4)
	require.Equal(t, uint32(7), vals[3])
	_, err = DecodeGetCCVsForMessage([]byte{1})
	require.Error(t, err)
	_, err = DecodeOffRampGetStaticConfig([]byte{1})
	require.Error(t, err)
	_, err = DecodeGetSourceChainConfig([]byte{1})
	require.Error(t, err)
}
