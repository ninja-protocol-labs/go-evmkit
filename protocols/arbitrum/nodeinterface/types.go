package nodeinterface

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

// GasEstimateComponents is gasEstimateComponents' result: the full gas estimate, the part of it paying for L1 posting, and the prices used.
type GasEstimateComponents struct {
	GasEstimate       uint64
	GasEstimateForL1  uint64
	BaseFee           *big.Int
	L1BaseFeeEstimate *big.Int
}

func NewGasEstimateComponents(gasEstimate, gasEstimateForL1 uint64, baseFee, l1BaseFeeEstimate *big.Int) *GasEstimateComponents {
	return &GasEstimateComponents{
		GasEstimate:       gasEstimate,
		GasEstimateForL1:  gasEstimateForL1,
		BaseFee:           baseFee,
		L1BaseFeeEstimate: l1BaseFeeEstimate,
	}
}

// GasEstimateL1Component is gasEstimateL1Component's result: the L1 posting gas alone and the prices used.
type GasEstimateL1Component struct {
	GasEstimateForL1  uint64
	BaseFee           *big.Int
	L1BaseFeeEstimate *big.Int
}

func NewGasEstimateL1Component(gasEstimateForL1 uint64, baseFee, l1BaseFeeEstimate *big.Int) *GasEstimateL1Component {
	return &GasEstimateL1Component{
		GasEstimateForL1:  gasEstimateForL1,
		BaseFee:           baseFee,
		L1BaseFeeEstimate: l1BaseFeeEstimate,
	}
}

// UnmarshalJSON decodes an eth_call result (hex return data) into c, so c can be a batch element's result.
func (c *GasEstimateL1Component) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("nodeinterface: gasEstimateL1Component result: %w", err)
	}
	returnData, err := encoding.Hex.Decode(raw)
	if err != nil {
		return fmt.Errorf("nodeinterface: gasEstimateL1Component result: %w", err)
	}
	decoded, err := DecodeGasEstimateL1Component(returnData)
	if err != nil {
		return err
	}
	*c = *decoded
	return nil
}

// GasEstimateComponentsRequest is gasEstimateComponents(to, contractCreation, data)'s input on the NodeInterface at Contract (usually DefaultNodeInterfaceAddress).
// To may be nil only when ContractCreation is set.
type GasEstimateComponentsRequest struct {
	Contract         *types.Address
	To               *types.Address
	ContractCreation bool
	Data             []byte
}

func NewGasEstimateComponentsRequest(contract, to *types.Address, contractCreation bool, data []byte) *GasEstimateComponentsRequest {
	return &GasEstimateComponentsRequest{
		Contract:         contract,
		To:               to,
		ContractCreation: contractCreation,
		Data:             data,
	}
}

func (r *GasEstimateComponentsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.To == nil && !r.ContractCreation {
		return fmt.Errorf("%w: to is nil", bind.ErrInvalidRequest)
	}

	if r.To != nil && r.To.Equal(r.Contract) {
		return fmt.Errorf("%w: to is the NodeInterface itself", bind.ErrInvalidRequest)
	}

	return nil
}

// GasEstimateL1ComponentRequest is gasEstimateL1Component(to, contractCreation, data)'s input on Contract, as in GasEstimateComponentsRequest.
type GasEstimateL1ComponentRequest struct {
	Contract         *types.Address
	To               *types.Address
	ContractCreation bool
	Data             []byte
}

func NewGasEstimateL1ComponentRequest(contract, to *types.Address, contractCreation bool, data []byte) *GasEstimateL1ComponentRequest {
	return &GasEstimateL1ComponentRequest{
		Contract:         contract,
		To:               to,
		ContractCreation: contractCreation,
		Data:             data,
	}
}

func (r *GasEstimateL1ComponentRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.To == nil && !r.ContractCreation {
		return fmt.Errorf("%w: to is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// AuthorizationPosterGasRequest asks the NodeInterface at Contract for the poster gas of AuthorizationList on a type-4 call to To with Data.
type AuthorizationPosterGasRequest struct {
	Contract          *types.Address
	To                *types.Address
	Data              []byte
	AuthorizationList core.AuthorizationList
}

func NewAuthorizationPosterGasRequest(contract, to *types.Address, data []byte, authorizationList core.AuthorizationList) *AuthorizationPosterGasRequest {
	return &AuthorizationPosterGasRequest{
		Contract:          contract,
		To:                to,
		Data:              data,
		AuthorizationList: authorizationList,
	}
}

func (r *AuthorizationPosterGasRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.To == nil {
		return fmt.Errorf("%w: to is nil", bind.ErrInvalidRequest)
	}

	if len(r.AuthorizationList) == 0 {
		return fmt.Errorf("%w: authorizationList is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// OutboxProof is constructOutboxProof's result: the L2→L1 send's hash, the outbox accumulator root, and the branch proving the send.
type OutboxProof struct {
	Send  *types.Hash
	Root  *types.Hash
	Proof []types.Hash
}

func NewOutboxProof(send, root *types.Hash, proof []types.Hash) *OutboxProof {
	return &OutboxProof{
		Send:  send,
		Root:  root,
		Proof: proof,
	}
}

// LegacyMessageBatchProof is legacyLookupMessageBatchProof's result for a pre-Nitro (classic) outgoing message.
type LegacyMessageBatchProof struct {
	Proof         []types.Hash
	Path          *big.Int
	L2Sender      *types.Address
	L1Dest        *types.Address
	L2Block       *big.Int
	L1Block       *big.Int
	Timestamp     *big.Int
	Amount        *big.Int
	CalldataForL1 []byte
}

func NewLegacyMessageBatchProof(proof []types.Hash, path *big.Int, l2Sender, l1Dest *types.Address, l2Block, l1Block, timestamp, amount *big.Int, calldataForL1 []byte) *LegacyMessageBatchProof {
	return &LegacyMessageBatchProof{
		Proof:         proof,
		Path:          path,
		L2Sender:      l2Sender,
		L1Dest:        l1Dest,
		L2Block:       l2Block,
		L1Block:       l1Block,
		Timestamp:     timestamp,
		Amount:        amount,
		CalldataForL1: calldataForL1,
	}
}

// L2BlockRange is l2BlockRangeForL1's result: the first and last L2 blocks that report a given L1 block number.
type L2BlockRange struct {
	FirstBlock uint64
	LastBlock  uint64
}

func NewL2BlockRange(firstBlock, lastBlock uint64) *L2BlockRange {
	return &L2BlockRange{
		FirstBlock: firstBlock,
		LastBlock:  lastBlock,
	}
}

// EstimateRetryableTicketRequest is estimateRetryableTicket's input on Contract, where a nil To retries as a contract creation.
type EstimateRetryableTicketRequest struct {
	Contract               *types.Address
	Sender                 *types.Address
	Deposit                *big.Int
	To                     *types.Address
	L2CallValue            *big.Int
	ExcessFeeRefundAddress *types.Address
	CallValueRefundAddress *types.Address
	Data                   []byte
}

func NewEstimateRetryableTicketRequest(contract, sender *types.Address, deposit *big.Int, to *types.Address, l2CallValue *big.Int, excessFeeRefundAddress, callValueRefundAddress *types.Address, data []byte) *EstimateRetryableTicketRequest {
	return &EstimateRetryableTicketRequest{
		Contract:               contract,
		Sender:                 sender,
		Deposit:                deposit,
		To:                     to,
		L2CallValue:            l2CallValue,
		ExcessFeeRefundAddress: excessFeeRefundAddress,
		CallValueRefundAddress: callValueRefundAddress,
		Data:                   data,
	}
}

func (r *EstimateRetryableTicketRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Sender == nil {
		return fmt.Errorf("%w: sender is nil", bind.ErrInvalidRequest)
	}

	if r.Deposit == nil {
		return fmt.Errorf("%w: deposit is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Deposit, 256) {
		return fmt.Errorf("%w: deposit is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.L2CallValue == nil {
		return fmt.Errorf("%w: l2CallValue is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.L2CallValue, 256) {
		return fmt.Errorf("%w: l2CallValue is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.ExcessFeeRefundAddress == nil {
		return fmt.Errorf("%w: excessFeeRefundAddress is nil", bind.ErrInvalidRequest)
	}

	if r.CallValueRefundAddress == nil {
		return fmt.Errorf("%w: callValueRefundAddress is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ConstructOutboxProofRequest is constructOutboxProof(size, leaf)'s input on Contract: Leaf is the send's position among Size sends.
type ConstructOutboxProofRequest struct {
	Contract *types.Address
	Size     uint64
	Leaf     uint64
}

func NewConstructOutboxProofRequest(contract *types.Address, size, leaf uint64) *ConstructOutboxProofRequest {
	return &ConstructOutboxProofRequest{
		Contract: contract,
		Size:     size,
		Leaf:     leaf,
	}
}

func (r *ConstructOutboxProofRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Leaf >= r.Size {
		return fmt.Errorf("%w: leaf %d is not below size %d", bind.ErrInvalidRequest, r.Leaf, r.Size)
	}

	return nil
}

// FindBatchContainingBlockRequest is findBatchContainingBlock(blockNum)'s input on Contract.
type FindBatchContainingBlockRequest struct {
	Contract *types.Address
	BlockNum uint64
}

func NewFindBatchContainingBlockRequest(contract *types.Address, blockNum uint64) *FindBatchContainingBlockRequest {
	return &FindBatchContainingBlockRequest{
		Contract: contract,
		BlockNum: blockNum,
	}
}

func (r *FindBatchContainingBlockRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GetL1ConfirmationsRequest is getL1Confirmations(blockHash)'s input on Contract.
type GetL1ConfirmationsRequest struct {
	Contract  *types.Address
	BlockHash *types.Hash
}

func NewGetL1ConfirmationsRequest(contract *types.Address, blockHash *types.Hash) *GetL1ConfirmationsRequest {
	return &GetL1ConfirmationsRequest{
		Contract:  contract,
		BlockHash: blockHash,
	}
}

func (r *GetL1ConfirmationsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.BlockHash == nil {
		return fmt.Errorf("%w: blockHash is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// LegacyLookupMessageBatchProofRequest is legacyLookupMessageBatchProof(batchNum, index)'s input on Contract.
type LegacyLookupMessageBatchProofRequest struct {
	Contract *types.Address
	BatchNum *big.Int
	Index    uint64
}

func NewLegacyLookupMessageBatchProofRequest(contract *types.Address, batchNum *big.Int, index uint64) *LegacyLookupMessageBatchProofRequest {
	return &LegacyLookupMessageBatchProofRequest{
		Contract: contract,
		BatchNum: batchNum,
		Index:    index,
	}
}

func (r *LegacyLookupMessageBatchProofRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.BatchNum == nil {
		return fmt.Errorf("%w: batchNum is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.BatchNum, 256) {
		return fmt.Errorf("%w: batchNum is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// NitroGenesisBlockRequest is nitroGenesisBlock()'s input on Contract.
type NitroGenesisBlockRequest struct {
	Contract *types.Address
}

func NewNitroGenesisBlockRequest(contract *types.Address) *NitroGenesisBlockRequest {
	return &NitroGenesisBlockRequest{
		Contract: contract,
	}
}

func (r *NitroGenesisBlockRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// BlockL1NumRequest is blockL1Num(l2BlockNum)'s input on Contract.
type BlockL1NumRequest struct {
	Contract   *types.Address
	L2BlockNum uint64
}

func NewBlockL1NumRequest(contract *types.Address, l2BlockNum uint64) *BlockL1NumRequest {
	return &BlockL1NumRequest{
		Contract:   contract,
		L2BlockNum: l2BlockNum,
	}
}

func (r *BlockL1NumRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// L2BlockRangeForL1Request is l2BlockRangeForL1(blockNum)'s input on Contract, where BlockNum is an L1 block number.
type L2BlockRangeForL1Request struct {
	Contract *types.Address
	BlockNum uint64
}

func NewL2BlockRangeForL1Request(contract *types.Address, blockNum uint64) *L2BlockRangeForL1Request {
	return &L2BlockRangeForL1Request{
		Contract: contract,
		BlockNum: blockNum,
	}
}

func (r *L2BlockRangeForL1Request) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ReceiptFields holds the Arbitrum fields of a receipt, with GasUsedForL1 and L1BlockNumber nil when the receipt omits them.
type ReceiptFields struct {
	GasUsedForL1  *big.Int // part of GasUsed paying for L1 posting
	L1BlockNumber *big.Int // L1 block number the L2 block was produced against
	Timeboosted   bool     // sequenced through the Timeboost express lane
}

// DecodeReceiptFields decodes the Arbitrum fields from receipt.Raw.
func DecodeReceiptFields(receipt *core.Receipt) (*ReceiptFields, error) {
	if receipt == nil {
		return nil, fmt.Errorf("nodeinterface: decodeReceiptFields: receipt is nil")
	}

	var j struct {
		GasUsedForL1  *string `json:"gasUsedForL1"`
		L1BlockNumber *string `json:"l1BlockNumber"`
		Timeboosted   bool    `json:"timeboosted"`
	}
	if err := json.Unmarshal(receipt.Raw, &j); err != nil {
		return nil, fmt.Errorf("nodeinterface: decodeReceiptFields: %w", err)
	}

	out := ReceiptFields{Timeboosted: j.Timeboosted}
	var err error
	if j.GasUsedForL1 != nil {
		if out.GasUsedForL1, err = encoding.Hex.DecodeBig(*j.GasUsedForL1); err != nil {
			return nil, fmt.Errorf("nodeinterface: decodeReceiptFields: gasUsedForL1: %w", err)
		}
	}
	if j.L1BlockNumber != nil {
		if out.L1BlockNumber, err = encoding.Hex.DecodeBig(*j.L1BlockNumber); err != nil {
			return nil, fmt.Errorf("nodeinterface: decodeReceiptFields: l1BlockNumber: %w", err)
		}
	}
	return &out, nil
}
