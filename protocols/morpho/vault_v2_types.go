package morpho

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// VaultV2Request is the input of the Vault V2 getters without arguments on Contract, a VaultV2 (or for GetAdapterRealAssets an adapter).
type VaultV2Request struct {
	Contract *types.Address
}

func NewVaultV2Request(contract *types.Address) *VaultV2Request {
	return &VaultV2Request{
		Contract: contract,
	}
}

func (r *VaultV2Request) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// VaultV2AccountRequest is the input of the Vault V2 role and gate checks for Account on Contract.
type VaultV2AccountRequest struct {
	Contract *types.Address
	Account  *types.Address
}

func NewVaultV2AccountRequest(contract *types.Address, account *types.Address) *VaultV2AccountRequest {
	return &VaultV2AccountRequest{
		Contract: contract,
		Account:  account,
	}
}

func (r *VaultV2AccountRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// VaultV2IDRequest is the input of the Vault V2 cap and allocation getters for risk id ID on Contract.
type VaultV2IDRequest struct {
	Contract *types.Address
	ID       *types.Hash
}

func NewVaultV2IDRequest(contract *types.Address, id *types.Hash) *VaultV2IDRequest {
	return &VaultV2IDRequest{
		Contract: contract,
		ID:       id,
	}
}

func (r *VaultV2IDRequest) Validate() error {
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

// VaultV2IndexRequest is adapters(index)'s input on Contract.
type VaultV2IndexRequest struct {
	Contract *types.Address
	Index    *big.Int
}

func NewVaultV2IndexRequest(contract *types.Address, index *big.Int) *VaultV2IndexRequest {
	return &VaultV2IndexRequest{
		Contract: contract,
		Index:    index,
	}
}

func (r *VaultV2IndexRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Index, 256) {
		return fmt.Errorf("%w: index %v is nil or not a uint256", bind.ErrInvalidRequest, r.Index)
	}

	return nil
}

// VaultV2AdapterRequest is forceDeallocatePenalty(adapter)'s input on Contract.
type VaultV2AdapterRequest struct {
	Contract *types.Address
	Adapter  *types.Address
}

func NewVaultV2AdapterRequest(contract *types.Address, adapter *types.Address) *VaultV2AdapterRequest {
	return &VaultV2AdapterRequest{
		Contract: contract,
		Adapter:  adapter,
	}
}

func (r *VaultV2AdapterRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Adapter == nil {
		return fmt.Errorf("%w: adapter is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// VaultV2SelectorRequest is the input of the Vault V2 timelock getters for the curator function Selector on Contract.
type VaultV2SelectorRequest struct {
	Contract *types.Address
	Selector abi.Selector
}

func NewVaultV2SelectorRequest(contract *types.Address, selector abi.Selector) *VaultV2SelectorRequest {
	return &VaultV2SelectorRequest{
		Contract: contract,
		Selector: selector,
	}
}

func (r *VaultV2SelectorRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// VaultV2DataRequest is executableAt(data)'s input on Contract, where Data is a submitted curator call.
type VaultV2DataRequest struct {
	Contract *types.Address
	Data     []byte
}

func NewVaultV2DataRequest(contract *types.Address, data []byte) *VaultV2DataRequest {
	return &VaultV2DataRequest{
		Contract: contract,
		Data:     data,
	}
}

func (r *VaultV2DataRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// IsVaultV2Request is isVaultV2(account)'s input on Contract, a VaultV2Factory.
type IsVaultV2Request struct {
	Contract *types.Address
	Account  *types.Address
}

func NewIsVaultV2Request(contract *types.Address, account *types.Address) *IsVaultV2Request {
	return &IsVaultV2Request{
		Contract: contract,
		Account:  account,
	}
}

func (r *IsVaultV2Request) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ForceDeallocateRequest is forceDeallocate(adapter, data, assets, onBehalf)'s input on Contract: it moves Assets from Adapter's position Data back to idle and burns the penalty from OnBehalf's shares, paying nothing out, so follow it with withdraw or redeem in the same transaction.
type ForceDeallocateRequest struct {
	Contract *types.Address
	Adapter  *types.Address
	Data     []byte
	Assets   *big.Int
	OnBehalf *types.Address
}

func NewForceDeallocateRequest(contract, adapter *types.Address, data []byte, assets *big.Int, onBehalf *types.Address) *ForceDeallocateRequest {
	return &ForceDeallocateRequest{
		Contract: contract,
		Adapter:  adapter,
		Data:     data,
		Assets:   assets,
		OnBehalf: onBehalf,
	}
}

func (r *ForceDeallocateRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Adapter == nil {
		return fmt.Errorf("%w: adapter is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Assets, 256) {
		return fmt.Errorf("%w: assets %v is nil or not a uint256", bind.ErrInvalidRequest, r.Assets)
	}

	if r.OnBehalf == nil || r.OnBehalf.IsZero() {
		return fmt.Errorf("%w: onBehalf is nil or the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// VaultV2MulticallRequest is multicall(calls)'s input on Contract, where each call runs on the vault as the caller, so forceDeallocate followed by withdraw exits in one transaction.
type VaultV2MulticallRequest struct {
	Contract *types.Address
	Calls    [][]byte
}

func NewVaultV2MulticallRequest(contract *types.Address, calls [][]byte) *VaultV2MulticallRequest {
	return &VaultV2MulticallRequest{
		Contract: contract,
		Calls:    calls,
	}
}

func (r *VaultV2MulticallRequest) Validate() error {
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

// AccruedInterest is accrueInterestView's result: total assets after accruing up to the call's block, and the fee shares the accrual would mint.
type AccruedInterest struct {
	NewTotalAssets       *big.Int
	PerformanceFeeShares *big.Int
	ManagementFeeShares  *big.Int
}

func NewAccruedInterest(newTotalAssets, performanceFeeShares, managementFeeShares *big.Int) *AccruedInterest {
	return &AccruedInterest{
		NewTotalAssets:       newTotalAssets,
		PerformanceFeeShares: performanceFeeShares,
		ManagementFeeShares:  managementFeeShares,
	}
}

// ForceDeallocateEvent mirrors ForceDeallocate(sender, adapter, assets, onBehalf, ids, penaltyAssets), where the penalty is burned from OnBehalf as shares worth PenaltyAssets.
type ForceDeallocateEvent struct {
	Contract      *types.Address
	Sender        *types.Address
	Adapter       *types.Address
	Assets        *big.Int
	OnBehalf      *types.Address
	IDs           []types.Hash
	PenaltyAssets *big.Int
}

func NewForceDeallocateEvent(contract, sender, adapter *types.Address, assets *big.Int, onBehalf *types.Address, ids []types.Hash, penaltyAssets *big.Int) *ForceDeallocateEvent {
	return &ForceDeallocateEvent{
		Contract:      contract,
		Sender:        sender,
		Adapter:       adapter,
		Assets:        assets,
		OnBehalf:      onBehalf,
		IDs:           ids,
		PenaltyAssets: penaltyAssets,
	}
}

// AccrueInterestEvent mirrors AccrueInterest(previousTotalAssets, newTotalAssets, performanceFeeShares, managementFeeShares), emitted on the first accrual of each transaction.
type AccrueInterestEvent struct {
	Contract             *types.Address
	PreviousTotalAssets  *big.Int
	NewTotalAssets       *big.Int
	PerformanceFeeShares *big.Int
	ManagementFeeShares  *big.Int
}

func NewAccrueInterestEvent(contract *types.Address, previousTotalAssets, newTotalAssets, performanceFeeShares, managementFeeShares *big.Int) *AccrueInterestEvent {
	return &AccrueInterestEvent{
		Contract:             contract,
		PreviousTotalAssets:  previousTotalAssets,
		NewTotalAssets:       newTotalAssets,
		PerformanceFeeShares: performanceFeeShares,
		ManagementFeeShares:  managementFeeShares,
	}
}
