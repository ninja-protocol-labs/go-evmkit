package erc5805

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC5805Reader = (*ERC5805Reader)(nil)

// IERC5805Reader is the read surface of IERC5805.
type IERC5805Reader interface {
	GetVotes(ctx context.Context, opts *bind.CallOptions, req *GetVotesRequest) (*big.Int, error)
	GetPastVotes(ctx context.Context, opts *bind.CallOptions, req *GetPastVotesRequest) (*big.Int, error)
	GetPastTotalSupply(ctx context.Context, opts *bind.CallOptions, req *GetPastTotalSupplyRequest) (*big.Int, error)
	Delegates(ctx context.Context, opts *bind.CallOptions, req *DelegatesRequest) (*types.Address, error)
	Nonces(ctx context.Context, opts *bind.CallOptions, req *NoncesRequest) (*big.Int, error)
	CallDelegate(ctx context.Context, opts *bind.CallOptions, req *DelegateRequest) error
	CallDelegateBySig(ctx context.Context, opts *bind.CallOptions, req *DelegateBySigRequest) error
}

// ERC5805Reader implements IERC5805Reader over a Client.
type ERC5805Reader struct {
	c rpc.Client
}

// NewERC5805Reader returns an ERC5805Reader calling contracts via c.
func NewERC5805Reader(c rpc.Client) *ERC5805Reader {
	return &ERC5805Reader{
		c: c,
	}
}

// GetVotes returns req.Account's current votes on req.Contract.
func (r *ERC5805Reader) GetVotes(ctx context.Context, opts *bind.CallOptions, req *GetVotesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc5805: getVotes: %w", err)
	}

	calldata, err := EncodeGetVotes(req.Account)
	if err != nil {
		return nil, fmt.Errorf("erc5805: getVotes: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc5805: getVotes: %w", MapRevertError(err))
	}

	out, err := DecodeGetVotes(data)
	if err != nil {
		return nil, fmt.Errorf("erc5805: getVotes: %w", err)
	}

	return out, nil
}

// GetPastVotes returns req.Account's votes at the end of req.Timepoint and reverts with ErrFutureLookup for a timepoint not before Clock.
func (r *ERC5805Reader) GetPastVotes(ctx context.Context, opts *bind.CallOptions, req *GetPastVotesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc5805: getPastVotes: %w", err)
	}

	calldata, err := EncodeGetPastVotes(req.Account, req.Timepoint)
	if err != nil {
		return nil, fmt.Errorf("erc5805: getPastVotes: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc5805: getPastVotes: %w", MapRevertError(err))
	}

	out, err := DecodeGetPastVotes(data)
	if err != nil {
		return nil, fmt.Errorf("erc5805: getPastVotes: %w", err)
	}

	return out, nil
}

// GetPastTotalSupply returns the total votable supply, delegated or not, at the end of req.Timepoint and reverts with ErrFutureLookup for a timepoint not before Clock.
func (r *ERC5805Reader) GetPastTotalSupply(ctx context.Context, opts *bind.CallOptions, req *GetPastTotalSupplyRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc5805: getPastTotalSupply: %w", err)
	}

	calldata, err := EncodeGetPastTotalSupply(req.Timepoint)
	if err != nil {
		return nil, fmt.Errorf("erc5805: getPastTotalSupply: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC5805Reader) Delegates(ctx context.Context, opts *bind.CallOptions, req *DelegatesRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc5805: delegates: %w", err)
	}

	calldata, err := EncodeDelegates(req.Account)
	if err != nil {
		return nil, fmt.Errorf("erc5805: delegates: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC5805Reader) Nonces(ctx context.Context, opts *bind.CallOptions, req *NoncesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc5805: nonces: %w", err)
	}

	calldata, err := EncodeNonces(req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc5805: nonces: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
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
func (r *ERC5805Reader) CallDelegate(ctx context.Context, opts *bind.CallOptions, req *DelegateRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc5805: callDelegate: %w", err)
	}

	calldata, err := EncodeDelegate(req.Delegatee)
	if err != nil {
		return fmt.Errorf("erc5805: callDelegate: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc5805: callDelegate: %w", MapRevertError(err))
	}
	return nil
}

// CallDelegateBySig simulates delegateBySig via eth_call, returning the mapped revert if it would fail.
func (r *ERC5805Reader) CallDelegateBySig(ctx context.Context, opts *bind.CallOptions, req *DelegateBySigRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc5805: callDelegateBySig: %w", err)
	}

	calldata, err := EncodeDelegateBySig(req.Delegatee, req.Nonce, req.Expiry, req.Signature)
	if err != nil {
		return fmt.Errorf("erc5805: callDelegateBySig: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc5805: callDelegateBySig: %w", MapRevertError(err))
	}
	return nil
}
