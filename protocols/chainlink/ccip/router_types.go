package ccip

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ContractRequest targets one CCIP contract with a no-argument call.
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

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// ChainRequest is a per-chain read on Contract, such as isChainSupported or getDestChainConfig.
type ChainRequest struct {
	Contract      *types.Address
	ChainSelector uint64
}

func NewChainRequest(contract *types.Address, chainSelector uint64) *ChainRequest {
	return &ChainRequest{
		Contract:      contract,
		ChainSelector: chainSelector,
	}
}

func (r *ChainRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.ChainSelector == 0 {
		return fmt.Errorf("%w: chain selector is zero", bind.ErrInvalidRequest)
	}

	return nil
}

// IsOffRampRequest asks Contract whether OffRamp may route messages from SourceChainSelector.
type IsOffRampRequest struct {
	Contract            *types.Address
	SourceChainSelector uint64
	OffRamp             *types.Address
}

func NewIsOffRampRequest(contract *types.Address, sourceChainSelector uint64, offRamp *types.Address) *IsOffRampRequest {
	return &IsOffRampRequest{
		Contract:            contract,
		SourceChainSelector: sourceChainSelector,
		OffRamp:             offRamp,
	}
}

func (r *IsOffRampRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.SourceChainSelector == 0 {
		return fmt.Errorf("%w: source chain selector is zero", bind.ErrInvalidRequest)
	}

	if r.OffRamp == nil {
		return fmt.Errorf("%w: offRamp is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GetFeeRequest prices Message to DestChainSelector on the Router at Contract, in the message's fee token.
type GetFeeRequest struct {
	Contract          *types.Address
	DestChainSelector uint64
	Message           *EVM2AnyMessage
}

func NewGetFeeRequest(contract *types.Address, destChainSelector uint64, message *EVM2AnyMessage) *GetFeeRequest {
	return &GetFeeRequest{
		Contract:          contract,
		DestChainSelector: destChainSelector,
		Message:           message,
	}
}

func (r *GetFeeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.DestChainSelector == 0 {
		return fmt.Errorf("%w: destination chain selector is zero", bind.ErrInvalidRequest)
	}

	if err := r.Message.Validate(); err != nil {
		return err
	}

	return nil
}

// CCIPSendRequest sends Message to DestChainSelector, where Fee is the native msg.value and must be nil for a token fee.
type CCIPSendRequest struct {
	Contract          *types.Address
	DestChainSelector uint64
	Message           *EVM2AnyMessage
	Fee               *big.Int
}

func NewCCIPSendRequest(contract *types.Address, destChainSelector uint64, message *EVM2AnyMessage, fee *big.Int) *CCIPSendRequest {
	return &CCIPSendRequest{
		Contract:          contract,
		DestChainSelector: destChainSelector,
		Message:           message,
		Fee:               fee,
	}
}

func (r *CCIPSendRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.DestChainSelector == 0 {
		return fmt.Errorf("%w: destination chain selector is zero", bind.ErrInvalidRequest)
	}

	if err := r.Message.Validate(); err != nil {
		return err
	}

	if r.Message.PaysNative() && r.Fee == nil {
		return fmt.Errorf("%w: fee is nil for a native fee", bind.ErrInvalidRequest)
	}

	if r.Message.PaysNative() && (r.Fee.Sign() <= 0 || !ops.IsUint(r.Fee, 256)) {
		return fmt.Errorf("%w: native fee %s is not a positive uint256", bind.ErrInvalidRequest, r.Fee)
	}

	if !r.Message.PaysNative() && r.Fee != nil {
		return fmt.Errorf("%w: fee must be nil when paying in %s, the router pulls it", bind.ErrInvalidRequest, r.Message.FeeToken)
	}

	return nil
}

// OffRampEntry is Router.OffRamp, one OffRamp allowed to route messages from a source chain.
type OffRampEntry struct {
	SourceChainSelector uint64
	OffRamp             types.Address
}

// MessageExecutedEvent is the Router's MessageExecuted(messageId, sourceChainSelector, offRamp, calldataHash).
type MessageExecutedEvent struct {
	Contract            *types.Address
	MessageID           types.Hash
	SourceChainSelector uint64
	OffRamp             types.Address
	CalldataHash        types.Hash
}
