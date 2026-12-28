package erc4337

import (
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var defaultEntryPointV08 = types.MustNewAddressFromHex("0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108")

// DefaultEntryPointV08 returns EntryPoint v0.8.0's address, the same on every chain.
func DefaultEntryPointV08() *types.Address {
	return defaultEntryPointV08.Copy()
}

var defaultEntryPointV09 = types.MustNewAddressFromHex("0x433709009B8330FDa32311DF1C2AFA402eD8D009")

// DefaultEntryPointV09 returns EntryPoint v0.9.0's address, the same on every chain.
func DefaultEntryPointV09() *types.Address {
	return defaultEntryPointV09.Copy()
}

var paymasterSignatureMagic = [8]byte{0x22, 0xe3, 0x25, 0xa2, 0x97, 0x43, 0x96, 0x56}

// PaymasterSignatureMagic returns the suffix that ends a v0.9 paymasterAndData carrying a paymaster signature, keccak256("PaymasterSignature")[:8].
func PaymasterSignatureMagic() [8]byte {
	return paymasterSignatureMagic
}

// PaymasterSuffixLength is the v0.9 suffix after a paymaster signature: uint16(signature length) ‖ PaymasterSignatureMagic.
const PaymasterSuffixLength = 10

// ValidityBlockRangeFlag set on both validAfter and validUntil makes v0.9 read them as block numbers (AA27, AA37).
const ValidityBlockRangeFlag = 1 << 47

var eip7702Marker = types.MustNewAddressFromHex("0x7702000000000000000000000000000000000000")

// EIP7702Marker returns the Factory value of an EIP-7702 account, which Pack writes as initCode's first 20 bytes.
func EIP7702Marker() *types.Address {
	return eip7702Marker.Copy()
}

var packedUserOperationTypehash = core.Keccak256([]byte("PackedUserOperation(address sender,uint256 nonce,bytes initCode,bytes callData,bytes32 accountGasLimits,uint256 preVerificationGas,bytes32 gasFees,bytes paymasterAndData)"))

// PackedUserOperationTypehash returns keccak256 of the PackedUserOperation type string (v0.8 UserOperationLib).
func PackedUserOperationTypehash() *types.Hash {
	return packedUserOperationTypehash.Copy()
}

// MaxGasValueBits is the width EntryPoint allows for gas limits and fees ("AA94 gas values overflow").
const MaxGasValueBits = 120

// PaymasterDataOffset is where paymasterData starts in paymasterAndData: paymaster(20) ‖ verificationGasLimit(16) ‖ postOpGasLimit(16).
const PaymasterDataOffset = 52

// MaxNonceKeyBits is the width of a nonce key, whose sequence is the nonce's low 64 bits.
const MaxNonceKeyBits = 192

// InterfaceIDIEntryPoint, etc. are the ERC-165 ids EntryPoint v0.8 reports, and InterfaceIDEntryPoint is the XOR of the three.
// v0.9 adds getCurrentUserOpHash to IEntryPoint.
var (
	InterfaceIDIEntryPoint   = erc165.InterfaceID{0x98, 0x9c, 0xcc, 0x58}
	InterfaceIDIStakeManager = erc165.InterfaceID{0xcf, 0x28, 0xef, 0x97}
	InterfaceIDINonceManager = erc165.InterfaceID{0x3e, 0x84, 0xf0, 0x21}
	InterfaceIDEntryPoint    = erc165.InterfaceID{0x69, 0x30, 0xd3, 0xee}

	InterfaceIDIEntryPointV09 = erc165.InterfaceID{0x28, 0x3f, 0x54, 0x89}
	InterfaceIDEntryPointV09  = erc165.InterfaceID{0xd9, 0x93, 0x4b, 0x3f}
)

var (
	packedUserOperationType  = abi.Tuple(abi.Address, abi.Uint256, abi.Bytes, abi.Bytes, abi.Bytes32, abi.Uint256, abi.Bytes32, abi.Bytes, abi.Bytes)
	userOpsPerAggregatorType = abi.Tuple(abi.Slice(packedUserOperationType), abi.Address, abi.Bytes)
	depositInfoType          = abi.Tuple(abi.Uint256, abi.Bool, abi.Uint112, abi.Uint32, abi.Uint48)
	stakeInfoType            = abi.Tuple(abi.Uint256, abi.Uint256)
	validationResultType     = abi.Tuple(abi.Tuple(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Bytes), stakeInfoType, stakeInfoType, stakeInfoType, abi.Tuple(abi.Address, stakeInfoType))
	executionResultType      = abi.Tuple(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Bool, abi.Bytes)
)

// Function signatures from IEntryPoint, IStakeManager, INonceManager and EntryPoint, for encoding calls and decoding results.
var (
	handleOpsFn               = abi.NewFunction("handleOps", abi.NewTypes(abi.Slice(packedUserOperationType), abi.Address), nil)
	handleAggregatedOpsFn     = abi.NewFunction("handleAggregatedOps", abi.NewTypes(abi.Slice(userOpsPerAggregatorType), abi.Address), nil)
	getUserOpHashFn           = abi.NewFunction("getUserOpHash", abi.NewTypes(packedUserOperationType), abi.NewTypes(abi.Bytes32))
	getSenderAddressFn        = abi.NewFunction("getSenderAddress", abi.NewTypes(abi.Bytes), nil)
	delegateAndRevertFn       = abi.NewFunction("delegateAndRevert", abi.NewTypes(abi.Address, abi.Bytes), nil)
	senderCreatorFn           = abi.NewFunction("senderCreator", nil, abi.NewTypes(abi.Address))
	getPackedUserOpTypeHashFn = abi.NewFunction("getPackedUserOpTypeHash", nil, abi.NewTypes(abi.Bytes32))
	getDomainSeparatorV4Fn    = abi.NewFunction("getDomainSeparatorV4", nil, abi.NewTypes(abi.Bytes32))
	getCurrentUserOpHashFn    = abi.NewFunction("getCurrentUserOpHash", nil, abi.NewTypes(abi.Bytes32))
	getDepositInfoFn          = abi.NewFunction("getDepositInfo", abi.NewTypes(abi.Address), abi.NewTypes(depositInfoType))
	balanceOfFn               = abi.NewFunction("balanceOf", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	depositToFn               = abi.NewFunction("depositTo", abi.NewTypes(abi.Address), nil)
	addStakeFn                = abi.NewFunction("addStake", abi.NewTypes(abi.Uint32), nil)
	unlockStakeFn             = abi.NewFunction("unlockStake", nil, nil)
	withdrawStakeFn           = abi.NewFunction("withdrawStake", abi.NewTypes(abi.Address), nil)
	withdrawToFn              = abi.NewFunction("withdrawTo", abi.NewTypes(abi.Address, abi.Uint256), nil)
	getNonceFn                = abi.NewFunction("getNonce", abi.NewTypes(abi.Address, abi.Uint192), abi.NewTypes(abi.Uint256))
	incrementNonceFn          = abi.NewFunction("incrementNonce", abi.NewTypes(abi.Uint192), nil)
	nonceSequenceNumberFn     = abi.NewFunction("nonceSequenceNumber", abi.NewTypes(abi.Address, abi.Uint192), abi.NewTypes(abi.Uint256))
	simulateValidationFn      = abi.NewFunction("simulateValidation", abi.NewTypes(packedUserOperationType), abi.NewTypes(validationResultType))
	simulateHandleOpFn        = abi.NewFunction("simulateHandleOp", abi.NewTypes(packedUserOperationType, abi.Address, abi.Bytes), abi.NewTypes(executionResultType))
	executeUserOpFn           = abi.NewFunction("executeUserOp", abi.NewTypes(packedUserOperationType, abi.Bytes32), nil)
	validateSignaturesFn      = abi.NewFunction("validateSignatures", abi.NewTypes(abi.Slice(packedUserOperationType), abi.Bytes), nil)
	validateUserOpSignatureFn = abi.NewFunction("validateUserOpSignature", abi.NewTypes(packedUserOperationType), abi.NewTypes(abi.Bytes))
	aggregateSignaturesFn     = abi.NewFunction("aggregateSignatures", abi.NewTypes(abi.Slice(packedUserOperationType)), abi.NewTypes(abi.Bytes))
)

// Custom errors EntryPoint reverts with, plus Solidity's Error(string) and OpenZeppelin's ReentrancyGuardTransient error.
var (
	errFailedOp                  = abi.NewError("FailedOp", abi.NewTypes(abi.Uint256, abi.String))
	errFailedOpWithRevert        = abi.NewError("FailedOpWithRevert", abi.NewTypes(abi.Uint256, abi.String, abi.Bytes))
	errPostOpReverted            = abi.NewError("PostOpReverted", abi.NewTypes(abi.Bytes))
	errSignatureValidationFailed = abi.NewError("SignatureValidationFailed", abi.NewTypes(abi.Address))
	errSenderAddressResult       = abi.NewError("SenderAddressResult", abi.NewTypes(abi.Address))
	errDelegateAndRevert         = abi.NewError("DelegateAndRevert", abi.NewTypes(abi.Bool, abi.Bytes))
	errReentrantCall             = abi.NewError("ReentrancyGuardReentrantCall", nil)
	errReason                    = abi.NewError("Error", abi.NewTypes(abi.String))
)

// v0.9 custom errors that replace v0.8's string reasons, keyed to the same sentinels where the meaning is unchanged.
var errV09Sentinels = map[abi.Selector]error{
	abi.NewError("InvalidBeneficiary", abi.NewTypes(abi.Address)).Selector():                                           ErrInvalidBeneficiary,
	abi.NewError("FailedSendToBeneficiary", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes)).Selector():              ErrFailedSendToBeneficiary,
	abi.NewError("InternalFunction", nil).Selector():                                                                   ErrInternalCallOnly,
	abi.NewError("InvalidPaymasterData", abi.NewTypes(abi.Uint256)).Selector():                                         ErrInvalidPaymasterAndData,
	abi.NewError("InvalidPaymaster", abi.NewTypes(abi.Address)).Selector():                                             ErrInvalidPaymaster,
	abi.NewError("Reentrancy", nil).Selector():                                                                         ErrReentrantCall,
	abi.NewError("InvalidPaymasterSignatureLength", abi.NewTypes(abi.Uint256, abi.Uint256)).Selector():                 ErrInvalidPaymasterSignatureLength,
	abi.NewError("Eip7702SenderWithoutCode", abi.NewTypes(abi.Address)).Selector():                                     ErrEIP7702SenderWithoutCode,
	abi.NewError("Eip7702SenderNotDelegate", abi.NewTypes(abi.Address)).Selector():                                     ErrEIP7702SenderNotDelegate,
	abi.NewError("NotFromEntryPoint", abi.NewTypes(abi.Address, abi.Address, abi.Address)).Selector():                  ErrShouldCallFromEntryPoint,
	abi.NewError("InvalidUnstakeDelay", abi.NewTypes(abi.Uint256, abi.Uint256)).Selector():                             ErrInvalidUnstakeDelay,
	abi.NewError("InvalidStake", abi.NewTypes(abi.Uint256, abi.Uint256)).Selector():                                    ErrInvalidStake,
	abi.NewError("NotStaked", abi.NewTypes(abi.Uint256, abi.Uint256, abi.Bool)).Selector():                             ErrNotStaked,
	abi.NewError("InsufficientDeposit", abi.NewTypes(abi.Uint256, abi.Uint256)).Selector():                             ErrWithdrawAmountTooLarge,
	abi.NewError("StakeNotUnlocked", abi.NewTypes(abi.Uint256, abi.Uint256)).Selector():                                ErrStakeNotUnlocked,
	abi.NewError("WithdrawalNotDue", abi.NewTypes(abi.Uint256, abi.Uint256)).Selector():                                ErrStakeWithdrawalNotDue,
	abi.NewError("StakeWithdrawalFailed", abi.NewTypes(abi.Address, abi.Address, abi.Uint256, abi.Bytes)).Selector():   ErrStakeWithdrawFailed,
	abi.NewError("DepositWithdrawalFailed", abi.NewTypes(abi.Address, abi.Address, abi.Uint256, abi.Bytes)).Selector(): ErrWithdrawFailed,
	abi.NewError("PaymasterNotDeployed", abi.NewTypes(abi.Address)).Selector():                                         ErrPaymasterNotDeployed,
	abi.NewError("NotImplemented", nil).Selector():                                                                     ErrNotImplemented,
}

// ErrSenderAlreadyConstructed, etc. are FailedOp's "AAxx" reasons, each wrapping ErrFailedOp.
var (
	ErrFailedOp                          = errors.New("failed op")
	ErrSenderAlreadyConstructed          = errors.New("AA10 sender already constructed")
	ErrInitCodeFailed                    = errors.New("AA13 init code failed")
	ErrInitCodeMustReturnSender          = errors.New("AA14 init code must return sender")
	ErrInitCodeMustCreateSender          = errors.New("AA15 init code must create sender")
	ErrAccountNotDeployed                = errors.New("AA20 account not deployed")
	ErrPrefundNotPaid                    = errors.New("AA21 didn't pay prefund")
	ErrExpiredOrNotDue                   = errors.New("AA22 expired or not due")
	ErrAccountReverted                   = errors.New("AA23 account reverted")
	ErrSignatureError                    = errors.New("AA24 signature error")
	ErrInvalidAccountNonce               = errors.New("AA25 invalid account nonce")
	ErrOverVerificationGasLimit          = errors.New("AA26 over verification gas limit")
	ErrOutsideValidBlockRange            = errors.New("AA27 outside valid block range")
	ErrPaymasterNotDeployed              = errors.New("AA30 paymaster not deployed")
	ErrPaymasterDepositTooLow            = errors.New("AA31 paymaster deposit too low")
	ErrPaymasterExpiredOrNotDue          = errors.New("AA32 paymaster expired or not due")
	ErrPaymasterReverted                 = errors.New("AA33 paymaster reverted")
	ErrPaymasterSignatureError           = errors.New("AA34 paymaster signature error")
	ErrMalformedPaymasterData            = errors.New("AA35 malformed paymaster data")
	ErrOverPaymasterVerificationGasLimit = errors.New("AA36 over paymaster verification gas limit")
	ErrPaymasterOutsideValidBlockRange   = errors.New("AA37 paymaster outside valid block range")
	ErrInvalidBeneficiary                = errors.New("AA90 invalid beneficiary")
	ErrFailedSendToBeneficiary           = errors.New("AA91 failed send to beneficiary")
	ErrInternalCallOnly                  = errors.New("AA92 internal call only")
	ErrInvalidPaymasterAndData           = errors.New("AA93 invalid paymaster and data")
	ErrGasValuesOverflow                 = errors.New("AA94 gas values overflow")
	ErrOutOfGas                          = errors.New("AA95 out of gas")
	ErrShouldCallFromEntryPoint          = errors.New("AA97 should call from entry point")
	ErrInvalidPaymaster                  = errors.New("AA98 invalid paymaster")
	ErrInitCodeTooSmall                  = errors.New("AA99 init code too small")
)

// ErrPostOpReverted, etc. are EntryPoint's other custom errors and StakeManager's Error(string) reasons, where v0.9 adds the custom-error-only ones.
var (
	ErrPostOpReverted                  = errors.New("post op reverted")
	ErrSignatureValidationFailed       = errors.New("signature validation failed")
	ErrReentrantCall                   = errors.New("reentrant call")
	ErrUnstakeDelayRequired            = errors.New("must specify unstake delay")
	ErrCannotDecreaseUnstakeTime       = errors.New("cannot decrease unstake time")
	ErrNoStakeSpecified                = errors.New("no stake specified")
	ErrStakeOverflow                   = errors.New("stake overflow")
	ErrNotStaked                       = errors.New("not staked")
	ErrAlreadyUnstaking                = errors.New("already unstaking")
	ErrNoStakeToWithdraw               = errors.New("no stake to withdraw")
	ErrStakeNotUnlocked                = errors.New("must call unlockStake first")
	ErrStakeWithdrawalNotDue           = errors.New("stake withdrawal is not due")
	ErrStakeWithdrawFailed             = errors.New("failed to withdraw stake")
	ErrWithdrawAmountTooLarge          = errors.New("withdraw amount too large")
	ErrWithdrawFailed                  = errors.New("failed to withdraw")
	ErrInvalidUnstakeDelay             = errors.New("invalid unstake delay")
	ErrInvalidStake                    = errors.New("invalid stake")
	ErrInvalidPaymasterSignatureLength = errors.New("invalid paymaster signature length")
	ErrEIP7702SenderWithoutCode        = errors.New("EIP-7702 sender has no code")
	ErrEIP7702SenderNotDelegate        = errors.New("EIP-7702 sender is not a delegate")
	ErrNotImplemented                  = errors.New("not implemented")
	ErrNoRevert                        = errors.New("call returned instead of reverting with its result")
	ErrUserOperationReverted           = errors.New("user operation reverted")
	ErrUnknown                         = errors.New("unknown revert")
	errFailedOpCodes                   = map[string]error{
		"AA10": ErrSenderAlreadyConstructed,
		"AA13": ErrInitCodeFailed,
		"AA14": ErrInitCodeMustReturnSender,
		"AA15": ErrInitCodeMustCreateSender,
		"AA20": ErrAccountNotDeployed,
		"AA21": ErrPrefundNotPaid,
		"AA22": ErrExpiredOrNotDue,
		"AA23": ErrAccountReverted,
		"AA24": ErrSignatureError,
		"AA25": ErrInvalidAccountNonce,
		"AA26": ErrOverVerificationGasLimit,
		"AA27": ErrOutsideValidBlockRange,
		"AA30": ErrPaymasterNotDeployed,
		"AA31": ErrPaymasterDepositTooLow,
		"AA32": ErrPaymasterExpiredOrNotDue,
		"AA33": ErrPaymasterReverted,
		"AA34": ErrPaymasterSignatureError,
		"AA35": ErrMalformedPaymasterData,
		"AA36": ErrOverPaymasterVerificationGasLimit,
		"AA37": ErrPaymasterOutsideValidBlockRange,
		"AA90": ErrInvalidBeneficiary,
		"AA91": ErrFailedSendToBeneficiary,
		"AA92": ErrInternalCallOnly,
		"AA93": ErrInvalidPaymasterAndData,
		"AA94": ErrGasValuesOverflow,
		"AA95": ErrOutOfGas,
		"AA97": ErrShouldCallFromEntryPoint,
		"AA98": ErrInvalidPaymaster,
		"AA99": ErrInitCodeTooSmall,
	}
	errStakeManagerReasons = map[string]error{
		"must specify unstake delay":    ErrUnstakeDelayRequired,
		"cannot decrease unstake time":  ErrCannotDecreaseUnstakeTime,
		"no stake specified":            ErrNoStakeSpecified,
		"stake overflow":                ErrStakeOverflow,
		"not staked":                    ErrNotStaked,
		"already unstaking":             ErrAlreadyUnstaking,
		"No stake to withdraw":          ErrNoStakeToWithdraw,
		"must call unlockStake() first": ErrStakeNotUnlocked,
		"Stake withdrawal is not due":   ErrStakeWithdrawalNotDue,
		"failed to withdraw stake":      ErrStakeWithdrawFailed,
		"Withdraw amount too large":     ErrWithdrawAmountTooLarge,
		"failed to withdraw":            ErrWithdrawFailed,
	}
)

// Events from IEntryPoint and IStakeManager, where IgnoredInitCode and EIP7702AccountInitialized are v0.9 only.
var (
	userOperationEvent              = abi.NewEvent("UserOperationEvent", []abi.EventParam{{Type: abi.Bytes32, Indexed: true}, {Type: abi.Address, Indexed: true}, {Type: abi.Address, Indexed: true}, {Type: abi.Uint256}, {Type: abi.Bool}, {Type: abi.Uint256}, {Type: abi.Uint256}}, false)
	accountDeployedEvent            = abi.NewEvent("AccountDeployed", []abi.EventParam{{Type: abi.Bytes32, Indexed: true}, {Type: abi.Address, Indexed: true}, {Type: abi.Address}, {Type: abi.Address}}, false)
	userOperationRevertReasonEvent  = abi.NewEvent("UserOperationRevertReason", []abi.EventParam{{Type: abi.Bytes32, Indexed: true}, {Type: abi.Address, Indexed: true}, {Type: abi.Uint256}, {Type: abi.Bytes}}, false)
	postOpRevertReasonEvent         = abi.NewEvent("PostOpRevertReason", []abi.EventParam{{Type: abi.Bytes32, Indexed: true}, {Type: abi.Address, Indexed: true}, {Type: abi.Uint256}, {Type: abi.Bytes}}, false)
	userOperationPrefundTooLowEvent = abi.NewEvent("UserOperationPrefundTooLow", []abi.EventParam{{Type: abi.Bytes32, Indexed: true}, {Type: abi.Address, Indexed: true}, {Type: abi.Uint256}}, false)
	beforeExecutionEvent            = abi.NewEvent("BeforeExecution", nil, false)
	signatureAggregatorChangedEvent = abi.NewEvent("SignatureAggregatorChanged", []abi.EventParam{{Type: abi.Address, Indexed: true}}, false)
	depositedEvent                  = abi.NewEvent("Deposited", []abi.EventParam{{Type: abi.Address, Indexed: true}, {Type: abi.Uint256}}, false)
	withdrawnEvent                  = abi.NewEvent("Withdrawn", []abi.EventParam{{Type: abi.Address, Indexed: true}, {Type: abi.Address}, {Type: abi.Uint256}}, false)
	stakeLockedEvent                = abi.NewEvent("StakeLocked", []abi.EventParam{{Type: abi.Address, Indexed: true}, {Type: abi.Uint256}, {Type: abi.Uint256}}, false)
	stakeUnlockedEvent              = abi.NewEvent("StakeUnlocked", []abi.EventParam{{Type: abi.Address, Indexed: true}, {Type: abi.Uint256}}, false)
	stakeWithdrawnEvent             = abi.NewEvent("StakeWithdrawn", []abi.EventParam{{Type: abi.Address, Indexed: true}, {Type: abi.Address}, {Type: abi.Uint256}}, false)
	ignoredInitCodeEvent            = abi.NewEvent("IgnoredInitCode", []abi.EventParam{{Type: abi.Bytes32, Indexed: true}, {Type: abi.Address, Indexed: true}, {Type: abi.Address}}, false)
	eip7702AccountInitializedEvent  = abi.NewEvent("EIP7702AccountInitialized", []abi.EventParam{{Type: abi.Bytes32, Indexed: true}, {Type: abi.Address, Indexed: true}, {Type: abi.Address, Indexed: true}}, false)
)

// values returns p as the ABI tuple value of PackedUserOperation.
func (p *PackedUserOperation) values() []any {
	return []any{p.Sender, p.Nonce, p.InitCode, p.CallData, p.AccountGasLimits[:], p.PreVerificationGas, p.GasFees[:], p.PaymasterAndData, p.Signature}
}

// EncodeHandleOps returns the calldata for handleOps(ops, beneficiary).
func EncodeHandleOps(uops []UserOperation, beneficiary *types.Address) ([]byte, error) {
	packed := make([]any, len(uops))
	for i := range uops {
		p, err := uops[i].Pack()
		if err != nil {
			return nil, fmt.Errorf("erc4337: encodeHandleOps: ops[%d]: %w", i, err)
		}
		packed[i] = p.values()
	}

	data, err := handleOpsFn.EncodeCall(packed, beneficiary)
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeHandleOps: %w", err)
	}
	return data, nil
}

// DecodeHandleOps decodes handleOps calldata, e.g. a bundle transaction's input, into its packed ops and beneficiary.
func DecodeHandleOps(calldata []byte) ([]PackedUserOperation, *types.Address, error) {
	vals, err := handleOpsFn.DecodeCall(calldata)
	if err != nil {
		return nil, nil, fmt.Errorf("erc4337: decodeHandleOps: %w", err)
	}

	items, ok := vals[0].([]any)
	if !ok {
		return nil, nil, fmt.Errorf("erc4337: decodeHandleOps: unexpected decoded type for ops: %T", vals[0])
	}
	uops := make([]PackedUserOperation, len(items))
	for i, item := range items {
		fields, ok := item.([]any)
		if !ok {
			return nil, nil, fmt.Errorf("erc4337: decodeHandleOps: ops[%d]: unexpected decoded type: %T", i, item)
		}
		sender, ok := fields[0].(*types.Address)
		if !ok {
			return nil, nil, fmt.Errorf("erc4337: decodeHandleOps: ops[%d]: unexpected decoded type for sender: %T", i, fields[0])
		}
		nonce, ok := fields[1].(*big.Int)
		if !ok {
			return nil, nil, fmt.Errorf("erc4337: decodeHandleOps: ops[%d]: unexpected decoded type for nonce: %T", i, fields[1])
		}
		initCode, ok := fields[2].([]byte)
		if !ok {
			return nil, nil, fmt.Errorf("erc4337: decodeHandleOps: ops[%d]: unexpected decoded type for initCode: %T", i, fields[2])
		}
		callData, ok := fields[3].([]byte)
		if !ok {
			return nil, nil, fmt.Errorf("erc4337: decodeHandleOps: ops[%d]: unexpected decoded type for callData: %T", i, fields[3])
		}
		accountGasLimits, ok := fields[4].([]byte)
		if !ok {
			return nil, nil, fmt.Errorf("erc4337: decodeHandleOps: ops[%d]: unexpected decoded type for accountGasLimits: %T", i, fields[4])
		}
		preVerificationGas, ok := fields[5].(*big.Int)
		if !ok {
			return nil, nil, fmt.Errorf("erc4337: decodeHandleOps: ops[%d]: unexpected decoded type for preVerificationGas: %T", i, fields[5])
		}
		gasFees, ok := fields[6].([]byte)
		if !ok {
			return nil, nil, fmt.Errorf("erc4337: decodeHandleOps: ops[%d]: unexpected decoded type for gasFees: %T", i, fields[6])
		}
		paymasterAndData, ok := fields[7].([]byte)
		if !ok {
			return nil, nil, fmt.Errorf("erc4337: decodeHandleOps: ops[%d]: unexpected decoded type for paymasterAndData: %T", i, fields[7])
		}
		signature, ok := fields[8].([]byte)
		if !ok {
			return nil, nil, fmt.Errorf("erc4337: decodeHandleOps: ops[%d]: unexpected decoded type for signature: %T", i, fields[8])
		}
		uops[i] = PackedUserOperation{
			Sender:             sender,
			Nonce:              nonce,
			InitCode:           initCode,
			CallData:           callData,
			PreVerificationGas: preVerificationGas,
			PaymasterAndData:   paymasterAndData,
			Signature:          signature,
		}
		uops[i].AccountGasLimits = [32]byte(accountGasLimits)
		uops[i].GasFees = [32]byte(gasFees)
	}

	beneficiary, ok := vals[1].(*types.Address)
	if !ok {
		return nil, nil, fmt.Errorf("erc4337: decodeHandleOps: unexpected decoded type for beneficiary: %T", vals[1])
	}
	return uops, beneficiary, nil
}

// EncodeHandleAggregatedOps returns the calldata for handleAggregatedOps(opsPerAggregator, beneficiary).
func EncodeHandleAggregatedOps(opsPerAggregator []UserOpsPerAggregator, beneficiary *types.Address) ([]byte, error) {
	groups := make([]any, len(opsPerAggregator))
	for i, group := range opsPerAggregator {
		packed := make([]any, len(group.UserOps))
		for j := range group.UserOps {
			p, err := group.UserOps[j].Pack()
			if err != nil {
				return nil, fmt.Errorf("erc4337: encodeHandleAggregatedOps: opsPerAggregator[%d].userOps[%d]: %w", i, j, err)
			}
			packed[j] = p.values()
		}
		groups[i] = []any{packed, group.Aggregator, group.Signature}
	}

	data, err := handleAggregatedOpsFn.EncodeCall(groups, beneficiary)
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeHandleAggregatedOps: %w", err)
	}
	return data, nil
}

// EncodeGetUserOpHash returns the calldata for getUserOpHash(op).
func EncodeGetUserOpHash(op *UserOperation) ([]byte, error) {
	p, err := op.Pack()
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeGetUserOpHash: %w", err)
	}

	data, err := getUserOpHashFn.EncodeCall(p.values())
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeGetUserOpHash: %w", err)
	}
	return data, nil
}

// DecodeGetUserOpHash decodes the return data of getUserOpHash.
func DecodeGetUserOpHash(data []byte) (*types.Hash, error) {
	b, err := getUserOpHashFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: decodeGetUserOpHash: %w", err)
	}
	return types.NewHashFromBytes(b), nil
}

// EncodeGetSenderAddress returns the calldata for getSenderAddress(initCode).
func EncodeGetSenderAddress(initCode []byte) ([]byte, error) {
	data, err := getSenderAddressFn.EncodeCall(initCode)
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeGetSenderAddress: %w", err)
	}
	return data, nil
}

// DecodeSenderAddressResult decodes SenderAddressResult(sender) revert data, getSenderAddress's only answer.
func DecodeSenderAddressResult(data []byte) (*types.Address, error) {
	vals, err := errSenderAddressResult.Decode(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: decodeSenderAddressResult: %w", err)
	}
	sender, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeSenderAddressResult: unexpected decoded type for sender: %T", vals[0])
	}
	return sender, nil
}

// EncodeDelegateAndRevert returns the calldata for delegateAndRevert(target, data).
func EncodeDelegateAndRevert(target *types.Address, data []byte) ([]byte, error) {
	calldata, err := delegateAndRevertFn.EncodeCall(target, data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeDelegateAndRevert: %w", err)
	}
	return calldata, nil
}

// DecodeDelegateAndRevertResult decodes DelegateAndRevert(success, ret) revert data, delegateAndRevert's only answer.
func DecodeDelegateAndRevertResult(data []byte) (*DelegateAndRevertResult, error) {
	vals, err := errDelegateAndRevert.Decode(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: decodeDelegateAndRevertResult: %w", err)
	}
	success, ok := vals[0].(bool)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeDelegateAndRevertResult: unexpected decoded type for success: %T", vals[0])
	}
	ret, ok := vals[1].([]byte)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeDelegateAndRevertResult: unexpected decoded type for ret: %T", vals[1])
	}
	return NewDelegateAndRevertResult(success, ret), nil
}

// EncodeSenderCreator returns the calldata for senderCreator().
func EncodeSenderCreator() []byte {
	return senderCreatorFn.SelectorBytes()
}

// DecodeSenderCreator decodes the return data of senderCreator.
func DecodeSenderCreator(data []byte) (*types.Address, error) {
	addr, err := senderCreatorFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: decodeSenderCreator: %w", err)
	}
	return addr, nil
}

// EncodeGetPackedUserOpTypeHash returns the calldata for getPackedUserOpTypeHash().
func EncodeGetPackedUserOpTypeHash() []byte {
	return getPackedUserOpTypeHashFn.SelectorBytes()
}

// DecodeGetPackedUserOpTypeHash decodes the return data of getPackedUserOpTypeHash.
func DecodeGetPackedUserOpTypeHash(data []byte) (*types.Hash, error) {
	b, err := getPackedUserOpTypeHashFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: decodeGetPackedUserOpTypeHash: %w", err)
	}
	return types.NewHashFromBytes(b), nil
}

// EncodeGetDomainSeparatorV4 returns the calldata for getDomainSeparatorV4().
func EncodeGetDomainSeparatorV4() []byte {
	return getDomainSeparatorV4Fn.SelectorBytes()
}

// DecodeGetDomainSeparatorV4 decodes the return data of getDomainSeparatorV4.
func DecodeGetDomainSeparatorV4(data []byte) (*types.Hash, error) {
	b, err := getDomainSeparatorV4Fn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: decodeGetDomainSeparatorV4: %w", err)
	}
	return types.NewHashFromBytes(b), nil
}

// EncodeGetCurrentUserOpHash returns the calldata for v0.9's getCurrentUserOpHash().
func EncodeGetCurrentUserOpHash() []byte {
	return getCurrentUserOpHashFn.SelectorBytes()
}

// DecodeGetCurrentUserOpHash decodes the return data of getCurrentUserOpHash.
func DecodeGetCurrentUserOpHash(data []byte) (*types.Hash, error) {
	b, err := getCurrentUserOpHashFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: decodeGetCurrentUserOpHash: %w", err)
	}
	return types.NewHashFromBytes(b), nil
}

// EncodeGetDepositInfo returns the calldata for getDepositInfo(account).
func EncodeGetDepositInfo(account *types.Address) ([]byte, error) {
	data, err := getDepositInfoFn.EncodeCall(account)
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeGetDepositInfo: %w", err)
	}
	return data, nil
}

// DecodeGetDepositInfo decodes the return data of getDepositInfo.
func DecodeGetDepositInfo(data []byte) (*DepositInfo, error) {
	fields, err := getDepositInfoFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: decodeGetDepositInfo: %w", err)
	}
	deposit, ok := fields[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeGetDepositInfo: unexpected decoded type for deposit: %T", fields[0])
	}
	staked, ok := fields[1].(bool)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeGetDepositInfo: unexpected decoded type for staked: %T", fields[1])
	}
	stake, ok := fields[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeGetDepositInfo: unexpected decoded type for stake: %T", fields[2])
	}
	unstakeDelaySec, ok := fields[3].(uint32)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeGetDepositInfo: unexpected decoded type for unstakeDelaySec: %T", fields[3])
	}
	withdrawTime, ok := fields[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeGetDepositInfo: unexpected decoded type for withdrawTime: %T", fields[4])
	}
	return NewDepositInfo(deposit, staked, stake, unstakeDelaySec, withdrawTime.Uint64()), nil
}

// EncodeBalanceOf returns the calldata for balanceOf(account).
func EncodeBalanceOf(account *types.Address) ([]byte, error) {
	data, err := balanceOfFn.EncodeCall(account)
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeBalanceOf: %w", err)
	}
	return data, nil
}

// DecodeBalanceOf decodes the return data of balanceOf: account's deposit.
func DecodeBalanceOf(data []byte) (*big.Int, error) {
	out, err := balanceOfFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: decodeBalanceOf: %w", err)
	}
	return out, nil
}

// EncodeDepositTo returns the calldata for depositTo(account), depositing the transaction's value.
func EncodeDepositTo(account *types.Address) ([]byte, error) {
	data, err := depositToFn.EncodeCall(account)
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeDepositTo: %w", err)
	}
	return data, nil
}

// EncodeAddStake returns the calldata for addStake(unstakeDelaySec), staking the transaction's value.
func EncodeAddStake(unstakeDelaySec uint32) ([]byte, error) {
	data, err := addStakeFn.EncodeCall(unstakeDelaySec)
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeAddStake: %w", err)
	}
	return data, nil
}

// EncodeUnlockStake returns the calldata for unlockStake().
func EncodeUnlockStake() []byte {
	return unlockStakeFn.SelectorBytes()
}

// EncodeWithdrawStake returns the calldata for withdrawStake(withdrawAddress).
func EncodeWithdrawStake(withdrawAddress *types.Address) ([]byte, error) {
	data, err := withdrawStakeFn.EncodeCall(withdrawAddress)
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeWithdrawStake: %w", err)
	}
	return data, nil
}

// EncodeWithdrawTo returns the calldata for withdrawTo(withdrawAddress, withdrawAmount).
func EncodeWithdrawTo(withdrawAddress *types.Address, withdrawAmount *big.Int) ([]byte, error) {
	data, err := withdrawToFn.EncodeCall(withdrawAddress, withdrawAmount)
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeWithdrawTo: %w", err)
	}
	return data, nil
}

// EncodeGetNonce returns the calldata for getNonce(sender, key).
func EncodeGetNonce(sender *types.Address, key *big.Int) ([]byte, error) {
	data, err := getNonceFn.EncodeCall(sender, key)
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeGetNonce: %w", err)
	}
	return data, nil
}

// DecodeGetNonce decodes the return data of getNonce: key << 64 | sequence.
func DecodeGetNonce(data []byte) (*big.Int, error) {
	out, err := getNonceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: decodeGetNonce: %w", err)
	}
	return out, nil
}

// EncodeIncrementNonce returns the calldata for incrementNonce(key).
func EncodeIncrementNonce(key *big.Int) ([]byte, error) {
	data, err := incrementNonceFn.EncodeCall(key)
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeIncrementNonce: %w", err)
	}
	return data, nil
}

// EncodeNonceSequenceNumber returns the calldata for nonceSequenceNumber(sender, key).
func EncodeNonceSequenceNumber(sender *types.Address, key *big.Int) ([]byte, error) {
	data, err := nonceSequenceNumberFn.EncodeCall(sender, key)
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeNonceSequenceNumber: %w", err)
	}
	return data, nil
}

// DecodeNonceSequenceNumber decodes the return data of nonceSequenceNumber.
func DecodeNonceSequenceNumber(data []byte) (*big.Int, error) {
	out, err := nonceSequenceNumberFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: decodeNonceSequenceNumber: %w", err)
	}
	return out, nil
}

// PackNonce returns key << 64 | sequence, the nonce EntryPoint expects for key's next op.
func PackNonce(key *big.Int, sequence uint64) (*big.Int, error) {
	if !ops.IsUint(key, MaxNonceKeyBits) {
		return nil, fmt.Errorf("erc4337: packNonce: key is nil or out of uint192 range")
	}
	return new(big.Int).Or(new(big.Int).Lsh(key, 64), ops.BigFromUint(sequence)), nil
}

// UnpackNonce splits nonce into its key and sequence.
func UnpackNonce(nonce *big.Int) (*big.Int, uint64, error) {
	if !ops.IsUint(nonce, 256) {
		return nil, 0, fmt.Errorf("erc4337: unpackNonce: nonce is nil or out of uint256 range")
	}
	return new(big.Int).Rsh(nonce, 64), ops.Tail[uint64](nonce.FillBytes(make([]byte, 32))), nil
}

// FailedOpReasonError maps a FailedOp reason such as "AA21 didn't pay prefund" to ErrFailedOp wrapping the first AA code's sentinel found in it.
func FailedOpReasonError(reason string) error {
	for field := range strings.FieldsSeq(reason) {
		if sentinel, ok := errFailedOpCodes[field]; ok {
			return fmt.Errorf("%w: %w: %q", ErrFailedOp, sentinel, reason)
		}
	}
	return fmt.Errorf("%w: %q", ErrFailedOp, abi.TruncateRevertReason(reason))
}

// DecodeError maps EntryPoint revert data to a sentinel: FailedOp and FailedOpWithRevert by AA code (also wrapping ErrFailedOp), other custom errors, and StakeManager reasons.
func DecodeError(data []byte) error {
	if len(data) < 4 {
		return fmt.Errorf("%w: %s", ErrUnknown, encoding.Hex.EncodePrefixed(data))
	}

	sel := abi.Selector(data[:4])
	switch sel {
	case errFailedOp.Selector(), errFailedOpWithRevert.Selector():
		failed, err := DecodeFailedOp(data)
		if err != nil {
			return fmt.Errorf("%w: %s", ErrUnknown, encoding.Hex.EncodePrefixed(data))
		}
		code, _, _ := strings.Cut(failed.Reason, " ")
		if sentinel, ok := errFailedOpCodes[code]; ok {
			return fmt.Errorf("%w: %w: op %s: %q", ErrFailedOp, sentinel, failed.OpIndex, failed.Reason)
		}
		return fmt.Errorf("%w: op %s: %q", ErrFailedOp, failed.OpIndex, failed.Reason)
	case errPostOpReverted.Selector():
		return fmt.Errorf("%w: %s", ErrPostOpReverted, encoding.Hex.EncodePrefixed(data))
	case errSignatureValidationFailed.Selector():
		return fmt.Errorf("%w: %s", ErrSignatureValidationFailed, encoding.Hex.EncodePrefixed(data))
	case errReentrantCall.Selector():
		return ErrReentrantCall
	case errReason.Selector():
		vals, err := errReason.Decode(data)
		if err != nil {
			return fmt.Errorf("%w: %s", ErrUnknown, encoding.Hex.EncodePrefixed(data))
		}
		reason, ok := vals[0].(string)
		if !ok {
			return fmt.Errorf("%w: %s", ErrUnknown, encoding.Hex.EncodePrefixed(data))
		}
		if sentinel, ok := errStakeManagerReasons[reason]; ok {
			return fmt.Errorf("%w: %q", sentinel, reason)
		}
		code, _, _ := strings.Cut(reason, " ")
		if sentinel, ok := errFailedOpCodes[code]; ok {
			return fmt.Errorf("%w: %q", sentinel, reason)
		}
		return fmt.Errorf("%w: %q", ErrUnknown, abi.TruncateRevertReason(reason))
	}
	if sentinel, ok := errV09Sentinels[sel]; ok {
		return fmt.Errorf("%w: %s", sentinel, encoding.Hex.EncodePrefixed(data))
	}
	return fmt.Errorf("%w: %s", ErrUnknown, encoding.Hex.EncodePrefixed(data))
}

// DecodePostOpReverted returns the paymaster's own revert data wrapped by PostOpReverted(bytes), e.g. a PostOpRevertReason event's RevertReason.
func DecodePostOpReverted(data []byte) ([]byte, bool) {
	vals, err := errPostOpReverted.Decode(data)
	if err != nil {
		return nil, false
	}
	reason, ok := vals[0].([]byte)
	if !ok {
		return nil, false
	}
	return reason, true
}

// DecodeFailedOp decodes FailedOp or FailedOpWithRevert revert data, with a nil Inner for FailedOp.
func DecodeFailedOp(data []byte) (*FailedOp, error) {
	if len(data) >= 4 && abi.Selector(data[:4]) == errFailedOpWithRevert.Selector() {
		vals, err := errFailedOpWithRevert.Decode(data)
		if err != nil {
			return nil, fmt.Errorf("erc4337: decodeFailedOp: %w", err)
		}
		opIndex, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4337: decodeFailedOp: unexpected decoded type for opIndex: %T", vals[0])
		}
		reason, ok := vals[1].(string)
		if !ok {
			return nil, fmt.Errorf("erc4337: decodeFailedOp: unexpected decoded type for reason: %T", vals[1])
		}
		inner, ok := vals[2].([]byte)
		if !ok {
			return nil, fmt.Errorf("erc4337: decodeFailedOp: unexpected decoded type for inner: %T", vals[2])
		}
		return NewFailedOp(opIndex, reason, inner), nil
	}

	vals, err := errFailedOp.Decode(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: decodeFailedOp: %w", err)
	}
	opIndex, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeFailedOp: unexpected decoded type for opIndex: %T", vals[0])
	}
	reason, ok := vals[1].(string)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeFailedOp: unexpected decoded type for reason: %T", vals[1])
	}
	return NewFailedOp(opIndex, reason, nil), nil
}

// RevertData returns err's EVM revert data when err wraps an *rpc.ResponseError carrying hex data.
func RevertData(err error) ([]byte, bool) {
	rpcErr, _ := errors.AsType[*rpc.ResponseError](err)
	return rpcErr.RevertData()
}

// MapRevertError wraps err with DecodeError when it carries EntryPoint revert data and returns node and transport errors unchanged.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}

	data, ok := RevertData(err)
	if !ok {
		return err
	}
	return fmt.Errorf("%w: %w", DecodeError(data), err)
}

// EncodeSimulateValidation returns the calldata for EntryPointSimulations' simulateValidation(op).
func EncodeSimulateValidation(op *UserOperation) ([]byte, error) {
	p, err := op.Pack()
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeSimulateValidation: %w", err)
	}

	data, err := simulateValidationFn.EncodeCall(p.values())
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeSimulateValidation: %w", err)
	}
	return data, nil
}

// DecodeSimulateValidation decodes the return data of simulateValidation.
func DecodeSimulateValidation(data []byte) (*ValidationResult, error) {
	fields, err := simulateValidationFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: decodeSimulateValidation: %w", err)
	}

	returnInfo, ok := fields[0].([]any)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeSimulateValidation: unexpected decoded type for returnInfo: %T", fields[0])
	}
	preOpGas, ok := returnInfo[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeSimulateValidation: unexpected decoded type for preOpGas: %T", returnInfo[0])
	}
	prefund, ok := returnInfo[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeSimulateValidation: unexpected decoded type for prefund: %T", returnInfo[1])
	}
	accountValidationData, ok := returnInfo[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeSimulateValidation: unexpected decoded type for accountValidationData: %T", returnInfo[2])
	}
	paymasterValidationData, ok := returnInfo[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeSimulateValidation: unexpected decoded type for paymasterValidationData: %T", returnInfo[3])
	}
	paymasterContext, ok := returnInfo[4].([]byte)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeSimulateValidation: unexpected decoded type for paymasterContext: %T", returnInfo[4])
	}

	infos := make([]*StakeInfo, 4)
	names := []string{"senderInfo", "factoryInfo", "paymasterInfo", "aggregatorInfo.stakeInfo"}
	aggregatorInfo, ok := fields[4].([]any)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeSimulateValidation: unexpected decoded type for aggregatorInfo: %T", fields[4])
	}
	aggregator, ok := aggregatorInfo[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeSimulateValidation: unexpected decoded type for aggregator: %T", aggregatorInfo[0])
	}
	for i, raw := range []any{fields[1], fields[2], fields[3], aggregatorInfo[1]} {
		info, ok := raw.([]any)
		if !ok {
			return nil, fmt.Errorf("erc4337: decodeSimulateValidation: unexpected decoded type for %s: %T", names[i], raw)
		}
		stake, ok := info[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4337: decodeSimulateValidation: unexpected decoded type for %s.stake: %T", names[i], info[0])
		}
		unstakeDelaySec, ok := info[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4337: decodeSimulateValidation: unexpected decoded type for %s.unstakeDelaySec: %T", names[i], info[1])
		}
		infos[i] = NewStakeInfo(stake, unstakeDelaySec)
	}

	return NewValidationResult(
		NewReturnInfo(preOpGas, prefund, accountValidationData, paymasterValidationData, paymasterContext),
		infos[0], infos[1], infos[2],
		NewAggregatorStakeInfo(aggregator, infos[3]),
	), nil
}

// EncodeSimulateHandleOp returns the calldata for EntryPointSimulations' simulateHandleOp(op, target, targetCallData), where a nil target skips the target call.
func EncodeSimulateHandleOp(op *UserOperation, target *types.Address, targetCallData []byte) ([]byte, error) {
	p, err := op.Pack()
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeSimulateHandleOp: %w", err)
	}
	if target == nil {
		target = new(types.Address)
	}
	if targetCallData == nil {
		targetCallData = []byte{}
	}

	data, err := simulateHandleOpFn.EncodeCall(p.values(), target, targetCallData)
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeSimulateHandleOp: %w", err)
	}
	return data, nil
}

// DecodeSimulateHandleOp decodes the return data of simulateHandleOp.
func DecodeSimulateHandleOp(data []byte) (*ExecutionResult, error) {
	fields, err := simulateHandleOpFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: decodeSimulateHandleOp: %w", err)
	}

	preOpGas, ok := fields[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeSimulateHandleOp: unexpected decoded type for preOpGas: %T", fields[0])
	}
	paid, ok := fields[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeSimulateHandleOp: unexpected decoded type for paid: %T", fields[1])
	}
	accountValidationData, ok := fields[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeSimulateHandleOp: unexpected decoded type for accountValidationData: %T", fields[2])
	}
	paymasterValidationData, ok := fields[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeSimulateHandleOp: unexpected decoded type for paymasterValidationData: %T", fields[3])
	}
	targetSuccess, ok := fields[4].(bool)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeSimulateHandleOp: unexpected decoded type for targetSuccess: %T", fields[4])
	}
	targetResult, ok := fields[5].([]byte)
	if !ok {
		return nil, fmt.Errorf("erc4337: decodeSimulateHandleOp: unexpected decoded type for targetResult: %T", fields[5])
	}
	return NewExecutionResult(preOpGas, paid, accountValidationData, paymasterValidationData, targetSuccess, targetResult), nil
}

// ParseValidationData splits a validationData word like Helpers._parseValidationData: aggregator (1 = signature failure), validAfter, and validUntil with 0 read as no expiry.
func ParseValidationData(validationData *big.Int) (*ValidationData, error) {
	if !ops.IsUint(validationData, 256) {
		return nil, fmt.Errorf("erc4337: parseValidationData: %w: validation data is nil or out of uint256 range", bind.ErrInvalidRequest)
	}

	word := validationData.FillBytes(make([]byte, 32))
	validAfter, _ := ops.Uint64FromBytes(word[:6])
	validUntil, _ := ops.Uint64FromBytes(word[6:12])
	if validUntil == 0 {
		validUntil = MaxValidUntil
	}
	return NewValidationData(types.NewAddressFromBytes(word[12:]), validAfter, validUntil), nil
}

// EncodeValidateSignatures returns the calldata for validateSignatures(userOps, signature).
func EncodeValidateSignatures(userOps []UserOperation, signature []byte) ([]byte, error) {
	packed := make([]any, len(userOps))
	for i := range userOps {
		p, err := (&userOps[i]).Pack()
		if err != nil {
			return nil, fmt.Errorf("erc4337: encodeValidateSignatures: userOps[%d]: %w", i, err)
		}
		packed[i] = p.values()
	}
	if signature == nil {
		signature = []byte{}
	}

	data, err := validateSignaturesFn.EncodeCall(packed, signature)
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeValidateSignatures: %w", err)
	}
	return data, nil
}

// EncodeValidateUserOpSignature returns the calldata for validateUserOpSignature(userOp).
func EncodeValidateUserOpSignature(userOp *UserOperation) ([]byte, error) {
	p, err := userOp.Pack()
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeValidateUserOpSignature: %w", err)
	}

	data, err := validateUserOpSignatureFn.EncodeCall(p.values())
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeValidateUserOpSignature: %w", err)
	}
	return data, nil
}

// DecodeValidateUserOpSignature decodes the return data of validateUserOpSignature.
func DecodeValidateUserOpSignature(data []byte) ([]byte, error) {
	sig, err := validateUserOpSignatureFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: decodeValidateUserOpSignature: %w", err)
	}
	return sig, nil
}

// EncodeAggregateSignatures returns the calldata for aggregateSignatures(userOps).
func EncodeAggregateSignatures(userOps []UserOperation) ([]byte, error) {
	packed := make([]any, len(userOps))
	for i := range userOps {
		p, err := (&userOps[i]).Pack()
		if err != nil {
			return nil, fmt.Errorf("erc4337: encodeAggregateSignatures: userOps[%d]: %w", i, err)
		}
		packed[i] = p.values()
	}

	data, err := aggregateSignaturesFn.EncodeCall(packed)
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeAggregateSignatures: %w", err)
	}
	return data, nil
}

// DecodeAggregateSignatures decodes the return data of aggregateSignatures.
func DecodeAggregateSignatures(data []byte) ([]byte, error) {
	sig, err := aggregateSignaturesFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: decodeAggregateSignatures: %w", err)
	}
	return sig, nil
}
