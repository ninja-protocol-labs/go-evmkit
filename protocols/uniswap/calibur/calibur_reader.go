package calibur

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ICaliburReader = (*CaliburReader)(nil)

// ICaliburReader is the read surface of ICalibur.
type ICaliburReader interface {
	CallExecuteSigned(ctx context.Context, opts *bind.CallOptions, req *ExecuteSignedRequest) error
	GetSeq(ctx context.Context, opts *bind.CallOptions, req *GetSeqRequest) (*big.Int, error)
	DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *DomainSeparatorRequest) (*types.Hash, error)
}

// CaliburReader implements ICaliburReader over a Client.
type CaliburReader struct {
	c rpc.Client
}

// NewCaliburReader returns a CaliburReader calling contracts via c.
func NewCaliburReader(c rpc.Client) *CaliburReader {
	return &CaliburReader{
		c: c,
	}
}

// CallExecuteSigned runs execute(signedBatchedCall, wrappedSignature) via eth_call, with opts.From set to the intended executor.
func (r *CaliburReader) CallExecuteSigned(ctx context.Context, opts *bind.CallOptions, req *ExecuteSignedRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("calibur: callExecuteSigned: %w", err)
	}

	calldata, err := EncodeExecuteSigned(req.SignedBatchedCall, req.WrappedSignature)
	if err != nil {
		return fmt.Errorf("calibur: callExecuteSigned: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Account, calldata); err != nil {
		return fmt.Errorf("calibur: callExecuteSigned: %w", MapRevertError(err))
	}
	return nil
}

// GetSeq returns the next sequence number of req.Key's nonce lane on req.Account.
func (r *CaliburReader) GetSeq(ctx context.Context, opts *bind.CallOptions, req *GetSeqRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("calibur: getSeq: %w", err)
	}

	calldata, err := EncodeGetSeq(req.Key)
	if err != nil {
		return nil, fmt.Errorf("calibur: getSeq: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Account, calldata)
	if err != nil {
		return nil, fmt.Errorf("calibur: getSeq: %w", MapRevertError(err))
	}

	seq, err := DecodeGetSeq(data)
	if err != nil {
		return nil, fmt.Errorf("calibur: getSeq: %w", err)
	}
	return seq, nil
}

// DomainSeparator returns req.Account's EIP-712 domain separator as the contract computes it.
func (r *CaliburReader) DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *DomainSeparatorRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("calibur: domainSeparator: %w", err)
	}

	calldata, err := EncodeDomainSeparator()
	if err != nil {
		return nil, fmt.Errorf("calibur: domainSeparator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Account, calldata)
	if err != nil {
		return nil, fmt.Errorf("calibur: domainSeparator: %w", MapRevertError(err))
	}

	sep, err := DecodeDomainSeparator(data)
	if err != nil {
		return nil, fmt.Errorf("calibur: domainSeparator: %w", err)
	}
	return sep, nil
}
