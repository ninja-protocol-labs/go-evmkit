package v3

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
)

// MaxReservesCount is the most reserves a market lists, so the highest reserve ID is MaxReservesCount-1.
const MaxReservesCount = 128

// ReserveConfiguration is a reserve's ReserveConfigurationMap word, where getters read a copy and a nil word reads as zero.
type ReserveConfiguration struct {
	Data *big.Int
}

// NewReserveConfiguration returns a ReserveConfiguration holding a copy of data, turning nil into zero, so use ParseReserveConfiguration for words that may be missing.
func NewReserveConfiguration(data *big.Int) *ReserveConfiguration {
	c := new(big.Int)
	if data != nil {
		c.Set(data)
	}
	return &ReserveConfiguration{
		Data: c,
	}
}

// ParseReserveConfiguration returns a ReserveConfiguration holding a copy of data, failing when data is nil or not a uint256 word instead of reading it as zero.
func ParseReserveConfiguration(data *big.Int) (*ReserveConfiguration, error) {
	if data == nil {
		return nil, fmt.Errorf("aavev3: parseReserveConfiguration: %w: data is nil", bind.ErrInvalidRequest)
	}
	if data.Sign() < 0 || data.BitLen() > 256 {
		return nil, fmt.Errorf("aavev3: parseReserveConfiguration: %w: data %s: %w", bind.ErrInvalidRequest, data, abi.ErrIntegerOutOfRange)
	}
	return &ReserveConfiguration{
		Data: new(big.Int).Set(data),
	}, nil
}

// Validate reports whether Data fits a uint256 word, as a configuration decoded from the chain always does, and nil reads as zero.
func (r *ReserveConfiguration) Validate() error {
	if r == nil || r.Data == nil {
		return nil
	}
	if r.Data.Sign() < 0 || r.Data.BitLen() > 256 {
		return fmt.Errorf("aavev3: reserveConfiguration: data %s: %w", r.Data, abi.ErrIntegerOutOfRange)
	}
	return nil
}

func (r *ReserveConfiguration) field(start, width uint) *big.Int {
	if r == nil || r.Data == nil {
		return new(big.Int)
	}
	mask := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), width), big.NewInt(1))
	return new(big.Int).And(new(big.Int).Rsh(r.Data, start), mask)
}

func (r *ReserveConfiguration) flag(bit int) bool {
	if r == nil || r.Data == nil {
		return false
	}
	return r.Data.Bit(bit) == 1
}

// LTV returns bits 0-15, the loan to value in basis points.
func (r *ReserveConfiguration) LTV() *big.Int {
	return r.field(0, 16)
}

// LiquidationThreshold returns bits 16-31 in basis points.
func (r *ReserveConfiguration) LiquidationThreshold() *big.Int {
	return r.field(16, 16)
}

// LiquidationBonus returns bits 32-47 in basis points, 10000 plus the bonus.
func (r *ReserveConfiguration) LiquidationBonus() *big.Int {
	return r.field(32, 16)
}

// Decimals returns bits 48-55, the underlying token's decimals.
func (r *ReserveConfiguration) Decimals() *big.Int {
	return r.field(48, 8)
}

// IsActive reports bit 56.
func (r *ReserveConfiguration) IsActive() bool {
	return r.flag(56)
}

// IsFrozen reports bit 57.
func (r *ReserveConfiguration) IsFrozen() bool {
	return r.flag(57)
}

// IsBorrowingEnabled reports bit 58.
func (r *ReserveConfiguration) IsBorrowingEnabled() bool {
	return r.flag(58)
}

// IsStableRateBorrowingEnabled reports bit 59, deprecated since v3.2 and set only on older markets.
func (r *ReserveConfiguration) IsStableRateBorrowingEnabled() bool {
	return r.flag(59)
}

// IsPaused reports bit 60.
func (r *ReserveConfiguration) IsPaused() bool {
	return r.flag(60)
}

// IsBorrowableInIsolation reports bit 61, removed in v3.7, so later markets may keep a stale value.
func (r *ReserveConfiguration) IsBorrowableInIsolation() bool {
	return r.flag(61)
}

// IsSiloedBorrowing reports bit 62, removed in v3.7, so later markets may keep a stale value.
func (r *ReserveConfiguration) IsSiloedBorrowing() bool {
	return r.flag(62)
}

// IsFlashLoanEnabled reports bit 63.
func (r *ReserveConfiguration) IsFlashLoanEnabled() bool {
	return r.flag(63)
}

// ReserveFactor returns bits 64-79 in basis points.
func (r *ReserveConfiguration) ReserveFactor() *big.Int {
	return r.field(64, 16)
}

// BorrowCap returns bits 80-115 in whole tokens, where zero means no cap.
func (r *ReserveConfiguration) BorrowCap() *big.Int {
	return r.field(80, 36)
}

// SupplyCap returns bits 116-151 in whole tokens, where zero means no cap.
func (r *ReserveConfiguration) SupplyCap() *big.Int {
	return r.field(116, 36)
}

// LiquidationProtocolFee returns bits 152-167 in basis points of the liquidation bonus.
func (r *ReserveConfiguration) LiquidationProtocolFee() *big.Int {
	return r.field(152, 16)
}

// EModeCategory returns bits 168-175, deprecated since v3.2 where categories list reserves in bitmaps instead.
func (r *ReserveConfiguration) EModeCategory() *big.Int {
	return r.field(168, 8)
}

// UnbackedMintCap returns bits 176-211 in whole tokens, removed in v3.4, so later markets may keep a stale value.
func (r *ReserveConfiguration) UnbackedMintCap() *big.Int {
	return r.field(176, 36)
}

// DebtCeiling returns bits 212-251 with two decimals, removed in v3.7, so later markets may keep a stale value.
func (r *ReserveConfiguration) DebtCeiling() *big.Int {
	return r.field(212, 40)
}

// IsVirtualAccActive reports bit 252, deprecated since v3.4 where every reserve uses virtual accounting.
func (r *ReserveConfiguration) IsVirtualAccActive() bool {
	return r.flag(252)
}

// UserConfiguration is a user's UserConfigurationMap word: reserve ID i (getReserveData(asset).id, not its getReservesList index) borrows at bit 2i and is collateral at bit 2i+1.
type UserConfiguration struct {
	Data *big.Int
}

// NewUserConfiguration returns a UserConfiguration holding a copy of data.
func NewUserConfiguration(data *big.Int) *UserConfiguration {
	c := new(big.Int)
	if data != nil {
		c.Set(data)
	}
	return &UserConfiguration{
		Data: c,
	}
}

// Validate reports whether Data fits a uint256 word, as a configuration decoded from the chain always does, and nil reads as zero.
func (u *UserConfiguration) Validate() error {
	if u == nil || u.Data == nil {
		return nil
	}
	if u.Data.Sign() < 0 || u.Data.BitLen() > 256 {
		return fmt.Errorf("aavev3: userConfiguration: data %s: %w", u.Data, abi.ErrIntegerOutOfRange)
	}
	return nil
}

func (u *UserConfiguration) bit(i int) bool {
	if u == nil || u.Data == nil {
		return false
	}
	return u.Data.Bit(i) == 1
}

// IsBorrowing reports whether the user borrows reserve id, failing with ErrInvalidReserveIndex from MaxReservesCount up.
func (u *UserConfiguration) IsBorrowing(id uint16) (bool, error) {
	if id >= MaxReservesCount {
		return false, fmt.Errorf("aavev3: isBorrowing: reserve id %d: %w", id, ErrInvalidReserveIndex)
	}
	return u.bit(2 * int(id)), nil
}

// IsUsingAsCollateral reports whether the user uses reserve id as collateral, failing with ErrInvalidReserveIndex from MaxReservesCount up.
func (u *UserConfiguration) IsUsingAsCollateral(id uint16) (bool, error) {
	if id >= MaxReservesCount {
		return false, fmt.Errorf("aavev3: isUsingAsCollateral: reserve id %d: %w", id, ErrInvalidReserveIndex)
	}
	return u.bit(2*int(id) + 1), nil
}

// IsEmpty reports whether the user neither borrows nor uses collateral anywhere, ignoring aToken balances held as non-collateral.
func (u *UserConfiguration) IsEmpty() bool {
	return u == nil || u.Data == nil || u.Data.Sign() == 0
}

// BorrowedReserveIDs returns the IDs the user borrows, ascending.
func (u *UserConfiguration) BorrowedReserveIDs() []uint16 {
	var ids []uint16
	for id := range uint16(MaxReservesCount) {
		if u.bit(2 * int(id)) {
			ids = append(ids, id)
		}
	}
	return ids
}

// CollateralReserveIDs returns the IDs the user uses as collateral, ascending.
func (u *UserConfiguration) CollateralReserveIDs() []uint16 {
	var ids []uint16
	for id := range uint16(MaxReservesCount) {
		if u.bit(2*int(id) + 1) {
			ids = append(ids, id)
		}
	}
	return ids
}

// EModeBitmap is an eMode category's uint128 reserve bitmap: reserve ID i (getReserveData(asset).id) is enabled at bit i.
type EModeBitmap struct {
	Data *big.Int
}

// NewEModeBitmap returns an EModeBitmap holding a copy of data.
func NewEModeBitmap(data *big.Int) *EModeBitmap {
	c := new(big.Int)
	if data != nil {
		c.Set(data)
	}
	return &EModeBitmap{
		Data: c,
	}
}

// Validate reports whether Data fits a uint128, as a bitmap decoded from the chain always does, and nil reads as zero.
func (b *EModeBitmap) Validate() error {
	if b == nil || b.Data == nil {
		return nil
	}
	if b.Data.Sign() < 0 || b.Data.BitLen() > MaxReservesCount {
		return fmt.Errorf("aavev3: eModeBitmap: data %s: %w", b.Data, abi.ErrIntegerOutOfRange)
	}
	return nil
}

// IsReserveEnabled reports whether reserve id is set, failing with ErrInvalidReserveIndex from MaxReservesCount up like EModeConfiguration.isReserveEnabledOnBitmap.
func (b *EModeBitmap) IsReserveEnabled(id uint16) (bool, error) {
	if id >= MaxReservesCount {
		return false, fmt.Errorf("aavev3: isReserveEnabled: reserve id %d: %w", id, ErrInvalidReserveIndex)
	}
	return b != nil && b.Data != nil && b.Data.Bit(int(id)) == 1, nil
}

// ReserveIDs returns the enabled reserve IDs, ascending.
func (b *EModeBitmap) ReserveIDs() []uint16 {
	var ids []uint16
	if b == nil || b.Data == nil {
		return ids
	}
	for id := range uint16(MaxReservesCount) {
		if b.Data.Bit(int(id)) == 1 {
			ids = append(ids, id)
		}
	}
	return ids
}
