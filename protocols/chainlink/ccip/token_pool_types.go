package ccip

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// TokenBucket is RateLimiter.TokenBucket, a pool's rate limiter state for one lane and direction.
type TokenBucket struct {
	Tokens      *big.Int
	LastUpdated uint32
	IsEnabled   bool
	Capacity    *big.Int
	Rate        *big.Int
}

// RateLimiterState is a 2.0 pool's outbound and inbound buckets for one lane and finality mode.
type RateLimiterState struct {
	Outbound TokenBucket
	Inbound  TokenBucket
}

// TokenTransferFeeConfig is IPoolV2.TokenTransferFeeConfig, a 2.0 pool's per-lane transfer fees.
type TokenTransferFeeConfig struct {
	DestGasOverhead            uint32
	DestBytesOverhead          uint32
	FinalityFeeUSDCents        uint32
	FastFinalityFeeUSDCents    uint32
	FinalityTransferFeeBps     uint16
	FastFinalityTransferFeeBps uint16
	IsEnabled                  bool
}

// TokenRequest asks the contract at Contract about Token.
type TokenRequest struct {
	Contract *types.Address
	Token    *types.Address
}

func NewTokenRequest(contract, token *types.Address) *TokenRequest {
	return &TokenRequest{
		Contract: contract,
		Token:    token,
	}
}

func (r *TokenRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Token == nil {
		return fmt.Errorf("%w: token is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// RateLimiterStateRequest reads a 2.0 pool's buckets toward RemoteChainSelector, for fast finality or the default mode.
type RateLimiterStateRequest struct {
	Contract            *types.Address
	RemoteChainSelector uint64
	FastFinality        bool
}

func NewRateLimiterStateRequest(contract *types.Address, remoteChainSelector uint64, fastFinality bool) *RateLimiterStateRequest {
	return &RateLimiterStateRequest{
		Contract:            contract,
		RemoteChainSelector: remoteChainSelector,
		FastFinality:        fastFinality,
	}
}

func (r *RateLimiterStateRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.RemoteChainSelector == 0 {
		return fmt.Errorf("%w: remote chain selector is zero", bind.ErrInvalidRequest)
	}

	return nil
}

// TokenTransferFeeConfigRequest reads a 2.0 pool's fees for sending Token to DestChainSelector at Finality with TokenArgs.
type TokenTransferFeeConfigRequest struct {
	Contract          *types.Address
	Token             *types.Address
	DestChainSelector uint64
	Finality          FinalityConfig
	TokenArgs         []byte
}

func NewTokenTransferFeeConfigRequest(contract, token *types.Address, destChainSelector uint64, finality FinalityConfig, tokenArgs []byte) *TokenTransferFeeConfigRequest {
	return &TokenTransferFeeConfigRequest{
		Contract:          contract,
		Token:             token,
		DestChainSelector: destChainSelector,
		Finality:          finality,
		TokenArgs:         tokenArgs,
	}
}

func (r *TokenTransferFeeConfigRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Token == nil {
		return fmt.Errorf("%w: token is nil", bind.ErrInvalidRequest)
	}

	if r.DestChainSelector == 0 {
		return fmt.Errorf("%w: destination chain selector is zero", bind.ErrInvalidRequest)
	}

	return nil
}
