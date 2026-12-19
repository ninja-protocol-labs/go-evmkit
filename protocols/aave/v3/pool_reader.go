package v3

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPoolReader = (*PoolReader)(nil)

// IPoolReader is the read surface of IPool.
type IPoolReader interface {
	CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *WithdrawRequest) (*big.Int, error)
	CallRepay(ctx context.Context, opts *bind.CallOptions, req *RepayRequest) (*big.Int, error)
	CallRepayWithPermit(ctx context.Context, opts *bind.CallOptions, req *RepayWithPermitRequest) (*big.Int, error)
	CallRepayWithATokens(ctx context.Context, opts *bind.CallOptions, req *RepayWithATokensRequest) (*big.Int, error)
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
	IsApprovedPositionManager(ctx context.Context, opts *bind.CallOptions, req *IsApprovedPositionManagerRequest) (bool, error)
}

// PoolReader implements IPoolReader over a Client.
type PoolReader struct {
	c rpc.Client
}

// NewPoolReader returns a PoolReader calling contracts via c.
func NewPoolReader(c rpc.Client) *PoolReader {
	return &PoolReader{
		c: c,
	}
}

// CallWithdraw simulates withdraw on req.Contract from opts.From, which is required, returning the amount it would pay out.
func (r *PoolReader) CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *WithdrawRequest) (*big.Int, error) {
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

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: callWithdraw: %w", MapRevertError(err))
	}

	out, err := DecodeWithdraw(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: callWithdraw: %w", err)
	}

	return out, nil
}

// CallRepay simulates repay on req.Contract from the required opts.From, where MaxAmount must repay that caller's own debt.
func (r *PoolReader) CallRepay(ctx context.Context, opts *bind.CallOptions, req *RepayRequest) (*big.Int, error) {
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

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: callRepay: %w", MapRevertError(err))
	}

	out, err := DecodeRepay(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: callRepay: %w", err)
	}

	return out, nil
}

// CallRepayWithPermit simulates repayWithPermit on req.Contract from the required opts.From, where MaxAmount must repay that caller's own debt.
func (r *PoolReader) CallRepayWithPermit(ctx context.Context, opts *bind.CallOptions, req *RepayWithPermitRequest) (*big.Int, error) {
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

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: callRepayWithPermit: %w", MapRevertError(err))
	}

	out, err := DecodeRepayWithPermit(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: callRepayWithPermit: %w", err)
	}

	return out, nil
}

// CallRepayWithATokens simulates repayWithATokens on req.Contract from opts.From, which is required.
func (r *PoolReader) CallRepayWithATokens(ctx context.Context, opts *bind.CallOptions, req *RepayWithATokensRequest) (*big.Int, error) {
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

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: callRepayWithATokens: %w", MapRevertError(err))
	}

	out, err := DecodeRepayWithATokens(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: callRepayWithATokens: %w", err)
	}

	return out, nil
}

// GetUserAccountData returns req.User's totals across all reserves of req.Contract.
func (r *PoolReader) GetUserAccountData(ctx context.Context, opts *bind.CallOptions, req *GetUserAccountDataRequest) (*UserAccountData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getUserAccountData: %w", err)
	}

	calldata, err := EncodeGetUserAccountData(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getUserAccountData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *PoolReader) GetReserveData(ctx context.Context, opts *bind.CallOptions, req *GetReserveDataRequest) (*ReserveDataLegacy, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getReserveData: %w", err)
	}

	calldata, err := EncodeGetReserveData(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveData: %w", MapRevertError(err))
	}

	out, err := DecodeGetReserveData(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveData: %w", err)
	}

	return out, nil
}

// GetReservesList returns req.Contract's listed underlying assets, whose indexes are not reserve IDs.
func (r *PoolReader) GetReservesList(ctx context.Context, opts *bind.CallOptions, req *GetReservesListRequest) ([]*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getReservesList: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetReservesList())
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
func (r *PoolReader) GetReserveAddressByID(ctx context.Context, opts *bind.CallOptions, req *GetReserveAddressByIDRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getReserveAddressByID: %w", err)
	}

	calldata, err := EncodeGetReserveAddressByID(req.ID)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveAddressByID: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *PoolReader) GetAddressesProvider(ctx context.Context, opts *bind.CallOptions, req *GetAddressesProviderRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: addressesProvider: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeAddressesProvider())
	if err != nil {
		return nil, fmt.Errorf("aavev3: addressesProvider: %w", MapRevertError(err))
	}

	out, err := DecodeAddressesProvider(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: addressesProvider: %w", err)
	}

	return out, nil
}

// GetConfiguration returns req.Asset's configuration word on req.Contract, reading an unlisted asset as zero.
func (r *PoolReader) GetConfiguration(ctx context.Context, opts *bind.CallOptions, req *GetConfigurationRequest) (*ReserveConfiguration, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getConfiguration: %w", err)
	}

	calldata, err := EncodeGetConfiguration(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getConfiguration: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *PoolReader) GetUserConfiguration(ctx context.Context, opts *bind.CallOptions, req *GetUserConfigurationRequest) (*UserConfiguration, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getUserConfiguration: %w", err)
	}

	calldata, err := EncodeGetUserConfiguration(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getUserConfiguration: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *PoolReader) GetUserEMode(ctx context.Context, opts *bind.CallOptions, req *GetUserEModeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getUserEMode: %w", err)
	}

	calldata, err := EncodeGetUserEMode(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getUserEMode: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *PoolReader) GetReserveNormalizedIncome(ctx context.Context, opts *bind.CallOptions, req *GetReserveNormalizedIncomeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getReserveNormalizedIncome: %w", err)
	}

	calldata, err := EncodeGetReserveNormalizedIncome(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveNormalizedIncome: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *PoolReader) GetReserveNormalizedVariableDebt(ctx context.Context, opts *bind.CallOptions, req *GetReserveNormalizedVariableDebtRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getReserveNormalizedVariableDebt: %w", err)
	}

	calldata, err := EncodeGetReserveNormalizedVariableDebt(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveNormalizedVariableDebt: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *PoolReader) GetRevision(ctx context.Context, opts *bind.CallOptions, req *GetRevisionRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("aavev3: poolRevision: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePoolRevision())
	if err != nil {
		return 0, fmt.Errorf("aavev3: poolRevision: %w", MapRevertError(err))
	}

	out, err := DecodePoolRevision(data)
	if err != nil {
		return 0, fmt.Errorf("aavev3: poolRevision: %w", err)
	}

	return out, nil
}

// GetEModeCategoryData returns category req.ID on every revision, reading unset categories as zeros and an empty label.
func (r *PoolReader) GetEModeCategoryData(ctx context.Context, opts *bind.CallOptions, req *GetEModeCategoryRequest) (*EModeCategoryLegacy, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryData: %w", err)
	}

	calldata, err := EncodeGetEModeCategoryData(req.ID)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryData: %w", MapRevertError(err))
	}

	out, err := DecodeGetEModeCategoryData(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryData: %w", err)
	}

	return out, nil
}

// GetEModeCategoryCollateralConfig returns category req.ID's ltv, threshold and bonus, and pools before v3.2 lack it.
func (r *PoolReader) GetEModeCategoryCollateralConfig(ctx context.Context, opts *bind.CallOptions, req *GetEModeCategoryRequest) (*CollateralConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryCollateralConfig: %w", err)
	}

	calldata, err := EncodeGetEModeCategoryCollateralConfig(req.ID)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryCollateralConfig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryCollateralConfig: %w", MapRevertError(err))
	}

	out, err := DecodeGetEModeCategoryCollateralConfig(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryCollateralConfig: %w", err)
	}

	return out, nil
}

// GetEModeCategoryLabel returns category req.ID's label, and pools before v3.2 lack it.
func (r *PoolReader) GetEModeCategoryLabel(ctx context.Context, opts *bind.CallOptions, req *GetEModeCategoryRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("aavev3: getEModeCategoryLabel: %w", err)
	}

	calldata, err := EncodeGetEModeCategoryLabel(req.ID)
	if err != nil {
		return "", fmt.Errorf("aavev3: getEModeCategoryLabel: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return "", fmt.Errorf("aavev3: getEModeCategoryLabel: %w", MapRevertError(err))
	}

	out, err := DecodeGetEModeCategoryLabel(data)
	if err != nil {
		return "", fmt.Errorf("aavev3: getEModeCategoryLabel: %w", err)
	}

	return out, nil
}

// GetEModeCategoryCollateralBitmap returns the reserves category req.ID boosts as collateral, and pools before v3.2 lack it.
func (r *PoolReader) GetEModeCategoryCollateralBitmap(ctx context.Context, opts *bind.CallOptions, req *GetEModeCategoryRequest) (*EModeBitmap, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryCollateralBitmap: %w", err)
	}

	calldata, err := EncodeGetEModeCategoryCollateralBitmap(req.ID)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryCollateralBitmap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryCollateralBitmap: %w", MapRevertError(err))
	}

	out, err := DecodeGetEModeCategoryCollateralBitmap(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryCollateralBitmap: %w", err)
	}

	return out, nil
}

// GetEModeCategoryBorrowableBitmap returns the reserves borrowable in category req.ID, and pools before v3.2 lack it.
func (r *PoolReader) GetEModeCategoryBorrowableBitmap(ctx context.Context, opts *bind.CallOptions, req *GetEModeCategoryRequest) (*EModeBitmap, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryBorrowableBitmap: %w", err)
	}

	calldata, err := EncodeGetEModeCategoryBorrowableBitmap(req.ID)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryBorrowableBitmap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryBorrowableBitmap: %w", MapRevertError(err))
	}

	out, err := DecodeGetEModeCategoryBorrowableBitmap(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryBorrowableBitmap: %w", err)
	}

	return out, nil
}

// GetEModeCategoryLtvzeroBitmap returns the collateral reserves category req.ID gives zero LTV, and pools before v3.6 lack it.
func (r *PoolReader) GetEModeCategoryLtvzeroBitmap(ctx context.Context, opts *bind.CallOptions, req *GetEModeCategoryRequest) (*EModeBitmap, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryLtvzeroBitmap: %w", err)
	}

	calldata, err := EncodeGetEModeCategoryLtvzeroBitmap(req.ID)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryLtvzeroBitmap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryLtvzeroBitmap: %w", MapRevertError(err))
	}

	out, err := DecodeGetEModeCategoryLtvzeroBitmap(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getEModeCategoryLtvzeroBitmap: %w", err)
	}

	return out, nil
}

// GetIsEModeCategoryIsolated reports whether category req.ID is isolated, and pools before v3.7 lack it.
func (r *PoolReader) GetIsEModeCategoryIsolated(ctx context.Context, opts *bind.CallOptions, req *GetEModeCategoryRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("aavev3: getIsEModeCategoryIsolated: %w", err)
	}

	calldata, err := EncodeGetIsEModeCategoryIsolated(req.ID)
	if err != nil {
		return false, fmt.Errorf("aavev3: getIsEModeCategoryIsolated: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("aavev3: getIsEModeCategoryIsolated: %w", MapRevertError(err))
	}

	out, err := DecodeGetIsEModeCategoryIsolated(data)
	if err != nil {
		return false, fmt.Errorf("aavev3: getIsEModeCategoryIsolated: %w", err)
	}

	return out, nil
}

// IsApprovedPositionManager reports whether req.PositionManager may act for req.User, and pools before v3.6 lack it.
func (r *PoolReader) IsApprovedPositionManager(ctx context.Context, opts *bind.CallOptions, req *IsApprovedPositionManagerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("aavev3: isApprovedPositionManager: %w", err)
	}

	calldata, err := EncodeIsApprovedPositionManager(req.User, req.PositionManager)
	if err != nil {
		return false, fmt.Errorf("aavev3: isApprovedPositionManager: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("aavev3: isApprovedPositionManager: %w", MapRevertError(err))
	}

	out, err := DecodeIsApprovedPositionManager(data)
	if err != nil {
		return false, fmt.Errorf("aavev3: isApprovedPositionManager: %w", err)
	}

	return out, nil
}
