package erc1155

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC1155BatchReader = (*ERC1155BatchReader)(nil)

// IERC1155BatchReader is the read surface of IERC1155Batcher.
type IERC1155BatchReader interface {
	IdBalances(ctx context.Context, opts *bind.CallOptions, req *IdBalancesRequest) ([]IdBalance, error)
	IdBalancePairs(ctx context.Context, opts *bind.CallOptions, req *IdBalancePairsRequest) ([]IdBalancePair, error)
	AccountIdBalances(ctx context.Context, opts *bind.CallOptions, req *AccountIdBalancesRequest) (*AccountIdBalances, error)
	ApprovalForAllWithBalance(ctx context.Context, opts *bind.CallOptions, req *ApprovalForAllWithBalanceRequest) (*ApprovalForAllWithBalance, error)
}

// ERC1155BatchReader implements IERC1155BatchReader over a Client.
type ERC1155BatchReader struct {
	c rpc.Client
}

// NewERC1155BatchReader returns an ERC1155BatchReader calling contracts via c.
func NewERC1155BatchReader(c rpc.Client) *ERC1155BatchReader {
	return &ERC1155BatchReader{
		c: c,
	}
}

// IdBalances returns req.Account's balance of each of req.IDs via balanceOfBatch.
func (r *ERC1155BatchReader) IdBalances(ctx context.Context, opts *bind.CallOptions, req *IdBalancesRequest) ([]IdBalance, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1155: idBalances: %w", err)
	}

	accounts := make([]types.Address, len(req.IDs))
	for i := range accounts {
		accounts[i] = *req.Account
	}

	calldata, err := EncodeBalanceOfBatch(accounts, req.IDs)
	if err != nil {
		return nil, fmt.Errorf("erc1155: idBalances: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc1155: idBalances: %w", MapRevertError(err))
	}

	out, err := DecodeIdBalances(req.IDs, data)
	if err != nil {
		return nil, fmt.Errorf("erc1155: idBalances: %w", err)
	}

	return out, nil
}

// IdBalancePairs returns each req.Accounts[i]'s balance of req.IDs[i] via balanceOfBatch.
func (r *ERC1155BatchReader) IdBalancePairs(ctx context.Context, opts *bind.CallOptions, req *IdBalancePairsRequest) ([]IdBalancePair, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1155: idBalancePairs: %w", err)
	}

	calldata, err := EncodeBalanceOfBatch(req.Accounts, req.IDs)
	if err != nil {
		return nil, fmt.Errorf("erc1155: idBalancePairs: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc1155: idBalancePairs: %w", MapRevertError(err))
	}

	out, err := DecodeIdBalancePairs(req.Accounts, req.IDs, data)
	if err != nil {
		return nil, fmt.Errorf("erc1155: idBalancePairs: %w", err)
	}

	return out, nil
}

// AccountIdBalances batches req.Account's balance of req.ID on each of req.Contracts via Multicall3.
func (r *ERC1155BatchReader) AccountIdBalances(ctx context.Context, opts *bind.CallOptions, req *AccountIdBalancesRequest) (*AccountIdBalances, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1155: accountIdBalances: %w", err)
	}

	calldata, err := EncodeAccountIdBalances(req.Account, req.ID, req.Contracts, req.AllowFailure)
	if err != nil {
		return nil, fmt.Errorf("erc1155: accountIdBalances: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Multicall, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc1155: accountIdBalances: %w", MapRevertError(err))
	}

	out, err := DecodeAccountIdBalances(req.Account, req.ID, req.Contracts, data)
	if err != nil {
		return nil, fmt.Errorf("erc1155: accountIdBalances: %w", err)
	}

	return out, nil
}

// ApprovalForAllWithBalance batches isApprovedForAll(account, operator) and both balances of req.ID via Multicall3.
func (r *ERC1155BatchReader) ApprovalForAllWithBalance(ctx context.Context, opts *bind.CallOptions, req *ApprovalForAllWithBalanceRequest) (*ApprovalForAllWithBalance, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc1155: approvalForAllWithBalance: %w", err)
	}

	calldata, err := EncodeApprovalForAllWithBalance(req.Contract, req.Account, req.Operator, req.ID, req.AllowFailure)
	if err != nil {
		return nil, fmt.Errorf("erc1155: approvalForAllWithBalance: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Multicall, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc1155: approvalForAllWithBalance: %w", MapRevertError(err))
	}

	out, err := DecodeApprovalForAllWithBalance(req.Account, req.Operator, req.ID, data)
	if err != nil {
		return nil, fmt.Errorf("erc1155: approvalForAllWithBalance: %w", err)
	}

	return out, nil
}
