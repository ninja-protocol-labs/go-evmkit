package permit2

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ISignatureTransferReader = (*SignatureTransferReader)(nil)

// ISignatureTransferReader is the read surface of ISignatureTransfer.
type ISignatureTransferReader interface {
	NonceBitmap(ctx context.Context, opts *bind.CallOptions, req *NonceBitmapRequest) (*big.Int, error)
}

// SignatureTransferReader implements ISignatureTransferReader over a Client.
type SignatureTransferReader struct {
	c rpc.Client
}

// NewSignatureTransferReader returns a SignatureTransferReader calling contracts via c.
func NewSignatureTransferReader(c rpc.Client) *SignatureTransferReader {
	return &SignatureTransferReader{
		c: c,
	}
}

// NonceBitmap returns req.Owner's unordered-nonce bitmap word at req.WordPos.
func (r *SignatureTransferReader) NonceBitmap(ctx context.Context, opts *bind.CallOptions, req *NonceBitmapRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permit2: nonceBitmap: %w", err)
	}

	calldata, err := EncodeNonceBitmap(req.Owner, req.WordPos)
	if err != nil {
		return nil, fmt.Errorf("permit2: nonceBitmap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("permit2: nonceBitmap: %w", MapRevertError(err))
	}

	out, err := DecodeNonceBitmap(data)
	if err != nil {
		return nil, fmt.Errorf("permit2: nonceBitmap: %w", err)
	}

	return out, nil
}
