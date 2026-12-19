package ethrenewerv1

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/ethregistrar"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IETHRenewerV1Writer = (*ETHRenewerV1Writer)(nil)

// IETHRenewerV1Writer is the write surface of IETHRenewerV1.
type IETHRenewerV1Writer interface {
	Renew(ctx context.Context, opts *bind.TransactOptions, req *ethregistrar.RenewRequest) (core.Transaction, error)
	RenewBatch(ctx context.Context, opts *bind.TransactOptions, req *ethregistrar.RenewBatchRequest) (core.Transaction, error)
	SyncWrapper(ctx context.Context, opts *bind.TransactOptions, req *SyncWrapperRequest) (core.Transaction, error)
	SetRentPriceOracle(ctx context.Context, opts *bind.TransactOptions, req *SetRentPriceOracleRequest) (core.Transaction, error)
	SetRegistrarResolver(ctx context.Context, opts *bind.TransactOptions, req *SetRegistrarResolverRequest) (core.Transaction, error)
	TransferRegistrarOwnership(ctx context.Context, opts *bind.TransactOptions, req *TransferRegistrarOwnershipRequest) (core.Transaction, error)
	RenounceOwnership(ctx context.Context, opts *bind.TransactOptions, req *ethregistrar.ContractRequest) (core.Transaction, error)
}

// ETHRenewerV1Writer implements IETHRenewerV1Writer over a Client.
type ETHRenewerV1Writer struct {
	c rpc.Client
}

// NewETHRenewerV1Writer returns an ETHRenewerV1Writer calling contracts via c.
func NewETHRenewerV1Writer(c rpc.Client) *ETHRenewerV1Writer {
	return &ETHRenewerV1Writer{
		c: c,
	}
}

// Renew extends req.RenewData.Label in v2 and v1, pulling the price from the sender in req.PaymentToken, so approve the renewer first.
func (w *ETHRenewerV1Writer) Renew(ctx context.Context, opts *bind.TransactOptions, req *ethregistrar.RenewRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethrenewerv1: renew: %w", err)
	}

	calldata, err := ethregistrar.EncodeRenew(req.RenewData, req.PaymentToken)
	if err != nil {
		return nil, fmt.Errorf("ethrenewerv1: renew: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("ethrenewerv1: renew: %w", MapRevertError(err))
	}

	return signed, nil
}

// RenewBatch renews every label in one payment, so approve the summed price first.
func (w *ETHRenewerV1Writer) RenewBatch(ctx context.Context, opts *bind.TransactOptions, req *ethregistrar.RenewBatchRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethrenewerv1: renewBatch: %w", err)
	}

	calldata, err := ethregistrar.EncodeRenewBatch(req.RenewData, req.PaymentToken)
	if err != nil {
		return nil, fmt.Errorf("ethrenewerv1: renewBatch: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("ethrenewerv1: renewBatch: %w", MapRevertError(err))
	}

	return signed, nil
}

// SyncWrapper copies each label's BaseRegistrar expiry to the NameWrapper, and anyone may call it.
func (w *ETHRenewerV1Writer) SyncWrapper(ctx context.Context, opts *bind.TransactOptions, req *SyncWrapperRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethrenewerv1: syncWrapper: %w", err)
	}

	calldata, err := EncodeSyncWrapper(req.Labels)
	if err != nil {
		return nil, fmt.Errorf("ethrenewerv1: syncWrapper: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("ethrenewerv1: syncWrapper: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetRentPriceOracle swaps the pricing oracle, and the sender must be the owner.
func (w *ETHRenewerV1Writer) SetRentPriceOracle(ctx context.Context, opts *bind.TransactOptions, req *SetRentPriceOracleRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethrenewerv1: setRentPriceOracle: %w", err)
	}

	calldata, err := EncodeSetRentPriceOracle(req.Oracle)
	if err != nil {
		return nil, fmt.Errorf("ethrenewerv1: setRentPriceOracle: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("ethrenewerv1: setRentPriceOracle: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetRegistrarResolver sets the v1 BaseRegistrar's .eth resolver, and the sender must be the owner.
func (w *ETHRenewerV1Writer) SetRegistrarResolver(ctx context.Context, opts *bind.TransactOptions, req *SetRegistrarResolverRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethrenewerv1: setRegistrarResolver: %w", err)
	}

	calldata, err := EncodeSetRegistrarResolver(req.Resolver)
	if err != nil {
		return nil, fmt.Errorf("ethrenewerv1: setRegistrarResolver: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("ethrenewerv1: setRegistrarResolver: %w", MapRevertError(err))
	}

	return signed, nil
}

// TransferRegistrarOwnership hands the v1 BaseRegistrar to req.NewOwner, where the sender must be the owner and the new owner non-zero.
func (w *ETHRenewerV1Writer) TransferRegistrarOwnership(ctx context.Context, opts *bind.TransactOptions, req *TransferRegistrarOwnershipRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethrenewerv1: transferRegistrarOwnership: %w", err)
	}

	calldata, err := EncodeTransferRegistrarOwnership(req.NewOwner)
	if err != nil {
		return nil, fmt.Errorf("ethrenewerv1: transferRegistrarOwnership: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("ethrenewerv1: transferRegistrarOwnership: %w", MapRevertError(err))
	}

	return signed, nil
}

// RenounceOwnership drops the owner for good, freezing the oracle and the v1 registrar.
func (w *ETHRenewerV1Writer) RenounceOwnership(ctx context.Context, opts *bind.TransactOptions, req *ethregistrar.ContractRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethrenewerv1: renounceOwnership: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, EncodeRenounceOwnership())
	if err != nil {
		return signed, fmt.Errorf("ethrenewerv1: renounceOwnership: %w", MapRevertError(err))
	}

	return signed, nil
}
