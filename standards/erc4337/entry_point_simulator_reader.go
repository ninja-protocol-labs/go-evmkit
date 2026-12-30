package erc4337

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var _ IEntryPointSimulatorReader = (*EntryPointSimulatorReader)(nil)

// IEntryPointSimulatorReader is the read surface of IEntryPointSimulator.
type IEntryPointSimulatorReader interface {
	SimulateValidation(ctx context.Context, opts *bind.CallOptions, req *SimulateValidationRequest) (*ValidationResult, error)
	SimulateHandleOp(ctx context.Context, opts *bind.CallOptions, req *SimulateHandleOpRequest) (*ExecutionResult, error)
	EstimateUserOperationGas(ctx context.Context, opts *bind.CallOptions, req *EstimateUserOperationGasRequest) (*GasEstimate, error)
}

// EntryPointSimulatorReader implements IEntryPointSimulatorReader over a Client.
type EntryPointSimulatorReader struct {
	c rpc.Client
}

// NewEntryPointSimulatorReader returns an EntryPointSimulatorReader calling contracts via c.
func NewEntryPointSimulatorReader(c rpc.Client) *EntryPointSimulatorReader {
	return &EntryPointSimulatorReader{
		c: c,
	}
}

// SimulateValidation runs simulateValidation(op) with EntryPointSimulations code at req.Contract layered over opts.StateOverride.
// Signature failures come back in ValidationData, not as errors.
func (r *EntryPointSimulatorReader) SimulateValidation(ctx context.Context, opts *bind.CallOptions, req *SimulateValidationRequest) (*ValidationResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: simulateValidation: %w", err)
	}

	calldata, err := EncodeSimulateValidation(req.Op)
	if err != nil {
		return nil, fmt.Errorf("erc4337: simulateValidation: %w", err)
	}

	data, err := bind.Call(ctx, r.c, simulationCallOptions(opts, req.Contract, req.Version), req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4337: simulateValidation: %w", MapRevertError(err))
	}

	result, err := DecodeSimulateValidation(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: simulateValidation: %w", err)
	}

	return result, nil
}

// SimulateHandleOp runs simulateHandleOp(op, target, targetCallData) like SimulateValidation, and the op's own execution failure does not revert it.
func (r *EntryPointSimulatorReader) SimulateHandleOp(ctx context.Context, opts *bind.CallOptions, req *SimulateHandleOpRequest) (*ExecutionResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: simulateHandleOp: %w", err)
	}

	calldata, err := EncodeSimulateHandleOp(req.Op, req.Target, req.TargetCallData)
	if err != nil {
		return nil, fmt.Errorf("erc4337: simulateHandleOp: %w", err)
	}

	data, err := bind.Call(ctx, r.c, simulationCallOptions(opts, req.Contract, req.Version), req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4337: simulateHandleOp: %w", MapRevertError(err))
	}

	result, err := DecodeSimulateHandleOp(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: simulateHandleOp: %w", err)
	}

	return result, nil
}

// EstimateUserOperationGas estimates verificationGasLimit by simulateValidation, callGasLimit by eth_estimateGas-seeded eth_simulateV1 checks (not for executeUserOp, which EntryPoint re-encodes) and preVerificationGas from req.Config and req.VerificationGasUsed.
// Every step reads the one block bind.PinBlock pins opts to and gives the sender a 2^128 wei balance, so the result says nothing about whether its real balance can pay.
func (r *EntryPointSimulatorReader) EstimateUserOperationGas(ctx context.Context, opts *bind.CallOptions, req *EstimateUserOperationGasRequest) (*GasEstimate, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w", err)
	}
	opts, err := bind.PinBlock(ctx, r.c, opts)
	if err != nil {
		return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w", err)
	}
	block, err := opts.BlockParam()
	if err != nil {
		return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w", err)
	}

	op := req.simulationOp()
	simOpts := simulationCallOptions(opts, req.Contract, req.Version)
	simOpts.StateOverride.WithBalance(op.Sender, estimationBalance)

	calldata, err := EncodeSimulateValidation(op)
	if err != nil {
		return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w", err)
	}
	data, err := bind.Call(ctx, r.c, simOpts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4337: estimateUserOperationGas: simulateValidation: %w", MapRevertError(err))
	}
	validation, err := DecodeSimulateValidation(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w", err)
	}
	verificationGasLimit := ops.BigSub(validation.ReturnInfo.PreOpGas, op.PreVerificationGas)

	if !op.CallGasLimit.IsUint64() {
		return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w: call gas limit exceeds uint64", bind.ErrInvalidRequest)
	}
	from := opts.From
	if from == nil {
		from = new(types.Address)
	}
	simulate := bind.NewSimulateOptions().WithBlock(opts.Block).WithStateOverride(simOpts.StateOverride)
	simulate.RequireCanonical = opts.RequireCanonical

	var lo uint64
	hi := op.CallGasLimit.Uint64()
	limit := hi
	sel := executeUserOpFn.Selector()
	hinted := (op.Factory == nil || (op.IsEIP7702() && len(op.FactoryData) == 0)) && !bytes.HasPrefix(op.CallData, sel[:])
	if hinted {
		args := rpc.NewCallArgs(req.Contract.String(), "", encoding.Hex.EncodePrefixed(op.CallData)).WithTo(op.Sender.String())
		var gasHex string
		elem := rpc.ETHEstimateGas("callGasLimit", args, block, opts.StateOverride.Clone().WithBalance(op.Sender, estimationBalance), &gasHex)
		if err := r.c.Call(ctx, elem); err != nil {
			reason, hasReason := RevertData(err)
			rpcErr, isRPC := errors.AsType[*rpc.ResponseError](err)
			switch {
			case hasReason:
				return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w: %w", ErrUserOperationReverted, DecodeError(reason))
			case isRPC && rpcErr.Reverted():
				return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w: %w", ErrUserOperationReverted, err)
			default:
				return nil, fmt.Errorf("erc4337: estimateUserOperationGas: callGasLimit: %w", err)
			}
		}
		gas, err := encoding.Hex.DecodeUint64(gasHex)
		if err != nil {
			return nil, fmt.Errorf("erc4337: estimateUserOperationGas: callGasLimit: %w", err)
		}
		limit = min(max(gas, transactionGas)-transactionGas, hi)
	}

	for {
		op.CallGasLimit = ops.BigFromUint(limit)
		calldata, err := EncodeSimulateHandleOp(op, nil, nil)
		if err != nil {
			return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w", err)
		}
		results, err := bind.Simulate(ctx, r.c, simulate, []bind.SimulateCall{bind.NewSimulateCall(from, req.Contract, nil, calldata)})
		if err != nil {
			return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w", err)
		}
		if !results[0].Success {
			return nil, fmt.Errorf("erc4337: estimateUserOperationGas: simulateHandleOp: %w", MapRevertError(results[0].Error))
		}
		events, err := ExtractUserOperationEvents(results[0].Logs)
		if err != nil {
			return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w", err)
		}
		var event *UserOperationEvent
		for i := range events {
			if !events[i].Contract.Equal(req.Contract) ||
				!events[i].Sender.Equal(op.Sender) ||
				events[i].Nonce == nil ||
				events[i].Nonce.Cmp(op.Nonce) != 0 {
				continue
			}
			if event != nil {
				return nil, fmt.Errorf("erc4337: estimateUserOperationGas: simulateHandleOp: %w: more than one UserOperationEvent for %s nonce %s", rpc.ErrInvalidResponse, op.Sender, op.Nonce)
			}
			event = &events[i]
		}
		if event == nil {
			return nil, fmt.Errorf("erc4337: estimateUserOperationGas: simulateHandleOp: %w: no UserOperationEvent for %s nonce %s", rpc.ErrInvalidResponse, op.Sender, op.Nonce)
		}

		if event.Success {
			hi = limit
		} else if limit < hi {
			lo = limit
		} else {
			reasons, err := ExtractUserOperationRevertReasons(results[0].Logs)
			if err != nil {
				return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w", err)
			}
			var reason []byte
			for _, rs := range reasons {
				if rs.Contract.Equal(req.Contract) && rs.UserOpHash != nil && event.UserOpHash != nil && *rs.UserOpHash == *event.UserOpHash {
					reason = rs.RevertReason
					break
				}
			}
			return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w: at call gas limit %d: %w", ErrUserOperationReverted, limit, DecodeError(reason))
		}

		if hinted {
			hinted = false
			if event.Success {
				break
			}
			limit = hi
			continue
		}
		if hi-lo <= callGasTolerance {
			break
		}
		limit = lo + (hi-lo)/2
	}
	callGasLimit := ops.BigFromUint(hi)

	priced := *req.Op
	priced.VerificationGasLimit = verificationGasLimit
	priced.CallGasLimit = callGasLimit
	if priced.PreVerificationGas == nil {
		priced.PreVerificationGas = big.NewInt(transactionGas)
	}
	config := req.Config
	if config == nil {
		config = DefaultPreVerificationGasConfig()
	}
	preVerificationGas, err := EstimatePreVerificationGas(&priced, config, req.VerificationGasUsed, req.Authorization)
	if err != nil {
		return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w", err)
	}

	estimate := NewGasEstimate(preVerificationGas, verificationGasLimit, callGasLimit)
	estimate.VerificationGasUsed = req.VerificationGasUsed
	return estimate, nil
}
