package ccip

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IOffRampReader = (*OffRampReader)(nil)

// IOffRampReader reads an OffRamp 2.0.0, leaving out getAllSourceChainConfigs in favor of the per-source view.
type IOffRampReader interface {
	GetExecutionState(ctx context.Context, opts *bind.CallOptions, req *MessageIDRequest) (MessageExecutionState, error)
	GetCCVsForMessage(ctx context.Context, opts *bind.CallOptions, req *EncodedMessageRequest) (*MessageCCVs, error)
	GetStaticConfig(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*OffRampStaticConfig, error)
	GetSourceChainConfig(ctx context.Context, opts *bind.CallOptions, req *ChainRequest) (*SourceChainConfig, error)
	TypeAndVersion(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (string, error)
}

// OffRampReader reads a CCIP OffRamp over a Client.
type OffRampReader struct {
	c rpc.Client
}

func NewOffRampReader(c rpc.Client) *OffRampReader {
	return &OffRampReader{
		c: c,
	}
}

// GetExecutionState returns how far the OffRamp got with req.MessageID, UNTOUCHED until a verifier quorum lets it run.
func (r *OffRampReader) GetExecutionState(ctx context.Context, opts *bind.CallOptions, req *MessageIDRequest) (MessageExecutionState, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("ccip: getExecutionState: %w", err)
	}

	calldata, err := EncodeGetExecutionState(req.MessageID)
	if err != nil {
		return 0, fmt.Errorf("ccip: getExecutionState: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("ccip: getExecutionState: %w", MapRevertError(err))
	}

	out, err := DecodeGetExecutionState(data)
	if err != nil {
		return 0, fmt.Errorf("ccip: getExecutionState: %w", err)
	}

	return out, nil
}

// GetCCVsForMessage returns the verifiers whose results execute needs for req.EncodedMessage.
func (r *OffRampReader) GetCCVsForMessage(ctx context.Context, opts *bind.CallOptions, req *EncodedMessageRequest) (*MessageCCVs, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getCCVsForMessage: %w", err)
	}

	calldata, err := EncodeGetCCVsForMessage(req.EncodedMessage)
	if err != nil {
		return nil, fmt.Errorf("ccip: getCCVsForMessage: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ccip: getCCVsForMessage: %w", MapRevertError(err))
	}

	out, err := DecodeGetCCVsForMessage(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getCCVsForMessage: %w", err)
	}

	return out, nil
}

// GetStaticConfig returns the OffRamp chain selector, exact-call gas, RMN remote, registry and state buffer.
func (r *OffRampReader) GetStaticConfig(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*OffRampStaticConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getStaticConfig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeOffRampGetStaticConfig())
	if err != nil {
		return nil, fmt.Errorf("ccip: getStaticConfig: %w", MapRevertError(err))
	}

	out, err := DecodeOffRampGetStaticConfig(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getStaticConfig: %w", err)
	}

	return out, nil
}

// GetSourceChainConfig returns the inbound lane config from req.ChainSelector, all zero for an unknown source.
func (r *OffRampReader) GetSourceChainConfig(ctx context.Context, opts *bind.CallOptions, req *ChainRequest) (*SourceChainConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getSourceChainConfig: %w", err)
	}

	calldata, err := EncodeGetSourceChainConfig(req.ChainSelector)
	if err != nil {
		return nil, fmt.Errorf("ccip: getSourceChainConfig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ccip: getSourceChainConfig: %w", MapRevertError(err))
	}

	out, err := DecodeGetSourceChainConfig(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getSourceChainConfig: %w", err)
	}

	return out, nil
}

// TypeAndVersion returns the OffRamp type and version, such as "OffRamp 2.0.0".
func (r *OffRampReader) TypeAndVersion(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("ccip: typeAndVersion: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTypeAndVersion())
	if err != nil {
		return "", fmt.Errorf("ccip: typeAndVersion: %w", MapRevertError(err))
	}

	out, err := DecodeString(data)
	if err != nil {
		return "", fmt.Errorf("ccip: typeAndVersion: %w", err)
	}

	return out, nil
}
