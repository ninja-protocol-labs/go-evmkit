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

// NewSignatureGatewayDomain returns the EIP-712 domain the SignatureGateway at gateway checks signed intents against.
func NewSignatureGatewayDomain(chainID *big.Int, gateway *types.Address) *eip712.Domain {
	return eip712.NewDomain("SignatureGateway", "1", chainID, gateway, nil)
}

// supplyIntentTypes matches Supply's typehash.
var supplyIntentTypes = eip712.NewTypes("Supply",
	eip712.NewField("spoke", abi.Address.String()),
	eip712.NewField("reserveId", abi.Uint256.String()),
	eip712.NewField("amount", abi.Uint256.String()),
	eip712.NewField("onBehalfOf", abi.Address.String()),
	eip712.NewField("nonce", abi.Uint256.String()),
	eip712.NewField("deadline", abi.Uint256.String()),
)

// SupplyIntent is ISignatureGateway.Supply, letting the gateway pull Amount of the reserve underlying from OnBehalfOf into its supply.
type SupplyIntent struct {
	Spoke      *types.Address
	ReserveID  *big.Int
	Amount     *big.Int
	OnBehalfOf *types.Address
	Nonce      *big.Int
	Deadline   *big.Int
}

func NewSupplyIntent(spoke *types.Address, reserveID, amount *big.Int, onBehalfOf *types.Address, nonce, deadline *big.Int) *SupplyIntent {
	return &SupplyIntent{
		Spoke:      spoke,
		ReserveID:  reserveID,
		Amount:     amount,
		OnBehalfOf: onBehalfOf,
		Nonce:      nonce,
		Deadline:   deadline,
	}
}

func (p *SupplyIntent) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: params are nil", bind.ErrInvalidRequest)
	}

	if p.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if p.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if p.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if ops.BigIsZero(p.Amount) {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if p.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if p.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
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

// Hash returns the EIP-712 digest OnBehalfOf signs for p under domain.
func (p *SupplyIntent) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: supplyIntent: hash: %w", err)
	}

	if domain == nil {
		return nil, fmt.Errorf("aavev4: supplyIntent: hash: %w: domain is nil", bind.ErrInvalidRequest)
	}

	message := eip712.Message{
		"spoke":      p.Spoke,
		"reserveId":  p.ReserveID,
		"amount":     p.Amount,
		"onBehalfOf": p.OnBehalfOf,
		"nonce":      p.Nonce,
		"deadline":   p.Deadline,
	}

	h, err := eip712.Hash(domain, "Supply", supplyIntentTypes, message)
	if err != nil {
		return nil, fmt.Errorf("aavev4: supplyIntent: hash: %w", err)
	}

	return h, nil
}

// Sign returns signer's signature over p's digest under domain, so pass LegacyBytes() as the call's signature.
func (p *SupplyIntent) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("aavev4: supplyIntent: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("aavev4: supplyIntent: sign: %w", err)
	}

	return sig, nil
}

// withdrawIntentTypes matches Withdraw's typehash.
var withdrawIntentTypes = eip712.NewTypes("Withdraw",
	eip712.NewField("spoke", abi.Address.String()),
	eip712.NewField("reserveId", abi.Uint256.String()),
	eip712.NewField("amount", abi.Uint256.String()),
	eip712.NewField("onBehalfOf", abi.Address.String()),
	eip712.NewField("nonce", abi.Uint256.String()),
	eip712.NewField("deadline", abi.Uint256.String()),
)

// WithdrawIntent is ISignatureGateway.Withdraw, letting the gateway withdraw up to Amount of OnBehalfOf's supply to OnBehalfOf, where MaxAmount withdraws it all.
type WithdrawIntent struct {
	Spoke      *types.Address
	ReserveID  *big.Int
	Amount     *big.Int
	OnBehalfOf *types.Address
	Nonce      *big.Int
	Deadline   *big.Int
}

func NewWithdrawIntent(spoke *types.Address, reserveID, amount *big.Int, onBehalfOf *types.Address, nonce, deadline *big.Int) *WithdrawIntent {
	return &WithdrawIntent{
		Spoke:      spoke,
		ReserveID:  reserveID,
		Amount:     amount,
		OnBehalfOf: onBehalfOf,
		Nonce:      nonce,
		Deadline:   deadline,
	}
}

func (p *WithdrawIntent) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: params are nil", bind.ErrInvalidRequest)
	}

	if p.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if p.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if p.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if ops.BigIsZero(p.Amount) {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if p.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if p.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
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

// Hash returns the EIP-712 digest OnBehalfOf signs for p under domain.
func (p *WithdrawIntent) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: withdrawIntent: hash: %w", err)
	}

	if domain == nil {
		return nil, fmt.Errorf("aavev4: withdrawIntent: hash: %w: domain is nil", bind.ErrInvalidRequest)
	}

	message := eip712.Message{
		"spoke":      p.Spoke,
		"reserveId":  p.ReserveID,
		"amount":     p.Amount,
		"onBehalfOf": p.OnBehalfOf,
		"nonce":      p.Nonce,
		"deadline":   p.Deadline,
	}

	h, err := eip712.Hash(domain, "Withdraw", withdrawIntentTypes, message)
	if err != nil {
		return nil, fmt.Errorf("aavev4: withdrawIntent: hash: %w", err)
	}

	return h, nil
}

// Sign returns signer's signature over p's digest under domain, so pass LegacyBytes() as the call's signature.
func (p *WithdrawIntent) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("aavev4: withdrawIntent: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("aavev4: withdrawIntent: sign: %w", err)
	}

	return sig, nil
}

// borrowIntentTypes matches Borrow's typehash.
var borrowIntentTypes = eip712.NewTypes("Borrow",
	eip712.NewField("spoke", abi.Address.String()),
	eip712.NewField("reserveId", abi.Uint256.String()),
	eip712.NewField("amount", abi.Uint256.String()),
	eip712.NewField("onBehalfOf", abi.Address.String()),
	eip712.NewField("nonce", abi.Uint256.String()),
	eip712.NewField("deadline", abi.Uint256.String()),
)

// BorrowIntent is ISignatureGateway.Borrow, letting the gateway borrow Amount against OnBehalfOf's collateral and send it to OnBehalfOf.
type BorrowIntent struct {
	Spoke      *types.Address
	ReserveID  *big.Int
	Amount     *big.Int
	OnBehalfOf *types.Address
	Nonce      *big.Int
	Deadline   *big.Int
}

func NewBorrowIntent(spoke *types.Address, reserveID, amount *big.Int, onBehalfOf *types.Address, nonce, deadline *big.Int) *BorrowIntent {
	return &BorrowIntent{
		Spoke:      spoke,
		ReserveID:  reserveID,
		Amount:     amount,
		OnBehalfOf: onBehalfOf,
		Nonce:      nonce,
		Deadline:   deadline,
	}
}

func (p *BorrowIntent) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: params are nil", bind.ErrInvalidRequest)
	}

	if p.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if p.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if p.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if ops.BigIsZero(p.Amount) {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if p.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if p.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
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

// Hash returns the EIP-712 digest OnBehalfOf signs for p under domain.
func (p *BorrowIntent) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: borrowIntent: hash: %w", err)
	}

	if domain == nil {
		return nil, fmt.Errorf("aavev4: borrowIntent: hash: %w: domain is nil", bind.ErrInvalidRequest)
	}

	message := eip712.Message{
		"spoke":      p.Spoke,
		"reserveId":  p.ReserveID,
		"amount":     p.Amount,
		"onBehalfOf": p.OnBehalfOf,
		"nonce":      p.Nonce,
		"deadline":   p.Deadline,
	}

	h, err := eip712.Hash(domain, "Borrow", borrowIntentTypes, message)
	if err != nil {
		return nil, fmt.Errorf("aavev4: borrowIntent: hash: %w", err)
	}

	return h, nil
}

// Sign returns signer's signature over p's digest under domain, so pass LegacyBytes() as the call's signature.
func (p *BorrowIntent) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("aavev4: borrowIntent: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("aavev4: borrowIntent: sign: %w", err)
	}

	return sig, nil
}

// repayIntentTypes matches Repay's typehash.
var repayIntentTypes = eip712.NewTypes("Repay",
	eip712.NewField("spoke", abi.Address.String()),
	eip712.NewField("reserveId", abi.Uint256.String()),
	eip712.NewField("amount", abi.Uint256.String()),
	eip712.NewField("onBehalfOf", abi.Address.String()),
	eip712.NewField("nonce", abi.Uint256.String()),
	eip712.NewField("deadline", abi.Uint256.String()),
)

// RepayIntent is ISignatureGateway.Repay, letting the gateway pull up to Amount from OnBehalfOf, capped at its debt, to repay it.
type RepayIntent struct {
	Spoke      *types.Address
	ReserveID  *big.Int
	Amount     *big.Int
	OnBehalfOf *types.Address
	Nonce      *big.Int
	Deadline   *big.Int
}

func NewRepayIntent(spoke *types.Address, reserveID, amount *big.Int, onBehalfOf *types.Address, nonce, deadline *big.Int) *RepayIntent {
	return &RepayIntent{
		Spoke:      spoke,
		ReserveID:  reserveID,
		Amount:     amount,
		OnBehalfOf: onBehalfOf,
		Nonce:      nonce,
		Deadline:   deadline,
	}
}

func (p *RepayIntent) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: params are nil", bind.ErrInvalidRequest)
	}

	if p.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if p.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if p.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if ops.BigIsZero(p.Amount) {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if p.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if p.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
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

// Hash returns the EIP-712 digest OnBehalfOf signs for p under domain.
func (p *RepayIntent) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: repayIntent: hash: %w", err)
	}

	if domain == nil {
		return nil, fmt.Errorf("aavev4: repayIntent: hash: %w: domain is nil", bind.ErrInvalidRequest)
	}

	message := eip712.Message{
		"spoke":      p.Spoke,
		"reserveId":  p.ReserveID,
		"amount":     p.Amount,
		"onBehalfOf": p.OnBehalfOf,
		"nonce":      p.Nonce,
		"deadline":   p.Deadline,
	}

	h, err := eip712.Hash(domain, "Repay", repayIntentTypes, message)
	if err != nil {
		return nil, fmt.Errorf("aavev4: repayIntent: hash: %w", err)
	}

	return h, nil
}

// Sign returns signer's signature over p's digest under domain, so pass LegacyBytes() as the call's signature.
func (p *RepayIntent) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("aavev4: repayIntent: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("aavev4: repayIntent: sign: %w", err)
	}

	return sig, nil
}

// setUsingAsCollateralIntentTypes matches SetUsingAsCollateral's typehash.
var setUsingAsCollateralIntentTypes = eip712.NewTypes("SetUsingAsCollateral",
	eip712.NewField("spoke", abi.Address.String()),
	eip712.NewField("reserveId", abi.Uint256.String()),
	eip712.NewField("useAsCollateral", abi.Bool.String()),
	eip712.NewField("onBehalfOf", abi.Address.String()),
	eip712.NewField("nonce", abi.Uint256.String()),
	eip712.NewField("deadline", abi.Uint256.String()),
)

// SetUsingAsCollateralIntent is ISignatureGateway.SetUsingAsCollateral, turning the reserve's collateral flag for OnBehalfOf on or off.
type SetUsingAsCollateralIntent struct {
	Spoke           *types.Address
	ReserveID       *big.Int
	UseAsCollateral bool
	OnBehalfOf      *types.Address
	Nonce           *big.Int
	Deadline        *big.Int
}

func NewSetUsingAsCollateralIntent(spoke *types.Address, reserveID *big.Int, useAsCollateral bool, onBehalfOf *types.Address, nonce, deadline *big.Int) *SetUsingAsCollateralIntent {
	return &SetUsingAsCollateralIntent{
		Spoke:           spoke,
		ReserveID:       reserveID,
		UseAsCollateral: useAsCollateral,
		OnBehalfOf:      onBehalfOf,
		Nonce:           nonce,
		Deadline:        deadline,
	}
}

func (p *SetUsingAsCollateralIntent) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: params are nil", bind.ErrInvalidRequest)
	}

	if p.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if p.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if p.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if p.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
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

// Hash returns the EIP-712 digest OnBehalfOf signs for p under domain.
func (p *SetUsingAsCollateralIntent) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setUsingAsCollateralIntent: hash: %w", err)
	}

	if domain == nil {
		return nil, fmt.Errorf("aavev4: setUsingAsCollateralIntent: hash: %w: domain is nil", bind.ErrInvalidRequest)
	}

	message := eip712.Message{
		"spoke":           p.Spoke,
		"reserveId":       p.ReserveID,
		"useAsCollateral": p.UseAsCollateral,
		"onBehalfOf":      p.OnBehalfOf,
		"nonce":           p.Nonce,
		"deadline":        p.Deadline,
	}

	h, err := eip712.Hash(domain, "SetUsingAsCollateral", setUsingAsCollateralIntentTypes, message)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setUsingAsCollateralIntent: hash: %w", err)
	}

	return h, nil
}

// Sign returns signer's signature over p's digest under domain, so pass LegacyBytes() as the call's signature.
func (p *SetUsingAsCollateralIntent) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("aavev4: setUsingAsCollateralIntent: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setUsingAsCollateralIntent: sign: %w", err)
	}

	return sig, nil
}

// updateUserRiskPremiumIntentTypes matches UpdateUserRiskPremium's typehash.
var updateUserRiskPremiumIntentTypes = eip712.NewTypes("UpdateUserRiskPremium",
	eip712.NewField("spoke", abi.Address.String()),
	eip712.NewField("onBehalfOf", abi.Address.String()),
	eip712.NewField("nonce", abi.Uint256.String()),
	eip712.NewField("deadline", abi.Uint256.String()),
)

// UpdateUserRiskPremiumIntent is ISignatureGateway.UpdateUserRiskPremium, refreshing OnBehalfOf's risk premium on Spoke.
type UpdateUserRiskPremiumIntent struct {
	Spoke      *types.Address
	OnBehalfOf *types.Address
	Nonce      *big.Int
	Deadline   *big.Int
}

func NewUpdateUserRiskPremiumIntent(spoke, onBehalfOf *types.Address, nonce, deadline *big.Int) *UpdateUserRiskPremiumIntent {
	return &UpdateUserRiskPremiumIntent{
		Spoke:      spoke,
		OnBehalfOf: onBehalfOf,
		Nonce:      nonce,
		Deadline:   deadline,
	}
}

func (p *UpdateUserRiskPremiumIntent) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: params are nil", bind.ErrInvalidRequest)
	}

	if p.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if p.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if p.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if p.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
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

// Hash returns the EIP-712 digest OnBehalfOf signs for p under domain.
func (p *UpdateUserRiskPremiumIntent) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: updateUserRiskPremiumIntent: hash: %w", err)
	}

	if domain == nil {
		return nil, fmt.Errorf("aavev4: updateUserRiskPremiumIntent: hash: %w: domain is nil", bind.ErrInvalidRequest)
	}

	message := eip712.Message{
		"spoke":      p.Spoke,
		"onBehalfOf": p.OnBehalfOf,
		"nonce":      p.Nonce,
		"deadline":   p.Deadline,
	}

	h, err := eip712.Hash(domain, "UpdateUserRiskPremium", updateUserRiskPremiumIntentTypes, message)
	if err != nil {
		return nil, fmt.Errorf("aavev4: updateUserRiskPremiumIntent: hash: %w", err)
	}

	return h, nil
}

// Sign returns signer's signature over p's digest under domain, so pass LegacyBytes() as the call's signature.
func (p *UpdateUserRiskPremiumIntent) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("aavev4: updateUserRiskPremiumIntent: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("aavev4: updateUserRiskPremiumIntent: sign: %w", err)
	}

	return sig, nil
}

// updateUserDynamicConfigIntentTypes matches UpdateUserDynamicConfig's typehash.
var updateUserDynamicConfigIntentTypes = eip712.NewTypes("UpdateUserDynamicConfig",
	eip712.NewField("spoke", abi.Address.String()),
	eip712.NewField("onBehalfOf", abi.Address.String()),
	eip712.NewField("nonce", abi.Uint256.String()),
	eip712.NewField("deadline", abi.Uint256.String()),
)

// UpdateUserDynamicConfigIntent is ISignatureGateway.UpdateUserDynamicConfig, moving OnBehalfOf's position to the latest dynamic reserve configs on Spoke.
type UpdateUserDynamicConfigIntent struct {
	Spoke      *types.Address
	OnBehalfOf *types.Address
	Nonce      *big.Int
	Deadline   *big.Int
}

func NewUpdateUserDynamicConfigIntent(spoke, onBehalfOf *types.Address, nonce, deadline *big.Int) *UpdateUserDynamicConfigIntent {
	return &UpdateUserDynamicConfigIntent{
		Spoke:      spoke,
		OnBehalfOf: onBehalfOf,
		Nonce:      nonce,
		Deadline:   deadline,
	}
}

func (p *UpdateUserDynamicConfigIntent) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: params are nil", bind.ErrInvalidRequest)
	}

	if p.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if p.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if p.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if p.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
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

// Hash returns the EIP-712 digest OnBehalfOf signs for p under domain.
func (p *UpdateUserDynamicConfigIntent) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: updateUserDynamicConfigIntent: hash: %w", err)
	}

	if domain == nil {
		return nil, fmt.Errorf("aavev4: updateUserDynamicConfigIntent: hash: %w: domain is nil", bind.ErrInvalidRequest)
	}

	message := eip712.Message{
		"spoke":      p.Spoke,
		"onBehalfOf": p.OnBehalfOf,
		"nonce":      p.Nonce,
		"deadline":   p.Deadline,
	}

	h, err := eip712.Hash(domain, "UpdateUserDynamicConfig", updateUserDynamicConfigIntentTypes, message)
	if err != nil {
		return nil, fmt.Errorf("aavev4: updateUserDynamicConfigIntent: hash: %w", err)
	}

	return h, nil
}

// Sign returns signer's signature over p's digest under domain, so pass LegacyBytes() as the call's signature.
func (p *UpdateUserDynamicConfigIntent) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("aavev4: updateUserDynamicConfigIntent: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("aavev4: updateUserDynamicConfigIntent: sign: %w", err)
	}

	return sig, nil
}

// SupplyWithSigRequest is supplyWithSig(params, signature)'s input on Contract, where Signature is the signer's LegacyBytes() or an ERC-1271 signature.
type SupplyWithSigRequest struct {
	Contract  *types.Address
	Params    *SupplyIntent
	Signature []byte
}

func NewSupplyWithSigRequest(contract *types.Address, params *SupplyIntent, signature []byte) *SupplyWithSigRequest {
	return &SupplyWithSigRequest{
		Contract:  contract,
		Params:    params,
		Signature: signature,
	}
}

func (r *SupplyWithSigRequest) Validate() error {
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

// WithdrawWithSigRequest is withdrawWithSig(params, signature)'s input on Contract, where Signature is the signer's LegacyBytes() or an ERC-1271 signature.
type WithdrawWithSigRequest struct {
	Contract  *types.Address
	Params    *WithdrawIntent
	Signature []byte
}

func NewWithdrawWithSigRequest(contract *types.Address, params *WithdrawIntent, signature []byte) *WithdrawWithSigRequest {
	return &WithdrawWithSigRequest{
		Contract:  contract,
		Params:    params,
		Signature: signature,
	}
}

func (r *WithdrawWithSigRequest) Validate() error {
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

// BorrowWithSigRequest is borrowWithSig(params, signature)'s input on Contract, where Signature is the signer's LegacyBytes() or an ERC-1271 signature.
type BorrowWithSigRequest struct {
	Contract  *types.Address
	Params    *BorrowIntent
	Signature []byte
}

func NewBorrowWithSigRequest(contract *types.Address, params *BorrowIntent, signature []byte) *BorrowWithSigRequest {
	return &BorrowWithSigRequest{
		Contract:  contract,
		Params:    params,
		Signature: signature,
	}
}

func (r *BorrowWithSigRequest) Validate() error {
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

// RepayWithSigRequest is repayWithSig(params, signature)'s input on Contract, where Signature is the signer's LegacyBytes() or an ERC-1271 signature.
type RepayWithSigRequest struct {
	Contract  *types.Address
	Params    *RepayIntent
	Signature []byte
}

func NewRepayWithSigRequest(contract *types.Address, params *RepayIntent, signature []byte) *RepayWithSigRequest {
	return &RepayWithSigRequest{
		Contract:  contract,
		Params:    params,
		Signature: signature,
	}
}

func (r *RepayWithSigRequest) Validate() error {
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

// SetUsingAsCollateralWithSigRequest is setUsingAsCollateralWithSig(params, signature)'s input on Contract, where Signature is the signer's LegacyBytes() or an ERC-1271 signature.
type SetUsingAsCollateralWithSigRequest struct {
	Contract  *types.Address
	Params    *SetUsingAsCollateralIntent
	Signature []byte
}

func NewSetUsingAsCollateralWithSigRequest(contract *types.Address, params *SetUsingAsCollateralIntent, signature []byte) *SetUsingAsCollateralWithSigRequest {
	return &SetUsingAsCollateralWithSigRequest{
		Contract:  contract,
		Params:    params,
		Signature: signature,
	}
}

func (r *SetUsingAsCollateralWithSigRequest) Validate() error {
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

// UpdateUserRiskPremiumWithSigRequest is updateUserRiskPremiumWithSig(params, signature)'s input on Contract, where Signature is the signer's LegacyBytes() or an ERC-1271 signature.
type UpdateUserRiskPremiumWithSigRequest struct {
	Contract  *types.Address
	Params    *UpdateUserRiskPremiumIntent
	Signature []byte
}

func NewUpdateUserRiskPremiumWithSigRequest(contract *types.Address, params *UpdateUserRiskPremiumIntent, signature []byte) *UpdateUserRiskPremiumWithSigRequest {
	return &UpdateUserRiskPremiumWithSigRequest{
		Contract:  contract,
		Params:    params,
		Signature: signature,
	}
}

func (r *UpdateUserRiskPremiumWithSigRequest) Validate() error {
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

// UpdateUserDynamicConfigWithSigRequest is updateUserDynamicConfigWithSig(params, signature)'s input on Contract, where Signature is the signer's LegacyBytes() or an ERC-1271 signature.
type UpdateUserDynamicConfigWithSigRequest struct {
	Contract  *types.Address
	Params    *UpdateUserDynamicConfigIntent
	Signature []byte
}

func NewUpdateUserDynamicConfigWithSigRequest(contract *types.Address, params *UpdateUserDynamicConfigIntent, signature []byte) *UpdateUserDynamicConfigWithSigRequest {
	return &UpdateUserDynamicConfigWithSigRequest{
		Contract:  contract,
		Params:    params,
		Signature: signature,
	}
}

func (r *UpdateUserDynamicConfigWithSigRequest) Validate() error {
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
