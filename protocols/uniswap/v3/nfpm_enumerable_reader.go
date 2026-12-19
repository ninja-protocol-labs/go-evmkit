package v3

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ INFPMEnumerableReader = (*NFPMEnumerableReader)(nil)

// INFPMEnumerableReader is the read surface of INFPMEnumerable.
type INFPMEnumerableReader interface {
	TotalSupply(ctx context.Context, opts *bind.CallOptions, req *TotalSupplyRequest) (*big.Int, error)
	TokenOfOwnerByIndex(ctx context.Context, opts *bind.CallOptions, req *TokenOfOwnerByIndexRequest) (*big.Int, error)
	TokenByIndex(ctx context.Context, opts *bind.CallOptions, req *TokenByIndexRequest) (*big.Int, error)
}

// NFPMEnumerableReader implements INFPMEnumerableReader over a Client.
type NFPMEnumerableReader struct {
	c rpc.Client
}

// NewNFPMEnumerableReader returns a NFPMEnumerableReader calling contracts via c.
func NewNFPMEnumerableReader(c rpc.Client) *NFPMEnumerableReader {
	return &NFPMEnumerableReader{
		c: c,
	}
}

// TotalSupply returns how many position NFTs req.Contract has outstanding.
func (r *NFPMEnumerableReader) TotalSupply(ctx context.Context, opts *bind.CallOptions, req *TotalSupplyRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: totalSupply: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTotalSupply())
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: totalSupply: %w", mapNFPMRevertError(err))
	}

	out, err := DecodeTotalSupply(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: totalSupply: %w", err)
	}

	return out, nil
}

// TokenOfOwnerByIndex returns the req.Index-th position token ID owned by req.Owner.
func (r *NFPMEnumerableReader) TokenOfOwnerByIndex(ctx context.Context, opts *bind.CallOptions, req *TokenOfOwnerByIndexRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: tokenOfOwnerByIndex: %w", err)
	}

	calldata, err := EncodeTokenOfOwnerByIndex(req.Owner, req.Index)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: tokenOfOwnerByIndex: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: tokenOfOwnerByIndex: %w", mapNFPMRevertError(err))
	}

	out, err := DecodeTokenOfOwnerByIndex(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: tokenOfOwnerByIndex: %w", err)
	}

	return out, nil
}

// TokenByIndex returns the req.Index-th position token ID across all owners.
func (r *NFPMEnumerableReader) TokenByIndex(ctx context.Context, opts *bind.CallOptions, req *TokenByIndexRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: tokenByIndex: %w", err)
	}

	calldata, err := EncodeTokenByIndex(req.Index)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: tokenByIndex: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: tokenByIndex: %w", mapNFPMRevertError(err))
	}

	out, err := DecodeTokenByIndex(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: tokenByIndex: %w", err)
	}

	return out, nil
}
