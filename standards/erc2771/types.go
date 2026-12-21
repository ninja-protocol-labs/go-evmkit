package erc2771

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

const (
	forwardRequestType = "ForwardRequest"

	fromName     = "from"
	toName       = "to"
	valueName    = "value"
	gasName      = "gas"
	nonceName    = "nonce"
	deadlineName = "deadline"
	dataName     = "data"
)

// MaxDeadline is the largest deadline a forward request can carry (uint48).
const MaxDeadline uint64 = 1<<48 - 1

// forwardRequestTypes is the EIP-712 schema ERC2771Forwarder signs over.
var forwardRequestTypes = eip712.NewTypes(forwardRequestType,
	eip712.NewField(fromName, abi.Address.String()),
	eip712.NewField(toName, abi.Address.String()),
	eip712.NewField(valueName, abi.Uint256.String()),
	eip712.NewField(gasName, abi.Uint256.String()),
	eip712.NewField(nonceName, abi.Uint256.String()),
	eip712.NewField(deadlineName, abi.Uint48.String()),
	eip712.NewField(dataName, abi.Bytes.String()),
)

// ErrNoRefundReceiver, etc. mirror ERC2771Forwarder's custom errors and the Errors/Address failures it raises, for errors.Is.
var (
	ErrNoRefundReceiver    = errors.New("no refund receiver")
	ErrInvalidSigner       = errors.New("invalid signer")
	ErrMismatchedValue     = errors.New("mismatched value")
	ErrExpiredRequest      = errors.New("expired request")
	ErrUntrustfulTarget    = errors.New("untrustful target")
	ErrFailedCall          = errors.New("failed call")
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrUnknown             = errors.New("unknown revert")
)

// ForwardRequest is the message From signs, whose Nonce must equal the forwarder's nonces(From) when it executes.
type ForwardRequest struct {
	From     *types.Address
	To       *types.Address
	Value    *big.Int
	Gas      *big.Int
	Nonce    *big.Int
	Deadline uint64
	Data     []byte
}

func NewForwardRequest(from, to *types.Address, value, gas, nonce *big.Int, deadline uint64, data []byte) *ForwardRequest {
	return &ForwardRequest{
		From:     from,
		To:       to,
		Value:    value,
		Gas:      gas,
		Nonce:    nonce,
		Deadline: deadline,
		Data:     data,
	}
}

func (r *ForwardRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: forward request is nil", bind.ErrInvalidRequest)
	}

	if r.From == nil {
		return fmt.Errorf("%w: from is nil", bind.ErrInvalidRequest)
	}

	if r.To == nil {
		return fmt.Errorf("%w: to is nil", bind.ErrInvalidRequest)
	}

	if r.Value == nil || !ops.IsUint(r.Value, 256) {
		return fmt.Errorf("%w: value is nil or out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Gas == nil || !ops.IsUint(r.Gas, 256) {
		return fmt.Errorf("%w: gas is nil or out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Nonce == nil || !ops.IsUint(r.Nonce, 256) {
		return fmt.Errorf("%w: nonce is nil or out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Deadline > MaxDeadline {
		return fmt.Errorf("%w: deadline %d exceeds uint48", bind.ErrInvalidRequest, r.Deadline)
	}

	return nil
}

// Hash returns the signable EIP-712 digest of r under the forwarder's domain (read it with EIP712Domain).
func (r *ForwardRequest) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := r.Validate(); err != nil {
		return nil, fmt.Errorf("erc2771: hash: %w", err)
	}

	data := r.Data
	if data == nil {
		data = []byte{}
	}
	h, err := eip712.Hash(domain, forwardRequestType, forwardRequestTypes, eip712.Message{
		fromName:     r.From,
		toName:       r.To,
		valueName:    r.Value,
		gasName:      r.Gas,
		nonceName:    r.Nonce,
		deadlineName: new(big.Int).SetUint64(r.Deadline),
		dataName:     data,
	})
	if err != nil {
		return nil, fmt.Errorf("erc2771: hash: %w", err)
	}
	return h, nil
}

// Sign returns signer's signature over r's EIP-712 digest under domain, submitted as 65 bytes with legacy v (27/28).
func (r *ForwardRequest) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := r.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("erc2771: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("erc2771: sign: %w", err)
	}
	return sig, nil
}

// ForwardRequestData is a signed ForwardRequest as the forwarder takes it, without the nonce since the forwarder reads its own.
type ForwardRequestData struct {
	Request   *ForwardRequest
	Signature *types.Signature
}

func NewForwardRequestData(request *ForwardRequest, signature *types.Signature) *ForwardRequestData {
	return &ForwardRequestData{
		Request:   request,
		Signature: signature,
	}
}

func (d *ForwardRequestData) Validate() error {
	if d == nil {
		return fmt.Errorf("%w: forward request data is nil", bind.ErrInvalidRequest)
	}

	if err := d.Request.Validate(); err != nil {
		return err
	}

	if d.Signature.IsZero() {
		return fmt.Errorf("%w: signature is nil or empty", bind.ErrInvalidRequest)
	}

	return nil
}

type ContractRequest struct {
	Contract *types.Address
}

func NewContractRequest(contract *types.Address) *ContractRequest {
	return &ContractRequest{
		Contract: contract,
	}
}

func (r *ContractRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

type IsTrustedForwarderRequest struct {
	Contract  *types.Address
	Forwarder *types.Address
}

func NewIsTrustedForwarderRequest(contract, forwarder *types.Address) *IsTrustedForwarderRequest {
	return &IsTrustedForwarderRequest{
		Contract:  contract,
		Forwarder: forwarder,
	}
}

func (r *IsTrustedForwarderRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Forwarder == nil {
		return fmt.Errorf("%w: forwarder is nil", bind.ErrInvalidRequest)
	}

	return nil
}

type NoncesRequest struct {
	Contract *types.Address
	Owner    *types.Address
}

func NewNoncesRequest(contract, owner *types.Address) *NoncesRequest {
	return &NoncesRequest{
		Contract: contract,
		Owner:    owner,
	}
}

func (r *NoncesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	return nil
}

type VerifyRequest struct {
	Contract *types.Address
	Request  *ForwardRequestData
}

func NewVerifyRequest(contract *types.Address, request *ForwardRequestData) *VerifyRequest {
	return &VerifyRequest{
		Contract: contract,
		Request:  request,
	}
}

func (r *VerifyRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return r.Request.Validate()
}

type ExecuteRequest struct {
	Contract *types.Address
	Request  *ForwardRequestData
}

func NewExecuteRequest(contract *types.Address, request *ForwardRequestData) *ExecuteRequest {
	return &ExecuteRequest{
		Contract: contract,
		Request:  request,
	}
}

func (r *ExecuteRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return r.Request.Validate()
}

// ExecuteBatchRequest runs Requests in order, each signed with the next nonce, and a nil RefundReceiver makes an invalid request (or a failed call carrying value) revert the batch.
// With a RefundReceiver, invalid requests are skipped and the value of skipped or failed ones goes to it.
type ExecuteBatchRequest struct {
	Contract       *types.Address
	Requests       []ForwardRequestData
	RefundReceiver *types.Address
}

func NewExecuteBatchRequest(contract *types.Address, requests []ForwardRequestData, refundReceiver *types.Address) *ExecuteBatchRequest {
	return &ExecuteBatchRequest{
		Contract:       contract,
		Requests:       requests,
		RefundReceiver: refundReceiver,
	}
}

func (r *ExecuteBatchRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	for i, req := range r.Requests {
		if err := req.Validate(); err != nil {
			return fmt.Errorf("requests[%d]: %w", i, err)
		}
	}

	return nil
}

// TotalValue is the msg.value executeBatch requires: the sum of every request's value.
func (r *ExecuteBatchRequest) TotalValue() *big.Int {
	total := new(big.Int)
	for _, req := range r.Requests {
		total.Add(total, req.Request.Value)
	}
	return total
}

// ExecutedForwardRequestEvent is one ExecutedForwardRequest log, where Success reports whether the forwarded call succeeded.
type ExecutedForwardRequestEvent struct {
	Contract *types.Address
	Signer   *types.Address
	Nonce    *big.Int
	Success  bool
}

func NewExecutedForwardRequestEvent(contract, signer *types.Address, nonce *big.Int, success bool) *ExecutedForwardRequestEvent {
	return &ExecutedForwardRequestEvent{
		Contract: contract,
		Signer:   signer,
		Nonce:    nonce,
		Success:  success,
	}
}

// InvalidSignerError is ERC2771ForwarderInvalidSigner: Signer recovered from the signature is not the request's From.
type InvalidSignerError struct {
	Signer *types.Address
	From   *types.Address
}

func NewInvalidSignerError(signer, from *types.Address) *InvalidSignerError {
	return &InvalidSignerError{
		Signer: signer,
		From:   from,
	}
}

// Error formats the revert with its decoded arguments.
func (e *InvalidSignerError) Error() string {
	return fmt.Sprintf("%s: recovered %s, request from %s", ErrInvalidSigner, e.Signer, e.From)
}

// Unwrap returns ErrInvalidSigner, so errors.Is matches it.
func (e *InvalidSignerError) Unwrap() error {
	return ErrInvalidSigner
}

// MismatchedValueError is ERC2771ForwarderMismatchedValue: msg.value differs from the requests' total value.
type MismatchedValueError struct {
	RequestedValue *big.Int
	MsgValue       *big.Int
}

func NewMismatchedValueError(requestedValue, msgValue *big.Int) *MismatchedValueError {
	return &MismatchedValueError{
		RequestedValue: requestedValue,
		MsgValue:       msgValue,
	}
}

// Error formats the revert with its decoded arguments.
func (e *MismatchedValueError) Error() string {
	return fmt.Sprintf("%s: requested %s, sent %s", ErrMismatchedValue, e.RequestedValue, e.MsgValue)
}

// Unwrap returns ErrMismatchedValue, so errors.Is matches it.
func (e *MismatchedValueError) Unwrap() error {
	return ErrMismatchedValue
}

// ExpiredRequestError is ERC2771ForwarderExpiredRequest: the block timestamp is past Deadline.
type ExpiredRequestError struct {
	Deadline uint64
}

func NewExpiredRequestError(deadline uint64) *ExpiredRequestError {
	return &ExpiredRequestError{
		Deadline: deadline,
	}
}

// Error formats the revert with its decoded arguments.
func (e *ExpiredRequestError) Error() string {
	return fmt.Sprintf("%s: deadline %d", ErrExpiredRequest, e.Deadline)
}

// Unwrap returns ErrExpiredRequest, so errors.Is matches it.
func (e *ExpiredRequestError) Unwrap() error {
	return ErrExpiredRequest
}

// UntrustfulTargetError is ERC2771UntrustfulTarget: Target does not trust Forwarder.
type UntrustfulTargetError struct {
	Target    *types.Address
	Forwarder *types.Address
}

func NewUntrustfulTargetError(target, forwarder *types.Address) *UntrustfulTargetError {
	return &UntrustfulTargetError{
		Target:    target,
		Forwarder: forwarder,
	}
}

// Error formats the revert with its decoded arguments.
func (e *UntrustfulTargetError) Error() string {
	return fmt.Sprintf("%s: %s does not trust forwarder %s", ErrUntrustfulTarget, e.Target, e.Forwarder)
}

// Unwrap returns ErrUntrustfulTarget, so errors.Is matches it.
func (e *UntrustfulTargetError) Unwrap() error {
	return ErrUntrustfulTarget
}
