package v3

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IProtocolDataProviderReader = (*ProtocolDataProviderReader)(nil)

// IProtocolDataProviderReader is the read surface of IProtocolDataProvider.
type IProtocolDataProviderReader interface {
	GetAddressesProvider(ctx context.Context, opts *bind.CallOptions, req *DataProviderRequest) (*types.Address, error)
	GetPool(ctx context.Context, opts *bind.CallOptions, req *DataProviderRequest) (*types.Address, error)
	GetAllReservesTokens(ctx context.Context, opts *bind.CallOptions, req *DataProviderRequest) ([]TokenData, error)
	GetAllATokens(ctx context.Context, opts *bind.CallOptions, req *DataProviderRequest) ([]TokenData, error)
	GetReserveConfigurationData(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*ReserveConfigurationData, error)
	GetReserveCaps(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*ReserveCaps, error)
	GetPaused(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (bool, error)
	GetSiloedBorrowing(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (bool, error)
	GetLiquidationProtocolFee(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*big.Int, error)
	GetUnbackedMintCap(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*big.Int, error)
	GetDebtCeiling(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*big.Int, error)
	GetDebtCeilingDecimals(ctx context.Context, opts *bind.CallOptions, req *DataProviderRequest) (*big.Int, error)
	GetReserveData(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*ProtocolReserveData, error)
	GetATokenTotalSupply(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*big.Int, error)
	GetTotalDebt(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*big.Int, error)
	GetUserReserveData(ctx context.Context, opts *bind.CallOptions, req *GetUserReserveDataRequest) (*UserReserveData, error)
	GetReserveTokensAddresses(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*ReserveTokensAddresses, error)
	GetInterestRateStrategyAddress(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*types.Address, error)
	GetFlashLoanEnabled(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (bool, error)
	GetIsVirtualAccActive(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (bool, error)
	GetVirtualUnderlyingBalance(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*big.Int, error)
	GetReserveDeficit(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*big.Int, error)
}

// ProtocolDataProviderReader implements IProtocolDataProviderReader over a Client.
type ProtocolDataProviderReader struct {
	c rpc.Client
}

// NewProtocolDataProviderReader returns a ProtocolDataProviderReader calling contracts via c.
func NewProtocolDataProviderReader(c rpc.Client) *ProtocolDataProviderReader {
	return &ProtocolDataProviderReader{
		c: c,
	}
}

// GetAddressesProvider returns the PoolAddressesProvider req.Contract serves.
func (r *ProtocolDataProviderReader) GetAddressesProvider(ctx context.Context, opts *bind.CallOptions, req *DataProviderRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getAddressesProvider: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeAddressesProvider())
	if err != nil {
		return nil, fmt.Errorf("aavev3: getAddressesProvider: %w", MapRevertError(err))
	}

	out, err := DecodeAddressesProvider(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getAddressesProvider: %w", err)
	}

	return out, nil
}

// GetPool returns the Pool req.Contract reads from.
func (r *ProtocolDataProviderReader) GetPool(ctx context.Context, opts *bind.CallOptions, req *DataProviderRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getPool: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeProtocolPool())
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPool: %w", MapRevertError(err))
	}

	out, err := DecodeProtocolPool(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getPool: %w", err)
	}

	return out, nil
}

// GetAllReservesTokens returns every listed underlying with its symbol, in getReservesList order.
func (r *ProtocolDataProviderReader) GetAllReservesTokens(ctx context.Context, opts *bind.CallOptions, req *DataProviderRequest) ([]TokenData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getAllReservesTokens: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetAllReservesTokens())
	if err != nil {
		return nil, fmt.Errorf("aavev3: getAllReservesTokens: %w", MapRevertError(err))
	}

	out, err := DecodeGetAllReservesTokens(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getAllReservesTokens: %w", err)
	}

	return out, nil
}

// GetAllATokens returns every listed reserve's aToken with its symbol, in getReservesList order.
func (r *ProtocolDataProviderReader) GetAllATokens(ctx context.Context, opts *bind.CallOptions, req *DataProviderRequest) ([]TokenData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getAllATokens: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetAllATokens())
	if err != nil {
		return nil, fmt.Errorf("aavev3: getAllATokens: %w", MapRevertError(err))
	}

	out, err := DecodeGetAllATokens(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getAllATokens: %w", err)
	}

	return out, nil
}

// GetReserveConfigurationData returns req.Asset's risk parameters and flags.
func (r *ProtocolDataProviderReader) GetReserveConfigurationData(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*ReserveConfigurationData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getReserveConfigurationData: %w", err)
	}

	calldata, err := EncodeGetReserveConfigurationData(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveConfigurationData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveConfigurationData: %w", MapRevertError(err))
	}

	out, err := DecodeGetReserveConfigurationData(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveConfigurationData: %w", err)
	}

	return out, nil
}

// GetReserveCaps returns req.Asset's borrow and supply caps in whole tokens, 0 meaning no cap.
func (r *ProtocolDataProviderReader) GetReserveCaps(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*ReserveCaps, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getReserveCaps: %w", err)
	}

	calldata, err := EncodeGetReserveCaps(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveCaps: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveCaps: %w", MapRevertError(err))
	}

	out, err := DecodeGetReserveCaps(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveCaps: %w", err)
	}

	return out, nil
}

// GetPaused returns whether req.Asset's reserve is paused.
func (r *ProtocolDataProviderReader) GetPaused(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("aavev3: getPaused: %w", err)
	}

	calldata, err := EncodeGetPaused(req.Asset)
	if err != nil {
		return false, fmt.Errorf("aavev3: getPaused: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("aavev3: getPaused: %w", MapRevertError(err))
	}

	out, err := DecodeGetPaused(data)
	if err != nil {
		return false, fmt.Errorf("aavev3: getPaused: %w", err)
	}

	return out, nil
}

// GetSiloedBorrowing returns req.Asset's siloed borrowing flag, which aave-v3-origin 3.7 always returns as false.
func (r *ProtocolDataProviderReader) GetSiloedBorrowing(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("aavev3: getSiloedBorrowing: %w", err)
	}

	calldata, err := EncodeGetSiloedBorrowing(req.Asset)
	if err != nil {
		return false, fmt.Errorf("aavev3: getSiloedBorrowing: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("aavev3: getSiloedBorrowing: %w", MapRevertError(err))
	}

	out, err := DecodeGetSiloedBorrowing(data)
	if err != nil {
		return false, fmt.Errorf("aavev3: getSiloedBorrowing: %w", err)
	}

	return out, nil
}

// GetLiquidationProtocolFee returns req.Asset's liquidation protocol fee in bps.
func (r *ProtocolDataProviderReader) GetLiquidationProtocolFee(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getLiquidationProtocolFee: %w", err)
	}

	calldata, err := EncodeGetLiquidationProtocolFee(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getLiquidationProtocolFee: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getLiquidationProtocolFee: %w", MapRevertError(err))
	}

	out, err := DecodeGetLiquidationProtocolFee(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getLiquidationProtocolFee: %w", err)
	}

	return out, nil
}

// GetUnbackedMintCap returns req.Asset's unbacked mint cap, which aave-v3-origin 3.7 always returns as 0.
func (r *ProtocolDataProviderReader) GetUnbackedMintCap(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getUnbackedMintCap: %w", err)
	}

	calldata, err := EncodeGetUnbackedMintCap(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getUnbackedMintCap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getUnbackedMintCap: %w", MapRevertError(err))
	}

	out, err := DecodeGetUnbackedMintCap(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getUnbackedMintCap: %w", err)
	}

	return out, nil
}

// GetDebtCeiling returns req.Asset's isolation-mode debt ceiling, which aave-v3-origin 3.7 always returns as 0.
func (r *ProtocolDataProviderReader) GetDebtCeiling(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getDebtCeiling: %w", err)
	}

	calldata, err := EncodeGetDebtCeiling(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getDebtCeiling: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getDebtCeiling: %w", MapRevertError(err))
	}

	out, err := DecodeGetDebtCeiling(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getDebtCeiling: %w", err)
	}

	return out, nil
}

// GetDebtCeilingDecimals returns the decimals debt ceilings are expressed in.
func (r *ProtocolDataProviderReader) GetDebtCeilingDecimals(ctx context.Context, opts *bind.CallOptions, req *DataProviderRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getDebtCeilingDecimals: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetDebtCeilingDecimals())
	if err != nil {
		return nil, fmt.Errorf("aavev3: getDebtCeilingDecimals: %w", MapRevertError(err))
	}

	out, err := DecodeGetDebtCeilingDecimals(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getDebtCeilingDecimals: %w", err)
	}

	return out, nil
}

// GetReserveData returns req.Asset's supply, debt, rates and indexes.
func (r *ProtocolDataProviderReader) GetReserveData(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*ProtocolReserveData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getReserveData: %w", err)
	}

	calldata, err := EncodeProtocolGetReserveData(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveData: %w", MapRevertError(err))
	}

	out, err := DecodeProtocolGetReserveData(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveData: %w", err)
	}

	return out, nil
}

// GetATokenTotalSupply returns the total supply of req.Asset's aToken.
func (r *ProtocolDataProviderReader) GetATokenTotalSupply(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getATokenTotalSupply: %w", err)
	}

	calldata, err := EncodeGetATokenTotalSupply(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getATokenTotalSupply: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getATokenTotalSupply: %w", MapRevertError(err))
	}

	out, err := DecodeGetATokenTotalSupply(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getATokenTotalSupply: %w", err)
	}

	return out, nil
}

// GetTotalDebt returns req.Asset's total debt.
func (r *ProtocolDataProviderReader) GetTotalDebt(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getTotalDebt: %w", err)
	}

	calldata, err := EncodeGetTotalDebt(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getTotalDebt: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getTotalDebt: %w", MapRevertError(err))
	}

	out, err := DecodeGetTotalDebt(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getTotalDebt: %w", err)
	}

	return out, nil
}

// GetUserReserveData returns req.User's supply and debt in req.Asset.
func (r *ProtocolDataProviderReader) GetUserReserveData(ctx context.Context, opts *bind.CallOptions, req *GetUserReserveDataRequest) (*UserReserveData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getUserReserveData: %w", err)
	}

	calldata, err := EncodeGetUserReserveData(req.Asset, req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getUserReserveData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getUserReserveData: %w", MapRevertError(err))
	}

	out, err := DecodeGetUserReserveData(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getUserReserveData: %w", err)
	}

	return out, nil
}

// GetReserveTokensAddresses returns req.Asset's aToken and debt tokens.
func (r *ProtocolDataProviderReader) GetReserveTokensAddresses(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*ReserveTokensAddresses, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getReserveTokensAddresses: %w", err)
	}

	calldata, err := EncodeGetReserveTokensAddresses(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveTokensAddresses: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveTokensAddresses: %w", MapRevertError(err))
	}

	out, err := DecodeGetReserveTokensAddresses(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveTokensAddresses: %w", err)
	}

	return out, nil
}

// GetInterestRateStrategyAddress returns the interest rate strategy req.Asset uses.
func (r *ProtocolDataProviderReader) GetInterestRateStrategyAddress(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getInterestRateStrategyAddress: %w", err)
	}

	calldata, err := EncodeGetInterestRateStrategyAddress(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getInterestRateStrategyAddress: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getInterestRateStrategyAddress: %w", MapRevertError(err))
	}

	out, err := DecodeGetInterestRateStrategyAddress(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getInterestRateStrategyAddress: %w", err)
	}

	return out, nil
}

// GetFlashLoanEnabled returns whether req.Asset can be flash borrowed.
func (r *ProtocolDataProviderReader) GetFlashLoanEnabled(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("aavev3: getFlashLoanEnabled: %w", err)
	}

	calldata, err := EncodeGetFlashLoanEnabled(req.Asset)
	if err != nil {
		return false, fmt.Errorf("aavev3: getFlashLoanEnabled: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("aavev3: getFlashLoanEnabled: %w", MapRevertError(err))
	}

	out, err := DecodeGetFlashLoanEnabled(data)
	if err != nil {
		return false, fmt.Errorf("aavev3: getFlashLoanEnabled: %w", err)
	}

	return out, nil
}

// GetIsVirtualAccActive returns whether req.Asset uses virtual accounting, which aave-v3-origin 3.7 always reports as true.
func (r *ProtocolDataProviderReader) GetIsVirtualAccActive(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("aavev3: getIsVirtualAccActive: %w", err)
	}

	calldata, err := EncodeGetIsVirtualAccActive(req.Asset)
	if err != nil {
		return false, fmt.Errorf("aavev3: getIsVirtualAccActive: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("aavev3: getIsVirtualAccActive: %w", MapRevertError(err))
	}

	out, err := DecodeGetIsVirtualAccActive(data)
	if err != nil {
		return false, fmt.Errorf("aavev3: getIsVirtualAccActive: %w", err)
	}

	return out, nil
}

// GetVirtualUnderlyingBalance returns req.Asset's virtual underlying balance.
func (r *ProtocolDataProviderReader) GetVirtualUnderlyingBalance(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getVirtualUnderlyingBalance: %w", err)
	}

	calldata, err := EncodeGetVirtualUnderlyingBalance(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getVirtualUnderlyingBalance: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getVirtualUnderlyingBalance: %w", MapRevertError(err))
	}

	out, err := DecodeGetVirtualUnderlyingBalance(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getVirtualUnderlyingBalance: %w", err)
	}

	return out, nil
}

// GetReserveDeficit returns req.Asset's bad debt not yet covered.
func (r *ProtocolDataProviderReader) GetReserveDeficit(ctx context.Context, opts *bind.CallOptions, req *DataProviderAssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getReserveDeficit: %w", err)
	}

	calldata, err := EncodeGetReserveDeficit(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveDeficit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveDeficit: %w", MapRevertError(err))
	}

	out, err := DecodeGetReserveDeficit(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getReserveDeficit: %w", err)
	}

	return out, nil
}
