package erc7540

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// RequestDepositRequest is requestDeposit(assets, controller, owner)'s input on Contract, where owner pays the assets.
type RequestDepositRequest struct {
	Contract   *types.Address
	Assets     *big.Int
	Controller *types.Address
	Owner      *types.Address
}

func NewRequestDepositRequest(contract *types.Address, assets *big.Int, controller *types.Address, owner *types.Address) *RequestDepositRequest {
	return &RequestDepositRequest{
		Contract:   contract,
		Assets:     assets,
		Controller: controller,
		Owner:      owner,
	}
}

func (r *RequestDepositRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Assets == nil {
		return fmt.Errorf("%w: assets is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Assets, 256) {
		return fmt.Errorf("%w: assets is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Controller == nil {
		return fmt.Errorf("%w: controller is nil", bind.ErrInvalidRequest)
	}

	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// PendingDepositRequestRequest is pendingDepositRequest(requestId, controller)'s input on Contract.
type PendingDepositRequestRequest struct {
	Contract   *types.Address
	RequestID  *big.Int
	Controller *types.Address
}

func NewPendingDepositRequestRequest(contract *types.Address, requestID *big.Int, controller *types.Address) *PendingDepositRequestRequest {
	return &PendingDepositRequestRequest{
		Contract:   contract,
		RequestID:  requestID,
		Controller: controller,
	}
}

func (r *PendingDepositRequestRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.RequestID == nil {
		return fmt.Errorf("%w: requestId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.RequestID, 256) {
		return fmt.Errorf("%w: requestId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Controller == nil {
		return fmt.Errorf("%w: controller is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimableDepositRequestRequest is claimableDepositRequest(requestId, controller)'s input on Contract.
type ClaimableDepositRequestRequest struct {
	Contract   *types.Address
	RequestID  *big.Int
	Controller *types.Address
}

func NewClaimableDepositRequestRequest(contract *types.Address, requestID *big.Int, controller *types.Address) *ClaimableDepositRequestRequest {
	return &ClaimableDepositRequestRequest{
		Contract:   contract,
		RequestID:  requestID,
		Controller: controller,
	}
}

func (r *ClaimableDepositRequestRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.RequestID == nil {
		return fmt.Errorf("%w: requestId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.RequestID, 256) {
		return fmt.Errorf("%w: requestId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Controller == nil {
		return fmt.Errorf("%w: controller is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// DepositWithControllerRequest is deposit(assets, receiver, controller)'s input on Contract: claims controller's Claimable deposit.
type DepositWithControllerRequest struct {
	Contract   *types.Address
	Assets     *big.Int
	Receiver   *types.Address
	Controller *types.Address
}

func NewDepositWithControllerRequest(contract *types.Address, assets *big.Int, receiver *types.Address, controller *types.Address) *DepositWithControllerRequest {
	return &DepositWithControllerRequest{
		Contract:   contract,
		Assets:     assets,
		Receiver:   receiver,
		Controller: controller,
	}
}

func (r *DepositWithControllerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Assets == nil {
		return fmt.Errorf("%w: assets is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Assets, 256) {
		return fmt.Errorf("%w: assets is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Receiver == nil {
		return fmt.Errorf("%w: receiver is nil", bind.ErrInvalidRequest)
	}

	if r.Controller == nil {
		return fmt.Errorf("%w: controller is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// MintWithControllerRequest is mint(shares, receiver, controller)'s input on Contract: claims controller's Claimable deposit as an exact share amount.
type MintWithControllerRequest struct {
	Contract   *types.Address
	Shares     *big.Int
	Receiver   *types.Address
	Controller *types.Address
}

func NewMintWithControllerRequest(contract *types.Address, shares *big.Int, receiver *types.Address, controller *types.Address) *MintWithControllerRequest {
	return &MintWithControllerRequest{
		Contract:   contract,
		Shares:     shares,
		Receiver:   receiver,
		Controller: controller,
	}
}

func (r *MintWithControllerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Shares == nil {
		return fmt.Errorf("%w: shares is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Shares, 256) {
		return fmt.Errorf("%w: shares is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Receiver == nil {
		return fmt.Errorf("%w: receiver is nil", bind.ErrInvalidRequest)
	}

	if r.Controller == nil {
		return fmt.Errorf("%w: controller is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// RequestRedeemRequest is requestRedeem(shares, controller, owner)'s input on Contract, where owner gives up the shares.
type RequestRedeemRequest struct {
	Contract   *types.Address
	Shares     *big.Int
	Controller *types.Address
	Owner      *types.Address
}

func NewRequestRedeemRequest(contract *types.Address, shares *big.Int, controller *types.Address, owner *types.Address) *RequestRedeemRequest {
	return &RequestRedeemRequest{
		Contract:   contract,
		Shares:     shares,
		Controller: controller,
		Owner:      owner,
	}
}

func (r *RequestRedeemRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Shares == nil {
		return fmt.Errorf("%w: shares is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Shares, 256) {
		return fmt.Errorf("%w: shares is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Controller == nil {
		return fmt.Errorf("%w: controller is nil", bind.ErrInvalidRequest)
	}

	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// PendingRedeemRequestRequest is pendingRedeemRequest(requestId, controller)'s input on Contract.
type PendingRedeemRequestRequest struct {
	Contract   *types.Address
	RequestID  *big.Int
	Controller *types.Address
}

func NewPendingRedeemRequestRequest(contract *types.Address, requestID *big.Int, controller *types.Address) *PendingRedeemRequestRequest {
	return &PendingRedeemRequestRequest{
		Contract:   contract,
		RequestID:  requestID,
		Controller: controller,
	}
}

func (r *PendingRedeemRequestRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.RequestID == nil {
		return fmt.Errorf("%w: requestId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.RequestID, 256) {
		return fmt.Errorf("%w: requestId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Controller == nil {
		return fmt.Errorf("%w: controller is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimableRedeemRequestRequest is claimableRedeemRequest(requestId, controller)'s input on Contract.
type ClaimableRedeemRequestRequest struct {
	Contract   *types.Address
	RequestID  *big.Int
	Controller *types.Address
}

func NewClaimableRedeemRequestRequest(contract *types.Address, requestID *big.Int, controller *types.Address) *ClaimableRedeemRequestRequest {
	return &ClaimableRedeemRequestRequest{
		Contract:   contract,
		RequestID:  requestID,
		Controller: controller,
	}
}

func (r *ClaimableRedeemRequestRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.RequestID == nil {
		return fmt.Errorf("%w: requestId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.RequestID, 256) {
		return fmt.Errorf("%w: requestId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Controller == nil {
		return fmt.Errorf("%w: controller is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SetOperatorRequest is setOperator(operator, approved)'s input on Contract, for the sender as controller.
type SetOperatorRequest struct {
	Contract *types.Address
	Operator *types.Address
	Approved bool
}

func NewSetOperatorRequest(contract *types.Address, operator *types.Address, approved bool) *SetOperatorRequest {
	return &SetOperatorRequest{
		Contract: contract,
		Operator: operator,
		Approved: approved,
	}
}

func (r *SetOperatorRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Operator == nil {
		return fmt.Errorf("%w: operator is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// IsOperatorRequest is isOperator(controller, operator)'s input on Contract.
type IsOperatorRequest struct {
	Contract   *types.Address
	Controller *types.Address
	Operator   *types.Address
}

func NewIsOperatorRequest(contract *types.Address, controller *types.Address, operator *types.Address) *IsOperatorRequest {
	return &IsOperatorRequest{
		Contract:   contract,
		Controller: controller,
		Operator:   operator,
	}
}

func (r *IsOperatorRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Controller == nil {
		return fmt.Errorf("%w: controller is nil", bind.ErrInvalidRequest)
	}

	if r.Operator == nil {
		return fmt.Errorf("%w: operator is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// DepositRequestEvent is IERC7540's DepositRequest event: DepositRequest(address indexed controller, address indexed owner, uint256 indexed requestId, address sender, uint256 assets); RequestID 0 is valid in vaults that do not number requests, so key a request on Contract and Controller too.
type DepositRequestEvent struct {
	Contract   *types.Address
	Controller *types.Address
	Owner      *types.Address
	RequestID  *big.Int
	Sender     *types.Address
	Assets     *big.Int
}

func NewDepositRequestEvent(contract *types.Address, controller *types.Address, owner *types.Address, requestID *big.Int, sender *types.Address, assets *big.Int) *DepositRequestEvent {
	return &DepositRequestEvent{
		Contract:   contract,
		Controller: controller,
		Owner:      owner,
		RequestID:  requestID,
		Sender:     sender,
		Assets:     assets,
	}
}

// RedeemRequestEvent is IERC7540's RedeemRequest event: RedeemRequest(address indexed controller, address indexed owner, uint256 indexed requestId, address sender, uint256 shares); RequestID 0 is valid in vaults that do not number requests, so key a request on Contract and Controller too.
type RedeemRequestEvent struct {
	Contract   *types.Address
	Controller *types.Address
	Owner      *types.Address
	RequestID  *big.Int
	Sender     *types.Address
	Shares     *big.Int
}

func NewRedeemRequestEvent(contract *types.Address, controller *types.Address, owner *types.Address, requestID *big.Int, sender *types.Address, shares *big.Int) *RedeemRequestEvent {
	return &RedeemRequestEvent{
		Contract:   contract,
		Controller: controller,
		Owner:      owner,
		RequestID:  requestID,
		Sender:     sender,
		Shares:     shares,
	}
}

// OperatorSetEvent is IERC7540's OperatorSet event: OperatorSet(address indexed controller, address indexed operator, bool approved).
type OperatorSetEvent struct {
	Contract   *types.Address
	Controller *types.Address
	Operator   *types.Address
	Approved   bool
}

func NewOperatorSetEvent(contract *types.Address, controller *types.Address, operator *types.Address, approved bool) *OperatorSetEvent {
	return &OperatorSetEvent{
		Contract:   contract,
		Controller: controller,
		Operator:   operator,
		Approved:   approved,
	}
}
