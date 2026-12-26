package v4

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ITakerPositionManagerReader = (*TakerPositionManagerReader)(nil)

// ITakerPositionManagerReader is the read surface of ITakerPositionManager plus eth_call simulations of its actions.
type ITakerPositionManagerReader interface {
	IsSpokeRegistered(ctx context.Context, opts *bind.CallOptions, req *IsSpokeRegisteredRequest) (bool, error)
	GetRescueGuardian(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Address, error)
	GetWithdrawAllowance(ctx context.Context, opts *bind.CallOptions, req *TakerAllowanceRequest) (*big.Int, error)
	GetBorrowAllowance(ctx context.Context, opts *bind.CallOptions, req *TakerAllowanceRequest) (*big.Int, error)
	CallWithdrawOnBehalfOf(ctx context.Context, opts *bind.CallOptions, req *WithdrawOnBehalfOfRequest) (*ActionResult, error)
	CallBorrowOnBehalfOf(ctx context.Context, opts *bind.CallOptions, req *BorrowOnBehalfOfRequest) (*ActionResult, error)
	GetDomainSeparator(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error)
	GetWithdrawPermitTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error)
	GetBorrowPermitTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error)
	GetNonces(ctx context.Context, opts *bind.CallOptions, req *KeyedNonceRequest) (*big.Int, error)
}

// TakerPositionManagerReader reads an Aave V4 TakerPositionManager over a Client.
type TakerPositionManagerReader struct {
	c rpc.Client
}

func NewTakerPositionManagerReader(c rpc.Client) *TakerPositionManagerReader {
	return &TakerPositionManagerReader{
		c: c,
	}
}

// IsSpokeRegistered reports whether req.Contract accepts actions on req.Spoke.
func (r *TakerPositionManagerReader) IsSpokeRegistered(ctx context.Context, opts *bind.CallOptions, req *IsSpokeRegisteredRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("aavev4: isSpokeRegistered: %w", err)
	}

	calldata, err := EncodeIsSpokeRegistered(req.Spoke)
	if err != nil {
		return false, fmt.Errorf("aavev4: isSpokeRegistered: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("aavev4: isSpokeRegistered: %w", MapRevertError(err))
	}

	out, err := DecodeIsSpokeRegistered(data)
	if err != nil {
		return false, fmt.Errorf("aavev4: isSpokeRegistered: %w", err)
	}

	return out, nil
}

// GetRescueGuardian returns the account allowed to rescue tokens stuck in req.Contract.
func (r *TakerPositionManagerReader) GetRescueGuardian(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: rescueGuardian: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRescueGuardian())
	if err != nil {
		return nil, fmt.Errorf("aavev4: rescueGuardian: %w", MapRevertError(err))
	}

	out, err := DecodeRescueGuardian(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: rescueGuardian: %w", err)
	}

	return out, nil
}

// GetWithdrawAllowance returns how much req.Spender may still withdraw from req.Owner's position on req.Spoke through req.Contract.
func (r *TakerPositionManagerReader) GetWithdrawAllowance(ctx context.Context, opts *bind.CallOptions, req *TakerAllowanceRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: withdrawAllowance: %w", err)
	}

	calldata, err := EncodeWithdrawAllowance(req.Spoke, req.ReserveID, req.Owner, req.Spender)
	if err != nil {
		return nil, fmt.Errorf("aavev4: withdrawAllowance: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: withdrawAllowance: %w", MapRevertError(err))
	}

	out, err := DecodeWithdrawAllowance(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: withdrawAllowance: %w", err)
	}

	return out, nil
}

// GetBorrowAllowance returns how much req.Spender may still borrow from req.Owner's position on req.Spoke through req.Contract.
func (r *TakerPositionManagerReader) GetBorrowAllowance(ctx context.Context, opts *bind.CallOptions, req *TakerAllowanceRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: borrowAllowance: %w", err)
	}

	calldata, err := EncodeBorrowAllowance(req.Spoke, req.ReserveID, req.Owner, req.Spender)
	if err != nil {
		return nil, fmt.Errorf("aavev4: borrowAllowance: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: borrowAllowance: %w", MapRevertError(err))
	}

	out, err := DecodeBorrowAllowance(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: borrowAllowance: %w", err)
	}

	return out, nil
}

// CallWithdrawOnBehalfOf simulates withdrawOnBehalfOf on req.Contract from opts.From, which is required, returning the shares and amount it would withdraw.
func (r *TakerPositionManagerReader) CallWithdrawOnBehalfOf(ctx context.Context, opts *bind.CallOptions, req *WithdrawOnBehalfOfRequest) (*ActionResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callWithdrawOnBehalfOf: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev4: callWithdrawOnBehalfOf: %w: opts.From is unset, and the position manager would act for the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callWithdrawOnBehalfOf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeWithdrawOnBehalfOf(req.Spoke, req.ReserveID, req.Amount, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callWithdrawOnBehalfOf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callWithdrawOnBehalfOf: %w", MapRevertError(err))
	}

	out, err := DecodeWithdrawOnBehalfOf(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callWithdrawOnBehalfOf: %w", err)
	}

	return out, nil
}

// CallBorrowOnBehalfOf simulates borrowOnBehalfOf on req.Contract from opts.From, which is required, returning the shares and amount it would borrow.
func (r *TakerPositionManagerReader) CallBorrowOnBehalfOf(ctx context.Context, opts *bind.CallOptions, req *BorrowOnBehalfOfRequest) (*ActionResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callBorrowOnBehalfOf: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev4: callBorrowOnBehalfOf: %w: opts.From is unset, and the position manager would act for the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callBorrowOnBehalfOf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBorrowOnBehalfOf(req.Spoke, req.ReserveID, req.Amount, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callBorrowOnBehalfOf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callBorrowOnBehalfOf: %w", MapRevertError(err))
	}

	out, err := DecodeBorrowOnBehalfOf(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callBorrowOnBehalfOf: %w", err)
	}

	return out, nil
}

// GetDomainSeparator returns the EIP-712 domain separator req.Contract hashes signed intents under.
func (r *TakerPositionManagerReader) GetDomainSeparator(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: domainSeparator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeDomainSeparator())
	if err != nil {
		return nil, fmt.Errorf("aavev4: domainSeparator: %w", MapRevertError(err))
	}

	out, err := DecodeDomainSeparator(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: domainSeparator: %w", err)
	}

	return out, nil
}

// GetNonces returns req.Owner's next key-prefixed nonce under req.Key, the value to sign as an intent's Nonce.
func (r *TakerPositionManagerReader) GetNonces(ctx context.Context, opts *bind.CallOptions, req *KeyedNonceRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: nonces: %w", err)
	}

	calldata, err := EncodeNonces(req.Owner, req.Key)
	if err != nil {
		return nil, fmt.Errorf("aavev4: nonces: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: nonces: %w", MapRevertError(err))
	}

	out, err := DecodeNonces(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: nonces: %w", err)
	}

	return out, nil
}

// GetWithdrawPermitTypehash returns WITHDRAW_PERMIT_TYPEHASH, the typehash req.Contract checks the signed struct against.
func (r *TakerPositionManagerReader) GetWithdrawPermitTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: withdrawPermitTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWithdrawPermitTypehash())
	if err != nil {
		return nil, fmt.Errorf("aavev4: withdrawPermitTypehash: %w", MapRevertError(err))
	}

	out, err := DecodeTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: withdrawPermitTypehash: %w", err)
	}

	return out, nil
}

// GetBorrowPermitTypehash returns BORROW_PERMIT_TYPEHASH, the typehash req.Contract checks the signed struct against.
func (r *TakerPositionManagerReader) GetBorrowPermitTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: borrowPermitTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeBorrowPermitTypehash())
	if err != nil {
		return nil, fmt.Errorf("aavev4: borrowPermitTypehash: %w", MapRevertError(err))
	}

	out, err := DecodeTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: borrowPermitTypehash: %w", err)
	}

	return out, nil
}
