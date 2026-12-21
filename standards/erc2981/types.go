package erc2981

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// RoyaltyInfo is royaltyInfo's output, Amount of the sale's unit owed to Receiver, where a zero Receiver means no royalty.
type RoyaltyInfo struct {
	Receiver *types.Address
	Amount   *big.Int
}

// RoyaltyInfoRequest is royaltyInfo(tokenId, salePrice)'s input on Contract.
type RoyaltyInfoRequest struct {
	Contract  *types.Address
	TokenID   *big.Int
	SalePrice *big.Int
}

func NewRoyaltyInfoRequest(contract *types.Address, tokenID, salePrice *big.Int) *RoyaltyInfoRequest {
	return &RoyaltyInfoRequest{
		Contract:  contract,
		TokenID:   tokenID,
		SalePrice: salePrice,
	}
}

func (r *RoyaltyInfoRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.TokenID == nil {
		return fmt.Errorf("%w: token id is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.TokenID, 256) {
		return fmt.Errorf("%w: token id is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.SalePrice == nil {
		return fmt.Errorf("%w: sale price is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.SalePrice, 256) {
		return fmt.Errorf("%w: sale price is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}
