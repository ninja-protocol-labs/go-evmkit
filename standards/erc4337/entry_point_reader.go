package erc4337

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IEntryPointReader = (*EntryPointReader)(nil)

// IEntryPointReader is the read surface of IEntryPoint.
type IEntryPointReader interface {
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
}

// EntryPointReader implements IEntryPointReader over a Client.
type EntryPointReader struct {
	c rpc.Client
}

// NewEntryPointReader returns an EntryPointReader calling contracts via c.
func NewEntryPointReader(c rpc.Client) *EntryPointReader {
	return &EntryPointReader{
		c: c,
	}
}

// GetNonce returns sender's next nonce for key: key << 64 | sequence.
func (r *EntryPointReader) GetNonce(ctx context.Context, opts *bind.CallOptions, req *GetNonceRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: getNonce: %w", err)
	}

	calldata, err := EncodeGetNonce(req.Sender, req.Key)
	if err != nil {
		return nil, fmt.Errorf("erc4337: getNonce: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *EntryPointReader) NonceSequenceNumber(ctx context.Context, opts *bind.CallOptions, req *NonceSequenceNumberRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: nonceSequenceNumber: %w", err)
	}

	calldata, err := EncodeNonceSequenceNumber(req.Sender, req.Key)
	if err != nil {
		return nil, fmt.Errorf("erc4337: nonceSequenceNumber: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4337: nonceSequenceNumber: %w", MapRevertError(err))
	}

	sequence, err := DecodeNonceSequenceNumber(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: nonceSequenceNumber: %w", err)
	}

	return sequence, nil
}

// GetUserOpHash returns EntryPoint's hash of req.Op, the digest the account signs, which HashV08 computes locally.
func (r *EntryPointReader) GetUserOpHash(ctx context.Context, opts *bind.CallOptions, req *GetUserOpHashRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: getUserOpHash: %w", err)
	}

	calldata, err := EncodeGetUserOpHash(req.Op)
	if err != nil {
		return nil, fmt.Errorf("erc4337: getUserOpHash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *EntryPointReader) GetSenderAddress(ctx context.Context, opts *bind.CallOptions, req *GetSenderAddressRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: getSenderAddress: %w", err)
	}

	calldata, err := EncodeGetSenderAddress(req.InitCode)
	if err != nil {
		return nil, fmt.Errorf("erc4337: getSenderAddress: %w", err)
	}

	_, err = bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *EntryPointReader) DelegateAndRevert(ctx context.Context, opts *bind.CallOptions, req *DelegateAndRevertRequest) (*DelegateAndRevertResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: delegateAndRevert: %w", err)
	}

	calldata, err := EncodeDelegateAndRevert(req.Target, req.Data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: delegateAndRevert: %w", err)
	}

	_, err = bind.Call(ctx, r.c, opts, req.Contract, calldata)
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

// SenderCreator returns the helper EntryPoint deploys accounts through, which factories check as msg.sender.
func (r *EntryPointReader) SenderCreator(ctx context.Context, opts *bind.CallOptions, req *EntryPointRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: senderCreator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeSenderCreator())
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
func (r *EntryPointReader) GetPackedUserOpTypeHash(ctx context.Context, opts *bind.CallOptions, req *EntryPointRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: getPackedUserOpTypeHash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetPackedUserOpTypeHash())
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
func (r *EntryPointReader) GetDomainSeparatorV4(ctx context.Context, opts *bind.CallOptions, req *EntryPointRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: getDomainSeparatorV4: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetDomainSeparatorV4())
	if err != nil {
		return nil, fmt.Errorf("erc4337: getDomainSeparatorV4: %w", MapRevertError(err))
	}

	separator, err := DecodeGetDomainSeparatorV4(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: getDomainSeparatorV4: %w", err)
	}

	return separator, nil
}

// GetCurrentUserOpHash returns v0.9's hash of the op being executed, zero outside handleOps, and reverts on v0.8, which lacks it.
func (r *EntryPointReader) GetCurrentUserOpHash(ctx context.Context, opts *bind.CallOptions, req *EntryPointRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: getCurrentUserOpHash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetCurrentUserOpHash())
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
func (r *EntryPointReader) GetDepositInfo(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*DepositInfo, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: getDepositInfo: %w", err)
	}

	calldata, err := EncodeGetDepositInfo(req.Account)
	if err != nil {
		return nil, fmt.Errorf("erc4337: getDepositInfo: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *EntryPointReader) BalanceOf(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: balanceOf: %w", err)
	}

	calldata, err := EncodeBalanceOf(req.Account)
	if err != nil {
		return nil, fmt.Errorf("erc4337: balanceOf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4337: balanceOf: %w", MapRevertError(err))
	}

	balance, err := DecodeBalanceOf(data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: balanceOf: %w", err)
	}

	return balance, nil
}
