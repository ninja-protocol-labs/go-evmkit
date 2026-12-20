package ethregistrar

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ContractRequest targets a view without arguments on Contract.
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

// LabelRequest is the input of isAvailable, isRenewable and getRemainingGracePeriod on Contract.
type LabelRequest struct {
	Contract *types.Address
	Label    string
}

func NewLabelRequest(contract *types.Address, label string) *LabelRequest {
	return &LabelRequest{
		Contract: contract,
		Label:    label,
	}
}

func (r *LabelRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Label == "" {
		return fmt.Errorf("%w: label is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// PriceRequest is the input of getRegisterPrice and getRenewPrice on Contract.
type PriceRequest struct {
	Contract     *types.Address
	Label        string
	Duration     uint64
	PaymentToken *types.Address
}

func NewPriceRequest(contract *types.Address, label string, duration uint64, paymentToken *types.Address) *PriceRequest {
	return &PriceRequest{
		Contract:     contract,
		Label:        label,
		Duration:     duration,
		PaymentToken: paymentToken,
	}
}

func (r *PriceRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Label == "" {
		return fmt.Errorf("%w: label is empty", bind.ErrInvalidRequest)
	}

	if r.PaymentToken == nil {
		return fmt.Errorf("%w: payment token is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// CommitmentRequest is the input of commit and commitmentAt on Contract.
type CommitmentRequest struct {
	Contract   *types.Address
	Commitment [32]byte
}

func NewCommitmentRequest(contract *types.Address, commitment [32]byte) *CommitmentRequest {
	return &CommitmentRequest{
		Contract:   contract,
		Commitment: commitment,
	}
}

func (r *CommitmentRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// Registration holds the parameters a commitment binds, which register must repeat exactly, and Validate rejects the zero Owner register reverts on.
type Registration struct {
	Label       string
	Owner       *types.Address
	Secret      [32]byte
	Subregistry *types.Address
	Resolver    *types.Address
	Duration    uint64
	Referrer    [32]byte
}

func NewRegistration(label string, owner *types.Address, secret [32]byte, subregistry, resolver *types.Address, duration uint64, referrer [32]byte) *Registration {
	return &Registration{
		Label:       label,
		Owner:       owner,
		Secret:      secret,
		Subregistry: subregistry,
		Resolver:    resolver,
		Duration:    duration,
		Referrer:    referrer,
	}
}

func (r *Registration) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: registration is nil", bind.ErrInvalidRequest)
	}

	if r.Label == "" {
		return fmt.Errorf("%w: label is empty", bind.ErrInvalidRequest)
	}

	if r.Owner == nil || r.Owner.IsZero() {
		return fmt.Errorf("%w: owner is nil or zero", bind.ErrInvalidRequest)
	}

	if r.Subregistry == nil {
		return fmt.Errorf("%w: subregistry is nil", bind.ErrInvalidRequest)
	}

	if r.Resolver == nil {
		return fmt.Errorf("%w: resolver is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// MakeCommitmentRequest is the input of makeCommitment on Contract.
type MakeCommitmentRequest struct {
	Contract     *types.Address
	Registration *Registration
}

func NewMakeCommitmentRequest(contract *types.Address, registration *Registration) *MakeCommitmentRequest {
	return &MakeCommitmentRequest{
		Contract:     contract,
		Registration: registration,
	}
}

func (r *MakeCommitmentRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return r.Registration.Validate()
}

// RegisterRequest is the input of register on Contract, paid in PaymentToken.
type RegisterRequest struct {
	Contract     *types.Address
	Registration *Registration
	PaymentToken *types.Address
}

func NewRegisterRequest(contract *types.Address, registration *Registration, paymentToken *types.Address) *RegisterRequest {
	return &RegisterRequest{
		Contract:     contract,
		Registration: registration,
		PaymentToken: paymentToken,
	}
}

func (r *RegisterRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if err := r.Registration.Validate(); err != nil {
		return err
	}

	if r.PaymentToken == nil {
		return fmt.Errorf("%w: payment token is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// RenewData is IETHRenewer's RenewData struct.
type RenewData struct {
	Label    string
	Duration uint64
	Referrer [32]byte
}

func NewRenewData(label string, duration uint64, referrer [32]byte) *RenewData {
	return &RenewData{
		Label:    label,
		Duration: duration,
		Referrer: referrer,
	}
}

// RenewRequest is the input of renew on Contract, paid in PaymentToken.
type RenewRequest struct {
	Contract     *types.Address
	RenewData    *RenewData
	PaymentToken *types.Address
}

func NewRenewRequest(contract *types.Address, renewData *RenewData, paymentToken *types.Address) *RenewRequest {
	return &RenewRequest{
		Contract:     contract,
		RenewData:    renewData,
		PaymentToken: paymentToken,
	}
}

func (r *RenewRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.RenewData == nil {
		return fmt.Errorf("%w: renew data is nil", bind.ErrInvalidRequest)
	}

	if r.RenewData.Label == "" {
		return fmt.Errorf("%w: label is empty", bind.ErrInvalidRequest)
	}

	if r.PaymentToken == nil {
		return fmt.Errorf("%w: payment token is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// RenewBatchRequest is the input of renewBatch on Contract, paid in PaymentToken.
type RenewBatchRequest struct {
	Contract     *types.Address
	RenewData    []RenewData
	PaymentToken *types.Address
}

func NewRenewBatchRequest(contract *types.Address, renewData []RenewData, paymentToken *types.Address) *RenewBatchRequest {
	return &RenewBatchRequest{
		Contract:     contract,
		RenewData:    renewData,
		PaymentToken: paymentToken,
	}
}

func (r *RenewBatchRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.RenewData) == 0 {
		return fmt.Errorf("%w: renew data is empty", bind.ErrInvalidRequest)
	}

	for i, rd := range r.RenewData {
		if rd.Label == "" {
			return fmt.Errorf("%w: renew data[%d] label is empty", bind.ErrInvalidRequest, i)
		}
	}

	if r.PaymentToken == nil {
		return fmt.Errorf("%w: payment token is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// RegisterPrice is getRegisterPrice's (base, premium), in payment token units.
type RegisterPrice struct {
	Base    *big.Int
	Premium *big.Int
}

func NewRegisterPrice(base, premium *big.Int) *RegisterPrice {
	return &RegisterPrice{
		Base:    base,
		Premium: premium,
	}
}

// Total is base + premium, what register transfers from the caller.
func (p *RegisterPrice) Total() *big.Int {
	return ops.BigAdd(p.Base, p.Premium)
}

// CommitmentMadeEvent is CommitmentMade(bytes32 commitment).
type CommitmentMadeEvent struct {
	Contract   *types.Address
	Commitment *types.Hash
}

func NewCommitmentMadeEvent(contract *types.Address, commitment *types.Hash) *CommitmentMadeEvent {
	return &CommitmentMadeEvent{
		Contract:   contract,
		Commitment: commitment,
	}
}

// NameRegisteredEvent is NameRegistered(tokenId indexed, label, owner, subregistry, resolver, duration, paymentToken, referrer indexed, base, premium).
type NameRegisteredEvent struct {
	Contract     *types.Address
	TokenID      *big.Int
	Label        string
	Owner        *types.Address
	Subregistry  *types.Address
	Resolver     *types.Address
	Duration     uint64
	PaymentToken *types.Address
	Referrer     *types.Hash
	Base         *big.Int
	Premium      *big.Int
}

func NewNameRegisteredEvent(contract *types.Address, tokenID *big.Int, label string, owner, subregistry, resolver *types.Address, duration uint64, paymentToken *types.Address, referrer *types.Hash, base, premium *big.Int) *NameRegisteredEvent {
	return &NameRegisteredEvent{
		Contract:     contract,
		TokenID:      tokenID,
		Label:        label,
		Owner:        owner,
		Subregistry:  subregistry,
		Resolver:     resolver,
		Duration:     duration,
		PaymentToken: paymentToken,
		Referrer:     referrer,
		Base:         base,
		Premium:      premium,
	}
}

// NameRenewedEvent is NameRenewed(tokenId indexed, label, duration, newExpiry, paymentToken, referrer indexed, amount).
type NameRenewedEvent struct {
	Contract     *types.Address
	TokenID      *big.Int
	Label        string
	Duration     uint64
	NewExpiry    uint64
	PaymentToken *types.Address
	Referrer     *types.Hash
	Amount       *big.Int
}

func NewNameRenewedEvent(contract *types.Address, tokenID *big.Int, label string, duration, newExpiry uint64, paymentToken *types.Address, referrer *types.Hash, amount *big.Int) *NameRenewedEvent {
	return &NameRenewedEvent{
		Contract:     contract,
		TokenID:      tokenID,
		Label:        label,
		Duration:     duration,
		NewExpiry:    newExpiry,
		PaymentToken: paymentToken,
		Referrer:     referrer,
		Amount:       amount,
	}
}

// RentPriceOracleUpdatedEvent is RentPriceOracleUpdated(address oracle).
type RentPriceOracleUpdatedEvent struct {
	Contract *types.Address
	Oracle   *types.Address
}

func NewRentPriceOracleUpdatedEvent(contract, oracle *types.Address) *RentPriceOracleUpdatedEvent {
	return &RentPriceOracleUpdatedEvent{
		Contract: contract,
		Oracle:   oracle,
	}
}

// CommitmentTooNewError is CommitmentTooNew(commitment, validFrom, blockTimestamp): register must wait until ValidFrom.
type CommitmentTooNewError struct {
	Commitment     [32]byte
	ValidFrom      uint64
	BlockTimestamp uint64
}

func NewCommitmentTooNewError(commitment [32]byte, validFrom, blockTimestamp uint64) *CommitmentTooNewError {
	return &CommitmentTooNewError{
		Commitment:     commitment,
		ValidFrom:      validFrom,
		BlockTimestamp: blockTimestamp,
	}
}

// Error formats the revert with its decoded arguments.
func (e *CommitmentTooNewError) Error() string {
	return fmt.Sprintf("%s: 0x%x valid from %d, block time %d", ErrCommitmentTooNew, e.Commitment, e.ValidFrom, e.BlockTimestamp)
}

// Unwrap returns ErrCommitmentTooNew, so errors.Is matches it.
func (e *CommitmentTooNewError) Unwrap() error {
	return ErrCommitmentTooNew
}

// CommitmentTooOldError is CommitmentTooOld(commitment, validTo, blockTimestamp): the commitment expired at ValidTo, or was never made.
type CommitmentTooOldError struct {
	Commitment     [32]byte
	ValidTo        uint64
	BlockTimestamp uint64
}

func NewCommitmentTooOldError(commitment [32]byte, validTo, blockTimestamp uint64) *CommitmentTooOldError {
	return &CommitmentTooOldError{
		Commitment:     commitment,
		ValidTo:        validTo,
		BlockTimestamp: blockTimestamp,
	}
}

// Error formats the revert with its decoded arguments.
func (e *CommitmentTooOldError) Error() string {
	return fmt.Sprintf("%s: 0x%x valid to %d, block time %d", ErrCommitmentTooOld, e.Commitment, e.ValidTo, e.BlockTimestamp)
}

// Unwrap returns ErrCommitmentTooOld, so errors.Is matches it.
func (e *CommitmentTooOldError) Unwrap() error {
	return ErrCommitmentTooOld
}

// DurationTooShortError is DurationTooShort(duration, minDuration).
type DurationTooShortError struct {
	Duration    uint64
	MinDuration uint64
}

func NewDurationTooShortError(duration, minDuration uint64) *DurationTooShortError {
	return &DurationTooShortError{
		Duration:    duration,
		MinDuration: minDuration,
	}
}

// Error formats the revert with its decoded arguments.
func (e *DurationTooShortError) Error() string {
	return fmt.Sprintf("%s: %d < %d", ErrDurationTooShort, e.Duration, e.MinDuration)
}

// Unwrap returns ErrDurationTooShort, so errors.Is matches it.
func (e *DurationTooShortError) Unwrap() error {
	return ErrDurationTooShort
}
