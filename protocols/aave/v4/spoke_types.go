package v4

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

// Reserve flag bits from ReserveFlagsMap.
const (
	ReserveFlagPaused               uint8 = 0x01
	ReserveFlagFrozen               uint8 = 0x02
	ReserveFlagBorrowable           uint8 = 0x04
	ReserveFlagReceiveSharesEnabled uint8 = 0x08
)

// SpokeRequest is the input of a Spoke's parameterless getters on Contract.
type SpokeRequest struct {
	Contract *types.Address
}

func NewSpokeRequest(contract *types.Address) *SpokeRequest {
	return &SpokeRequest{
		Contract: contract,
	}
}

func (r *SpokeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SpokeReserveRequest is the input of a Spoke's per-reserve getters for ReserveID on Contract.
type SpokeReserveRequest struct {
	Contract  *types.Address
	ReserveID *big.Int
}

func NewSpokeReserveRequest(contract *types.Address, reserveID *big.Int) *SpokeReserveRequest {
	return &SpokeReserveRequest{
		Contract:  contract,
		ReserveID: reserveID,
	}
}

func (r *SpokeReserveRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// SpokeUserRequest is the input of a Spoke's per-user getters for User on Contract.
type SpokeUserRequest struct {
	Contract *types.Address
	User     *types.Address
}

func NewSpokeUserRequest(contract, user *types.Address) *SpokeUserRequest {
	return &SpokeUserRequest{
		Contract: contract,
		User:     user,
	}
}

func (r *SpokeUserRequest) Validate() error {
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

// SpokeUserReserveRequest is the input of a Spoke's per-user, per-reserve getters for User and ReserveID on Contract.
type SpokeUserReserveRequest struct {
	Contract  *types.Address
	ReserveID *big.Int
	User      *types.Address
}

func NewSpokeUserReserveRequest(contract *types.Address, reserveID *big.Int, user *types.Address) *SpokeUserReserveRequest {
	return &SpokeUserReserveRequest{
		Contract:  contract,
		ReserveID: reserveID,
		User:      user,
	}
}

func (r *SpokeUserReserveRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GetDynamicReserveConfigRequest is getDynamicReserveConfig(reserveId, dynamicConfigKey)'s input on Contract.
type GetDynamicReserveConfigRequest struct {
	Contract         *types.Address
	ReserveID        *big.Int
	DynamicConfigKey uint32
}

func NewGetDynamicReserveConfigRequest(contract *types.Address, reserveID *big.Int, dynamicConfigKey uint32) *GetDynamicReserveConfigRequest {
	return &GetDynamicReserveConfigRequest{
		Contract:         contract,
		ReserveID:        reserveID,
		DynamicConfigKey: dynamicConfigKey,
	}
}

func (r *GetDynamicReserveConfigRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// GetReserveIDRequest is getReserveId(hub, assetId)'s input on Contract.
type GetReserveIDRequest struct {
	Contract *types.Address
	Hub      *types.Address
	AssetID  *big.Int
}

func NewGetReserveIDRequest(contract, hub *types.Address, assetID *big.Int) *GetReserveIDRequest {
	return &GetReserveIDRequest{
		Contract: contract,
		Hub:      hub,
		AssetID:  assetID,
	}
}

func (r *GetReserveIDRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Hub == nil {
		return fmt.Errorf("%w: hub is nil", bind.ErrInvalidRequest)
	}

	if r.AssetID == nil {
		return fmt.Errorf("%w: assetId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.AssetID, 256) {
		return fmt.Errorf("%w: assetId is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// GetLiquidationBonusRequest is getLiquidationBonus(reserveId, user, healthFactor)'s input on Contract, with HealthFactor in WAD.
type GetLiquidationBonusRequest struct {
	Contract     *types.Address
	ReserveID    *big.Int
	User         *types.Address
	HealthFactor *big.Int
}

func NewGetLiquidationBonusRequest(contract *types.Address, reserveID *big.Int, user *types.Address, healthFactor *big.Int) *GetLiquidationBonusRequest {
	return &GetLiquidationBonusRequest{
		Contract:     contract,
		ReserveID:    reserveID,
		User:         user,
		HealthFactor: healthFactor,
	}
}

func (r *GetLiquidationBonusRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	if r.HealthFactor == nil {
		return fmt.Errorf("%w: healthFactor is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.HealthFactor, 256) {
		return fmt.Errorf("%w: healthFactor is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// IsPositionManagerRequest is isPositionManager(user, positionManager)'s input on Contract.
type IsPositionManagerRequest struct {
	Contract        *types.Address
	User            *types.Address
	PositionManager *types.Address
}

func NewIsPositionManagerRequest(contract, user, positionManager *types.Address) *IsPositionManagerRequest {
	return &IsPositionManagerRequest{
		Contract:        contract,
		User:            user,
		PositionManager: positionManager,
	}
}

func (r *IsPositionManagerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	if r.PositionManager == nil {
		return fmt.Errorf("%w: positionManager is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// IsPositionManagerActiveRequest is isPositionManagerActive(positionManager)'s input on Contract.
type IsPositionManagerActiveRequest struct {
	Contract        *types.Address
	PositionManager *types.Address
}

func NewIsPositionManagerActiveRequest(contract, positionManager *types.Address) *IsPositionManagerActiveRequest {
	return &IsPositionManagerActiveRequest{
		Contract:        contract,
		PositionManager: positionManager,
	}
}

func (r *IsPositionManagerActiveRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.PositionManager == nil {
		return fmt.Errorf("%w: positionManager is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// Reserve mirrors ISpoke.Reserve, where Flags holds the ReserveFlag bits.
type Reserve struct {
	Underlying       *types.Address
	Hub              *types.Address
	AssetID          uint16
	Decimals         uint8
	CollateralRisk   *big.Int
	Flags            uint8
	DynamicConfigKey uint32
}

func NewReserve(underlying, hub *types.Address, assetID uint16, decimals uint8, collateralRisk *big.Int, flags uint8, dynamicConfigKey uint32) *Reserve {
	return &Reserve{
		Underlying:       underlying,
		Hub:              hub,
		AssetID:          assetID,
		Decimals:         decimals,
		CollateralRisk:   collateralRisk,
		Flags:            flags,
		DynamicConfigKey: dynamicConfigKey,
	}
}

// Paused reports the paused flag.
func (r *Reserve) Paused() bool {
	return r.Flags&ReserveFlagPaused != 0
}

// Frozen reports the frozen flag.
func (r *Reserve) Frozen() bool {
	return r.Flags&ReserveFlagFrozen != 0
}

// Borrowable reports the borrowable flag.
func (r *Reserve) Borrowable() bool {
	return r.Flags&ReserveFlagBorrowable != 0
}

// ReceiveSharesEnabled reports whether liquidators may take collateral as supply shares.
func (r *Reserve) ReceiveSharesEnabled() bool {
	return r.Flags&ReserveFlagReceiveSharesEnabled != 0
}

// ReserveConfig mirrors ISpoke.ReserveConfig, with CollateralRisk in BPS.
type ReserveConfig struct {
	CollateralRisk       *big.Int
	Paused               bool
	Frozen               bool
	Borrowable           bool
	ReceiveSharesEnabled bool
}

func NewReserveConfig(collateralRisk *big.Int, paused, frozen, borrowable, receiveSharesEnabled bool) *ReserveConfig {
	return &ReserveConfig{
		CollateralRisk:       collateralRisk,
		Paused:               paused,
		Frozen:               frozen,
		Borrowable:           borrowable,
		ReceiveSharesEnabled: receiveSharesEnabled,
	}
}

// DynamicReserveConfig mirrors ISpoke.DynamicReserveConfig, with every field in BPS.
type DynamicReserveConfig struct {
	CollateralFactor    uint16
	MaxLiquidationBonus uint32
	LiquidationFee      uint16
}

func NewDynamicReserveConfig(collateralFactor uint16, maxLiquidationBonus uint32, liquidationFee uint16) *DynamicReserveConfig {
	return &DynamicReserveConfig{
		CollateralFactor:    collateralFactor,
		MaxLiquidationBonus: maxLiquidationBonus,
		LiquidationFee:      liquidationFee,
	}
}

// LiquidationConfig mirrors ISpoke.LiquidationConfig, with health factors in WAD and the bonus factor in BPS.
type LiquidationConfig struct {
	TargetHealthFactor      *big.Int
	HealthFactorForMaxBonus uint64
	LiquidationBonusFactor  uint16
}

func NewLiquidationConfig(targetHealthFactor *big.Int, healthFactorForMaxBonus uint64, liquidationBonusFactor uint16) *LiquidationConfig {
	return &LiquidationConfig{
		TargetHealthFactor:      targetHealthFactor,
		HealthFactorForMaxBonus: healthFactorForMaxBonus,
		LiquidationBonusFactor:  liquidationBonusFactor,
	}
}

// UserPosition mirrors ISpoke.UserPosition, where PremiumOffsetRay is signed and scaled by RAY.
type UserPosition struct {
	DrawnShares      *big.Int
	PremiumShares    *big.Int
	PremiumOffsetRay *big.Int
	SuppliedShares   *big.Int
	DynamicConfigKey uint32
}

func NewUserPosition(drawnShares, premiumShares, premiumOffsetRay, suppliedShares *big.Int, dynamicConfigKey uint32) *UserPosition {
	return &UserPosition{
		DrawnShares:      drawnShares,
		PremiumShares:    premiumShares,
		PremiumOffsetRay: premiumOffsetRay,
		SuppliedShares:   suppliedShares,
		DynamicConfigKey: dynamicConfigKey,
	}
}

// Validate checks that the shares are set and fit their uint120 slots and the premium offset fits its int200 slot, as ISpoke.UserPosition stores them.
func (p *UserPosition) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: position is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.DrawnShares, 120) {
		return fmt.Errorf("%w: drawn shares %v are not a uint120", bind.ErrInvalidRequest, p.DrawnShares)
	}

	if !ops.IsUint(p.PremiumShares, 120) {
		return fmt.Errorf("%w: premium shares %v are not a uint120", bind.ErrInvalidRequest, p.PremiumShares)
	}

	if !ops.IsInt(p.PremiumOffsetRay, 200) {
		return fmt.Errorf("%w: premium offset %v is not an int200", bind.ErrInvalidRequest, p.PremiumOffsetRay)
	}

	if !ops.IsUint(p.SuppliedShares, 120) {
		return fmt.Errorf("%w: supplied shares %v are not a uint120", bind.ErrInvalidRequest, p.SuppliedShares)
	}

	return nil
}

// UserAccountData mirrors ISpoke.UserAccountData, where values are 1e26 per USD, TotalDebtValueRay is a further RAY up, and HealthFactor is WAD.
type UserAccountData struct {
	RiskPremium           *big.Int
	AvgCollateralFactor   *big.Int
	HealthFactor          *big.Int
	TotalCollateralValue  *big.Int
	TotalDebtValueRay     *big.Int
	ActiveCollateralCount *big.Int
	BorrowCount           *big.Int
}

func NewUserAccountData(riskPremium, avgCollateralFactor, healthFactor, totalCollateralValue, totalDebtValueRay, activeCollateralCount, borrowCount *big.Int) *UserAccountData {
	return &UserAccountData{
		RiskPremium:           riskPremium,
		AvgCollateralFactor:   avgCollateralFactor,
		HealthFactor:          healthFactor,
		TotalCollateralValue:  totalCollateralValue,
		TotalDebtValueRay:     totalDebtValueRay,
		ActiveCollateralCount: activeCollateralCount,
		BorrowCount:           borrowCount,
	}
}

// Debt is a drawn and premium debt pair from getReserveDebt or getUserDebt.
type Debt struct {
	Drawn   *big.Int
	Premium *big.Int
}

func NewDebt(drawn, premium *big.Int) *Debt {
	return &Debt{
		Drawn:   drawn,
		Premium: premium,
	}
}

// UserReserveStatus is getUserReserveStatus's pair, where collateral only counts while the collateral factor is above zero.
type UserReserveStatus struct {
	UsingAsCollateral bool
	Borrowing         bool
}

func NewUserReserveStatus(usingAsCollateral, borrowing bool) *UserReserveStatus {
	return &UserReserveStatus{
		UsingAsCollateral: usingAsCollateral,
		Borrowing:         borrowing,
	}
}

// MaxAmount returns type(uint256).max, which withdraw and repay read as the whole supply or debt.
func MaxAmount() *big.Int {
	return ops.MaxUint(256)
}

// SupplyRequest is supply(reserveId, amount, onBehalfOf)'s input on Contract, pulling Amount of the reserve underlying from the caller into OnBehalfOf's position.
type SupplyRequest struct {
	Contract   *types.Address
	ReserveID  *big.Int
	Amount     *big.Int
	OnBehalfOf *types.Address
}

func NewSupplyRequest(contract *types.Address, reserveID, amount *big.Int, onBehalfOf *types.Address) *SupplyRequest {
	return &SupplyRequest{
		Contract:   contract,
		ReserveID:  reserveID,
		Amount:     amount,
		OnBehalfOf: onBehalfOf,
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

	if r.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if ops.BigIsZero(r.Amount) {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if r.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// WithdrawRequest is withdraw(reserveId, amount, onBehalfOf)'s input on Contract, paying the caller up to Amount from OnBehalfOf's supply, where MaxAmount withdraws it all.
type WithdrawRequest struct {
	Contract   *types.Address
	ReserveID  *big.Int
	Amount     *big.Int
	OnBehalfOf *types.Address
}

func NewWithdrawRequest(contract *types.Address, reserveID, amount *big.Int, onBehalfOf *types.Address) *WithdrawRequest {
	return &WithdrawRequest{
		Contract:   contract,
		ReserveID:  reserveID,
		Amount:     amount,
		OnBehalfOf: onBehalfOf,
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

	if r.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if ops.BigIsZero(r.Amount) {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if r.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// BorrowRequest is borrow(reserveId, amount, onBehalfOf)'s input on Contract, charging OnBehalfOf and paying the caller.
type BorrowRequest struct {
	Contract   *types.Address
	ReserveID  *big.Int
	Amount     *big.Int
	OnBehalfOf *types.Address
}

func NewBorrowRequest(contract *types.Address, reserveID, amount *big.Int, onBehalfOf *types.Address) *BorrowRequest {
	return &BorrowRequest{
		Contract:   contract,
		ReserveID:  reserveID,
		Amount:     amount,
		OnBehalfOf: onBehalfOf,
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

	if r.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if ops.BigIsZero(r.Amount) {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if r.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// RepayRequest is repay(reserveId, amount, onBehalfOf)'s input on Contract, pulling up to Amount from the caller against OnBehalfOf's debt, where MaxAmount repays it all.
type RepayRequest struct {
	Contract   *types.Address
	ReserveID  *big.Int
	Amount     *big.Int
	OnBehalfOf *types.Address
}

func NewRepayRequest(contract *types.Address, reserveID, amount *big.Int, onBehalfOf *types.Address) *RepayRequest {
	return &RepayRequest{
		Contract:   contract,
		ReserveID:  reserveID,
		Amount:     amount,
		OnBehalfOf: onBehalfOf,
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

	if r.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if ops.BigIsZero(r.Amount) {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if r.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// SetUsingAsCollateralRequest is setUsingAsCollateral(reserveId, usingAsCollateral, onBehalfOf)'s input on Contract.
type SetUsingAsCollateralRequest struct {
	Contract          *types.Address
	ReserveID         *big.Int
	UsingAsCollateral bool
	OnBehalfOf        *types.Address
}

func NewSetUsingAsCollateralRequest(contract *types.Address, reserveID *big.Int, usingAsCollateral bool, onBehalfOf *types.Address) *SetUsingAsCollateralRequest {
	return &SetUsingAsCollateralRequest{
		Contract:          contract,
		ReserveID:         reserveID,
		UsingAsCollateral: usingAsCollateral,
		OnBehalfOf:        onBehalfOf,
	}
}

func (r *SetUsingAsCollateralRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// SetUserPositionManagerRequest is setUserPositionManager(positionManager, approve)'s input on Contract, granting or revoking PositionManager for the caller.
type SetUserPositionManagerRequest struct {
	Contract        *types.Address
	PositionManager *types.Address
	Approve         bool
}

func NewSetUserPositionManagerRequest(contract, positionManager *types.Address, approve bool) *SetUserPositionManagerRequest {
	return &SetUserPositionManagerRequest{
		Contract:        contract,
		PositionManager: positionManager,
		Approve:         approve,
	}
}

func (r *SetUserPositionManagerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.PositionManager == nil {
		return fmt.Errorf("%w: positionManager is nil", bind.ErrInvalidRequest)
	}

	if r.PositionManager.IsZero() {
		return fmt.Errorf("%w: positionManager is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// NewSpokeDomain returns the EIP-712 domain the Spoke at spoke checks signed position manager updates against.
func NewSpokeDomain(chainID *big.Int, spoke *types.Address) *eip712.Domain {
	return eip712.NewDomain("Spoke", "1", chainID, spoke, nil)
}

// PackKeyNonce returns the keyNonce NoncesKeyed expects, key in the top 192 bits and seq in the low 64.
func PackKeyNonce(key *big.Int, seq uint64) (*big.Int, error) {
	if key == nil {
		return nil, fmt.Errorf("aavev4: packKeyNonce: %w: key is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(key, 192) {
		return nil, fmt.Errorf("aavev4: packKeyNonce: %w: key is out of uint192 range", bind.ErrInvalidRequest)
	}

	n := new(big.Int).Lsh(key, 64)
	return n.Or(n, new(big.Int).SetUint64(seq)), nil
}

// UnpackKeyNonce splits a keyNonce from nonces into its key and sequence.
func UnpackKeyNonce(keyNonce *big.Int) (*big.Int, uint64, error) {
	if keyNonce == nil {
		return nil, 0, fmt.Errorf("aavev4: unpackKeyNonce: %w: keyNonce is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(keyNonce, 256) {
		return nil, 0, fmt.Errorf("aavev4: unpackKeyNonce: %w: keyNonce is out of uint256 range", bind.ErrInvalidRequest)
	}

	seq := new(big.Int).And(keyNonce, new(big.Int).SetUint64(^uint64(0)))
	return new(big.Int).Rsh(keyNonce, 64), seq.Uint64(), nil
}

// KeyedNonceRequest is nonces(owner, key)'s input on the Spoke or an EIP-712 position manager Contract.
type KeyedNonceRequest struct {
	Contract *types.Address
	Owner    *types.Address
	Key      *big.Int
}

func NewKeyedNonceRequest(contract, owner *types.Address, key *big.Int) *KeyedNonceRequest {
	return &KeyedNonceRequest{
		Contract: contract,
		Owner:    owner,
		Key:      key,
	}
}

func (r *KeyedNonceRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	if r.Key == nil {
		return fmt.Errorf("%w: key is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Key, 192) {
		return fmt.Errorf("%w: key is out of uint192 range", bind.ErrInvalidRequest)
	}

	return nil
}

// UseNonceRequest is useNonce(key)'s input on the Spoke or an EIP-712 position manager Contract, burning the caller's next nonce under Key.
type UseNonceRequest struct {
	Contract *types.Address
	Key      *big.Int
}

func NewUseNonceRequest(contract *types.Address, key *big.Int) *UseNonceRequest {
	return &UseNonceRequest{
		Contract: contract,
		Key:      key,
	}
}

func (r *UseNonceRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Key == nil {
		return fmt.Errorf("%w: key is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Key, 192) {
		return fmt.Errorf("%w: key is out of uint192 range", bind.ErrInvalidRequest)
	}

	return nil
}

// setUserPositionManagersTypes matches SET_USER_POSITION_MANAGERS_TYPEHASH.
var setUserPositionManagersTypes = eip712.Types{
	"SetUserPositionManagers": {
		eip712.NewField("onBehalfOf", abi.Address.String()),
		eip712.NewField("updates", "PositionManagerUpdate[]"),
		eip712.NewField("nonce", abi.Uint256.String()),
		eip712.NewField("deadline", abi.Uint256.String()),
	},
	"PositionManagerUpdate": {
		eip712.NewField("positionManager", abi.Address.String()),
		eip712.NewField("approve", abi.Bool.String()),
	},
}

// PositionManagerUpdate is ISpoke.PositionManagerUpdate, approving or revoking PositionManager.
type PositionManagerUpdate struct {
	PositionManager *types.Address
	Approve         bool
}

func NewPositionManagerUpdate(positionManager *types.Address, approve bool) *PositionManagerUpdate {
	return &PositionManagerUpdate{
		PositionManager: positionManager,
		Approve:         approve,
	}
}

// SetUserPositionManagersIntent is ISpoke.SetUserPositionManagers, applying Updates for OnBehalfOf, where a position manager's setSelfAsUserPositionManagerWithSig takes the same signature over one update naming itself.
type SetUserPositionManagersIntent struct {
	OnBehalfOf *types.Address
	Updates    []*PositionManagerUpdate
	Nonce      *big.Int
	Deadline   *big.Int
}

func NewSetUserPositionManagersIntent(onBehalfOf *types.Address, updates []*PositionManagerUpdate, nonce, deadline *big.Int) *SetUserPositionManagersIntent {
	return &SetUserPositionManagersIntent{
		OnBehalfOf: onBehalfOf,
		Updates:    updates,
		Nonce:      nonce,
		Deadline:   deadline,
	}
}

func (p *SetUserPositionManagersIntent) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: params are nil", bind.ErrInvalidRequest)
	}

	if p.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if p.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	for i, u := range p.Updates {
		if u == nil {
			return fmt.Errorf("%w: update %d is nil", bind.ErrInvalidRequest, i)
		}

		if u.PositionManager == nil {
			return fmt.Errorf("%w: update %d positionManager is nil", bind.ErrInvalidRequest, i)
		}
	}

	if p.Nonce == nil {
		return fmt.Errorf("%w: nonce is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Nonce, 256) {
		return fmt.Errorf("%w: nonce is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Deadline, 256) {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// Hash returns the EIP-712 digest OnBehalfOf signs for p under domain, a NewSpokeDomain.
func (p *SetUserPositionManagersIntent) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setUserPositionManagersIntent: hash: %w", err)
	}

	if domain == nil {
		return nil, fmt.Errorf("aavev4: setUserPositionManagersIntent: hash: %w: domain is nil", bind.ErrInvalidRequest)
	}

	updates := make([]eip712.Message, 0, len(p.Updates))
	for _, u := range p.Updates {
		updates = append(updates, eip712.Message{"positionManager": u.PositionManager, "approve": u.Approve})
	}
	message := eip712.Message{
		"onBehalfOf": p.OnBehalfOf,
		"updates":    updates,
		"nonce":      p.Nonce,
		"deadline":   p.Deadline,
	}

	h, err := eip712.Hash(domain, "SetUserPositionManagers", setUserPositionManagersTypes, message)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setUserPositionManagersIntent: hash: %w", err)
	}

	return h, nil
}

// Sign returns signer's signature over p's digest under domain, so pass LegacyBytes() as the call's signature.
func (p *SetUserPositionManagersIntent) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("aavev4: setUserPositionManagersIntent: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setUserPositionManagersIntent: sign: %w", err)
	}

	return sig, nil
}

// SetUserPositionManagersWithSigRequest is setUserPositionManagersWithSig(params, signature)'s input on the Spoke Contract, where Signature is the signer's LegacyBytes() or an ERC-1271 signature.
type SetUserPositionManagersWithSigRequest struct {
	Contract  *types.Address
	Params    *SetUserPositionManagersIntent
	Signature []byte
}

func NewSetUserPositionManagersWithSigRequest(contract *types.Address, params *SetUserPositionManagersIntent, signature []byte) *SetUserPositionManagersWithSigRequest {
	return &SetUserPositionManagersWithSigRequest{
		Contract:  contract,
		Params:    params,
		Signature: signature,
	}
}

func (r *SetUserPositionManagersWithSigRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if err := r.Params.Validate(); err != nil {
		return err
	}

	if len(r.Signature) == 0 {
		return fmt.Errorf("%w: signature is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// ActionResult is the shares and asset amount supply, withdraw, borrow and repay return.
type ActionResult struct {
	Shares *big.Int
	Amount *big.Int
}

func NewActionResult(shares, amount *big.Int) *ActionResult {
	return &ActionResult{
		Shares: shares,
		Amount: amount,
	}
}

// PremiumDelta mirrors IHubBase.PremiumDelta, with the offset and restored premium scaled by RAY.
type PremiumDelta struct {
	SharesDelta        *big.Int
	OffsetRayDelta     *big.Int
	RestoredPremiumRay *big.Int
}

func NewPremiumDelta(sharesDelta, offsetRayDelta, restoredPremiumRay *big.Int) *PremiumDelta {
	return &PremiumDelta{
		SharesDelta:        sharesDelta,
		OffsetRayDelta:     offsetRayDelta,
		RestoredPremiumRay: restoredPremiumRay,
	}
}

// SupplyEvent is a Supply log, where User owns the position and Caller paid, with Contract the Spoke that emitted it.
type SupplyEvent struct {
	Contract       *types.Address
	ReserveID      *big.Int
	Caller         *types.Address
	User           *types.Address
	SuppliedShares *big.Int
	SuppliedAmount *big.Int
}

func NewSupplyEvent(contract *types.Address, reserveID *big.Int, caller, user *types.Address, suppliedShares, suppliedAmount *big.Int) *SupplyEvent {
	return &SupplyEvent{
		Contract:       contract,
		ReserveID:      reserveID,
		Caller:         caller,
		User:           user,
		SuppliedShares: suppliedShares,
		SuppliedAmount: suppliedAmount,
	}
}

// WithdrawEvent is a Withdraw log, where User owned the supply and Caller received the assets, with Contract the Spoke that emitted it.
type WithdrawEvent struct {
	Contract        *types.Address
	ReserveID       *big.Int
	Caller          *types.Address
	User            *types.Address
	WithdrawnShares *big.Int
	WithdrawnAmount *big.Int
}

func NewWithdrawEvent(contract *types.Address, reserveID *big.Int, caller, user *types.Address, withdrawnShares, withdrawnAmount *big.Int) *WithdrawEvent {
	return &WithdrawEvent{
		Contract:        contract,
		ReserveID:       reserveID,
		Caller:          caller,
		User:            user,
		WithdrawnShares: withdrawnShares,
		WithdrawnAmount: withdrawnAmount,
	}
}

// BorrowEvent is a Borrow log, where User owes the debt and Caller received the assets, with Contract the Spoke that emitted it.
type BorrowEvent struct {
	Contract    *types.Address
	ReserveID   *big.Int
	Caller      *types.Address
	User        *types.Address
	DrawnShares *big.Int
	DrawnAmount *big.Int
}

func NewBorrowEvent(contract *types.Address, reserveID *big.Int, caller, user *types.Address, drawnShares, drawnAmount *big.Int) *BorrowEvent {
	return &BorrowEvent{
		Contract:    contract,
		ReserveID:   reserveID,
		Caller:      caller,
		User:        user,
		DrawnShares: drawnShares,
		DrawnAmount: drawnAmount,
	}
}

// RepayEvent is a Repay log, where TotalAmountRepaid covers drawn and premium debt, with Contract the Spoke that emitted it.
type RepayEvent struct {
	Contract          *types.Address
	ReserveID         *big.Int
	Caller            *types.Address
	User              *types.Address
	DrawnShares       *big.Int
	TotalAmountRepaid *big.Int
	PremiumDelta      *PremiumDelta
}

func NewRepayEvent(contract *types.Address, reserveID *big.Int, caller, user *types.Address, drawnShares, totalAmountRepaid *big.Int, premiumDelta *PremiumDelta) *RepayEvent {
	return &RepayEvent{
		Contract:          contract,
		ReserveID:         reserveID,
		Caller:            caller,
		User:              user,
		DrawnShares:       drawnShares,
		TotalAmountRepaid: totalAmountRepaid,
		PremiumDelta:      premiumDelta,
	}
}

// SetUsingAsCollateralEvent is a SetUsingAsCollateral log, with Contract the Spoke that emitted it.
type SetUsingAsCollateralEvent struct {
	Contract          *types.Address
	ReserveID         *big.Int
	Caller            *types.Address
	User              *types.Address
	UsingAsCollateral bool
}

func NewSetUsingAsCollateralEvent(contract *types.Address, reserveID *big.Int, caller, user *types.Address, usingAsCollateral bool) *SetUsingAsCollateralEvent {
	return &SetUsingAsCollateralEvent{
		Contract:          contract,
		ReserveID:         reserveID,
		Caller:            caller,
		User:              user,
		UsingAsCollateral: usingAsCollateral,
	}
}

// SetUserPositionManagerEvent is a SetUserPositionManager log, with Contract the Spoke that emitted it.
type SetUserPositionManagerEvent struct {
	Contract        *types.Address
	User            *types.Address
	PositionManager *types.Address
	Approve         bool
}

func NewSetUserPositionManagerEvent(contract, user, positionManager *types.Address, approve bool) *SetUserPositionManagerEvent {
	return &SetUserPositionManagerEvent{
		Contract:        contract,
		User:            user,
		PositionManager: positionManager,
		Approve:         approve,
	}
}

// LiquidationCallEvent is a LiquidationCall log against User, with Contract the Spoke that emitted it.
type LiquidationCallEvent struct {
	Contract                     *types.Address
	CollateralReserveID          *big.Int
	DebtReserveID                *big.Int
	User                         *types.Address
	Liquidator                   *types.Address
	ReceiveShares                bool
	DebtAmountRestored           *big.Int
	DrawnSharesLiquidated        *big.Int
	PremiumDelta                 *PremiumDelta
	CollateralAmountRemoved      *big.Int
	CollateralSharesLiquidated   *big.Int
	CollateralSharesToLiquidator *big.Int
}

func NewLiquidationCallEvent(contract *types.Address, collateralReserveID, debtReserveID *big.Int, user, liquidator *types.Address, receiveShares bool, debtAmountRestored, drawnSharesLiquidated *big.Int, premiumDelta *PremiumDelta, collateralAmountRemoved, collateralSharesLiquidated, collateralSharesToLiquidator *big.Int) *LiquidationCallEvent {
	return &LiquidationCallEvent{
		Contract:                     contract,
		CollateralReserveID:          collateralReserveID,
		DebtReserveID:                debtReserveID,
		User:                         user,
		Liquidator:                   liquidator,
		ReceiveShares:                receiveShares,
		DebtAmountRestored:           debtAmountRestored,
		DrawnSharesLiquidated:        drawnSharesLiquidated,
		PremiumDelta:                 premiumDelta,
		CollateralAmountRemoved:      collateralAmountRemoved,
		CollateralSharesLiquidated:   collateralSharesLiquidated,
		CollateralSharesToLiquidator: collateralSharesToLiquidator,
	}
}
