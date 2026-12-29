package morpho

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// PermitKind is TokenLib.PermitKind: how a bundle pulls tokens from msg.sender.
type PermitKind uint8

const (
	// PermitKindNone pulls by an ERC-20 allowance to the bundle.
	PermitKindNone PermitKind = iota
	// PermitKindERC2612 submits an ERC-2612 permit to the bundle first, tolerating a consumed one.
	PermitKindERC2612
	// PermitKindPermit2 pulls through a Permit2 SignatureTransfer whose spender is the bundle.
	PermitKindPermit2
)

// TokenPermit is TokenLib.TokenPermit; a nil *TokenPermit is PermitKindNone with empty data.
type TokenPermit struct {
	Kind PermitKind
	Data []byte
}

// NewERC2612TokenPermit returns an ERC-2612 TokenPermit for a permit of exactly the pulled amount to the bundle, signed with deadline.
func NewERC2612TokenPermit(deadline *big.Int, sig *types.Signature) (*TokenPermit, error) {
	if sig == nil || sig.IsZero() {
		return nil, fmt.Errorf("morpho: newERC2612TokenPermit: %w: signature is nil or empty", bind.ErrInvalidRequest)
	}
	r, s := sig.RBytes(), sig.SBytes()
	data, err := abi.Pack(erc2612PermitDataTypes, deadline, sig.LegacyVByte(), r[:], s[:])
	if err != nil {
		return nil, fmt.Errorf("morpho: newERC2612TokenPermit: %w: %w", bind.ErrInvalidRequest, err)
	}
	return &TokenPermit{Kind: PermitKindERC2612, Data: data}, nil
}

// NewPermit2TokenPermit returns a Permit2 TokenPermit for a PermitTransferFrom of exactly the pulled amount with the bundle as spender.
func NewPermit2TokenPermit(nonce, deadline *big.Int, sig *types.Signature) (*TokenPermit, error) {
	if sig == nil || sig.IsZero() {
		return nil, fmt.Errorf("morpho: newPermit2TokenPermit: %w: signature is nil or empty", bind.ErrInvalidRequest)
	}
	data, err := abi.Pack(permit2PermitDataTypes, nonce, deadline, sig.LegacyBytes())
	if err != nil {
		return nil, fmt.Errorf("morpho: newPermit2TokenPermit: %w: %w", bind.ErrInvalidRequest, err)
	}
	return &TokenPermit{Kind: PermitKindPermit2, Data: data}, nil
}

func (p *TokenPermit) validate() error {
	if p == nil {
		return nil
	}
	if p.Kind > PermitKindPermit2 {
		return fmt.Errorf("%w: permit kind %d is not None, ERC2612 or Permit2", bind.ErrInvalidRequest, p.Kind)
	}
	return nil
}

// SharesPermit is TokenLib.Permit, an ERC-2612 permit of vault shares to the bundle; a nil one or a nil Signature submits none.
type SharesPermit struct {
	Value     *big.Int
	Nonce     *big.Int
	Deadline  *big.Int
	Signature *types.Signature
}

func NewSharesPermit(value, nonce, deadline *big.Int, sig *types.Signature) *SharesPermit {
	return &SharesPermit{
		Value:     value,
		Nonce:     nonce,
		Deadline:  deadline,
		Signature: sig,
	}
}

func (p *SharesPermit) validate() error {
	if p == nil {
		return nil
	}
	if !ops.IsUint(p.Value, 256) || !ops.IsUint(p.Nonce, 256) || !ops.IsUint(p.Deadline, 256) {
		return fmt.Errorf("%w: shares permit value %v, nonce %v or deadline %v is nil or not a uint256", bind.ErrInvalidRequest, p.Value, p.Nonce, p.Deadline)
	}
	return nil
}

// SignedAuthorization authorizes a Blue bundle on Morpho Blue for msg.sender; sign NewAuthorization(sender, bundle, true, Nonce, Deadline), and a nil one or a nil Signature submits none.
type SignedAuthorization struct {
	Nonce     *big.Int
	Deadline  *big.Int
	Signature *types.Signature
}

func NewSignedAuthorization(nonce, deadline *big.Int, sig *types.Signature) *SignedAuthorization {
	return &SignedAuthorization{
		Nonce:     nonce,
		Deadline:  deadline,
		Signature: sig,
	}
}

func (a *SignedAuthorization) validate() error {
	if a == nil {
		return nil
	}
	if !ops.IsUint(a.Nonce, 256) || !ops.IsUint(a.Deadline, 256) {
		return fmt.Errorf("%w: authorization nonce %v or deadline %v is nil or not a uint256", bind.ErrInvalidRequest, a.Nonce, a.Deadline)
	}
	return nil
}

// ReferralFee charges Pct (WAD-scaled, 1 bp = 1e14) of a bundle's amount to Recipient; a nil one charges none.
type ReferralFee struct {
	Pct       *big.Int
	Recipient *types.Address
}

func NewReferralFee(pct *big.Int, recipient *types.Address) *ReferralFee {
	return &ReferralFee{
		Pct:       pct,
		Recipient: recipient,
	}
}

// ReferralFeePctFromBps returns the referralFeePct for bps basis points, bps×1e14.
func ReferralFeePctFromBps(bps uint64) *big.Int {
	return new(big.Int).Mul(new(big.Int).SetUint64(bps), ops.Pow10(14))
}

func (f *ReferralFee) validate() error {
	if f == nil {
		return nil
	}
	if !ops.IsUint(f.Pct, 256) || f.Pct.Cmp(wad) >= 0 {
		return fmt.Errorf("%w: referral fee pct %v is nil or not below 1e18", bind.ErrInvalidRequest, f.Pct)
	}
	if f.Pct.Sign() > 0 && (f.Recipient == nil || f.Recipient.IsZero()) {
		return fmt.Errorf("%w: referral fee recipient is nil or the zero address", bind.ErrInvalidRequest)
	}
	return nil
}

// PublicAllocation is IBlueBundlesV1.PublicAllocations: Assets (uint128) moved into Params through Adapter of Vault, from SourceParams through SourceAdapter, or from idle when FromIdle.
type PublicAllocation struct {
	Vault         *types.Address
	Adapter       *types.Address
	Params        *MarketParams
	FromIdle      bool
	SourceAdapter *types.Address
	SourceParams  *MarketParams
	Assets        *big.Int
	Penalty       uint64
}

// NewReallocation returns a PublicAllocation that moves assets from sourceParams to params; penalty must equal the vault's current one.
func NewReallocation(vault, sourceAdapter *types.Address, sourceParams *MarketParams, adapter *types.Address, params *MarketParams, assets *big.Int, penalty uint64) *PublicAllocation {
	return &PublicAllocation{
		Vault:         vault,
		Adapter:       adapter,
		Params:        params,
		SourceAdapter: sourceAdapter,
		SourceParams:  sourceParams,
		Assets:        assets,
		Penalty:       penalty,
	}
}

// NewIdleAllocation returns a PublicAllocation that moves the vault's idle assets to params; penalty must equal the vault's current one.
func NewIdleAllocation(vault, adapter *types.Address, params *MarketParams, assets *big.Int, penalty uint64) *PublicAllocation {
	return &PublicAllocation{
		Vault:    vault,
		Adapter:  adapter,
		Params:   params,
		FromIdle: true,
		Assets:   assets,
		Penalty:  penalty,
	}
}

func (a *PublicAllocation) Validate() error {
	if a == nil {
		return fmt.Errorf("%w: allocation is nil", bind.ErrInvalidRequest)
	}

	if a.Vault == nil || a.Vault.IsZero() || a.Adapter == nil || a.Adapter.IsZero() {
		return fmt.Errorf("%w: allocation vault or adapter is nil or the zero address", bind.ErrInvalidRequest)
	}

	if err := a.Params.Validate(); err != nil {
		return err
	}

	if !ops.IsUint(a.Assets, 128) {
		return fmt.Errorf("%w: allocation assets %v is nil or not a uint128", bind.ErrInvalidRequest, a.Assets)
	}

	if a.FromIdle {
		return nil
	}

	if a.SourceAdapter == nil || a.SourceAdapter.IsZero() {
		return fmt.Errorf("%w: allocation source adapter is nil or the zero address", bind.ErrInvalidRequest)
	}

	if err := a.SourceParams.Validate(); err != nil {
		return err
	}

	if !a.SourceParams.LoanToken.Equal(a.Params.LoanToken) {
		return fmt.Errorf("%w: allocation moves %s into a %s market", bind.ErrInvalidRequest, a.SourceParams.LoanToken, a.Params.LoanToken)
	}

	return nil
}

// validateReallocations checks each allocation and that it moves loanToken, as the Blue bundles require.
func validateReallocations(reallocations []PublicAllocation, loanToken *types.Address) error {
	for i := range reallocations {
		if err := (&reallocations[i]).Validate(); err != nil {
			return fmt.Errorf("reallocations[%d]: %w", i, err)
		}
		if !reallocations[i].Params.LoanToken.Equal(loanToken) {
			return fmt.Errorf("%w: reallocations[%d] moves %s, not the loan token %s", bind.ErrInvalidRequest, i, reallocations[i].Params.LoanToken, loanToken)
		}
	}
	return nil
}

// validateBundleCall checks the contract, the deadline and the fee every bundle entrypoint takes.
func validateBundleCall(contract *types.Address, deadline *big.Int, fee *ReferralFee) error {
	if contract == nil || contract.IsZero() {
		return fmt.Errorf("%w: contract is nil or the zero address", bind.ErrInvalidRequest)
	}
	if !ops.IsUint(deadline, 256) {
		return fmt.Errorf("%w: deadline %v is nil or not a uint256", bind.ErrInvalidRequest, deadline)
	}
	return fee.validate()
}

// VaultBundlesDepositRequest is vaultBundlesV1Deposit on Contract, a VaultBundlesV1: Fee is deducted from Assets and the rest deposited into Vault for msg.sender.
type VaultBundlesDepositRequest struct {
	Contract         *types.Address
	Vault            *types.Address
	Assets           *big.Int
	MaxSharePriceE27 *big.Int
	Permit           *TokenPermit
	Fee              *ReferralFee
	Deadline         *big.Int
}

func NewVaultBundlesDepositRequest(contract, vault *types.Address, assets, maxSharePriceE27 *big.Int, permit *TokenPermit, fee *ReferralFee, deadline *big.Int) *VaultBundlesDepositRequest {
	return &VaultBundlesDepositRequest{
		Contract:         contract,
		Vault:            vault,
		Assets:           assets,
		MaxSharePriceE27: maxSharePriceE27,
		Permit:           permit,
		Fee:              fee,
		Deadline:         deadline,
	}
}

func (r *VaultBundlesDepositRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if err := validateBundleCall(r.Contract, r.Deadline, r.Fee); err != nil {
		return err
	}

	if r.Vault == nil || r.Vault.IsZero() {
		return fmt.Errorf("%w: vault is nil or the zero address", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Assets, 256) || r.Assets.Sign() == 0 {
		return fmt.Errorf("%w: assets %v is nil, zero or not a uint256", bind.ErrInvalidRequest, r.Assets)
	}

	if !ops.IsUint(r.MaxSharePriceE27, 256) || r.MaxSharePriceE27.Sign() == 0 {
		return fmt.Errorf("%w: maxSharePriceE27 %v is nil, zero or not a uint256", bind.ErrInvalidRequest, r.MaxSharePriceE27)
	}

	return r.Permit.validate()
}

// VaultBundlesWithdrawRequest is vaultBundlesV1Withdraw on Contract: exactly one of Assets and Shares is non-zero, and Fee is deducted from the withdrawn assets.
type VaultBundlesWithdrawRequest struct {
	Contract *types.Address
	Vault    *types.Address
	Assets   *big.Int
	Shares   *big.Int
	Permit   *SharesPermit
	Fee      *ReferralFee
	Deadline *big.Int
}

func NewVaultBundlesWithdrawRequest(contract, vault *types.Address, assets, shares *big.Int, permit *SharesPermit, fee *ReferralFee, deadline *big.Int) *VaultBundlesWithdrawRequest {
	return &VaultBundlesWithdrawRequest{
		Contract: contract,
		Vault:    vault,
		Assets:   assets,
		Shares:   shares,
		Permit:   permit,
		Fee:      fee,
		Deadline: deadline,
	}
}

func (r *VaultBundlesWithdrawRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if err := validateBundleCall(r.Contract, r.Deadline, r.Fee); err != nil {
		return err
	}

	if r.Vault == nil || r.Vault.IsZero() {
		return fmt.Errorf("%w: vault is nil or the zero address", bind.ErrInvalidRequest)
	}

	if err := validateAssetsShares(r.Assets, r.Shares); err != nil {
		return err
	}

	return r.Permit.validate()
}

// VaultBundlesMigrateRequest is vaultBundlesV1Migrate on Contract: it withdraws by exactly one of Assets and Shares from SourceVault and deposits the rest after Fee into DestVault.
type VaultBundlesMigrateRequest struct {
	Contract             *types.Address
	SourceVault          *types.Address
	DestVault            *types.Address
	Assets               *big.Int
	Shares               *big.Int
	DestMaxSharePriceE27 *big.Int
	Permit               *SharesPermit
	Fee                  *ReferralFee
	Deadline             *big.Int
}

func NewVaultBundlesMigrateRequest(contract, sourceVault, destVault *types.Address, assets, shares, destMaxSharePriceE27 *big.Int, permit *SharesPermit, fee *ReferralFee, deadline *big.Int) *VaultBundlesMigrateRequest {
	return &VaultBundlesMigrateRequest{
		Contract:             contract,
		SourceVault:          sourceVault,
		DestVault:            destVault,
		Assets:               assets,
		Shares:               shares,
		DestMaxSharePriceE27: destMaxSharePriceE27,
		Permit:               permit,
		Fee:                  fee,
		Deadline:             deadline,
	}
}

func (r *VaultBundlesMigrateRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if err := validateBundleCall(r.Contract, r.Deadline, r.Fee); err != nil {
		return err
	}

	if r.SourceVault == nil || r.SourceVault.IsZero() || r.DestVault == nil || r.DestVault.IsZero() {
		return fmt.Errorf("%w: source or destination vault is nil or the zero address", bind.ErrInvalidRequest)
	}

	if err := validateAssetsShares(r.Assets, r.Shares); err != nil {
		return err
	}

	if !ops.IsUint(r.DestMaxSharePriceE27, 256) || r.DestMaxSharePriceE27.Sign() == 0 {
		return fmt.Errorf("%w: destMaxSharePriceE27 %v is nil, zero or not a uint256", bind.ErrInvalidRequest, r.DestMaxSharePriceE27)
	}

	return r.Permit.validate()
}

// VaultExitForceWithdrawRequest is vaultExitBundlesV1ForceWithdrawVaultV2 on Contract: it withdraws ExitAssets from Vault, force-deallocating through Adapter, its only adapter, past the idle and liquidity assets.
type VaultExitForceWithdrawRequest struct {
	Contract         *types.Address
	Vault            *types.Address
	Adapter          *types.Address
	ExitAssets       *big.Int
	MinSharePriceE27 *big.Int
	Permit           *SharesPermit
	Fee              *ReferralFee
	Deadline         *big.Int
}

func NewVaultExitForceWithdrawRequest(contract, vault, adapter *types.Address, exitAssets, minSharePriceE27 *big.Int, permit *SharesPermit, fee *ReferralFee, deadline *big.Int) *VaultExitForceWithdrawRequest {
	return &VaultExitForceWithdrawRequest{
		Contract:         contract,
		Vault:            vault,
		Adapter:          adapter,
		ExitAssets:       exitAssets,
		MinSharePriceE27: minSharePriceE27,
		Permit:           permit,
		Fee:              fee,
		Deadline:         deadline,
	}
}

func (r *VaultExitForceWithdrawRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if err := validateBundleCall(r.Contract, r.Deadline, r.Fee); err != nil {
		return err
	}

	if r.Vault == nil || r.Vault.IsZero() || r.Adapter == nil || r.Adapter.IsZero() {
		return fmt.Errorf("%w: vault or adapter is nil or the zero address", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ExitAssets, 256) || r.ExitAssets.Sign() == 0 {
		return fmt.Errorf("%w: exitAssets %v is nil, zero or not a uint256", bind.ErrInvalidRequest, r.ExitAssets)
	}

	if !ops.IsUint(r.MinSharePriceE27, 256) {
		return fmt.Errorf("%w: minSharePriceE27 %v is nil or not a uint256", bind.ErrInvalidRequest, r.MinSharePriceE27)
	}

	return r.Permit.validate()
}

// VaultExitInKindRedemptionRequest is vaultExitBundlesV1InKindRedemptionVaultV2 on Contract: it takes Vault's idle assets and Morpho Blue supply positions of ParamsList through Adapter worth ExitAssets.
type VaultExitInKindRedemptionRequest struct {
	Contract   *types.Address
	Vault      *types.Address
	Adapter    *types.Address
	ParamsList []MarketParams
	ExitAssets *big.Int
	Permit     *SharesPermit
	Deadline   *big.Int
}

func NewVaultExitInKindRedemptionRequest(contract, vault, adapter *types.Address, paramsList []MarketParams, exitAssets *big.Int, permit *SharesPermit, deadline *big.Int) *VaultExitInKindRedemptionRequest {
	return &VaultExitInKindRedemptionRequest{
		Contract:   contract,
		Vault:      vault,
		Adapter:    adapter,
		ParamsList: paramsList,
		ExitAssets: exitAssets,
		Permit:     permit,
		Deadline:   deadline,
	}
}

func (r *VaultExitInKindRedemptionRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if err := validateBundleCall(r.Contract, r.Deadline, nil); err != nil {
		return err
	}

	if r.Vault == nil || r.Vault.IsZero() || r.Adapter == nil || r.Adapter.IsZero() {
		return fmt.Errorf("%w: vault or adapter is nil or the zero address", bind.ErrInvalidRequest)
	}

	for i := range r.ParamsList {
		if err := (&r.ParamsList[i]).Validate(); err != nil {
			return fmt.Errorf("paramsList[%d]: %w", i, err)
		}
	}

	if !ops.IsUint(r.ExitAssets, 256) || r.ExitAssets.Sign() == 0 {
		return fmt.Errorf("%w: exitAssets %v is nil, zero or not a uint256", bind.ErrInvalidRequest, r.ExitAssets)
	}

	return r.Permit.validate()
}

// BlueBundlesSupplyRequest is blueBundlesV1Supply on Contract, a BlueBundlesV1: Fee is deducted from Assets and the rest supplied to Params for msg.sender.
type BlueBundlesSupplyRequest struct {
	Contract *types.Address
	Params   *MarketParams
	Assets   *big.Int
	Permit   *TokenPermit
	Fee      *ReferralFee
	Deadline *big.Int
}

func NewBlueBundlesSupplyRequest(contract *types.Address, params *MarketParams, assets *big.Int, permit *TokenPermit, fee *ReferralFee, deadline *big.Int) *BlueBundlesSupplyRequest {
	return &BlueBundlesSupplyRequest{
		Contract: contract,
		Params:   params,
		Assets:   assets,
		Permit:   permit,
		Fee:      fee,
		Deadline: deadline,
	}
}

func (r *BlueBundlesSupplyRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if err := validateBundleCall(r.Contract, r.Deadline, r.Fee); err != nil {
		return err
	}

	if err := r.Params.Validate(); err != nil {
		return err
	}

	if !ops.IsUint(r.Assets, 256) || r.Assets.Sign() == 0 {
		return fmt.Errorf("%w: assets %v is nil, zero or not a uint256", bind.ErrInvalidRequest, r.Assets)
	}

	return r.Permit.validate()
}

// BlueBundlesWithdrawRequest is blueBundlesV1Withdraw on Contract: exactly one of Assets and Shares is non-zero, and the reallocation penalties then Fee come out of the withdrawn assets.
type BlueBundlesWithdrawRequest struct {
	Contract      *types.Address
	Params        *MarketParams
	Assets        *big.Int
	Shares        *big.Int
	Authorization *SignedAuthorization
	Reallocations []PublicAllocation
	Fee           *ReferralFee
	Deadline      *big.Int
}

func NewBlueBundlesWithdrawRequest(contract *types.Address, params *MarketParams, assets, shares *big.Int, authorization *SignedAuthorization, reallocations []PublicAllocation, fee *ReferralFee, deadline *big.Int) *BlueBundlesWithdrawRequest {
	return &BlueBundlesWithdrawRequest{
		Contract:      contract,
		Params:        params,
		Assets:        assets,
		Shares:        shares,
		Authorization: authorization,
		Reallocations: reallocations,
		Fee:           fee,
		Deadline:      deadline,
	}
}

func (r *BlueBundlesWithdrawRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if err := validateBundleCall(r.Contract, r.Deadline, r.Fee); err != nil {
		return err
	}

	if err := r.Params.Validate(); err != nil {
		return err
	}

	if err := validateAssetsShares(r.Assets, r.Shares); err != nil {
		return err
	}

	if err := r.Authorization.validate(); err != nil {
		return err
	}

	return validateReallocations(r.Reallocations, r.Params.LoanToken)
}

// BlueBundlesBorrowRequest is blueBundlesV1SupplyCollateralAndBorrow on Contract: it supplies CollateralAssets and borrows BorrowAssets, paying the reallocation penalties then Fee out of the borrowed assets.
type BlueBundlesBorrowRequest struct {
	Contract         *types.Address
	Params           *MarketParams
	CollateralAssets *big.Int
	BorrowAssets     *big.Int
	MaxLtv           *big.Int
	Permit           *TokenPermit
	Authorization    *SignedAuthorization
	Reallocations    []PublicAllocation
	Fee              *ReferralFee
	Deadline         *big.Int
}

func NewBlueBundlesBorrowRequest(contract *types.Address, params *MarketParams, collateralAssets, borrowAssets, maxLtv *big.Int, permit *TokenPermit, authorization *SignedAuthorization, reallocations []PublicAllocation, fee *ReferralFee, deadline *big.Int) *BlueBundlesBorrowRequest {
	return &BlueBundlesBorrowRequest{
		Contract:         contract,
		Params:           params,
		CollateralAssets: collateralAssets,
		BorrowAssets:     borrowAssets,
		MaxLtv:           maxLtv,
		Permit:           permit,
		Authorization:    authorization,
		Reallocations:    reallocations,
		Fee:              fee,
		Deadline:         deadline,
	}
}

func (r *BlueBundlesBorrowRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if err := validateBundleCall(r.Contract, r.Deadline, r.Fee); err != nil {
		return err
	}

	if err := r.Params.Validate(); err != nil {
		return err
	}

	if !ops.IsUint(r.CollateralAssets, 256) || !ops.IsUint(r.BorrowAssets, 256) {
		return fmt.Errorf("%w: collateral %v or borrow %v is nil or not a uint256", bind.ErrInvalidRequest, r.CollateralAssets, r.BorrowAssets)
	}

	if r.CollateralAssets.Sign() == 0 && r.BorrowAssets.Sign() == 0 {
		return fmt.Errorf("%w: collateral and borrow are both zero", bind.ErrInvalidRequest)
	}

	if r.BorrowAssets.Sign() == 0 && len(r.Reallocations) > 0 {
		return fmt.Errorf("%w: reallocations without a borrow", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.MaxLtv, 256) {
		return fmt.Errorf("%w: maxLtv %v is nil or not a uint256", bind.ErrInvalidRequest, r.MaxLtv)
	}

	if err := r.Permit.validate(); err != nil {
		return err
	}

	if err := r.Authorization.validate(); err != nil {
		return err
	}

	return validateReallocations(r.Reallocations, r.Params.LoanToken)
}

// BlueBundlesRepayRequest is blueBundlesV1RepayAndWithdrawCollateral on Contract: it pulls MaxRepayAssets, repays by RepayAssets or RepayShares (MaxUint256 for all) plus Fee on top, withdraws CollateralAssets and refunds the rest.
type BlueBundlesRepayRequest struct {
	Contract         *types.Address
	Params           *MarketParams
	RepayAssets      *big.Int
	RepayShares      *big.Int
	MaxRepayAssets   *big.Int
	CollateralAssets *big.Int
	MaxLtv           *big.Int
	Permit           *TokenPermit
	Authorization    *SignedAuthorization
	Fee              *ReferralFee
	Deadline         *big.Int
}

func NewBlueBundlesRepayRequest(contract *types.Address, params *MarketParams, repayAssets, repayShares, maxRepayAssets, collateralAssets, maxLtv *big.Int, permit *TokenPermit, authorization *SignedAuthorization, fee *ReferralFee, deadline *big.Int) *BlueBundlesRepayRequest {
	return &BlueBundlesRepayRequest{
		Contract:         contract,
		Params:           params,
		RepayAssets:      repayAssets,
		RepayShares:      repayShares,
		MaxRepayAssets:   maxRepayAssets,
		CollateralAssets: collateralAssets,
		MaxLtv:           maxLtv,
		Permit:           permit,
		Authorization:    authorization,
		Fee:              fee,
		Deadline:         deadline,
	}
}

func (r *BlueBundlesRepayRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if err := validateBundleCall(r.Contract, r.Deadline, r.Fee); err != nil {
		return err
	}

	if err := r.Params.Validate(); err != nil {
		return err
	}

	if !ops.IsUint(r.RepayAssets, 256) || !ops.IsUint(r.RepayShares, 256) || !ops.IsUint(r.MaxRepayAssets, 256) || !ops.IsUint(r.CollateralAssets, 256) {
		return fmt.Errorf("%w: repay assets %v, repay shares %v, max repay %v or collateral %v is nil or not a uint256", bind.ErrInvalidRequest, r.RepayAssets, r.RepayShares, r.MaxRepayAssets, r.CollateralAssets)
	}

	if r.RepayAssets.Sign() > 0 && r.RepayShares.Sign() > 0 {
		return fmt.Errorf("%w: both repay assets %s and repay shares %s are set", bind.ErrInvalidRequest, r.RepayAssets, r.RepayShares)
	}

	if r.RepayAssets.Sign() == 0 && r.RepayShares.Sign() == 0 && r.CollateralAssets.Sign() == 0 {
		return fmt.Errorf("%w: repay and collateral are all zero", bind.ErrInvalidRequest)
	}

	if r.RepayAssets.Cmp(r.MaxRepayAssets) > 0 {
		return fmt.Errorf("%w: repay assets %s exceed max repay assets %s", bind.ErrInvalidRequest, r.RepayAssets, r.MaxRepayAssets)
	}

	if !ops.IsUint(r.MaxLtv, 256) {
		return fmt.Errorf("%w: maxLtv %v is nil or not a uint256", bind.ErrInvalidRequest, r.MaxLtv)
	}

	if err := r.Permit.validate(); err != nil {
		return err
	}

	return r.Authorization.validate()
}

// BlueBundlesMigrateRequest is blueBundlesV1MigrateBorrowPosition on Contract: it moves msg.sender's whole SourceParams position to DestParams, borrowing the repaid debt plus Fee on top and the reallocation penalties.
type BlueBundlesMigrateRequest struct {
	Contract      *types.Address
	SourceParams  *MarketParams
	DestParams    *MarketParams
	MaxLtv        *big.Int
	Authorization *SignedAuthorization
	Reallocations []PublicAllocation
	Fee           *ReferralFee
	Deadline      *big.Int
}

func NewBlueBundlesMigrateRequest(contract *types.Address, sourceParams, destParams *MarketParams, maxLtv *big.Int, authorization *SignedAuthorization, reallocations []PublicAllocation, fee *ReferralFee, deadline *big.Int) *BlueBundlesMigrateRequest {
	return &BlueBundlesMigrateRequest{
		Contract:      contract,
		SourceParams:  sourceParams,
		DestParams:    destParams,
		MaxLtv:        maxLtv,
		Authorization: authorization,
		Reallocations: reallocations,
		Fee:           fee,
		Deadline:      deadline,
	}
}

func (r *BlueBundlesMigrateRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if err := validateBundleCall(r.Contract, r.Deadline, r.Fee); err != nil {
		return err
	}

	if err := r.SourceParams.Validate(); err != nil {
		return err
	}

	if err := r.DestParams.Validate(); err != nil {
		return err
	}

	if !r.SourceParams.LoanToken.Equal(r.DestParams.LoanToken) || !r.SourceParams.CollateralToken.Equal(r.DestParams.CollateralToken) {
		return fmt.Errorf("%w: source and destination markets have different loan or collateral tokens", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.MaxLtv, 256) {
		return fmt.Errorf("%w: maxLtv %v is nil or not a uint256", bind.ErrInvalidRequest, r.MaxLtv)
	}

	if err := r.Authorization.validate(); err != nil {
		return err
	}

	return validateReallocations(r.Reallocations, r.DestParams.LoanToken)
}

// AllocatorVaultData is the public allocator's vaultData: whether idle assets can be allocated and the WAD-scaled penalty per allocated asset.
type AllocatorVaultData struct {
	CanPullFromIdle bool
	Penalty         uint64
}

func NewAllocatorVaultData(canPullFromIdle bool, penalty uint64) *AllocatorVaultData {
	return &AllocatorVaultData{
		CanPullFromIdle: canPullFromIdle,
		Penalty:         penalty,
	}
}

// PublicAllocatorVaultRequest reads the public allocator Contract's settings for Vault.
type PublicAllocatorVaultRequest struct {
	Contract *types.Address
	Vault    *types.Address
}

func NewPublicAllocatorVaultRequest(contract, vault *types.Address) *PublicAllocatorVaultRequest {
	return &PublicAllocatorVaultRequest{
		Contract: contract,
		Vault:    vault,
	}
}

func (r *PublicAllocatorVaultRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil || r.Vault == nil {
		return fmt.Errorf("%w: contract or vault is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// PublicAllocatorMarketRequest reads the public allocator Contract's settings for Vault's market ID, an AdapterMarketID.
type PublicAllocatorMarketRequest struct {
	Contract *types.Address
	Vault    *types.Address
	ID       *types.Hash
}

func NewPublicAllocatorMarketRequest(contract, vault *types.Address, id *types.Hash) *PublicAllocatorMarketRequest {
	return &PublicAllocatorMarketRequest{
		Contract: contract,
		Vault:    vault,
		ID:       id,
	}
}

func (r *PublicAllocatorMarketRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil || r.Vault == nil || r.ID == nil {
		return fmt.Errorf("%w: contract, vault or id is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// PublicAllocatorAdapterRequest reads whether Adapter is active for Vault on the public allocator Contract.
type PublicAllocatorAdapterRequest struct {
	Contract *types.Address
	Vault    *types.Address
	Adapter  *types.Address
}

func NewPublicAllocatorAdapterRequest(contract, vault, adapter *types.Address) *PublicAllocatorAdapterRequest {
	return &PublicAllocatorAdapterRequest{
		Contract: contract,
		Vault:    vault,
		Adapter:  adapter,
	}
}

func (r *PublicAllocatorAdapterRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil || r.Vault == nil || r.Adapter == nil {
		return fmt.Errorf("%w: contract, vault or adapter is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// PublicAllocationRequest sends Allocation to the public allocator Contract directly, as reallocate or as allocateFromIdle when Allocation.FromIdle.
type PublicAllocationRequest struct {
	Contract   *types.Address
	Allocation *PublicAllocation
}

func NewPublicAllocationRequest(contract *types.Address, allocation *PublicAllocation) *PublicAllocationRequest {
	return &PublicAllocationRequest{
		Contract:   contract,
		Allocation: allocation,
	}
}

func (r *PublicAllocationRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil || r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is nil or the zero address", bind.ErrInvalidRequest)
	}

	return r.Allocation.Validate()
}

// PublicAllocationEvent is a Reallocate or AllocateFromIdle log of the public allocator Contract; DeallocateAdapter and DeallocateID are nil from idle.
type PublicAllocationEvent struct {
	Contract          *types.Address
	Sender            *types.Address
	Vault             *types.Address
	DeallocateAdapter *types.Address
	DeallocateID      *types.Hash
	AllocateAdapter   *types.Address
	AllocateID        *types.Hash
	Assets            *big.Int
	PenaltyAssets     *big.Int
}

func NewPublicAllocationEvent(contract, sender, vault, deallocateAdapter *types.Address, deallocateID *types.Hash, allocateAdapter *types.Address, allocateID *types.Hash, assets, penaltyAssets *big.Int) *PublicAllocationEvent {
	return &PublicAllocationEvent{
		Contract:          contract,
		Sender:            sender,
		Vault:             vault,
		DeallocateAdapter: deallocateAdapter,
		DeallocateID:      deallocateID,
		AllocateAdapter:   allocateAdapter,
		AllocateID:        allocateID,
		Assets:            assets,
		PenaltyAssets:     penaltyAssets,
	}
}
