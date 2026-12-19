package v4

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPositionManagerUnorderedNonceReader = (*PositionManagerUnorderedNonceReader)(nil)

// IPositionManagerUnorderedNonceReader is the read surface of IPositionManagerUnorderedNonce.
type IPositionManagerUnorderedNonceReader interface {
	Nonces(ctx context.Context, opts *bind.CallOptions, req *NoncesRequest) (*big.Int, error)
}

// PositionManagerUnorderedNonceReader implements IPositionManagerUnorderedNonceReader over a Client.
type PositionManagerUnorderedNonceReader struct {
	c rpc.Client
}

// NewPositionManagerUnorderedNonceReader returns a PositionManagerUnorderedNonceReader calling contracts via c.
func NewPositionManagerUnorderedNonceReader(c rpc.Client) *PositionManagerUnorderedNonceReader {
	return &PositionManagerUnorderedNonceReader{
		c: c,
	}
}

// Nonces returns req.Owner's unordered-nonce bitmap word req.Word.
func (r *PositionManagerUnorderedNonceReader) Nonces(ctx context.Context, opts *bind.CallOptions, req *NoncesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: nonces: %w", err)
	}

	calldata, err := EncodeNonces(req.Owner, req.Word)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: nonces: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: nonces: %w", mapPositionManagerRevertError(err))
	}

	out, err := DecodeNonces(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: nonces: %w", err)
	}

	return out, nil
}
