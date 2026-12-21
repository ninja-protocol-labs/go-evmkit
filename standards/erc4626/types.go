package erc4626

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// AssetRequest is asset()'s input on Contract.
type AssetRequest struct {
	Contract *types.Address
}

func NewAssetRequest(contract *types.Address) *AssetRequest {
	return &AssetRequest{
		Contract: contract,
	}
}

func (r *AssetRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// TotalAssetsRequest is totalAssets()'s input on Contract.
type TotalAssetsRequest struct {
	Contract *types.Address
}

func NewTotalAssetsRequest(contract *types.Address) *TotalAssetsRequest {
	return &TotalAssetsRequest{
		Contract: contract,
	}
}

func (r *TotalAssetsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ConvertToSharesRequest is convertToShares(Assets)'s input on Contract.
type ConvertToSharesRequest struct {
	Contract *types.Address
	Assets   *big.Int
}

func NewConvertToSharesRequest(contract *types.Address, assets *big.Int) *ConvertToSharesRequest {
	return &ConvertToSharesRequest{
		Contract: contract,
		Assets:   assets,
	}
}

func (r *ConvertToSharesRequest) Validate() error {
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

	return nil
}

// ConvertToAssetsRequest is convertToAssets(Shares)'s input on Contract.
type ConvertToAssetsRequest struct {
	Contract *types.Address
	Shares   *big.Int
}

func NewConvertToAssetsRequest(contract *types.Address, shares *big.Int) *ConvertToAssetsRequest {
	return &ConvertToAssetsRequest{
		Contract: contract,
		Shares:   shares,
	}
}

func (r *ConvertToAssetsRequest) Validate() error {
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

	return nil
}

// MaxDepositRequest is maxDeposit(Receiver)'s input on Contract.
type MaxDepositRequest struct {
	Contract *types.Address
	Receiver *types.Address
}

func NewMaxDepositRequest(contract, receiver *types.Address) *MaxDepositRequest {
	return &MaxDepositRequest{
		Contract: contract,
		Receiver: receiver,
	}
}

func (r *MaxDepositRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Receiver == nil {
		return fmt.Errorf("%w: receiver is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// PreviewDepositRequest is previewDeposit(Assets)'s input on Contract.
type PreviewDepositRequest struct {
	Contract *types.Address
	Assets   *big.Int
}

func NewPreviewDepositRequest(contract *types.Address, assets *big.Int) *PreviewDepositRequest {
	return &PreviewDepositRequest{
		Contract: contract,
		Assets:   assets,
	}
}

func (r *PreviewDepositRequest) Validate() error {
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

	return nil
}

// DepositRequest is deposit(Assets, Receiver)'s input on Contract: Assets of the underlying go in from the caller and shares are minted to Receiver.
type DepositRequest struct {
	Contract *types.Address
	Assets   *big.Int
	Receiver *types.Address
}

func NewDepositRequest(contract *types.Address, assets *big.Int, receiver *types.Address) *DepositRequest {
	return &DepositRequest{
		Contract: contract,
		Assets:   assets,
		Receiver: receiver,
	}
}

func (r *DepositRequest) Validate() error {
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

	return nil
}

// MaxMintRequest is maxMint(Receiver)'s input on Contract.
type MaxMintRequest struct {
	Contract *types.Address
	Receiver *types.Address
}

func NewMaxMintRequest(contract, receiver *types.Address) *MaxMintRequest {
	return &MaxMintRequest{
		Contract: contract,
		Receiver: receiver,
	}
}

func (r *MaxMintRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Receiver == nil {
		return fmt.Errorf("%w: receiver is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// PreviewMintRequest is previewMint(Shares)'s input on Contract.
type PreviewMintRequest struct {
	Contract *types.Address
	Shares   *big.Int
}

func NewPreviewMintRequest(contract *types.Address, shares *big.Int) *PreviewMintRequest {
	return &PreviewMintRequest{
		Contract: contract,
		Shares:   shares,
	}
}

func (r *PreviewMintRequest) Validate() error {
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

	return nil
}

// MintRequest is mint(Shares, Receiver)'s input on Contract: exactly Shares are minted to Receiver for the assets they cost the caller.
type MintRequest struct {
	Contract *types.Address
	Shares   *big.Int
	Receiver *types.Address
}

func NewMintRequest(contract *types.Address, shares *big.Int, receiver *types.Address) *MintRequest {
	return &MintRequest{
		Contract: contract,
		Shares:   shares,
		Receiver: receiver,
	}
}

func (r *MintRequest) Validate() error {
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

	return nil
}

// MaxWithdrawRequest is maxWithdraw(Owner)'s input on Contract.
type MaxWithdrawRequest struct {
	Contract *types.Address
	Owner    *types.Address
}

func NewMaxWithdrawRequest(contract, owner *types.Address) *MaxWithdrawRequest {
	return &MaxWithdrawRequest{
		Contract: contract,
		Owner:    owner,
	}
}

func (r *MaxWithdrawRequest) Validate() error {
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

// PreviewWithdrawRequest is previewWithdraw(Assets)'s input on Contract.
type PreviewWithdrawRequest struct {
	Contract *types.Address
	Assets   *big.Int
}

func NewPreviewWithdrawRequest(contract *types.Address, assets *big.Int) *PreviewWithdrawRequest {
	return &PreviewWithdrawRequest{
		Contract: contract,
		Assets:   assets,
	}
}

func (r *PreviewWithdrawRequest) Validate() error {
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

	return nil
}

// WithdrawRequest is withdraw(Assets, Receiver, Owner)'s input on Contract, burning Owner's shares to send exactly Assets to Receiver, and a caller other than Owner spends its share allowance.
type WithdrawRequest struct {
	Contract *types.Address
	Assets   *big.Int
	Receiver *types.Address
	Owner    *types.Address
}

func NewWithdrawRequest(contract *types.Address, assets *big.Int, receiver, owner *types.Address) *WithdrawRequest {
	return &WithdrawRequest{
		Contract: contract,
		Assets:   assets,
		Receiver: receiver,
		Owner:    owner,
	}
}

func (r *WithdrawRequest) Validate() error {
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

	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// MaxRedeemRequest is maxRedeem(Owner)'s input on Contract.
type MaxRedeemRequest struct {
	Contract *types.Address
	Owner    *types.Address
}

func NewMaxRedeemRequest(contract, owner *types.Address) *MaxRedeemRequest {
	return &MaxRedeemRequest{
		Contract: contract,
		Owner:    owner,
	}
}

func (r *MaxRedeemRequest) Validate() error {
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

// PreviewRedeemRequest is previewRedeem(Shares)'s input on Contract.
type PreviewRedeemRequest struct {
	Contract *types.Address
	Shares   *big.Int
}

func NewPreviewRedeemRequest(contract *types.Address, shares *big.Int) *PreviewRedeemRequest {
	return &PreviewRedeemRequest{
		Contract: contract,
		Shares:   shares,
	}
}

func (r *PreviewRedeemRequest) Validate() error {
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

	return nil
}

// RedeemRequest is redeem(Shares, Receiver, Owner)'s input on Contract, burning exactly Shares of Owner's to send the assets to Receiver, and a caller other than Owner spends its share allowance.
type RedeemRequest struct {
	Contract *types.Address
	Shares   *big.Int
	Receiver *types.Address
	Owner    *types.Address
}

func NewRedeemRequest(contract *types.Address, shares *big.Int, receiver, owner *types.Address) *RedeemRequest {
	return &RedeemRequest{
		Contract: contract,
		Shares:   shares,
		Receiver: receiver,
		Owner:    owner,
	}
}

func (r *RedeemRequest) Validate() error {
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

	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// DepositEvent is IERC4626's Deposit event: Deposit(address indexed sender, address indexed owner, uint256 assets, uint256 shares).
type DepositEvent struct {
	Contract *types.Address
	Sender   *types.Address
	Owner    *types.Address
	Assets   *big.Int
	Shares   *big.Int
}

func NewDepositEvent(contract, sender, owner *types.Address, assets, shares *big.Int) *DepositEvent {
	return &DepositEvent{
		Contract: contract,
		Sender:   sender,
		Owner:    owner,
		Assets:   assets,
		Shares:   shares,
	}
}

// WithdrawEvent is IERC4626's Withdraw event: Withdraw(address indexed sender, address indexed receiver, address indexed owner, uint256 assets, uint256 shares).
type WithdrawEvent struct {
	Contract *types.Address
	Sender   *types.Address
	Receiver *types.Address
	Owner    *types.Address
	Assets   *big.Int
	Shares   *big.Int
}

func NewWithdrawEvent(contract, sender, receiver, owner *types.Address, assets, shares *big.Int) *WithdrawEvent {
	return &WithdrawEvent{
		Contract: contract,
		Sender:   sender,
		Receiver: receiver,
		Owner:    owner,
		Assets:   assets,
		Shares:   shares,
	}
}
