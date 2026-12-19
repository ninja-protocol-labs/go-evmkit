// Package v3 is a client for Aave V3's Pool, PoolAddressesProvider, AaveProtocolDataProvider, AaveOracle, aTokens, variable debt tokens and WrappedTokenGatewayV3, built against aave-v3-origin V3.8 and decoding v3.6 errors too.
package v3

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// IPool mirrors IPool's lending and position surface.
type IPool interface {
	Supply(ctx context.Context, opts *bind.TransactOptions, req *SupplyRequest) (core.Transaction, error)
	Withdraw(ctx context.Context, opts *bind.TransactOptions, req *WithdrawRequest) (core.Transaction, error)
	CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *WithdrawRequest) (*big.Int, error)
	Borrow(ctx context.Context, opts *bind.TransactOptions, req *BorrowRequest) (core.Transaction, error)
	Repay(ctx context.Context, opts *bind.TransactOptions, req *RepayRequest) (core.Transaction, error)
	CallRepay(ctx context.Context, opts *bind.CallOptions, req *RepayRequest) (*big.Int, error)
	SupplyWithPermit(ctx context.Context, opts *bind.TransactOptions, req *SupplyWithPermitRequest) (core.Transaction, error)
	RepayWithPermit(ctx context.Context, opts *bind.TransactOptions, req *RepayWithPermitRequest) (core.Transaction, error)
	CallRepayWithPermit(ctx context.Context, opts *bind.CallOptions, req *RepayWithPermitRequest) (*big.Int, error)
	RepayWithATokens(ctx context.Context, opts *bind.TransactOptions, req *RepayWithATokensRequest) (core.Transaction, error)
	CallRepayWithATokens(ctx context.Context, opts *bind.CallOptions, req *RepayWithATokensRequest) (*big.Int, error)
	SetUserUseReserveAsCollateral(ctx context.Context, opts *bind.TransactOptions, req *SetUserUseReserveAsCollateralRequest) (core.Transaction, error)
	GetUserAccountData(ctx context.Context, opts *bind.CallOptions, req *GetUserAccountDataRequest) (*UserAccountData, error)
	GetReserveData(ctx context.Context, opts *bind.CallOptions, req *GetReserveDataRequest) (*ReserveDataLegacy, error)
	GetReservesList(ctx context.Context, opts *bind.CallOptions, req *GetReservesListRequest) ([]*types.Address, error)
	GetReserveAddressByID(ctx context.Context, opts *bind.CallOptions, req *GetReserveAddressByIDRequest) (*types.Address, error)
	GetAddressesProvider(ctx context.Context, opts *bind.CallOptions, req *GetAddressesProviderRequest) (*types.Address, error)
	GetConfiguration(ctx context.Context, opts *bind.CallOptions, req *GetConfigurationRequest) (*ReserveConfiguration, error)
	GetUserConfiguration(ctx context.Context, opts *bind.CallOptions, req *GetUserConfigurationRequest) (*UserConfiguration, error)
	GetUserEMode(ctx context.Context, opts *bind.CallOptions, req *GetUserEModeRequest) (*big.Int, error)
	GetReserveNormalizedIncome(ctx context.Context, opts *bind.CallOptions, req *GetReserveNormalizedIncomeRequest) (*big.Int, error)
	GetReserveNormalizedVariableDebt(ctx context.Context, opts *bind.CallOptions, req *GetReserveNormalizedVariableDebtRequest) (*big.Int, error)
	GetRevision(ctx context.Context, opts *bind.CallOptions, req *GetRevisionRequest) (uint64, error)
	GetEModeCategoryData(ctx context.Context, opts *bind.CallOptions, req *GetEModeCategoryRequest) (*EModeCategoryLegacy, error)
	GetEModeCategoryCollateralConfig(ctx context.Context, opts *bind.CallOptions, req *GetEModeCategoryRequest) (*CollateralConfig, error)
	GetEModeCategoryLabel(ctx context.Context, opts *bind.CallOptions, req *GetEModeCategoryRequest) (string, error)
	GetEModeCategoryCollateralBitmap(ctx context.Context, opts *bind.CallOptions, req *GetEModeCategoryRequest) (*EModeBitmap, error)
	GetEModeCategoryBorrowableBitmap(ctx context.Context, opts *bind.CallOptions, req *GetEModeCategoryRequest) (*EModeBitmap, error)
	GetEModeCategoryLtvzeroBitmap(ctx context.Context, opts *bind.CallOptions, req *GetEModeCategoryRequest) (*EModeBitmap, error)
	GetIsEModeCategoryIsolated(ctx context.Context, opts *bind.CallOptions, req *GetEModeCategoryRequest) (bool, error)
	SetUserEMode(ctx context.Context, opts *bind.TransactOptions, req *SetUserEModeRequest) (core.Transaction, error)
	SetUserEModeOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *SetUserEModeOnBehalfOfRequest) (core.Transaction, error)
	SetUserUseReserveAsCollateralOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *SetUserUseReserveAsCollateralOnBehalfOfRequest) (core.Transaction, error)
	ApprovePositionManager(ctx context.Context, opts *bind.TransactOptions, req *ApprovePositionManagerRequest) (core.Transaction, error)
	RenouncePositionManagerRole(ctx context.Context, opts *bind.TransactOptions, req *RenouncePositionManagerRoleRequest) (core.Transaction, error)
	IsApprovedPositionManager(ctx context.Context, opts *bind.CallOptions, req *IsApprovedPositionManagerRequest) (bool, error)
}

var _ IPool = (*Pool)(nil)

// Pool calls any Aave V3 Pool proxy over a Client.
type Pool struct {
	c rpc.Client
}

// NewPool returns a Pool calling contracts via cli.
func NewPool(cli rpc.Client) *Pool {
	return &Pool{c: cli}
}

// Supply sends supply on req.Contract, pulling req.Amount of req.Asset from opts.Signer, which must have approved the Pool.
func (p *Pool) Supply(ctx context.Context, opts *bind.TransactOptions, req *SupplyRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: supply: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: supply: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSupply(req.Asset, req.Amount, req.OnBehalfOf, req.ReferralCode)
	if err != nil {
		return nil, fmt.Errorf("aavev3: supply: %w", err)
	}

	signed, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: supply: %w", MapRevertError(err))
	}

	return signed, nil
}

// Withdraw sends withdraw on req.Contract, burning opts.Signer's aTokens and paying req.To.
func (p *Pool) Withdraw(ctx context.Context, opts *bind.TransactOptions, req *WithdrawRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: withdraw: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: withdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeWithdraw(req.Asset, req.Amount, req.To)
	if err != nil {
		return nil, fmt.Errorf("aavev3: withdraw: %w", err)
	}

	signed, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: withdraw: %w", MapRevertError(err))
	}

	return signed, nil
}

// CallWithdraw simulates withdraw on req.Contract from opts.From, which is required, returning the amount it would pay out.
func (p *Pool) CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *WithdrawRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: callWithdraw: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev3: callWithdraw: %w: opts.From is unset, and the Pool would simulate for the zero address", bind.ErrInvalidRequest)
	}

	if opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: callWithdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeWithdraw(req.Asset, req.Amount, req.To)
	if err != nil {
		return nil, fmt.Errorf("aavev3: callWithdraw: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: callWithdraw: %w", MapRevertError(err))
	}

	out, err := DecodeWithdraw(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: callWithdraw: %w", err)
	}

	return out, nil
}

// Borrow sends borrow on req.Contract, charging the debt to req.OnBehalfOf and paying opts.Signer.
func (p *Pool) Borrow(ctx context.Context, opts *bind.TransactOptions, req *BorrowRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: borrow: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: borrow: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBorrow(req.Asset, req.Amount, req.InterestRateMode, req.ReferralCode, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev3: borrow: %w", err)
	}

	signed, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: borrow: %w", MapRevertError(err))
	}

	return signed, nil
}

// Repay sends repay on req.Contract, pulling req.Asset from opts.Signer, which must have approved the Pool; MaxAmount must repay the signer's own debt.
func (p *Pool) Repay(ctx context.Context, opts *bind.TransactOptions, req *RepayRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: repay: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: repay: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	if req.Amount.Cmp(MaxAmount()) == 0 {
		from, err := opts.From()
		if err != nil {
			return nil, fmt.Errorf("aavev3: repay: %w", err)
		}
		if !from.Equal(req.OnBehalfOf) {
			return nil, fmt.Errorf("aavev3: repay: %w: signer %s repays %s", ErrNoExplicitAmountToRepayOnBehalf, from, req.OnBehalfOf)
		}
	}

	calldata, err := EncodeRepay(req.Asset, req.Amount, req.InterestRateMode, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev3: repay: %w", err)
	}

	signed, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: repay: %w", MapRevertError(err))
	}

	return signed, nil
}

// CallRepay simulates repay on req.Contract from opts.From, which is required; MaxAmount must repay that caller's own debt.
func (p *Pool) CallRepay(ctx context.Context, opts *bind.CallOptions, req *RepayRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: callRepay: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev3: callRepay: %w: opts.From is unset, and the Pool would simulate for the zero address", bind.ErrInvalidRequest)
	}

	if opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: callRepay: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	if req.Amount.Cmp(MaxAmount()) == 0 && !opts.From.Equal(req.OnBehalfOf) {
		return nil, fmt.Errorf("aavev3: callRepay: %w: caller %s repays %s", ErrNoExplicitAmountToRepayOnBehalf, opts.From, req.OnBehalfOf)
	}

	calldata, err := EncodeRepay(req.Asset, req.Amount, req.InterestRateMode, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev3: callRepay: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: callRepay: %w", MapRevertError(err))
	}

	out, err := DecodeRepay(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: callRepay: %w", err)
	}

	return out, nil
}

// SupplyWithPermit sends supplyWithPermit on req.Contract; from Pool revision 4 (v3.1) a failing permit is ignored and the supply needs an existing allowance, before it the whole call reverts.
func (p *Pool) SupplyWithPermit(ctx context.Context, opts *bind.TransactOptions, req *SupplyWithPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: supplyWithPermit: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: supplyWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSupplyWithPermit(req.Asset, req.Amount, req.OnBehalfOf, req.ReferralCode, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev3: supplyWithPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: supplyWithPermit: %w", MapRevertError(err))
	}

	return signed, nil
}

// RepayWithPermit sends repayWithPermit on req.Contract; from Pool revision 4 (v3.1) a failing permit is ignored and the repay needs an existing allowance, before it the whole call reverts; a MaxAmount permit leaves the Pool an unlimited allowance.
func (p *Pool) RepayWithPermit(ctx context.Context, opts *bind.TransactOptions, req *RepayWithPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: repayWithPermit: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: repayWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	if req.Amount.Cmp(MaxAmount()) == 0 {
		from, err := opts.From()
		if err != nil {
			return nil, fmt.Errorf("aavev3: repayWithPermit: %w", err)
		}
		if !from.Equal(req.OnBehalfOf) {
			return nil, fmt.Errorf("aavev3: repayWithPermit: %w: signer %s repays %s", ErrNoExplicitAmountToRepayOnBehalf, from, req.OnBehalfOf)
		}
	}

	calldata, err := EncodeRepayWithPermit(req.Asset, req.Amount, req.InterestRateMode, req.OnBehalfOf, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev3: repayWithPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: repayWithPermit: %w", MapRevertError(err))
	}

	return signed, nil
}

// CallRepayWithPermit simulates repayWithPermit on req.Contract from opts.From, which is required; MaxAmount must repay that caller's own debt.
func (p *Pool) CallRepayWithPermit(ctx context.Context, opts *bind.CallOptions, req *RepayWithPermitRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: callRepayWithPermit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev3: callRepayWithPermit: %w: opts.From is unset, and the Pool would simulate for the zero address", bind.ErrInvalidRequest)
	}

	if opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: callRepayWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	if req.Amount.Cmp(MaxAmount()) == 0 && !opts.From.Equal(req.OnBehalfOf) {
		return nil, fmt.Errorf("aavev3: callRepayWithPermit: %w: caller %s repays %s", ErrNoExplicitAmountToRepayOnBehalf, opts.From, req.OnBehalfOf)
	}

	calldata, err := EncodeRepayWithPermit(req.Asset, req.Amount, req.InterestRateMode, req.OnBehalfOf, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev3: callRepayWithPermit: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: callRepayWithPermit: %w", MapRevertError(err))
	}

	out, err := DecodeRepayWithPermit(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: callRepayWithPermit: %w", err)
	}

	return out, nil
}

// RepayWithATokens sends repayWithATokens on req.Contract, burning opts.Signer's aTokens against its own debt; MaxAmount spends the whole aToken balance, capped at the debt.
func (p *Pool) RepayWithATokens(ctx context.Context, opts *bind.TransactOptions, req *RepayWithATokensRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: repayWithATokens: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: repayWithATokens: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRepayWithATokens(req.Asset, req.Amount, req.InterestRateMode)
	if err != nil {
		return nil, fmt.Errorf("aavev3: repayWithATokens: %w", err)
	}

	signed, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: repayWithATokens: %w", MapRevertError(err))
	}

	return signed, nil
}

// CallRepayWithATokens simulates repayWithATokens on req.Contract from opts.From, which is required.
func (p *Pool) CallRepayWithATokens(ctx context.Context, opts *bind.CallOptions, req *RepayWithATokensRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: callRepayWithATokens: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev3: callRepayWithATokens: %w: opts.From is unset, and the Pool would simulate for the zero address", bind.ErrInvalidRequest)
	}

	if opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: callRepayWithATokens: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRepayWithATokens(req.Asset, req.Amount, req.InterestRateMode)
	if err != nil {
		return nil, fmt.Errorf("aavev3: callRepayWithATokens: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: callRepayWithATokens: %w", MapRevertError(err))
	}

	out, err := DecodeRepayWithATokens(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: callRepayWithATokens: %w", err)
	}

	return out, nil
}

// SetUserUseReserveAsCollateral sends setUserUseReserveAsCollateral on req.Contract for opts.Signer's supply of req.Asset.
func (p *Pool) SetUserUseReserveAsCollateral(ctx context.Context, opts *bind.TransactOptions, req *SetUserUseReserveAsCollateralRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: setUserUseReserveAsCollateral: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: setUserUseReserveAsCollateral: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetUserUseReserveAsCollateral(req.Asset, req.UseAsCollateral)
	if err != nil {
		return nil, fmt.Errorf("aavev3: setUserUseReserveAsCollateral: %w", err)
	}

	signed, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: setUserUseReserveAsCollateral: %w", MapRevertError(err))
	}

	return signed, nil
}

// GetUserAccountData returns req.User's totals across all reserves of req.Contract.
func (p *Pool) GetUserAccountData(ctx context.Context, opts *bind.CallOptions, req *GetUserAccountDataRequest) (*UserAccountData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getUserAccountData: %w", err)
	}

	calldata, err := EncodeGetUserAccountData(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getUserAccountData: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getUserAccountData: %w", MapRevertError(err))
	}

	out, err := DecodeGetUserAccountData(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getUserAccountData: %w", err)
	}

	return out, nil
}

// GetReserveData returns req.Asset's reserve state on req.Contract.
func (p *Pool) GetReserveData(ctx context.Context, opts *bind.CallOptions, req *GetReserveDataRequest) (*ReserveDataLegacy, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getReserveData: %w", err)
	}

	calldata, err := EncodeGetReserveData(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveData: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveData: %w", MapRevertError(err))
	}

	out, err := DecodeGetReserveData(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveData: %w", err)
	}

	return out, nil
}

// GetReservesList returns req.Contract's listed underlying assets; an index is not a reserve ID.
func (p *Pool) GetReservesList(ctx context.Context, opts *bind.CallOptions, req *GetReservesListRequest) ([]*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getReservesList: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, EncodeGetReservesList())
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReservesList: %w", MapRevertError(err))
	}

	out, err := DecodeGetReservesList(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReservesList: %w", err)
	}

	return out, nil
}

// GetReserveAddressByID returns the underlying asset of reserve req.ID on req.Contract.
func (p *Pool) GetReserveAddressByID(ctx context.Context, opts *bind.CallOptions, req *GetReserveAddressByIDRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getReserveAddressByID: %w", err)
	}

	calldata, err := EncodeGetReserveAddressByID(req.ID)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveAddressByID: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveAddressByID: %w", MapRevertError(err))
	}

	out, err := DecodeGetReserveAddressByID(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveAddressByID: %w", err)
	}

	return out, nil
}

// GetAddressesProvider returns the PoolAddressesProvider req.Contract was deployed for, to check a Pool against its market.
func (p *Pool) GetAddressesProvider(ctx context.Context, opts *bind.CallOptions, req *GetAddressesProviderRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: addressesProvider: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, EncodeAddressesProvider())
	if err != nil {
		return nil, fmt.Errorf("aavev3: addressesProvider: %w", MapRevertError(err))
	}

	out, err := DecodeAddressesProvider(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: addressesProvider: %w", err)
	}

	return out, nil
}

// GetConfiguration returns req.Asset's configuration word on req.Contract; an unlisted asset reads as zero.
func (p *Pool) GetConfiguration(ctx context.Context, opts *bind.CallOptions, req *GetConfigurationRequest) (*ReserveConfiguration, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getConfiguration: %w", err)
	}

	calldata, err := EncodeGetConfiguration(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getConfiguration: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getConfiguration: %w", MapRevertError(err))
	}

	out, err := DecodeGetConfiguration(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getConfiguration: %w", err)
	}

	return out, nil
}

// GetUserConfiguration returns req.User's borrow and collateral bitmap on req.Contract.
func (p *Pool) GetUserConfiguration(ctx context.Context, opts *bind.CallOptions, req *GetUserConfigurationRequest) (*UserConfiguration, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getUserConfiguration: %w", err)
	}

	calldata, err := EncodeGetUserConfiguration(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getUserConfiguration: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getUserConfiguration: %w", MapRevertError(err))
	}

	out, err := DecodeGetUserConfiguration(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getUserConfiguration: %w", err)
	}

	return out, nil
}

// GetUserEMode returns req.User's e-mode category on req.Contract, zero when none.
func (p *Pool) GetUserEMode(ctx context.Context, opts *bind.CallOptions, req *GetUserEModeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getUserEMode: %w", err)
	}

	calldata, err := EncodeGetUserEMode(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getUserEMode: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getUserEMode: %w", MapRevertError(err))
	}

	out, err := DecodeGetUserEMode(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getUserEMode: %w", err)
	}

	return out, nil
}

// GetReserveNormalizedIncome returns the reserve's liquidity index at the call's block in ray.
func (p *Pool) GetReserveNormalizedIncome(ctx context.Context, opts *bind.CallOptions, req *GetReserveNormalizedIncomeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getReserveNormalizedIncome: %w", err)
	}

	calldata, err := EncodeGetReserveNormalizedIncome(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveNormalizedIncome: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveNormalizedIncome: %w", MapRevertError(err))
	}

	out, err := DecodeGetReserveNormalizedIncome(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveNormalizedIncome: %w", err)
	}

	return out, nil
}

// GetReserveNormalizedVariableDebt returns the reserve's variable borrow index at the call's block in ray.
func (p *Pool) GetReserveNormalizedVariableDebt(ctx context.Context, opts *bind.CallOptions, req *GetReserveNormalizedVariableDebtRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getReserveNormalizedVariableDebt: %w", err)
	}

	calldata, err := EncodeGetReserveNormalizedVariableDebt(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveNormalizedVariableDebt: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveNormalizedVariableDebt: %w", MapRevertError(err))
	}

	out, err := DecodeGetReserveNormalizedVariableDebt(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveNormalizedVariableDebt: %w", err)
	}

	return out, nil
}

// GetRevision returns POOL_REVISION, the implementation revision the math helpers take.
func (p *Pool) GetRevision(ctx context.Context, opts *bind.CallOptions, req *GetRevisionRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("aavev3: poolRevision: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, EncodePoolRevision())
	if err != nil {
		return 0, fmt.Errorf("aavev3: poolRevision: %w", MapRevertError(err))
	}

	out, err := DecodePoolRevision(data)
	if err != nil {
		return 0, fmt.Errorf("aavev3: poolRevision: %w", err)
	}

	return out, nil
}

// GetEModeCategoryData returns category req.ID on every revision; unset categories read as zeros and an empty label.
func (p *Pool) GetEModeCategoryData(ctx context.Context, opts *bind.CallOptions, req *GetEModeCategoryRequest) (*EModeCategoryLegacy, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryData: %w", err)
	}

	calldata, err := EncodeGetEModeCategoryData(req.ID)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryData: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryData: %w", MapRevertError(err))
	}

	out, err := DecodeGetEModeCategoryData(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryData: %w", err)
	}

	return out, nil
}

// GetEModeCategoryCollateralConfig returns category req.ID's ltv, threshold and bonus; pools before v3.2 lack it.
func (p *Pool) GetEModeCategoryCollateralConfig(ctx context.Context, opts *bind.CallOptions, req *GetEModeCategoryRequest) (*CollateralConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryCollateralConfig: %w", err)
	}

	calldata, err := EncodeGetEModeCategoryCollateralConfig(req.ID)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryCollateralConfig: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryCollateralConfig: %w", MapRevertError(err))
	}

	out, err := DecodeGetEModeCategoryCollateralConfig(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryCollateralConfig: %w", err)
	}

	return out, nil
}

// GetEModeCategoryLabel returns category req.ID's label; pools before v3.2 lack it.
func (p *Pool) GetEModeCategoryLabel(ctx context.Context, opts *bind.CallOptions, req *GetEModeCategoryRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("aavev3: getEModeCategoryLabel: %w", err)
	}

	calldata, err := EncodeGetEModeCategoryLabel(req.ID)
	if err != nil {
		return "", fmt.Errorf("aavev3: getEModeCategoryLabel: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return "", fmt.Errorf("aavev3: getEModeCategoryLabel: %w", MapRevertError(err))
	}

	out, err := DecodeGetEModeCategoryLabel(data)
	if err != nil {
		return "", fmt.Errorf("aavev3: getEModeCategoryLabel: %w", err)
	}

	return out, nil
}

// GetEModeCategoryCollateralBitmap returns the reserves category req.ID boosts as collateral; pools before v3.2 lack it.
func (p *Pool) GetEModeCategoryCollateralBitmap(ctx context.Context, opts *bind.CallOptions, req *GetEModeCategoryRequest) (*EModeBitmap, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryCollateralBitmap: %w", err)
	}

	calldata, err := EncodeGetEModeCategoryCollateralBitmap(req.ID)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryCollateralBitmap: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryCollateralBitmap: %w", MapRevertError(err))
	}

	out, err := DecodeGetEModeCategoryCollateralBitmap(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryCollateralBitmap: %w", err)
	}

	return out, nil
}

// GetEModeCategoryBorrowableBitmap returns the reserves borrowable in category req.ID; pools before v3.2 lack it.
func (p *Pool) GetEModeCategoryBorrowableBitmap(ctx context.Context, opts *bind.CallOptions, req *GetEModeCategoryRequest) (*EModeBitmap, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryBorrowableBitmap: %w", err)
	}

	calldata, err := EncodeGetEModeCategoryBorrowableBitmap(req.ID)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryBorrowableBitmap: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryBorrowableBitmap: %w", MapRevertError(err))
	}

	out, err := DecodeGetEModeCategoryBorrowableBitmap(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryBorrowableBitmap: %w", err)
	}

	return out, nil
}

// GetEModeCategoryLtvzeroBitmap returns the collateral reserves category req.ID gives zero LTV; pools before v3.6 lack it.
func (p *Pool) GetEModeCategoryLtvzeroBitmap(ctx context.Context, opts *bind.CallOptions, req *GetEModeCategoryRequest) (*EModeBitmap, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryLtvzeroBitmap: %w", err)
	}

	calldata, err := EncodeGetEModeCategoryLtvzeroBitmap(req.ID)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryLtvzeroBitmap: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryLtvzeroBitmap: %w", MapRevertError(err))
	}

	out, err := DecodeGetEModeCategoryLtvzeroBitmap(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryLtvzeroBitmap: %w", err)
	}

	return out, nil
}

// GetIsEModeCategoryIsolated reports whether category req.ID is isolated; pools before v3.7 lack it.
func (p *Pool) GetIsEModeCategoryIsolated(ctx context.Context, opts *bind.CallOptions, req *GetEModeCategoryRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("aavev3: getIsEModeCategoryIsolated: %w", err)
	}

	calldata, err := EncodeGetIsEModeCategoryIsolated(req.ID)
	if err != nil {
		return false, fmt.Errorf("aavev3: getIsEModeCategoryIsolated: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("aavev3: getIsEModeCategoryIsolated: %w", MapRevertError(err))
	}

	out, err := DecodeGetIsEModeCategoryIsolated(data)
	if err != nil {
		return false, fmt.Errorf("aavev3: getIsEModeCategoryIsolated: %w", err)
	}

	return out, nil
}

// SetUserEMode moves opts.Signer into category req.CategoryID, or out of eMode with 0.
func (p *Pool) SetUserEMode(ctx context.Context, opts *bind.TransactOptions, req *SetUserEModeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: setUserEMode: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: setUserEMode: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetUserEMode(req.CategoryID)
	if err != nil {
		return nil, fmt.Errorf("aavev3: setUserEMode: %w", err)
	}

	signed, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: setUserEMode: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetUserEModeOnBehalfOf sets req.OnBehalfOf's category as its approved position manager; pools before v3.6 lack it.
func (p *Pool) SetUserEModeOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *SetUserEModeOnBehalfOfRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: setUserEModeOnBehalfOf: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: setUserEModeOnBehalfOf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetUserEModeOnBehalfOf(req.CategoryID, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev3: setUserEModeOnBehalfOf: %w", err)
	}

	signed, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: setUserEModeOnBehalfOf: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetUserUseReserveAsCollateralOnBehalfOf toggles req.Asset as req.OnBehalfOf's collateral as its approved position manager; pools before v3.6 lack it.
func (p *Pool) SetUserUseReserveAsCollateralOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *SetUserUseReserveAsCollateralOnBehalfOfRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: setUserUseReserveAsCollateralOnBehalfOf: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: setUserUseReserveAsCollateralOnBehalfOf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetUserUseReserveAsCollateralOnBehalfOf(req.Asset, req.UseAsCollateral, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev3: setUserUseReserveAsCollateralOnBehalfOf: %w", err)
	}

	signed, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: setUserUseReserveAsCollateralOnBehalfOf: %w", MapRevertError(err))
	}

	return signed, nil
}

// ApprovePositionManager lets req.PositionManager act for opts.Signer, or revokes it; pools before v3.6 lack it.
func (p *Pool) ApprovePositionManager(ctx context.Context, opts *bind.TransactOptions, req *ApprovePositionManagerRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: approvePositionManager: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: approvePositionManager: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeApprovePositionManager(req.PositionManager, req.Approve)
	if err != nil {
		return nil, fmt.Errorf("aavev3: approvePositionManager: %w", err)
	}

	signed, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: approvePositionManager: %w", MapRevertError(err))
	}

	return signed, nil
}

// RenouncePositionManagerRole drops opts.Signer's position manager role over req.User; pools before v3.6 lack it.
func (p *Pool) RenouncePositionManagerRole(ctx context.Context, opts *bind.TransactOptions, req *RenouncePositionManagerRoleRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: renouncePositionManagerRole: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: renouncePositionManagerRole: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRenouncePositionManagerRole(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: renouncePositionManagerRole: %w", err)
	}

	signed, err := bind.Transact(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: renouncePositionManagerRole: %w", MapRevertError(err))
	}

	return signed, nil
}

// IsApprovedPositionManager reports whether req.PositionManager may act for req.User; pools before v3.6 lack it.
func (p *Pool) IsApprovedPositionManager(ctx context.Context, opts *bind.CallOptions, req *IsApprovedPositionManagerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("aavev3: isApprovedPositionManager: %w", err)
	}

	calldata, err := EncodeIsApprovedPositionManager(req.User, req.PositionManager)
	if err != nil {
		return false, fmt.Errorf("aavev3: isApprovedPositionManager: %w", err)
	}

	data, err := bind.Call(ctx, p.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("aavev3: isApprovedPositionManager: %w", MapRevertError(err))
	}

	out, err := DecodeIsApprovedPositionManager(data)
	if err != nil {
		return false, fmt.Errorf("aavev3: isApprovedPositionManager: %w", err)
	}

	return out, nil
}
