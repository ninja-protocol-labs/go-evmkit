package v3

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
)

// IVariableDebtToken mirrors a variable debt token's credit delegation (ICreditDelegationToken, EIP712Base) and scaled balance getters; balanceOf and the rest of ERC-20 go through erc20.
type IVariableDebtToken interface {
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

	ApproveDelegation(ctx context.Context, opts *bind.TransactOptions, req *ApproveDelegationRequest) (core.Transaction, error)
	RenounceDelegation(ctx context.Context, opts *bind.TransactOptions, req *RenounceDelegationRequest) (core.Transaction, error)
	DelegationWithSig(ctx context.Context, opts *bind.TransactOptions, req *DelegationWithSigRequest) (core.Transaction, error)
}

var _ IVariableDebtToken = (*VariableDebtToken)(nil)

// VariableDebtToken calls any Aave V3 variable debt token over a Client.
type VariableDebtToken struct {
	c rpc.Client
}

// NewVariableDebtToken returns a VariableDebtToken calling contracts via cli.
func NewVariableDebtToken(cli rpc.Client) *VariableDebtToken {
	return &VariableDebtToken{
		c: cli,
	}
}

// UnderlyingAssetAddress returns the underlying asset of the debt token at req.Contract.
func (t *VariableDebtToken) UnderlyingAssetAddress(ctx context.Context, opts *bind.CallOptions, req *DebtTokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: underlyingAssetAddress: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, EncodeUnderlyingAssetAddress())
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
func (t *VariableDebtToken) Pool(ctx context.Context, opts *bind.CallOptions, req *DebtTokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: pool: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, EncodeProtocolPool())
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
func (t *VariableDebtToken) GetIncentivesController(ctx context.Context, opts *bind.CallOptions, req *DebtTokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getIncentivesController: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, EncodeGetIncentivesController())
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
func (t *VariableDebtToken) ScaledBalanceOf(ctx context.Context, opts *bind.CallOptions, req *DebtTokenUserRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: scaledBalanceOf: %w", err)
	}

	calldata, err := EncodeScaledBalanceOf(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: scaledBalanceOf: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, calldata)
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
func (t *VariableDebtToken) GetScaledUserBalanceAndSupply(ctx context.Context, opts *bind.CallOptions, req *DebtTokenUserRequest) (*ScaledUserBalanceAndSupply, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getScaledUserBalanceAndSupply: %w", err)
	}

	calldata, err := EncodeGetScaledUserBalanceAndSupply(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getScaledUserBalanceAndSupply: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, calldata)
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
func (t *VariableDebtToken) ScaledTotalSupply(ctx context.Context, opts *bind.CallOptions, req *DebtTokenRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: scaledTotalSupply: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, EncodeScaledTotalSupply())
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
func (t *VariableDebtToken) GetPreviousIndex(ctx context.Context, opts *bind.CallOptions, req *DebtTokenUserRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getPreviousIndex: %w", err)
	}

	calldata, err := EncodeGetPreviousIndex(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPreviousIndex: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, calldata)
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
func (t *VariableDebtToken) BorrowAllowance(ctx context.Context, opts *bind.CallOptions, req *BorrowAllowanceRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: borrowAllowance: %w", err)
	}

	calldata, err := EncodeBorrowAllowance(req.FromUser, req.ToUser)
	if err != nil {
		return nil, fmt.Errorf("aavev3: borrowAllowance: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, calldata)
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
func (t *VariableDebtToken) Nonces(ctx context.Context, opts *bind.CallOptions, req *DebtTokenUserRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: nonces: %w", err)
	}

	calldata, err := erc2612.EncodeNonces(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: nonces: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, calldata)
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
func (t *VariableDebtToken) DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *DebtTokenRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: domainSeparator: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, erc2612.EncodeDomainSeparator())
	if err != nil {
		return nil, fmt.Errorf("aavev3: domainSeparator: %w", MapRevertError(err))
	}

	out, err := erc2612.DecodeDomainSeparator(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: domainSeparator: %w", err)
	}

	return types.NewHashFromBytes(out), nil
}

// ApproveDelegation sends approveDelegation on req.Contract, setting what req.Delegatee may borrow on opts.Signer's credit.
func (t *VariableDebtToken) ApproveDelegation(ctx context.Context, opts *bind.TransactOptions, req *ApproveDelegationRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: approveDelegation: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: approveDelegation: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeApproveDelegation(req.Delegatee, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev3: approveDelegation: %w", err)
	}

	signed, err := bind.Transact(ctx, t.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: approveDelegation: %w", MapRevertError(err))
	}

	return signed, nil
}

// RenounceDelegation sends renounceDelegation on req.Contract, zeroing what req.Delegator lets opts.Signer borrow; debt tokens before v3.6 lack it.
func (t *VariableDebtToken) RenounceDelegation(ctx context.Context, opts *bind.TransactOptions, req *RenounceDelegationRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: renounceDelegation: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: renounceDelegation: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRenounceDelegation(req.Delegator)
	if err != nil {
		return nil, fmt.Errorf("aavev3: renounceDelegation: %w", err)
	}

	signed, err := bind.Transact(ctx, t.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: renounceDelegation: %w", MapRevertError(err))
	}

	return signed, nil
}

// DelegationWithSig relays delegationWithSig on req.Contract, sent by opts.Signer; req.Signature must come from req.Delegator.
func (t *VariableDebtToken) DelegationWithSig(ctx context.Context, opts *bind.TransactOptions, req *DelegationWithSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: delegationWithSig: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: delegationWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeDelegationWithSig(req.Delegator, req.Delegatee, req.Amount, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev3: delegationWithSig: %w", err)
	}

	signed, err := bind.Transact(ctx, t.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: delegationWithSig: %w", MapRevertError(err))
	}

	return signed, nil
}
