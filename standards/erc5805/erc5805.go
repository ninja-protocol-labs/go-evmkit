// Package erc5805 is a client for ERC-5805 voting tokens with delegation, mirroring IERC5805.sol (IVotes plus IERC6372); the clock is promoted
// from an embedded *erc6372.ERC6372, and Delegation signs the EIP-712 message delegateBySig takes.
package erc5805

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc6372"
)

// IERC5805 mirrors IERC5805.sol, embedding erc6372 since ERC-5805 requires ERC-6372; GetPastTotalSupply comes from OpenZeppelin's IVotes.
type IERC5805 interface {
	erc6372.IERC6372

	GetVotes(ctx context.Context, opts *bind.CallOptions, req *GetVotesRequest) (*big.Int, error)
	GetPastVotes(ctx context.Context, opts *bind.CallOptions, req *GetPastVotesRequest) (*big.Int, error)
	GetPastTotalSupply(ctx context.Context, opts *bind.CallOptions, req *GetPastTotalSupplyRequest) (*big.Int, error)
	Delegates(ctx context.Context, opts *bind.CallOptions, req *DelegatesRequest) (*types.Address, error)
	Nonces(ctx context.Context, opts *bind.CallOptions, req *NoncesRequest) (*big.Int, error)
	CallDelegate(ctx context.Context, opts *bind.CallOptions, req *DelegateRequest) error
	CallDelegateBySig(ctx context.Context, opts *bind.CallOptions, req *DelegateBySigRequest) error

	Delegate(ctx context.Context, opts *bind.TransactOptions, req *DelegateRequest) (core.Transaction, *types.Hash, error)
	DelegateBySig(ctx context.Context, opts *bind.TransactOptions, req *DelegateBySigRequest) (core.Transaction, *types.Hash, error)
}

var _ IERC5805 = (*ERC5805)(nil)

// ERC5805 calls any ERC-5805 contract over a Client; Clock and ClockMode are promoted from the embedded *erc6372.ERC6372.
type ERC5805 struct {
	*erc6372.ERC6372

	c rpc.Client
}

// New returns an ERC5805 calling contracts via cli.
func New(cli rpc.Client) *ERC5805 {
	return &ERC5805{
		ERC6372: erc6372.New(cli),
		c:       cli,
	}
}

// GetVotes returns req.Account's current votes on req.Contract.
func (e *ERC5805) GetVotes(ctx context.Context, opts *bind.CallOptions, req *GetVotesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc5805: getVotes: %w", err)
	}

	calldata, err := EncodeGetVotes(req.Account)
	if err != nil {
		return nil, fmt.Errorf("erc5805: getVotes: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc5805: getVotes: %w", MapRevertError(err))
	}

	out, err := DecodeGetVotes(data)
	if err != nil {
		return nil, fmt.Errorf("erc5805: getVotes: %w", err)
	}

	return out, nil
}

// GetPastVotes returns req.Account's votes at the end of req.Timepoint; a timepoint not before Clock reverts with ErrFutureLookup.
func (e *ERC5805) GetPastVotes(ctx context.Context, opts *bind.CallOptions, req *GetPastVotesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc5805: getPastVotes: %w", err)
	}

	calldata, err := EncodeGetPastVotes(req.Account, req.Timepoint)
	if err != nil {
		return nil, fmt.Errorf("erc5805: getPastVotes: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc5805: getPastVotes: %w", MapRevertError(err))
	}

	out, err := DecodeGetPastVotes(data)
	if err != nil {
		return nil, fmt.Errorf("erc5805: getPastVotes: %w", err)
	}

	return out, nil
}

// GetPastTotalSupply returns the total votable supply at the end of req.Timepoint, delegated or not; a timepoint not before Clock reverts with ErrFutureLookup.
func (e *ERC5805) GetPastTotalSupply(ctx context.Context, opts *bind.CallOptions, req *GetPastTotalSupplyRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc5805: getPastTotalSupply: %w", err)
	}

	calldata, err := EncodeGetPastTotalSupply(req.Timepoint)
	if err != nil {
		return nil, fmt.Errorf("erc5805: getPastTotalSupply: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc5805: getPastTotalSupply: %w", MapRevertError(err))
	}

	out, err := DecodeGetPastTotalSupply(data)
	if err != nil {
		return nil, fmt.Errorf("erc5805: getPastTotalSupply: %w", err)
	}

	return out, nil
}

// Delegates returns req.Account's delegate on req.Contract, the zero address if it never delegated.
func (e *ERC5805) Delegates(ctx context.Context, opts *bind.CallOptions, req *DelegatesRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc5805: delegates: %w", err)
	}

	calldata, err := EncodeDelegates(req.Account)
	if err != nil {
		return nil, fmt.Errorf("erc5805: delegates: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc5805: delegates: %w", MapRevertError(err))
	}

	out, err := DecodeDelegates(data)
	if err != nil {
		return nil, fmt.Errorf("erc5805: delegates: %w", err)
	}

	return out, nil
}

// Nonces returns req.Owner's next delegateBySig nonce on req.Contract.
func (e *ERC5805) Nonces(ctx context.Context, opts *bind.CallOptions, req *NoncesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc5805: nonces: %w", err)
	}

	calldata, err := EncodeNonces(req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc5805: nonces: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc5805: nonces: %w", MapRevertError(err))
	}

	out, err := DecodeNonces(data)
	if err != nil {
		return nil, fmt.Errorf("erc5805: nonces: %w", err)
	}

	return out, nil
}

// CallDelegate simulates delegate via eth_call, returning the mapped revert if it would fail.
func (e *ERC5805) CallDelegate(ctx context.Context, opts *bind.CallOptions, req *DelegateRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc5805: callDelegate: %w", err)
	}

	calldata, err := EncodeDelegate(req.Delegatee)
	if err != nil {
		return fmt.Errorf("erc5805: callDelegate: %w", err)
	}

	if _, err := bind.Call(ctx, e.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc5805: callDelegate: %w", MapRevertError(err))
	}
	return nil
}

// CallDelegateBySig simulates delegateBySig via eth_call, returning the mapped revert if it would fail.
func (e *ERC5805) CallDelegateBySig(ctx context.Context, opts *bind.CallOptions, req *DelegateBySigRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc5805: callDelegateBySig: %w", err)
	}

	calldata, err := EncodeDelegateBySig(req.Delegatee, req.Nonce, req.Expiry, req.Signature)
	if err != nil {
		return fmt.Errorf("erc5805: callDelegateBySig: %w", err)
	}

	if _, err := bind.Call(ctx, e.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc5805: callDelegateBySig: %w", MapRevertError(err))
	}
	return nil
}

// Delegate delegates the sender's votes to req.Delegatee on req.Contract.
func (e *ERC5805) Delegate(ctx context.Context, opts *bind.TransactOptions, req *DelegateRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc5805: delegate: %w", err)
	}

	calldata, err := EncodeDelegate(req.Delegatee)
	if err != nil {
		return nil, nil, fmt.Errorf("erc5805: delegate: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc5805: delegate: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// DelegateBySig delegates the signer's votes to req.Delegatee with the signer's Delegation signature; anyone may relay it.
func (e *ERC5805) DelegateBySig(ctx context.Context, opts *bind.TransactOptions, req *DelegateBySigRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc5805: delegateBySig: %w", err)
	}

	calldata, err := EncodeDelegateBySig(req.Delegatee, req.Nonce, req.Expiry, req.Signature)
	if err != nil {
		return nil, nil, fmt.Errorf("erc5805: delegateBySig: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc5805: delegateBySig: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
