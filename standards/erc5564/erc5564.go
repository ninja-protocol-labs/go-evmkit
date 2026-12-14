// Package erc5564 is a client for the ERC-5564 stealth address announcer, with scheme 1 (secp256k1 with view tags) derivation compatible with the ScopeLift SDK.
package erc5564

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// IERC5564Announcer is implemented by *ERC5564.
type IERC5564Announcer interface {
	CallAnnounce(ctx context.Context, opts *bind.CallOptions, req *AnnounceRequest) error
	Announce(ctx context.Context, opts *bind.TransactOptions, req *AnnounceRequest) (core.Transaction, *types.Hash, error)
}

var _ IERC5564Announcer = (*ERC5564)(nil)

// ERC5564 calls any ERC-5564 announcer over a Client; it holds no address.
type ERC5564 struct {
	c rpc.Client
}

// New returns an ERC5564 calling announcers via cli.
func New(cli rpc.Client) *ERC5564 {
	return &ERC5564{
		c: cli,
	}
}

// CallAnnounce simulates announce.
func (e *ERC5564) CallAnnounce(ctx context.Context, opts *bind.CallOptions, req *AnnounceRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc5564: announce: %w", err)
	}

	calldata, err := EncodeAnnounce(req.SchemeID, req.StealthAddress, req.EphemeralPubKey, req.Metadata)
	if err != nil {
		return fmt.Errorf("erc5564: announce: %w", err)
	}

	if _, err := bind.Call(ctx, e.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc5564: announce: %w", err)
	}
	return nil
}

// Announce sends announce, emitting Announcement with the sender as caller.
func (e *ERC5564) Announce(ctx context.Context, opts *bind.TransactOptions, req *AnnounceRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc5564: announce: %w", err)
	}

	calldata, err := EncodeAnnounce(req.SchemeID, req.StealthAddress, req.EphemeralPubKey, req.Metadata)
	if err != nil {
		return nil, nil, fmt.Errorf("erc5564: announce: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc5564: announce: %w", err)
	}
	return signed, hash, nil
}
