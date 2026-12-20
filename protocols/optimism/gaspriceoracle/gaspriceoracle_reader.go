package gaspriceoracle

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var _ IGasPriceOracleReader = (*GasPriceOracleReader)(nil)

// IGasPriceOracleReader is the read surface of IGasPriceOracle.
type IGasPriceOracleReader interface {
	GetL1Fee(ctx context.Context, opts *bind.CallOptions, req *GetL1FeeRequest) (*big.Int, error)
	GetL1FeeUpperBound(ctx context.Context, opts *bind.CallOptions, req *GetL1FeeUpperBoundRequest) (*big.Int, error)
	GetOperatorFee(ctx context.Context, opts *bind.CallOptions, req *GetOperatorFeeRequest) (*big.Int, error)
	IsFjord(ctx context.Context, opts *bind.CallOptions, req *IsFjordRequest) (bool, error)
	IsIsthmus(ctx context.Context, opts *bind.CallOptions, req *IsIsthmusRequest) (bool, error)
	IsJovian(ctx context.Context, opts *bind.CallOptions, req *IsJovianRequest) (bool, error)
	QuoteTx(ctx context.Context, opts *bind.CallOptions, req *QuoteTxRequest) (*TxFeeQuote, error)
	SendMaxValue(ctx context.Context, opts *bind.CallOptions, req *SendMaxValueRequest) (*big.Int, error)
	ReceiptFee(ctx context.Context, req *ReceiptFeeRequest) (*ReceiptFee, error)
}

// GasPriceOracleReader implements IGasPriceOracleReader over a Client.
type GasPriceOracleReader struct {
	c rpc.Client
}

// NewGasPriceOracleReader returns a GasPriceOracleReader calling contracts via c.
func NewGasPriceOracleReader(c rpc.Client) *GasPriceOracleReader {
	return &GasPriceOracleReader{
		c: c,
	}
}

// GetL1Fee returns the L1 data fee for req.UnsignedTx at opts.Block, where the oracle adds the signature's 68 bytes itself.
func (r *GasPriceOracleReader) GetL1Fee(ctx context.Context, opts *bind.CallOptions, req *GetL1FeeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gaspriceoracle: getL1Fee: %w", err)
	}

	calldata, err := EncodeGetL1Fee(req.UnsignedTx)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: getL1Fee: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: getL1Fee: %w", err)
	}

	out, err := DecodeGetL1Fee(data)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: getL1Fee: %w", err)
	}

	return out, nil
}

// GetL1FeeUpperBound returns the oracle's size-only L1 fee bound (covering about 99.99% of txs) at opts.Block, and reverts before Fjord.
func (r *GasPriceOracleReader) GetL1FeeUpperBound(ctx context.Context, opts *bind.CallOptions, req *GetL1FeeUpperBoundRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gaspriceoracle: getL1FeeUpperBound: %w", err)
	}

	calldata, err := EncodeGetL1FeeUpperBound(req.UnsignedTxSize)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: getL1FeeUpperBound: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: getL1FeeUpperBound: %w", err)
	}

	out, err := DecodeGetL1FeeUpperBound(data)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: getL1FeeUpperBound: %w", err)
	}

	return out, nil
}

// GetOperatorFee returns the operator fee for req.Gas at opts.Block under that block's fork rules (0 before Isthmus).
func (r *GasPriceOracleReader) GetOperatorFee(ctx context.Context, opts *bind.CallOptions, req *GetOperatorFeeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gaspriceoracle: getOperatorFee: %w", err)
	}

	calldata, err := EncodeGetOperatorFee(req.Gas)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: getOperatorFee: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: getOperatorFee: %w", err)
	}

	out, err := DecodeGetOperatorFee(data)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: getOperatorFee: %w", err)
	}

	return out, nil
}

// IsFjord reports whether the chain has activated Fjord at opts.Block.
func (r *GasPriceOracleReader) IsFjord(ctx context.Context, opts *bind.CallOptions, req *IsFjordRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("gaspriceoracle: isFjord: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeIsFjord())
	if err != nil {
		return false, fmt.Errorf("gaspriceoracle: isFjord: %w", err)
	}

	out, err := DecodeIsFjord(data)
	if err != nil {
		return false, fmt.Errorf("gaspriceoracle: isFjord: %w", err)
	}

	return out, nil
}

// IsIsthmus reports whether the chain has activated Isthmus at opts.Block.
func (r *GasPriceOracleReader) IsIsthmus(ctx context.Context, opts *bind.CallOptions, req *IsIsthmusRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("gaspriceoracle: isIsthmus: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeIsIsthmus())
	if err != nil {
		return false, fmt.Errorf("gaspriceoracle: isIsthmus: %w", err)
	}

	out, err := DecodeIsIsthmus(data)
	if err != nil {
		return false, fmt.Errorf("gaspriceoracle: isIsthmus: %w", err)
	}

	return out, nil
}

// IsJovian reports whether the chain has activated Jovian at opts.Block, and reverts on oracles older than 1.6.0.
func (r *GasPriceOracleReader) IsJovian(ctx context.Context, opts *bind.CallOptions, req *IsJovianRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("gaspriceoracle: isJovian: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeIsJovian())
	if err != nil {
		return false, fmt.Errorf("gaspriceoracle: isJovian: %w", err)
	}

	out, err := DecodeIsJovian(data)
	if err != nil {
		return false, fmt.Errorf("gaspriceoracle: isJovian: %w", err)
	}

	return out, nil
}

// QuoteTx prices req.Tx's SigningPayload and operator fees in one batch at opts.Block, or the number its tag (latest when empty) resolves to first.
// Pending is rejected, and only Block is read from opts.
func (r *GasPriceOracleReader) QuoteTx(ctx context.Context, opts *bind.CallOptions, req *QuoteTxRequest) (*TxFeeQuote, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gaspriceoracle: quoteTx: %w", err)
	}

	unsigned, err := req.Tx.SigningPayload()
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: quoteTx: %w", err)
	}
	l1Calldata, err := EncodeGetL1Fee(unsigned)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: quoteTx: %w", err)
	}
	limitCalldata, err := EncodeGetOperatorFee(req.Tx.Gas())
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: quoteTx: %w", err)
	}

	block := ""
	if opts != nil {
		block = opts.Block
	}
	if block == rpc.BlockTagPending {
		return nil, fmt.Errorf("gaspriceoracle: quoteTx: %w: pending has no fixed state to pin the calls to; use latest or a block number", bind.ErrInvalidOptions)
	}
	if _, err := encoding.Hex.DecodeUint64(block); err != nil {
		if block == "" {
			block = rpc.BlockTagLatest
		}
		var header core.Block
		if err := r.c.Call(ctx, rpc.ETHGetBlockByNumber("block", block, false, &header)); err != nil {
			return nil, fmt.Errorf("gaspriceoracle: quoteTx: %w", err)
		}
		if !header.Found() {
			return nil, fmt.Errorf("gaspriceoracle: quoteTx: block %s not found", block)
		}
		block = encoding.Hex.EncodeUint64(header.Number)
	}

	var l1Hex, limitHex, estimateHex string
	elems := rpc.Elements{}
	elems.With(rpc.ETHCall("l1Fee", rpc.NewCallArgs("", "", encoding.Hex.EncodePrefixed(l1Calldata)).WithTo(req.Contract.String()), block, nil, &l1Hex))
	elems.With(rpc.ETHCall("operatorFeeLimit", rpc.NewCallArgs("", "", encoding.Hex.EncodePrefixed(limitCalldata)).WithTo(req.Contract.String()), block, nil, &limitHex))
	if req.GasEstimate > 0 {
		estimateCalldata, err := EncodeGetOperatorFee(req.GasEstimate)
		if err != nil {
			return nil, fmt.Errorf("gaspriceoracle: quoteTx: %w", err)
		}
		elems.With(rpc.ETHCall("operatorFeeEstimate", rpc.NewCallArgs("", "", encoding.Hex.EncodePrefixed(estimateCalldata)).WithTo(req.Contract.String()), block, nil, &estimateHex))
	}
	if err := r.c.Batch(ctx, elems); err != nil {
		return nil, fmt.Errorf("gaspriceoracle: quoteTx: %w", err)
	}

	l1Data, err := encoding.Hex.Decode(l1Hex)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: quoteTx: l1Fee: %w", err)
	}
	l1Fee, err := DecodeGetL1Fee(l1Data)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: quoteTx: %w", err)
	}
	limitData, err := encoding.Hex.Decode(limitHex)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: quoteTx: operatorFeeLimit: %w", err)
	}
	operatorFeeLimit, err := DecodeGetOperatorFee(limitData)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: quoteTx: %w", err)
	}
	var operatorFeeEstimate *big.Int
	if req.GasEstimate > 0 {
		estimateData, err := encoding.Hex.Decode(estimateHex)
		if err != nil {
			return nil, fmt.Errorf("gaspriceoracle: quoteTx: operatorFeeEstimate: %w", err)
		}
		operatorFeeEstimate, err = DecodeGetOperatorFee(estimateData)
		if err != nil {
			return nil, fmt.Errorf("gaspriceoracle: quoteTx: %w", err)
		}
	}

	return NewTxFeeQuote(block, l1Fee, operatorFeeLimit, operatorFeeEstimate), nil
}

// SendMaxValue returns Balance − MaxFee − getL1FeeUpperBound(len(SigningPayload)) × (100 + L1BufferPct) / 100 − getOperatorFee(gasLimit), batched at opts.Block like QuoteTx.
// The bound is empirical and the L1 price can rise before inclusion, so re-check the final signed tx with QuoteTx.
func (r *GasPriceOracleReader) SendMaxValue(ctx context.Context, opts *bind.CallOptions, req *SendMaxValueRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gaspriceoracle: sendMaxValue: %w", err)
	}

	unsigned, err := req.Tx.SigningPayload()
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: sendMaxValue: %w", err)
	}
	boundCalldata, err := EncodeGetL1FeeUpperBound(uint64(len(unsigned)))
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: sendMaxValue: %w", err)
	}
	limitCalldata, err := EncodeGetOperatorFee(req.Tx.Gas())
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: sendMaxValue: %w", err)
	}

	block := ""
	if opts != nil {
		block = opts.Block
	}
	if block == rpc.BlockTagPending {
		return nil, fmt.Errorf("gaspriceoracle: sendMaxValue: %w: pending has no fixed state to pin the calls to; use latest or a block number", bind.ErrInvalidOptions)
	}
	if _, err := encoding.Hex.DecodeUint64(block); err != nil {
		if block == "" {
			block = rpc.BlockTagLatest
		}
		var header core.Block
		if err := r.c.Call(ctx, rpc.ETHGetBlockByNumber("block", block, false, &header)); err != nil {
			return nil, fmt.Errorf("gaspriceoracle: sendMaxValue: %w", err)
		}
		if !header.Found() {
			return nil, fmt.Errorf("gaspriceoracle: sendMaxValue: block %s not found", block)
		}
		block = encoding.Hex.EncodeUint64(header.Number)
	}

	var boundHex, limitHex string
	elems := rpc.Elements{}
	elems.With(rpc.ETHCall("l1FeeUpperBound", rpc.NewCallArgs("", "", encoding.Hex.EncodePrefixed(boundCalldata)).WithTo(req.Contract.String()), block, nil, &boundHex))
	elems.With(rpc.ETHCall("operatorFeeLimit", rpc.NewCallArgs("", "", encoding.Hex.EncodePrefixed(limitCalldata)).WithTo(req.Contract.String()), block, nil, &limitHex))
	if err := r.c.Batch(ctx, elems); err != nil {
		return nil, fmt.Errorf("gaspriceoracle: sendMaxValue: %w", err)
	}

	boundData, err := encoding.Hex.Decode(boundHex)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: sendMaxValue: l1FeeUpperBound: %w", err)
	}
	bound, err := DecodeGetL1FeeUpperBound(boundData)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: sendMaxValue: %w", err)
	}
	limitData, err := encoding.Hex.Decode(limitHex)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: sendMaxValue: operatorFeeLimit: %w", err)
	}
	operatorFeeLimit, err := DecodeGetOperatorFee(limitData)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: sendMaxValue: %w", err)
	}

	l1 := new(big.Int).Mul(bound, new(big.Int).Add(big.NewInt(100), new(big.Int).SetUint64(req.L1BufferPct)))
	l1.Quo(l1, big.NewInt(100))

	value := new(big.Int).Sub(req.Balance, req.Tx.MaxFee())
	value.Sub(value, l1)
	value.Sub(value, operatorFeeLimit)
	if !ops.BigIsPositive(value) {
		return nil, fmt.Errorf("%w: balance %s, max fee %s, L1 budget %s, operator fee %s", ErrInsufficientBalance, req.Balance, req.Tx.MaxFee(), l1, operatorFeeLimit)
	}

	return value, nil
}

// ReceiptFee returns what req.Receipt's sender paid: gasUsed × effectiveGasPrice, the receipt's l1Fee, and the operator fee on gasUsed.
// The operator fee is 0 without operatorFeeScalar and operatorFeeConstant, otherwise getOperatorFee(gasUsed) at the receipt's block, which needs that block's state.
func (r *GasPriceOracleReader) ReceiptFee(ctx context.Context, req *ReceiptFeeRequest) (*ReceiptFee, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gaspriceoracle: receiptFee: %w", err)
	}
	receipt := req.Receipt

	if receipt.Type == 0x7e {
		return nil, fmt.Errorf("gaspriceoracle: receiptFee: %w: %s", ErrDepositTx, receipt.TxHash)
	}
	if receipt.EffectiveGasPrice == nil {
		return nil, fmt.Errorf("gaspriceoracle: receiptFee: %w: receipt has no effectiveGasPrice", bind.ErrInvalidRequest)
	}

	fields, err := DecodeReceiptFields(receipt)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: receiptFee: %w", err)
	}
	if fields.L1Fee == nil {
		return nil, fmt.Errorf("gaspriceoracle: receiptFee: %w: %s", ErrMissingL1Fee, receipt.TxHash)
	}

	operatorFee := new(big.Int)
	if fields.OperatorFeeScalar != nil || fields.OperatorFeeConstant != nil {
		operatorFee, err = r.GetOperatorFee(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewGetOperatorFeeRequest(req.Contract, receipt.GasUsed))
		if err != nil {
			return nil, fmt.Errorf("gaspriceoracle: receiptFee: %w", err)
		}
	}

	execution := ops.BigMul(new(big.Int).SetUint64(receipt.GasUsed), receipt.EffectiveGasPrice)
	return NewReceiptFee(execution, fields.L1Fee, operatorFee), nil
}
