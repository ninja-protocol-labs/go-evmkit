package gsm

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// RegistryRequest targets a GsmRegistry view without arguments on Contract.
type RegistryRequest struct {
	Contract *types.Address
}

func NewRegistryRequest(contract *types.Address) *RegistryRequest {
	return &RegistryRequest{
		Contract: contract,
	}
}

func (r *RegistryRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GsmAtIndexRequest is getGsmAtIndex(index)'s input on Contract.
type GsmAtIndexRequest struct {
	Contract *types.Address
	Index    *big.Int
}

func NewGsmAtIndexRequest(contract *types.Address, index *big.Int) *GsmAtIndexRequest {
	return &GsmAtIndexRequest{
		Contract: contract,
		Index:    index,
	}
}

func (r *GsmAtIndexRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Index == nil {
		return fmt.Errorf("%w: index is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Index, 256) {
		return fmt.Errorf("%w: index is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}
