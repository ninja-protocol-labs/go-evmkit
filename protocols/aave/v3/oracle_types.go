package v3

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// OracleRequest is the input of Oracle's parameterless getters on Contract.
type OracleRequest struct {
	Contract *types.Address
}

func NewOracleRequest(contract *types.Address) *OracleRequest {
	return &OracleRequest{
		Contract: contract,
	}
}

func (r *OracleRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// OracleAssetRequest is the input of Oracle's per-asset getters for Asset on Contract.
type OracleAssetRequest struct {
	Contract *types.Address
	Asset    *types.Address
}

func NewOracleAssetRequest(contract, asset *types.Address) *OracleAssetRequest {
	return &OracleAssetRequest{
		Contract: contract,
		Asset:    asset,
	}
}

func (r *OracleAssetRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GetAssetsPricesRequest is getAssetsPrices(assets)'s input on Contract, where an empty Assets asks for no prices.
type GetAssetsPricesRequest struct {
	Contract *types.Address
	Assets   []*types.Address
}

func NewGetAssetsPricesRequest(contract *types.Address, assets []*types.Address) *GetAssetsPricesRequest {
	return &GetAssetsPricesRequest{
		Contract: contract,
		Assets:   assets,
	}
}

func (r *GetAssetsPricesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	for i, asset := range r.Assets {
		if asset == nil {
			return fmt.Errorf("%w: assets[%d] is nil", bind.ErrInvalidRequest, i)
		}
	}

	return nil
}
