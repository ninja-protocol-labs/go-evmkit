package v3

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ATokenRequest is the input of an aToken's parameterless getters on Contract.
type ATokenRequest struct {
	Contract *types.Address
}

func NewATokenRequest(contract *types.Address) *ATokenRequest {
	return &ATokenRequest{
		Contract: contract,
	}
}

func (r *ATokenRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ATokenUserRequest is the input of an aToken's per-user getters for User on Contract.
type ATokenUserRequest struct {
	Contract *types.Address
	User     *types.Address
}

func NewATokenUserRequest(contract, user *types.Address) *ATokenUserRequest {
	return &ATokenUserRequest{
		Contract: contract,
		User:     user,
	}
}

func (r *ATokenUserRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ScaledUserBalanceAndSupply is getScaledUserBalanceAndSupply's result.
type ScaledUserBalanceAndSupply struct {
	ScaledBalance     *big.Int
	ScaledTotalSupply *big.Int
}

func NewScaledUserBalanceAndSupply(scaledBalance, scaledTotalSupply *big.Int) *ScaledUserBalanceAndSupply {
	return &ScaledUserBalanceAndSupply{
		ScaledBalance:     scaledBalance,
		ScaledTotalSupply: scaledTotalSupply,
	}
}

// BalanceTransferEvent mirrors IAToken's BalanceTransfer event, where Value is the scaled amount and Index the liquidity index.
type BalanceTransferEvent struct {
	Contract *types.Address
	From     *types.Address
	To       *types.Address
	Value    *big.Int
	Index    *big.Int
}

func NewBalanceTransferEvent(contract, from, to *types.Address, value, index *big.Int) *BalanceTransferEvent {
	return &BalanceTransferEvent{
		Contract: contract,
		From:     from,
		To:       to,
		Value:    value,
		Index:    index,
	}
}

// ScaledMintEvent mirrors IScaledBalanceToken's Mint event, where Value is the net balance increase, so a burn smaller than BalanceIncrease also emits Mint.
type ScaledMintEvent struct {
	Contract        *types.Address
	Caller          *types.Address
	OnBehalfOf      *types.Address
	Value           *big.Int
	BalanceIncrease *big.Int
	Index           *big.Int
}

func NewScaledMintEvent(contract, caller, onBehalfOf *types.Address, value, balanceIncrease, index *big.Int) *ScaledMintEvent {
	return &ScaledMintEvent{
		Contract:        contract,
		Caller:          caller,
		OnBehalfOf:      onBehalfOf,
		Value:           value,
		BalanceIncrease: balanceIncrease,
		Index:           index,
	}
}

// ScaledBurnEvent mirrors IScaledBalanceToken's Burn event, where Value is the net balance decrease after crediting BalanceIncrease, the accrued interest.
type ScaledBurnEvent struct {
	Contract        *types.Address
	From            *types.Address
	Target          *types.Address
	Value           *big.Int
	BalanceIncrease *big.Int
	Index           *big.Int
}

func NewScaledBurnEvent(contract, from, target *types.Address, value, balanceIncrease, index *big.Int) *ScaledBurnEvent {
	return &ScaledBurnEvent{
		Contract:        contract,
		From:            from,
		Target:          target,
		Value:           value,
		BalanceIncrease: balanceIncrease,
		Index:           index,
	}
}
