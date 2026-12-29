package morpho

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IBlueReader = (*BlueReader)(nil)

// IBlueReader is the Morpho Blue read surface: markets, positions, authorizations, IRM rates and oracle prices, interest accrued to a block, and eth_call simulations of the position calls.
type IBlueReader interface {
	GetOwner(ctx context.Context, opts *bind.CallOptions, req *BlueRequest) (*types.Address, error)
	GetFeeRecipient(ctx context.Context, opts *bind.CallOptions, req *BlueRequest) (*types.Address, error)
	GetDomainSeparator(ctx context.Context, opts *bind.CallOptions, req *BlueRequest) (*types.Hash, error)
	IsIrmEnabled(ctx context.Context, opts *bind.CallOptions, req *BlueAccountRequest) (bool, error)
	IsLltvEnabled(ctx context.Context, opts *bind.CallOptions, req *BlueLltvRequest) (bool, error)
	IsAuthorized(ctx context.Context, opts *bind.CallOptions, req *BlueIsAuthorizedRequest) (bool, error)
	GetNonce(ctx context.Context, opts *bind.CallOptions, req *BlueAccountRequest) (*big.Int, error)
	GetMarket(ctx context.Context, opts *bind.CallOptions, req *BlueIDRequest) (*Market, error)
	GetPosition(ctx context.Context, opts *bind.CallOptions, req *BluePositionRequest) (*Position, error)
	GetMarketParams(ctx context.Context, opts *bind.CallOptions, req *BlueIDRequest) (*MarketParams, error)
	GetBorrowRateView(ctx context.Context, opts *bind.CallOptions, req *BlueBorrowRateRequest) (*big.Int, error)
	GetRateAtTarget(ctx context.Context, opts *bind.CallOptions, req *BlueIDRequest) (*big.Int, error)
	GetOraclePrice(ctx context.Context, opts *bind.CallOptions, req *BlueRequest) (*big.Int, error)
	GetExpectedMarket(ctx context.Context, opts *bind.CallOptions, req *BlueMarketRequest) (*Market, error)
	CallSupply(ctx context.Context, opts *bind.CallOptions, req *BlueSupplyRequest) (*AssetsShares, error)
	CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *BlueWithdrawRequest) (*AssetsShares, error)
	CallBorrow(ctx context.Context, opts *bind.CallOptions, req *BlueWithdrawRequest) (*AssetsShares, error)
	CallRepay(ctx context.Context, opts *bind.CallOptions, req *BlueSupplyRequest) (*AssetsShares, error)
	CallSupplyCollateral(ctx context.Context, opts *bind.CallOptions, req *BlueSupplyCollateralRequest) error
	CallWithdrawCollateral(ctx context.Context, opts *bind.CallOptions, req *BlueWithdrawCollateralRequest) error
}

// BlueReader reads Morpho Blue, its IRMs and its oracles over a Client.
type BlueReader struct {
	c rpc.Client
}

func NewBlueReader(c rpc.Client) *BlueReader {
	return &BlueReader{
		c: c,
	}
}

// GetOwner returns Morpho Blue's owner.
func (r *BlueReader) GetOwner(ctx context.Context, opts *bind.CallOptions, req *BlueRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: owner: %w", err)
	}

	calldata := EncodeBlueOwner()

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: owner: %w", MapRevertError(err))
	}

	out, err := DecodeBlueOwner(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: owner: %w", err)
	}

	return out, nil
}

// GetFeeRecipient returns the recipient of the market fees.
func (r *BlueReader) GetFeeRecipient(ctx context.Context, opts *bind.CallOptions, req *BlueRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: feeRecipient: %w", err)
	}

	calldata := EncodeBlueFeeRecipient()

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: feeRecipient: %w", MapRevertError(err))
	}

	out, err := DecodeBlueFeeRecipient(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: feeRecipient: %w", err)
	}

	return out, nil
}

// GetDomainSeparator returns the EIP-712 domain separator that setAuthorizationWithSig signatures use.
func (r *BlueReader) GetDomainSeparator(ctx context.Context, opts *bind.CallOptions, req *BlueRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: DOMAIN_SEPARATOR: %w", err)
	}

	calldata := EncodeBlueDomainSeparator()

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: DOMAIN_SEPARATOR: %w", MapRevertError(err))
	}

	out, err := DecodeBlueDomainSeparator(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: DOMAIN_SEPARATOR: %w", err)
	}

	return out, nil
}

// IsIrmEnabled reports whether req.Account is an IRM markets may be created with.
func (r *BlueReader) IsIrmEnabled(ctx context.Context, opts *bind.CallOptions, req *BlueAccountRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("morpho: isIrmEnabled: %w", err)
	}

	calldata, err := EncodeBlueIsIrmEnabled(req.Account)
	if err != nil {
		return false, fmt.Errorf("morpho: isIrmEnabled: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("morpho: isIrmEnabled: %w", MapRevertError(err))
	}

	out, err := DecodeBlueIsIrmEnabled(data)
	if err != nil {
		return false, fmt.Errorf("morpho: isIrmEnabled: %w", err)
	}

	return out, nil
}

// IsLltvEnabled reports whether req.Lltv is an LLTV markets may be created with.
func (r *BlueReader) IsLltvEnabled(ctx context.Context, opts *bind.CallOptions, req *BlueLltvRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("morpho: isLltvEnabled: %w", err)
	}

	calldata, err := EncodeBlueIsLltvEnabled(req.Lltv)
	if err != nil {
		return false, fmt.Errorf("morpho: isLltvEnabled: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("morpho: isLltvEnabled: %w", MapRevertError(err))
	}

	out, err := DecodeBlueIsLltvEnabled(data)
	if err != nil {
		return false, fmt.Errorf("morpho: isLltvEnabled: %w", err)
	}

	return out, nil
}

// IsAuthorized reports whether req.Authorized may manage req.Authorizer's positions.
func (r *BlueReader) IsAuthorized(ctx context.Context, opts *bind.CallOptions, req *BlueIsAuthorizedRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("morpho: isAuthorized: %w", err)
	}

	calldata, err := EncodeBlueIsAuthorized(req.Authorizer, req.Authorized)
	if err != nil {
		return false, fmt.Errorf("morpho: isAuthorized: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("morpho: isAuthorized: %w", MapRevertError(err))
	}

	out, err := DecodeBlueIsAuthorized(data)
	if err != nil {
		return false, fmt.Errorf("morpho: isAuthorized: %w", err)
	}

	return out, nil
}

// GetNonce returns the next setAuthorizationWithSig nonce of req.Account.
func (r *BlueReader) GetNonce(ctx context.Context, opts *bind.CallOptions, req *BlueAccountRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: nonce: %w", err)
	}

	calldata, err := EncodeBlueNonce(req.Account)
	if err != nil {
		return nil, fmt.Errorf("morpho: nonce: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: nonce: %w", MapRevertError(err))
	}

	out, err := DecodeBlueNonce(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: nonce: %w", err)
	}

	return out, nil
}

// GetMarket returns the stored market state, without interest accrued since its LastUpdate; GetExpectedMarket accrues it.
func (r *BlueReader) GetMarket(ctx context.Context, opts *bind.CallOptions, req *BlueIDRequest) (*Market, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: market: %w", err)
	}

	calldata, err := EncodeBlueMarket(req.ID)
	if err != nil {
		return nil, fmt.Errorf("morpho: market: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: market: %w", MapRevertError(err))
	}

	out, err := DecodeBlueMarket(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: market: %w", err)
	}

	return out, nil
}

// GetPosition returns req.User's shares and collateral in market req.ID.
func (r *BlueReader) GetPosition(ctx context.Context, opts *bind.CallOptions, req *BluePositionRequest) (*Position, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: position: %w", err)
	}

	calldata, err := EncodeBluePosition(req.ID, req.User)
	if err != nil {
		return nil, fmt.Errorf("morpho: position: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: position: %w", MapRevertError(err))
	}

	out, err := DecodeBluePosition(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: position: %w", err)
	}

	return out, nil
}

// GetMarketParams returns the params of market req.ID, all zero when it was never created.
func (r *BlueReader) GetMarketParams(ctx context.Context, opts *bind.CallOptions, req *BlueIDRequest) (*MarketParams, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: idToMarketParams: %w", err)
	}

	calldata, err := EncodeBlueIDToMarketParams(req.ID)
	if err != nil {
		return nil, fmt.Errorf("morpho: idToMarketParams: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: idToMarketParams: %w", MapRevertError(err))
	}

	out, err := DecodeBlueIDToMarketParams(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: idToMarketParams: %w", err)
	}

	return out, nil
}

// GetBorrowRateView returns the IRM's borrow rate per second in WAD for req.Market at the call's block.
func (r *BlueReader) GetBorrowRateView(ctx context.Context, opts *bind.CallOptions, req *BlueBorrowRateRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: borrowRateView: %w", err)
	}

	calldata, err := EncodeIrmBorrowRateView(req.Params, req.Market)
	if err != nil {
		return nil, fmt.Errorf("morpho: borrowRateView: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: borrowRateView: %w", MapRevertError(err))
	}

	out, err := DecodeIrmBorrowRateView(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: borrowRateView: %w", err)
	}

	return out, nil
}

// GetRateAtTarget returns AdaptiveCurveIrm's stored rate per second at target utilization for market req.ID.
func (r *BlueReader) GetRateAtTarget(ctx context.Context, opts *bind.CallOptions, req *BlueIDRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: rateAtTarget: %w", err)
	}

	calldata, err := EncodeIrmRateAtTarget(req.ID)
	if err != nil {
		return nil, fmt.Errorf("morpho: rateAtTarget: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: rateAtTarget: %w", MapRevertError(err))
	}

	out, err := DecodeIrmRateAtTarget(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: rateAtTarget: %w", err)
	}

	return out, nil
}

// GetOraclePrice returns req.Contract's oracle price: one collateral unit in loan units, scaled by 1e36.
func (r *BlueReader) GetOraclePrice(ctx context.Context, opts *bind.CallOptions, req *BlueRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: price: %w", err)
	}

	calldata := EncodeOraclePrice()

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: price: %w", MapRevertError(err))
	}

	out, err := DecodeOraclePrice(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: price: %w", err)
	}

	return out, nil
}

// GetExpectedMarket returns market req.Params with interest accrued to opts' block, as MorphoBalancesLib.expectedMarketBalances does; it pins the market and IRM calls to that block's hash.
func (r *BlueReader) GetExpectedMarket(ctx context.Context, opts *bind.CallOptions, req *BlueMarketRequest) (*Market, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: expectedMarket: %w", err)
	}

	id, err := req.Params.ID()
	if err != nil {
		return nil, fmt.Errorf("morpho: expectedMarket: %w", err)
	}

	tag := rpc.BlockTagLatest
	if opts != nil && opts.Block != "" {
		tag = opts.Block
	}
	var head core.Block
	lookup := rpc.ETHGetBlockByNumber("block", tag, false, &head)
	if ops.IsHexBytes(tag, types.HashLength) {
		lookup = rpc.ETHGetBlockByHash("block", tag, false, &head)
	}
	if err := r.c.Call(ctx, lookup); err != nil {
		return nil, fmt.Errorf("morpho: expectedMarket: %w", err)
	}
	if head.Hash == nil {
		return nil, fmt.Errorf("morpho: expectedMarket: block %s has no hash", tag)
	}

	pinned := opts.Clone().WithBlock(head.Hash.String())
	market, err := r.GetMarket(ctx, pinned, NewBlueIDRequest(req.Contract, id))
	if err != nil {
		return nil, fmt.Errorf("morpho: expectedMarket: %w", err)
	}

	rate := new(big.Int)
	if market.TotalBorrowAssets.Sign() != 0 && !req.Params.Irm.IsZero() && ops.BigFromUint(head.Timestamp).Cmp(market.LastUpdate) > 0 {
		rate, err = r.GetBorrowRateView(ctx, pinned, NewBlueBorrowRateRequest(req.Params.Irm, req.Params, market))
		if err != nil {
			return nil, fmt.Errorf("morpho: expectedMarket: %w", err)
		}
	}

	accrued, err := market.Accrue(rate, head.Timestamp)
	if err != nil {
		return nil, fmt.Errorf("morpho: expectedMarket: %w", err)
	}

	return accrued, nil
}

// CallSupply simulates supply as opts.From, which pays the loan tokens, and returns the assets and shares supplied.
func (r *BlueReader) CallSupply(ctx context.Context, opts *bind.CallOptions, req *BlueSupplyRequest) (*AssetsShares, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: callSupply: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("morpho: callSupply: %w: opts.From is unset, and Morpho Blue would pull the assets from the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: callSupply: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBlueSupply(req.Params, req.Assets, req.Shares, req.OnBehalf)
	if err != nil {
		return nil, fmt.Errorf("morpho: callSupply: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: callSupply: %w", MapRevertError(err))
	}

	out, err := DecodeBlueAssetsShares(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: callSupply: %w", err)
	}

	return out, nil
}

// CallWithdraw simulates withdraw as opts.From, which must be req.OnBehalf or authorized by it, and returns the assets and shares withdrawn.
func (r *BlueReader) CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *BlueWithdrawRequest) (*AssetsShares, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: callWithdraw: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("morpho: callWithdraw: %w: opts.From is unset, and Morpho Blue would check the authorization of the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: callWithdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBlueWithdraw(req.Params, req.Assets, req.Shares, req.OnBehalf, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("morpho: callWithdraw: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: callWithdraw: %w", MapRevertError(err))
	}

	out, err := DecodeBlueAssetsShares(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: callWithdraw: %w", err)
	}

	return out, nil
}

// CallBorrow simulates borrow as opts.From, which must be req.OnBehalf or authorized by it, and returns the assets and shares borrowed.
func (r *BlueReader) CallBorrow(ctx context.Context, opts *bind.CallOptions, req *BlueWithdrawRequest) (*AssetsShares, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: callBorrow: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("morpho: callBorrow: %w: opts.From is unset, and Morpho Blue would check the authorization of the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: callBorrow: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBlueBorrow(req.Params, req.Assets, req.Shares, req.OnBehalf, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("morpho: callBorrow: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: callBorrow: %w", MapRevertError(err))
	}

	out, err := DecodeBlueAssetsShares(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: callBorrow: %w", err)
	}

	return out, nil
}

// CallRepay simulates repay as opts.From, which pays the loan tokens, and returns the assets and shares repaid.
func (r *BlueReader) CallRepay(ctx context.Context, opts *bind.CallOptions, req *BlueSupplyRequest) (*AssetsShares, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: callRepay: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("morpho: callRepay: %w: opts.From is unset, and Morpho Blue would pull the assets from the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: callRepay: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBlueRepay(req.Params, req.Assets, req.Shares, req.OnBehalf)
	if err != nil {
		return nil, fmt.Errorf("morpho: callRepay: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: callRepay: %w", MapRevertError(err))
	}

	out, err := DecodeBlueAssetsShares(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: callRepay: %w", err)
	}

	return out, nil
}

// CallSupplyCollateral simulates supplyCollateral as opts.From, which pays the collateral, and returns nil when it would succeed.
func (r *BlueReader) CallSupplyCollateral(ctx context.Context, opts *bind.CallOptions, req *BlueSupplyCollateralRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("morpho: callSupplyCollateral: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("morpho: callSupplyCollateral: %w: opts.From is unset, and Morpho Blue would pull the collateral from the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("morpho: callSupplyCollateral: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBlueSupplyCollateral(req.Params, req.Assets, req.OnBehalf)
	if err != nil {
		return fmt.Errorf("morpho: callSupplyCollateral: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("morpho: callSupplyCollateral: %w", MapRevertError(err))
	}

	return nil
}

// CallWithdrawCollateral simulates withdrawCollateral as opts.From, which must be req.OnBehalf or authorized by it, and returns nil when it would succeed, so the position stays healthy.
func (r *BlueReader) CallWithdrawCollateral(ctx context.Context, opts *bind.CallOptions, req *BlueWithdrawCollateralRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("morpho: callWithdrawCollateral: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("morpho: callWithdrawCollateral: %w: opts.From is unset, and Morpho Blue would check the authorization of the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("morpho: callWithdrawCollateral: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBlueWithdrawCollateral(req.Params, req.Assets, req.OnBehalf, req.Receiver)
	if err != nil {
		return fmt.Errorf("morpho: callWithdrawCollateral: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("morpho: callWithdrawCollateral: %w", MapRevertError(err))
	}

	return nil
}
