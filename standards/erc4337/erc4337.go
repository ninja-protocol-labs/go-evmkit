// Package erc4337 is a client for ERC-4337 account abstraction: UserOperation packing and v0.8 hashing, and EntryPoint v0.8 (IEntryPoint, IStakeManager, INonceManager).
package erc4337

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// IEntryPoint mirrors EntryPoint v0.8's external surface: IEntryPoint, IStakeManager, INonceManager and its public views.
type IEntryPoint interface {
	GetNonce(ctx context.Context, opts *bind.CallOptions, req *GetNonceRequest) (*big.Int, error)
	NonceSequenceNumber(ctx context.Context, opts *bind.CallOptions, req *NonceSequenceNumberRequest) (*big.Int, error)
	GetUserOpHash(ctx context.Context, opts *bind.CallOptions, req *GetUserOpHashRequest) (*types.Hash, error)
	GetSenderAddress(ctx context.Context, opts *bind.CallOptions, req *GetSenderAddressRequest) (*types.Address, error)
	DelegateAndRevert(ctx context.Context, opts *bind.CallOptions, req *DelegateAndRevertRequest) (*DelegateAndRevertResult, error)
	SenderCreator(ctx context.Context, opts *bind.CallOptions, req *EntryPointRequest) (*types.Address, error)
	GetPackedUserOpTypeHash(ctx context.Context, opts *bind.CallOptions, req *EntryPointRequest) (*types.Hash, error)
	GetDomainSeparatorV4(ctx context.Context, opts *bind.CallOptions, req *EntryPointRequest) (*types.Hash, error)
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

var _ IEntryPoint = (*EntryPoint)(nil)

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
