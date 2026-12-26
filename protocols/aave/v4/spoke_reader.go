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

var _ ISpokeReader = (*SpokeReader)(nil)

// ISpokeReader is the user-facing read surface of ISpoke.
type ISpokeReader interface {
	CallSupply(ctx context.Context, opts *bind.CallOptions, req *SupplyRequest) (*ActionResult, error)
	CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *WithdrawRequest) (*ActionResult, error)
	CallBorrow(ctx context.Context, opts *bind.CallOptions, req *BorrowRequest) (*ActionResult, error)
	CallRepay(ctx context.Context, opts *bind.CallOptions, req *RepayRequest) (*ActionResult, error)
	GetOracle(ctx context.Context, opts *bind.CallOptions, req *SpokeRequest) (*types.Address, error)
	GetMaxUserReservesLimit(ctx context.Context, opts *bind.CallOptions, req *SpokeRequest) (uint16, error)
	GetLiquidationLogic(ctx context.Context, opts *bind.CallOptions, req *SpokeRequest) (*types.Address, error)
	GetLiquidationConfig(ctx context.Context, opts *bind.CallOptions, req *SpokeRequest) (*LiquidationConfig, error)
	GetReserveCount(ctx context.Context, opts *bind.CallOptions, req *SpokeRequest) (*big.Int, error)
	GetReserve(ctx context.Context, opts *bind.CallOptions, req *SpokeReserveRequest) (*Reserve, error)
	GetReserveConfig(ctx context.Context, opts *bind.CallOptions, req *SpokeReserveRequest) (*ReserveConfig, error)
	GetDynamicReserveConfig(ctx context.Context, opts *bind.CallOptions, req *GetDynamicReserveConfigRequest) (*DynamicReserveConfig, error)
	GetReserveID(ctx context.Context, opts *bind.CallOptions, req *GetReserveIDRequest) (*big.Int, error)
	GetReserveSuppliedAssets(ctx context.Context, opts *bind.CallOptions, req *SpokeReserveRequest) (*big.Int, error)
	GetReserveSuppliedShares(ctx context.Context, opts *bind.CallOptions, req *SpokeReserveRequest) (*big.Int, error)
	GetReserveDebt(ctx context.Context, opts *bind.CallOptions, req *SpokeReserveRequest) (*Debt, error)
	GetReserveTotalDebt(ctx context.Context, opts *bind.CallOptions, req *SpokeReserveRequest) (*big.Int, error)
	GetUserAccountData(ctx context.Context, opts *bind.CallOptions, req *SpokeUserRequest) (*UserAccountData, error)
	GetUserLastRiskPremium(ctx context.Context, opts *bind.CallOptions, req *SpokeUserRequest) (*big.Int, error)
	GetUserSuppliedAssets(ctx context.Context, opts *bind.CallOptions, req *SpokeUserReserveRequest) (*big.Int, error)
	GetUserSuppliedShares(ctx context.Context, opts *bind.CallOptions, req *SpokeUserReserveRequest) (*big.Int, error)
	GetUserDebt(ctx context.Context, opts *bind.CallOptions, req *SpokeUserReserveRequest) (*Debt, error)
	GetUserTotalDebt(ctx context.Context, opts *bind.CallOptions, req *SpokeUserReserveRequest) (*big.Int, error)
	GetUserPremiumDebtRay(ctx context.Context, opts *bind.CallOptions, req *SpokeUserReserveRequest) (*big.Int, error)
	GetUserPosition(ctx context.Context, opts *bind.CallOptions, req *SpokeUserReserveRequest) (*UserPosition, error)
	GetUserReserveStatus(ctx context.Context, opts *bind.CallOptions, req *SpokeUserReserveRequest) (*UserReserveStatus, error)
	GetLiquidationBonus(ctx context.Context, opts *bind.CallOptions, req *GetLiquidationBonusRequest) (*big.Int, error)
	IsPositionManager(ctx context.Context, opts *bind.CallOptions, req *IsPositionManagerRequest) (bool, error)
	IsPositionManagerActive(ctx context.Context, opts *bind.CallOptions, req *IsPositionManagerActiveRequest) (bool, error)
	GetDomainSeparator(ctx context.Context, opts *bind.CallOptions, req *SpokeRequest) (*types.Hash, error)
	GetSetUserPositionManagersTypehash(ctx context.Context, opts *bind.CallOptions, req *SpokeRequest) (*types.Hash, error)
	GetNonces(ctx context.Context, opts *bind.CallOptions, req *KeyedNonceRequest) (*big.Int, error)
}

// SpokeReader implements ISpokeReader over a Client.
type SpokeReader struct {
	c rpc.Client
}

// NewSpokeReader returns a SpokeReader calling contracts via c.
func NewSpokeReader(c rpc.Client) *SpokeReader {
	return &SpokeReader{
		c: c,
	}
}

// CallSupply simulates supply on req.Contract from opts.From, which is required, returning the shares and amount it would move.
func (r *SpokeReader) CallSupply(ctx context.Context, opts *bind.CallOptions, req *SupplyRequest) (*ActionResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callSupply: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev4: callSupply: %w: opts.From is unset, and the Spoke would simulate for the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callSupply: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSupply(req.ReserveID, req.Amount, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callSupply: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callSupply: %w", MapRevertError(err))
	}

	out, err := DecodeSupply(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callSupply: %w", err)
	}

	return out, nil
}

// CallWithdraw simulates withdraw on req.Contract from opts.From, which is required, returning the shares and amount it would move.
func (r *SpokeReader) CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *WithdrawRequest) (*ActionResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callWithdraw: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev4: callWithdraw: %w: opts.From is unset, and the Spoke would simulate for the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callWithdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeWithdraw(req.ReserveID, req.Amount, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callWithdraw: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callWithdraw: %w", MapRevertError(err))
	}

	out, err := DecodeWithdraw(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callWithdraw: %w", err)
	}

	return out, nil
}

// CallBorrow simulates borrow on req.Contract from opts.From, which is required, returning the shares and amount it would move.
func (r *SpokeReader) CallBorrow(ctx context.Context, opts *bind.CallOptions, req *BorrowRequest) (*ActionResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callBorrow: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev4: callBorrow: %w: opts.From is unset, and the Spoke would simulate for the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callBorrow: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBorrow(req.ReserveID, req.Amount, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callBorrow: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callBorrow: %w", MapRevertError(err))
	}

	out, err := DecodeBorrow(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callBorrow: %w", err)
	}

	return out, nil
}

// CallRepay simulates repay on req.Contract from opts.From, which is required, returning the shares and amount it would move.
func (r *SpokeReader) CallRepay(ctx context.Context, opts *bind.CallOptions, req *RepayRequest) (*ActionResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callRepay: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev4: callRepay: %w: opts.From is unset, and the Spoke would simulate for the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callRepay: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRepay(req.ReserveID, req.Amount, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callRepay: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callRepay: %w", MapRevertError(err))
	}

	out, err := DecodeRepay(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callRepay: %w", err)
	}

	return out, nil
}

// GetOracle returns the AaveOracle req.Contract prices its reserves with.
func (r *SpokeReader) GetOracle(ctx context.Context, opts *bind.CallOptions, req *SpokeRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: oracle: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeOracle())
	if err != nil {
		return nil, fmt.Errorf("aavev4: oracle: %w", MapRevertError(err))
	}

	out, err := DecodeOracle(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: oracle: %w", err)
	}

	return out, nil
}

// GetMaxUserReservesLimit returns how many reserves one user may collateralize or borrow on req.Contract.
func (r *SpokeReader) GetMaxUserReservesLimit(ctx context.Context, opts *bind.CallOptions, req *SpokeRequest) (uint16, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("aavev4: maxUserReservesLimit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMaxUserReservesLimit())
	if err != nil {
		return 0, fmt.Errorf("aavev4: maxUserReservesLimit: %w", MapRevertError(err))
	}

	out, err := DecodeMaxUserReservesLimit(data)
	if err != nil {
		return 0, fmt.Errorf("aavev4: maxUserReservesLimit: %w", err)
	}

	return out, nil
}

// GetLiquidationLogic returns the LiquidationLogic library req.Contract links.
func (r *SpokeReader) GetLiquidationLogic(ctx context.Context, opts *bind.CallOptions, req *SpokeRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getLiquidationLogic: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetLiquidationLogic())
	if err != nil {
		return nil, fmt.Errorf("aavev4: getLiquidationLogic: %w", MapRevertError(err))
	}

	out, err := DecodeGetLiquidationLogic(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getLiquidationLogic: %w", err)
	}

	return out, nil
}

// GetLiquidationConfig returns req.Contract's liquidation config.
func (r *SpokeReader) GetLiquidationConfig(ctx context.Context, opts *bind.CallOptions, req *SpokeRequest) (*LiquidationConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getLiquidationConfig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetLiquidationConfig())
	if err != nil {
		return nil, fmt.Errorf("aavev4: getLiquidationConfig: %w", MapRevertError(err))
	}

	out, err := DecodeGetLiquidationConfig(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getLiquidationConfig: %w", err)
	}

	return out, nil
}

// GetReserveCount returns how many reserves req.Contract lists, with IDs from zero.
func (r *SpokeReader) GetReserveCount(ctx context.Context, opts *bind.CallOptions, req *SpokeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getReserveCount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetReserveCount())
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveCount: %w", MapRevertError(err))
	}

	out, err := DecodeGetReserveCount(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveCount: %w", err)
	}

	return out, nil
}

// GetReserve returns reserve req.ReserveID, reverting with ErrReserveNotListed past the count.
func (r *SpokeReader) GetReserve(ctx context.Context, opts *bind.CallOptions, req *SpokeReserveRequest) (*Reserve, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getReserve: %w", err)
	}

	calldata, err := EncodeGetReserve(req.ReserveID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserve: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserve: %w", MapRevertError(err))
	}

	out, err := DecodeGetReserve(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserve: %w", err)
	}

	return out, nil
}

// GetReserveConfig returns the config of reserve req.ReserveID.
func (r *SpokeReader) GetReserveConfig(ctx context.Context, opts *bind.CallOptions, req *SpokeReserveRequest) (*ReserveConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getReserveConfig: %w", err)
	}

	calldata, err := EncodeGetReserveConfig(req.ReserveID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveConfig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveConfig: %w", MapRevertError(err))
	}

	out, err := DecodeGetReserveConfig(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveConfig: %w", err)
	}

	return out, nil
}

// GetDynamicReserveConfig returns the dynamic config req.DynamicConfigKey of reserve req.ReserveID.
func (r *SpokeReader) GetDynamicReserveConfig(ctx context.Context, opts *bind.CallOptions, req *GetDynamicReserveConfigRequest) (*DynamicReserveConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getDynamicReserveConfig: %w", err)
	}

	calldata, err := EncodeGetDynamicReserveConfig(req.ReserveID, req.DynamicConfigKey)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getDynamicReserveConfig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getDynamicReserveConfig: %w", MapRevertError(err))
	}

	out, err := DecodeGetDynamicReserveConfig(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getDynamicReserveConfig: %w", err)
	}

	return out, nil
}

// GetReserveID returns the reserve req.Contract lists for asset req.AssetID of req.Hub, reverting with ErrReserveNotListed if none.
func (r *SpokeReader) GetReserveID(ctx context.Context, opts *bind.CallOptions, req *GetReserveIDRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getReserveId: %w", err)
	}

	calldata, err := EncodeGetReserveID(req.Hub, req.AssetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveId: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveId: %w", MapRevertError(err))
	}

	out, err := DecodeGetReserveID(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveId: %w", err)
	}

	return out, nil
}

// GetReserveSuppliedAssets returns the assets supplied to reserve req.ReserveID.
func (r *SpokeReader) GetReserveSuppliedAssets(ctx context.Context, opts *bind.CallOptions, req *SpokeReserveRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getReserveSuppliedAssets: %w", err)
	}

	calldata, err := EncodeGetReserveSuppliedAssets(req.ReserveID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveSuppliedAssets: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveSuppliedAssets: %w", MapRevertError(err))
	}

	out, err := DecodeGetReserveSuppliedAssets(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveSuppliedAssets: %w", err)
	}

	return out, nil
}

// GetReserveSuppliedShares returns the Hub shares supplied to reserve req.ReserveID.
func (r *SpokeReader) GetReserveSuppliedShares(ctx context.Context, opts *bind.CallOptions, req *SpokeReserveRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getReserveSuppliedShares: %w", err)
	}

	calldata, err := EncodeGetReserveSuppliedShares(req.ReserveID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveSuppliedShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveSuppliedShares: %w", MapRevertError(err))
	}

	out, err := DecodeGetReserveSuppliedShares(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveSuppliedShares: %w", err)
	}

	return out, nil
}

// GetReserveDebt returns the drawn and premium debt of reserve req.ReserveID.
func (r *SpokeReader) GetReserveDebt(ctx context.Context, opts *bind.CallOptions, req *SpokeReserveRequest) (*Debt, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getReserveDebt: %w", err)
	}

	calldata, err := EncodeGetReserveDebt(req.ReserveID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveDebt: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveDebt: %w", MapRevertError(err))
	}

	out, err := DecodeGetReserveDebt(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveDebt: %w", err)
	}

	return out, nil
}

// GetReserveTotalDebt returns the drawn plus premium debt of reserve req.ReserveID.
func (r *SpokeReader) GetReserveTotalDebt(ctx context.Context, opts *bind.CallOptions, req *SpokeReserveRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getReserveTotalDebt: %w", err)
	}

	calldata, err := EncodeGetReserveTotalDebt(req.ReserveID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveTotalDebt: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveTotalDebt: %w", MapRevertError(err))
	}

	out, err := DecodeGetReserveTotalDebt(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getReserveTotalDebt: %w", err)
	}

	return out, nil
}

// GetUserAccountData returns req.User's account data across req.Contract's reserves.
func (r *SpokeReader) GetUserAccountData(ctx context.Context, opts *bind.CallOptions, req *SpokeUserRequest) (*UserAccountData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getUserAccountData: %w", err)
	}

	calldata, err := EncodeGetUserAccountData(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserAccountData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserAccountData: %w", MapRevertError(err))
	}

	out, err := DecodeGetUserAccountData(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserAccountData: %w", err)
	}

	return out, nil
}

// GetUserLastRiskPremium returns req.User's risk premium in BPS as of the last position update.
func (r *SpokeReader) GetUserLastRiskPremium(ctx context.Context, opts *bind.CallOptions, req *SpokeUserRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getUserLastRiskPremium: %w", err)
	}

	calldata, err := EncodeGetUserLastRiskPremium(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserLastRiskPremium: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserLastRiskPremium: %w", MapRevertError(err))
	}

	out, err := DecodeGetUserLastRiskPremium(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserLastRiskPremium: %w", err)
	}

	return out, nil
}

// GetUserSuppliedAssets returns the assets req.User supplied to reserve req.ReserveID.
func (r *SpokeReader) GetUserSuppliedAssets(ctx context.Context, opts *bind.CallOptions, req *SpokeUserReserveRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getUserSuppliedAssets: %w", err)
	}

	calldata, err := EncodeGetUserSuppliedAssets(req.ReserveID, req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserSuppliedAssets: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserSuppliedAssets: %w", MapRevertError(err))
	}

	out, err := DecodeGetUserSuppliedAssets(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserSuppliedAssets: %w", err)
	}

	return out, nil
}

// GetUserSuppliedShares returns the Hub shares req.User supplied to reserve req.ReserveID.
func (r *SpokeReader) GetUserSuppliedShares(ctx context.Context, opts *bind.CallOptions, req *SpokeUserReserveRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getUserSuppliedShares: %w", err)
	}

	calldata, err := EncodeGetUserSuppliedShares(req.ReserveID, req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserSuppliedShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserSuppliedShares: %w", MapRevertError(err))
	}

	out, err := DecodeGetUserSuppliedShares(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserSuppliedShares: %w", err)
	}

	return out, nil
}

// GetUserDebt returns req.User's drawn and premium debt on reserve req.ReserveID.
func (r *SpokeReader) GetUserDebt(ctx context.Context, opts *bind.CallOptions, req *SpokeUserReserveRequest) (*Debt, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getUserDebt: %w", err)
	}

	calldata, err := EncodeGetUserDebt(req.ReserveID, req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserDebt: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserDebt: %w", MapRevertError(err))
	}

	out, err := DecodeGetUserDebt(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserDebt: %w", err)
	}

	return out, nil
}

// GetUserTotalDebt returns req.User's drawn plus premium debt on reserve req.ReserveID.
func (r *SpokeReader) GetUserTotalDebt(ctx context.Context, opts *bind.CallOptions, req *SpokeUserReserveRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getUserTotalDebt: %w", err)
	}

	calldata, err := EncodeGetUserTotalDebt(req.ReserveID, req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserTotalDebt: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserTotalDebt: %w", MapRevertError(err))
	}

	out, err := DecodeGetUserTotalDebt(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserTotalDebt: %w", err)
	}

	return out, nil
}

// GetUserPremiumDebtRay returns req.User's premium debt on reserve req.ReserveID scaled by RAY.
func (r *SpokeReader) GetUserPremiumDebtRay(ctx context.Context, opts *bind.CallOptions, req *SpokeUserReserveRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getUserPremiumDebtRay: %w", err)
	}

	calldata, err := EncodeGetUserPremiumDebtRay(req.ReserveID, req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserPremiumDebtRay: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserPremiumDebtRay: %w", MapRevertError(err))
	}

	out, err := DecodeGetUserPremiumDebtRay(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserPremiumDebtRay: %w", err)
	}

	return out, nil
}

// GetUserPosition returns req.User's raw position on reserve req.ReserveID.
func (r *SpokeReader) GetUserPosition(ctx context.Context, opts *bind.CallOptions, req *SpokeUserReserveRequest) (*UserPosition, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getUserPosition: %w", err)
	}

	calldata, err := EncodeGetUserPosition(req.ReserveID, req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserPosition: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserPosition: %w", MapRevertError(err))
	}

	out, err := DecodeGetUserPosition(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserPosition: %w", err)
	}

	return out, nil
}

// GetUserReserveStatus returns whether req.User uses reserve req.ReserveID as collateral and borrows it.
func (r *SpokeReader) GetUserReserveStatus(ctx context.Context, opts *bind.CallOptions, req *SpokeUserReserveRequest) (*UserReserveStatus, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getUserReserveStatus: %w", err)
	}

	calldata, err := EncodeGetUserReserveStatus(req.ReserveID, req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserReserveStatus: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserReserveStatus: %w", MapRevertError(err))
	}

	out, err := DecodeGetUserReserveStatus(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getUserReserveStatus: %w", err)
	}

	return out, nil
}

// GetLiquidationBonus returns the liquidation bonus in BPS req.User would pay on reserve req.ReserveID at req.HealthFactor.
func (r *SpokeReader) GetLiquidationBonus(ctx context.Context, opts *bind.CallOptions, req *GetLiquidationBonusRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getLiquidationBonus: %w", err)
	}

	calldata, err := EncodeGetLiquidationBonus(req.ReserveID, req.User, req.HealthFactor)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getLiquidationBonus: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getLiquidationBonus: %w", MapRevertError(err))
	}

	out, err := DecodeGetLiquidationBonus(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getLiquidationBonus: %w", err)
	}

	return out, nil
}

// IsPositionManager reports whether req.PositionManager may act for req.User, which always holds for req.User itself.
func (r *SpokeReader) IsPositionManager(ctx context.Context, opts *bind.CallOptions, req *IsPositionManagerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("aavev4: isPositionManager: %w", err)
	}

	calldata, err := EncodeIsPositionManager(req.User, req.PositionManager)
	if err != nil {
		return false, fmt.Errorf("aavev4: isPositionManager: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("aavev4: isPositionManager: %w", MapRevertError(err))
	}

	out, err := DecodeIsPositionManager(data)
	if err != nil {
		return false, fmt.Errorf("aavev4: isPositionManager: %w", err)
	}

	return out, nil
}

// IsPositionManagerActive reports whether req.Contract has activated req.PositionManager.
func (r *SpokeReader) IsPositionManagerActive(ctx context.Context, opts *bind.CallOptions, req *IsPositionManagerActiveRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("aavev4: isPositionManagerActive: %w", err)
	}

	calldata, err := EncodeIsPositionManagerActive(req.PositionManager)
	if err != nil {
		return false, fmt.Errorf("aavev4: isPositionManagerActive: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("aavev4: isPositionManagerActive: %w", MapRevertError(err))
	}

	out, err := DecodeIsPositionManagerActive(data)
	if err != nil {
		return false, fmt.Errorf("aavev4: isPositionManagerActive: %w", err)
	}

	return out, nil
}

// GetDomainSeparator returns the EIP-712 domain separator req.Contract hashes signed intents under.
func (r *SpokeReader) GetDomainSeparator(ctx context.Context, opts *bind.CallOptions, req *SpokeRequest) (*types.Hash, error) {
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
func (r *SpokeReader) GetNonces(ctx context.Context, opts *bind.CallOptions, req *KeyedNonceRequest) (*big.Int, error) {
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

// GetSetUserPositionManagersTypehash returns SET_USER_POSITION_MANAGERS_TYPEHASH, the typehash req.Contract checks SetUserPositionManagersIntent against.
func (r *SpokeReader) GetSetUserPositionManagersTypehash(ctx context.Context, opts *bind.CallOptions, req *SpokeRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setUserPositionManagersTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeSetUserPositionManagersTypehash())
	if err != nil {
		return nil, fmt.Errorf("aavev4: setUserPositionManagersTypehash: %w", MapRevertError(err))
	}

	out, err := DecodeTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setUserPositionManagersTypehash: %w", err)
	}

	return out, nil
}
