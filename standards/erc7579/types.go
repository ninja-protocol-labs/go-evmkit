package erc7579

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4337"
)

// Module type ids every account, module and tool must agree on.
const (
	ModuleTypeValidator = 1
	ModuleTypeExecutor  = 2
	ModuleTypeFallback  = 3
	ModuleTypeHook      = 4
)

// ValidationSuccess and ValidationFailed are validateUserOp's plain results, while anything else packs a time range or aggregator.
const (
	ValidationSuccess = 0
	ValidationFailed  = 1
)

// CallType is the first byte of a Mode.
type CallType byte

const (
	CallTypeSingle       CallType = 0x00
	CallTypeBatch        CallType = 0x01
	CallTypeStatic       CallType = 0xfe
	CallTypeDelegatecall CallType = 0xff
)

// ExecType is the second byte of a Mode: revert on failure, or try and carry on.
type ExecType byte

const (
	ExecTypeDefault ExecType = 0x00
	ExecTypeTry     ExecType = 0x01
)

// Mode is an execution mode word: callType ‖ execType ‖ 4 unused ‖ modeSelector ‖ 22-byte modePayload.
type Mode [32]byte

// NewMode packs a Mode, leaving the 4 unused bytes zero.
func NewMode(callType CallType, execType ExecType, selector [4]byte, payload [22]byte) Mode {
	var m Mode
	m[0] = byte(callType)
	m[1] = byte(execType)
	copy(m[6:10], selector[:])
	copy(m[10:], payload[:])
	return m
}

var (
	modeSingle          = NewMode(CallTypeSingle, ExecTypeDefault, [4]byte{}, [22]byte{})
	modeBatch           = NewMode(CallTypeBatch, ExecTypeDefault, [4]byte{}, [22]byte{})
	modeDelegatecall    = NewMode(CallTypeDelegatecall, ExecTypeDefault, [4]byte{}, [22]byte{})
	modeTrySingle       = NewMode(CallTypeSingle, ExecTypeTry, [4]byte{}, [22]byte{})
	modeTryBatch        = NewMode(CallTypeBatch, ExecTypeTry, [4]byte{}, [22]byte{})
	modeTryDelegatecall = NewMode(CallTypeDelegatecall, ExecTypeTry, [4]byte{}, [22]byte{})
)

// ModeSingle returns the single-call mode with default exec type.
func ModeSingle() Mode {
	return modeSingle
}

// ModeBatch returns the batch mode with default exec type.
func ModeBatch() Mode {
	return modeBatch
}

// ModeDelegatecall returns the delegatecall mode with default exec type.
func ModeDelegatecall() Mode {
	return modeDelegatecall
}

// ModeTrySingle returns the single-call mode with try exec type.
func ModeTrySingle() Mode {
	return modeTrySingle
}

// ModeTryBatch returns the batch mode with try exec type.
func ModeTryBatch() Mode {
	return modeTryBatch
}

// ModeTryDelegatecall returns the delegatecall mode with try exec type.
func ModeTryDelegatecall() Mode {
	return modeTryDelegatecall
}

// CallType returns the call type in byte 0.
func (m Mode) CallType() CallType {
	return CallType(m[0])
}

// ExecType returns the exec type in byte 1.
func (m Mode) ExecType() ExecType {
	return ExecType(m[1])
}

// Selector returns the mode selector in bytes 6 to 9.
func (m Mode) Selector() [4]byte {
	return [4]byte(m[6:10])
}

// Payload returns the mode payload in bytes 10 to 31.
func (m Mode) Payload() [22]byte {
	return [22]byte(m[10:])
}

// Execution is one batch entry, and a nil Target encodes the zero address that OpenZeppelin accounts treat as themselves.
type Execution struct {
	Target   *types.Address
	Value    *big.Int
	CallData []byte
}

func NewExecution(target *types.Address, value *big.Int, callData []byte) *Execution {
	return &Execution{
		Target:   target,
		Value:    value,
		CallData: callData,
	}
}

func (e *Execution) Validate() error {
	if e == nil {
		return fmt.Errorf("%w: execution is nil", bind.ErrInvalidRequest)
	}

	if e.Value != nil && !ops.IsUint(e.Value, 256) {
		return fmt.Errorf("%w: value must be a uint256", bind.ErrInvalidRequest)
	}

	return nil
}

func (e *Execution) tuple() []any {
	target := e.Target
	if target == nil {
		target = types.ZeroAddress()
	}

	value := ops.BigOrZero(e.Value)

	callData := e.CallData
	if callData == nil {
		callData = []byte{}
	}

	return []any{target, value, callData}
}

// ContractRequest targets a contract with no arguments.
type ContractRequest struct {
	Contract *types.Address
}

func NewContractRequest(contract *types.Address) *ContractRequest {
	return &ContractRequest{
		Contract: contract,
	}
}

func (r *ContractRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SupportsExecutionModeRequest is supportsExecutionMode(mode)'s input on Contract.
type SupportsExecutionModeRequest struct {
	Contract *types.Address
	Mode     Mode
}

func NewSupportsExecutionModeRequest(contract *types.Address, mode Mode) *SupportsExecutionModeRequest {
	return &SupportsExecutionModeRequest{
		Contract: contract,
		Mode:     mode,
	}
}

func (r *SupportsExecutionModeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ModuleTypeRequest is supportsModule(moduleTypeId) on an account or isModuleType(moduleTypeId) on a module.
type ModuleTypeRequest struct {
	Contract     *types.Address
	ModuleTypeID *big.Int
}

func NewModuleTypeRequest(contract *types.Address, moduleTypeID *big.Int) *ModuleTypeRequest {
	return &ModuleTypeRequest{
		Contract:     contract,
		ModuleTypeID: moduleTypeID,
	}
}

func (r *ModuleTypeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ModuleTypeID, 256) {
		return fmt.Errorf("%w: moduleTypeId must be a uint256", bind.ErrInvalidRequest)
	}

	return nil
}

// ModuleRequest is installModule, uninstallModule or isModuleInstalled on Contract, with Data as initData, deInitData or additionalContext.
type ModuleRequest struct {
	Contract     *types.Address
	ModuleTypeID *big.Int
	Module       *types.Address
	Data         []byte
}

func NewModuleRequest(contract *types.Address, moduleTypeID *big.Int, module *types.Address, data []byte) *ModuleRequest {
	return &ModuleRequest{
		Contract:     contract,
		ModuleTypeID: moduleTypeID,
		Module:       module,
		Data:         data,
	}
}

func (r *ModuleRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ModuleTypeID, 256) {
		return fmt.Errorf("%w: moduleTypeId must be a uint256", bind.ErrInvalidRequest)
	}

	if r.Module == nil {
		return fmt.Errorf("%w: module is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ExecuteRequest is execute or executeFromExecutor on Contract, with ExecutionCalldata built by the Encode*Execution helpers.
type ExecuteRequest struct {
	Contract          *types.Address
	Mode              Mode
	ExecutionCalldata []byte
}

func NewExecuteRequest(contract *types.Address, mode Mode, executionCalldata []byte) *ExecuteRequest {
	return &ExecuteRequest{
		Contract:          contract,
		Mode:              mode,
		ExecutionCalldata: executionCalldata,
	}
}

func (r *ExecuteRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.ExecutionCalldata) == 0 {
		return fmt.Errorf("%w: executionCalldata is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// ModuleDataRequest is onInstall(data), onUninstall(data) or postCheck(hookData) on module Contract.
type ModuleDataRequest struct {
	Contract *types.Address
	Data     []byte
}

func NewModuleDataRequest(contract *types.Address, data []byte) *ModuleDataRequest {
	return &ModuleDataRequest{
		Contract: contract,
		Data:     data,
	}
}

func (r *ModuleDataRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ValidateUserOpRequest is validateUserOp(userOp, userOpHash) on validator Contract, called by the account.
type ValidateUserOpRequest struct {
	Contract   *types.Address
	UserOp     *erc4337.UserOperation
	UserOpHash [32]byte
}

func NewValidateUserOpRequest(contract *types.Address, userOp *erc4337.UserOperation, userOpHash [32]byte) *ValidateUserOpRequest {
	return &ValidateUserOpRequest{
		Contract:   contract,
		UserOp:     userOp,
		UserOpHash: userOpHash,
	}
}

func (r *ValidateUserOpRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.UserOp == nil {
		return fmt.Errorf("%w: userOp is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// IsValidSignatureWithSenderRequest is isValidSignatureWithSender(sender, hash, signature) on validator Contract, called by the account.
type IsValidSignatureWithSenderRequest struct {
	Contract  *types.Address
	Sender    *types.Address
	Hash      [32]byte
	Signature []byte
}

func NewIsValidSignatureWithSenderRequest(contract, sender *types.Address, hash [32]byte, signature []byte) *IsValidSignatureWithSenderRequest {
	return &IsValidSignatureWithSenderRequest{
		Contract:  contract,
		Sender:    sender,
		Hash:      hash,
		Signature: signature,
	}
}

func (r *IsValidSignatureWithSenderRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Sender == nil {
		return fmt.Errorf("%w: sender is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// PreCheckRequest is preCheck(msgSender, value, msgData) on hook Contract, called by the account.
type PreCheckRequest struct {
	Contract  *types.Address
	MsgSender *types.Address
	Value     *big.Int
	MsgData   []byte
}

func NewPreCheckRequest(contract, msgSender *types.Address, value *big.Int, msgData []byte) *PreCheckRequest {
	return &PreCheckRequest{
		Contract:  contract,
		MsgSender: msgSender,
		Value:     value,
		MsgData:   msgData,
	}
}

func (r *PreCheckRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.MsgSender == nil {
		return fmt.Errorf("%w: msgSender is nil", bind.ErrInvalidRequest)
	}

	if r.Value != nil && !ops.IsUint(r.Value, 256) {
		return fmt.Errorf("%w: value must be a uint256", bind.ErrInvalidRequest)
	}

	return nil
}

// ModuleInstalledEvent is ModuleInstalled or ModuleUninstalled emitted by account Contract.
type ModuleInstalledEvent struct {
	Contract     *types.Address
	ModuleTypeID *big.Int
	Module       *types.Address
}

func NewModuleInstalledEvent(contract *types.Address, moduleTypeID *big.Int, module *types.Address) *ModuleInstalledEvent {
	return &ModuleInstalledEvent{
		Contract:     contract,
		ModuleTypeID: moduleTypeID,
		Module:       module,
	}
}

// TryExecuteFailEvent is OpenZeppelin's ERC7579TryExecuteFail: entry Index of a try-mode execution reverted with ReturnData.
type TryExecuteFailEvent struct {
	Contract   *types.Address
	Index      *big.Int
	ReturnData []byte
}

func NewTryExecuteFailEvent(contract *types.Address, index *big.Int, returnData []byte) *TryExecuteFailEvent {
	return &TryExecuteFailEvent{
		Contract:   contract,
		Index:      index,
		ReturnData: returnData,
	}
}

// ModuleError is a module revert naming the module type and module: mismatched type, not installed, or already installed.
type ModuleError struct {
	Err          error
	ModuleTypeID *big.Int
	Module       *types.Address
}

func NewModuleError(err error, moduleTypeID *big.Int, module *types.Address) *ModuleError {
	return &ModuleError{
		Err:          err,
		ModuleTypeID: moduleTypeID,
		Module:       module,
	}
}

// Error formats the revert with its decoded arguments.
func (e *ModuleError) Error() string {
	return fmt.Sprintf("%s: module type %s, module %s", e.Err, e.ModuleTypeID, e.Module)
}

// Unwrap returns Err, the sentinel for this revert, so errors.Is matches it.
func (e *ModuleError) Unwrap() error {
	return e.Err
}
