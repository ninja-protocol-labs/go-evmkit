package erc7821

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestNewCall(t *testing.T) {
	to := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	require.Equal(t, &Call{To: to, Value: big.NewInt(1), Data: []byte{0x01}}, NewCall(to, big.NewInt(1), []byte{0x01}))
}

func TestCallValidate(t *testing.T) {
	for _, tc := range []struct {
		name string
		call *Call
		want string
	}{
		{"nil call", nil, "invalid request: call is nil"},
		{"self call", &Call{}, ""},
		{"zero value", NewCall(types.ZeroAddress(), big.NewInt(0), nil), ""},
		{"max uint256", NewCall(nil, new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1)), nil), ""},
		{"negative value", NewCall(nil, big.NewInt(-1), nil), "invalid request: value must be a uint256"},
		{"value over uint256", NewCall(nil, new(big.Int).Lsh(big.NewInt(1), 256), nil), "invalid request: value must be a uint256"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestNewSupportsExecutionModeRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	require.Equal(t, &SupportsExecutionModeRequest{Contract: contract, Mode: ModeBatch()}, NewSupportsExecutionModeRequest(contract, ModeBatch()))
}

func TestSupportsExecutionModeRequestValidate(t *testing.T) {
	for _, tc := range []struct {
		name string
		req  *SupportsExecutionModeRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"nil contract", NewSupportsExecutionModeRequest(nil, ModeBatch()), "invalid request: contract is nil"},
		{"zero mode", NewSupportsExecutionModeRequest(types.ZeroAddress(), Mode{}), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestNewExecuteRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	require.Equal(t, &ExecuteRequest{Contract: contract, Mode: ModeBatch(), ExecutionData: []byte{0x01}}, NewExecuteRequest(contract, ModeBatch(), []byte{0x01}))
}

func TestExecuteRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	for _, tc := range []struct {
		name string
		req  *ExecuteRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"nil contract", NewExecuteRequest(nil, ModeBatch(), []byte{0x01}), "invalid request: contract is nil"},
		{"nil execution data", NewExecuteRequest(contract, ModeBatch(), nil), "invalid request: executionData is empty"},
		{"empty execution data", NewExecuteRequest(contract, ModeBatch(), []byte{}), "invalid request: executionData is empty"},
		{"valid", NewExecuteRequest(contract, ModeBatchOfBatches(), []byte{0x01}), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestConstantsReturnCopies(t *testing.T) {
	modeBatchCopy := ModeBatch()
	modeBatchCopy[0] ^= 0xff
	require.NotEqual(t, modeBatchCopy, ModeBatch())
	modeBatchWithOpDataCopy := ModeBatchWithOpData()
	modeBatchWithOpDataCopy[0] ^= 0xff
	require.NotEqual(t, modeBatchWithOpDataCopy, ModeBatchWithOpData())
	modeBatchOfBatchesCopy := ModeBatchOfBatches()
	modeBatchOfBatchesCopy[0] ^= 0xff
	require.NotEqual(t, modeBatchOfBatchesCopy, ModeBatchOfBatches())
}
