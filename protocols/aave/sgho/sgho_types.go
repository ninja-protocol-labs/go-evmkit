package sgho

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

// EIP-712 domain of sGHO share permits.
const (
	DomainName    = "sGho"
	DomainVersion = "1"
)

var (
	ray            = new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	secondsPerYear = big.NewInt(365 * 24 * 60 * 60)
	maxAccrual     = new(big.Int).Mul(big.NewInt(21), ray)
)

// NewDomain returns the EIP-712 domain of the sGHO vault at vault on chainID.
func NewDomain(chainID *big.Int, vault *types.Address) *eip712.Domain {
	return eip712.NewDomain(DomainName, DomainVersion, chainID, vault, nil)
}

// SGhoRequest targets a view or nonpayable call without arguments on Contract.
type SGhoRequest struct {
	Contract *types.Address
}

func NewSGhoRequest(contract *types.Address) *SGhoRequest {
	return &SGhoRequest{
		Contract: contract,
	}
}

func (r *SGhoRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// DepositWithPermitRequest is depositWithPermit(assets, receiver, deadline, sig)'s input on Contract, where Signature is the sender's ERC-2612 permit of Assets to Contract on GHO.
type DepositWithPermitRequest struct {
	Contract  *types.Address
	Assets    *big.Int
	Receiver  *types.Address
	Deadline  *big.Int
	Signature *types.Signature
}

func NewDepositWithPermitRequest(contract *types.Address, assets *big.Int, receiver *types.Address, deadline *big.Int, signature *types.Signature) *DepositWithPermitRequest {
	return &DepositWithPermitRequest{
		Contract:  contract,
		Assets:    assets,
		Receiver:  receiver,
		Deadline:  deadline,
		Signature: signature,
	}
}

func (r *DepositWithPermitRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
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

	if r.Receiver.IsZero() {
		return fmt.Errorf("%w: receiver is the zero address", bind.ErrInvalidRequest)
	}

	if r.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Deadline, 256) {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Signature.IsZero() {
		return fmt.Errorf("%w: signature is nil or empty", bind.ErrInvalidRequest)
	}

	return nil
}

// PendingTargetRate is a scheduled target rate in basis points and the timestamp it takes effect at, both zero when nothing is scheduled.
type PendingTargetRate struct {
	Rate        *big.Int
	EffectiveAt *big.Int
}

func NewPendingTargetRate(rate, effectiveAt *big.Int) *PendingTargetRate {
	return &PendingTargetRate{
		Rate:        rate,
		EffectiveAt: effectiveAt,
	}
}

// Scheduled reports whether a rate change is still pending.
func (p *PendingTargetRate) Scheduled() bool {
	return p != nil && p.EffectiveAt != nil && p.EffectiveAt.Sign() != 0
}

// YieldCheckpoint is the yieldIndex, lastUpdate and targetRate views read at one block, from which the vault prices shares at any later time.
type YieldCheckpoint struct {
	Index      *big.Int
	LastUpdate *big.Int
	Rate       *big.Int
}

func NewYieldCheckpoint(index, lastUpdate, rate *big.Int) *YieldCheckpoint {
	return &YieldCheckpoint{
		Index:      index,
		LastUpdate: lastUpdate,
		Rate:       rate,
	}
}

// IndexAt returns the ray yield index at timestamp the way sGho compounds it, so convertToAssets(shares) is shares * IndexAt / 1e27 rounded down.
func (p *YieldCheckpoint) IndexAt(timestamp *big.Int) (*big.Int, error) {
	if p == nil || p.Index == nil || p.LastUpdate == nil || p.Rate == nil || timestamp == nil {
		return nil, fmt.Errorf("sgho: indexAt: checkpoint or timestamp is nil")
	}
	if !ops.IsUint(p.Index, 120) || !ops.IsUint(p.LastUpdate, 40) || !ops.IsUint(p.Rate, 16) {
		return nil, fmt.Errorf("sgho: indexAt: checkpoint is out of its uint120, uint40 or uint16 range")
	}
	if timestamp.Cmp(p.LastUpdate) < 0 {
		return nil, fmt.Errorf("sgho: indexAt: timestamp %s is before the checkpoint at %s", timestamp, p.LastUpdate)
	}
	if p.Rate.Sign() == 0 {
		return new(big.Int).Set(p.Index), nil
	}

	rate := new(big.Int).Div(new(big.Int).Mul(p.Rate, ray), big.NewInt(10_000))
	elapsed := new(big.Int).Sub(timestamp, p.LastUpdate)
	if new(big.Int).Div(new(big.Int).Mul(rate, elapsed), secondsPerYear).Cmp(maxAccrual) > 0 {
		return nil, fmt.Errorf("sgho: indexAt: %w: %s seconds at %s bps", ErrYieldIndexOverflow, elapsed, p.Rate)
	}

	growth := new(big.Int).Set(ray)
	base := new(big.Int).Add(ray, new(big.Int).Div(rate, secondsPerYear))
	for n := elapsed.Uint64(); n != 0; n >>= 1 {
		if n&1 != 0 {
			growth.Div(growth.Mul(growth, base), ray)
		}
		if n > 1 {
			base.Div(base.Mul(base, base), ray)
		}
	}

	index := new(big.Int).Div(new(big.Int).Mul(p.Index, growth), ray)
	if !ops.IsUint(index, 120) {
		return nil, fmt.Errorf("sgho: indexAt: %w: index %s is out of uint120 range", ErrValueOutOfRange, index)
	}
	return index, nil
}
