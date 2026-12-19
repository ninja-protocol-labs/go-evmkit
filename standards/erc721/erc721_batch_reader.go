package erc721

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC721BatchReader = (*ERC721BatchReader)(nil)

// IERC721BatchReader is the read surface of IERC721Batcher.
type IERC721BatchReader interface {
	Metadata(ctx context.Context, opts *bind.CallOptions, req *MetadataRequest) (*Metadata, error)
	MetadataWithTokenID(ctx context.Context, opts *bind.CallOptions, req *MetadataWithTokenIDRequest) (*MetadataWithTokenID, error)
	AllowanceWithTokenID(ctx context.Context, opts *bind.CallOptions, req *AllowanceWithTokenIDRequest) (*AllowanceWithTokenID, error)
	ApprovalForAllWithBalance(ctx context.Context, opts *bind.CallOptions, req *ApprovalForAllWithBalanceRequest) (*ApprovalForAllWithBalance, error)
	TokenOwners(ctx context.Context, opts *bind.CallOptions, req *TokenOwnersRequest) (*TokenOwners, error)
	TokenOperators(ctx context.Context, opts *bind.CallOptions, req *TokenOperatorsRequest) (*TokenOperators, error)
	AddressBalances(ctx context.Context, opts *bind.CallOptions, req *AddressBalancesRequest) (*AddressBalances, error)
	TokenBalances(ctx context.Context, opts *bind.CallOptions, req *TokenBalancesRequest) (*TokenBalances, error)
	OwnerPairs(ctx context.Context, opts *bind.CallOptions, req *OwnerPairsRequest) ([]TokenOwnerPair, error)
}

// ERC721BatchReader implements IERC721BatchReader over a Client.
type ERC721BatchReader struct {
	c rpc.Client
}

// NewERC721BatchReader returns an ERC721BatchReader calling contracts via c.
func NewERC721BatchReader(c rpc.Client) *ERC721BatchReader {
	return &ERC721BatchReader{
		c: c,
	}
}

// Metadata batches name/symbol on req.Contract via Multicall3 at req.Multicall.
func (r *ERC721BatchReader) Metadata(ctx context.Context, opts *bind.CallOptions, req *MetadataRequest) (*Metadata, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc721: metadata: %w", err)
	}

	calldata, err := EncodeMetadata(req.Contract, req.AllowFailure)
	if err != nil {
		return nil, fmt.Errorf("erc721: metadata: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Multicall, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc721: metadata: %w", MapRevertError(err))
	}

	out, err := DecodeMetadata(data)
	if err != nil {
		return nil, fmt.Errorf("erc721: metadata: %w", err)
	}

	return out, nil
}

// MetadataWithTokenID is Metadata plus req.TokenID's URI and owner in the same call.
func (r *ERC721BatchReader) MetadataWithTokenID(ctx context.Context, opts *bind.CallOptions, req *MetadataWithTokenIDRequest) (*MetadataWithTokenID, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc721: metadataWithTokenID: %w", err)
	}

	calldata, err := EncodeMetadataWithTokenID(req.Contract, req.TokenID, req.AllowFailure)
	if err != nil {
		return nil, fmt.Errorf("erc721: metadataWithTokenID: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Multicall, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc721: metadataWithTokenID: %w", MapRevertError(err))
	}

	out, err := DecodeMetadataWithTokenID(req.TokenID, data)
	if err != nil {
		return nil, fmt.Errorf("erc721: metadataWithTokenID: %w", err)
	}

	return out, nil
}

// AllowanceWithTokenID batches req.TokenID's owner and approved address.
func (r *ERC721BatchReader) AllowanceWithTokenID(ctx context.Context, opts *bind.CallOptions, req *AllowanceWithTokenIDRequest) (*AllowanceWithTokenID, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc721: allowanceWithTokenID: %w", err)
	}

	calldata, err := EncodeAllowanceWithTokenID(req.Contract, req.TokenID, req.AllowFailure)
	if err != nil {
		return nil, fmt.Errorf("erc721: allowanceWithTokenID: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Multicall, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc721: allowanceWithTokenID: %w", MapRevertError(err))
	}

	out, err := DecodeAllowanceWithTokenID(req.TokenID, data)
	if err != nil {
		return nil, fmt.Errorf("erc721: allowanceWithTokenID: %w", err)
	}

	return out, nil
}

// ApprovalForAllWithBalance batches isApprovedForAll(owner, operator) and both balances.
func (r *ERC721BatchReader) ApprovalForAllWithBalance(ctx context.Context, opts *bind.CallOptions, req *ApprovalForAllWithBalanceRequest) (*ApprovalForAllWithBalance, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc721: approvalForAllWithBalance: %w", err)
	}

	calldata, err := EncodeApprovalForAllWithBalance(req.Contract, req.Owner, req.Operator, req.AllowFailure)
	if err != nil {
		return nil, fmt.Errorf("erc721: approvalForAllWithBalance: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Multicall, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc721: approvalForAllWithBalance: %w", MapRevertError(err))
	}

	out, err := DecodeApprovalForAllWithBalance(req.Owner, req.Operator, data)
	if err != nil {
		return nil, fmt.Errorf("erc721: approvalForAllWithBalance: %w", err)
	}

	return out, nil
}

// TokenOwners batches ownerOf on req.Contract for each of req.TokenIDs.
func (r *ERC721BatchReader) TokenOwners(ctx context.Context, opts *bind.CallOptions, req *TokenOwnersRequest) (*TokenOwners, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc721: tokenOwners: %w", err)
	}

	calldata, err := EncodeTokenOwners(req.Contract, req.TokenIDs, req.AllowFailure)
	if err != nil {
		return nil, fmt.Errorf("erc721: tokenOwners: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Multicall, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc721: tokenOwners: %w", MapRevertError(err))
	}

	out, err := DecodeTokenOwners(req.Contract, req.TokenIDs, data)
	if err != nil {
		return nil, fmt.Errorf("erc721: tokenOwners: %w", err)
	}

	return out, nil
}

// TokenOperators batches getApproved on req.Contract for each of req.TokenIDs.
func (r *ERC721BatchReader) TokenOperators(ctx context.Context, opts *bind.CallOptions, req *TokenOperatorsRequest) (*TokenOperators, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc721: tokenOperators: %w", err)
	}

	calldata, err := EncodeTokenOperators(req.Contract, req.TokenIDs, req.AllowFailure)
	if err != nil {
		return nil, fmt.Errorf("erc721: tokenOperators: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Multicall, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc721: tokenOperators: %w", MapRevertError(err))
	}

	out, err := DecodeTokenOperators(req.Contract, req.TokenIDs, data)
	if err != nil {
		return nil, fmt.Errorf("erc721: tokenOperators: %w", err)
	}

	return out, nil
}

// AddressBalances batches req.Account's balance on each of req.Contracts.
func (r *ERC721BatchReader) AddressBalances(ctx context.Context, opts *bind.CallOptions, req *AddressBalancesRequest) (*AddressBalances, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc721: addressBalances: %w", err)
	}

	calldata, err := EncodeAddressBalances(req.Account, req.Contracts, req.AllowFailure)
	if err != nil {
		return nil, fmt.Errorf("erc721: addressBalances: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Multicall, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc721: addressBalances: %w", MapRevertError(err))
	}

	out, err := DecodeAddressBalances(req.Account, req.Contracts, data)
	if err != nil {
		return nil, fmt.Errorf("erc721: addressBalances: %w", err)
	}

	return out, nil
}

// TokenBalances batches each of req.Accounts' balance on req.Contract.
func (r *ERC721BatchReader) TokenBalances(ctx context.Context, opts *bind.CallOptions, req *TokenBalancesRequest) (*TokenBalances, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc721: tokenBalances: %w", err)
	}

	calldata, err := EncodeTokenBalances(req.Contract, req.Accounts, req.AllowFailure)
	if err != nil {
		return nil, fmt.Errorf("erc721: tokenBalances: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Multicall, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc721: tokenBalances: %w", MapRevertError(err))
	}

	out, err := DecodeTokenBalances(req.Contract, req.Accounts, data)
	if err != nil {
		return nil, fmt.Errorf("erc721: tokenBalances: %w", err)
	}

	return out, nil
}

// OwnerPairs batches ownerOf(req.TokenIDs[i]) on req.Contracts[i], paired by index.
func (r *ERC721BatchReader) OwnerPairs(ctx context.Context, opts *bind.CallOptions, req *OwnerPairsRequest) ([]TokenOwnerPair, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc721: ownerPairs: %w", err)
	}

	calldata, err := EncodeOwnerPairs(req.Contracts, req.TokenIDs, req.AllowFailure)
	if err != nil {
		return nil, fmt.Errorf("erc721: ownerPairs: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Multicall, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc721: ownerPairs: %w", MapRevertError(err))
	}

	out, err := DecodeOwnerPairs(req.Contracts, req.TokenIDs, data)
	if err != nil {
		return nil, fmt.Errorf("erc721: ownerPairs: %w", err)
	}

	return out, nil
}
