package ethrenewerv1

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/ethregistrar"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IETHRenewerV1Reader = (*ETHRenewerV1Reader)(nil)

// IETHRenewerV1Reader is the read surface of IETHRenewerV1.
type IETHRenewerV1Reader interface {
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
}

// ETHRenewerV1Reader implements IETHRenewerV1Reader over a Client.
type ETHRenewerV1Reader struct {
	c rpc.Client
}

// NewETHRenewerV1Reader returns an ETHRenewerV1Reader calling contracts via c.
func NewETHRenewerV1Reader(c rpc.Client) *ETHRenewerV1Reader {
	return &ETHRenewerV1Reader{
		c: c,
	}
}

// IsRenewable reports whether req.Label is a premigrated reservation, or was one and is still in its v2 grace period.
func (r *ETHRenewerV1Reader) IsRenewable(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.LabelRequest) (bool, error) {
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
func (r *ETHRenewerV1Reader) GetRemainingGracePeriod(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.LabelRequest) (uint64, error) {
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
func (r *ETHRenewerV1Reader) GetRenewPrice(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.PriceRequest) (*big.Int, error) {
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
func (r *ETHRenewerV1Reader) GracePeriod(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (uint64, error) {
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
func (r *ETHRenewerV1Reader) MinRenewDuration(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (uint64, error) {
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
func (r *ETHRenewerV1Reader) ETHRegistry(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (*types.Address, error) {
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
func (r *ETHRenewerV1Reader) Beneficiary(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (*types.Address, error) {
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
func (r *ETHRenewerV1Reader) RentPriceOracle(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (*types.Address, error) {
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
func (r *ETHRenewerV1Reader) NameWrapper(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (*types.Address, error) {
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
func (r *ETHRenewerV1Reader) BaseRegistrar(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (*types.Address, error) {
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
func (r *ETHRenewerV1Reader) WrappedController(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethrenewerv1: wrappedController: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWrappedController())
	if err != nil {
		return nil, fmt.Errorf("ethrenewerv1: wrappedController: %w", MapRevertError(err))
	}

	return ethregistrar.DecodeAddress(raw)
}

// CallRenew simulates Renew with eth_call from opts.From, which should be the payer.
func (r *ETHRenewerV1Reader) CallRenew(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.RenewRequest) error {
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

// CallRenewBatch simulates RenewBatch with eth_call from opts.From, which should be the payer.
func (r *ETHRenewerV1Reader) CallRenewBatch(ctx context.Context, opts *bind.CallOptions, req *ethregistrar.RenewBatchRequest) error {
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
func (r *ETHRenewerV1Reader) CallSyncWrapper(ctx context.Context, opts *bind.CallOptions, req *SyncWrapperRequest) error {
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
