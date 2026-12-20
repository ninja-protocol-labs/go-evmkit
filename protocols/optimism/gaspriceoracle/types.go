package gaspriceoracle

import (
	"encoding/json/v2"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// GetL1FeeRequest is getL1Fee(UnsignedTx)'s input on Contract, where UnsignedTx is a transaction's SigningPayload.
type GetL1FeeRequest struct {
	Contract   *types.Address
	UnsignedTx []byte
}

func NewGetL1FeeRequest(contract *types.Address, unsignedTx []byte) *GetL1FeeRequest {
	return &GetL1FeeRequest{
		Contract:   contract,
		UnsignedTx: unsignedTx,
	}
}

func (r *GetL1FeeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.UnsignedTx) == 0 {
		return fmt.Errorf("%w: unsigned tx is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// GetL1FeeUpperBoundRequest is getL1FeeUpperBound(UnsignedTxSize)'s input on Contract, where UnsignedTxSize is len(SigningPayload), not the signed length.
type GetL1FeeUpperBoundRequest struct {
	Contract       *types.Address
	UnsignedTxSize uint64
}

func NewGetL1FeeUpperBoundRequest(contract *types.Address, unsignedTxSize uint64) *GetL1FeeUpperBoundRequest {
	return &GetL1FeeUpperBoundRequest{
		Contract:       contract,
		UnsignedTxSize: unsignedTxSize,
	}
}

func (r *GetL1FeeUpperBoundRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.UnsignedTxSize == 0 {
		return fmt.Errorf("%w: unsigned tx size is 0", bind.ErrInvalidRequest)
	}

	return nil
}

// GetOperatorFeeRequest is getOperatorFee(Gas)'s input on Contract.
type GetOperatorFeeRequest struct {
	Contract *types.Address
	Gas      uint64
}

func NewGetOperatorFeeRequest(contract *types.Address, gas uint64) *GetOperatorFeeRequest {
	return &GetOperatorFeeRequest{
		Contract: contract,
		Gas:      gas,
	}
}

func (r *GetOperatorFeeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

type IsFjordRequest struct {
	Contract *types.Address
}

func NewIsFjordRequest(contract *types.Address) *IsFjordRequest {
	return &IsFjordRequest{
		Contract: contract,
	}
}

func (r *IsFjordRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

type IsIsthmusRequest struct {
	Contract *types.Address
}

func NewIsIsthmusRequest(contract *types.Address) *IsIsthmusRequest {
	return &IsIsthmusRequest{
		Contract: contract,
	}
}

func (r *IsIsthmusRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

type IsJovianRequest struct {
	Contract *types.Address
}

func NewIsJovianRequest(contract *types.Address) *IsJovianRequest {
	return &IsJovianRequest{
		Contract: contract,
	}
}

func (r *IsJovianRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// QuoteTxRequest asks the oracle at Contract for the L1 and operator fees of Tx, a packed and possibly unsigned transaction.
// GasEstimate is the unbuffered gas estimate for the displayed operator fee, and 0 skips it.
type QuoteTxRequest struct {
	Contract    *types.Address
	Tx          core.Transaction
	GasEstimate uint64
}

func NewQuoteTxRequest(contract *types.Address, txn core.Transaction, gasEstimate uint64) *QuoteTxRequest {
	return &QuoteTxRequest{
		Contract:    contract,
		Tx:          txn,
		GasEstimate: gasEstimate,
	}
}

func (r *QuoteTxRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Tx == nil {
		return fmt.Errorf("%w: tx is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// TxFeeQuote is the oracle's answer for one transaction, all read at Block.
type TxFeeQuote struct {
	// Block is the block parameter every call ran against.
	Block string
	// L1Fee is getL1Fee(SigningPayload) at Block, which can differ from the charge priced at the including block's L1 prices.
	L1Fee *big.Int
	// OperatorFeeLimit is getOperatorFee(gasLimit), what the txpool reserves.
	OperatorFeeLimit *big.Int
	// OperatorFeeEstimate is getOperatorFee(GasEstimate) for display, or nil when GasEstimate was 0.
	OperatorFeeEstimate *big.Int
}

func NewTxFeeQuote(block string, l1Fee, operatorFeeLimit, operatorFeeEstimate *big.Int) *TxFeeQuote {
	return &TxFeeQuote{
		Block:               block,
		L1Fee:               l1Fee,
		OperatorFeeLimit:    operatorFeeLimit,
		OperatorFeeEstimate: operatorFeeEstimate,
	}
}

// BalanceBudget returns Amount + MaxFee + L1Fee × (100 + l1BufferPct) / 100 + OperatorFeeLimit for txn: the txpool's balance check with headroom on the L1 part.
func (q *TxFeeQuote) BalanceBudget(txn core.Transaction, l1BufferPct uint64) (*big.Int, error) {
	if q == nil || q.L1Fee == nil || q.OperatorFeeLimit == nil {
		return nil, fmt.Errorf("gaspriceoracle: balanceBudget: %w: quote is incomplete", bind.ErrInvalidRequest)
	}
	if txn == nil {
		return nil, fmt.Errorf("gaspriceoracle: balanceBudget: %w: tx is nil", bind.ErrInvalidRequest)
	}

	l1 := new(big.Int).Mul(q.L1Fee, new(big.Int).Add(big.NewInt(100), new(big.Int).SetUint64(l1BufferPct)))
	l1.Quo(l1, big.NewInt(100))

	budget := txn.Amount()
	budget.Add(budget, txn.MaxFee())
	budget.Add(budget, l1)
	budget.Add(budget, q.OperatorFeeLimit)
	return budget, nil
}

// SendMaxValueRequest asks how much of Balance Tx can send once the oracle at Contract has priced it.
// Tx is the final envelope (nonce, gas, fees, to, data) with value set to Balance, and L1BufferPct is the headroom on the L1 upper bound.
type SendMaxValueRequest struct {
	Contract    *types.Address
	Tx          core.Transaction
	Balance     *big.Int
	L1BufferPct uint64
}

func NewSendMaxValueRequest(contract *types.Address, txn core.Transaction, balance *big.Int, l1BufferPct uint64) *SendMaxValueRequest {
	return &SendMaxValueRequest{
		Contract:    contract,
		Tx:          txn,
		Balance:     balance,
		L1BufferPct: l1BufferPct,
	}
}

func (r *SendMaxValueRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Tx == nil {
		return fmt.Errorf("%w: tx is nil", bind.ErrInvalidRequest)
	}

	if r.Balance == nil || ops.BigIsNegative(r.Balance) {
		return fmt.Errorf("%w: balance is nil or negative", bind.ErrInvalidRequest)
	}

	if !ops.BigEq(r.Tx.Amount(), r.Balance) {
		return fmt.Errorf("%w: tx value %s is not the balance %s", bind.ErrInvalidRequest, r.Tx.Amount(), r.Balance)
	}

	return nil
}

// ReceiptFeeRequest asks for the fees Receipt's sender paid, using the oracle at Contract for the operator fee.
type ReceiptFeeRequest struct {
	Contract *types.Address
	Receipt  *core.Receipt
}

func NewReceiptFeeRequest(contract *types.Address, receipt *core.Receipt) *ReceiptFeeRequest {
	return &ReceiptFeeRequest{
		Contract: contract,
		Receipt:  receipt,
	}
}

func (r *ReceiptFeeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Receipt == nil {
		return fmt.Errorf("%w: receipt is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ReceiptFee is what an included OP Stack transaction cost its sender, whether or not it reverted.
type ReceiptFee struct {
	// Execution is gasUsed × effectiveGasPrice.
	Execution *big.Int
	// L1 is the receipt's l1Fee.
	L1 *big.Int
	// Operator is the operator fee on gasUsed under the including block's rules.
	Operator *big.Int
	// Total is Execution + L1 + Operator.
	Total *big.Int
}

func NewReceiptFee(execution, l1, operator *big.Int) *ReceiptFee {
	return &ReceiptFee{
		Execution: execution,
		L1:        l1,
		Operator:  operator,
		Total:     ops.BigAdd(ops.BigAdd(execution, l1), operator),
	}
}

// ReceiptFields holds the OP Stack fields of a receipt, each nil (or "") when the receipt omits it.
type ReceiptFields struct {
	L1GasPrice            *big.Int
	L1GasUsed             *big.Int
	L1Fee                 *big.Int
	L1FeeScalar           string // Bedrock's decimal scalar; replaced by L1BaseFeeScalar and L1BlobBaseFeeScalar from Ecotone
	L1BlobBaseFee         *big.Int
	L1BaseFeeScalar       *big.Int
	L1BlobBaseFeeScalar   *big.Int
	OperatorFeeScalar     *big.Int
	OperatorFeeConstant   *big.Int
	DAFootprintGasScalar  *big.Int
	DepositNonce          *big.Int
	DepositReceiptVersion *big.Int
}

// DecodeReceiptFields decodes the OP Stack fields from receipt.Raw.
func DecodeReceiptFields(receipt *core.Receipt) (*ReceiptFields, error) {
	if receipt == nil {
		return nil, fmt.Errorf("gaspriceoracle: decodeReceiptFields: receipt is nil")
	}

	var j struct {
		L1GasPrice            *string `json:"l1GasPrice"`
		L1GasUsed             *string `json:"l1GasUsed"`
		L1Fee                 *string `json:"l1Fee"`
		L1FeeScalar           *string `json:"l1FeeScalar"`
		L1BlobBaseFee         *string `json:"l1BlobBaseFee"`
		L1BaseFeeScalar       *string `json:"l1BaseFeeScalar"`
		L1BlobBaseFeeScalar   *string `json:"l1BlobBaseFeeScalar"`
		OperatorFeeScalar     *string `json:"operatorFeeScalar"`
		OperatorFeeConstant   *string `json:"operatorFeeConstant"`
		DAFootprintGasScalar  *string `json:"daFootprintGasScalar"`
		DepositNonce          *string `json:"depositNonce"`
		DepositReceiptVersion *string `json:"depositReceiptVersion"`
	}
	if err := json.Unmarshal(receipt.Raw, &j); err != nil {
		return nil, fmt.Errorf("gaspriceoracle: decodeReceiptFields: %w", err)
	}

	var out ReceiptFields
	for _, f := range []struct {
		name string
		src  *string
		dst  **big.Int
	}{
		{"l1GasPrice", j.L1GasPrice, &out.L1GasPrice},
		{"l1GasUsed", j.L1GasUsed, &out.L1GasUsed},
		{"l1Fee", j.L1Fee, &out.L1Fee},
		{"l1BlobBaseFee", j.L1BlobBaseFee, &out.L1BlobBaseFee},
		{"l1BaseFeeScalar", j.L1BaseFeeScalar, &out.L1BaseFeeScalar},
		{"l1BlobBaseFeeScalar", j.L1BlobBaseFeeScalar, &out.L1BlobBaseFeeScalar},
		{"operatorFeeScalar", j.OperatorFeeScalar, &out.OperatorFeeScalar},
		{"operatorFeeConstant", j.OperatorFeeConstant, &out.OperatorFeeConstant},
		{"daFootprintGasScalar", j.DAFootprintGasScalar, &out.DAFootprintGasScalar},
		{"depositNonce", j.DepositNonce, &out.DepositNonce},
		{"depositReceiptVersion", j.DepositReceiptVersion, &out.DepositReceiptVersion},
	} {
		if f.src == nil {
			continue
		}
		v, err := encoding.Hex.DecodeBig(*f.src)
		if err != nil {
			return nil, fmt.Errorf("gaspriceoracle: decodeReceiptFields: %s: %w", f.name, err)
		}
		*f.dst = v
	}
	if j.L1FeeScalar != nil {
		out.L1FeeScalar = *j.L1FeeScalar
	}
	return &out, nil
}
