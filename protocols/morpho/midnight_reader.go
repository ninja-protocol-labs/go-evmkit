package morpho

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IMidnightReader = (*MidnightReader)(nil)

// IMidnightReader is the Midnight read surface for lenders and borrowers: roles, positions, market state and fees, health, and eth_call simulations of the position calls.
type IMidnightReader interface {
	GetConfigurator(ctx context.Context, opts *bind.CallOptions, req *MidnightRequest) (*types.Address, error)
	GetFeeSetter(ctx context.Context, opts *bind.CallOptions, req *MidnightRequest) (*types.Address, error)
	GetFeeClaimer(ctx context.Context, opts *bind.CallOptions, req *MidnightRequest) (*types.Address, error)
	GetTickSpacingSetter(ctx context.Context, opts *bind.CallOptions, req *MidnightRequest) (*types.Address, error)
	IsLltvEnabled(ctx context.Context, opts *bind.CallOptions, req *MidnightEnabledRequest) (bool, error)
	IsLiquidationCursorEnabled(ctx context.Context, opts *bind.CallOptions, req *MidnightEnabledRequest) (bool, error)
	IsAuthorized(ctx context.Context, opts *bind.CallOptions, req *MidnightIsAuthorizedRequest) (bool, error)
	GetConsumed(ctx context.Context, opts *bind.CallOptions, req *MidnightConsumedRequest) (*big.Int, error)
	GetDefaultSettlementFeeCbp(ctx context.Context, opts *bind.CallOptions, req *MidnightDefaultSettlementFeeRequest) (uint16, error)
	GetDefaultContinuousFee(ctx context.Context, opts *bind.CallOptions, req *MidnightLoanTokenRequest) (uint32, error)
	GetPosition(ctx context.Context, opts *bind.CallOptions, req *MidnightPositionRequest) (*MidnightPosition, error)
	GetCollateral(ctx context.Context, opts *bind.CallOptions, req *MidnightCollateralRequest) (*big.Int, error)
	GetMarketState(ctx context.Context, opts *bind.CallOptions, req *MidnightIDRequest) (*MidnightMarketState, error)
	GetMarket(ctx context.Context, opts *bind.CallOptions, req *MidnightIDRequest) (*MidnightMarket, error)
	IsLiquidationLocked(ctx context.Context, opts *bind.CallOptions, req *MidnightPositionRequest) (bool, error)
	IsHealthy(ctx context.Context, opts *bind.CallOptions, req *MidnightMarketUserRequest) (bool, error)
	GetSettlementFee(ctx context.Context, opts *bind.CallOptions, req *MidnightSettlementFeeRequest) (*big.Int, error)
	GetUpdatedPosition(ctx context.Context, opts *bind.CallOptions, req *MidnightMarketUserRequest) (*MidnightUpdatedPosition, error)
	CallRepay(ctx context.Context, opts *bind.CallOptions, req *MidnightRepayRequest) error
	CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *MidnightWithdrawRequest) error
	CallSupplyCollateral(ctx context.Context, opts *bind.CallOptions, req *MidnightSupplyCollateralRequest) error
	CallWithdrawCollateral(ctx context.Context, opts *bind.CallOptions, req *MidnightWithdrawCollateralRequest) error
	CallUpdatePosition(ctx context.Context, opts *bind.CallOptions, req *MidnightMarketUserRequest) (*MidnightUpdatedPosition, error)
	CallTouchMarket(ctx context.Context, opts *bind.CallOptions, req *MidnightMarketRequest) (*types.Hash, error)
}

// MidnightReader reads Midnight over a Client.
type MidnightReader struct {
	c rpc.Client
}

func NewMidnightReader(c rpc.Client) *MidnightReader {
	return &MidnightReader{
		c: c,
	}
}

// GetConfigurator returns the role that enables lltvs and liquidation cursors and sets the other roles.
func (r *MidnightReader) GetConfigurator(ctx context.Context, opts *bind.CallOptions, req *MidnightRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: configurator: %w", err)
	}

	calldata := EncodeMidnightConfigurator()

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: configurator: %w", MapRevertError(err))
	}

	out, err := DecodeMidnightRole(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: configurator: %w", err)
	}

	return out, nil
}

// GetFeeSetter returns the role that sets the settlement and continuous fees.
func (r *MidnightReader) GetFeeSetter(ctx context.Context, opts *bind.CallOptions, req *MidnightRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: feeSetter: %w", err)
	}

	calldata := EncodeMidnightFeeSetter()

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: feeSetter: %w", MapRevertError(err))
	}

	out, err := DecodeMidnightRole(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: feeSetter: %w", err)
	}

	return out, nil
}

// GetFeeClaimer returns the role that claims the accrued fees.
func (r *MidnightReader) GetFeeClaimer(ctx context.Context, opts *bind.CallOptions, req *MidnightRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: feeClaimer: %w", err)
	}

	calldata := EncodeMidnightFeeClaimer()

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: feeClaimer: %w", MapRevertError(err))
	}

	out, err := DecodeMidnightRole(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: feeClaimer: %w", err)
	}

	return out, nil
}

// GetTickSpacingSetter returns the role that sets a market's tick spacing.
func (r *MidnightReader) GetTickSpacingSetter(ctx context.Context, opts *bind.CallOptions, req *MidnightRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: tickSpacingSetter: %w", err)
	}

	calldata := EncodeMidnightTickSpacingSetter()

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: tickSpacingSetter: %w", MapRevertError(err))
	}

	out, err := DecodeMidnightRole(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: tickSpacingSetter: %w", err)
	}

	return out, nil
}

// IsLltvEnabled reports whether markets may list a collateral with req.Value as lltv.
func (r *MidnightReader) IsLltvEnabled(ctx context.Context, opts *bind.CallOptions, req *MidnightEnabledRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("morpho: isLltvEnabled: %w", err)
	}

	calldata, err := EncodeMidnightIsLltvEnabled(req.Value)
	if err != nil {
		return false, fmt.Errorf("morpho: isLltvEnabled: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("morpho: isLltvEnabled: %w", MapRevertError(err))
	}

	out, err := DecodeMidnightBool(data)
	if err != nil {
		return false, fmt.Errorf("morpho: isLltvEnabled: %w", err)
	}

	return out, nil
}

// IsLiquidationCursorEnabled reports whether markets may list a collateral with req.Value as liquidation cursor.
func (r *MidnightReader) IsLiquidationCursorEnabled(ctx context.Context, opts *bind.CallOptions, req *MidnightEnabledRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("morpho: isLiquidationCursorEnabled: %w", err)
	}

	calldata, err := EncodeMidnightIsLiquidationCursorEnabled(req.Value)
	if err != nil {
		return false, fmt.Errorf("morpho: isLiquidationCursorEnabled: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("morpho: isLiquidationCursorEnabled: %w", MapRevertError(err))
	}

	out, err := DecodeMidnightBool(data)
	if err != nil {
		return false, fmt.Errorf("morpho: isLiquidationCursorEnabled: %w", err)
	}

	return out, nil
}

// IsAuthorized reports whether req.Authorized may manage req.Authorizer's positions.
func (r *MidnightReader) IsAuthorized(ctx context.Context, opts *bind.CallOptions, req *MidnightIsAuthorizedRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("morpho: isAuthorized: %w", err)
	}

	calldata, err := EncodeMidnightIsAuthorized(req.Authorizer, req.Authorized)
	if err != nil {
		return false, fmt.Errorf("morpho: isAuthorized: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("morpho: isAuthorized: %w", MapRevertError(err))
	}

	out, err := DecodeMidnightBool(data)
	if err != nil {
		return false, fmt.Errorf("morpho: isAuthorized: %w", err)
	}

	return out, nil
}

// GetConsumed returns how much of req.User's offer group req.Group has been filled.
func (r *MidnightReader) GetConsumed(ctx context.Context, opts *bind.CallOptions, req *MidnightConsumedRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: consumed: %w", err)
	}

	calldata, err := EncodeMidnightConsumed(req.User, req.Group)
	if err != nil {
		return nil, fmt.Errorf("morpho: consumed: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: consumed: %w", MapRevertError(err))
	}

	out, err := DecodeMidnightUint128(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: consumed: %w", err)
	}

	return out, nil
}

// GetDefaultSettlementFeeCbp returns the settlement fee breakpoint new markets of req.LoanToken start with, in cbp.
func (r *MidnightReader) GetDefaultSettlementFeeCbp(ctx context.Context, opts *bind.CallOptions, req *MidnightDefaultSettlementFeeRequest) (uint16, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("morpho: defaultSettlementFeeCbp: %w", err)
	}

	calldata, err := EncodeMidnightDefaultSettlementFeeCbp(req.LoanToken, req.Index)
	if err != nil {
		return 0, fmt.Errorf("morpho: defaultSettlementFeeCbp: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("morpho: defaultSettlementFeeCbp: %w", MapRevertError(err))
	}

	out, err := DecodeMidnightDefaultSettlementFeeCbp(data)
	if err != nil {
		return 0, fmt.Errorf("morpho: defaultSettlementFeeCbp: %w", err)
	}

	return out, nil
}

// GetDefaultContinuousFee returns the continuous fee new markets of req.LoanToken start with.
func (r *MidnightReader) GetDefaultContinuousFee(ctx context.Context, opts *bind.CallOptions, req *MidnightLoanTokenRequest) (uint32, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("morpho: defaultContinuousFee: %w", err)
	}

	calldata, err := EncodeMidnightDefaultContinuousFee(req.LoanToken)
	if err != nil {
		return 0, fmt.Errorf("morpho: defaultContinuousFee: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("morpho: defaultContinuousFee: %w", MapRevertError(err))
	}

	out, err := DecodeMidnightDefaultContinuousFee(data)
	if err != nil {
		return 0, fmt.Errorf("morpho: defaultContinuousFee: %w", err)
	}

	return out, nil
}

// GetPosition returns req.User's stored position in market req.ID, before slashing and fee accrual.
func (r *MidnightReader) GetPosition(ctx context.Context, opts *bind.CallOptions, req *MidnightPositionRequest) (*MidnightPosition, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: position: %w", err)
	}

	calldata, err := EncodeMidnightPosition(req.ID, req.User)
	if err != nil {
		return nil, fmt.Errorf("morpho: position: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: position: %w", MapRevertError(err))
	}

	out, err := DecodeMidnightPosition(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: position: %w", err)
	}

	return out, nil
}

// GetCollateral returns req.User's collateral at req.Index of market req.ID.
func (r *MidnightReader) GetCollateral(ctx context.Context, opts *bind.CallOptions, req *MidnightCollateralRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: collateral: %w", err)
	}

	calldata, err := EncodeMidnightCollateral(req.ID, req.User, req.Index)
	if err != nil {
		return nil, fmt.Errorf("morpho: collateral: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: collateral: %w", MapRevertError(err))
	}

	out, err := DecodeMidnightUint128(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: collateral: %w", err)
	}

	return out, nil
}

// GetMarketState returns market req.ID's totals, loss factor, fees and tick spacing.
func (r *MidnightReader) GetMarketState(ctx context.Context, opts *bind.CallOptions, req *MidnightIDRequest) (*MidnightMarketState, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: marketState: %w", err)
	}

	calldata, err := EncodeMidnightMarketState(req.ID)
	if err != nil {
		return nil, fmt.Errorf("morpho: marketState: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: marketState: %w", MapRevertError(err))
	}

	out, err := DecodeMidnightMarketState(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: marketState: %w", err)
	}

	return out, nil
}

// GetMarket returns the market stored under req.ID, which reverts with ErrMarketNotCreated before creation.
func (r *MidnightReader) GetMarket(ctx context.Context, opts *bind.CallOptions, req *MidnightIDRequest) (*MidnightMarket, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: toMarket: %w", err)
	}

	calldata, err := EncodeMidnightToMarket(req.ID)
	if err != nil {
		return nil, fmt.Errorf("morpho: toMarket: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: toMarket: %w", MapRevertError(err))
	}

	out, err := DecodeMidnightToMarket(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: toMarket: %w", err)
	}

	return out, nil
}

// IsLiquidationLocked reports whether req.User's position in market req.ID is locked against liquidation in the current transaction.
func (r *MidnightReader) IsLiquidationLocked(ctx context.Context, opts *bind.CallOptions, req *MidnightPositionRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("morpho: liquidationLocked: %w", err)
	}

	calldata, err := EncodeMidnightLiquidationLocked(req.ID, req.User)
	if err != nil {
		return false, fmt.Errorf("morpho: liquidationLocked: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("morpho: liquidationLocked: %w", MapRevertError(err))
	}

	out, err := DecodeMidnightBool(data)
	if err != nil {
		return false, fmt.Errorf("morpho: liquidationLocked: %w", err)
	}

	return out, nil
}

// IsHealthy reports whether req.User's debt is within the max debt of its collateral at the oracles' prices.
func (r *MidnightReader) IsHealthy(ctx context.Context, opts *bind.CallOptions, req *MidnightMarketUserRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("morpho: isHealthy: %w", err)
	}

	calldata, err := EncodeMidnightIsHealthy(req.Market, req.User)
	if err != nil {
		return false, fmt.Errorf("morpho: isHealthy: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("morpho: isHealthy: %w", MapRevertError(err))
	}

	out, err := DecodeMidnightBool(data)
	if err != nil {
		return false, fmt.Errorf("morpho: isHealthy: %w", err)
	}

	return out, nil
}

// GetSettlementFee returns market req.ID's settlement fee in WAD for a take req.TimeToMaturity seconds before maturity.
func (r *MidnightReader) GetSettlementFee(ctx context.Context, opts *bind.CallOptions, req *MidnightSettlementFeeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: settlementFee: %w", err)
	}

	calldata, err := EncodeMidnightSettlementFee(req.ID, req.TimeToMaturity)
	if err != nil {
		return nil, fmt.Errorf("morpho: settlementFee: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: settlementFee: %w", MapRevertError(err))
	}

	out, err := DecodeMidnightSettlementFee(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: settlementFee: %w", err)
	}

	return out, nil
}

// GetUpdatedPosition returns req.User's credit and pending fee after slashing and fee accrual, as updatePosition would store them.
func (r *MidnightReader) GetUpdatedPosition(ctx context.Context, opts *bind.CallOptions, req *MidnightMarketUserRequest) (*MidnightUpdatedPosition, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: updatePositionView: %w", err)
	}

	calldata, err := EncodeMidnightUpdatePositionView(req.Market, req.User)
	if err != nil {
		return nil, fmt.Errorf("morpho: updatePositionView: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: updatePositionView: %w", MapRevertError(err))
	}

	out, err := DecodeMidnightUpdatedPosition(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: updatePositionView: %w", err)
	}

	return out, nil
}

// CallRepay simulates repay as opts.From, which must be req.OnBehalf or authorized by it and pays the loan tokens.
func (r *MidnightReader) CallRepay(ctx context.Context, opts *bind.CallOptions, req *MidnightRepayRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("morpho: callRepay: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("morpho: callRepay: %w: opts.From is unset, and Midnight would pull the loan tokens from the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("morpho: callRepay: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeMidnightRepay(req.Market, req.Units, req.OnBehalf)
	if err != nil {
		return fmt.Errorf("morpho: callRepay: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("morpho: callRepay: %w", MapRevertError(err))
	}

	return nil
}

// CallWithdraw simulates withdraw as opts.From, which must be req.OnBehalf or authorized by it.
func (r *MidnightReader) CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *MidnightWithdrawRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("morpho: callWithdraw: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("morpho: callWithdraw: %w: opts.From is unset, and Midnight would check the zero address against req.OnBehalf", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("morpho: callWithdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeMidnightWithdraw(req.Market, req.Units, req.OnBehalf, req.Receiver)
	if err != nil {
		return fmt.Errorf("morpho: callWithdraw: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("morpho: callWithdraw: %w", MapRevertError(err))
	}

	return nil
}

// CallSupplyCollateral simulates supplyCollateral as opts.From, which must be req.OnBehalf or authorized by it and pays the collateral.
func (r *MidnightReader) CallSupplyCollateral(ctx context.Context, opts *bind.CallOptions, req *MidnightSupplyCollateralRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("morpho: callSupplyCollateral: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("morpho: callSupplyCollateral: %w: opts.From is unset, and Midnight would pull the collateral from the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("morpho: callSupplyCollateral: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeMidnightSupplyCollateral(req.Market, req.Index, req.Assets, req.OnBehalf)
	if err != nil {
		return fmt.Errorf("morpho: callSupplyCollateral: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("morpho: callSupplyCollateral: %w", MapRevertError(err))
	}

	return nil
}

// CallWithdrawCollateral simulates withdrawCollateral as opts.From, which must be req.OnBehalf or authorized by it.
func (r *MidnightReader) CallWithdrawCollateral(ctx context.Context, opts *bind.CallOptions, req *MidnightWithdrawCollateralRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("morpho: callWithdrawCollateral: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("morpho: callWithdrawCollateral: %w: opts.From is unset, and Midnight would check the zero address against req.OnBehalf", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("morpho: callWithdrawCollateral: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeMidnightWithdrawCollateral(req.Market, req.Index, req.Assets, req.OnBehalf, req.Receiver)
	if err != nil {
		return fmt.Errorf("morpho: callWithdrawCollateral: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("morpho: callWithdrawCollateral: %w", MapRevertError(err))
	}

	return nil
}

// CallUpdatePosition simulates updatePosition, which anyone may send, and returns the credit and pending fee it would store.
func (r *MidnightReader) CallUpdatePosition(ctx context.Context, opts *bind.CallOptions, req *MidnightMarketUserRequest) (*MidnightUpdatedPosition, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: callUpdatePosition: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: callUpdatePosition: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeMidnightUpdatePosition(req.Market, req.User)
	if err != nil {
		return nil, fmt.Errorf("morpho: callUpdatePosition: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: callUpdatePosition: %w", MapRevertError(err))
	}

	out, err := DecodeMidnightUpdatedPosition(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: callUpdatePosition: %w", err)
	}

	return out, nil
}

// CallTouchMarket simulates touchMarket and returns the market id, checking that Midnight accepts req.Market's params.
func (r *MidnightReader) CallTouchMarket(ctx context.Context, opts *bind.CallOptions, req *MidnightMarketRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: callTouchMarket: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: callTouchMarket: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeMidnightTouchMarket(req.Market)
	if err != nil {
		return nil, fmt.Errorf("morpho: callTouchMarket: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: callTouchMarket: %w", MapRevertError(err))
	}

	out, err := DecodeMidnightTouchMarket(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: callTouchMarket: %w", err)
	}

	return out, nil
}
