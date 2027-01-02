package umbrella

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// UmbrellaRequest is a no-argument read on the Umbrella core at Contract, such as getStkTokens() or POOL().
type UmbrellaRequest struct {
	Contract *types.Address
}

func NewUmbrellaRequest(contract *types.Address) *UmbrellaRequest {
	return &UmbrellaRequest{
		Contract: contract,
	}
}

func (r *UmbrellaRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// UmbrellaStakeTokenRequest is a per-stake-token read on the Umbrella core at Contract: isUmbrellaStkToken, getStakeTokenData or latestUnderlyingAnswer.
type UmbrellaStakeTokenRequest struct {
	Contract   *types.Address
	StakeToken *types.Address
}

func NewUmbrellaStakeTokenRequest(contract, stakeToken *types.Address) *UmbrellaStakeTokenRequest {
	return &UmbrellaStakeTokenRequest{
		Contract:   contract,
		StakeToken: stakeToken,
	}
}

func (r *UmbrellaStakeTokenRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.StakeToken == nil {
		return fmt.Errorf("%w: stakeToken is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ReserveRequest is a per-reserve read on the Umbrella core at Contract: getReserveSlashingConfigs, isReserveSlashable, getDeficitOffset, getPendingDeficit or tokenForDeficitCoverage.
type ReserveRequest struct {
	Contract *types.Address
	Reserve  *types.Address
}

func NewReserveRequest(contract, reserve *types.Address) *ReserveRequest {
	return &ReserveRequest{
		Contract: contract,
		Reserve:  reserve,
	}
}

func (r *ReserveRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Reserve == nil {
		return fmt.Errorf("%w: reserve is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ReserveSlashingConfigRequest is getReserveSlashingConfig(reserve, stakeToken)'s input on the Umbrella core at Contract.
type ReserveSlashingConfigRequest struct {
	Contract   *types.Address
	Reserve    *types.Address
	StakeToken *types.Address
}

func NewReserveSlashingConfigRequest(contract, reserve, stakeToken *types.Address) *ReserveSlashingConfigRequest {
	return &ReserveSlashingConfigRequest{
		Contract:   contract,
		Reserve:    reserve,
		StakeToken: stakeToken,
	}
}

func (r *ReserveSlashingConfigRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Reserve == nil {
		return fmt.Errorf("%w: reserve is nil", bind.ErrInvalidRequest)
	}

	if r.StakeToken == nil {
		return fmt.Errorf("%w: stakeToken is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// StakeTokenData mirrors IUmbrellaConfiguration.StakeTokenData: the oracle pricing the stake token's asset and the reserve it covers.
type StakeTokenData struct {
	UnderlyingOracle *types.Address
	Reserve          *types.Address
}

func NewStakeTokenData(underlyingOracle, reserve *types.Address) *StakeTokenData {
	return &StakeTokenData{
		UnderlyingOracle: underlyingOracle,
		Reserve:          reserve,
	}
}

// SlashingConfig mirrors IUmbrellaConfiguration.SlashingConfig: a stake token covering a reserve and the fee slashed on top of a deficit.
type SlashingConfig struct {
	StakeToken       *types.Address
	UnderlyingOracle *types.Address
	LiquidationFee   *big.Int
}

func NewSlashingConfig(stakeToken, underlyingOracle *types.Address, liquidationFee *big.Int) *SlashingConfig {
	return &SlashingConfig{
		StakeToken:       stakeToken,
		UnderlyingOracle: underlyingOracle,
		LiquidationFee:   liquidationFee,
	}
}

// ReserveSlashable is isReserveSlashable's reply: whether a slash could run now and the new deficit it would cover.
type ReserveSlashable struct {
	Slashable bool
	Amount    *big.Int
}

func NewReserveSlashable(slashable bool, amount *big.Int) *ReserveSlashable {
	return &ReserveSlashable{
		Slashable: slashable,
		Amount:    amount,
	}
}
