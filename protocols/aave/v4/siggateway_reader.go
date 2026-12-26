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

var _ ISignatureGatewayReader = (*SignatureGatewayReader)(nil)

// ISignatureGatewayReader is the read surface of ISignatureGateway plus eth_call simulations of its amount actions.
type ISignatureGatewayReader interface {
	IsSpokeRegistered(ctx context.Context, opts *bind.CallOptions, req *IsSpokeRegisteredRequest) (bool, error)
	GetRescueGuardian(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Address, error)
	GetDomainSeparator(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error)
	GetSupplyTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error)
	GetWithdrawTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error)
	GetBorrowTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error)
	GetRepayTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error)
	GetSetUsingAsCollateralTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error)
	GetUpdateUserRiskPremiumTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error)
	GetUpdateUserDynamicConfigTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error)
	GetNonces(ctx context.Context, opts *bind.CallOptions, req *KeyedNonceRequest) (*big.Int, error)
	CallSupplyWithSig(ctx context.Context, opts *bind.CallOptions, req *SupplyWithSigRequest) (*ActionResult, error)
	CallWithdrawWithSig(ctx context.Context, opts *bind.CallOptions, req *WithdrawWithSigRequest) (*ActionResult, error)
	CallBorrowWithSig(ctx context.Context, opts *bind.CallOptions, req *BorrowWithSigRequest) (*ActionResult, error)
	CallRepayWithSig(ctx context.Context, opts *bind.CallOptions, req *RepayWithSigRequest) (*ActionResult, error)
}

// SignatureGatewayReader reads an Aave V4 SignatureGateway over a Client.
type SignatureGatewayReader struct {
	c rpc.Client
}

func NewSignatureGatewayReader(c rpc.Client) *SignatureGatewayReader {
	return &SignatureGatewayReader{
		c: c,
	}
}

// IsSpokeRegistered reports whether req.Contract accepts actions on req.Spoke.
func (r *SignatureGatewayReader) IsSpokeRegistered(ctx context.Context, opts *bind.CallOptions, req *IsSpokeRegisteredRequest) (bool, error) {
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
func (r *SignatureGatewayReader) GetRescueGuardian(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Address, error) {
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

// GetDomainSeparator returns the EIP-712 domain separator req.Contract hashes signed intents under.
func (r *SignatureGatewayReader) GetDomainSeparator(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error) {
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
func (r *SignatureGatewayReader) GetNonces(ctx context.Context, opts *bind.CallOptions, req *KeyedNonceRequest) (*big.Int, error) {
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

// GetSupplyTypehash returns SUPPLY_TYPEHASH, the typehash req.Contract checks the signed struct against.
func (r *SignatureGatewayReader) GetSupplyTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: supplyTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeSupplyTypehash())
	if err != nil {
		return nil, fmt.Errorf("aavev4: supplyTypehash: %w", MapRevertError(err))
	}

	out, err := DecodeTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: supplyTypehash: %w", err)
	}

	return out, nil
}

// GetWithdrawTypehash returns WITHDRAW_TYPEHASH, the typehash req.Contract checks the signed struct against.
func (r *SignatureGatewayReader) GetWithdrawTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: withdrawTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWithdrawTypehash())
	if err != nil {
		return nil, fmt.Errorf("aavev4: withdrawTypehash: %w", MapRevertError(err))
	}

	out, err := DecodeTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: withdrawTypehash: %w", err)
	}

	return out, nil
}

// GetBorrowTypehash returns BORROW_TYPEHASH, the typehash req.Contract checks the signed struct against.
func (r *SignatureGatewayReader) GetBorrowTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: borrowTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeBorrowTypehash())
	if err != nil {
		return nil, fmt.Errorf("aavev4: borrowTypehash: %w", MapRevertError(err))
	}

	out, err := DecodeTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: borrowTypehash: %w", err)
	}

	return out, nil
}

// GetRepayTypehash returns REPAY_TYPEHASH, the typehash req.Contract checks the signed struct against.
func (r *SignatureGatewayReader) GetRepayTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: repayTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRepayTypehash())
	if err != nil {
		return nil, fmt.Errorf("aavev4: repayTypehash: %w", MapRevertError(err))
	}

	out, err := DecodeTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: repayTypehash: %w", err)
	}

	return out, nil
}

// GetSetUsingAsCollateralTypehash returns SET_USING_AS_COLLATERAL_TYPEHASH, the typehash req.Contract checks the signed struct against.
func (r *SignatureGatewayReader) GetSetUsingAsCollateralTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setUsingAsCollateralTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeSetUsingAsCollateralTypehash())
	if err != nil {
		return nil, fmt.Errorf("aavev4: setUsingAsCollateralTypehash: %w", MapRevertError(err))
	}

	out, err := DecodeTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setUsingAsCollateralTypehash: %w", err)
	}

	return out, nil
}

// GetUpdateUserRiskPremiumTypehash returns UPDATE_USER_RISK_PREMIUM_TYPEHASH, the typehash req.Contract checks the signed struct against.
func (r *SignatureGatewayReader) GetUpdateUserRiskPremiumTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: updateUserRiskPremiumTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeUpdateUserRiskPremiumTypehash())
	if err != nil {
		return nil, fmt.Errorf("aavev4: updateUserRiskPremiumTypehash: %w", MapRevertError(err))
	}

	out, err := DecodeTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: updateUserRiskPremiumTypehash: %w", err)
	}

	return out, nil
}

// GetUpdateUserDynamicConfigTypehash returns UPDATE_USER_DYNAMIC_CONFIG_TYPEHASH, the typehash req.Contract checks the signed struct against.
func (r *SignatureGatewayReader) GetUpdateUserDynamicConfigTypehash(ctx context.Context, opts *bind.CallOptions, req *PositionManagerRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: updateUserDynamicConfigTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeUpdateUserDynamicConfigTypehash())
	if err != nil {
		return nil, fmt.Errorf("aavev4: updateUserDynamicConfigTypehash: %w", MapRevertError(err))
	}

	out, err := DecodeTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: updateUserDynamicConfigTypehash: %w", err)
	}

	return out, nil
}

// CallSupplyWithSig simulates supplyWithSig on req.Contract from any caller, returning the shares and amount it would move.
func (r *SignatureGatewayReader) CallSupplyWithSig(ctx context.Context, opts *bind.CallOptions, req *SupplyWithSigRequest) (*ActionResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callSupplyWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callSupplyWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSupplyWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callSupplyWithSig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callSupplyWithSig: %w", MapRevertError(err))
	}

	out, err := DecodeSupplyWithSig(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callSupplyWithSig: %w", err)
	}

	return out, nil
}

// CallWithdrawWithSig simulates withdrawWithSig on req.Contract from any caller, returning the shares and amount it would move.
func (r *SignatureGatewayReader) CallWithdrawWithSig(ctx context.Context, opts *bind.CallOptions, req *WithdrawWithSigRequest) (*ActionResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callWithdrawWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callWithdrawWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeWithdrawWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callWithdrawWithSig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callWithdrawWithSig: %w", MapRevertError(err))
	}

	out, err := DecodeWithdrawWithSig(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callWithdrawWithSig: %w", err)
	}

	return out, nil
}

// CallBorrowWithSig simulates borrowWithSig on req.Contract from any caller, returning the shares and amount it would move.
func (r *SignatureGatewayReader) CallBorrowWithSig(ctx context.Context, opts *bind.CallOptions, req *BorrowWithSigRequest) (*ActionResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callBorrowWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callBorrowWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBorrowWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callBorrowWithSig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callBorrowWithSig: %w", MapRevertError(err))
	}

	out, err := DecodeBorrowWithSig(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callBorrowWithSig: %w", err)
	}

	return out, nil
}

// CallRepayWithSig simulates repayWithSig on req.Contract from any caller, returning the shares and amount it would move.
func (r *SignatureGatewayReader) CallRepayWithSig(ctx context.Context, opts *bind.CallOptions, req *RepayWithSigRequest) (*ActionResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callRepayWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callRepayWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRepayWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callRepayWithSig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callRepayWithSig: %w", MapRevertError(err))
	}

	out, err := DecodeRepayWithSig(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callRepayWithSig: %w", err)
	}

	return out, nil
}
