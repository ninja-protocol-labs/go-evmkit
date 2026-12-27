package vrf

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// CoordinatorRequest names the VRF coordinator Contract for the no-argument reads.
type CoordinatorRequest struct {
	Contract *types.Address
}

func NewCoordinatorRequest(contract *types.Address) *CoordinatorRequest {
	return &CoordinatorRequest{
		Contract: contract,
	}
}

func (r *CoordinatorRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// SubscriptionRequest names subscription SubID on the coordinator Contract.
type SubscriptionRequest struct {
	Contract *types.Address
	SubID    *big.Int
}

func NewSubscriptionRequest(contract *types.Address, subID *big.Int) *SubscriptionRequest {
	return &SubscriptionRequest{
		Contract: contract,
		SubID:    subID,
	}
}

func (r *SubscriptionRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.SubID == nil {
		return fmt.Errorf("%w: subId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.SubID, 256) {
		return fmt.Errorf("%w: subId is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// ActiveSubscriptionIDsRequest is getActiveSubscriptionIds(startIndex, maxCount)'s input on Contract, where a zero MaxCount returns every id from StartIndex.
type ActiveSubscriptionIDsRequest struct {
	Contract   *types.Address
	StartIndex *big.Int
	MaxCount   *big.Int
}

func NewActiveSubscriptionIDsRequest(contract *types.Address, startIndex, maxCount *big.Int) *ActiveSubscriptionIDsRequest {
	return &ActiveSubscriptionIDsRequest{
		Contract:   contract,
		StartIndex: startIndex,
		MaxCount:   maxCount,
	}
}

func (r *ActiveSubscriptionIDsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.StartIndex == nil {
		return fmt.Errorf("%w: startIndex is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.StartIndex, 256) {
		return fmt.Errorf("%w: startIndex is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.MaxCount == nil {
		return fmt.Errorf("%w: maxCount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.MaxCount, 256) {
		return fmt.Errorf("%w: maxCount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// ProvingKeyRequest names gas lane KeyHash on the coordinator Contract.
type ProvingKeyRequest struct {
	Contract *types.Address
	KeyHash  *types.Hash
}

func NewProvingKeyRequest(contract *types.Address, keyHash *types.Hash) *ProvingKeyRequest {
	return &ProvingKeyRequest{
		Contract: contract,
		KeyHash:  keyHash,
	}
}

func (r *ProvingKeyRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.KeyHash == nil {
		return fmt.Errorf("%w: keyHash is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ProvingKeyHashRequest names entry Index of the coordinator Contract's registered key hashes.
type ProvingKeyHashRequest struct {
	Contract *types.Address
	Index    *big.Int
}

func NewProvingKeyHashRequest(contract *types.Address, index *big.Int) *ProvingKeyHashRequest {
	return &ProvingKeyHashRequest{
		Contract: contract,
		Index:    index,
	}
}

func (r *ProvingKeyHashRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Index == nil {
		return fmt.Errorf("%w: index is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Index, 256) {
		return fmt.Errorf("%w: index is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// RequestIDRequest names request RequestID on the coordinator or wrapper Contract.
type RequestIDRequest struct {
	Contract  *types.Address
	RequestID *big.Int
}

func NewRequestIDRequest(contract *types.Address, requestID *big.Int) *RequestIDRequest {
	return &RequestIDRequest{
		Contract:  contract,
		RequestID: requestID,
	}
}

func (r *RequestIDRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.RequestID == nil {
		return fmt.Errorf("%w: requestId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.RequestID, 256) {
		return fmt.Errorf("%w: requestId is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// FundSubscriptionWithNativeRequest is fundSubscriptionWithNative(subId)'s input on Contract, sending Amount as value.
type FundSubscriptionWithNativeRequest struct {
	Contract *types.Address
	SubID    *big.Int
	Amount   *big.Int
}

func NewFundSubscriptionWithNativeRequest(contract *types.Address, subID, amount *big.Int) *FundSubscriptionWithNativeRequest {
	return &FundSubscriptionWithNativeRequest{
		Contract: contract,
		SubID:    subID,
		Amount:   amount,
	}
}

func (r *FundSubscriptionWithNativeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.SubID == nil {
		return fmt.Errorf("%w: subId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.SubID, 256) {
		return fmt.Errorf("%w: subId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 96) {
		return fmt.Errorf("%w: amount is out of uint96 range", bind.ErrInvalidRequest)
	}

	return nil
}

// FundSubscriptionWithLinkRequest funds subscription SubID on the coordinator Contract with Amount LINK through Token's transferAndCall.
type FundSubscriptionWithLinkRequest struct {
	Contract *types.Address
	Token    *types.Address
	SubID    *big.Int
	Amount   *big.Int
}

func NewFundSubscriptionWithLinkRequest(contract, token *types.Address, subID, amount *big.Int) *FundSubscriptionWithLinkRequest {
	return &FundSubscriptionWithLinkRequest{
		Contract: contract,
		Token:    token,
		SubID:    subID,
		Amount:   amount,
	}
}

func (r *FundSubscriptionWithLinkRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Token == nil {
		return fmt.Errorf("%w: token is nil", bind.ErrInvalidRequest)
	}

	if r.Token.IsZero() {
		return fmt.Errorf("%w: token is the zero address", bind.ErrInvalidRequest)
	}

	if r.SubID == nil {
		return fmt.Errorf("%w: subId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.SubID, 256) {
		return fmt.Errorf("%w: subId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 96) {
		return fmt.Errorf("%w: amount is out of uint96 range", bind.ErrInvalidRequest)
	}

	return nil
}

// ConsumerRequest is addConsumer or removeConsumer(subId, consumer)'s input on Contract.
type ConsumerRequest struct {
	Contract *types.Address
	SubID    *big.Int
	Consumer *types.Address
}

func NewConsumerRequest(contract *types.Address, subID *big.Int, consumer *types.Address) *ConsumerRequest {
	return &ConsumerRequest{
		Contract: contract,
		SubID:    subID,
		Consumer: consumer,
	}
}

func (r *ConsumerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.SubID == nil {
		return fmt.Errorf("%w: subId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.SubID, 256) {
		return fmt.Errorf("%w: subId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Consumer == nil {
		return fmt.Errorf("%w: consumer is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// CancelSubscriptionRequest is cancelSubscription(subId, to)'s input on Contract, refunding both balances to To.
type CancelSubscriptionRequest struct {
	Contract *types.Address
	SubID    *big.Int
	To       *types.Address
}

func NewCancelSubscriptionRequest(contract *types.Address, subID *big.Int, to *types.Address) *CancelSubscriptionRequest {
	return &CancelSubscriptionRequest{
		Contract: contract,
		SubID:    subID,
		To:       to,
	}
}

func (r *CancelSubscriptionRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.SubID == nil {
		return fmt.Errorf("%w: subId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.SubID, 256) {
		return fmt.Errorf("%w: subId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.To == nil {
		return fmt.Errorf("%w: to is nil", bind.ErrInvalidRequest)
	}

	if r.To.IsZero() {
		return fmt.Errorf("%w: to is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// SubscriptionOwnerTransferRequest is requestSubscriptionOwnerTransfer(subId, newOwner)'s input on Contract.
type SubscriptionOwnerTransferRequest struct {
	Contract *types.Address
	SubID    *big.Int
	NewOwner *types.Address
}

func NewSubscriptionOwnerTransferRequest(contract *types.Address, subID *big.Int, newOwner *types.Address) *SubscriptionOwnerTransferRequest {
	return &SubscriptionOwnerTransferRequest{
		Contract: contract,
		SubID:    subID,
		NewOwner: newOwner,
	}
}

func (r *SubscriptionOwnerTransferRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.SubID == nil {
		return fmt.Errorf("%w: subId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.SubID, 256) {
		return fmt.Errorf("%w: subId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.NewOwner == nil {
		return fmt.Errorf("%w: newOwner is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// RandomWordsRequest is requestRandomWords' RandomWordsRequest on Contract, paying from SubID in native when NativePayment is set, else in LINK.
type RandomWordsRequest struct {
	Contract             *types.Address
	KeyHash              *types.Hash
	SubID                *big.Int
	RequestConfirmations uint16
	CallbackGasLimit     uint32
	NumWords             uint32
	NativePayment        bool
}

func NewRandomWordsRequest(contract *types.Address, keyHash *types.Hash, subID *big.Int, requestConfirmations uint16, callbackGasLimit, numWords uint32, nativePayment bool) *RandomWordsRequest {
	return &RandomWordsRequest{
		Contract:             contract,
		KeyHash:              keyHash,
		SubID:                subID,
		RequestConfirmations: requestConfirmations,
		CallbackGasLimit:     callbackGasLimit,
		NumWords:             numWords,
		NativePayment:        nativePayment,
	}
}

func (r *RandomWordsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.KeyHash == nil {
		return fmt.Errorf("%w: keyHash is nil", bind.ErrInvalidRequest)
	}

	if r.SubID == nil {
		return fmt.Errorf("%w: subId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.SubID, 256) {
		return fmt.Errorf("%w: subId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.RequestConfirmations > MaxRequestConfirmations {
		return fmt.Errorf("%w: %w: requestConfirmations %d is above %d", bind.ErrInvalidRequest, ErrInvalidRequestConfirmations, r.RequestConfirmations, MaxRequestConfirmations)
	}

	if r.NumWords > MaxNumWords {
		return fmt.Errorf("%w: %w: numWords %d is above %d", bind.ErrInvalidRequest, ErrNumWordsTooBig, r.NumWords, MaxNumWords)
	}

	return nil
}

// MigrateRequest is migrate(subId, newCoordinator)'s input on Contract, moving the subscription to a registered NewCoordinator.
type MigrateRequest struct {
	Contract       *types.Address
	SubID          *big.Int
	NewCoordinator *types.Address
}

func NewMigrateRequest(contract *types.Address, subID *big.Int, newCoordinator *types.Address) *MigrateRequest {
	return &MigrateRequest{
		Contract:       contract,
		SubID:          subID,
		NewCoordinator: newCoordinator,
	}
}

func (r *MigrateRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.SubID == nil {
		return fmt.Errorf("%w: subId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.SubID, 256) {
		return fmt.Errorf("%w: subId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.NewCoordinator == nil {
		return fmt.Errorf("%w: newCoordinator is nil", bind.ErrInvalidRequest)
	}

	if r.NewCoordinator.IsZero() {
		return fmt.Errorf("%w: newCoordinator is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// Subscription mirrors getSubscription's result, Balance in juels and NativeBalance in wei.
type Subscription struct {
	Balance       *big.Int
	NativeBalance *big.Int
	ReqCount      uint64
	Owner         *types.Address
	Consumers     []*types.Address
}

func NewSubscription(balance, nativeBalance *big.Int, reqCount uint64, owner *types.Address, consumers []*types.Address) *Subscription {
	return &Subscription{
		Balance:       balance,
		NativeBalance: nativeBalance,
		ReqCount:      reqCount,
		Owner:         owner,
		Consumers:     consumers,
	}
}

// CoordinatorConfig mirrors SubscriptionAPI.Config, the coordinator's s_config.
type CoordinatorConfig struct {
	MinimumRequestConfirmations       uint16
	MaxGasLimit                       uint32
	ReentrancyLock                    bool
	StalenessSeconds                  uint32
	GasAfterPaymentCalculation        uint32
	FulfillmentFlatFeeNativePPM       uint32
	FulfillmentFlatFeeLinkDiscountPPM uint32
	NativePremiumPercentage           uint8
	LinkPremiumPercentage             uint8
}

func NewCoordinatorConfig(minimumRequestConfirmations uint16, maxGasLimit uint32, reentrancyLock bool, stalenessSeconds, gasAfterPaymentCalculation, fulfillmentFlatFeeNativePPM, fulfillmentFlatFeeLinkDiscountPPM uint32, nativePremiumPercentage, linkPremiumPercentage uint8) *CoordinatorConfig {
	return &CoordinatorConfig{
		MinimumRequestConfirmations:       minimumRequestConfirmations,
		MaxGasLimit:                       maxGasLimit,
		ReentrancyLock:                    reentrancyLock,
		StalenessSeconds:                  stalenessSeconds,
		GasAfterPaymentCalculation:        gasAfterPaymentCalculation,
		FulfillmentFlatFeeNativePPM:       fulfillmentFlatFeeNativePPM,
		FulfillmentFlatFeeLinkDiscountPPM: fulfillmentFlatFeeLinkDiscountPPM,
		NativePremiumPercentage:           nativePremiumPercentage,
		LinkPremiumPercentage:             linkPremiumPercentage,
	}
}

// ProvingKey mirrors VRFCoordinatorV2_5.ProvingKey, a gas lane and its max fulfillment gas price in wei.
type ProvingKey struct {
	Exists bool
	MaxGas uint64
}

func NewProvingKey(exists bool, maxGas uint64) *ProvingKey {
	return &ProvingKey{
		Exists: exists,
		MaxGas: maxGas,
	}
}

// SubscriptionCreatedEvent mirrors SubscriptionCreated(subId, owner).
type SubscriptionCreatedEvent struct {
	Contract *types.Address
	SubID    *big.Int
	Owner    *types.Address
}

func NewSubscriptionCreatedEvent(contract *types.Address, subID *big.Int, owner *types.Address) *SubscriptionCreatedEvent {
	return &SubscriptionCreatedEvent{
		Contract: contract,
		SubID:    subID,
		Owner:    owner,
	}
}

// SubscriptionFundedEvent mirrors SubscriptionFunded and SubscriptionFundedWithNative(subId, oldBalance, newBalance).
type SubscriptionFundedEvent struct {
	Contract   *types.Address
	SubID      *big.Int
	OldBalance *big.Int
	NewBalance *big.Int
}

func NewSubscriptionFundedEvent(contract *types.Address, subID, oldBalance, newBalance *big.Int) *SubscriptionFundedEvent {
	return &SubscriptionFundedEvent{
		Contract:   contract,
		SubID:      subID,
		OldBalance: oldBalance,
		NewBalance: newBalance,
	}
}

// SubscriptionConsumerEvent mirrors SubscriptionConsumerAdded and SubscriptionConsumerRemoved(subId, consumer).
type SubscriptionConsumerEvent struct {
	Contract *types.Address
	SubID    *big.Int
	Consumer *types.Address
}

func NewSubscriptionConsumerEvent(contract *types.Address, subID *big.Int, consumer *types.Address) *SubscriptionConsumerEvent {
	return &SubscriptionConsumerEvent{
		Contract: contract,
		SubID:    subID,
		Consumer: consumer,
	}
}

// SubscriptionCanceledEvent mirrors SubscriptionCanceled(subId, to, amountLink, amountNative).
type SubscriptionCanceledEvent struct {
	Contract     *types.Address
	SubID        *big.Int
	To           *types.Address
	AmountLink   *big.Int
	AmountNative *big.Int
}

func NewSubscriptionCanceledEvent(contract *types.Address, subID *big.Int, to *types.Address, amountLink, amountNative *big.Int) *SubscriptionCanceledEvent {
	return &SubscriptionCanceledEvent{
		Contract:     contract,
		SubID:        subID,
		To:           to,
		AmountLink:   amountLink,
		AmountNative: amountNative,
	}
}

// SubscriptionOwnerTransferEvent mirrors SubscriptionOwnerTransferRequested and SubscriptionOwnerTransferred(subId, from, to).
type SubscriptionOwnerTransferEvent struct {
	Contract *types.Address
	SubID    *big.Int
	From     *types.Address
	To       *types.Address
}

func NewSubscriptionOwnerTransferEvent(contract *types.Address, subID *big.Int, from, to *types.Address) *SubscriptionOwnerTransferEvent {
	return &SubscriptionOwnerTransferEvent{
		Contract: contract,
		SubID:    subID,
		From:     from,
		To:       to,
	}
}

// RandomWordsRequestedEvent mirrors RandomWordsRequested, where Sender is the consumer or the wrapper.
type RandomWordsRequestedEvent struct {
	Contract                    *types.Address
	KeyHash                     *types.Hash
	RequestID                   *big.Int
	PreSeed                     *big.Int
	SubID                       *big.Int
	MinimumRequestConfirmations uint16
	CallbackGasLimit            uint32
	NumWords                    uint32
	ExtraArgs                   []byte
	Sender                      *types.Address
}

func NewRandomWordsRequestedEvent(contract *types.Address, keyHash *types.Hash, requestID, preSeed, subID *big.Int, minimumRequestConfirmations uint16, callbackGasLimit, numWords uint32, extraArgs []byte, sender *types.Address) *RandomWordsRequestedEvent {
	return &RandomWordsRequestedEvent{
		Contract:                    contract,
		KeyHash:                     keyHash,
		RequestID:                   requestID,
		PreSeed:                     preSeed,
		SubID:                       subID,
		MinimumRequestConfirmations: minimumRequestConfirmations,
		CallbackGasLimit:            callbackGasLimit,
		NumWords:                    numWords,
		ExtraArgs:                   extraArgs,
		Sender:                      sender,
	}
}

// RandomWordsFulfilledEvent mirrors RandomWordsFulfilled, where Payment is in wei when NativePayment is set, else in juels.
type RandomWordsFulfilledEvent struct {
	Contract      *types.Address
	RequestID     *big.Int
	OutputSeed    *big.Int
	SubID         *big.Int
	Payment       *big.Int
	NativePayment bool
	Success       bool
	OnlyPremium   bool
}

func NewRandomWordsFulfilledEvent(contract *types.Address, requestID, outputSeed, subID, payment *big.Int, nativePayment, success, onlyPremium bool) *RandomWordsFulfilledEvent {
	return &RandomWordsFulfilledEvent{
		Contract:      contract,
		RequestID:     requestID,
		OutputSeed:    outputSeed,
		SubID:         subID,
		Payment:       payment,
		NativePayment: nativePayment,
		Success:       success,
		OnlyPremium:   onlyPremium,
	}
}

// MigrationCompletedEvent mirrors MigrationCompleted(newCoordinator, subId).
type MigrationCompletedEvent struct {
	Contract       *types.Address
	NewCoordinator *types.Address
	SubID          *big.Int
}

func NewMigrationCompletedEvent(contract, newCoordinator *types.Address, subID *big.Int) *MigrationCompletedEvent {
	return &MigrationCompletedEvent{
		Contract:       contract,
		NewCoordinator: newCoordinator,
		SubID:          subID,
	}
}

// FallbackWeiPerUnitLinkUsedEvent mirrors FallbackWeiPerUnitLinkUsed(requestId, fallbackWeiPerUnitLink) of the coordinator and the wrapper.
type FallbackWeiPerUnitLinkUsedEvent struct {
	Contract               *types.Address
	RequestID              *big.Int
	FallbackWeiPerUnitLink *big.Int
}

func NewFallbackWeiPerUnitLinkUsedEvent(contract *types.Address, requestID, fallbackWeiPerUnitLink *big.Int) *FallbackWeiPerUnitLinkUsedEvent {
	return &FallbackWeiPerUnitLinkUsedEvent{
		Contract:               contract,
		RequestID:              requestID,
		FallbackWeiPerUnitLink: fallbackWeiPerUnitLink,
	}
}
