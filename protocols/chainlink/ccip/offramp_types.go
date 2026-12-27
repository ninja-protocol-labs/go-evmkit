package ccip

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// MessageExecutionState is Internal.MessageExecutionState.
type MessageExecutionState uint8

// Execution states an OffRamp records per message id.
const (
	ExecutionStateUntouched MessageExecutionState = iota
	ExecutionStateInProgress
	ExecutionStateSuccess
	ExecutionStateFailure
)

func (s MessageExecutionState) String() string {
	switch s {
	case ExecutionStateUntouched:
		return "UNTOUCHED"
	case ExecutionStateInProgress:
		return "IN_PROGRESS"
	case ExecutionStateSuccess:
		return "SUCCESS"
	case ExecutionStateFailure:
		return "FAILURE"
	default:
		return fmt.Sprintf("MessageExecutionState(%d)", uint8(s))
	}
}

// OffRampStaticConfig is OffRamp.StaticConfig.
type OffRampStaticConfig struct {
	LocalChainSelector        uint64
	GasForCallExactCheck      uint16
	RMNRemote                 types.Address
	TokenAdminRegistry        types.Address
	MaxGasBufferToUpdateState uint32
}

// SourceChainConfig is OffRamp.SourceChainConfig, with OnRamps in the source chain's address bytes.
type SourceChainConfig struct {
	Router           types.Address
	IsEnabled        bool
	OnRamps          [][]byte
	DefaultCCVs      []types.Address
	LaneMandatedCCVs []types.Address
}

// MessageCCVs is getCCVsForMessage's result, the verifiers whose results execute needs.
type MessageCCVs struct {
	RequiredCCVs []types.Address
	OptionalCCVs []types.Address
	Threshold    uint8
}

// MessageIDRequest reads the OffRamp at Contract for one message id.
type MessageIDRequest struct {
	Contract  *types.Address
	MessageID *types.Hash
}

func NewMessageIDRequest(contract *types.Address, messageID *types.Hash) *MessageIDRequest {
	return &MessageIDRequest{
		Contract:  contract,
		MessageID: messageID,
	}
}

func (r *MessageIDRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.MessageID == nil {
		return fmt.Errorf("%w: message id is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// EncodedMessageRequest reads the OffRamp at Contract for one MessageV1-encoded message.
type EncodedMessageRequest struct {
	Contract       *types.Address
	EncodedMessage []byte
}

func NewEncodedMessageRequest(contract *types.Address, encodedMessage []byte) *EncodedMessageRequest {
	return &EncodedMessageRequest{
		Contract:       contract,
		EncodedMessage: encodedMessage,
	}
}

func (r *EncodedMessageRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if len(r.EncodedMessage) < MessageV1BaseSize {
		return fmt.Errorf("%w: encoded message is %d bytes, not at least %d", bind.ErrInvalidRequest, len(r.EncodedMessage), MessageV1BaseSize)
	}

	return nil
}

// ExecuteRequest manually executes EncodedMessage with one verifier result per CCV, GasLimitOverride 0 keeping the message's gas.
type ExecuteRequest struct {
	Contract         *types.Address
	EncodedMessage   []byte
	CCVs             []types.Address
	VerifierResults  [][]byte
	GasLimitOverride uint32
}

func NewExecuteRequest(contract *types.Address, encodedMessage []byte, ccvs []types.Address, verifierResults [][]byte, gasLimitOverride uint32) *ExecuteRequest {
	return &ExecuteRequest{
		Contract:         contract,
		EncodedMessage:   encodedMessage,
		CCVs:             ccvs,
		VerifierResults:  verifierResults,
		GasLimitOverride: gasLimitOverride,
	}
}

func (r *ExecuteRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if len(r.EncodedMessage) < MessageV1BaseSize {
		return fmt.Errorf("%w: encoded message is %d bytes, not at least %d", bind.ErrInvalidRequest, len(r.EncodedMessage), MessageV1BaseSize)
	}

	if len(r.CCVs) != len(r.VerifierResults) {
		return fmt.Errorf("%w: %d verifier results, not %d like the ccvs", bind.ErrInvalidRequest, len(r.VerifierResults), len(r.CCVs))
	}

	return nil
}

// ExecutionStateChangedEvent is the OffRamp's ExecutionStateChanged, where ReturnData holds the failure reason.
type ExecutionStateChangedEvent struct {
	Contract            *types.Address
	SourceChainSelector uint64
	MessageNumber       uint64
	MessageID           types.Hash
	State               MessageExecutionState
	ReturnData          []byte
}
