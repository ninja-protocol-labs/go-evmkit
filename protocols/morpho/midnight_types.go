package morpho

import (
	"fmt"
	"math/big"
	"slices"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// midnightMaxCollaterals is MAX_COLLATERALS, the most collateral params a Midnight market can list.
const midnightMaxCollaterals = 128

// MidnightCollateralParams is one collateral of a Midnight market; Lltv and LiquidationCursor are in WAD.
type MidnightCollateralParams struct {
	Token             *types.Address
	Lltv              *big.Int
	LiquidationCursor *big.Int
	Oracle            *types.Address
}

func NewMidnightCollateralParams(token *types.Address, lltv, liquidationCursor *big.Int, oracle *types.Address) *MidnightCollateralParams {
	return &MidnightCollateralParams{
		Token:             token,
		Lltv:              lltv,
		LiquidationCursor: liquidationCursor,
		Oracle:            oracle,
	}
}

// MidnightMarket is Midnight's Market struct, fixed at creation; CollateralParams are sorted by token address and zero gates mean ungated.
type MidnightMarket struct {
	ChainID          *big.Int
	Midnight         *types.Address
	LoanToken        *types.Address
	CollateralParams []MidnightCollateralParams
	Maturity         *big.Int
	RcfThreshold     *big.Int
	EnterGate        *types.Address
	LiquidatorGate   *types.Address
}

func NewMidnightMarket(chainID *big.Int, midnight, loanToken *types.Address, collateralParams []MidnightCollateralParams, maturity, rcfThreshold *big.Int, enterGate, liquidatorGate *types.Address) *MidnightMarket {
	return &MidnightMarket{
		ChainID:          chainID,
		Midnight:         midnight,
		LoanToken:        loanToken,
		CollateralParams: collateralParams,
		Maturity:         maturity,
		RcfThreshold:     rcfThreshold,
		EnterGate:        enterGate,
		LiquidatorGate:   liquidatorGate,
	}
}

// Validate checks the shape touchMarket requires: 1 to 128 collaterals with strictly ascending token addresses.
func (m *MidnightMarket) Validate() error {
	if m == nil {
		return fmt.Errorf("%w: market is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(m.ChainID, 256) {
		return fmt.Errorf("%w: chain id %v is nil or not a uint256", bind.ErrInvalidRequest, m.ChainID)
	}

	if m.Midnight == nil || m.Midnight.IsZero() {
		return fmt.Errorf("%w: midnight is nil or the zero address", bind.ErrInvalidRequest)
	}

	if m.LoanToken == nil || m.LoanToken.IsZero() {
		return fmt.Errorf("%w: loan token is nil or the zero address", bind.ErrInvalidRequest)
	}

	if len(m.CollateralParams) == 0 || len(m.CollateralParams) > midnightMaxCollaterals {
		return fmt.Errorf("%w: %d collateral params, not 1 to %d", bind.ErrInvalidRequest, len(m.CollateralParams), midnightMaxCollaterals)
	}

	for i := range m.CollateralParams {
		if (&m.CollateralParams[i]).Token == nil || (&m.CollateralParams[i]).Token.IsZero() {
			return fmt.Errorf("%w: collateral params %d token is nil or the zero address", bind.ErrInvalidRequest, i)
		}
		if i > 0 && (&m.CollateralParams[i]).Token.Big().Cmp((&m.CollateralParams[i-1]).Token.Big()) <= 0 {
			return fmt.Errorf("%w: collateral params %d token %s is not above %s", bind.ErrInvalidRequest, i, (&m.CollateralParams[i]).Token, (&m.CollateralParams[i-1]).Token)
		}
		if !ops.IsUint((&m.CollateralParams[i]).Lltv, 256) {
			return fmt.Errorf("%w: collateral params %d lltv %v is nil or not a uint256", bind.ErrInvalidRequest, i, (&m.CollateralParams[i]).Lltv)
		}
		if !ops.IsUint((&m.CollateralParams[i]).LiquidationCursor, 256) {
			return fmt.Errorf("%w: collateral params %d liquidation cursor %v is nil or not a uint256", bind.ErrInvalidRequest, i, (&m.CollateralParams[i]).LiquidationCursor)
		}
		if (&m.CollateralParams[i]).Oracle == nil {
			return fmt.Errorf("%w: collateral params %d oracle is nil", bind.ErrInvalidRequest, i)
		}
	}

	if !ops.IsUint(m.Maturity, 256) {
		return fmt.Errorf("%w: maturity %v is nil or not a uint256", bind.ErrInvalidRequest, m.Maturity)
	}

	if !ops.IsUint(m.RcfThreshold, 256) {
		return fmt.Errorf("%w: rcf threshold %v is nil or not a uint256", bind.ErrInvalidRequest, m.RcfThreshold)
	}

	if m.EnterGate == nil || m.LiquidatorGate == nil {
		return fmt.Errorf("%w: enter gate or liquidator gate is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ValidateIndex checks that index names one of m's collateral params.
func (m *MidnightMarket) ValidateIndex(index int) error {
	if index < 0 || index >= len(m.CollateralParams) {
		return fmt.Errorf("%w: collateral index %d is outside the market's %d collaterals", bind.ErrInvalidRequest, index, len(m.CollateralParams))
	}
	return nil
}

// ID returns IdLib.toId: the CREATE2 address under Midnight of the SSTORE2 code holding abi.encode(m), whose low 20 bytes are where toMarket reads the market back.
func (m *MidnightMarket) ID() (*types.Hash, error) {
	value, err := m.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: midnightMarketID: %w", err)
	}
	encoded, err := abi.Pack(abi.NewTypes(midnightMarketTuple), value)
	if err != nil {
		return nil, fmt.Errorf("morpho: midnightMarketID: %w", err)
	}
	codeHash := core.Keccak256(slices.Concat(midnightSStore2Prefix, encoded))
	return core.Keccak256(slices.Concat([]byte{0xff}, m.Midnight.Bytes(), make([]byte, 32), codeHash.Bytes())), nil
}

// Value returns m as the positional tuple Value the codec takes.
func (m *MidnightMarket) Value() ([]any, error) {
	if err := m.Validate(); err != nil {
		return nil, err
	}
	params := make([]any, 0, len(m.CollateralParams))
	for i := range m.CollateralParams {
		params = append(params, []any{(&m.CollateralParams[i]).Token, (&m.CollateralParams[i]).Lltv, (&m.CollateralParams[i]).LiquidationCursor, (&m.CollateralParams[i]).Oracle})
	}
	return []any{m.ChainID, m.Midnight, m.LoanToken, params, m.Maturity, m.RcfThreshold, m.EnterGate, m.LiquidatorGate}, nil
}

// MaxDebt returns isHealthy's maxDebt for a position with bitmap: the sum over its activated collaterals of collateral*price/1e36*lltv/1e18, each rounded down.
func (m *MidnightMarket) MaxDebt(bitmap *big.Int, collateral, prices []*big.Int) (*big.Int, error) {
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: midnightMaxDebt: %w", err)
	}
	if !ops.IsUint(bitmap, 128) {
		return nil, fmt.Errorf("morpho: midnightMaxDebt: %w: bitmap %v is nil or not a uint128", bind.ErrInvalidRequest, bitmap)
	}
	if len(collateral) != len(m.CollateralParams) || len(prices) != len(m.CollateralParams) {
		return nil, fmt.Errorf("morpho: midnightMaxDebt: %w: %d collateral amounts and %d prices, not %d", bind.ErrInvalidRequest, len(collateral), len(prices), len(m.CollateralParams))
	}

	sum := new(big.Int)
	for i := range midnightMaxCollaterals {
		if bitmap.Bit(i) == 0 {
			continue
		}
		if i >= len(m.CollateralParams) {
			return nil, fmt.Errorf("morpho: midnightMaxDebt: %w: bit %d is past the market's %d collaterals", ErrMathReverts, i, len(m.CollateralParams))
		}
		if !ops.IsUint(collateral[i], 128) || !ops.IsUint(prices[i], 256) {
			return nil, fmt.Errorf("morpho: midnightMaxDebt: %w: collateral %v is not a uint128 or price %v not a uint256 at index %d", bind.ErrInvalidRequest, collateral[i], prices[i], i)
		}
		quoted, ok := ops.MulDivUint256(collateral[i], prices[i], oraclePriceScale, ops.RoundDown)
		if !ok {
			return nil, fmt.Errorf("morpho: midnightMaxDebt: %w", ErrMathReverts)
		}
		term, ok := ops.MulDivUint256(quoted, (&m.CollateralParams[i]).Lltv, wad, ops.RoundDown)
		if !ok {
			return nil, fmt.Errorf("morpho: midnightMaxDebt: %w", ErrMathReverts)
		}
		sum.Add(sum, term)
		if !ops.IsUint(sum, 256) {
			return nil, fmt.Errorf("morpho: midnightMaxDebt: %w: max debt overflows", ErrMathReverts)
		}
	}
	return sum, nil
}

// MidnightMarketFromValue builds a MidnightMarket from a decoded Market tuple.
func MidnightMarketFromValue(v any) (*MidnightMarket, error) {
	fields, ok := v.([]any)
	if !ok || len(fields) != 8 {
		return nil, fmt.Errorf("unexpected decoded type for market: %T", v)
	}
	chainID, ok := fields[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for chainId: %T", fields[0])
	}
	midnight, ok := fields[1].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for midnight: %T", fields[1])
	}
	loanToken, ok := fields[2].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for loanToken: %T", fields[2])
	}
	rawParams, ok := fields[3].([]any)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for collateralParams: %T", fields[3])
	}
	params := make([]MidnightCollateralParams, 0, len(rawParams))
	for i, raw := range rawParams {
		p, ok := raw.([]any)
		if !ok || len(p) != 4 {
			return nil, fmt.Errorf("unexpected decoded type for collateralParams[%d]: %T", i, raw)
		}
		token, ok := p[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("unexpected decoded type for collateralParams[%d] token: %T", i, p[0])
		}
		lltv, ok := p[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("unexpected decoded type for collateralParams[%d] lltv: %T", i, p[1])
		}
		cursor, ok := p[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("unexpected decoded type for collateralParams[%d] liquidationCursor: %T", i, p[2])
		}
		oracle, ok := p[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("unexpected decoded type for collateralParams[%d] oracle: %T", i, p[3])
		}
		params = append(params, *NewMidnightCollateralParams(token, lltv, cursor, oracle))
	}
	maturity, ok := fields[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for maturity: %T", fields[4])
	}
	rcfThreshold, ok := fields[5].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for rcfThreshold: %T", fields[5])
	}
	enterGate, ok := fields[6].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for enterGate: %T", fields[6])
	}
	liquidatorGate, ok := fields[7].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for liquidatorGate: %T", fields[7])
	}
	return NewMidnightMarket(chainID, midnight, loanToken, params, maturity, rcfThreshold, enterGate, liquidatorGate), nil
}

// MidnightMarketState is marketState(id); every settlement fee breakpoint is in cbp (1e-6 WAD), and TickSpacing is 0 until the market is touched.
type MidnightMarketState struct {
	TotalUnits          *big.Int
	LossFactor          *big.Int
	Withdrawable        *big.Int
	ContinuousFeeCredit *big.Int
	SettlementFeeCbps   [7]uint16
	ContinuousFee       uint32
	TickSpacing         uint8
}

func NewMidnightMarketState(totalUnits, lossFactor, withdrawable, continuousFeeCredit *big.Int, settlementFeeCbps [7]uint16, continuousFee uint32, tickSpacing uint8) *MidnightMarketState {
	return &MidnightMarketState{
		TotalUnits:          totalUnits,
		LossFactor:          lossFactor,
		Withdrawable:        withdrawable,
		ContinuousFeeCredit: continuousFeeCredit,
		SettlementFeeCbps:   settlementFeeCbps,
		ContinuousFee:       continuousFee,
		TickSpacing:         tickSpacing,
	}
}

// SettlementFee returns Midnight's settlementFee in WAD: linear between the 0d, 1d, 7d, 30d, 90d, 180d and 360d breakpoints, flat past 360 days.
func (s *MidnightMarketState) SettlementFee(timeToMaturity *big.Int) (*big.Int, error) {
	if s == nil {
		return nil, fmt.Errorf("morpho: midnightSettlementFee: %w: market state is nil", bind.ErrInvalidRequest)
	}
	if !ops.IsUint(timeToMaturity, 256) {
		return nil, fmt.Errorf("morpho: midnightSettlementFee: %w: time to maturity %v is nil or not a uint256", bind.ErrInvalidRequest, timeToMaturity)
	}
	if s.TickSpacing == 0 {
		return nil, fmt.Errorf("morpho: midnightSettlementFee: %w", ErrMarketNotCreated)
	}

	if timeToMaturity.Cmp(new(big.Int).Mul(midnightDay, big.NewInt(360))) >= 0 {
		return new(big.Int).Mul(big.NewInt(int64(s.SettlementFeeCbps[6])), midnightCbp), nil
	}

	var startDays, endDays int64
	var lower, upper uint16
	switch {
	case timeToMaturity.Cmp(midnightDay) < 0:
		startDays, endDays, lower, upper = 0, 1, s.SettlementFeeCbps[0], s.SettlementFeeCbps[1]
	case timeToMaturity.Cmp(new(big.Int).Mul(midnightDay, big.NewInt(7))) < 0:
		startDays, endDays, lower, upper = 1, 7, s.SettlementFeeCbps[1], s.SettlementFeeCbps[2]
	case timeToMaturity.Cmp(new(big.Int).Mul(midnightDay, big.NewInt(30))) < 0:
		startDays, endDays, lower, upper = 7, 30, s.SettlementFeeCbps[2], s.SettlementFeeCbps[3]
	case timeToMaturity.Cmp(new(big.Int).Mul(midnightDay, big.NewInt(90))) < 0:
		startDays, endDays, lower, upper = 30, 90, s.SettlementFeeCbps[3], s.SettlementFeeCbps[4]
	case timeToMaturity.Cmp(new(big.Int).Mul(midnightDay, big.NewInt(180))) < 0:
		startDays, endDays, lower, upper = 90, 180, s.SettlementFeeCbps[4], s.SettlementFeeCbps[5]
	default:
		startDays, endDays, lower, upper = 180, 360, s.SettlementFeeCbps[5], s.SettlementFeeCbps[6]
	}

	start := new(big.Int).Mul(midnightDay, big.NewInt(startDays))
	end := new(big.Int).Mul(midnightDay, big.NewInt(endDays))
	feeLower := new(big.Int).Mul(big.NewInt(int64(lower)), midnightCbp)
	feeUpper := new(big.Int).Mul(big.NewInt(int64(upper)), midnightCbp)
	sum := new(big.Int).Add(
		new(big.Int).Mul(feeLower, new(big.Int).Sub(end, timeToMaturity)),
		new(big.Int).Mul(feeUpper, new(big.Int).Sub(timeToMaturity, start)),
	)
	return sum.Div(sum, new(big.Int).Sub(end, start)), nil
}

// MidnightPosition is position(id, user) without the collateral array; Credit, PendingFee and LastLossFactor are stale until UpdateView or updatePosition runs.
type MidnightPosition struct {
	Credit           *big.Int
	PendingFee       *big.Int
	LastLossFactor   *big.Int
	LastAccrual      *big.Int
	Debt             *big.Int
	CollateralBitmap *big.Int
}

func NewMidnightPosition(credit, pendingFee, lastLossFactor, lastAccrual, debt, collateralBitmap *big.Int) *MidnightPosition {
	return &MidnightPosition{
		Credit:           credit,
		PendingFee:       pendingFee,
		LastLossFactor:   lastLossFactor,
		LastAccrual:      lastAccrual,
		Debt:             debt,
		CollateralBitmap: collateralBitmap,
	}
}

// UpdateView returns Midnight's updatePositionView for p at timestamp: credit slashed by the market's loss factor, then the continuous fee accrued up to maturity.
func (p *MidnightPosition) UpdateView(lossFactor, maturity *big.Int, timestamp uint64) (*MidnightUpdatedPosition, error) {
	if p == nil {
		return nil, fmt.Errorf("morpho: midnightUpdateView: %w: position is nil", bind.ErrInvalidRequest)
	}
	if !ops.IsUint(p.Credit, 128) || !ops.IsUint(p.PendingFee, 128) || !ops.IsUint(p.LastLossFactor, 128) || !ops.IsUint(p.LastAccrual, 128) {
		return nil, fmt.Errorf("morpho: midnightUpdateView: %w: credit %v, pending fee %v, last loss factor %v or last accrual %v is nil or not a uint128", bind.ErrInvalidRequest, p.Credit, p.PendingFee, p.LastLossFactor, p.LastAccrual)
	}
	if !ops.IsUint(lossFactor, 128) || !ops.IsUint(maturity, 256) {
		return nil, fmt.Errorf("morpho: midnightUpdateView: %w: loss factor %v is not a uint128 or maturity %v not a uint256", bind.ErrInvalidRequest, lossFactor, maturity)
	}

	postSlashCredit := new(big.Int)
	if p.LastLossFactor.Cmp(maxUint128) < 0 {
		v, ok := ops.MulDivUint256(p.Credit, new(big.Int).Sub(maxUint128, lossFactor), new(big.Int).Sub(maxUint128, p.LastLossFactor), ops.RoundDown)
		if !ok {
			return nil, fmt.Errorf("morpho: midnightUpdateView: %w", ErrMathReverts)
		}
		postSlashCredit = v
	}

	postSlashPendingFee := new(big.Int)
	if p.Credit.Sign() > 0 {
		slashed := new(big.Int).Sub(p.Credit, postSlashCredit)
		if slashed.Sign() < 0 {
			return nil, fmt.Errorf("morpho: midnightUpdateView: %w: loss factor %s is below the position's %s", ErrMathReverts, lossFactor, p.LastLossFactor)
		}
		decrease, ok := ops.MulDivUint256(p.PendingFee, slashed, p.Credit, ops.RoundUp)
		if !ok || new(big.Int).Add(new(big.Int).Mul(p.PendingFee, slashed), new(big.Int).Sub(p.Credit, big.NewInt(1))).BitLen() > 256 {
			return nil, fmt.Errorf("morpho: midnightUpdateView: %w", ErrMathReverts)
		}
		postSlashPendingFee.Sub(p.PendingFee, decrease)
		if postSlashPendingFee.Sign() < 0 {
			return nil, fmt.Errorf("morpho: midnightUpdateView: %w: pending fee decrease %s exceeds %s", ErrMathReverts, decrease, p.PendingFee)
		}
	}

	fee := new(big.Int)
	if p.LastAccrual.Cmp(maturity) < 0 {
		accrualEnd := ops.BigMin(new(big.Int).SetUint64(timestamp), maturity)
		elapsed := new(big.Int).Sub(accrualEnd, p.LastAccrual)
		if elapsed.Sign() < 0 {
			return nil, fmt.Errorf("morpho: midnightUpdateView: %w: timestamp %d is before the last accrual %s", ErrMathReverts, timestamp, p.LastAccrual)
		}
		v, ok := ops.MulDivUint256(postSlashPendingFee, elapsed, new(big.Int).Sub(maturity, p.LastAccrual), ops.RoundDown)
		if !ok {
			return nil, fmt.Errorf("morpho: midnightUpdateView: %w", ErrMathReverts)
		}
		fee = v
	}

	credit := new(big.Int).Sub(postSlashCredit, fee)
	pendingFee := new(big.Int).Sub(postSlashPendingFee, fee)
	if credit.Sign() < 0 || pendingFee.Sign() < 0 {
		return nil, fmt.Errorf("morpho: midnightUpdateView: %w: fee %s exceeds credit %s or pending fee %s", ErrMathReverts, fee, postSlashCredit, postSlashPendingFee)
	}

	return NewMidnightUpdatedPosition(credit, pendingFee, fee), nil
}

// MidnightUpdatedPosition is updatePositionView's result: credit and pending fee after slashing and fee accrual, and the fee accrued.
type MidnightUpdatedPosition struct {
	Credit     *big.Int
	PendingFee *big.Int
	AccruedFee *big.Int
}

func NewMidnightUpdatedPosition(credit, pendingFee, accruedFee *big.Int) *MidnightUpdatedPosition {
	return &MidnightUpdatedPosition{
		Credit:     credit,
		PendingFee: pendingFee,
		AccruedFee: accruedFee,
	}
}

// FaceValue returns credit minus pending fee, what u pays out at maturity without further bad debt.
func (u *MidnightUpdatedPosition) FaceValue() (*big.Int, error) {
	if u == nil || !ops.IsUint(u.Credit, 128) || !ops.IsUint(u.PendingFee, 128) {
		return nil, fmt.Errorf("morpho: midnightFaceValue: %w: updated position is nil or not uint128", bind.ErrInvalidRequest)
	}
	v := new(big.Int).Sub(u.Credit, u.PendingFee)
	if v.Sign() < 0 {
		return nil, fmt.Errorf("morpho: midnightFaceValue: %w: pending fee %s exceeds credit %s", ErrMathReverts, u.PendingFee, u.Credit)
	}
	return v, nil
}

// WithdrawableUnits returns the most units withdraw accepts now: the updated credit capped by the market's withdrawable loan tokens.
func (u *MidnightUpdatedPosition) WithdrawableUnits(withdrawable *big.Int) (*big.Int, error) {
	if u == nil || !ops.IsUint(u.Credit, 128) {
		return nil, fmt.Errorf("morpho: midnightWithdrawableUnits: %w: updated position is nil or its credit not a uint128", bind.ErrInvalidRequest)
	}
	if !ops.IsUint(withdrawable, 128) {
		return nil, fmt.Errorf("morpho: midnightWithdrawableUnits: %w: withdrawable %v is nil or not a uint128", bind.ErrInvalidRequest, withdrawable)
	}
	return new(big.Int).Set(ops.BigMin(u.Credit, withdrawable)), nil
}

// PendingFeeDecrease returns the pending fee withdraw removes with units: pendingFee*units/credit rounded up, and 0 for no credit.
func (u *MidnightUpdatedPosition) PendingFeeDecrease(units *big.Int) (*big.Int, error) {
	if u == nil || !ops.IsUint(u.Credit, 128) || !ops.IsUint(u.PendingFee, 128) {
		return nil, fmt.Errorf("morpho: midnightPendingFeeDecrease: %w: updated position is nil or not uint128", bind.ErrInvalidRequest)
	}
	if !ops.IsUint(units, 128) {
		return nil, fmt.Errorf("morpho: midnightPendingFeeDecrease: %w: units %v is nil or not a uint128", bind.ErrInvalidRequest, units)
	}
	if units.Cmp(u.Credit) > 0 {
		return nil, fmt.Errorf("morpho: midnightPendingFeeDecrease: %w: units %s exceed credit %s", ErrMathReverts, units, u.Credit)
	}
	if u.Credit.Sign() == 0 {
		return new(big.Int), nil
	}
	v, ok := ops.MulDivUint256(u.PendingFee, units, u.Credit, ops.RoundUp)
	if !ok || new(big.Int).Add(new(big.Int).Mul(u.PendingFee, units), new(big.Int).Sub(u.Credit, big.NewInt(1))).BitLen() > 256 {
		return nil, fmt.Errorf("morpho: midnightPendingFeeDecrease: %w", ErrMathReverts)
	}
	if v.Cmp(u.PendingFee) > 0 {
		return nil, fmt.Errorf("morpho: midnightPendingFeeDecrease: %w: decrease %s exceeds pending fee %s", ErrMathReverts, v, u.PendingFee)
	}
	return v, nil
}

// MidnightRequest is the input of the getters without arguments on Contract, Midnight.
type MidnightRequest struct {
	Contract *types.Address
}

func NewMidnightRequest(contract *types.Address) *MidnightRequest {
	return &MidnightRequest{
		Contract: contract,
	}
}

func (r *MidnightRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// MidnightIDRequest is the input of the getters keyed by market id on Contract.
type MidnightIDRequest struct {
	Contract *types.Address
	ID       *types.Hash
}

func NewMidnightIDRequest(contract *types.Address, id *types.Hash) *MidnightIDRequest {
	return &MidnightIDRequest{
		Contract: contract,
		ID:       id,
	}
}

func (r *MidnightIDRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.ID == nil {
		return fmt.Errorf("%w: id is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// MidnightPositionRequest is the input of position(id, user) and liquidationLocked(id, user) on Contract.
type MidnightPositionRequest struct {
	Contract *types.Address
	ID       *types.Hash
	User     *types.Address
}

func NewMidnightPositionRequest(contract *types.Address, id *types.Hash, user *types.Address) *MidnightPositionRequest {
	return &MidnightPositionRequest{
		Contract: contract,
		ID:       id,
		User:     user,
	}
}

func (r *MidnightPositionRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.ID == nil {
		return fmt.Errorf("%w: id is nil", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// MidnightCollateralRequest is collateral(id, user, index)'s input on Contract, where Index is the collateral's position in the market's params.
type MidnightCollateralRequest struct {
	Contract *types.Address
	ID       *types.Hash
	User     *types.Address
	Index    int
}

func NewMidnightCollateralRequest(contract *types.Address, id *types.Hash, user *types.Address, index int) *MidnightCollateralRequest {
	return &MidnightCollateralRequest{
		Contract: contract,
		ID:       id,
		User:     user,
		Index:    index,
	}
}

func (r *MidnightCollateralRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.ID == nil {
		return fmt.Errorf("%w: id is nil", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	if r.Index < 0 || r.Index >= midnightMaxCollaterals {
		return fmt.Errorf("%w: collateral index %d is not below %d", bind.ErrInvalidRequest, r.Index, midnightMaxCollaterals)
	}

	return nil
}

// MidnightIsAuthorizedRequest is isAuthorized(authorizer, authorized)'s input on Contract.
type MidnightIsAuthorizedRequest struct {
	Contract   *types.Address
	Authorizer *types.Address
	Authorized *types.Address
}

func NewMidnightIsAuthorizedRequest(contract, authorizer, authorized *types.Address) *MidnightIsAuthorizedRequest {
	return &MidnightIsAuthorizedRequest{
		Contract:   contract,
		Authorizer: authorizer,
		Authorized: authorized,
	}
}

func (r *MidnightIsAuthorizedRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Authorizer == nil || r.Authorized == nil {
		return fmt.Errorf("%w: authorizer or authorized is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// MidnightConsumedRequest is consumed(user, group)'s input on Contract: how much of a maker's offer group is used up.
type MidnightConsumedRequest struct {
	Contract *types.Address
	User     *types.Address
	Group    *types.Hash
}

func NewMidnightConsumedRequest(contract, user *types.Address, group *types.Hash) *MidnightConsumedRequest {
	return &MidnightConsumedRequest{
		Contract: contract,
		User:     user,
		Group:    group,
	}
}

func (r *MidnightConsumedRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	if r.Group == nil {
		return fmt.Errorf("%w: group is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// MidnightEnabledRequest is the input of isLltvEnabled(value) and isLiquidationCursorEnabled(value) on Contract.
type MidnightEnabledRequest struct {
	Contract *types.Address
	Value    *big.Int
}

func NewMidnightEnabledRequest(contract *types.Address, value *big.Int) *MidnightEnabledRequest {
	return &MidnightEnabledRequest{
		Contract: contract,
		Value:    value,
	}
}

func (r *MidnightEnabledRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Value, 256) {
		return fmt.Errorf("%w: value %v is nil or not a uint256", bind.ErrInvalidRequest, r.Value)
	}

	return nil
}

// MidnightLoanTokenRequest is defaultContinuousFee(loanToken)'s input on Contract.
type MidnightLoanTokenRequest struct {
	Contract  *types.Address
	LoanToken *types.Address
}

func NewMidnightLoanTokenRequest(contract, loanToken *types.Address) *MidnightLoanTokenRequest {
	return &MidnightLoanTokenRequest{
		Contract:  contract,
		LoanToken: loanToken,
	}
}

func (r *MidnightLoanTokenRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.LoanToken == nil {
		return fmt.Errorf("%w: loan token is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// MidnightDefaultSettlementFeeRequest is defaultSettlementFeeCbp(loanToken, index)'s input on Contract, Index 0 to 6 naming the 0d, 1d, 7d, 30d, 90d, 180d and 360d breakpoints.
type MidnightDefaultSettlementFeeRequest struct {
	Contract  *types.Address
	LoanToken *types.Address
	Index     int
}

func NewMidnightDefaultSettlementFeeRequest(contract, loanToken *types.Address, index int) *MidnightDefaultSettlementFeeRequest {
	return &MidnightDefaultSettlementFeeRequest{
		Contract:  contract,
		LoanToken: loanToken,
		Index:     index,
	}
}

func (r *MidnightDefaultSettlementFeeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.LoanToken == nil {
		return fmt.Errorf("%w: loan token is nil", bind.ErrInvalidRequest)
	}

	if r.Index < 0 || r.Index > 6 {
		return fmt.Errorf("%w: settlement fee index %d is not 0 to 6", bind.ErrInvalidRequest, r.Index)
	}

	return nil
}

// MidnightSettlementFeeRequest is settlementFee(id, timeToMaturity)'s input on Contract, with TimeToMaturity in seconds.
type MidnightSettlementFeeRequest struct {
	Contract       *types.Address
	ID             *types.Hash
	TimeToMaturity *big.Int
}

func NewMidnightSettlementFeeRequest(contract *types.Address, id *types.Hash, timeToMaturity *big.Int) *MidnightSettlementFeeRequest {
	return &MidnightSettlementFeeRequest{
		Contract:       contract,
		ID:             id,
		TimeToMaturity: timeToMaturity,
	}
}

func (r *MidnightSettlementFeeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.ID == nil {
		return fmt.Errorf("%w: id is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.TimeToMaturity, 256) {
		return fmt.Errorf("%w: time to maturity %v is nil or not a uint256", bind.ErrInvalidRequest, r.TimeToMaturity)
	}

	return nil
}

// MidnightMarketRequest is touchMarket(market)'s input on Contract.
type MidnightMarketRequest struct {
	Contract *types.Address
	Market   *MidnightMarket
}

func NewMidnightMarketRequest(contract *types.Address, market *MidnightMarket) *MidnightMarketRequest {
	return &MidnightMarketRequest{
		Contract: contract,
		Market:   market,
	}
}

func (r *MidnightMarketRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return r.Market.Validate()
}

// MidnightMarketUserRequest is the input of isHealthy, updatePositionView and updatePosition on Contract; the market id is computed from Market.
type MidnightMarketUserRequest struct {
	Contract *types.Address
	Market   *MidnightMarket
	User     *types.Address
}

func NewMidnightMarketUserRequest(contract *types.Address, market *MidnightMarket, user *types.Address) *MidnightMarketUserRequest {
	return &MidnightMarketUserRequest{
		Contract: contract,
		Market:   market,
		User:     user,
	}
}

func (r *MidnightMarketUserRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if err := r.Market.Validate(); err != nil {
		return err
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// MidnightRepayRequest is repay's input on Contract without a callback: Units of debt repaid 1:1 in loan tokens pulled from the sender.
type MidnightRepayRequest struct {
	Contract *types.Address
	Market   *MidnightMarket
	Units    *big.Int
	OnBehalf *types.Address
}

func NewMidnightRepayRequest(contract *types.Address, market *MidnightMarket, units *big.Int, onBehalf *types.Address) *MidnightRepayRequest {
	return &MidnightRepayRequest{
		Contract: contract,
		Market:   market,
		Units:    units,
		OnBehalf: onBehalf,
	}
}

func (r *MidnightRepayRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if err := r.Market.Validate(); err != nil {
		return err
	}

	if !ops.IsUint(r.Units, 128) {
		return fmt.Errorf("%w: units %v is nil or not a uint128", bind.ErrInvalidRequest, r.Units)
	}

	if r.OnBehalf == nil || r.OnBehalf.IsZero() {
		return fmt.Errorf("%w: onBehalf is nil or the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// MidnightWithdrawRequest is withdraw's input on Contract: Units of credit paid out 1:1 from the market's withdrawable loan tokens.
type MidnightWithdrawRequest struct {
	Contract *types.Address
	Market   *MidnightMarket
	Units    *big.Int
	OnBehalf *types.Address
	Receiver *types.Address
}

func NewMidnightWithdrawRequest(contract *types.Address, market *MidnightMarket, units *big.Int, onBehalf, receiver *types.Address) *MidnightWithdrawRequest {
	return &MidnightWithdrawRequest{
		Contract: contract,
		Market:   market,
		Units:    units,
		OnBehalf: onBehalf,
		Receiver: receiver,
	}
}

func (r *MidnightWithdrawRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if err := r.Market.Validate(); err != nil {
		return err
	}

	if !ops.IsUint(r.Units, 128) {
		return fmt.Errorf("%w: units %v is nil or not a uint128", bind.ErrInvalidRequest, r.Units)
	}

	if r.OnBehalf == nil || r.OnBehalf.IsZero() {
		return fmt.Errorf("%w: onBehalf is nil or the zero address", bind.ErrInvalidRequest)
	}

	if r.Receiver == nil || r.Receiver.IsZero() {
		return fmt.Errorf("%w: receiver is nil or the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// MidnightSupplyCollateralRequest is supplyCollateral's input on Contract, Index naming the collateral in Market.CollateralParams.
type MidnightSupplyCollateralRequest struct {
	Contract *types.Address
	Market   *MidnightMarket
	Index    int
	Assets   *big.Int
	OnBehalf *types.Address
}

func NewMidnightSupplyCollateralRequest(contract *types.Address, market *MidnightMarket, index int, assets *big.Int, onBehalf *types.Address) *MidnightSupplyCollateralRequest {
	return &MidnightSupplyCollateralRequest{
		Contract: contract,
		Market:   market,
		Index:    index,
		Assets:   assets,
		OnBehalf: onBehalf,
	}
}

func (r *MidnightSupplyCollateralRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if err := r.Market.Validate(); err != nil {
		return err
	}

	if err := r.Market.ValidateIndex(r.Index); err != nil {
		return err
	}

	if !ops.IsUint(r.Assets, 128) {
		return fmt.Errorf("%w: assets %v is nil or not a uint128", bind.ErrInvalidRequest, r.Assets)
	}

	if r.OnBehalf == nil || r.OnBehalf.IsZero() {
		return fmt.Errorf("%w: onBehalf is nil or the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// MidnightWithdrawCollateralRequest is withdrawCollateral's input on Contract; the position must stay healthy afterward.
type MidnightWithdrawCollateralRequest struct {
	Contract *types.Address
	Market   *MidnightMarket
	Index    int
	Assets   *big.Int
	OnBehalf *types.Address
	Receiver *types.Address
}

func NewMidnightWithdrawCollateralRequest(contract *types.Address, market *MidnightMarket, index int, assets *big.Int, onBehalf, receiver *types.Address) *MidnightWithdrawCollateralRequest {
	return &MidnightWithdrawCollateralRequest{
		Contract: contract,
		Market:   market,
		Index:    index,
		Assets:   assets,
		OnBehalf: onBehalf,
		Receiver: receiver,
	}
}

func (r *MidnightWithdrawCollateralRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if err := r.Market.Validate(); err != nil {
		return err
	}

	if err := r.Market.ValidateIndex(r.Index); err != nil {
		return err
	}

	if !ops.IsUint(r.Assets, 128) {
		return fmt.Errorf("%w: assets %v is nil or not a uint128", bind.ErrInvalidRequest, r.Assets)
	}

	if r.OnBehalf == nil || r.OnBehalf.IsZero() {
		return fmt.Errorf("%w: onBehalf is nil or the zero address", bind.ErrInvalidRequest)
	}

	if r.Receiver == nil || r.Receiver.IsZero() {
		return fmt.Errorf("%w: receiver is nil or the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// MidnightSetIsAuthorizedRequest is setIsAuthorized(authorized, newIsAuthorized, onBehalf)'s input on Contract; an authorized account can itself authorize others.
type MidnightSetIsAuthorizedRequest struct {
	Contract        *types.Address
	Authorized      *types.Address
	NewIsAuthorized bool
	OnBehalf        *types.Address
}

func NewMidnightSetIsAuthorizedRequest(contract, authorized *types.Address, newIsAuthorized bool, onBehalf *types.Address) *MidnightSetIsAuthorizedRequest {
	return &MidnightSetIsAuthorizedRequest{
		Contract:        contract,
		Authorized:      authorized,
		NewIsAuthorized: newIsAuthorized,
		OnBehalf:        onBehalf,
	}
}

func (r *MidnightSetIsAuthorizedRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Authorized == nil {
		return fmt.Errorf("%w: authorized is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalf == nil || r.OnBehalf.IsZero() {
		return fmt.Errorf("%w: onBehalf is nil or the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// MidnightMulticallRequest is multicall(calls)'s input on Contract, where each call is delegatecalled as the sender and the first failure reverts all.
type MidnightMulticallRequest struct {
	Contract *types.Address
	Calls    [][]byte
}

func NewMidnightMulticallRequest(contract *types.Address, calls [][]byte) *MidnightMulticallRequest {
	return &MidnightMulticallRequest{
		Contract: contract,
		Calls:    calls,
	}
}

func (r *MidnightMulticallRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.Calls) == 0 {
		return fmt.Errorf("%w: calls is empty", bind.ErrInvalidRequest)
	}

	for i, c := range r.Calls {
		if len(c) < 4 {
			return fmt.Errorf("%w: calls[%d] is %d bytes, shorter than a selector", bind.ErrInvalidRequest, i, len(c))
		}
	}

	return nil
}

// MidnightMarketCreatedEvent is a MarketCreated log, emitted the first time a market is touched.
type MidnightMarketCreatedEvent struct {
	Contract *types.Address
	ID       *types.Hash
	Market   *MidnightMarket
}

func NewMidnightMarketCreatedEvent(contract *types.Address, id *types.Hash, market *MidnightMarket) *MidnightMarketCreatedEvent {
	return &MidnightMarketCreatedEvent{
		Contract: contract,
		ID:       id,
		Market:   market,
	}
}

// MidnightRepayEvent is a Repay log; Payer is the callback when one ran, else the caller.
type MidnightRepayEvent struct {
	Contract *types.Address
	ID       *types.Hash
	Caller   *types.Address
	OnBehalf *types.Address
	Payer    *types.Address
	Units    *big.Int
}

func NewMidnightRepayEvent(contract *types.Address, id *types.Hash, caller, onBehalf, payer *types.Address, units *big.Int) *MidnightRepayEvent {
	return &MidnightRepayEvent{
		Contract: contract,
		ID:       id,
		Caller:   caller,
		OnBehalf: onBehalf,
		Payer:    payer,
		Units:    units,
	}
}

// MidnightWithdrawEvent is a Withdraw log: Units of credit paid out and the pending fee they carried.
type MidnightWithdrawEvent struct {
	Contract           *types.Address
	ID                 *types.Hash
	Caller             *types.Address
	OnBehalf           *types.Address
	Receiver           *types.Address
	Units              *big.Int
	PendingFeeDecrease *big.Int
}

func NewMidnightWithdrawEvent(contract *types.Address, id *types.Hash, caller, onBehalf, receiver *types.Address, units, pendingFeeDecrease *big.Int) *MidnightWithdrawEvent {
	return &MidnightWithdrawEvent{
		Contract:           contract,
		ID:                 id,
		Caller:             caller,
		OnBehalf:           onBehalf,
		Receiver:           receiver,
		Units:              units,
		PendingFeeDecrease: pendingFeeDecrease,
	}
}

// MidnightCollateralEvent is a SupplyCollateral or WithdrawCollateral log; Receiver is nil for a supply.
type MidnightCollateralEvent struct {
	Contract   *types.Address
	ID         *types.Hash
	Caller     *types.Address
	Collateral *types.Address
	OnBehalf   *types.Address
	Receiver   *types.Address
	Assets     *big.Int
}

func NewMidnightCollateralEvent(contract *types.Address, id *types.Hash, caller, collateral, onBehalf, receiver *types.Address, assets *big.Int) *MidnightCollateralEvent {
	return &MidnightCollateralEvent{
		Contract:   contract,
		ID:         id,
		Caller:     caller,
		Collateral: collateral,
		OnBehalf:   onBehalf,
		Receiver:   receiver,
		Assets:     assets,
	}
}

// MidnightSetIsAuthorizedEvent is a SetIsAuthorized log.
type MidnightSetIsAuthorizedEvent struct {
	Contract     *types.Address
	Caller       *types.Address
	Authorized   *types.Address
	OnBehalf     *types.Address
	IsAuthorized bool
}

func NewMidnightSetIsAuthorizedEvent(contract, caller, authorized, onBehalf *types.Address, isAuthorized bool) *MidnightSetIsAuthorizedEvent {
	return &MidnightSetIsAuthorizedEvent{
		Contract:     contract,
		Caller:       caller,
		Authorized:   authorized,
		OnBehalf:     onBehalf,
		IsAuthorized: isAuthorized,
	}
}

// MidnightUpdatePositionEvent is an UpdatePosition log: the slash and the continuous fee applied to a lender's credit.
type MidnightUpdatePositionEvent struct {
	Contract           *types.Address
	ID                 *types.Hash
	User               *types.Address
	CreditDecrease     *big.Int
	PendingFeeDecrease *big.Int
	AccruedFee         *big.Int
}

func NewMidnightUpdatePositionEvent(contract *types.Address, id *types.Hash, user *types.Address, creditDecrease, pendingFeeDecrease, accruedFee *big.Int) *MidnightUpdatePositionEvent {
	return &MidnightUpdatePositionEvent{
		Contract:           contract,
		ID:                 id,
		User:               user,
		CreditDecrease:     creditDecrease,
		PendingFeeDecrease: pendingFeeDecrease,
		AccruedFee:         accruedFee,
	}
}

// MidnightTakeEvent is a Take log: an offer filled for Units, with what the buyer paid and the seller received.
type MidnightTakeEvent struct {
	Contract                 *types.Address
	Caller                   *types.Address
	OfferHash                *types.Hash
	ID                       *types.Hash
	OfferIsBuy               bool
	Maker                    *types.Address
	Group                    *types.Hash
	Ratifier                 *types.Address
	RatifierData             []byte
	Units                    *big.Int
	Taker                    *types.Address
	BuyerAssets              *big.Int
	SellerAssets             *big.Int
	Consumed                 *big.Int
	BuyerPendingFeeIncrease  *big.Int
	SellerPendingFeeDecrease *big.Int
	TotalUnitsDelta          *big.Int
	Receiver                 *types.Address
	Payer                    *types.Address
}

// MidnightLiquidateEvent is a Liquidate log; BadDebt is the debt realized as a loss to lenders.
type MidnightLiquidateEvent struct {
	Contract                  *types.Address
	Caller                    *types.Address
	ID                        *types.Hash
	Collateral                *types.Address
	SeizedAssets              *big.Int
	RepaidUnits               *big.Int
	Borrower                  *types.Address
	PostMaturityMode          bool
	Receiver                  *types.Address
	Payer                     *types.Address
	BadDebt                   *big.Int
	LatestLossFactor          *big.Int
	LatestContinuousFeeCredit *big.Int
}
