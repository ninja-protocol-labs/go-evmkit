package v4

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// OracleRequest is the input of an AaveOracle's parameterless getters on Contract.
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

// OracleReserveRequest is the input of an AaveOracle's per-reserve getters for the Spoke reserve ReserveID on Contract.
type OracleReserveRequest struct {
	Contract  *types.Address
	ReserveID *big.Int
}

func NewOracleReserveRequest(contract *types.Address, reserveID *big.Int) *OracleReserveRequest {
	return &OracleReserveRequest{
		Contract:  contract,
		ReserveID: reserveID,
	}
}

func (r *OracleReserveRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// GetReservesPricesRequest is the input of getReservesPrices for the Spoke reserves ReserveIDs on Contract.
type GetReservesPricesRequest struct {
	Contract   *types.Address
	ReserveIDs []*big.Int
}

func NewGetReservesPricesRequest(contract *types.Address, reserveIDs []*big.Int) *GetReservesPricesRequest {
	return &GetReservesPricesRequest{
		Contract:   contract,
		ReserveIDs: reserveIDs,
	}
}

func (r *GetReservesPricesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	for i, id := range r.ReserveIDs {
		if id == nil {
			return fmt.Errorf("%w: reserveIds[%d] is nil", bind.ErrInvalidRequest, i)
		}

		if !ops.IsUint(id, 256) {
			return fmt.Errorf("%w: reserveIds[%d] is out of uint256 range", bind.ErrInvalidRequest, i)
		}
	}

	return nil
}
