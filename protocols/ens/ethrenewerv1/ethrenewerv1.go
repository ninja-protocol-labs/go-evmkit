// Package ethrenewerv1 is a client for ENS v2's ETHRenewerV1, the .eth renewer for premigrated v1 names that mirrors each renewal to the v1 BaseRegistrar and NameWrapper.
package ethrenewerv1

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/ethregistrar"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
)

// IETHRenewerV1 mirrors ETHRenewerV1: IETHRenewer and IRentPriceOracleProvider, shared with ethregistrar, plus the v1 sync and Ownable admin surface.
type IETHRenewerV1 interface {
	erc173.IERC173

	IsRenewable(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.LabelRequest) (bool, error)
	GetRemainingGracePeriod(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.LabelRequest) (uint64, error)
	GetRenewPrice(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.PriceRequest) (*big.Int, error)
	GracePeriod(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (uint64, error)
	MinRenewDuration(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (uint64, error)
	ETHRegistry(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (*types.Address, error)
	Beneficiary(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (*types.Address, error)
	RentPriceOracle(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (*types.Address, error)
	NameWrapper(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (*types.Address, error)
	BaseRegistrar(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (*types.Address, error)
	WrappedController(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (*types.Address, error)
	CallRenew(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.RenewRequest) error
	CallRenewBatch(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.RenewBatchRequest) error
	CallSyncWrapper(ctx context.Context, opts *bind.CallOptions, req *SyncWrapperRequest) error

	Renew(ctx context.Context, opts *bind.TransactOptions, req *ethregistrar.RenewRequest) (core.Transaction, *types.Hash, error)
	RenewBatch(ctx context.Context, opts *bind.TransactOptions, req *ethregistrar.RenewBatchRequest) (core.Transaction, *types.Hash, error)
	SyncWrapper(ctx context.Context, opts *bind.TransactOptions, req *SyncWrapperRequest) (core.Transaction, *types.Hash, error)
	SetRentPriceOracle(ctx context.Context, opts *bind.TransactOptions, req *SetRentPriceOracleRequest) (core.Transaction, *types.Hash, error)
	SetRegistrarResolver(ctx context.Context, opts *bind.TransactOptions, req *SetRegistrarResolverRequest) (core.Transaction, *types.Hash, error)
	TransferRegistrarOwnership(ctx context.Context, opts *bind.TransactOptions, req *TransferRegistrarOwnershipRequest) (core.Transaction, *types.Hash, error)
	RenounceOwnership(ctx context.Context, opts *bind.TransactOptions, req *ethregistrar.ContractRequest) (core.Transaction, *types.Hash, error)
}

var _ IETHRenewerV1 = (*ETHRenewerV1)(nil)

// ETHRenewerV1 calls any ETHRenewerV1 deployment over a Client; it holds no contract address.
type ETHRenewerV1 struct {
	*erc173.ERC173

	c rpc.Client
}

// New returns an ETHRenewerV1 calling deployments via cli.
func New(cli rpc.Client) *ETHRenewerV1 {
	return &ETHRenewerV1{
		ERC173: erc173.New(cli),
		c:      cli,
	}
}

// IsRenewable reports whether req.Label is a premigrated reservation, or was one and is still in its v2 grace period.
func (r *ETHRenewerV1) IsRenewable(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.LabelRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("ethrenewerv1: isRenewable: %w", err)
	}

	calldata, err := ethregistrar.EncodeIsRenewable(req.Label)
	if err != nil {
		return false, fmt.Errorf("ethrenewerv1: isRenewable: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("ethrenewerv1: isRenewable: %w", MapRevertError(err))
	}

	return ethregistrar.DecodeBool(raw)
}

// GetRemainingGracePeriod returns the seconds left in req.Label's v1 grace period, or 0 outside it.
func (r *ETHRenewerV1) GetRemainingGracePeriod(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.LabelRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("ethrenewerv1: getRemainingGracePeriod: %w", err)
	}

	calldata, err := ethregistrar.EncodeGetRemainingGracePeriod(req.Label)
	if err != nil {
		return 0, fmt.Errorf("ethrenewerv1: getRemainingGracePeriod: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("ethrenewerv1: getRemainingGracePeriod: %w", MapRevertError(err))
	}

	return ethregistrar.DecodeUint64(raw)
}

// GetRenewPrice quotes renewing req.Label for req.Duration in req.PaymentToken units.
func (r *ETHRenewerV1) GetRenewPrice(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.PriceRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethrenewerv1: getRenewPrice: %w", err)
	}

	calldata, err := ethregistrar.EncodeGetRenewPrice(req.Label, req.Duration, req.PaymentToken)
	if err != nil {
		return nil, fmt.Errorf("ethrenewerv1: getRenewPrice: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ethrenewerv1: getRenewPrice: %w", MapRevertError(err))
	}

	return ethregistrar.DecodeUint256(raw)
}

// GracePeriod returns the v1 bonus period plus the v2 grace period, in seconds.
func (r *ETHRenewerV1) GracePeriod(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("ethrenewerv1: gracePeriod: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, ethregistrar.EncodeGracePeriod())
	if err != nil {
		return 0, fmt.Errorf("ethrenewerv1: gracePeriod: %w", MapRevertError(err))
	}

	return ethregistrar.DecodeUint64(raw)
}

// MinRenewDuration returns the shortest renewal accepted, in seconds.
func (r *ETHRenewerV1) MinRenewDuration(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("ethrenewerv1: minRenewDuration: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, ethregistrar.EncodeMinRenewDuration())
	if err != nil {
		return 0, fmt.Errorf("ethrenewerv1: minRenewDuration: %w", MapRevertError(err))
	}

	return ethregistrar.DecodeUint64(raw)
}

// ETHRegistry returns the v2 .eth PermissionedRegistry the renewer extends expiries in.
func (r *ETHRenewerV1) ETHRegistry(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethrenewerv1: ethRegistry: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, ethregistrar.EncodeETHRegistry())
	if err != nil {
		return nil, fmt.Errorf("ethrenewerv1: ethRegistry: %w", MapRevertError(err))
	}

	return ethregistrar.DecodeAddress(raw)
}

// Beneficiary returns the address renewal payments are sent to.
func (r *ETHRenewerV1) Beneficiary(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethrenewerv1: beneficiary: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, ethregistrar.EncodeBeneficiary())
	if err != nil {
		return nil, fmt.Errorf("ethrenewerv1: beneficiary: %w", MapRevertError(err))
	}

	return ethregistrar.DecodeAddress(raw)
}

// RentPriceOracle returns the oracle that prices renewals.
func (r *ETHRenewerV1) RentPriceOracle(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethrenewerv1: rentPriceOracle: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, ethregistrar.EncodeRentPriceOracle())
	if err != nil {
		return nil, fmt.Errorf("ethrenewerv1: rentPriceOracle: %w", MapRevertError(err))
	}

	return ethregistrar.DecodeAddress(raw)
}

// NameWrapper returns the v1 NameWrapper whose expiries syncWrapper refreshes.
func (r *ETHRenewerV1) NameWrapper(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethrenewerv1: nameWrapper: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeNameWrapper())
	if err != nil {
		return nil, fmt.Errorf("ethrenewerv1: nameWrapper: %w", MapRevertError(err))
	}

	return ethregistrar.DecodeAddress(raw)
}

// BaseRegistrar returns the v1 BaseRegistrarImplementation the renewer owns and renews in.
func (r *ETHRenewerV1) BaseRegistrar(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethrenewerv1: baseRegistrar: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeBaseRegistrar())
	if err != nil {
		return nil, fmt.Errorf("ethrenewerv1: baseRegistrar: %w", MapRevertError(err))
	}

	return ethregistrar.DecodeAddress(raw)
}

// WrappedController returns the v1 ETHRegistrarController syncWrapper renews through for zero duration.
func (r *ETHRenewerV1) WrappedController(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethrenewerv1: wrappedController: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWrappedController())
	if err != nil {
		return nil, fmt.Errorf("ethrenewerv1: wrappedController: %w", MapRevertError(err))
	}

	return ethregistrar.DecodeAddress(raw)
}

// CallRenew simulates Renew with eth_call; set opts.From to the payer.
func (r *ETHRenewerV1) CallRenew(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.RenewRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("ethrenewerv1: callRenew: %w", err)
	}

	calldata, err := ethregistrar.EncodeRenew(req.RenewData, req.PaymentToken)
	if err != nil {
		return fmt.Errorf("ethrenewerv1: callRenew: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("ethrenewerv1: callRenew: %w", MapRevertError(err))
	}
	return nil
}

// CallRenewBatch simulates RenewBatch with eth_call; set opts.From to the payer.
func (r *ETHRenewerV1) CallRenewBatch(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.RenewBatchRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("ethrenewerv1: callRenewBatch: %w", err)
	}

	calldata, err := ethregistrar.EncodeRenewBatch(req.RenewData, req.PaymentToken)
	if err != nil {
		return fmt.Errorf("ethrenewerv1: callRenewBatch: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("ethrenewerv1: callRenewBatch: %w", MapRevertError(err))
	}
	return nil
}

// CallSyncWrapper simulates SyncWrapper with eth_call.
func (r *ETHRenewerV1) CallSyncWrapper(ctx context.Context, opts *bind.CallOptions, req *SyncWrapperRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("ethrenewerv1: callSyncWrapper: %w", err)
	}

	calldata, err := EncodeSyncWrapper(req.Labels)
	if err != nil {
		return fmt.Errorf("ethrenewerv1: callSyncWrapper: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("ethrenewerv1: callSyncWrapper: %w", MapRevertError(err))
	}
	return nil
}

// Renew extends req.RenewData.Label in v2 and v1, pulling the price from the sender in req.PaymentToken; approve the renewer first.
func (r *ETHRenewerV1) Renew(ctx context.Context, opts *bind.TransactOptions, req *ethregistrar.RenewRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("ethrenewerv1: renew: %w", err)
	}

	calldata, err := ethregistrar.EncodeRenew(req.RenewData, req.PaymentToken)
	if err != nil {
		return nil, nil, fmt.Errorf("ethrenewerv1: renew: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("ethrenewerv1: renew: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// RenewBatch renews every label in one payment; approve the summed price first.
func (r *ETHRenewerV1) RenewBatch(ctx context.Context, opts *bind.TransactOptions, req *ethregistrar.RenewBatchRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("ethrenewerv1: renewBatch: %w", err)
	}

	calldata, err := ethregistrar.EncodeRenewBatch(req.RenewData, req.PaymentToken)
	if err != nil {
		return nil, nil, fmt.Errorf("ethrenewerv1: renewBatch: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("ethrenewerv1: renewBatch: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SyncWrapper copies each label's BaseRegistrar expiry to the NameWrapper; anyone may call it.
func (r *ETHRenewerV1) SyncWrapper(ctx context.Context, opts *bind.TransactOptions, req *SyncWrapperRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("ethrenewerv1: syncWrapper: %w", err)
	}

	calldata, err := EncodeSyncWrapper(req.Labels)
	if err != nil {
		return nil, nil, fmt.Errorf("ethrenewerv1: syncWrapper: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("ethrenewerv1: syncWrapper: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetRentPriceOracle swaps the pricing oracle; the sender must be the owner.
func (r *ETHRenewerV1) SetRentPriceOracle(ctx context.Context, opts *bind.TransactOptions, req *SetRentPriceOracleRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("ethrenewerv1: setRentPriceOracle: %w", err)
	}

	calldata, err := EncodeSetRentPriceOracle(req.Oracle)
	if err != nil {
		return nil, nil, fmt.Errorf("ethrenewerv1: setRentPriceOracle: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("ethrenewerv1: setRentPriceOracle: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetRegistrarResolver sets the v1 BaseRegistrar's .eth resolver; the sender must be the owner.
func (r *ETHRenewerV1) SetRegistrarResolver(ctx context.Context, opts *bind.TransactOptions, req *SetRegistrarResolverRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("ethrenewerv1: setRegistrarResolver: %w", err)
	}

	calldata, err := EncodeSetRegistrarResolver(req.Resolver)
	if err != nil {
		return nil, nil, fmt.Errorf("ethrenewerv1: setRegistrarResolver: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("ethrenewerv1: setRegistrarResolver: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// TransferRegistrarOwnership hands the v1 BaseRegistrar to req.NewOwner; the sender must be the owner and the new owner non-zero.
func (r *ETHRenewerV1) TransferRegistrarOwnership(ctx context.Context, opts *bind.TransactOptions, req *TransferRegistrarOwnershipRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("ethrenewerv1: transferRegistrarOwnership: %w", err)
	}

	calldata, err := EncodeTransferRegistrarOwnership(req.NewOwner)
	if err != nil {
		return nil, nil, fmt.Errorf("ethrenewerv1: transferRegistrarOwnership: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("ethrenewerv1: transferRegistrarOwnership: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// RenounceOwnership drops the owner for good, freezing the oracle and the v1 registrar.
func (r *ETHRenewerV1) RenounceOwnership(ctx context.Context, opts *bind.TransactOptions, req *ethregistrar.ContractRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("ethrenewerv1: renounceOwnership: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, r.c, opts, req.Contract, EncodeRenounceOwnership())
	if err != nil {
		return signed, nil, fmt.Errorf("ethrenewerv1: renounceOwnership: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
