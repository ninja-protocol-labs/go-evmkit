package umbrella

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IUmbrellaReader = (*UmbrellaReader)(nil)

// IUmbrellaReader is the view surface of the Umbrella core, which creates stake tokens and slashes them for reserve deficits.
type IUmbrellaReader interface {
	Pool(ctx context.Context, opts *bind.CallOptions, req *UmbrellaRequest) (*types.Address, error)
	PoolAddressesProvider(ctx context.Context, opts *bind.CallOptions, req *UmbrellaRequest) (*types.Address, error)
	SlashedFundsRecipient(ctx context.Context, opts *bind.CallOptions, req *UmbrellaRequest) (*types.Address, error)
	UmbrellaStakeTokenImpl(ctx context.Context, opts *bind.CallOptions, req *UmbrellaRequest) (*types.Address, error)
	GetStkTokens(ctx context.Context, opts *bind.CallOptions, req *UmbrellaRequest) ([]types.Address, error)
	IsUmbrellaStkToken(ctx context.Context, opts *bind.CallOptions, req *UmbrellaStakeTokenRequest) (bool, error)
	GetStakeTokenData(ctx context.Context, opts *bind.CallOptions, req *UmbrellaStakeTokenRequest) (*StakeTokenData, error)
	LatestUnderlyingAnswer(ctx context.Context, opts *bind.CallOptions, req *UmbrellaStakeTokenRequest) (*big.Int, error)
	GetReserveSlashingConfig(ctx context.Context, opts *bind.CallOptions, req *ReserveSlashingConfigRequest) (*SlashingConfig, error)
	GetReserveSlashingConfigs(ctx context.Context, opts *bind.CallOptions, req *ReserveRequest) ([]SlashingConfig, error)
	IsReserveSlashable(ctx context.Context, opts *bind.CallOptions, req *ReserveRequest) (*ReserveSlashable, error)
	GetDeficitOffset(ctx context.Context, opts *bind.CallOptions, req *ReserveRequest) (*big.Int, error)
	GetPendingDeficit(ctx context.Context, opts *bind.CallOptions, req *ReserveRequest) (*big.Int, error)
	TokenForDeficitCoverage(ctx context.Context, opts *bind.CallOptions, req *ReserveRequest) (*types.Address, error)
}

// UmbrellaReader implements IUmbrellaReader over a Client.
type UmbrellaReader struct {
	c rpc.Client
}

// NewUmbrellaReader returns an UmbrellaReader calling contracts via c.
func NewUmbrellaReader(c rpc.Client) *UmbrellaReader {
	return &UmbrellaReader{
		c: c,
	}
}

// Pool returns the Aave V3 pool whose deficits Umbrella covers.
func (r *UmbrellaReader) Pool(ctx context.Context, opts *bind.CallOptions, req *UmbrellaRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: pool: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePool())
	if err != nil {
		return nil, fmt.Errorf("umbrella: pool: %w", MapRevertError(err))
	}

	out, err := DecodePool(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: pool: %w", err)
	}

	return out, nil
}

// PoolAddressesProvider returns the pool's addresses provider.
func (r *UmbrellaReader) PoolAddressesProvider(ctx context.Context, opts *bind.CallOptions, req *UmbrellaRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: poolAddressesProvider: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePoolAddressesProvider())
	if err != nil {
		return nil, fmt.Errorf("umbrella: poolAddressesProvider: %w", MapRevertError(err))
	}

	out, err := DecodePoolAddressesProvider(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: poolAddressesProvider: %w", err)
	}

	return out, nil
}

// SlashedFundsRecipient returns where slashed assets are sent.
func (r *UmbrellaReader) SlashedFundsRecipient(ctx context.Context, opts *bind.CallOptions, req *UmbrellaRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: slashedFundsRecipient: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeSlashedFundsRecipient())
	if err != nil {
		return nil, fmt.Errorf("umbrella: slashedFundsRecipient: %w", MapRevertError(err))
	}

	out, err := DecodeSlashedFundsRecipient(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: slashedFundsRecipient: %w", err)
	}

	return out, nil
}

// UmbrellaStakeTokenImpl returns the implementation behind every stake token proxy.
func (r *UmbrellaReader) UmbrellaStakeTokenImpl(ctx context.Context, opts *bind.CallOptions, req *UmbrellaRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: umbrellaStakeTokenImpl: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeUmbrellaStakeTokenImpl())
	if err != nil {
		return nil, fmt.Errorf("umbrella: umbrellaStakeTokenImpl: %w", MapRevertError(err))
	}

	out, err := DecodeUmbrellaStakeTokenImpl(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: umbrellaStakeTokenImpl: %w", err)
	}

	return out, nil
}

// GetStkTokens returns every stake token Umbrella created.
func (r *UmbrellaReader) GetStkTokens(ctx context.Context, opts *bind.CallOptions, req *UmbrellaRequest) ([]types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: getStkTokens: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetStkTokens())
	if err != nil {
		return nil, fmt.Errorf("umbrella: getStkTokens: %w", MapRevertError(err))
	}

	out, err := DecodeGetStkTokens(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getStkTokens: %w", err)
	}

	return out, nil
}

// IsUmbrellaStkToken reports whether Umbrella created req.StakeToken.
func (r *UmbrellaReader) IsUmbrellaStkToken(ctx context.Context, opts *bind.CallOptions, req *UmbrellaStakeTokenRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("umbrella: isUmbrellaStkToken: %w", err)
	}

	calldata, err := EncodeIsUmbrellaStkToken(req.StakeToken)
	if err != nil {
		return false, fmt.Errorf("umbrella: isUmbrellaStkToken: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("umbrella: isUmbrellaStkToken: %w", MapRevertError(err))
	}

	out, err := DecodeIsUmbrellaStkToken(data)
	if err != nil {
		return false, fmt.Errorf("umbrella: isUmbrellaStkToken: %w", err)
	}

	return out, nil
}

// GetStakeTokenData returns req.StakeToken's oracle and the reserve it covers.
func (r *UmbrellaReader) GetStakeTokenData(ctx context.Context, opts *bind.CallOptions, req *UmbrellaStakeTokenRequest) (*StakeTokenData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: getStakeTokenData: %w", err)
	}

	calldata, err := EncodeGetStakeTokenData(req.StakeToken)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getStakeTokenData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getStakeTokenData: %w", MapRevertError(err))
	}

	out, err := DecodeGetStakeTokenData(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getStakeTokenData: %w", err)
	}

	return out, nil
}

// LatestUnderlyingAnswer returns the USD price with 8 decimals of req.StakeToken's asset.
func (r *UmbrellaReader) LatestUnderlyingAnswer(ctx context.Context, opts *bind.CallOptions, req *UmbrellaStakeTokenRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: latestUnderlyingAnswer: %w", err)
	}

	calldata, err := EncodeLatestUnderlyingAnswer(req.StakeToken)
	if err != nil {
		return nil, fmt.Errorf("umbrella: latestUnderlyingAnswer: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: latestUnderlyingAnswer: %w", MapRevertError(err))
	}

	out, err := DecodeLatestUnderlyingAnswer(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: latestUnderlyingAnswer: %w", err)
	}

	return out, nil
}

// GetReserveSlashingConfig returns how req.StakeToken covers req.Reserve.
func (r *UmbrellaReader) GetReserveSlashingConfig(ctx context.Context, opts *bind.CallOptions, req *ReserveSlashingConfigRequest) (*SlashingConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: getReserveSlashingConfig: %w", err)
	}

	calldata, err := EncodeGetReserveSlashingConfig(req.Reserve, req.StakeToken)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getReserveSlashingConfig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getReserveSlashingConfig: %w", MapRevertError(err))
	}

	out, err := DecodeGetReserveSlashingConfig(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getReserveSlashingConfig: %w", err)
	}

	return out, nil
}

// GetReserveSlashingConfigs returns every stake token covering req.Reserve.
func (r *UmbrellaReader) GetReserveSlashingConfigs(ctx context.Context, opts *bind.CallOptions, req *ReserveRequest) ([]SlashingConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: getReserveSlashingConfigs: %w", err)
	}

	calldata, err := EncodeGetReserveSlashingConfigs(req.Reserve)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getReserveSlashingConfigs: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getReserveSlashingConfigs: %w", MapRevertError(err))
	}

	out, err := DecodeGetReserveSlashingConfigs(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getReserveSlashingConfigs: %w", err)
	}

	return out, nil
}

// IsReserveSlashable reports whether req.Reserve has a new deficit its stake tokens could be slashed for.
func (r *UmbrellaReader) IsReserveSlashable(ctx context.Context, opts *bind.CallOptions, req *ReserveRequest) (*ReserveSlashable, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: isReserveSlashable: %w", err)
	}

	calldata, err := EncodeIsReserveSlashable(req.Reserve)
	if err != nil {
		return nil, fmt.Errorf("umbrella: isReserveSlashable: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: isReserveSlashable: %w", MapRevertError(err))
	}

	out, err := DecodeIsReserveSlashable(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: isReserveSlashable: %w", err)
	}

	return out, nil
}

// GetDeficitOffset returns the part of req.Reserve's deficit stake tokens never cover.
func (r *UmbrellaReader) GetDeficitOffset(ctx context.Context, opts *bind.CallOptions, req *ReserveRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: getDeficitOffset: %w", err)
	}

	calldata, err := EncodeGetDeficitOffset(req.Reserve)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getDeficitOffset: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getDeficitOffset: %w", MapRevertError(err))
	}

	out, err := DecodeGetDeficitOffset(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getDeficitOffset: %w", err)
	}

	return out, nil
}

// GetPendingDeficit returns slashed funds not yet used for req.Reserve's deficit.
func (r *UmbrellaReader) GetPendingDeficit(ctx context.Context, opts *bind.CallOptions, req *ReserveRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: getPendingDeficit: %w", err)
	}

	calldata, err := EncodeGetPendingDeficit(req.Reserve)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getPendingDeficit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getPendingDeficit: %w", MapRevertError(err))
	}

	out, err := DecodeGetPendingDeficit(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getPendingDeficit: %w", err)
	}

	return out, nil
}

// TokenForDeficitCoverage returns the token that covers req.Reserve's deficit.
func (r *UmbrellaReader) TokenForDeficitCoverage(ctx context.Context, opts *bind.CallOptions, req *ReserveRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: tokenForDeficitCoverage: %w", err)
	}

	calldata, err := EncodeTokenForDeficitCoverage(req.Reserve)
	if err != nil {
		return nil, fmt.Errorf("umbrella: tokenForDeficitCoverage: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: tokenForDeficitCoverage: %w", MapRevertError(err))
	}

	out, err := DecodeTokenForDeficitCoverage(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: tokenForDeficitCoverage: %w", err)
	}

	return out, nil
}
