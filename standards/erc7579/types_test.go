package erc7579

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4337"
)

func TestConstructorsSetFields(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	module := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	op := &erc4337.UserOperation{Sender: contract}

	e := NewExecution(module, big.NewInt(1), []byte{0x01})
	require.Equal(t, &Execution{Target: module, Value: big.NewInt(1), CallData: []byte{0x01}}, e)
	require.Equal(t, &ContractRequest{Contract: contract}, NewContractRequest(contract))
	require.Equal(t, &SupportsExecutionModeRequest{Contract: contract, Mode: ModeBatch()}, NewSupportsExecutionModeRequest(contract, ModeBatch()))
	require.Equal(t, &ModuleTypeRequest{Contract: contract, ModuleTypeID: big.NewInt(2)}, NewModuleTypeRequest(contract, big.NewInt(2)))
	require.Equal(t, &ModuleRequest{Contract: contract, ModuleTypeID: big.NewInt(3), Module: module, Data: []byte{0x02}}, NewModuleRequest(contract, big.NewInt(3), module, []byte{0x02}))
	require.Equal(t, &ExecuteRequest{Contract: contract, Mode: ModeTrySingle(), ExecutionCalldata: []byte{0x03}}, NewExecuteRequest(contract, ModeTrySingle(), []byte{0x03}))
	require.Equal(t, &ModuleDataRequest{Contract: module, Data: []byte{0x04}}, NewModuleDataRequest(module, []byte{0x04}))
	require.Equal(t, &ValidateUserOpRequest{Contract: module, UserOp: op, UserOpHash: [32]byte{0x05}}, NewValidateUserOpRequest(module, op, [32]byte{0x05}))
	require.Equal(t, &IsValidSignatureWithSenderRequest{Contract: module, Sender: contract, Hash: [32]byte{0x06}, Signature: []byte{0x07}}, NewIsValidSignatureWithSenderRequest(module, contract, [32]byte{0x06}, []byte{0x07}))
	require.Equal(t, &PreCheckRequest{Contract: module, MsgSender: contract, Value: big.NewInt(8), MsgData: []byte{0x09}}, NewPreCheckRequest(module, contract, big.NewInt(8), []byte{0x09}))
	require.Equal(t, &ModuleInstalledEvent{Contract: contract, ModuleTypeID: big.NewInt(4), Module: module}, NewModuleInstalledEvent(contract, big.NewInt(4), module))
	require.Equal(t, &TryExecuteFailEvent{Contract: contract, Index: big.NewInt(1), ReturnData: []byte{0x0a}}, NewTryExecuteFailEvent(contract, big.NewInt(1), []byte{0x0a}))
}

func TestValidateRejectsBadRequests(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)
	cases := []struct {
		name string
		err  error
		msg  string
	}{
		{"execution nil", (*Execution)(nil).Validate(), "execution is nil"},
		{"execution negative value", NewExecution(nil, big.NewInt(-1), nil).Validate(), "value must be a uint256"},
		{"execution oversized value", NewExecution(nil, tooBig, nil).Validate(), "value must be a uint256"},
		{"contract nil request", (*ContractRequest)(nil).Validate(), "request is nil"},
		{"contract nil contract", NewContractRequest(nil).Validate(), "contract is nil"},
		{"supportsExecutionMode nil request", (*SupportsExecutionModeRequest)(nil).Validate(), "request is nil"},
		{"supportsExecutionMode nil contract", NewSupportsExecutionModeRequest(nil, ModeSingle()).Validate(), "contract is nil"},
		{"moduleType nil request", (*ModuleTypeRequest)(nil).Validate(), "request is nil"},
		{"moduleType nil contract", NewModuleTypeRequest(nil, big.NewInt(1)).Validate(), "contract is nil"},
		{"moduleType nil id", NewModuleTypeRequest(contract, nil).Validate(), "moduleTypeId must be a uint256"},
		{"moduleType negative id", NewModuleTypeRequest(contract, big.NewInt(-1)).Validate(), "moduleTypeId must be a uint256"},
		{"moduleType oversized id", NewModuleTypeRequest(contract, tooBig).Validate(), "moduleTypeId must be a uint256"},
		{"module nil request", (*ModuleRequest)(nil).Validate(), "request is nil"},
		{"module nil contract", NewModuleRequest(nil, big.NewInt(1), contract, nil).Validate(), "contract is nil"},
		{"module oversized id", NewModuleRequest(contract, tooBig, contract, nil).Validate(), "moduleTypeId must be a uint256"},
		{"module nil module", NewModuleRequest(contract, big.NewInt(1), nil, nil).Validate(), "module is nil"},
		{"execute nil request", (*ExecuteRequest)(nil).Validate(), "request is nil"},
		{"execute nil contract", NewExecuteRequest(nil, ModeSingle(), []byte{0x01}).Validate(), "contract is nil"},
		{"execute empty calldata", NewExecuteRequest(contract, ModeSingle(), []byte{}).Validate(), "executionCalldata is empty"},
		{"moduleData nil request", (*ModuleDataRequest)(nil).Validate(), "request is nil"},
		{"moduleData nil contract", NewModuleDataRequest(nil, nil).Validate(), "contract is nil"},
		{"validateUserOp nil request", (*ValidateUserOpRequest)(nil).Validate(), "request is nil"},
		{"validateUserOp nil contract", NewValidateUserOpRequest(nil, &erc4337.UserOperation{}, [32]byte{}).Validate(), "contract is nil"},
		{"validateUserOp nil op", NewValidateUserOpRequest(contract, nil, [32]byte{}).Validate(), "userOp is nil"},
		{"isValidSignatureWithSender nil request", (*IsValidSignatureWithSenderRequest)(nil).Validate(), "request is nil"},
		{"isValidSignatureWithSender nil contract", NewIsValidSignatureWithSenderRequest(nil, contract, [32]byte{}, nil).Validate(), "contract is nil"},
		{"isValidSignatureWithSender nil sender", NewIsValidSignatureWithSenderRequest(contract, nil, [32]byte{}, nil).Validate(), "sender is nil"},
		{"preCheck nil request", (*PreCheckRequest)(nil).Validate(), "request is nil"},
		{"preCheck nil contract", NewPreCheckRequest(nil, contract, nil, nil).Validate(), "contract is nil"},
		{"preCheck nil msgSender", NewPreCheckRequest(contract, nil, nil, nil).Validate(), "msgSender is nil"},
		{"preCheck oversized value", NewPreCheckRequest(contract, contract, tooBig, nil).Validate(), "value must be a uint256"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.err, bind.ErrInvalidRequest)
			require.EqualError(t, tc.err, "invalid request: "+tc.msg)
		})
	}
}

func TestValidateAcceptsMinimalRequests(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	require.NoError(t, NewExecution(nil, nil, nil).Validate())
	require.NoError(t, NewExecution(contract, new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1)), nil).Validate())
	require.NoError(t, NewContractRequest(contract).Validate())
	require.NoError(t, NewSupportsExecutionModeRequest(contract, Mode{0xff, 0xff}).Validate())
	require.NoError(t, NewModuleTypeRequest(contract, big.NewInt(0)).Validate())
	require.NoError(t, NewModuleRequest(contract, big.NewInt(ModuleTypeHook), contract, nil).Validate())
	require.NoError(t, NewExecuteRequest(contract, ModeSingle(), []byte{0x00}).Validate())
	require.NoError(t, NewModuleDataRequest(contract, nil).Validate())
	require.NoError(t, NewValidateUserOpRequest(contract, &erc4337.UserOperation{}, [32]byte{}).Validate())
	require.NoError(t, NewIsValidSignatureWithSenderRequest(contract, contract, [32]byte{}, nil).Validate())
	require.NoError(t, NewPreCheckRequest(contract, contract, nil, nil).Validate())
}

func TestModuleErrorUnwrapsToItsSentinel(t *testing.T) {
	module := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	err := NewModuleError(ErrAlreadyInstalledModule, big.NewInt(ModuleTypeValidator), module)
	require.ErrorIs(t, err, ErrAlreadyInstalledModule)
	require.NotErrorIs(t, err, ErrUninstalledModule)
	require.EqualError(t, err, "module already installed: module type 1, module 0x2222222222222222222222222222222222222222")

	var moduleErr *ModuleError
	require.True(t, errors.As(error(err), &moduleErr))
	require.True(t, moduleErr.Module.Equal(module))
}

func TestConstantsReturnCopies(t *testing.T) {
	modeSingleCopy := ModeSingle()
	modeSingleCopy[0] ^= 0xff
	require.NotEqual(t, modeSingleCopy, ModeSingle())
	modeBatchCopy := ModeBatch()
	modeBatchCopy[0] ^= 0xff
	require.NotEqual(t, modeBatchCopy, ModeBatch())
	modeDelegatecallCopy := ModeDelegatecall()
	modeDelegatecallCopy[0] ^= 0xff
	require.NotEqual(t, modeDelegatecallCopy, ModeDelegatecall())
	modeTrySingleCopy := ModeTrySingle()
	modeTrySingleCopy[0] ^= 0xff
	require.NotEqual(t, modeTrySingleCopy, ModeTrySingle())
	modeTryBatchCopy := ModeTryBatch()
	modeTryBatchCopy[0] ^= 0xff
	require.NotEqual(t, modeTryBatchCopy, ModeTryBatch())
	modeTryDelegatecallCopy := ModeTryDelegatecall()
	modeTryDelegatecallCopy[0] ^= 0xff
	require.NotEqual(t, modeTryDelegatecallCopy, ModeTryDelegatecall())
}
