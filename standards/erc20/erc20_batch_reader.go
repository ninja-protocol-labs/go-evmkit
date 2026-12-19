package erc20

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC20BatchReader = (*ERC20BatchReader)(nil)

// IERC20BatchReader groups the Multicall3-backed batch reads, mirroring no Solidity interface.
type IERC20BatchReader interface {
	Metadata(ctx context.Context, opts *bind.CallOptions, req *MetadataRequest) (*Metadata, error)
	MetadataWithBalance(ctx context.Context, opts *bind.CallOptions, req *MetadataWithBalanceRequest) (*MetadataWithBalance, error)
	AllowanceWithBalance(ctx context.Context, opts *bind.CallOptions, req *AllowanceWithBalanceRequest) (*AllowanceWithBalance, error)
	TokenBalances(ctx context.Context, opts *bind.CallOptions, req *TokenBalancesRequest) (*TokenBalances, error)
	AddressBalances(ctx context.Context, opts *bind.CallOptions, req *AddressBalancesRequest) (*AddressBalances, error)
	BalancePairs(ctx context.Context, opts *bind.CallOptions, req *BalancePairsRequest) ([]TokenAddressBalance, error)
}

// ERC20BatchReader batches ERC-20 reads through Multicall3 over a Client.
type ERC20BatchReader struct {
	c rpc.Client
}

// NewERC20BatchReader returns an ERC20BatchReader calling Multicall3 via c.
func NewERC20BatchReader(c rpc.Client) *ERC20BatchReader {
	return &ERC20BatchReader{
		c: c,
	}
}

// Metadata batches name/symbol/decimals/totalSupply on req.Token via Multicall3 at req.Multicall.
func (r *ERC20BatchReader) Metadata(ctx context.Context, opts *bind.CallOptions, req *MetadataRequest) (*Metadata, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc20: metadata: %w", err)
	}

	calldata, err := EncodeMetadata(req.Token, req.AllowFailure)
	if err != nil {
		return nil, fmt.Errorf("erc20: metadata: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Multicall, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc20: metadata: %w", MapRevertError(err))
	}

	out, err := DecodeMetadata(data)
	if err != nil {
		return nil, fmt.Errorf("erc20: metadata: %w", err)
	}

	return out, nil
}

// MetadataWithBalance is Metadata plus req.Account's balance in the same call.
func (r *ERC20BatchReader) MetadataWithBalance(ctx context.Context, opts *bind.CallOptions, req *MetadataWithBalanceRequest) (*MetadataWithBalance, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc20: metadataWithBalance: %w", err)
	}

	calldata, err := EncodeMetadataWithBalance(req.Token, req.Account, req.AllowFailure)
	if err != nil {
		return nil, fmt.Errorf("erc20: metadataWithBalance: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Multicall, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc20: metadataWithBalance: %w", MapRevertError(err))
	}

	out, err := DecodeMetadataWithBalance(data)
	if err != nil {
		return nil, fmt.Errorf("erc20: metadataWithBalance: %w", err)
	}

	return out, nil
}

// AllowanceWithBalance batches allowance(owner, spender) and both balances on req.Token.
func (r *ERC20BatchReader) AllowanceWithBalance(ctx context.Context, opts *bind.CallOptions, req *AllowanceWithBalanceRequest) (*AllowanceWithBalance, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc20: allowanceWithBalance: %w", err)
	}

	calldata, err := EncodeAllowanceWithBalance(req.Token, req.Owner, req.Spender, req.AllowFailure)
	if err != nil {
		return nil, fmt.Errorf("erc20: allowanceWithBalance: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Multicall, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc20: allowanceWithBalance: %w", MapRevertError(err))
	}

	out, err := DecodeAllowanceWithBalance(data)
	if err != nil {
		return nil, fmt.Errorf("erc20: allowanceWithBalance: %w", err)
	}

	return out, nil
}

// TokenBalances batches balanceOf(account) on req.Token for each of req.Accounts.
func (r *ERC20BatchReader) TokenBalances(ctx context.Context, opts *bind.CallOptions, req *TokenBalancesRequest) (*TokenBalances, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc20: tokenBalances: %w", err)
	}

	calldata, err := EncodeTokenBalances(req.Token, req.Accounts, req.AllowFailure)
	if err != nil {
		return nil, fmt.Errorf("erc20: tokenBalances: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Multicall, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc20: tokenBalances: %w", MapRevertError(err))
	}

	out, err := DecodeTokenBalances(req.Token, req.Accounts, data)
	if err != nil {
		return nil, fmt.Errorf("erc20: tokenBalances: %w", err)
	}

	return out, nil
}

// AddressBalances batches balanceOf(req.Account) on each of req.Tokens.
func (r *ERC20BatchReader) AddressBalances(ctx context.Context, opts *bind.CallOptions, req *AddressBalancesRequest) (*AddressBalances, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc20: addressBalances: %w", err)
	}

	calldata, err := EncodeAddressBalances(req.Account, req.Tokens, req.AllowFailure)
	if err != nil {
		return nil, fmt.Errorf("erc20: addressBalances: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Multicall, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc20: addressBalances: %w", MapRevertError(err))
	}

	out, err := DecodeAddressBalances(req.Account, req.Tokens, data)
	if err != nil {
		return nil, fmt.Errorf("erc20: addressBalances: %w", err)
	}

	return out, nil
}

// BalancePairs batches balanceOf(req.Accounts[i]) on req.Tokens[i], paired by index.
func (r *ERC20BatchReader) BalancePairs(ctx context.Context, opts *bind.CallOptions, req *BalancePairsRequest) ([]TokenAddressBalance, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc20: balancePairs: %w", err)
	}

	calldata, err := EncodeBalancePairs(req.Tokens, req.Accounts, req.AllowFailure)
	if err != nil {
		return nil, fmt.Errorf("erc20: balancePairs: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Multicall, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc20: balancePairs: %w", MapRevertError(err))
	}

	out, err := DecodeBalancePairs(req.Tokens, req.Accounts, data)
	if err != nil {
		return nil, fmt.Errorf("erc20: balancePairs: %w", err)
	}

	return out, nil
}
