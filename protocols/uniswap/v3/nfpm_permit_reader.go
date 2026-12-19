package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ INFPMPermitReader = (*NFPMPermitReader)(nil)

// INFPMPermitReader is the read surface of INFPMPermit.
type INFPMPermitReader interface {
	PermitTypehash(ctx context.Context, opts *bind.CallOptions, req *PermitTypehashRequest) ([32]byte, error)
	DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *DomainSeparatorRequest) ([32]byte, error)
}

// NFPMPermitReader implements INFPMPermitReader over a Client.
type NFPMPermitReader struct {
	c rpc.Client
}

// NewNFPMPermitReader returns a NFPMPermitReader calling contracts via c.
func NewNFPMPermitReader(c rpc.Client) *NFPMPermitReader {
	return &NFPMPermitReader{
		c: c,
	}
}

// PermitTypehash returns req.Contract's ERC721 permit EIP-712 typehash.
func (r *NFPMPermitReader) PermitTypehash(ctx context.Context, opts *bind.CallOptions, req *PermitTypehashRequest) ([32]byte, error) {
	if err := req.Validate(); err != nil {
		return [32]byte{}, fmt.Errorf("uniswapv3: permitTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePermitTypehash())
	if err != nil {
		return [32]byte{}, fmt.Errorf("uniswapv3: permitTypehash: %w", mapNFPMRevertError(err))
	}

	out, err := DecodePermitTypehash(data)
	if err != nil {
		return [32]byte{}, fmt.Errorf("uniswapv3: permitTypehash: %w", err)
	}

	return out, nil
}

// DomainSeparator returns req.Contract's EIP-712 domain separator.
func (r *NFPMPermitReader) DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *DomainSeparatorRequest) ([32]byte, error) {
	if err := req.Validate(); err != nil {
		return [32]byte{}, fmt.Errorf("uniswapv3: domainSeparator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeDomainSeparator())
	if err != nil {
		return [32]byte{}, fmt.Errorf("uniswapv3: domainSeparator: %w", mapNFPMRevertError(err))
	}

	out, err := DecodeDomainSeparator(data)
	if err != nil {
		return [32]byte{}, fmt.Errorf("uniswapv3: domainSeparator: %w", err)
	}

	return out, nil
}
