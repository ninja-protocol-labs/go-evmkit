package erc5564

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC5564AnnouncerWriter = (*ERC5564AnnouncerWriter)(nil)

// IERC5564AnnouncerWriter is the write surface of IERC5564Announcer.
type IERC5564AnnouncerWriter interface {
	Announce(ctx context.Context, opts *bind.TransactOptions, req *AnnounceRequest) (core.Transaction, error)
}

// ERC5564AnnouncerWriter implements IERC5564AnnouncerWriter over a Client.
type ERC5564AnnouncerWriter struct {
	c rpc.Client
}

// NewERC5564AnnouncerWriter returns an ERC5564AnnouncerWriter calling contracts via c.
func NewERC5564AnnouncerWriter(c rpc.Client) *ERC5564AnnouncerWriter {
	return &ERC5564AnnouncerWriter{
		c: c,
	}
}

// Announce sends announce, emitting Announcement with the sender as caller.
func (w *ERC5564AnnouncerWriter) Announce(ctx context.Context, opts *bind.TransactOptions, req *AnnounceRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc5564: announce: %w", err)
	}

	calldata, err := EncodeAnnounce(req.SchemeID, req.StealthAddress, req.EphemeralPubKey, req.Metadata)
	if err != nil {
		return nil, fmt.Errorf("erc5564: announce: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc5564: announce: %w", err)
	}
	return signed, nil
}
