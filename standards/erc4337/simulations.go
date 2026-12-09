package erc4337

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

//go:embed data/EntryPointSimulations.hex
var entryPointSimulationsHex string

// EntryPointSimulationsCode is EntryPointSimulations' runtime code from @account-abstraction/contracts@0.8.0, run by state override at the EntryPoint address.
var EntryPointSimulationsCode = func() []byte {
	code, err := encoding.Hex.Decode(strings.TrimSpace(entryPointSimulationsHex))
	if err != nil {
		panic("erc4337: embedded EntryPointSimulations code: " + err.Error())
	}
	return code
}()

// IEntryPointSimulator runs EntryPointSimulations by state override at the EntryPoint address and estimates op gas; it mirrors no deployed contract.
type IEntryPointSimulator interface {
	SimulateValidation(ctx context.Context, opts *bind.CallOptions, req *SimulateValidationRequest) (*ValidationResult, error)
	SimulateHandleOp(ctx context.Context, opts *bind.CallOptions, req *SimulateHandleOpRequest) (*ExecutionResult, error)
	EstimateUserOperationGas(ctx context.Context, opts *bind.CallOptions, req *EstimateUserOperationGasRequest) (*GasEstimate, error)
}

var _ IEntryPointSimulator = (*EntryPoint)(nil)

// transactionGas is the 21,000 base cost eth_estimateGas includes and callGasLimit does not.
const transactionGas = 21_000

// callGasTolerance is the gap at which EstimateUserOperationGas stops its callGasLimit binary search.
const callGasTolerance = 1000

// estimationBalance is the sender balance EstimateUserOperationGas sets so any prefund at the estimation ceilings is payable.
var estimationBalance = new(big.Int).Lsh(big.NewInt(1), 128)

// SimulateValidation runs simulateValidation(op) with EntryPointSimulations code at req.Contract layered over opts.StateOverride; signature failures come back in ValidationData, not as errors.
func (e *EntryPoint) SimulateValidation(ctx context.Context, opts *bind.CallOptions, req *SimulateValidationRequest) (*ValidationResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: simulateValidation: %w", err)
	}

	calldata, err := EncodeSimulateValidation(req.Op)
	if err != nil {
		return nil, fmt.Errorf("erc4337: simulateValidation: %w", err)
	}

	data, err := bind.Call(ctx, e.c, simulationCallOptions(opts, req.Contract), req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4337: simulateValidation: %w", MapRevertError(err))
	}

	result, err := DecodeSimulateValidation(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: simulateValidation: %w", err)
	}

	return result, nil
}

// SimulateHandleOp runs simulateHandleOp(op, target, targetCallData) like SimulateValidation; the op's own execution failure does not revert it.
func (e *EntryPoint) SimulateHandleOp(ctx context.Context, opts *bind.CallOptions, req *SimulateHandleOpRequest) (*ExecutionResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: simulateHandleOp: %w", err)
	}

	calldata, err := EncodeSimulateHandleOp(req.Op, req.Target, req.TargetCallData)
	if err != nil {
		return nil, fmt.Errorf("erc4337: simulateHandleOp: %w", err)
	}

	data, err := bind.Call(ctx, e.c, simulationCallOptions(opts, req.Contract), req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4337: simulateHandleOp: %w", MapRevertError(err))
	}

	result, err := DecodeSimulateHandleOp(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: simulateHandleOp: %w", err)
	}

	return result, nil
}

// EstimateUserOperationGas estimates verificationGasLimit from simulateValidation, callGasLimit by eth_simulateV1 checks seeded with eth_estimateGas, and preVerificationGas from req.Config.
func (e *EntryPoint) EstimateUserOperationGas(ctx context.Context, opts *bind.CallOptions, req *EstimateUserOperationGasRequest) (*GasEstimate, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w", err)
	}
	if opts == nil {
		opts = bind.NewCallOptions()
	}
	block := opts.Block
	if block == "" {
		block = rpc.BlockTagLatest
	}

	op := req.simulationOp()
	simOpts := simulationCallOptions(opts, req.Contract)
	simOpts.StateOverride.WithBalance(op.Sender, estimationBalance)

	calldata, err := EncodeSimulateValidation(op)
	if err != nil {
		return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w", err)
	}
	data, err := bind.Call(ctx, e.c, simOpts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4337: estimateUserOperationGas: simulateValidation: %w", MapRevertError(err))
	}
	validation, err := DecodeSimulateValidation(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w", err)
	}
	verificationGasLimit := new(big.Int).Sub(validation.ReturnInfo.PreOpGas, op.PreVerificationGas)

	if !op.CallGasLimit.IsUint64() {
		return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w: call gas limit exceeds uint64", bind.ErrInvalidRequest)
	}
	from := opts.From
	if from == nil {
		from = new(types.Address)
	}
	simulate := bind.NewSimulateOptions().WithBlock(block).WithStateOverride(simOpts.StateOverride)
	execute := func(limit uint64) (bool, []byte, error) {
		attempt := *op
		attempt.CallGasLimit = new(big.Int).SetUint64(limit)
		calldata, err := EncodeSimulateHandleOp(&attempt, nil, nil)
		if err != nil {
			return false, nil, err
		}
		results, err := bind.Simulate(ctx, e.c, simulate, []bind.SimulateCall{bind.NewSimulateCall(from, req.Contract, nil, calldata)})
		if err != nil {
			return false, nil, err
		}
		if !results[0].Success {
			return false, nil, fmt.Errorf("simulateHandleOp: %w", MapRevertError(results[0].Error))
		}
		events, err := ExtractUserOperationEvents(results[0].Logs)
		if err != nil {
			return false, nil, err
		}
		for _, event := range events {
			if !event.Contract.Equal(req.Contract) || !event.Sender.Equal(op.Sender) {
				continue
			}
			if event.Success {
				return true, nil, nil
			}
			reasons, err := ExtractUserOperationRevertReasons(results[0].Logs)
			if err != nil {
				return false, nil, err
			}
			for _, reason := range reasons {
				if reason.Contract.Equal(req.Contract) && reason.Sender.Equal(op.Sender) {
					return false, reason.RevertReason, nil
				}
			}
			return false, nil, nil
		}
		return false, nil, fmt.Errorf("simulateHandleOp: no UserOperationEvent for %s", op.Sender)
	}

	var lo uint64
	hi := op.CallGasLimit.Uint64()
	if op.Factory == nil || (op.IsEIP7702() && len(op.FactoryData) == 0) {
		params := map[string]any{
			"from": req.Contract.String(),
			"to":   op.Sender.String(),
			"data": encoding.Hex.EncodePrefixed(op.CallData),
		}
		var gasHex string
		if err := e.c.Call(ctx, rpc.ETHEstimateGas("callGasLimit", params, block, opts.StateOverride, &gasHex)); err != nil {
			if reason, ok := RevertData(err); ok {
				return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w: %w", ErrUserOperationReverted, DecodeError(reason))
			}
			if rpcErr, ok := errors.AsType[*rpc.ResponseError](err); ok && rpcErr.Reverted() {
				return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w: %w", ErrUserOperationReverted, err)
			}
			return nil, fmt.Errorf("erc4337: estimateUserOperationGas: callGasLimit: %w", err)
		}
		gas, err := encoding.Hex.DecodeUint64(gasHex)
		if err != nil {
			return nil, fmt.Errorf("erc4337: estimateUserOperationGas: callGasLimit: %w", err)
		}
		hint := max(gas, transactionGas) - transactionGas
		ok, _, err := execute(hint)
		if err != nil {
			return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w", err)
		}
		if ok {
			hi = hint
		} else if hint < hi {
			lo = hint
		}
	}

	if lo != 0 || hi == op.CallGasLimit.Uint64() {
		ok, reason, err := execute(hi)
		if err != nil {
			return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w", err)
		}
		if !ok {
			return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w: %w", ErrUserOperationReverted, DecodeError(reason))
		}
		for hi-lo > callGasTolerance {
			mid := lo + (hi-lo)/2
			ok, _, err := execute(mid)
			if err != nil {
				return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w", err)
			}
			if ok {
				hi = mid
				continue
			}
			lo = mid
		}
	}
	callGasLimit := new(big.Int).SetUint64(hi)

	priced := *req.Op
	priced.VerificationGasLimit = verificationGasLimit
	priced.CallGasLimit = callGasLimit
	if priced.PreVerificationGas == nil {
		priced.PreVerificationGas = big.NewInt(transactionGas)
	}
	config := req.Config
	if config == nil {
		config = &DefaultPreVerificationGasConfig
	}
	preVerificationGas, err := EstimatePreVerificationGas(&priced, config, 0, req.Authorization)
	if err != nil {
		return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w", err)
	}

	return NewGasEstimate(preVerificationGas, verificationGasLimit, callGasLimit), nil
}

// simulationCallOptions copies opts with a cloned StateOverride that also puts EntryPointSimulationsCode at contract.
func simulationCallOptions(opts *bind.CallOptions, contract *types.Address) *bind.CallOptions {
	out := bind.NewCallOptions()
	if opts != nil {
		*out = *opts
	}
	out.StateOverride = out.StateOverride.Clone().WithCode(contract, EntryPointSimulationsCode)
	return out
}
