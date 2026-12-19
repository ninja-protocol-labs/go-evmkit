package v3

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// InterestRateMode mirrors DataTypes.InterestRateMode; only InterestRateModeVariable is accepted since v3.2.
type InterestRateMode uint8

const (
	InterestRateModeNone     InterestRateMode = 0
	InterestRateModeStable   InterestRateMode = 1
	InterestRateModeVariable InterestRateMode = 2
)

// MaxAmount returns type(uint256).max, which withdraw and the caller's own repay read as the whole balance or debt.
func MaxAmount() *big.Int {
	return new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
}

// SupplyRequest is supply(asset, amount, onBehalfOf, referralCode)'s input on Contract; Asset is pulled from the caller, aTokens go to OnBehalfOf.
type SupplyRequest struct {
	Contract     *types.Address
	Asset        *types.Address
	Amount       *big.Int
	OnBehalfOf   *types.Address
	ReferralCode uint16
}

func NewSupplyRequest(contract, asset *types.Address, amount *big.Int, onBehalfOf *types.Address, referralCode uint16) *SupplyRequest {
	return &SupplyRequest{
		Contract:     contract,
		Asset:        asset,
		Amount:       amount,
		OnBehalfOf:   onBehalfOf,
		ReferralCode: referralCode,
	}
}

func (r *SupplyRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Asset.IsZero() {
		return fmt.Errorf("%w: asset is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if r.Amount.Sign() < 0 {
		return fmt.Errorf("%w: amount is negative", bind.ErrInvalidRequest)
	}

	if r.Amount.Sign() == 0 {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if r.Amount.BitLen() > 256 {
		return fmt.Errorf("%w: amount exceeds uint256", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// WithdrawRequest is withdraw(asset, amount, to)'s input on Contract; MaxAmount withdraws the whole balance.
type WithdrawRequest struct {
	Contract *types.Address
	Asset    *types.Address
	Amount   *big.Int
	To       *types.Address
}

func NewWithdrawRequest(contract, asset *types.Address, amount *big.Int, to *types.Address) *WithdrawRequest {
	return &WithdrawRequest{
		Contract: contract,
		Asset:    asset,
		Amount:   amount,
		To:       to,
	}
}

func (r *WithdrawRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Asset.IsZero() {
		return fmt.Errorf("%w: asset is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if r.Amount.Sign() < 0 {
		return fmt.Errorf("%w: amount is negative", bind.ErrInvalidRequest)
	}

	if r.Amount.Sign() == 0 {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if r.Amount.BitLen() > 256 {
		return fmt.Errorf("%w: amount exceeds uint256", bind.ErrInvalidRequest)
	}

	if r.To == nil {
		return fmt.Errorf("%w: to is nil", bind.ErrInvalidRequest)
	}

	if r.To.IsZero() {
		return fmt.Errorf("%w: to is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// BorrowRequest is borrow(asset, amount, interestRateMode, referralCode, onBehalfOf)'s input on Contract; debt goes to OnBehalfOf, Asset to the caller.
type BorrowRequest struct {
	Contract         *types.Address
	Asset            *types.Address
	Amount           *big.Int
	InterestRateMode InterestRateMode
	ReferralCode     uint16
	OnBehalfOf       *types.Address
}

func NewBorrowRequest(contract, asset *types.Address, amount *big.Int, interestRateMode InterestRateMode, referralCode uint16, onBehalfOf *types.Address) *BorrowRequest {
	return &BorrowRequest{
		Contract:         contract,
		Asset:            asset,
		Amount:           amount,
		InterestRateMode: interestRateMode,
		ReferralCode:     referralCode,
		OnBehalfOf:       onBehalfOf,
	}
}

func (r *BorrowRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Asset.IsZero() {
		return fmt.Errorf("%w: asset is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if r.Amount.Sign() < 0 {
		return fmt.Errorf("%w: amount is negative", bind.ErrInvalidRequest)
	}

	if r.Amount.Sign() == 0 {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if r.Amount.BitLen() > 256 {
		return fmt.Errorf("%w: amount exceeds uint256", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	if r.InterestRateMode != InterestRateModeVariable {
		return fmt.Errorf("%w: %w: interestRateMode %d, only variable (2) is accepted", bind.ErrInvalidRequest, ErrInvalidInterestRateModeSelected, r.InterestRateMode)
	}

	return nil
}

// RepayRequest is repay(asset, amount, interestRateMode, onBehalfOf)'s input on Contract; MaxAmount repays the caller's own whole debt.
type RepayRequest struct {
	Contract         *types.Address
	Asset            *types.Address
	Amount           *big.Int
	InterestRateMode InterestRateMode
	OnBehalfOf       *types.Address
}

func NewRepayRequest(contract, asset *types.Address, amount *big.Int, interestRateMode InterestRateMode, onBehalfOf *types.Address) *RepayRequest {
	return &RepayRequest{
		Contract:         contract,
		Asset:            asset,
		Amount:           amount,
		InterestRateMode: interestRateMode,
		OnBehalfOf:       onBehalfOf,
	}
}

func (r *RepayRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Asset.IsZero() {
		return fmt.Errorf("%w: asset is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if r.Amount.Sign() < 0 {
		return fmt.Errorf("%w: amount is negative", bind.ErrInvalidRequest)
	}

	if r.Amount.Sign() == 0 {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if r.Amount.BitLen() > 256 {
		return fmt.Errorf("%w: amount exceeds uint256", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	if r.InterestRateMode != InterestRateModeVariable {
		return fmt.Errorf("%w: %w: interestRateMode %d, only variable (2) is accepted", bind.ErrInvalidRequest, ErrInvalidInterestRateModeSelected, r.InterestRateMode)
	}

	return nil
}

// SupplyWithPermitRequest is supplyWithPermit's input on Contract: Signature is the caller's ERC-2612 permit of Amount to the Pool until Deadline.
type SupplyWithPermitRequest struct {
	Contract     *types.Address
	Asset        *types.Address
	Amount       *big.Int
	OnBehalfOf   *types.Address
	ReferralCode uint16
	Deadline     *big.Int
	Signature    *types.Signature
}

func NewSupplyWithPermitRequest(contract, asset *types.Address, amount *big.Int, onBehalfOf *types.Address, referralCode uint16, deadline *big.Int, signature *types.Signature) *SupplyWithPermitRequest {
	return &SupplyWithPermitRequest{
		Contract:     contract,
		Asset:        asset,
		Amount:       amount,
		OnBehalfOf:   onBehalfOf,
		ReferralCode: referralCode,
		Deadline:     deadline,
		Signature:    signature,
	}
}

func (r *SupplyWithPermitRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Asset.IsZero() {
		return fmt.Errorf("%w: asset is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if r.Amount.Sign() < 0 {
		return fmt.Errorf("%w: amount is negative", bind.ErrInvalidRequest)
	}

	if r.Amount.Sign() == 0 {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if r.Amount.BitLen() > 256 {
		return fmt.Errorf("%w: amount exceeds uint256", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	if r.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if r.Deadline.Sign() < 0 || r.Deadline.BitLen() > 256 {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Signature.IsZero() {
		return fmt.Errorf("%w: signature is nil or empty", bind.ErrInvalidRequest)
	}

	return nil
}

// RepayWithPermitRequest is repayWithPermit's input on Contract: Signature is the caller's ERC-2612 permit of Amount to the Pool until Deadline.
type RepayWithPermitRequest struct {
	Contract         *types.Address
	Asset            *types.Address
	Amount           *big.Int
	InterestRateMode InterestRateMode
	OnBehalfOf       *types.Address
	Deadline         *big.Int
	Signature        *types.Signature
}

func NewRepayWithPermitRequest(contract, asset *types.Address, amount *big.Int, interestRateMode InterestRateMode, onBehalfOf *types.Address, deadline *big.Int, signature *types.Signature) *RepayWithPermitRequest {
	return &RepayWithPermitRequest{
		Contract:         contract,
		Asset:            asset,
		Amount:           amount,
		InterestRateMode: interestRateMode,
		OnBehalfOf:       onBehalfOf,
		Deadline:         deadline,
		Signature:        signature,
	}
}

func (r *RepayWithPermitRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Asset.IsZero() {
		return fmt.Errorf("%w: asset is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if r.Amount.Sign() < 0 {
		return fmt.Errorf("%w: amount is negative", bind.ErrInvalidRequest)
	}

	if r.Amount.Sign() == 0 {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if r.Amount.BitLen() > 256 {
		return fmt.Errorf("%w: amount exceeds uint256", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	if r.InterestRateMode != InterestRateModeVariable {
		return fmt.Errorf("%w: %w: interestRateMode %d, only variable (2) is accepted", bind.ErrInvalidRequest, ErrInvalidInterestRateModeSelected, r.InterestRateMode)
	}

	if r.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if r.Deadline.Sign() < 0 || r.Deadline.BitLen() > 256 {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Signature.IsZero() {
		return fmt.Errorf("%w: signature is nil or empty", bind.ErrInvalidRequest)
	}

	return nil
}

// RepayWithATokensRequest is repayWithATokens(asset, amount, interestRateMode)'s input on Contract; it repays the caller's own debt by burning its aTokens.
type RepayWithATokensRequest struct {
	Contract         *types.Address
	Asset            *types.Address
	Amount           *big.Int
	InterestRateMode InterestRateMode
}

func NewRepayWithATokensRequest(contract, asset *types.Address, amount *big.Int, interestRateMode InterestRateMode) *RepayWithATokensRequest {
	return &RepayWithATokensRequest{
		Contract:         contract,
		Asset:            asset,
		Amount:           amount,
		InterestRateMode: interestRateMode,
	}
}

func (r *RepayWithATokensRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Asset.IsZero() {
		return fmt.Errorf("%w: asset is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if r.Amount.Sign() < 0 {
		return fmt.Errorf("%w: amount is negative", bind.ErrInvalidRequest)
	}

	if r.Amount.Sign() == 0 {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if r.Amount.BitLen() > 256 {
		return fmt.Errorf("%w: amount exceeds uint256", bind.ErrInvalidRequest)
	}

	if r.InterestRateMode != InterestRateModeVariable {
		return fmt.Errorf("%w: %w: interestRateMode %d, only variable (2) is accepted", bind.ErrInvalidRequest, ErrInvalidInterestRateModeSelected, r.InterestRateMode)
	}

	return nil
}

// SetUserUseReserveAsCollateralRequest is setUserUseReserveAsCollateral(asset, useAsCollateral)'s input on Contract.
type SetUserUseReserveAsCollateralRequest struct {
	Contract        *types.Address
	Asset           *types.Address
	UseAsCollateral bool
}

func NewSetUserUseReserveAsCollateralRequest(contract, asset *types.Address, useAsCollateral bool) *SetUserUseReserveAsCollateralRequest {
	return &SetUserUseReserveAsCollateralRequest{
		Contract:        contract,
		Asset:           asset,
		UseAsCollateral: useAsCollateral,
	}
}

func (r *SetUserUseReserveAsCollateralRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Asset.IsZero() {
		return fmt.Errorf("%w: asset is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// GetUserAccountDataRequest is getUserAccountData(user)'s input on Contract.
type GetUserAccountDataRequest struct {
	Contract *types.Address
	User     *types.Address
}

func NewGetUserAccountDataRequest(contract, user *types.Address) *GetUserAccountDataRequest {
	return &GetUserAccountDataRequest{
		Contract: contract,
		User:     user,
	}
}

func (r *GetUserAccountDataRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GetReserveDataRequest is getReserveData(asset)'s input on Contract.
type GetReserveDataRequest struct {
	Contract *types.Address
	Asset    *types.Address
}

func NewGetReserveDataRequest(contract, asset *types.Address) *GetReserveDataRequest {
	return &GetReserveDataRequest{
		Contract: contract,
		Asset:    asset,
	}
}

func (r *GetReserveDataRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GetReserveNormalizedIncomeRequest is getReserveNormalizedIncome(asset)'s input on Contract.
type GetReserveNormalizedIncomeRequest struct {
	Contract *types.Address
	Asset    *types.Address
}

func NewGetReserveNormalizedIncomeRequest(contract, asset *types.Address) *GetReserveNormalizedIncomeRequest {
	return &GetReserveNormalizedIncomeRequest{
		Contract: contract,
		Asset:    asset,
	}
}

func (r *GetReserveNormalizedIncomeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GetReserveNormalizedVariableDebtRequest is getReserveNormalizedVariableDebt(asset)'s input on Contract.
type GetReserveNormalizedVariableDebtRequest struct {
	Contract *types.Address
	Asset    *types.Address
}

func NewGetReserveNormalizedVariableDebtRequest(contract, asset *types.Address) *GetReserveNormalizedVariableDebtRequest {
	return &GetReserveNormalizedVariableDebtRequest{
		Contract: contract,
		Asset:    asset,
	}
}

func (r *GetReserveNormalizedVariableDebtRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GetRevisionRequest is POOL_REVISION()'s input on Contract.
type GetRevisionRequest struct {
	Contract *types.Address
}

func NewGetRevisionRequest(contract *types.Address) *GetRevisionRequest {
	return &GetRevisionRequest{
		Contract: contract,
	}
}

func (r *GetRevisionRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GetConfigurationRequest is getConfiguration(asset)'s input on Contract.
type GetConfigurationRequest struct {
	Contract *types.Address
	Asset    *types.Address
}

func NewGetConfigurationRequest(contract, asset *types.Address) *GetConfigurationRequest {
	return &GetConfigurationRequest{
		Contract: contract,
		Asset:    asset,
	}
}

func (r *GetConfigurationRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GetUserConfigurationRequest is getUserConfiguration(user)'s input on Contract.
type GetUserConfigurationRequest struct {
	Contract *types.Address
	User     *types.Address
}

func NewGetUserConfigurationRequest(contract, user *types.Address) *GetUserConfigurationRequest {
	return &GetUserConfigurationRequest{
		Contract: contract,
		User:     user,
	}
}

func (r *GetUserConfigurationRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GetUserEModeRequest is getUserEMode(user)'s input on Contract.
type GetUserEModeRequest struct {
	Contract *types.Address
	User     *types.Address
}

func NewGetUserEModeRequest(contract, user *types.Address) *GetUserEModeRequest {
	return &GetUserEModeRequest{
		Contract: contract,
		User:     user,
	}
}

func (r *GetUserEModeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GetReservesListRequest is getReservesList()'s input on Contract.
type GetReservesListRequest struct {
	Contract *types.Address
}

func NewGetReservesListRequest(contract *types.Address) *GetReservesListRequest {
	return &GetReservesListRequest{
		Contract: contract,
	}
}

func (r *GetReservesListRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GetAddressesProviderRequest is ADDRESSES_PROVIDER()'s input on Contract.
type GetAddressesProviderRequest struct {
	Contract *types.Address
}

func NewGetAddressesProviderRequest(contract *types.Address) *GetAddressesProviderRequest {
	return &GetAddressesProviderRequest{
		Contract: contract,
	}
}

func (r *GetAddressesProviderRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GetReserveAddressByIDRequest is getReserveAddressById(id)'s input on Contract.
type GetReserveAddressByIDRequest struct {
	Contract *types.Address
	ID       uint16
}

func NewGetReserveAddressByIDRequest(contract *types.Address, id uint16) *GetReserveAddressByIDRequest {
	return &GetReserveAddressByIDRequest{
		Contract: contract,
		ID:       id,
	}
}

func (r *GetReserveAddressByIDRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// UserAccountData is getUserAccountData's result: base-currency totals, bps thresholds and a WAD health factor.
type UserAccountData struct {
	TotalCollateralBase         *big.Int
	TotalDebtBase               *big.Int
	AvailableBorrowsBase        *big.Int
	CurrentLiquidationThreshold *big.Int
	LTV                         *big.Int
	HealthFactor                *big.Int
}

func NewUserAccountData(totalCollateralBase, totalDebtBase, availableBorrowsBase, currentLiquidationThreshold, ltv, healthFactor *big.Int) *UserAccountData {
	return &UserAccountData{
		TotalCollateralBase:         totalCollateralBase,
		TotalDebtBase:               totalDebtBase,
		AvailableBorrowsBase:        availableBorrowsBase,
		CurrentLiquidationThreshold: currentLiquidationThreshold,
		LTV:                         ltv,
		HealthFactor:                healthFactor,
	}
}

// ReserveDataLegacy mirrors DataTypes.ReserveDataLegacy; Configuration is the raw ReserveConfigurationMap word.
type ReserveDataLegacy struct {
	Configuration               *big.Int
	LiquidityIndex              *big.Int
	CurrentLiquidityRate        *big.Int
	VariableBorrowIndex         *big.Int
	CurrentVariableBorrowRate   *big.Int
	CurrentStableBorrowRate     *big.Int
	LastUpdateTimestamp         uint64
	ID                          uint16
	ATokenAddress               *types.Address
	StableDebtTokenAddress      *types.Address
	VariableDebtTokenAddress    *types.Address
	InterestRateStrategyAddress *types.Address
	AccruedToTreasury           *big.Int
	Unbacked                    *big.Int
	IsolationModeTotalDebt      *big.Int
}

func NewReserveDataLegacy(
	configuration, liquidityIndex, currentLiquidityRate, variableBorrowIndex, currentVariableBorrowRate, currentStableBorrowRate *big.Int,
	lastUpdateTimestamp uint64,
	id uint16,
	aTokenAddress, stableDebtTokenAddress, variableDebtTokenAddress, interestRateStrategyAddress *types.Address,
	accruedToTreasury, unbacked, isolationModeTotalDebt *big.Int,
) *ReserveDataLegacy {
	return &ReserveDataLegacy{
		Configuration:               configuration,
		LiquidityIndex:              liquidityIndex,
		CurrentLiquidityRate:        currentLiquidityRate,
		VariableBorrowIndex:         variableBorrowIndex,
		CurrentVariableBorrowRate:   currentVariableBorrowRate,
		CurrentStableBorrowRate:     currentStableBorrowRate,
		LastUpdateTimestamp:         lastUpdateTimestamp,
		ID:                          id,
		ATokenAddress:               aTokenAddress,
		StableDebtTokenAddress:      stableDebtTokenAddress,
		VariableDebtTokenAddress:    variableDebtTokenAddress,
		InterestRateStrategyAddress: interestRateStrategyAddress,
		AccruedToTreasury:           accruedToTreasury,
		Unbacked:                    unbacked,
		IsolationModeTotalDebt:      isolationModeTotalDebt,
	}
}

// SupplyEvent mirrors IPool's Supply event.
type SupplyEvent struct {
	Contract     *types.Address
	Reserve      *types.Address
	User         *types.Address
	OnBehalfOf   *types.Address
	Amount       *big.Int
	ReferralCode uint16
}

func NewSupplyEvent(contract, reserve, user, onBehalfOf *types.Address, amount *big.Int, referralCode uint16) *SupplyEvent {
	return &SupplyEvent{
		Contract:     contract,
		Reserve:      reserve,
		User:         user,
		OnBehalfOf:   onBehalfOf,
		Amount:       amount,
		ReferralCode: referralCode,
	}
}

// WithdrawEvent mirrors IPool's Withdraw event.
type WithdrawEvent struct {
	Contract *types.Address
	Reserve  *types.Address
	User     *types.Address
	To       *types.Address
	Amount   *big.Int
}

func NewWithdrawEvent(contract, reserve, user, to *types.Address, amount *big.Int) *WithdrawEvent {
	return &WithdrawEvent{
		Contract: contract,
		Reserve:  reserve,
		User:     user,
		To:       to,
		Amount:   amount,
	}
}

// BorrowEvent mirrors IPool's Borrow event; BorrowRate is in ray.
type BorrowEvent struct {
	Contract         *types.Address
	Reserve          *types.Address
	User             *types.Address
	OnBehalfOf       *types.Address
	Amount           *big.Int
	InterestRateMode InterestRateMode
	BorrowRate       *big.Int
	ReferralCode     uint16
}

func NewBorrowEvent(contract, reserve, user, onBehalfOf *types.Address, amount *big.Int, interestRateMode InterestRateMode, borrowRate *big.Int, referralCode uint16) *BorrowEvent {
	return &BorrowEvent{
		Contract:         contract,
		Reserve:          reserve,
		User:             user,
		OnBehalfOf:       onBehalfOf,
		Amount:           amount,
		InterestRateMode: interestRateMode,
		BorrowRate:       borrowRate,
		ReferralCode:     referralCode,
	}
}

// RepayEvent mirrors IPool's Repay event.
type RepayEvent struct {
	Contract   *types.Address
	Reserve    *types.Address
	User       *types.Address
	Repayer    *types.Address
	Amount     *big.Int
	UseATokens bool
}

func NewRepayEvent(contract, reserve, user, repayer *types.Address, amount *big.Int, useATokens bool) *RepayEvent {
	return &RepayEvent{
		Contract:   contract,
		Reserve:    reserve,
		User:       user,
		Repayer:    repayer,
		Amount:     amount,
		UseATokens: useATokens,
	}
}

// ReserveUsedAsCollateralEnabledEvent mirrors IPool's ReserveUsedAsCollateralEnabled event.
type ReserveUsedAsCollateralEnabledEvent struct {
	Contract *types.Address
	Reserve  *types.Address
	User     *types.Address
}

func NewReserveUsedAsCollateralEnabledEvent(contract, reserve, user *types.Address) *ReserveUsedAsCollateralEnabledEvent {
	return &ReserveUsedAsCollateralEnabledEvent{
		Contract: contract,
		Reserve:  reserve,
		User:     user,
	}
}

// ReserveUsedAsCollateralDisabledEvent mirrors IPool's ReserveUsedAsCollateralDisabled event.
type ReserveUsedAsCollateralDisabledEvent struct {
	Contract *types.Address
	Reserve  *types.Address
	User     *types.Address
}

func NewReserveUsedAsCollateralDisabledEvent(contract, reserve, user *types.Address) *ReserveUsedAsCollateralDisabledEvent {
	return &ReserveUsedAsCollateralDisabledEvent{
		Contract: contract,
		Reserve:  reserve,
		User:     user,
	}
}
