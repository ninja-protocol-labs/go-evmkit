package erc5564

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC5564AnnouncerReader = (*ERC5564AnnouncerReader)(nil)

// IERC5564AnnouncerReader is the read surface of IERC5564Announcer.
type IERC5564AnnouncerReader interface {
	CallAnnounce(ctx context.Context, opts *bind.CallOptions, req *AnnounceRequest) error
}

// ERC5564AnnouncerReader implements IERC5564AnnouncerReader over a Client.
type ERC5564AnnouncerReader struct {
	c rpc.Client
}

// NewERC5564AnnouncerReader returns an ERC5564AnnouncerReader calling contracts via c.
func NewERC5564AnnouncerReader(c rpc.Client) *ERC5564AnnouncerReader {
	return &ERC5564AnnouncerReader{
		c: c,
	}
}

// CallAnnounce simulates announce.
func (r *ERC5564AnnouncerReader) CallAnnounce(ctx context.Context, opts *bind.CallOptions, req *AnnounceRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("erc5564: announce: %w", err)
	}

	calldata, err := EncodeAnnounce(req.SchemeID, req.StealthAddress, req.EphemeralPubKey, req.Metadata)
	if err != nil {
		return fmt.Errorf("erc5564: announce: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("erc5564: announce: %w", err)
	}
	return nil
}
