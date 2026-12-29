package morpho

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
)

var _ IVaultV2Reader = (*VaultV2Reader)(nil)

// IVaultV2Reader is the Vault V2 read surface beyond ERC-4626 and ERC-2612, plus eth_call simulations of deposit, mint, withdraw, redeem and forceDeallocate.
type IVaultV2Reader interface {
	GetVirtualShares(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*big.Int, error)
	GetOwner(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*types.Address, error)
	GetCurator(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*types.Address, error)
	GetReceiveSharesGate(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*types.Address, error)
	GetSendSharesGate(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*types.Address, error)
	GetReceiveAssetsGate(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*types.Address, error)
	GetSendAssetsGate(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*types.Address, error)
	GetAdapterRegistry(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*types.Address, error)
	GetFirstTotalAssets(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*big.Int, error)
	GetStoredTotalAssets(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*big.Int, error)
	GetLastUpdate(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (uint64, error)
	GetMaxRate(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (uint64, error)
	GetAdaptersLength(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*big.Int, error)
	GetLiquidityAdapter(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*types.Address, error)
	GetLiquidityData(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) ([]byte, error)
	GetPerformanceFee(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*big.Int, error)
	GetPerformanceFeeRecipient(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*types.Address, error)
	GetManagementFee(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*big.Int, error)
	GetManagementFeeRecipient(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*types.Address, error)
	IsSentinel(ctx context.Context, opts *bind.CallOptions, req *VaultV2AccountRequest) (bool, error)
	IsAllocator(ctx context.Context, opts *bind.CallOptions, req *VaultV2AccountRequest) (bool, error)
	IsAdapter(ctx context.Context, opts *bind.CallOptions, req *VaultV2AccountRequest) (bool, error)
	CanSendShares(ctx context.Context, opts *bind.CallOptions, req *VaultV2AccountRequest) (bool, error)
	CanReceiveShares(ctx context.Context, opts *bind.CallOptions, req *VaultV2AccountRequest) (bool, error)
	CanSendAssets(ctx context.Context, opts *bind.CallOptions, req *VaultV2AccountRequest) (bool, error)
	CanReceiveAssets(ctx context.Context, opts *bind.CallOptions, req *VaultV2AccountRequest) (bool, error)
	GetAllocation(ctx context.Context, opts *bind.CallOptions, req *VaultV2IDRequest) (*big.Int, error)
	GetAbsoluteCap(ctx context.Context, opts *bind.CallOptions, req *VaultV2IDRequest) (*big.Int, error)
	GetRelativeCap(ctx context.Context, opts *bind.CallOptions, req *VaultV2IDRequest) (*big.Int, error)
	GetAdapter(ctx context.Context, opts *bind.CallOptions, req *VaultV2IndexRequest) (*types.Address, error)
	GetForceDeallocatePenalty(ctx context.Context, opts *bind.CallOptions, req *VaultV2AdapterRequest) (*big.Int, error)
	GetTimelock(ctx context.Context, opts *bind.CallOptions, req *VaultV2SelectorRequest) (*big.Int, error)
	IsAbdicated(ctx context.Context, opts *bind.CallOptions, req *VaultV2SelectorRequest) (bool, error)
	GetExecutableAt(ctx context.Context, opts *bind.CallOptions, req *VaultV2DataRequest) (*big.Int, error)
	GetAccrueInterestView(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*AccruedInterest, error)
	GetAdapterRealAssets(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*big.Int, error)
	IsVaultV2(ctx context.Context, opts *bind.CallOptions, req *IsVaultV2Request) (bool, error)
	CallDeposit(ctx context.Context, opts *bind.CallOptions, req *erc4626.DepositRequest) (*big.Int, error)
	CallMint(ctx context.Context, opts *bind.CallOptions, req *erc4626.MintRequest) (*big.Int, error)
	CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *erc4626.WithdrawRequest) (*big.Int, error)
	CallRedeem(ctx context.Context, opts *bind.CallOptions, req *erc4626.RedeemRequest) (*big.Int, error)
	CallForceDeallocate(ctx context.Context, opts *bind.CallOptions, req *ForceDeallocateRequest) (*big.Int, error)
}

// VaultV2Reader reads a Morpho Vault V2 over a Client.
type VaultV2Reader struct {
	c rpc.Client
}

func NewVaultV2Reader(c rpc.Client) *VaultV2Reader {
	return &VaultV2Reader{
		c: c,
	}
}

// GetVirtualShares returns the virtual shares, 10^max(18 - asset decimals, 0), added to the supply in share conversions.
func (r *VaultV2Reader) GetVirtualShares(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: virtualShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVaultV2VirtualShares())
	if err != nil {
		return nil, fmt.Errorf("morpho: virtualShares: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2VirtualShares(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: virtualShares: %w", err)
	}

	return out, nil
}

// GetOwner returns the owner, who sets the curator and sentinels.
func (r *VaultV2Reader) GetOwner(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: owner: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVaultV2Owner())
	if err != nil {
		return nil, fmt.Errorf("morpho: owner: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2Owner(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: owner: %w", err)
	}

	return out, nil
}

// GetCurator returns the curator, who submits timelocked adapter, cap, fee and gate changes.
func (r *VaultV2Reader) GetCurator(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: curator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVaultV2Curator())
	if err != nil {
		return nil, fmt.Errorf("morpho: curator: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2Curator(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: curator: %w", err)
	}

	return out, nil
}

// GetReceiveSharesGate returns the gate CanReceiveShares asks, or zero for none.
func (r *VaultV2Reader) GetReceiveSharesGate(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: receiveSharesGate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVaultV2ReceiveSharesGate())
	if err != nil {
		return nil, fmt.Errorf("morpho: receiveSharesGate: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2ReceiveSharesGate(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: receiveSharesGate: %w", err)
	}

	return out, nil
}

// GetSendSharesGate returns the gate CanSendShares asks, or zero for none.
func (r *VaultV2Reader) GetSendSharesGate(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: sendSharesGate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVaultV2SendSharesGate())
	if err != nil {
		return nil, fmt.Errorf("morpho: sendSharesGate: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2SendSharesGate(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: sendSharesGate: %w", err)
	}

	return out, nil
}

// GetReceiveAssetsGate returns the gate CanReceiveAssets asks, or zero for none.
func (r *VaultV2Reader) GetReceiveAssetsGate(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: receiveAssetsGate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVaultV2ReceiveAssetsGate())
	if err != nil {
		return nil, fmt.Errorf("morpho: receiveAssetsGate: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2ReceiveAssetsGate(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: receiveAssetsGate: %w", err)
	}

	return out, nil
}

// GetSendAssetsGate returns the gate CanSendAssets asks, or zero for none.
func (r *VaultV2Reader) GetSendAssetsGate(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: sendAssetsGate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVaultV2SendAssetsGate())
	if err != nil {
		return nil, fmt.Errorf("morpho: sendAssetsGate: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2SendAssetsGate(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: sendAssetsGate: %w", err)
	}

	return out, nil
}

// GetAdapterRegistry returns the registry new adapters must be in, or zero for none.
func (r *VaultV2Reader) GetAdapterRegistry(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: adapterRegistry: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVaultV2AdapterRegistry())
	if err != nil {
		return nil, fmt.Errorf("morpho: adapterRegistry: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2AdapterRegistry(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: adapterRegistry: %w", err)
	}

	return out, nil
}

// GetFirstTotalAssets returns the total assets cached by the first interest accrual of the current transaction, which reads 0 in an eth_call.
func (r *VaultV2Reader) GetFirstTotalAssets(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: firstTotalAssets: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVaultV2FirstTotalAssets())
	if err != nil {
		return nil, fmt.Errorf("morpho: firstTotalAssets: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2FirstTotalAssets(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: firstTotalAssets: %w", err)
	}

	return out, nil
}

// GetStoredTotalAssets returns _totalAssets, the total assets as of LastUpdate before accruing; totalAssets adds the interest since.
func (r *VaultV2Reader) GetStoredTotalAssets(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: _totalAssets: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVaultV2StoredTotalAssets())
	if err != nil {
		return nil, fmt.Errorf("morpho: _totalAssets: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2StoredTotalAssets(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: _totalAssets: %w", err)
	}

	return out, nil
}

// GetLastUpdate returns the timestamp of the last interest accrual.
func (r *VaultV2Reader) GetLastUpdate(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("morpho: lastUpdate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVaultV2LastUpdate())
	if err != nil {
		return 0, fmt.Errorf("morpho: lastUpdate: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2LastUpdate(data)
	if err != nil {
		return 0, fmt.Errorf("morpho: lastUpdate: %w", err)
	}

	return out, nil
}

// GetMaxRate returns the cap on recognized growth per second in WAD, so a jump in adapter assets is recognized over time.
func (r *VaultV2Reader) GetMaxRate(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("morpho: maxRate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVaultV2MaxRate())
	if err != nil {
		return 0, fmt.Errorf("morpho: maxRate: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2MaxRate(data)
	if err != nil {
		return 0, fmt.Errorf("morpho: maxRate: %w", err)
	}

	return out, nil
}

// GetAdaptersLength returns the number of adapters.
func (r *VaultV2Reader) GetAdaptersLength(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: adaptersLength: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVaultV2AdaptersLength())
	if err != nil {
		return nil, fmt.Errorf("morpho: adaptersLength: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2AdaptersLength(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: adaptersLength: %w", err)
	}

	return out, nil
}

// GetLiquidityAdapter returns the adapter deposits are allocated to and withdrawals beyond idle assets pull from, or zero for none.
func (r *VaultV2Reader) GetLiquidityAdapter(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: liquidityAdapter: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVaultV2LiquidityAdapter())
	if err != nil {
		return nil, fmt.Errorf("morpho: liquidityAdapter: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2LiquidityAdapter(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: liquidityAdapter: %w", err)
	}

	return out, nil
}

// GetLiquidityData returns the data passed to the liquidity adapter, such as the market it uses.
func (r *VaultV2Reader) GetLiquidityData(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: liquidityData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVaultV2LiquidityData())
	if err != nil {
		return nil, fmt.Errorf("morpho: liquidityData: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2LiquidityData(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: liquidityData: %w", err)
	}

	return out, nil
}

// GetPerformanceFee returns the performance fee in WAD on recognized interest.
func (r *VaultV2Reader) GetPerformanceFee(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: performanceFee: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVaultV2PerformanceFee())
	if err != nil {
		return nil, fmt.Errorf("morpho: performanceFee: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2PerformanceFee(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: performanceFee: %w", err)
	}

	return out, nil
}

// GetPerformanceFeeRecipient returns the account the performance fee shares are minted to.
func (r *VaultV2Reader) GetPerformanceFeeRecipient(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: performanceFeeRecipient: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVaultV2PerformanceFeeRecipient())
	if err != nil {
		return nil, fmt.Errorf("morpho: performanceFeeRecipient: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2PerformanceFeeRecipient(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: performanceFeeRecipient: %w", err)
	}

	return out, nil
}

// GetManagementFee returns the management fee in WAD per second of total assets.
func (r *VaultV2Reader) GetManagementFee(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: managementFee: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVaultV2ManagementFee())
	if err != nil {
		return nil, fmt.Errorf("morpho: managementFee: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2ManagementFee(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: managementFee: %w", err)
	}

	return out, nil
}

// GetManagementFeeRecipient returns the account the management fee shares are minted to.
func (r *VaultV2Reader) GetManagementFeeRecipient(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: managementFeeRecipient: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVaultV2ManagementFeeRecipient())
	if err != nil {
		return nil, fmt.Errorf("morpho: managementFeeRecipient: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2ManagementFeeRecipient(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: managementFeeRecipient: %w", err)
	}

	return out, nil
}

// IsSentinel returns whether req.Account is a sentinel.
func (r *VaultV2Reader) IsSentinel(ctx context.Context, opts *bind.CallOptions, req *VaultV2AccountRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("morpho: isSentinel: %w", err)
	}

	calldata, err := EncodeVaultV2IsSentinel(req.Account)
	if err != nil {
		return false, fmt.Errorf("morpho: isSentinel: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("morpho: isSentinel: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2IsSentinel(data)
	if err != nil {
		return false, fmt.Errorf("morpho: isSentinel: %w", err)
	}

	return out, nil
}

// IsAllocator returns whether req.Account is an allocator.
func (r *VaultV2Reader) IsAllocator(ctx context.Context, opts *bind.CallOptions, req *VaultV2AccountRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("morpho: isAllocator: %w", err)
	}

	calldata, err := EncodeVaultV2IsAllocator(req.Account)
	if err != nil {
		return false, fmt.Errorf("morpho: isAllocator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("morpho: isAllocator: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2IsAllocator(data)
	if err != nil {
		return false, fmt.Errorf("morpho: isAllocator: %w", err)
	}

	return out, nil
}

// IsAdapter returns whether req.Account is one of the vault's adapters.
func (r *VaultV2Reader) IsAdapter(ctx context.Context, opts *bind.CallOptions, req *VaultV2AccountRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("morpho: isAdapter: %w", err)
	}

	calldata, err := EncodeVaultV2IsAdapter(req.Account)
	if err != nil {
		return false, fmt.Errorf("morpho: isAdapter: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("morpho: isAdapter: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2IsAdapter(data)
	if err != nil {
		return false, fmt.Errorf("morpho: isAdapter: %w", err)
	}

	return out, nil
}

// CanSendShares returns whether req.Account passes the send-shares gate, which withdraw, redeem and transfers check for the share owner.
func (r *VaultV2Reader) CanSendShares(ctx context.Context, opts *bind.CallOptions, req *VaultV2AccountRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("morpho: canSendShares: %w", err)
	}

	calldata, err := EncodeVaultV2CanSendShares(req.Account)
	if err != nil {
		return false, fmt.Errorf("morpho: canSendShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("morpho: canSendShares: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2CanSendShares(data)
	if err != nil {
		return false, fmt.Errorf("morpho: canSendShares: %w", err)
	}

	return out, nil
}

// CanReceiveShares returns whether req.Account passes the receive-shares gate, which deposit, mint and transfers check for the receiver.
func (r *VaultV2Reader) CanReceiveShares(ctx context.Context, opts *bind.CallOptions, req *VaultV2AccountRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("morpho: canReceiveShares: %w", err)
	}

	calldata, err := EncodeVaultV2CanReceiveShares(req.Account)
	if err != nil {
		return false, fmt.Errorf("morpho: canReceiveShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("morpho: canReceiveShares: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2CanReceiveShares(data)
	if err != nil {
		return false, fmt.Errorf("morpho: canReceiveShares: %w", err)
	}

	return out, nil
}

// CanSendAssets returns whether req.Account passes the send-assets gate, which deposit and mint check for the caller.
func (r *VaultV2Reader) CanSendAssets(ctx context.Context, opts *bind.CallOptions, req *VaultV2AccountRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("morpho: canSendAssets: %w", err)
	}

	calldata, err := EncodeVaultV2CanSendAssets(req.Account)
	if err != nil {
		return false, fmt.Errorf("morpho: canSendAssets: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("morpho: canSendAssets: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2CanSendAssets(data)
	if err != nil {
		return false, fmt.Errorf("morpho: canSendAssets: %w", err)
	}

	return out, nil
}

// CanReceiveAssets returns whether req.Account passes the receive-assets gate, which withdraw and redeem check for the receiver.
func (r *VaultV2Reader) CanReceiveAssets(ctx context.Context, opts *bind.CallOptions, req *VaultV2AccountRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("morpho: canReceiveAssets: %w", err)
	}

	calldata, err := EncodeVaultV2CanReceiveAssets(req.Account)
	if err != nil {
		return false, fmt.Errorf("morpho: canReceiveAssets: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("morpho: canReceiveAssets: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2CanReceiveAssets(data)
	if err != nil {
		return false, fmt.Errorf("morpho: canReceiveAssets: %w", err)
	}

	return out, nil
}

// GetAllocation returns the assets allocated under risk id req.ID.
func (r *VaultV2Reader) GetAllocation(ctx context.Context, opts *bind.CallOptions, req *VaultV2IDRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: allocation: %w", err)
	}

	calldata, err := EncodeVaultV2Allocation(req.ID)
	if err != nil {
		return nil, fmt.Errorf("morpho: allocation: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: allocation: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2Allocation(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: allocation: %w", err)
	}

	return out, nil
}

// GetAbsoluteCap returns the absolute cap of risk id req.ID in assets.
func (r *VaultV2Reader) GetAbsoluteCap(ctx context.Context, opts *bind.CallOptions, req *VaultV2IDRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: absoluteCap: %w", err)
	}

	calldata, err := EncodeVaultV2AbsoluteCap(req.ID)
	if err != nil {
		return nil, fmt.Errorf("morpho: absoluteCap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: absoluteCap: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2AbsoluteCap(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: absoluteCap: %w", err)
	}

	return out, nil
}

// GetRelativeCap returns the relative cap of risk id req.ID in WAD of first total assets, where 1e18 means no relative cap.
func (r *VaultV2Reader) GetRelativeCap(ctx context.Context, opts *bind.CallOptions, req *VaultV2IDRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: relativeCap: %w", err)
	}

	calldata, err := EncodeVaultV2RelativeCap(req.ID)
	if err != nil {
		return nil, fmt.Errorf("morpho: relativeCap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: relativeCap: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2RelativeCap(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: relativeCap: %w", err)
	}

	return out, nil
}

// GetAdapter returns the adapter at req.Index, below GetAdaptersLength.
func (r *VaultV2Reader) GetAdapter(ctx context.Context, opts *bind.CallOptions, req *VaultV2IndexRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: adapters: %w", err)
	}

	calldata, err := EncodeVaultV2Adapter(req.Index)
	if err != nil {
		return nil, fmt.Errorf("morpho: adapters: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: adapters: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2Adapter(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: adapters: %w", err)
	}

	return out, nil
}

// GetForceDeallocatePenalty returns the forceDeallocate penalty of req.Adapter in WAD of the deallocated assets, at most 2%.
func (r *VaultV2Reader) GetForceDeallocatePenalty(ctx context.Context, opts *bind.CallOptions, req *VaultV2AdapterRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: forceDeallocatePenalty: %w", err)
	}

	calldata, err := EncodeVaultV2ForceDeallocatePenalty(req.Adapter)
	if err != nil {
		return nil, fmt.Errorf("morpho: forceDeallocatePenalty: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: forceDeallocatePenalty: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2ForceDeallocatePenalty(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: forceDeallocatePenalty: %w", err)
	}

	return out, nil
}

// GetTimelock returns the timelock in seconds of the curator function req.Selector.
func (r *VaultV2Reader) GetTimelock(ctx context.Context, opts *bind.CallOptions, req *VaultV2SelectorRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: timelock: %w", err)
	}

	calldata, err := EncodeVaultV2Timelock(req.Selector)
	if err != nil {
		return nil, fmt.Errorf("morpho: timelock: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: timelock: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2Timelock(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: timelock: %w", err)
	}

	return out, nil
}

// IsAbdicated returns whether the curator gave up the function req.Selector for good.
func (r *VaultV2Reader) IsAbdicated(ctx context.Context, opts *bind.CallOptions, req *VaultV2SelectorRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("morpho: abdicated: %w", err)
	}

	calldata, err := EncodeVaultV2IsAbdicated(req.Selector)
	if err != nil {
		return false, fmt.Errorf("morpho: abdicated: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("morpho: abdicated: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2IsAbdicated(data)
	if err != nil {
		return false, fmt.Errorf("morpho: abdicated: %w", err)
	}

	return out, nil
}

// GetExecutableAt returns when the submitted curator call req.Data can run, or 0 if it is not pending.
func (r *VaultV2Reader) GetExecutableAt(ctx context.Context, opts *bind.CallOptions, req *VaultV2DataRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: executableAt: %w", err)
	}

	calldata, err := EncodeVaultV2ExecutableAt(req.Data)
	if err != nil {
		return nil, fmt.Errorf("morpho: executableAt: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: executableAt: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2ExecutableAt(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: executableAt: %w", err)
	}

	return out, nil
}

// GetAccrueInterestView returns the total assets and fee shares accruing interest at the call's block would give, which previews and totalAssets build on.
func (r *VaultV2Reader) GetAccrueInterestView(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*AccruedInterest, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: accrueInterestView: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVaultV2AccrueInterestView())
	if err != nil {
		return nil, fmt.Errorf("morpho: accrueInterestView: %w", MapRevertError(err))
	}

	out, err := DecodeVaultV2AccrueInterestView(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: accrueInterestView: %w", err)
	}

	return out, nil
}

// GetAdapterRealAssets returns realAssets() of the adapter at req.Contract, the assets it reports to its vault.
func (r *VaultV2Reader) GetAdapterRealAssets(ctx context.Context, opts *bind.CallOptions, req *VaultV2Request) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: realAssets: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeAdapterRealAssets())
	if err != nil {
		return nil, fmt.Errorf("morpho: realAssets: %w", MapRevertError(err))
	}

	out, err := DecodeAdapterRealAssets(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: realAssets: %w", err)
	}

	return out, nil
}

// IsVaultV2 reports whether the VaultV2Factory at req.Contract created req.Account, so a vault address can be checked before use.
func (r *VaultV2Reader) IsVaultV2(ctx context.Context, opts *bind.CallOptions, req *IsVaultV2Request) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("morpho: isVaultV2: %w", err)
	}

	calldata, err := EncodeIsVaultV2(req.Account)
	if err != nil {
		return false, fmt.Errorf("morpho: isVaultV2: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("morpho: isVaultV2: %w", MapRevertError(err))
	}

	out, err := DecodeIsVaultV2(data)
	if err != nil {
		return false, fmt.Errorf("morpho: isVaultV2: %w", err)
	}

	return out, nil
}

// CallDeposit simulates deposit on req.Contract from opts.From, which is required and pays the assets, returning the shares it would mint, gate checks included.
func (r *VaultV2Reader) CallDeposit(ctx context.Context, opts *bind.CallOptions, req *erc4626.DepositRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: callDeposit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("morpho: callDeposit: %w: opts.From is unset, and the vault would pull the assets from the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: callDeposit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeDeposit(req.Assets, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("morpho: callDeposit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: callDeposit: %w", mapVaultV2RevertError(err))
	}

	out, err := erc4626.DecodeDeposit(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: callDeposit: %w", err)
	}

	return out, nil
}

// CallMint simulates mint on req.Contract from opts.From, which is required and pays the assets, returning the assets it would pull.
func (r *VaultV2Reader) CallMint(ctx context.Context, opts *bind.CallOptions, req *erc4626.MintRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: callMint: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("morpho: callMint: %w: opts.From is unset, and the vault would pull the assets from the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: callMint: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeMint(req.Shares, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("morpho: callMint: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: callMint: %w", mapVaultV2RevertError(err))
	}

	out, err := erc4626.DecodeMint(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: callMint: %w", err)
	}

	return out, nil
}

// CallWithdraw simulates withdraw on req.Contract from opts.From, which is required and must be req.Owner or hold its allowance, returning the shares it would burn; it fails when idle assets and the liquidity adapter cannot cover req.Assets.
func (r *VaultV2Reader) CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *erc4626.WithdrawRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: callWithdraw: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("morpho: callWithdraw: %w: opts.From is unset, and the vault would spend the shares as the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: callWithdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeWithdraw(req.Assets, req.Receiver, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("morpho: callWithdraw: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: callWithdraw: %w", mapVaultV2RevertError(err))
	}

	out, err := erc4626.DecodeWithdraw(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: callWithdraw: %w", err)
	}

	return out, nil
}

// CallRedeem simulates redeem on req.Contract from opts.From, which is required and must be req.Owner or hold its allowance, returning the assets it would pay; it fails when idle assets and the liquidity adapter cannot cover them.
func (r *VaultV2Reader) CallRedeem(ctx context.Context, opts *bind.CallOptions, req *erc4626.RedeemRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: callRedeem: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("morpho: callRedeem: %w: opts.From is unset, and the vault would spend the shares as the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: callRedeem: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc4626.EncodeRedeem(req.Shares, req.Receiver, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("morpho: callRedeem: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: callRedeem: %w", mapVaultV2RevertError(err))
	}

	out, err := erc4626.DecodeRedeem(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: callRedeem: %w", err)
	}

	return out, nil
}

// CallForceDeallocate simulates forceDeallocate on req.Contract from opts.From, which is required and must be req.OnBehalf or hold its share allowance, returning the penalty shares it would burn.
func (r *VaultV2Reader) CallForceDeallocate(ctx context.Context, opts *bind.CallOptions, req *ForceDeallocateRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: callForceDeallocate: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("morpho: callForceDeallocate: %w: opts.From is unset, and the vault would burn the penalty as the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: callForceDeallocate: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeVaultV2ForceDeallocate(req.Adapter, req.Data, req.Assets, req.OnBehalf)
	if err != nil {
		return nil, fmt.Errorf("morpho: callForceDeallocate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("morpho: callForceDeallocate: %w", mapVaultV2RevertError(err))
	}

	out, err := DecodeVaultV2ForceDeallocate(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: callForceDeallocate: %w", err)
	}

	return out, nil
}
