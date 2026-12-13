// Package gaspriceoracle is a client for the OP Stack GasPriceOracle predeploy, which prices the L1 data fee and operator fee
// an OP Stack chain charges outside gas, plus quote, send-max and receipt settlement helpers built on it.
package gaspriceoracle

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var (
	// ErrInsufficientBalance the balance does not cover the transaction's fee budget, so there is nothing left to send.
	ErrInsufficientBalance = errors.New("gaspriceoracle: balance does not cover the fee budget")
	// ErrDepositTx the receipt is for a deposit transaction (type 0x7e), which pays no L2, L1 or operator fee.
	ErrDepositTx = errors.New("gaspriceoracle: deposit transactions pay no fees")
	// ErrMissingL1Fee the receipt has no l1Fee field, so it did not come from an OP Stack node.
	ErrMissingL1Fee = errors.New("gaspriceoracle: receipt has no l1Fee")
)

// IGasPriceOracle mirrors the GasPriceOracle functions a wallet needs in solidity/interfaces/IGasPriceOracle.sol, plus fee helpers.
type IGasPriceOracle interface {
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

var _ IGasPriceOracle = (*GasPriceOracle)(nil)

// GasPriceOracle calls the GasPriceOracle at each request's Contract over a Client.
type GasPriceOracle struct {
	c rpc.Client
}

// New returns a GasPriceOracle calling via cli.
func New(cli rpc.Client) *GasPriceOracle {
	return &GasPriceOracle{
		c: cli,
	}
}

// GetL1Fee returns the L1 data fee for req.UnsignedTx at opts.Block; the oracle adds the signature's 68 bytes itself.
func (g *GasPriceOracle) GetL1Fee(ctx context.Context, opts *bind.CallOptions, req *GetL1FeeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gaspriceoracle: getL1Fee: %w", err)
	}

	calldata, err := EncodeGetL1Fee(req.UnsignedTx)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: getL1Fee: %w", err)
	}

	data, err := bind.Call(ctx, g.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: getL1Fee: %w", err)
	}

	out, err := DecodeGetL1Fee(data)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: getL1Fee: %w", err)
	}

	return out, nil
}

// GetL1FeeUpperBound returns the oracle's size-only L1 fee bound (covering about 99.99% of txs) at opts.Block; it reverts before Fjord.
func (g *GasPriceOracle) GetL1FeeUpperBound(ctx context.Context, opts *bind.CallOptions, req *GetL1FeeUpperBoundRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gaspriceoracle: getL1FeeUpperBound: %w", err)
	}

	calldata, err := EncodeGetL1FeeUpperBound(req.UnsignedTxSize)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: getL1FeeUpperBound: %w", err)
	}

	data, err := bind.Call(ctx, g.c, opts, req.Contract, calldata)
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
func (g *GasPriceOracle) GetOperatorFee(ctx context.Context, opts *bind.CallOptions, req *GetOperatorFeeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gaspriceoracle: getOperatorFee: %w", err)
	}

	calldata, err := EncodeGetOperatorFee(req.Gas)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: getOperatorFee: %w", err)
	}

	data, err := bind.Call(ctx, g.c, opts, req.Contract, calldata)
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
func (g *GasPriceOracle) IsFjord(ctx context.Context, opts *bind.CallOptions, req *IsFjordRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("gaspriceoracle: isFjord: %w", err)
	}

	data, err := bind.Call(ctx, g.c, opts, req.Contract, EncodeIsFjord())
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
func (g *GasPriceOracle) IsIsthmus(ctx context.Context, opts *bind.CallOptions, req *IsIsthmusRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("gaspriceoracle: isIsthmus: %w", err)
	}

	data, err := bind.Call(ctx, g.c, opts, req.Contract, EncodeIsIsthmus())
	if err != nil {
		return false, fmt.Errorf("gaspriceoracle: isIsthmus: %w", err)
	}

	out, err := DecodeIsIsthmus(data)
	if err != nil {
		return false, fmt.Errorf("gaspriceoracle: isIsthmus: %w", err)
	}

	return out, nil
}

// IsJovian reports whether the chain has activated Jovian at opts.Block; oracles older than 1.6.0 revert.
func (g *GasPriceOracle) IsJovian(ctx context.Context, opts *bind.CallOptions, req *IsJovianRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("gaspriceoracle: isJovian: %w", err)
	}

	data, err := bind.Call(ctx, g.c, opts, req.Contract, EncodeIsJovian())
	if err != nil {
		return false, fmt.Errorf("gaspriceoracle: isJovian: %w", err)
	}

	out, err := DecodeIsJovian(data)
	if err != nil {
		return false, fmt.Errorf("gaspriceoracle: isJovian: %w", err)
	}

	return out, nil
}

// QuoteTx prices req.Tx's SigningPayload and its operator fees in one batch at a single block number: opts.Block if it is one,
// otherwise the number its tag (latest when empty) resolves to first; pending is rejected. Only Block is read from opts.
func (g *GasPriceOracle) QuoteTx(ctx context.Context, opts *bind.CallOptions, req *QuoteTxRequest) (*TxFeeQuote, error) {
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
		var header map[string]any
		if err := g.c.Call(ctx, rpc.ETHGetBlockByNumber("block", block, false, &header)); err != nil {
			return nil, fmt.Errorf("gaspriceoracle: quoteTx: %w", err)
		}
		number, ok := header["number"].(string)
		if !ok {
			return nil, fmt.Errorf("gaspriceoracle: quoteTx: block %s has no number", block)
		}
		block = number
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
	if err := g.c.Batch(ctx, elems); err != nil {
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

// SendMaxValue returns Balance − MaxFee − getL1FeeUpperBound(len(SigningPayload)) × (100 + L1BufferPct) / 100 − getOperatorFee(gasLimit),
// read in one batch at one block number, resolved from opts.Block like QuoteTx; only Block is read from opts.
// The bound is empirical and the L1 price can rise before inclusion, so re-check the final signed tx with QuoteTx.
func (g *GasPriceOracle) SendMaxValue(ctx context.Context, opts *bind.CallOptions, req *SendMaxValueRequest) (*big.Int, error) {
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
		var header map[string]any
		if err := g.c.Call(ctx, rpc.ETHGetBlockByNumber("block", block, false, &header)); err != nil {
			return nil, fmt.Errorf("gaspriceoracle: sendMaxValue: %w", err)
		}
		number, ok := header["number"].(string)
		if !ok {
			return nil, fmt.Errorf("gaspriceoracle: sendMaxValue: block %s has no number", block)
		}
		block = number
	}

	var boundHex, limitHex string
	elems := rpc.Elements{}
	elems.With(rpc.ETHCall("l1FeeUpperBound", rpc.NewCallArgs("", "", encoding.Hex.EncodePrefixed(boundCalldata)).WithTo(req.Contract.String()), block, nil, &boundHex))
	elems.With(rpc.ETHCall("operatorFeeLimit", rpc.NewCallArgs("", "", encoding.Hex.EncodePrefixed(limitCalldata)).WithTo(req.Contract.String()), block, nil, &limitHex))
	if err := g.c.Batch(ctx, elems); err != nil {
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
	if value.Sign() <= 0 {
		return nil, fmt.Errorf("%w: balance %s, max fee %s, L1 budget %s, operator fee %s", ErrInsufficientBalance, req.Balance, req.Tx.MaxFee(), l1, operatorFeeLimit)
	}

	return value, nil
}

// ReceiptFee returns what req.Receipt's sender paid: gasUsed × effectiveGasPrice, the receipt's l1Fee, and the operator fee on gasUsed.
// The operator fee is 0 without an RPC when the receipt carries neither operatorFeeScalar nor operatorFeeConstant; otherwise it is
// getOperatorFee(gasUsed) read at the receipt's block, which needs that block's state on the node.
func (g *GasPriceOracle) ReceiptFee(ctx context.Context, req *ReceiptFeeRequest) (*ReceiptFee, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("gaspriceoracle: receiptFee: %w", err)
	}
	receipt := req.Receipt

	if typ, ok := receipt.Raw["type"].(string); ok && typ == "0x7e" {
		return nil, fmt.Errorf("gaspriceoracle: receiptFee: %w: %s", ErrDepositTx, receipt.TxHash)
	}
	if receipt.EffectiveGasPrice == nil {
		return nil, fmt.Errorf("gaspriceoracle: receiptFee: %w: receipt has no effectiveGasPrice", bind.ErrInvalidRequest)
	}

	l1Hex, ok := receipt.Raw["l1Fee"].(string)
	if !ok {
		return nil, fmt.Errorf("gaspriceoracle: receiptFee: %w: %s", ErrMissingL1Fee, receipt.TxHash)
	}
	l1Fee, err := encoding.Hex.DecodeBig(l1Hex)
	if err != nil {
		return nil, fmt.Errorf("gaspriceoracle: receiptFee: l1Fee: %w", err)
	}

	operatorFee := new(big.Int)
	if receipt.Raw["operatorFeeScalar"] != nil || receipt.Raw["operatorFeeConstant"] != nil {
		operatorFee, err = g.GetOperatorFee(ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewGetOperatorFeeRequest(req.Contract, receipt.GasUsed))
		if err != nil {
			return nil, fmt.Errorf("gaspriceoracle: receiptFee: %w", err)
		}
	}

	execution := new(big.Int).Mul(new(big.Int).SetUint64(receipt.GasUsed), receipt.EffectiveGasPrice)
	return NewReceiptFee(execution, l1Fee, operatorFee), nil
}
