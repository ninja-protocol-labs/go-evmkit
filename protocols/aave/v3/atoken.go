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

// IAToken mirrors IAToken's user surface: ERC-20 and permit through erc2612, plus the scaled balance getters.
type IAToken interface {
	erc2612.IERC2612

	UnderlyingAssetAddress(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error)
	ReserveTreasuryAddress(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error)
	Pool(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error)
	GetIncentivesController(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error)
	ScaledBalanceOf(ctx context.Context, opts *bind.CallOptions, req *ATokenUserRequest) (*big.Int, error)
	GetScaledUserBalanceAndSupply(ctx context.Context, opts *bind.CallOptions, req *ATokenUserRequest) (*ScaledUserBalanceAndSupply, error)
	ScaledTotalSupply(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*big.Int, error)
	GetPreviousIndex(ctx context.Context, opts *bind.CallOptions, req *ATokenUserRequest) (*big.Int, error)
}

var _ IAToken = (*AToken)(nil)

// AToken calls any Aave V3 aToken over a Client; its permit domain is the token name, version "1", the chain and the aToken.
type AToken struct {
	*erc2612.ERC2612

	c rpc.Client
}

// NewAToken returns an AToken calling contracts via cli.
func NewAToken(cli rpc.Client) *AToken {
	return &AToken{
		ERC2612: erc2612.New(cli),
		c:       cli,
	}
}

// UnderlyingAssetAddress returns the underlying asset of the aToken at req.Contract.
func (t *AToken) UnderlyingAssetAddress(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error) {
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

// ReserveTreasuryAddress returns the treasury of the aToken at req.Contract.
func (t *AToken) ReserveTreasuryAddress(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: reserveTreasuryAddress: %w", err)
	}

	data, err := bind.Call(ctx, t.c, opts, req.Contract, EncodeReserveTreasuryAddress())
	if err != nil {
		return nil, fmt.Errorf("aavev3: reserveTreasuryAddress: %w", MapRevertError(err))
	}

	out, err := DecodeReserveTreasuryAddress(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: reserveTreasuryAddress: %w", err)
	}

	return out, nil
}

// Pool returns the Pool the aToken at req.Contract belongs to.
func (t *AToken) Pool(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error) {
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
func (t *AToken) GetIncentivesController(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*types.Address, error) {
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

// ScaledBalanceOf returns req.User's scaled balance; BalanceOf is it times the reserve's normalized income, rounded down.
func (t *AToken) ScaledBalanceOf(ctx context.Context, opts *bind.CallOptions, req *ATokenUserRequest) (*big.Int, error) {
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

// GetScaledUserBalanceAndSupply returns req.User's scaled balance and the scaled total supply in one call.
func (t *AToken) GetScaledUserBalanceAndSupply(ctx context.Context, opts *bind.CallOptions, req *ATokenUserRequest) (*ScaledUserBalanceAndSupply, error) {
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

// ScaledTotalSupply returns the scaled total supply of req.Contract.
func (t *AToken) ScaledTotalSupply(ctx context.Context, opts *bind.CallOptions, req *ATokenRequest) (*big.Int, error) {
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

// GetPreviousIndex returns the liquidity index at req.User's last balance update, in RAY.
func (t *AToken) GetPreviousIndex(ctx context.Context, opts *bind.CallOptions, req *ATokenUserRequest) (*big.Int, error) {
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
