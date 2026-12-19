package erc7579

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4337"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// ERC-165 ids of the account and module interfaces, each the XOR of its own selectors.
var (
	IERC7579ExecutionID     = [4]byte{0x3f, 0x3f, 0x95, 0x37}
	IERC7579AccountConfigID = [4]byte{0xbe, 0x1d, 0x6c, 0xf6}
	IERC7579ModuleConfigID  = [4]byte{0x23, 0x2d, 0xbb, 0x4a}
	IERC7579ModuleID        = [4]byte{0x0b, 0x20, 0x17, 0xf2}
	IERC7579ValidatorID     = [4]byte{0x62, 0x51, 0xd0, 0xed}
	IERC7579HookID          = [4]byte{0xc1, 0xb4, 0x97, 0xff}
)

var (
	executionT  = abi.Tuple(abi.Address, abi.Uint256, abi.Bytes)
	batchTypes  = abi.NewTypes(abi.Slice(executionT))
	packedOpT   = abi.Tuple(abi.Address, abi.Uint256, abi.Bytes, abi.Bytes, abi.Bytes32, abi.Uint256, abi.Bytes32, abi.Bytes, abi.Bytes)
	moduleTypes = abi.NewTypes(abi.Uint256, abi.Address, abi.Bytes)

	executeFn               = abi.NewFunction("execute", abi.NewTypes(abi.Bytes32, abi.Bytes), nil)
	executeFromExecutorFn   = abi.NewFunction("executeFromExecutor", abi.NewTypes(abi.Bytes32, abi.Bytes), abi.NewTypes(abi.Slice(abi.Bytes)))
	accountIDFn             = abi.NewFunction("accountId", nil, abi.NewTypes(abi.String))
	supportsExecutionModeFn = abi.NewFunction("supportsExecutionMode", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Bool))
	supportsModuleFn        = abi.NewFunction("supportsModule", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Bool))
	installModuleFn         = abi.NewFunction("installModule", moduleTypes, nil)
	uninstallModuleFn       = abi.NewFunction("uninstallModule", moduleTypes, nil)
	isModuleInstalledFn     = abi.NewFunction("isModuleInstalled", moduleTypes, abi.NewTypes(abi.Bool))

	onInstallFn                  = abi.NewFunction("onInstall", abi.NewTypes(abi.Bytes), nil)
	onUninstallFn                = abi.NewFunction("onUninstall", abi.NewTypes(abi.Bytes), nil)
	isModuleTypeFn               = abi.NewFunction("isModuleType", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Bool))
	validateUserOpFn             = abi.NewFunction("validateUserOp", abi.NewTypes(packedOpT, abi.Bytes32), abi.NewTypes(abi.Uint256))
	isValidSignatureWithSenderFn = abi.NewFunction("isValidSignatureWithSender", abi.NewTypes(abi.Address, abi.Bytes32, abi.Bytes), abi.NewTypes(abi.Bytes4))
	preCheckFn                   = abi.NewFunction("preCheck", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes), abi.NewTypes(abi.Bytes))
	postCheckFn                  = abi.NewFunction("postCheck", abi.NewTypes(abi.Bytes), nil)
)

var (
	moduleInstalledEvent   = abi.NewEvent("ModuleInstalled", []abi.EventParam{{Type: abi.Uint256}, {Type: abi.Address}}, false)
	moduleUninstalledEvent = abi.NewEvent("ModuleUninstalled", []abi.EventParam{{Type: abi.Uint256}, {Type: abi.Address}}, false)
	tryExecuteFailEvent    = abi.NewEvent("ERC7579TryExecuteFail", []abi.EventParam{{Type: abi.Uint256}, {Type: abi.Bytes}}, false)
)

// OpenZeppelin AccountERC7579 errors, since the spec defines none.
var (
	errAccountUnauthorized      = abi.NewError("AccountUnauthorized", abi.NewTypes(abi.Address))
	errUnsupportedCallType      = abi.NewError("ERC7579UnsupportedCallType", abi.NewTypes(abi.Bytes1))
	errUnsupportedExecType      = abi.NewError("ERC7579UnsupportedExecType", abi.NewTypes(abi.Bytes1))
	errMismatchedModuleTypeID   = abi.NewError("ERC7579MismatchedModuleTypeId", abi.NewTypes(abi.Uint256, abi.Address))
	errUninstalledModule        = abi.NewError("ERC7579UninstalledModule", abi.NewTypes(abi.Uint256, abi.Address))
	errAlreadyInstalledModule   = abi.NewError("ERC7579AlreadyInstalledModule", abi.NewTypes(abi.Uint256, abi.Address))
	errUnsupportedModuleType    = abi.NewError("ERC7579UnsupportedModuleType", abi.NewTypes(abi.Uint256))
	errDecodingError            = abi.NewError("ERC7579DecodingError", nil)
	errMissingFallbackHandler   = abi.NewError("ERC7579MissingFallbackHandler", abi.NewTypes(abi.Bytes4))
	errCannotDecodeFallbackData = abi.NewError("ERC7579CannotDecodeFallbackData", nil)
	errHookModuleAlreadyPresent = abi.NewError("ERC7579HookModuleAlreadyPresent", abi.NewTypes(abi.Address))
)

// Sentinels for OpenZeppelin AccountERC7579 reverts, where a revert from an executed call bubbles up unmapped.
var (
	ErrUnauthorized             = errors.New("account unauthorized")
	ErrUnsupportedCallType      = errors.New("unsupported call type")
	ErrUnsupportedExecType      = errors.New("unsupported exec type")
	ErrMismatchedModuleTypeID   = errors.New("mismatched module type id")
	ErrUninstalledModule        = errors.New("module not installed")
	ErrAlreadyInstalledModule   = errors.New("module already installed")
	ErrUnsupportedModuleType    = errors.New("unsupported module type")
	ErrDecoding                 = errors.New("execution calldata decoding error")
	ErrMissingFallbackHandler   = errors.New("missing fallback handler")
	ErrCannotDecodeFallbackData = errors.New("cannot decode fallback data")
	ErrHookModuleAlreadyPresent = errors.New("hook module already present")
	ErrUnknown                  = errors.New("unknown revert")
)

// EncodeSingleExecution returns abi.encodePacked(target, value, callData) for CallTypeSingle.
func EncodeSingleExecution(target *types.Address, value *big.Int, callData []byte) ([]byte, error) {
	if err := NewExecution(target, value, callData).Validate(); err != nil {
		return nil, fmt.Errorf("erc7579: encodeSingleExecution: %w", err)
	}
	if target == nil {
		target = types.ZeroAddress()
	}
	if value == nil {
		value = new(big.Int)
	}

	out := make([]byte, 0, 52+len(callData))
	out = append(out, target.Bytes()...)
	out = append(out, value.FillBytes(make([]byte, 32))...)
	return append(out, callData...), nil
}

// DecodeSingleExecution splits a CallTypeSingle executionCalldata into its target, value and callData.
func DecodeSingleExecution(data []byte) (*Execution, error) {
	if len(data) < 52 {
		return nil, fmt.Errorf("erc7579: decodeSingleExecution: %d bytes, want at least 52", len(data))
	}

	return NewExecution(types.NewAddressFromBytes(data[:20]), new(big.Int).SetBytes(data[20:52]), append([]byte{}, data[52:]...)), nil
}

// EncodeDelegatecallExecution returns abi.encodePacked(target, callData) for CallTypeDelegatecall, where a nil target encodes the zero address.
func EncodeDelegatecallExecution(target *types.Address, callData []byte) []byte {
	if target == nil {
		target = types.ZeroAddress()
	}
	return append(append(make([]byte, 0, 20+len(callData)), target.Bytes()...), callData...)
}

// DecodeDelegatecallExecution splits a CallTypeDelegatecall executionCalldata into its target and callData.
func DecodeDelegatecallExecution(data []byte) (*types.Address, []byte, error) {
	if len(data) < 20 {
		return nil, nil, fmt.Errorf("erc7579: decodeDelegatecallExecution: %d bytes, want at least 20", len(data))
	}

	return types.NewAddressFromBytes(data[:20]), append([]byte{}, data[20:]...), nil
}

// EncodeBatchExecution returns abi.encode(executions) for CallTypeBatch.
func EncodeBatchExecution(executions []Execution) ([]byte, error) {
	tuples := make([][]any, len(executions))
	for i := range executions {
		if err := (&executions[i]).Validate(); err != nil {
			return nil, fmt.Errorf("erc7579: encodeBatchExecution: executions[%d]: %w", i, err)
		}
		tuples[i] = (&executions[i]).tuple()
	}

	data, err := abi.Pack(batchTypes, tuples)
	if err != nil {
		return nil, fmt.Errorf("erc7579: encodeBatchExecution: %w", err)
	}
	return data, nil
}

// DecodeBatchExecution decodes a CallTypeBatch executionCalldata.
func DecodeBatchExecution(data []byte) ([]Execution, error) {
	out, err := abi.Unpack(batchTypes, data)
	if err != nil {
		return nil, fmt.Errorf("erc7579: decodeBatchExecution: %w", err)
	}

	elems, ok := out[0].([]any)
	if !ok {
		return nil, fmt.Errorf("erc7579: decodeBatchExecution: unexpected executions type %T", out[0])
	}
	executions := make([]Execution, len(elems))
	for i, e := range elems {
		fields, ok := e.([]any)
		if !ok || len(fields) != 3 {
			return nil, fmt.Errorf("erc7579: decodeBatchExecution: executions[%d]: unexpected type %T", i, e)
		}
		target, ok := fields[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc7579: decodeBatchExecution: executions[%d]: unexpected target type %T", i, fields[0])
		}
		value, ok := fields[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc7579: decodeBatchExecution: executions[%d]: unexpected value type %T", i, fields[1])
		}
		callData, ok := fields[2].([]byte)
		if !ok {
			return nil, fmt.Errorf("erc7579: decodeBatchExecution: executions[%d]: unexpected callData type %T", i, fields[2])
		}
		executions[i] = Execution{Target: target, Value: value, CallData: callData}
	}
	return executions, nil
}

// EncodeExecute returns the calldata for execute(mode, executionCalldata), also a UserOperation's callData.
func EncodeExecute(mode Mode, executionCalldata []byte) ([]byte, error) {
	data, err := executeFn.EncodeCall(mode[:], executionCalldata)
	if err != nil {
		return nil, fmt.Errorf("erc7579: encodeExecute: %w", err)
	}
	return data, nil
}

// EncodeExecuteFromExecutor returns the calldata for executeFromExecutor(mode, executionCalldata).
func EncodeExecuteFromExecutor(mode Mode, executionCalldata []byte) ([]byte, error) {
	data, err := executeFromExecutorFn.EncodeCall(mode[:], executionCalldata)
	if err != nil {
		return nil, fmt.Errorf("erc7579: encodeExecuteFromExecutor: %w", err)
	}
	return data, nil
}

// DecodeExecute decodes execute or executeFromExecutor calldata into its mode and executionCalldata.
func DecodeExecute(calldata []byte) (Mode, []byte, error) {
	if len(calldata) < 4 {
		return Mode{}, nil, fmt.Errorf("erc7579: decodeExecute: calldata shorter than a selector")
	}

	fn := executeFn
	if [4]byte(calldata[:4]) == executeFromExecutorFn.Selector() {
		fn = executeFromExecutorFn
	}
	out, err := fn.DecodeCall(calldata)
	if err != nil {
		return Mode{}, nil, fmt.Errorf("erc7579: decodeExecute: %w", err)
	}

	modeBytes, ok := out[0].([]byte)
	if !ok || len(modeBytes) != len(Mode{}) {
		return Mode{}, nil, fmt.Errorf("erc7579: decodeExecute: unexpected mode type %T", out[0])
	}
	executionCalldata, ok := out[1].([]byte)
	if !ok {
		return Mode{}, nil, fmt.Errorf("erc7579: decodeExecute: unexpected executionCalldata type %T", out[1])
	}
	return Mode(modeBytes), executionCalldata, nil
}

// DecodeExecuteFromExecutor decodes executeFromExecutor's returnData, one entry per execution.
func DecodeExecuteFromExecutor(data []byte) ([][]byte, error) {
	out, err := executeFromExecutorFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("erc7579: decodeExecuteFromExecutor: %w", err)
	}

	returnData := make([][]byte, len(out))
	for i, e := range out {
		b, ok := e.([]byte)
		if !ok {
			return nil, fmt.Errorf("erc7579: decodeExecuteFromExecutor: returnData[%d]: unexpected type %T", i, e)
		}
		returnData[i] = b
	}
	return returnData, nil
}

// EncodeAccountID returns the calldata for accountId().
func EncodeAccountID() []byte {
	return accountIDFn.SelectorBytes()
}

// DecodeAccountID decodes accountId's vendorname.accountname.semver string.
func DecodeAccountID(data []byte) (string, error) {
	out, err := accountIDFn.DecodeSingleReturn[string](data)
	if err != nil {
		return "", fmt.Errorf("erc7579: decodeAccountID: %w", err)
	}
	return out, nil
}

// EncodeSupportsExecutionMode returns the calldata for supportsExecutionMode(mode).
func EncodeSupportsExecutionMode(mode Mode) ([]byte, error) {
	data, err := supportsExecutionModeFn.EncodeCall(mode[:])
	if err != nil {
		return nil, fmt.Errorf("erc7579: encodeSupportsExecutionMode: %w", err)
	}
	return data, nil
}

// EncodeSupportsModule returns the calldata for supportsModule(moduleTypeId).
func EncodeSupportsModule(moduleTypeID *big.Int) ([]byte, error) {
	data, err := supportsModuleFn.EncodeCall(moduleTypeID)
	if err != nil {
		return nil, fmt.Errorf("erc7579: encodeSupportsModule: %w", err)
	}
	return data, nil
}

// EncodeInstallModule returns the calldata for installModule(moduleTypeId, module, initData).
func EncodeInstallModule(moduleTypeID *big.Int, module *types.Address, initData []byte) ([]byte, error) {
	if initData == nil {
		initData = []byte{}
	}
	data, err := installModuleFn.EncodeCall(moduleTypeID, module, initData)
	if err != nil {
		return nil, fmt.Errorf("erc7579: encodeInstallModule: %w", err)
	}
	return data, nil
}

// EncodeUninstallModule returns the calldata for uninstallModule(moduleTypeId, module, deInitData).
func EncodeUninstallModule(moduleTypeID *big.Int, module *types.Address, deInitData []byte) ([]byte, error) {
	if deInitData == nil {
		deInitData = []byte{}
	}
	data, err := uninstallModuleFn.EncodeCall(moduleTypeID, module, deInitData)
	if err != nil {
		return nil, fmt.Errorf("erc7579: encodeUninstallModule: %w", err)
	}
	return data, nil
}

// EncodeIsModuleInstalled returns the calldata for isModuleInstalled(moduleTypeId, module, additionalContext).
func EncodeIsModuleInstalled(moduleTypeID *big.Int, module *types.Address, additionalContext []byte) ([]byte, error) {
	if additionalContext == nil {
		additionalContext = []byte{}
	}
	data, err := isModuleInstalledFn.EncodeCall(moduleTypeID, module, additionalContext)
	if err != nil {
		return nil, fmt.Errorf("erc7579: encodeIsModuleInstalled: %w", err)
	}
	return data, nil
}

// EncodeOnInstall returns the calldata for onInstall(data).
func EncodeOnInstall(data []byte) ([]byte, error) {
	if data == nil {
		data = []byte{}
	}
	out, err := onInstallFn.EncodeCall(data)
	if err != nil {
		return nil, fmt.Errorf("erc7579: encodeOnInstall: %w", err)
	}
	return out, nil
}

// EncodeOnUninstall returns the calldata for onUninstall(data).
func EncodeOnUninstall(data []byte) ([]byte, error) {
	if data == nil {
		data = []byte{}
	}
	out, err := onUninstallFn.EncodeCall(data)
	if err != nil {
		return nil, fmt.Errorf("erc7579: encodeOnUninstall: %w", err)
	}
	return out, nil
}

// EncodeIsModuleType returns the calldata for isModuleType(moduleTypeId).
func EncodeIsModuleType(moduleTypeID *big.Int) ([]byte, error) {
	data, err := isModuleTypeFn.EncodeCall(moduleTypeID)
	if err != nil {
		return nil, fmt.Errorf("erc7579: encodeIsModuleType: %w", err)
	}
	return data, nil
}

// EncodeValidateUserOp returns the calldata for validateUserOp(packed userOp, userOpHash).
func EncodeValidateUserOp(userOp *erc4337.UserOperation, userOpHash [32]byte) ([]byte, error) {
	p, err := userOp.Pack()
	if err != nil {
		return nil, fmt.Errorf("erc7579: encodeValidateUserOp: %w", err)
	}

	op := []any{p.Sender, p.Nonce, p.InitCode, p.CallData, p.AccountGasLimits[:], p.PreVerificationGas, p.GasFees[:], p.PaymasterAndData, p.Signature}
	data, err := validateUserOpFn.EncodeCall(op, userOpHash[:])
	if err != nil {
		return nil, fmt.Errorf("erc7579: encodeValidateUserOp: %w", err)
	}
	return data, nil
}

// DecodeValidateUserOp decodes validateUserOp's validationData, which erc4337.ParseValidationData splits when packed.
func DecodeValidateUserOp(data []byte) (*big.Int, error) {
	out, err := validateUserOpFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc7579: decodeValidateUserOp: %w", err)
	}
	return out, nil
}

// EncodeIsValidSignatureWithSender returns the calldata for isValidSignatureWithSender(sender, hash, signature).
func EncodeIsValidSignatureWithSender(sender *types.Address, hash [32]byte, signature []byte) ([]byte, error) {
	if signature == nil {
		signature = []byte{}
	}
	data, err := isValidSignatureWithSenderFn.EncodeCall(sender, hash[:], signature)
	if err != nil {
		return nil, fmt.Errorf("erc7579: encodeIsValidSignatureWithSender: %w", err)
	}
	return data, nil
}

// DecodeIsValidSignatureWithSender decodes the returned bytes4, where the ERC-1271 magic value 0x1626ba7e means valid.
func DecodeIsValidSignatureWithSender(data []byte) ([4]byte, error) {
	out, err := isValidSignatureWithSenderFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return [4]byte{}, fmt.Errorf("erc7579: decodeIsValidSignatureWithSender: %w", err)
	}
	if len(out) != 4 {
		return [4]byte{}, fmt.Errorf("erc7579: decodeIsValidSignatureWithSender: unexpected length %d", len(out))
	}
	return [4]byte(out), nil
}

// EncodePreCheck returns the calldata for preCheck(msgSender, value, msgData).
func EncodePreCheck(msgSender *types.Address, value *big.Int, msgData []byte) ([]byte, error) {
	if value == nil {
		value = new(big.Int)
	}
	if msgData == nil {
		msgData = []byte{}
	}
	data, err := preCheckFn.EncodeCall(msgSender, value, msgData)
	if err != nil {
		return nil, fmt.Errorf("erc7579: encodePreCheck: %w", err)
	}
	return data, nil
}

// DecodePreCheck decodes preCheck's hookData.
func DecodePreCheck(data []byte) ([]byte, error) {
	out, err := preCheckFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("erc7579: decodePreCheck: %w", err)
	}
	return out, nil
}

// EncodePostCheck returns the calldata for postCheck(hookData).
func EncodePostCheck(hookData []byte) ([]byte, error) {
	if hookData == nil {
		hookData = []byte{}
	}
	data, err := postCheckFn.EncodeCall(hookData)
	if err != nil {
		return nil, fmt.Errorf("erc7579: encodePostCheck: %w", err)
	}
	return data, nil
}

// DecodeBool decodes the bool returned by supportsExecutionMode, supportsModule, isModuleInstalled and isModuleType.
func DecodeBool(data []byte) (bool, error) {
	out, err := supportsModuleFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("erc7579: decodeBool: %w", err)
	}
	return out, nil
}

// DecodeError maps OpenZeppelin AccountERC7579 revert data to a sentinel, returning module errors as *ModuleError.
func DecodeError(data []byte) error {
	if len(data) < 4 {
		return fmt.Errorf("%w: %s", ErrUnknown, encoding.Hex.EncodePrefixed(data))
	}

	switch abi.Selector(data[:4]) {
	case errAccountUnauthorized.Selector():
		vals, err := errAccountUnauthorized.Decode(data)
		if err != nil {
			return ErrUnauthorized
		}
		sender, ok := vals[0].(*types.Address)
		if !ok {
			return ErrUnauthorized
		}
		return fmt.Errorf("%w: sender %s", ErrUnauthorized, sender)
	case errUnsupportedCallType.Selector():
		if len(data) < 5 {
			return ErrUnsupportedCallType
		}
		return fmt.Errorf("%w: 0x%02x", ErrUnsupportedCallType, data[4])
	case errUnsupportedExecType.Selector():
		if len(data) < 5 {
			return ErrUnsupportedExecType
		}
		return fmt.Errorf("%w: 0x%02x", ErrUnsupportedExecType, data[4])
	case errMismatchedModuleTypeID.Selector(), errUninstalledModule.Selector(), errAlreadyInstalledModule.Selector():
		sentinel, e := ErrMismatchedModuleTypeID, errMismatchedModuleTypeID
		if abi.Selector(data[:4]) == errUninstalledModule.Selector() {
			sentinel, e = ErrUninstalledModule, errUninstalledModule
		} else if abi.Selector(data[:4]) == errAlreadyInstalledModule.Selector() {
			sentinel, e = ErrAlreadyInstalledModule, errAlreadyInstalledModule
		}
		vals, err := e.Decode(data)
		if err != nil {
			return sentinel
		}
		moduleTypeID, ok1 := vals[0].(*big.Int)
		module, ok2 := vals[1].(*types.Address)
		if !ok1 || !ok2 {
			return sentinel
		}
		return NewModuleError(sentinel, moduleTypeID, module)
	case errUnsupportedModuleType.Selector():
		vals, err := errUnsupportedModuleType.Decode(data)
		if err != nil {
			return ErrUnsupportedModuleType
		}
		moduleTypeID, ok := vals[0].(*big.Int)
		if !ok {
			return ErrUnsupportedModuleType
		}
		return fmt.Errorf("%w: %s", ErrUnsupportedModuleType, moduleTypeID)
	case errDecodingError.Selector():
		return ErrDecoding
	case errMissingFallbackHandler.Selector():
		if len(data) < 8 {
			return ErrMissingFallbackHandler
		}
		return fmt.Errorf("%w: selector %s", ErrMissingFallbackHandler, encoding.Hex.EncodePrefixed(data[4:8]))
	case errCannotDecodeFallbackData.Selector():
		return ErrCannotDecodeFallbackData
	case errHookModuleAlreadyPresent.Selector():
		vals, err := errHookModuleAlreadyPresent.Decode(data)
		if err != nil {
			return ErrHookModuleAlreadyPresent
		}
		hook, ok := vals[0].(*types.Address)
		if !ok {
			return ErrHookModuleAlreadyPresent
		}
		return fmt.Errorf("%w: %s", ErrHookModuleAlreadyPresent, hook)
	}

	return fmt.Errorf("%w: %s", ErrUnknown, encoding.Hex.EncodePrefixed(data))
}

// MapRevertError wraps an account revert with its sentinel and returns a revert bubbled from an executed call or a module unchanged.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}
	if !ok || len(rpcErr.Data) == 0 {
		return err
	}

	var hexData string
	if jsonErr := json.Unmarshal(rpcErr.Data, &hexData); jsonErr != nil {
		return err
	}

	data, decErr := encoding.Hex.Decode(hexData)
	if decErr != nil || len(data) < 4 {
		return err
	}

	decoded := DecodeError(data)
	if errors.Is(decoded, ErrUnknown) {
		return err
	}
	return fmt.Errorf("%w: %w", decoded, err)
}
