package permissionedregistry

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

// LabelRequest is the input of the label lookups (getSubregistry, getResolver, findExpiry, findOwner, findTokenId) on Contract.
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

// IDRequest is the input of the anyId or tokenId lookups and of unregister on Contract.
type IDRequest struct {
	Contract *types.Address
	ID       *big.Int
}

func NewIDRequest(contract *types.Address, id *big.Int) *IDRequest {
	return &IDRequest{
		Contract: contract,
		ID:       id,
	}
}

func (r *IDRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.ID == nil {
		return fmt.Errorf("%w: id is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ID, 256) {
		return fmt.Errorf("%w: id is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// NamerRequest is the input of isContractNamer on Contract.
type NamerRequest struct {
	Contract *types.Address
	Namer    *types.Address
}

func NewNamerRequest(contract, namer *types.Address) *NamerRequest {
	return &NamerRequest{
		Contract: contract,
		Namer:    namer,
	}
}

func (r *NamerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Namer == nil {
		return fmt.Errorf("%w: namer is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// RegisterRequest is the input of register on Contract: a zero Owner reserves the label instead.
type RegisterRequest struct {
	Contract   *types.Address
	Label      string
	Owner      *types.Address
	Registry   *types.Address
	Resolver   *types.Address
	RoleBitmap *big.Int
	Expiry     uint64
}

func NewRegisterRequest(contract *types.Address, label string, owner, registry, resolver *types.Address, roleBitmap *big.Int, expiry uint64) *RegisterRequest {
	return &RegisterRequest{
		Contract:   contract,
		Label:      label,
		Owner:      owner,
		Registry:   registry,
		Resolver:   resolver,
		RoleBitmap: roleBitmap,
		Expiry:     expiry,
	}
}

func (r *RegisterRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Label == "" {
		return fmt.Errorf("%w: label is empty", bind.ErrInvalidRequest)
	}

	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	if r.Registry == nil {
		return fmt.Errorf("%w: registry is nil", bind.ErrInvalidRequest)
	}

	if r.Resolver == nil {
		return fmt.Errorf("%w: resolver is nil", bind.ErrInvalidRequest)
	}

	if r.RoleBitmap == nil {
		return fmt.Errorf("%w: role bitmap is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.RoleBitmap, 256) {
		return fmt.Errorf("%w: role bitmap is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// RenewRequest is the input of renew on Contract.
type RenewRequest struct {
	Contract  *types.Address
	ID        *big.Int
	NewExpiry uint64
}

func NewRenewRequest(contract *types.Address, id *big.Int, newExpiry uint64) *RenewRequest {
	return &RenewRequest{
		Contract:  contract,
		ID:        id,
		NewExpiry: newExpiry,
	}
}

func (r *RenewRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.ID == nil {
		return fmt.Errorf("%w: id is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ID, 256) {
		return fmt.Errorf("%w: id is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// SetSubregistryRequest is the input of setSubregistry on Contract.
type SetSubregistryRequest struct {
	Contract *types.Address
	ID       *big.Int
	Registry *types.Address
}

func NewSetSubregistryRequest(contract *types.Address, id *big.Int, registry *types.Address) *SetSubregistryRequest {
	return &SetSubregistryRequest{
		Contract: contract,
		ID:       id,
		Registry: registry,
	}
}

func (r *SetSubregistryRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.ID == nil {
		return fmt.Errorf("%w: id is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ID, 256) {
		return fmt.Errorf("%w: id is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Registry == nil {
		return fmt.Errorf("%w: registry is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SetResolverRequest is the input of setResolver on Contract.
type SetResolverRequest struct {
	Contract *types.Address
	ID       *big.Int
	Resolver *types.Address
}

func NewSetResolverRequest(contract *types.Address, id *big.Int, resolver *types.Address) *SetResolverRequest {
	return &SetResolverRequest{
		Contract: contract,
		ID:       id,
		Resolver: resolver,
	}
}

func (r *SetResolverRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.ID == nil {
		return fmt.Errorf("%w: id is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ID, 256) {
		return fmt.Errorf("%w: id is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Resolver == nil {
		return fmt.Errorf("%w: resolver is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SetParentRequest is the input of setParent on Contract, where an empty Label is allowed.
type SetParentRequest struct {
	Contract *types.Address
	Parent   *types.Address
	Label    string
}

func NewSetParentRequest(contract, parent *types.Address, label string) *SetParentRequest {
	return &SetParentRequest{
		Contract: contract,
		Parent:   parent,
		Label:    label,
	}
}

func (r *SetParentRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Parent == nil {
		return fmt.Errorf("%w: parent is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SetURIRequest is the input of setURI on Contract, where an empty URI is allowed.
type SetURIRequest struct {
	Contract *types.Address
	URI      string
	Renderer *types.Address
}

func NewSetURIRequest(contract *types.Address, uri string, renderer *types.Address) *SetURIRequest {
	return &SetURIRequest{
		Contract: contract,
		URI:      uri,
		Renderer: renderer,
	}
}

func (r *SetURIRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Renderer == nil {
		return fmt.Errorf("%w: renderer is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// UnsafeTransferRequest is the input of unsafeTransfer on Contract.
type UnsafeTransferRequest struct {
	Contract *types.Address
	To       *types.Address
	TokenID  *big.Int
	Data     []byte
}

func NewUnsafeTransferRequest(contract, to *types.Address, tokenID *big.Int, data []byte) *UnsafeTransferRequest {
	return &UnsafeTransferRequest{
		Contract: contract,
		To:       to,
		TokenID:  tokenID,
		Data:     data,
	}
}

func (r *UnsafeTransferRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.To == nil {
		return fmt.Errorf("%w: to is nil", bind.ErrInvalidRequest)
	}

	if r.TokenID == nil {
		return fmt.Errorf("%w: token id is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.TokenID, 256) {
		return fmt.Errorf("%w: token id is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// UnsafeBatchTransferRequest is the input of unsafeBatchTransfer on Contract.
type UnsafeBatchTransferRequest struct {
	Contract *types.Address
	To       *types.Address
	TokenIDs []*big.Int
	Data     []byte
}

func NewUnsafeBatchTransferRequest(contract, to *types.Address, tokenIDs []*big.Int, data []byte) *UnsafeBatchTransferRequest {
	return &UnsafeBatchTransferRequest{
		Contract: contract,
		To:       to,
		TokenIDs: tokenIDs,
		Data:     data,
	}
}

func (r *UnsafeBatchTransferRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.To == nil {
		return fmt.Errorf("%w: to is nil", bind.ErrInvalidRequest)
	}

	if len(r.TokenIDs) == 0 {
		return fmt.Errorf("%w: token ids is empty", bind.ErrInvalidRequest)
	}
	for i, id := range r.TokenIDs {
		if id == nil {
			return fmt.Errorf("%w: token ids[%d] is nil", bind.ErrInvalidRequest, i)
		}
		if !ops.IsUint(id, 256) {
			return fmt.Errorf("%w: token ids[%d] is out of uint256 range", bind.ErrInvalidRequest, i)
		}
	}

	return nil
}

// Status is IPermissionedRegistry.Status.
type Status uint8

const (
	StatusAvailable Status = iota
	StatusReserved
	StatusRegistered
)

// String returns the status name as the contract enum spells it.
func (s Status) String() string {
	switch s {
	case StatusAvailable:
		return "AVAILABLE"
	case StatusReserved:
		return "RESERVED"
	case StatusRegistered:
		return "REGISTERED"
	}
	return fmt.Sprintf("Status(%d)", uint8(s))
}

// Parent is getParent's (parent, label): the registry above this one and this registry's label in it.
type Parent struct {
	Registry *types.Address
	Label    string
}

func NewParent(registry *types.Address, label string) *Parent {
	return &Parent{
		Registry: registry,
		Label:    label,
	}
}

// URIConfig is getURI's (uri, renderer): uri(tokenId) defers to Renderer unless it is the zero address.
type URIConfig struct {
	URI      string
	Renderer *types.Address
}

func NewURIConfig(uri string, renderer *types.Address) *URIConfig {
	return &URIConfig{
		URI:      uri,
		Renderer: renderer,
	}
}

// State is getState's (status, expiry, latestOwner, tokenId, resource) of an anyId.
type State struct {
	Status      Status
	Expiry      uint64
	LatestOwner *types.Address
	TokenID     *big.Int
	Resource    *big.Int
}

func NewState(status Status, expiry uint64, latestOwner *types.Address, tokenID, resource *big.Int) *State {
	return &State{
		Status:      status,
		Expiry:      expiry,
		LatestOwner: latestOwner,
		TokenID:     tokenID,
		Resource:    resource,
	}
}

// RegistryCreatedEvent is RegistryCreated(), emitted by the constructor.
type RegistryCreatedEvent struct {
	Contract *types.Address
}

func NewRegistryCreatedEvent(contract *types.Address) *RegistryCreatedEvent {
	return &RegistryCreatedEvent{
		Contract: contract,
	}
}

// LabelRegisteredEvent is LabelRegistered(tokenId indexed, labelHash indexed, label, owner, expiry, sender indexed).
type LabelRegisteredEvent struct {
	Contract  *types.Address
	TokenID   *big.Int
	LabelHash *types.Hash
	Label     string
	Owner     *types.Address
	Expiry    uint64
	Sender    *types.Address
}

func NewLabelRegisteredEvent(contract *types.Address, tokenID *big.Int, labelHash *types.Hash, label string, owner *types.Address, expiry uint64, sender *types.Address) *LabelRegisteredEvent {
	return &LabelRegisteredEvent{
		Contract:  contract,
		TokenID:   tokenID,
		LabelHash: labelHash,
		Label:     label,
		Owner:     owner,
		Expiry:    expiry,
		Sender:    sender,
	}
}

// LabelReservedEvent is LabelReserved(tokenId indexed, labelHash indexed, label, expiry, sender indexed).
type LabelReservedEvent struct {
	Contract  *types.Address
	TokenID   *big.Int
	LabelHash *types.Hash
	Label     string
	Expiry    uint64
	Sender    *types.Address
}

func NewLabelReservedEvent(contract *types.Address, tokenID *big.Int, labelHash *types.Hash, label string, expiry uint64, sender *types.Address) *LabelReservedEvent {
	return &LabelReservedEvent{
		Contract:  contract,
		TokenID:   tokenID,
		LabelHash: labelHash,
		Label:     label,
		Expiry:    expiry,
		Sender:    sender,
	}
}

// LabelUnregisteredEvent is LabelUnregistered(tokenId indexed, sender indexed).
type LabelUnregisteredEvent struct {
	Contract *types.Address
	TokenID  *big.Int
	Sender   *types.Address
}

func NewLabelUnregisteredEvent(contract *types.Address, tokenID *big.Int, sender *types.Address) *LabelUnregisteredEvent {
	return &LabelUnregisteredEvent{
		Contract: contract,
		TokenID:  tokenID,
		Sender:   sender,
	}
}

// ExpiryUpdatedEvent is ExpiryUpdated(tokenId indexed, newExpiry indexed, sender indexed).
type ExpiryUpdatedEvent struct {
	Contract  *types.Address
	TokenID   *big.Int
	NewExpiry uint64
	Sender    *types.Address
}

func NewExpiryUpdatedEvent(contract *types.Address, tokenID *big.Int, newExpiry uint64, sender *types.Address) *ExpiryUpdatedEvent {
	return &ExpiryUpdatedEvent{
		Contract:  contract,
		TokenID:   tokenID,
		NewExpiry: newExpiry,
		Sender:    sender,
	}
}

// SubregistryUpdatedEvent is SubregistryUpdated(tokenId indexed, subregistry indexed, sender indexed).
type SubregistryUpdatedEvent struct {
	Contract    *types.Address
	TokenID     *big.Int
	Subregistry *types.Address
	Sender      *types.Address
}

func NewSubregistryUpdatedEvent(contract *types.Address, tokenID *big.Int, subregistry, sender *types.Address) *SubregistryUpdatedEvent {
	return &SubregistryUpdatedEvent{
		Contract:    contract,
		TokenID:     tokenID,
		Subregistry: subregistry,
		Sender:      sender,
	}
}

// ResolverUpdatedEvent is ResolverUpdated(tokenId indexed, resolver indexed, sender indexed).
type ResolverUpdatedEvent struct {
	Contract *types.Address
	TokenID  *big.Int
	Resolver *types.Address
	Sender   *types.Address
}

func NewResolverUpdatedEvent(contract *types.Address, tokenID *big.Int, resolver, sender *types.Address) *ResolverUpdatedEvent {
	return &ResolverUpdatedEvent{
		Contract: contract,
		TokenID:  tokenID,
		Resolver: resolver,
		Sender:   sender,
	}
}

// URIUpdatedEvent is URIUpdated(uri, renderer, sender indexed).
type URIUpdatedEvent struct {
	Contract *types.Address
	URI      string
	Renderer *types.Address
	Sender   *types.Address
}

func NewURIUpdatedEvent(contract *types.Address, uri string, renderer, sender *types.Address) *URIUpdatedEvent {
	return &URIUpdatedEvent{
		Contract: contract,
		URI:      uri,
		Renderer: renderer,
		Sender:   sender,
	}
}

// TokenRegeneratedEvent is TokenRegenerated(oldTokenId indexed, newTokenId indexed): a role change re-minted the token under a new version.
type TokenRegeneratedEvent struct {
	Contract   *types.Address
	OldTokenID *big.Int
	NewTokenID *big.Int
}

func NewTokenRegeneratedEvent(contract *types.Address, oldTokenID, newTokenID *big.Int) *TokenRegeneratedEvent {
	return &TokenRegeneratedEvent{
		Contract:   contract,
		OldTokenID: oldTokenID,
		NewTokenID: newTokenID,
	}
}

// ParentUpdatedEvent is ParentUpdated(parent indexed, label, sender indexed).
type ParentUpdatedEvent struct {
	Contract *types.Address
	Parent   *types.Address
	Label    string
	Sender   *types.Address
}

func NewParentUpdatedEvent(contract, parent *types.Address, label string, sender *types.Address) *ParentUpdatedEvent {
	return &ParentUpdatedEvent{
		Contract: contract,
		Parent:   parent,
		Label:    label,
		Sender:   sender,
	}
}

// TokenResourceEvent is TokenResource(tokenId indexed, resource indexed), emitted when register mints a token.
type TokenResourceEvent struct {
	Contract *types.Address
	TokenID  *big.Int
	Resource *big.Int
}

func NewTokenResourceEvent(contract *types.Address, tokenID, resource *big.Int) *TokenResourceEvent {
	return &TokenResourceEvent{
		Contract: contract,
		TokenID:  tokenID,
		Resource: resource,
	}
}

// LabelExpiredError is LabelExpired(tokenId): the name is expired, or was never registered.
type LabelExpiredError struct {
	TokenID *big.Int
}

func NewLabelExpiredError(tokenID *big.Int) *LabelExpiredError {
	return &LabelExpiredError{
		TokenID: tokenID,
	}
}

// Error formats the revert with its decoded arguments.
func (e *LabelExpiredError) Error() string {
	return fmt.Sprintf("%s: token %s", ErrLabelExpired, e.TokenID)
}

// Unwrap returns ErrLabelExpired, so errors.Is matches it.
func (e *LabelExpiredError) Unwrap() error {
	return ErrLabelExpired
}

// CannotReduceExpiryError is CannotReduceExpiry(oldExpiry, newExpiry): renew must not move the expiry back.
type CannotReduceExpiryError struct {
	OldExpiry uint64
	NewExpiry uint64
}

func NewCannotReduceExpiryError(oldExpiry, newExpiry uint64) *CannotReduceExpiryError {
	return &CannotReduceExpiryError{
		OldExpiry: oldExpiry,
		NewExpiry: newExpiry,
	}
}

// Error formats the revert with its decoded arguments.
func (e *CannotReduceExpiryError) Error() string {
	return fmt.Sprintf("%s: %d < %d", ErrCannotReduceExpiry, e.NewExpiry, e.OldExpiry)
}

// Unwrap returns ErrCannotReduceExpiry, so errors.Is matches it.
func (e *CannotReduceExpiryError) Unwrap() error {
	return ErrCannotReduceExpiry
}

// CannotSetPastExpiryError is CannotSetPastExpiry(expiry): register needs an expiry after the block time, or a nonzero one to reserve.
type CannotSetPastExpiryError struct {
	Expiry uint64
}

func NewCannotSetPastExpiryError(expiry uint64) *CannotSetPastExpiryError {
	return &CannotSetPastExpiryError{
		Expiry: expiry,
	}
}

// Error formats the revert with its decoded arguments.
func (e *CannotSetPastExpiryError) Error() string {
	return fmt.Sprintf("%s: %d", ErrCannotSetPastExpiry, e.Expiry)
}

// Unwrap returns ErrCannotSetPastExpiry, so errors.Is matches it.
func (e *CannotSetPastExpiryError) Unwrap() error {
	return ErrCannotSetPastExpiry
}

// TransferError is TransferDisallowed or TransferUnsafeWithMultipleAssignees(tokenId, from) and unwraps to the matching sentinel.
type TransferError struct {
	Err     error
	TokenID *big.Int
	From    *types.Address
}

func NewTransferError(err error, tokenID *big.Int, from *types.Address) *TransferError {
	return &TransferError{
		Err:     err,
		TokenID: tokenID,
		From:    from,
	}
}

// Error formats the revert with its decoded arguments.
func (e *TransferError) Error() string {
	return fmt.Sprintf("%s: token %s from %s", e.Err, e.TokenID, e.From)
}

// Unwrap returns Err, the sentinel for this revert, so errors.Is matches it.
func (e *TransferError) Unwrap() error {
	return e.Err
}
