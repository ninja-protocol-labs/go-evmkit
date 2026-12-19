package v3

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
)

var _ IVariableDebtTokenReader = (*VariableDebtTokenReader)(nil)

// IVariableDebtTokenReader is the read surface of IVariableDebtToken.
type IVariableDebtTokenReader interface {
	UnderlyingAssetAddress(ctx context.Context, opts *bind.CallOptions, req *DebtTokenRequest) (*types.Address, error)
	Pool(ctx context.Context, opts *bind.CallOptions, req *DebtTokenRequest) (*types.Address, error)
	GetIncentivesController(ctx context.Context, opts *bind.CallOptions, req *DebtTokenRequest) (*types.Address, error)
	ScaledBalanceOf(ctx context.Context, opts *bind.CallOptions, req *DebtTokenUserRequest) (*big.Int, error)
	GetScaledUserBalanceAndSupply(ctx context.Context, opts *bind.CallOptions, req *DebtTokenUserRequest) (*ScaledUserBalanceAndSupply, error)
	ScaledTotalSupply(ctx context.Context, opts *bind.CallOptions, req *DebtTokenRequest) (*big.Int, error)
	GetPreviousIndex(ctx context.Context, opts *bind.CallOptions, req *DebtTokenUserRequest) (*big.Int, error)
	BorrowAllowance(ctx context.Context, opts *bind.CallOptions, req *BorrowAllowanceRequest) (*big.Int, error)
	Nonces(ctx context.Context, opts *bind.CallOptions, req *DebtTokenUserRequest) (*big.Int, error)
	DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *DebtTokenRequest) (*types.Hash, error)
}

// VariableDebtTokenReader implements IVariableDebtTokenReader over a Client.
type VariableDebtTokenReader struct {
	c rpc.Client
}

// NewVariableDebtTokenReader returns a VariableDebtTokenReader calling contracts via c.
func NewVariableDebtTokenReader(c rpc.Client) *VariableDebtTokenReader {
	return &VariableDebtTokenReader{
		c: c,
	}
}

// UnderlyingAssetAddress returns the underlying asset of the debt token at req.Contract.
func (r *VariableDebtTokenReader) UnderlyingAssetAddress(ctx context.Context, opts *bind.CallOptions, req *DebtTokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: underlyingAssetAddress: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeUnderlyingAssetAddress())
	if err != nil {
		return nil, fmt.Errorf("aavev3: underlyingAssetAddress: %w", MapRevertError(err))
	}

	out, err := DecodeUnderlyingAssetAddress(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: underlyingAssetAddress: %w", err)
	}

	return out, nil
}

// Pool returns the Pool the debt token at req.Contract belongs to.
func (r *VariableDebtTokenReader) Pool(ctx context.Context, opts *bind.CallOptions, req *DebtTokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: pool: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeProtocolPool())
	if err != nil {
		return nil, fmt.Errorf("aavev3: pool: %w", MapRevertError(err))
	}

	out, err := DecodeProtocolPool(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: pool: %w", err)
	}

	return out, nil
}

// GetIncentivesController returns the incentives controller of req.Contract, the zero address when none is set.
func (r *VariableDebtTokenReader) GetIncentivesController(ctx context.Context, opts *bind.CallOptions, req *DebtTokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getIncentivesController: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetIncentivesController())
	if err != nil {
		return nil, fmt.Errorf("aavev3: getIncentivesController: %w", MapRevertError(err))
	}

	out, err := DecodeGetIncentivesController(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getIncentivesController: %w", err)
	}

	return out, nil
}

// ScaledBalanceOf returns req.User's debt divided by the borrow index at the last update.
func (r *VariableDebtTokenReader) ScaledBalanceOf(ctx context.Context, opts *bind.CallOptions, req *DebtTokenUserRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: scaledBalanceOf: %w", err)
	}

	calldata, err := EncodeScaledBalanceOf(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: scaledBalanceOf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: scaledBalanceOf: %w", MapRevertError(err))
	}

	out, err := DecodeScaledBalanceOf(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: scaledBalanceOf: %w", err)
	}

	return out, nil
}

// GetScaledUserBalanceAndSupply returns req.User's scaled debt and the scaled total supply in one call.
func (r *VariableDebtTokenReader) GetScaledUserBalanceAndSupply(ctx context.Context, opts *bind.CallOptions, req *DebtTokenUserRequest) (*ScaledUserBalanceAndSupply, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getScaledUserBalanceAndSupply: %w", err)
	}

	calldata, err := EncodeGetScaledUserBalanceAndSupply(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getScaledUserBalanceAndSupply: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getScaledUserBalanceAndSupply: %w", MapRevertError(err))
	}

	out, err := DecodeGetScaledUserBalanceAndSupply(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getScaledUserBalanceAndSupply: %w", err)
	}

	return out, nil
}

// ScaledTotalSupply returns the total debt divided by the borrow index.
func (r *VariableDebtTokenReader) ScaledTotalSupply(ctx context.Context, opts *bind.CallOptions, req *DebtTokenRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: scaledTotalSupply: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeScaledTotalSupply())
	if err != nil {
		return nil, fmt.Errorf("aavev3: scaledTotalSupply: %w", MapRevertError(err))
	}

	out, err := DecodeScaledTotalSupply(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: scaledTotalSupply: %w", err)
	}

	return out, nil
}

// GetPreviousIndex returns the borrow index at req.User's last debt update, in RAY.
func (r *VariableDebtTokenReader) GetPreviousIndex(ctx context.Context, opts *bind.CallOptions, req *DebtTokenUserRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getPreviousIndex: %w", err)
	}

	calldata, err := EncodeGetPreviousIndex(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPreviousIndex: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPreviousIndex: %w", MapRevertError(err))
	}

	out, err := DecodeGetPreviousIndex(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPreviousIndex: %w", err)
	}

	return out, nil
}

// BorrowAllowance returns how much req.ToUser may still borrow on req.FromUser's credit.
func (r *VariableDebtTokenReader) BorrowAllowance(ctx context.Context, opts *bind.CallOptions, req *BorrowAllowanceRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: borrowAllowance: %w", err)
	}

	calldata, err := EncodeBorrowAllowance(req.FromUser, req.ToUser)
	if err != nil {
		return nil, fmt.Errorf("aavev3: borrowAllowance: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: borrowAllowance: %w", MapRevertError(err))
	}

	out, err := DecodeBorrowAllowance(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: borrowAllowance: %w", err)
	}

	return out, nil
}

// Nonces returns req.User's next delegationWithSig nonce.
func (r *VariableDebtTokenReader) Nonces(ctx context.Context, opts *bind.CallOptions, req *DebtTokenUserRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: nonces: %w", err)
	}

	calldata, err := erc2612.EncodeNonces(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: nonces: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: nonces: %w", MapRevertError(err))
	}

	out, err := erc2612.DecodeNonces(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: nonces: %w", err)
	}

	return out, nil
}

// DomainSeparator returns the EIP-712 domain separator delegationWithSig signatures are checked against.
func (r *VariableDebtTokenReader) DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *DebtTokenRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: domainSeparator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, erc2612.EncodeDomainSeparator())
	if err != nil {
		return nil, fmt.Errorf("aavev3: domainSeparator: %w", MapRevertError(err))
	}

	out, err := erc2612.DecodeDomainSeparator(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: domainSeparator: %w", err)
	}

	return types.NewHashFromBytes(out), nil
}
