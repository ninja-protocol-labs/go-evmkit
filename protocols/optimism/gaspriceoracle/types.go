package gaspriceoracle

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
)

// GetL1FeeRequest is getL1Fee(UnsignedTx)'s input on Contract; UnsignedTx is a transaction's SigningPayload.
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

// GetL1FeeUpperBoundRequest is getL1FeeUpperBound(UnsignedTxSize)'s input on Contract; UnsignedTxSize is len(SigningPayload), not the signed length.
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

// QuoteTxRequest asks the oracle at Contract for Tx's L1 and operator fees; Tx is a packed, possibly unsigned transaction.
// GasEstimate is the unbuffered gas estimate for the displayed operator fee; 0 skips it.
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
	// L1Fee is getL1Fee(SigningPayload) at Block; the charge uses the including block's L1 prices, so it can differ.
	L1Fee *big.Int
	// OperatorFeeLimit is getOperatorFee(gasLimit), what the txpool reserves.
	OperatorFeeLimit *big.Int
	// OperatorFeeEstimate is getOperatorFee(GasEstimate) for display; nil when GasEstimate was 0.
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
// Tx is the final envelope (nonce, gas, fees, to, data) with its value set to Balance; L1BufferPct is the headroom on the L1 upper bound.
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

	if r.Balance == nil || r.Balance.Sign() < 0 {
		return fmt.Errorf("%w: balance is nil or negative", bind.ErrInvalidRequest)
	}

	if r.Tx.Amount().Cmp(r.Balance) != 0 {
		return fmt.Errorf("%w: tx value %s is not the balance %s", bind.ErrInvalidRequest, r.Tx.Amount(), r.Balance)
	}

	return nil
}

// ReceiptFeeRequest asks for the fees Receipt's sender paid, using the oracle at Contract for the operator fee.
type ReceiptFeeRequest struct {
	Contract *types.Address
	Receipt  *tx.Receipt
}

func NewReceiptFeeRequest(contract *types.Address, receipt *tx.Receipt) *ReceiptFeeRequest {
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
		Total:     new(big.Int).Add(new(big.Int).Add(execution, l1), operator),
	}
}
