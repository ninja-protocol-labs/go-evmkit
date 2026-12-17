// Package erc4337 is a client for ERC-4337 account abstraction: UserOperation packing and v0.8/v0.9 hashing, EntryPoint v0.8/v0.9 (IEntryPoint, IStakeManager, INonceManager), IAggregator and BaseAccount calldata.
package erc4337

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// IEntryPoint mirrors EntryPoint v0.8/v0.9's external surface: IEntryPoint, IStakeManager, INonceManager and its public views.
type IEntryPoint interface {
	GetNonce(ctx context.Context, opts *bind.CallOptions, req *GetNonceRequest) (*big.Int, error)
	NonceSequenceNumber(ctx context.Context, opts *bind.CallOptions, req *NonceSequenceNumberRequest) (*big.Int, error)
	GetUserOpHash(ctx context.Context, opts *bind.CallOptions, req *GetUserOpHashRequest) (*types.Hash, error)
	GetSenderAddress(ctx context.Context, opts *bind.CallOptions, req *GetSenderAddressRequest) (*types.Address, error)
	DelegateAndRevert(ctx context.Context, opts *bind.CallOptions, req *DelegateAndRevertRequest) (*DelegateAndRevertResult, error)
	SenderCreator(ctx context.Context, opts *bind.CallOptions, req *EntryPointRequest) (*types.Address, error)
	GetPackedUserOpTypeHash(ctx context.Context, opts *bind.CallOptions, req *EntryPointRequest) (*types.Hash, error)
	GetDomainSeparatorV4(ctx context.Context, opts *bind.CallOptions, req *EntryPointRequest) (*types.Hash, error)
	GetCurrentUserOpHash(ctx context.Context, opts *bind.CallOptions, req *EntryPointRequest) (*types.Hash, error)
	GetDepositInfo(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*DepositInfo, error)
	BalanceOf(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*big.Int, error)

	HandleOps(ctx context.Context, opts *bind.TransactOptions, req *HandleOpsRequest) (core.Transaction, *types.Hash, error)
	HandleAggregatedOps(ctx context.Context, opts *bind.TransactOptions, req *HandleAggregatedOpsRequest) (core.Transaction, *types.Hash, error)
	DepositTo(ctx context.Context, opts *bind.TransactOptions, req *DepositToRequest) (core.Transaction, *types.Hash, error)
	AddStake(ctx context.Context, opts *bind.TransactOptions, req *AddStakeRequest) (core.Transaction, *types.Hash, error)
	UnlockStake(ctx context.Context, opts *bind.TransactOptions, req *EntryPointRequest) (core.Transaction, *types.Hash, error)
	WithdrawStake(ctx context.Context, opts *bind.TransactOptions, req *WithdrawStakeRequest) (core.Transaction, *types.Hash, error)
	WithdrawTo(ctx context.Context, opts *bind.TransactOptions, req *WithdrawToRequest) (core.Transaction, *types.Hash, error)
	IncrementNonce(ctx context.Context, opts *bind.TransactOptions, req *IncrementNonceRequest) (core.Transaction, *types.Hash, error)
}

// IAggregator mirrors IAggregator, the signature aggregator a bundler queries before handleAggregatedOps.
type IAggregator interface {
	ValidateSignatures(ctx context.Context, opts *bind.CallOptions, req *ValidateSignaturesRequest) error
	ValidateUserOpSignature(ctx context.Context, opts *bind.CallOptions, req *ValidateUserOpSignatureRequest) ([]byte, error)
	AggregateSignatures(ctx context.Context, opts *bind.CallOptions, req *AggregateSignaturesRequest) ([]byte, error)
}

// IEntryPointSimulator runs EntryPointSimulations by state override at the EntryPoint address and estimates op gas; it mirrors no deployed contract.
type IEntryPointSimulator interface {
	SimulateValidation(ctx context.Context, opts *bind.CallOptions, req *SimulateValidationRequest) (*ValidationResult, error)
	SimulateHandleOp(ctx context.Context, opts *bind.CallOptions, req *SimulateHandleOpRequest) (*ExecutionResult, error)
	EstimateUserOperationGas(ctx context.Context, opts *bind.CallOptions, req *EstimateUserOperationGasRequest) (*GasEstimate, error)
}

var (
	_ IEntryPoint          = (*EntryPoint)(nil)
	_ IAggregator          = (*EntryPoint)(nil)
	_ IEntryPointSimulator = (*EntryPoint)(nil)
)

// EntryPoint calls any EntryPoint v0.8 deployment over a Client; it holds no contract address.
type EntryPoint struct {
	c rpc.Client
}

// New returns an EntryPoint calling contracts via cli.
func New(cli rpc.Client) *EntryPoint {
	return &EntryPoint{
		c: cli,
	}
}

// GetNonce returns sender's next nonce for key: key << 64 | sequence.
func (e *EntryPoint) GetNonce(ctx context.Context, opts *bind.CallOptions, req *GetNonceRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: getNonce: %w", err)
	}

	calldata, err := EncodeGetNonce(req.Sender, req.Key)
	if err != nil {
		return nil, fmt.Errorf("erc4337: getNonce: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4337: getNonce: %w", MapRevertError(err))
	}

	nonce, err := DecodeGetNonce(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: getNonce: %w", err)
	}

	return nonce, nil
}

// NonceSequenceNumber returns sender's sequence for key, without the key.
func (e *EntryPoint) NonceSequenceNumber(ctx context.Context, opts *bind.CallOptions, req *NonceSequenceNumberRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: nonceSequenceNumber: %w", err)
	}

	calldata, err := EncodeNonceSequenceNumber(req.Sender, req.Key)
	if err != nil {
		return nil, fmt.Errorf("erc4337: nonceSequenceNumber: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4337: nonceSequenceNumber: %w", MapRevertError(err))
	}

	sequence, err := DecodeNonceSequenceNumber(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: nonceSequenceNumber: %w", err)
	}

	return sequence, nil
}

// GetUserOpHash returns EntryPoint's hash of req.Op, the digest the account signs; HashV08 computes it locally.
func (e *EntryPoint) GetUserOpHash(ctx context.Context, opts *bind.CallOptions, req *GetUserOpHashRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: getUserOpHash: %w", err)
	}

	calldata, err := EncodeGetUserOpHash(req.Op)
	if err != nil {
		return nil, fmt.Errorf("erc4337: getUserOpHash: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4337: getUserOpHash: %w", MapRevertError(err))
	}

	hash, err := DecodeGetUserOpHash(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: getUserOpHash: %w", err)
	}

	return hash, nil
}

// GetSenderAddress returns the account req.InitCode deploys, read from the SenderAddressResult revert getSenderAddress always ends with.
func (e *EntryPoint) GetSenderAddress(ctx context.Context, opts *bind.CallOptions, req *GetSenderAddressRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: getSenderAddress: %w", err)
	}

	calldata, err := EncodeGetSenderAddress(req.InitCode)
	if err != nil {
		return nil, fmt.Errorf("erc4337: getSenderAddress: %w", err)
	}

	_, err = bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err == nil {
		return nil, fmt.Errorf("erc4337: getSenderAddress: %w", ErrNoRevert)
	}
	data, ok := RevertData(err)
	if !ok {
		return nil, fmt.Errorf("erc4337: getSenderAddress: %w", MapRevertError(err))
	}
	if abi.Selector(data[:4]) != errSenderAddressResult.Selector() {
		return nil, fmt.Errorf("erc4337: getSenderAddress: %w", MapRevertError(err))
	}

	sender, err := DecodeSenderAddressResult(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: getSenderAddress: %w", err)
	}

	return sender, nil
}

// DelegateAndRevert delegatecalls req.Target with req.Data from EntryPoint and returns the DelegateAndRevert(success, ret) it always reverts with.
func (e *EntryPoint) DelegateAndRevert(ctx context.Context, opts *bind.CallOptions, req *DelegateAndRevertRequest) (*DelegateAndRevertResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: delegateAndRevert: %w", err)
	}

	calldata, err := EncodeDelegateAndRevert(req.Target, req.Data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: delegateAndRevert: %w", err)
	}

	_, err = bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err == nil {
		return nil, fmt.Errorf("erc4337: delegateAndRevert: %w", ErrNoRevert)
	}
	data, ok := RevertData(err)
	if !ok {
		return nil, fmt.Errorf("erc4337: delegateAndRevert: %w", MapRevertError(err))
	}
	if abi.Selector(data[:4]) != errDelegateAndRevert.Selector() {
		return nil, fmt.Errorf("erc4337: delegateAndRevert: %w", MapRevertError(err))
	}

	result, err := DecodeDelegateAndRevertResult(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: delegateAndRevert: %w", err)
	}

	return result, nil
}

// SenderCreator returns the helper EntryPoint deploys accounts through; factories check it as msg.sender.
func (e *EntryPoint) SenderCreator(ctx context.Context, opts *bind.CallOptions, req *EntryPointRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: senderCreator: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeSenderCreator())
	if err != nil {
		return nil, fmt.Errorf("erc4337: senderCreator: %w", MapRevertError(err))
	}

	creator, err := DecodeSenderCreator(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: senderCreator: %w", err)
	}

	return creator, nil
}

// GetPackedUserOpTypeHash returns EntryPoint's PackedUserOperation typehash.
func (e *EntryPoint) GetPackedUserOpTypeHash(ctx context.Context, opts *bind.CallOptions, req *EntryPointRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: getPackedUserOpTypeHash: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeGetPackedUserOpTypeHash())
	if err != nil {
		return nil, fmt.Errorf("erc4337: getPackedUserOpTypeHash: %w", MapRevertError(err))
	}

	typehash, err := DecodeGetPackedUserOpTypeHash(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: getPackedUserOpTypeHash: %w", err)
	}

	return typehash, nil
}

// GetDomainSeparatorV4 returns EntryPoint's EIP-712 domain separator ("ERC4337", "1", chain id, EntryPoint).
func (e *EntryPoint) GetDomainSeparatorV4(ctx context.Context, opts *bind.CallOptions, req *EntryPointRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: getDomainSeparatorV4: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeGetDomainSeparatorV4())
	if err != nil {
		return nil, fmt.Errorf("erc4337: getDomainSeparatorV4: %w", MapRevertError(err))
	}

	separator, err := DecodeGetDomainSeparatorV4(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: getDomainSeparatorV4: %w", err)
	}

	return separator, nil
}

// GetCurrentUserOpHash returns v0.9's hash of the op being executed, zero outside handleOps; v0.8 has no such function and reverts.
func (e *EntryPoint) GetCurrentUserOpHash(ctx context.Context, opts *bind.CallOptions, req *EntryPointRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: getCurrentUserOpHash: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeGetCurrentUserOpHash())
	if err != nil {
		return nil, fmt.Errorf("erc4337: getCurrentUserOpHash: %w", MapRevertError(err))
	}

	hash, err := DecodeGetCurrentUserOpHash(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: getCurrentUserOpHash: %w", err)
	}

	return hash, nil
}

// GetDepositInfo returns req.Account's deposit and stake.
func (e *EntryPoint) GetDepositInfo(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*DepositInfo, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: getDepositInfo: %w", err)
	}

	calldata, err := EncodeGetDepositInfo(req.Account)
	if err != nil {
		return nil, fmt.Errorf("erc4337: getDepositInfo: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4337: getDepositInfo: %w", MapRevertError(err))
	}

	info, err := DecodeGetDepositInfo(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: getDepositInfo: %w", err)
	}

	return info, nil
}

// BalanceOf returns req.Account's deposit, what EntryPoint charges ops before the account's own balance.
func (e *EntryPoint) BalanceOf(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: balanceOf: %w", err)
	}

	calldata, err := EncodeBalanceOf(req.Account)
	if err != nil {
		return nil, fmt.Errorf("erc4337: balanceOf: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4337: balanceOf: %w", MapRevertError(err))
	}

	balance, err := DecodeBalanceOf(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: balanceOf: %w", err)
	}

	return balance, nil
}

// HandleOps sends a bundle as opts.Signer; an EIP-7702 op's first delegation needs opts' builder to carry the sender's authorization (tx.NewSetCodeBuilder).
func (e *EntryPoint) HandleOps(ctx context.Context, opts *bind.TransactOptions, req *HandleOpsRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc4337: handleOps: %w", err)
	}

	calldata, err := EncodeHandleOps(req.Ops, req.Beneficiary)
	if err != nil {
		return nil, nil, fmt.Errorf("erc4337: handleOps: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc4337: handleOps: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// HandleAggregatedOps sends a bundle whose ops are grouped by signature aggregator.
func (e *EntryPoint) HandleAggregatedOps(ctx context.Context, opts *bind.TransactOptions, req *HandleAggregatedOpsRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc4337: handleAggregatedOps: %w", err)
	}

	calldata, err := EncodeHandleAggregatedOps(req.OpsPerAggregator, req.Beneficiary)
	if err != nil {
		return nil, nil, fmt.Errorf("erc4337: handleAggregatedOps: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc4337: handleAggregatedOps: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// DepositTo adds opts' value to req.Account's deposit.
func (e *EntryPoint) DepositTo(ctx context.Context, opts *bind.TransactOptions, req *DepositToRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc4337: depositTo: %w", err)
	}

	calldata, err := EncodeDepositTo(req.Account)
	if err != nil {
		return nil, nil, fmt.Errorf("erc4337: depositTo: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc4337: depositTo: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// AddStake adds opts' value to opts.Signer's stake and sets its unstake delay.
func (e *EntryPoint) AddStake(ctx context.Context, opts *bind.TransactOptions, req *AddStakeRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc4337: addStake: %w", err)
	}

	calldata, err := EncodeAddStake(req.UnstakeDelaySec)
	if err != nil {
		return nil, nil, fmt.Errorf("erc4337: addStake: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc4337: addStake: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// UnlockStake starts opts.Signer's unstake delay; WithdrawStake works once it has passed.
func (e *EntryPoint) UnlockStake(ctx context.Context, opts *bind.TransactOptions, req *EntryPointRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc4337: unlockStake: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, EncodeUnlockStake())
	if err != nil {
		return signed, nil, fmt.Errorf("erc4337: unlockStake: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// WithdrawStake sends opts.Signer's whole unlocked stake to req.WithdrawAddress.
func (e *EntryPoint) WithdrawStake(ctx context.Context, opts *bind.TransactOptions, req *WithdrawStakeRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc4337: withdrawStake: %w", err)
	}

	calldata, err := EncodeWithdrawStake(req.WithdrawAddress)
	if err != nil {
		return nil, nil, fmt.Errorf("erc4337: withdrawStake: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc4337: withdrawStake: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// WithdrawTo sends req.WithdrawAmount of opts.Signer's deposit to req.WithdrawAddress.
func (e *EntryPoint) WithdrawTo(ctx context.Context, opts *bind.TransactOptions, req *WithdrawToRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc4337: withdrawTo: %w", err)
	}

	calldata, err := EncodeWithdrawTo(req.WithdrawAddress, req.WithdrawAmount)
	if err != nil {
		return nil, nil, fmt.Errorf("erc4337: withdrawTo: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc4337: withdrawTo: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// IncrementNonce moves opts.Signer's own sequence for req.Key, e.g. to invalidate a signed op.
func (e *EntryPoint) IncrementNonce(ctx context.Context, opts *bind.TransactOptions, req *IncrementNonceRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc4337: incrementNonce: %w", err)
	}

	calldata, err := EncodeIncrementNonce(req.Key)
	if err != nil {
		return nil, nil, fmt.Errorf("erc4337: incrementNonce: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc4337: incrementNonce: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// ValidateSignatures returns nil when req.Signature is a valid aggregate of req.UserOps; a mismatch reverts.
func (e *EntryPoint) ValidateSignatures(ctx context.Context, opts *bind.CallOptions, req *ValidateSignaturesRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc4337: validateSignatures: %w", err)
	}

	calldata, err := EncodeValidateSignatures(req.UserOps, req.Signature)
	if err != nil {
		return fmt.Errorf("erc4337: validateSignatures: %w", err)
	}

	if _, err := bind.Call(ctx, e.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc4337: validateSignatures: %w", MapRevertError(err))
	}
	return nil
}

// ValidateUserOpSignature checks req.UserOp's own signature and returns the value to put in its signature field for handleAggregatedOps.
func (e *EntryPoint) ValidateUserOpSignature(ctx context.Context, opts *bind.CallOptions, req *ValidateUserOpSignatureRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: validateUserOpSignature: %w", err)
	}

	calldata, err := EncodeValidateUserOpSignature(req.UserOp)
	if err != nil {
		return nil, fmt.Errorf("erc4337: validateUserOpSignature: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4337: validateUserOpSignature: %w", MapRevertError(err))
	}

	sig, err := DecodeValidateUserOpSignature(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: validateUserOpSignature: %w", err)
	}
	return sig, nil
}

// AggregateSignatures returns the aggregated signature of req.UserOps, the UserOpsPerAggregator signature.
func (e *EntryPoint) AggregateSignatures(ctx context.Context, opts *bind.CallOptions, req *AggregateSignaturesRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: aggregateSignatures: %w", err)
	}

	calldata, err := EncodeAggregateSignatures(req.UserOps)
	if err != nil {
		return nil, fmt.Errorf("erc4337: aggregateSignatures: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4337: aggregateSignatures: %w", MapRevertError(err))
	}

	sig, err := DecodeAggregateSignatures(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: aggregateSignatures: %w", err)
	}
	return sig, nil
}

// SimulateValidation runs simulateValidation(op) with EntryPointSimulations code at req.Contract layered over opts.StateOverride; signature failures come back in ValidationData, not as errors.
func (e *EntryPoint) SimulateValidation(ctx context.Context, opts *bind.CallOptions, req *SimulateValidationRequest) (*ValidationResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: simulateValidation: %w", err)
	}

	calldata, err := EncodeSimulateValidation(req.Op)
	if err != nil {
		return nil, fmt.Errorf("erc4337: simulateValidation: %w", err)
	}

	data, err := bind.Call(ctx, e.c, simulationCallOptions(opts, req.Contract, req.Version), req.Contract, calldata)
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

	data, err := bind.Call(ctx, e.c, simulationCallOptions(opts, req.Contract, req.Version), req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4337: simulateHandleOp: %w", MapRevertError(err))
	}

	result, err := DecodeSimulateHandleOp(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: simulateHandleOp: %w", err)
	}

	return result, nil
}

// EstimateUserOperationGas estimates verificationGasLimit from simulateValidation, callGasLimit by eth_simulateV1 checks seeded with eth_estimateGas (skipped for executeUserOp, which EntryPoint re-encodes), and preVerificationGas from req.Config; every step gives the sender a 2^128 wei balance, so the result says nothing about whether its real balance can pay.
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
	simOpts := simulationCallOptions(opts, req.Contract, req.Version)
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

	var lo uint64
	hi := op.CallGasLimit.Uint64()
	limit := hi
	sel := executeUserOpFn.Selector()
	hinted := (op.Factory == nil || (op.IsEIP7702() && len(op.FactoryData) == 0)) && !bytes.HasPrefix(op.CallData, sel[:])
	if hinted {
		args := rpc.NewCallArgs(req.Contract.String(), "", encoding.Hex.EncodePrefixed(op.CallData)).WithTo(op.Sender.String())
		var gasHex string
		elem := rpc.ETHEstimateGas("callGasLimit", args, block, opts.StateOverride.Clone().WithBalance(op.Sender, estimationBalance), &gasHex)
		if err := e.c.Call(ctx, elem); err != nil {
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
		op.CallGasLimit = new(big.Int).SetUint64(limit)
		calldata, err := EncodeSimulateHandleOp(op, nil, nil)
		if err != nil {
			return nil, fmt.Errorf("erc4337: estimateUserOperationGas: %w", err)
		}
		results, err := bind.Simulate(ctx, e.c, simulate, []bind.SimulateCall{bind.NewSimulateCall(from, req.Contract, nil, calldata)})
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
			if events[i].Contract.Equal(req.Contract) && events[i].Sender.Equal(op.Sender) {
				event = &events[i]
				break
			}
		}
		if event == nil {
			return nil, fmt.Errorf("erc4337: estimateUserOperationGas: simulateHandleOp: no UserOperationEvent for %s", op.Sender)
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
			for _, r := range reasons {
				if r.Contract.Equal(req.Contract) && r.Sender.Equal(op.Sender) {
					reason = r.RevertReason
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
