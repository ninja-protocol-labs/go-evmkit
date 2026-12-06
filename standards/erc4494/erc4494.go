// Package erc4494 is a client for ERC-4494 (permit for ERC-721), mirroring IERC4494 on top of the erc721 client.
package erc4494

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
)

// IERC4494 mirrors IERC4494, embedding erc721 since ERC-4494 requires ERC-721 (and ERC-165).
type IERC4494 interface {
	erc721.IERC721Metadata

	Nonces(ctx context.Context, opts *bind.CallOptions, req *NoncesRequest) (*big.Int, error)
	DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *DomainSeparatorRequest) (*types.Hash, error)

	Permit(ctx context.Context, opts *bind.TransactOptions, req *PermitRequest) (core.Transaction, *types.Hash, error)
}

var _ IERC4494 = (*ERC4494)(nil)

// ERC4494 calls any ERC-4494 token contract over a Client; it holds no contract address.
type ERC4494 struct {
	*erc721.ERC721

	c rpc.Client
}

// New returns an ERC4494 calling contracts via cli.
func New(cli rpc.Client) *ERC4494 {
	return &ERC4494{
		ERC721: erc721.New(cli),
		c:      cli,
	}
}

// Nonces returns req.TokenID's permit nonce, which moves on every transfer of the token, not on permit.
func (e *ERC4494) Nonces(ctx context.Context, opts *bind.CallOptions, req *NoncesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4494: nonces: %w", err)
	}

	calldata, err := EncodeNonces(req.TokenID)
	if err != nil {
		return nil, fmt.Errorf("erc4494: nonces: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc4494: nonces: %w", MapRevertError(err))
	}

	nonce, err := DecodeNonces(data)
	if err != nil {
		return nil, fmt.Errorf("erc4494: nonces: %w", err)
	}

	return nonce, nil
}

// DomainSeparator returns req.Contract's EIP-712 domain separator.
func (e *ERC4494) DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *DomainSeparatorRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4494: domainSeparator: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, EncodeDomainSeparator())
	if err != nil {
		return nil, fmt.Errorf("erc4494: domainSeparator: %w", MapRevertError(err))
	}

	separator, err := DecodeDomainSeparator(data)
	if err != nil {
		return nil, fmt.Errorf("erc4494: domainSeparator: %w", err)
	}

	return separator, nil
}

// Permit relays permit(spender, tokenId, deadline, sig) sent by opts.Signer; anyone may relay the owner's signature.
func (e *ERC4494) Permit(ctx context.Context, opts *bind.TransactOptions, req *PermitRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc4494: permit: %w", err)
	}

	calldata, err := EncodePermit(req.Spender, req.TokenID, req.Deadline, req.Signature)
	if err != nil {
		return nil, nil, fmt.Errorf("erc4494: permit: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc4494: permit: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
