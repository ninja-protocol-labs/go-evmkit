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
