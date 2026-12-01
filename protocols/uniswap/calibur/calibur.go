// Package calibur is a client for Uniswap Calibur v1.1.0, the EIP-7702 delegation wallet whose signed batches let a fee payer submit an account's calls.
package calibur

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc7821"
)

// ICalibur is implemented by *Calibur, including Calibur's ERC-1271, ERC-5267 and ERC-7821 (batch mode only) surfaces.
type ICalibur interface {
	erc1271.IERC1271
	erc5267.IERC5267
	erc7821.IERC7821

	ExecuteSigned(ctx context.Context, opts *bind.TransactOptions, req *ExecuteSignedRequest) (core.Transaction, *types.Hash, error)
	CallExecuteSigned(ctx context.Context, opts *bind.CallOptions, req *ExecuteSignedRequest) error
	GetSeq(ctx context.Context, opts *bind.CallOptions, req *GetSeqRequest) (*big.Int, error)
	DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *DomainSeparatorRequest) (*types.Hash, error)
}

var _ ICalibur = (*Calibur)(nil)

// Calibur calls Calibur-delegated accounts over a Client; the standard surfaces are promoted from the embedded clients.
type Calibur struct {
	*erc1271.ERC1271
	*erc5267.ERC5267
	*erc7821.ERC7821

	c rpc.Client
}

// New returns a Calibur calling accounts via cli.
func New(cli rpc.Client) *Calibur {
	return &Calibur{
		c:       cli,
		ERC1271: erc1271.New(cli),
		ERC5267: erc5267.New(cli),
		ERC7821: erc7821.New(cli),
	}
}

// ExecuteSigned sends execute(signedBatchedCall, wrappedSignature) to req.Account from opts' signer, the fee payer.
func (c *Calibur) ExecuteSigned(ctx context.Context, opts *bind.TransactOptions, req *ExecuteSignedRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("calibur: executeSigned: %w", err)
	}

	calldata, err := EncodeExecuteSigned(req.SignedBatchedCall, req.WrappedSignature)
	if err != nil {
		return nil, nil, fmt.Errorf("calibur: executeSigned: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, c.c, opts, req.Account, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("calibur: executeSigned: %w", MapRevertError(err))
	}
	return signed, hash, nil
}

// CallExecuteSigned runs execute(signedBatchedCall, wrappedSignature) via eth_call; set opts.From to the intended executor.
func (c *Calibur) CallExecuteSigned(ctx context.Context, opts *bind.CallOptions, req *ExecuteSignedRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("calibur: callExecuteSigned: %w", err)
	}

	calldata, err := EncodeExecuteSigned(req.SignedBatchedCall, req.WrappedSignature)
	if err != nil {
		return fmt.Errorf("calibur: callExecuteSigned: %w", err)
	}

	if _, err := bind.Call(ctx, c.c, opts, req.Account, calldata); err != nil {
		return fmt.Errorf("calibur: callExecuteSigned: %w", MapRevertError(err))
	}
	return nil
}

// GetSeq returns the next sequence number of req.Key's nonce lane on req.Account.
func (c *Calibur) GetSeq(ctx context.Context, opts *bind.CallOptions, req *GetSeqRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("calibur: getSeq: %w", err)
	}

	calldata, err := EncodeGetSeq(req.Key)
	if err != nil {
		return nil, fmt.Errorf("calibur: getSeq: %w", err)
	}

	data, err := bind.Call(ctx, c.c, opts, req.Account, calldata)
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
func (c *Calibur) DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *DomainSeparatorRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("calibur: domainSeparator: %w", err)
	}

	calldata, err := EncodeDomainSeparator()
	if err != nil {
		return nil, fmt.Errorf("calibur: domainSeparator: %w", err)
	}

	data, err := bind.Call(ctx, c.c, opts, req.Account, calldata)
	if err != nil {
		return nil, fmt.Errorf("calibur: domainSeparator: %w", MapRevertError(err))
	}

	sep, err := DecodeDomainSeparator(data)
	if err != nil {
		return nil, fmt.Errorf("calibur: domainSeparator: %w", err)
	}
	return sep, nil
}
