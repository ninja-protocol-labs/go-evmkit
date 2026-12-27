package nodeinterface

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var _ INodeInterfaceReader = (*NodeInterfaceReader)(nil)

// INodeInterfaceReader is the read surface of INodeInterface.
type INodeInterfaceReader interface {
	EstimateRetryableTicket(ctx context.Context, opts *bind.CallOptions, req *EstimateRetryableTicketRequest) (uint64, error)
	ConstructOutboxProof(ctx context.Context, opts *bind.CallOptions, req *ConstructOutboxProofRequest) (*OutboxProof, error)
	FindBatchContainingBlock(ctx context.Context, opts *bind.CallOptions, req *FindBatchContainingBlockRequest) (uint64, error)
	GetL1Confirmations(ctx context.Context, opts *bind.CallOptions, req *GetL1ConfirmationsRequest) (uint64, error)
	GasEstimateComponents(ctx context.Context, opts *bind.CallOptions, req *GasEstimateComponentsRequest) (*GasEstimateComponents, error)
	GasEstimateL1Component(ctx context.Context, opts *bind.CallOptions, req *GasEstimateL1ComponentRequest) (*GasEstimateL1Component, error)
	LegacyLookupMessageBatchProof(ctx context.Context, opts *bind.CallOptions, req *LegacyLookupMessageBatchProofRequest) (*LegacyMessageBatchProof, error)
	NitroGenesisBlock(ctx context.Context, opts *bind.CallOptions, req *NitroGenesisBlockRequest) (*big.Int, error)
	BlockL1Num(ctx context.Context, opts *bind.CallOptions, req *BlockL1NumRequest) (uint64, error)
	L2BlockRangeForL1(ctx context.Context, opts *bind.CallOptions, req *L2BlockRangeForL1Request) (*L2BlockRange, error)
	AuthorizationPosterGas(ctx context.Context, opts *bind.CallOptions, req *AuthorizationPosterGasRequest) (uint64, error)
}

// NodeInterfaceReader implements INodeInterfaceReader over a Client.
type NodeInterfaceReader struct {
	c rpc.Client
}

// NewNodeInterfaceReader returns a NodeInterfaceReader calling contracts via c.
func NewNodeInterfaceReader(c rpc.Client) *NodeInterfaceReader {
	return &NodeInterfaceReader{
		c: c,
	}
}

// EstimateRetryableTicket returns the gas limit a retryable ticket's L2 execution needs, answered on eth_estimateGas, so opts.From is ignored.
func (r *NodeInterfaceReader) EstimateRetryableTicket(ctx context.Context, opts *bind.CallOptions, req *EstimateRetryableTicketRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("nodeinterface: estimateRetryableTicket: %w", err)
	}
	if opts == nil {
		opts = bind.NewCallOptions()
	}
	if err := opts.StateOverride.Validate(); err != nil {
		return 0, fmt.Errorf("nodeinterface: estimateRetryableTicket: %w: %w", bind.ErrInvalidOptions, err)
	}

	to := req.To
	if to == nil {
		to = types.NewAddressFromBytes(nil)
	}
	calldata, err := EncodeEstimateRetryableTicket(req.Sender, req.Deposit, to, req.L2CallValue, req.ExcessFeeRefundAddress, req.CallValueRefundAddress, req.Data)
	if err != nil {
		return 0, fmt.Errorf("nodeinterface: estimateRetryableTicket: %w", err)
	}

	var value string
	if opts.Value != nil {
		value, err = encoding.Hex.EncodeBig(opts.Value)
		if err != nil {
			return 0, fmt.Errorf("nodeinterface: estimateRetryableTicket: %w: value: %w", bind.ErrInvalidOptions, err)
		}
	}
	args := rpc.NewCallArgs("", value, encoding.Hex.EncodePrefixed(calldata)).WithTo(req.Contract.String())
	block, err := opts.BlockParam()
	if err != nil {
		return 0, fmt.Errorf("nodeinterface: estimateRetryableTicket: %w", err)
	}

	var gasHex string
	if err := r.c.Call(ctx, rpc.ETHEstimateGas("estimateRetryableTicket", args, block, opts.StateOverride, &gasHex)); err != nil {
		return 0, fmt.Errorf("nodeinterface: estimateRetryableTicket: %w", err)
	}

	gas, err := encoding.Hex.DecodeUint64(gasHex)
	if err != nil {
		return 0, fmt.Errorf("nodeinterface: estimateRetryableTicket: %w", err)
	}

	return gas, nil
}

// ConstructOutboxProof returns the proof that the req.Leaf-th L2→L1 send is in the outbox accumulator of req.Size sends.
func (r *NodeInterfaceReader) ConstructOutboxProof(ctx context.Context, opts *bind.CallOptions, req *ConstructOutboxProofRequest) (*OutboxProof, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("nodeinterface: constructOutboxProof: %w", err)
	}

	calldata, err := EncodeConstructOutboxProof(req.Size, req.Leaf)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: constructOutboxProof: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: constructOutboxProof: %w", err)
	}

	out, err := DecodeConstructOutboxProof(data)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: constructOutboxProof: %w", err)
	}

	return out, nil
}

// FindBatchContainingBlock returns the sequencer batch that posted L2 block req.BlockNum, and reverts while the block is unposted.
func (r *NodeInterfaceReader) FindBatchContainingBlock(ctx context.Context, opts *bind.CallOptions, req *FindBatchContainingBlockRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("nodeinterface: findBatchContainingBlock: %w", err)
	}

	calldata, err := EncodeFindBatchContainingBlock(req.BlockNum)
	if err != nil {
		return 0, fmt.Errorf("nodeinterface: findBatchContainingBlock: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("nodeinterface: findBatchContainingBlock: %w", err)
	}

	batch, err := DecodeFindBatchContainingBlock(data)
	if err != nil {
		return 0, fmt.Errorf("nodeinterface: findBatchContainingBlock: %w", err)
	}

	return batch, nil
}

// GetL1Confirmations returns how many parent-chain confirmations the batch holding L2 block req.BlockHash has, or 0 while unposted.
func (r *NodeInterfaceReader) GetL1Confirmations(ctx context.Context, opts *bind.CallOptions, req *GetL1ConfirmationsRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("nodeinterface: getL1Confirmations: %w", err)
	}

	calldata, err := EncodeGetL1Confirmations(req.BlockHash)
	if err != nil {
		return 0, fmt.Errorf("nodeinterface: getL1Confirmations: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("nodeinterface: getL1Confirmations: %w", err)
	}

	confirmations, err := DecodeGetL1Confirmations(data)
	if err != nil {
		return 0, fmt.Errorf("nodeinterface: getL1Confirmations: %w", err)
	}

	return confirmations, nil
}

// GasEstimateComponents returns eth_estimateGas for req split into its L1 posting part, with the prices Nitro used.
func (r *NodeInterfaceReader) GasEstimateComponents(ctx context.Context, opts *bind.CallOptions, req *GasEstimateComponentsRequest) (*GasEstimateComponents, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("nodeinterface: gasEstimateComponents: %w", err)
	}

	to := req.To
	if to == nil {
		to = types.NewAddressFromBytes(nil)
	}
	calldata, err := EncodeGasEstimateComponents(to, req.ContractCreation, req.Data)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: gasEstimateComponents: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: gasEstimateComponents: %w", err)
	}

	out, err := DecodeGasEstimateComponents(data)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: gasEstimateComponents: %w", err)
	}

	return out, nil
}

// GasEstimateL1Component returns the L1 posting gas alone for req, padded by 10% and priced at the L2 base fee.
func (r *NodeInterfaceReader) GasEstimateL1Component(ctx context.Context, opts *bind.CallOptions, req *GasEstimateL1ComponentRequest) (*GasEstimateL1Component, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("nodeinterface: gasEstimateL1Component: %w", err)
	}

	to := req.To
	if to == nil {
		to = types.NewAddressFromBytes(nil)
	}
	calldata, err := EncodeGasEstimateL1Component(to, req.ContractCreation, req.Data)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: gasEstimateL1Component: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: gasEstimateL1Component: %w", err)
	}

	out, err := DecodeGasEstimateL1Component(data)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: gasEstimateL1Component: %w", err)
	}

	return out, nil
}

// LegacyLookupMessageBatchProof returns the proof for a classic (pre-Nitro) outgoing message, answered only by chains with classic history.
func (r *NodeInterfaceReader) LegacyLookupMessageBatchProof(ctx context.Context, opts *bind.CallOptions, req *LegacyLookupMessageBatchProofRequest) (*LegacyMessageBatchProof, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("nodeinterface: legacyLookupMessageBatchProof: %w", err)
	}

	calldata, err := EncodeLegacyLookupMessageBatchProof(req.BatchNum, req.Index)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: legacyLookupMessageBatchProof: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: legacyLookupMessageBatchProof: %w", err)
	}

	out, err := DecodeLegacyLookupMessageBatchProof(data)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: legacyLookupMessageBatchProof: %w", err)
	}

	return out, nil
}

// NitroGenesisBlock returns the first block produced by Nitro, or 0 on chains without classic blocks.
func (r *NodeInterfaceReader) NitroGenesisBlock(ctx context.Context, opts *bind.CallOptions, req *NitroGenesisBlockRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("nodeinterface: nitroGenesisBlock: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeNitroGenesisBlock())
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: nitroGenesisBlock: %w", err)
	}

	number, err := DecodeNitroGenesisBlock(data)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: nitroGenesisBlock: %w", err)
	}

	return number, nil
}

// BlockL1Num returns the parent-chain block number L2 block req.L2BlockNum reports.
func (r *NodeInterfaceReader) BlockL1Num(ctx context.Context, opts *bind.CallOptions, req *BlockL1NumRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("nodeinterface: blockL1Num: %w", err)
	}

	calldata, err := EncodeBlockL1Num(req.L2BlockNum)
	if err != nil {
		return 0, fmt.Errorf("nodeinterface: blockL1Num: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("nodeinterface: blockL1Num: %w", err)
	}

	l1BlockNum, err := DecodeBlockL1Num(data)
	if err != nil {
		return 0, fmt.Errorf("nodeinterface: blockL1Num: %w", err)
	}

	return l1BlockNum, nil
}

// L2BlockRangeForL1 returns the first and last L2 blocks reporting parent-chain block req.BlockNum.
func (r *NodeInterfaceReader) L2BlockRangeForL1(ctx context.Context, opts *bind.CallOptions, req *L2BlockRangeForL1Request) (*L2BlockRange, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("nodeinterface: l2BlockRangeForL1: %w", err)
	}

	calldata, err := EncodeL2BlockRangeForL1(req.BlockNum)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: l2BlockRangeForL1: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: l2BlockRangeForL1: %w", err)
	}

	out, err := DecodeL2BlockRangeForL1(data)
	if err != nil {
		return nil, fmt.Errorf("nodeinterface: l2BlockRangeForL1: %w", err)
	}

	return out, nil
}

// AuthorizationPosterGas returns the L1 poster gas Nitro's eth_estimateGas misses for req's authorization list.
// It prices Data with and without the list's RLP in one batch, retries once on differing prices, then applies PosterGasDifference.
func (r *NodeInterfaceReader) AuthorizationPosterGas(ctx context.Context, opts *bind.CallOptions, req *AuthorizationPosterGasRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("nodeinterface: authorizationPosterGas: %w", err)
	}

	authBytes, err := core.EncodeAuthorizationList(req.AuthorizationList)
	if err != nil {
		return 0, fmt.Errorf("nodeinterface: authorizationPosterGas: %w", err)
	}

	var base, withAuth GasEstimateL1Component
	baseElem, err := GasEstimateL1ComponentElement("base", opts, NewGasEstimateL1ComponentRequest(req.Contract, req.To, false, req.Data), &base)
	if err != nil {
		return 0, fmt.Errorf("nodeinterface: authorizationPosterGas: %w", err)
	}
	authElem, err := GasEstimateL1ComponentElement("withAuthorizations", opts, NewGasEstimateL1ComponentRequest(req.Contract, req.To, false, append(append([]byte{}, req.Data...), authBytes...)), &withAuth)
	if err != nil {
		return 0, fmt.Errorf("nodeinterface: authorizationPosterGas: %w", err)
	}
	elems := rpc.Elements{}
	elems.With(baseElem)
	elems.With(authElem)

	for attempt := 0; ; attempt++ {
		if err := r.c.Batch(ctx, elems); err != nil {
			return 0, fmt.Errorf("nodeinterface: authorizationPosterGas: %w", err)
		}
		if base.BaseFee != nil && withAuth.BaseFee != nil && base.L1BaseFeeEstimate != nil && withAuth.L1BaseFeeEstimate != nil &&
			ops.BigEq(base.BaseFee, withAuth.BaseFee) && ops.BigEq(base.L1BaseFeeEstimate, withAuth.L1BaseFeeEstimate) {
			break
		}
		if attempt == 1 {
			return 0, fmt.Errorf("%w: base fee %s vs %s, L1 base fee estimate %s vs %s", ErrPriceMoved, base.BaseFee, withAuth.BaseFee, base.L1BaseFeeEstimate, withAuth.L1BaseFeeEstimate)
		}
	}

	extra, err := PosterGasDifference(base.GasEstimateForL1, withAuth.GasEstimateForL1)
	if err != nil {
		return 0, err
	}

	return extra, nil
}
