package vrf

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/chainlink/link"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ICoordinatorWriter = (*CoordinatorWriter)(nil)

// ICoordinatorWriter sends the subscription owner and consumer transactions of ICoordinator, funding LINK through the token's transferAndCall.
type ICoordinatorWriter interface {
	CreateSubscription(ctx context.Context, opts *bind.TransactOptions, req *CoordinatorRequest) (core.Transaction, error)
	FundSubscriptionWithNative(ctx context.Context, opts *bind.TransactOptions, req *FundSubscriptionWithNativeRequest) (core.Transaction, error)
	FundSubscriptionWithLink(ctx context.Context, opts *bind.TransactOptions, req *FundSubscriptionWithLinkRequest) (core.Transaction, error)
	AddConsumer(ctx context.Context, opts *bind.TransactOptions, req *ConsumerRequest) (core.Transaction, error)
	RemoveConsumer(ctx context.Context, opts *bind.TransactOptions, req *ConsumerRequest) (core.Transaction, error)
	CancelSubscription(ctx context.Context, opts *bind.TransactOptions, req *CancelSubscriptionRequest) (core.Transaction, error)
	RequestSubscriptionOwnerTransfer(ctx context.Context, opts *bind.TransactOptions, req *SubscriptionOwnerTransferRequest) (core.Transaction, error)
	AcceptSubscriptionOwnerTransfer(ctx context.Context, opts *bind.TransactOptions, req *SubscriptionRequest) (core.Transaction, error)
	RequestRandomWords(ctx context.Context, opts *bind.TransactOptions, req *RandomWordsRequest) (core.Transaction, error)
	Migrate(ctx context.Context, opts *bind.TransactOptions, req *MigrateRequest) (core.Transaction, error)
}

// CoordinatorWriter signs and sends VRF v2.5 coordinator transactions over a Client.
type CoordinatorWriter struct {
	c    rpc.Client
	link *link.LinkTokenWriter
}

func NewCoordinatorWriter(c rpc.Client) *CoordinatorWriter {
	return &CoordinatorWriter{
		c:    c,
		link: link.NewLinkTokenWriter(c),
	}
}

// CreateSubscription creates a subscription owned by opts.Signer, whose id is in the SubscriptionCreated log.
func (w *CoordinatorWriter) CreateSubscription(ctx context.Context, opts *bind.TransactOptions, req *CoordinatorRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: createSubscription: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("vrf: createSubscription: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, EncodeCreateSubscription())
	if err != nil {
		return signed, fmt.Errorf("vrf: createSubscription: %w", MapRevertError(err))
	}

	return signed, nil
}

// FundSubscriptionWithNative adds req.Amount of native sent as value to req.SubID's native balance, and opts.Value must be nil.
func (w *CoordinatorWriter) FundSubscriptionWithNative(ctx context.Context, opts *bind.TransactOptions, req *FundSubscriptionWithNativeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: fundSubscriptionWithNative: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("vrf: fundSubscriptionWithNative: %w: value must be nil, the call sends req.Amount", bind.ErrInvalidOptions)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.Amount
		txOpts = &o
	}

	calldata, err := EncodeFundSubscriptionWithNative(req.SubID)
	if err != nil {
		return nil, fmt.Errorf("vrf: fundSubscriptionWithNative: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("vrf: fundSubscriptionWithNative: %w", MapRevertError(err))
	}

	return signed, nil
}

// FundSubscriptionWithLink sends req.Amount LINK from opts.Signer to the coordinator with req.Token's transferAndCall, crediting req.SubID's LINK balance.
func (w *CoordinatorWriter) FundSubscriptionWithLink(ctx context.Context, opts *bind.TransactOptions, req *FundSubscriptionWithLinkRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: fundSubscriptionWithLink: %w", err)
	}

	data, err := EncodeSubscriptionFunding(req.SubID)
	if err != nil {
		return nil, fmt.Errorf("vrf: fundSubscriptionWithLink: %w", err)
	}

	signed, err := w.link.TransferAndCall(ctx, opts, link.NewTransferAndCallRequest(req.Token, req.Contract, req.Amount, data))
	if err != nil {
		return signed, fmt.Errorf("vrf: fundSubscriptionWithLink: %w", MapRevertError(err))
	}

	return signed, nil
}

// AddConsumer lets req.Consumer bill subscription req.SubID, a no-op when already added, and only the owner may call it.
func (w *CoordinatorWriter) AddConsumer(ctx context.Context, opts *bind.TransactOptions, req *ConsumerRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: addConsumer: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("vrf: addConsumer: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeAddConsumer(req.SubID, req.Consumer)
	if err != nil {
		return nil, fmt.Errorf("vrf: addConsumer: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("vrf: addConsumer: %w", MapRevertError(err))
	}

	return signed, nil
}

// RemoveConsumer stops req.Consumer billing req.SubID, reverting while any request of the subscription is pending.
func (w *CoordinatorWriter) RemoveConsumer(ctx context.Context, opts *bind.TransactOptions, req *ConsumerRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: removeConsumer: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("vrf: removeConsumer: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRemoveConsumer(req.SubID, req.Consumer)
	if err != nil {
		return nil, fmt.Errorf("vrf: removeConsumer: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("vrf: removeConsumer: %w", MapRevertError(err))
	}

	return signed, nil
}

// CancelSubscription deletes req.SubID and refunds its LINK and native to req.To, reverting while a request is pending.
func (w *CoordinatorWriter) CancelSubscription(ctx context.Context, opts *bind.TransactOptions, req *CancelSubscriptionRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: cancelSubscription: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("vrf: cancelSubscription: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeCancelSubscription(req.SubID, req.To)
	if err != nil {
		return nil, fmt.Errorf("vrf: cancelSubscription: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("vrf: cancelSubscription: %w", MapRevertError(err))
	}

	return signed, nil
}

// RequestSubscriptionOwnerTransfer proposes req.NewOwner for req.SubID, who takes over with AcceptSubscriptionOwnerTransfer.
func (w *CoordinatorWriter) RequestSubscriptionOwnerTransfer(ctx context.Context, opts *bind.TransactOptions, req *SubscriptionOwnerTransferRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: requestSubscriptionOwnerTransfer: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("vrf: requestSubscriptionOwnerTransfer: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRequestSubscriptionOwnerTransfer(req.SubID, req.NewOwner)
	if err != nil {
		return nil, fmt.Errorf("vrf: requestSubscriptionOwnerTransfer: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("vrf: requestSubscriptionOwnerTransfer: %w", MapRevertError(err))
	}

	return signed, nil
}

// AcceptSubscriptionOwnerTransfer makes opts.Signer, the proposed owner, the owner of req.SubID.
func (w *CoordinatorWriter) AcceptSubscriptionOwnerTransfer(ctx context.Context, opts *bind.TransactOptions, req *SubscriptionRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: acceptSubscriptionOwnerTransfer: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("vrf: acceptSubscriptionOwnerTransfer: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeAcceptSubscriptionOwnerTransfer(req.SubID)
	if err != nil {
		return nil, fmt.Errorf("vrf: acceptSubscriptionOwnerTransfer: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("vrf: acceptSubscriptionOwnerTransfer: %w", MapRevertError(err))
	}

	return signed, nil
}

// RequestRandomWords requests random words for opts.Signer, which must be a consumer of req.SubID and is called back with rawFulfillRandomWords.
// A signer without code makes every fulfillment revert, so the request stays pending and blocks removeConsumer and cancelSubscription.
func (w *CoordinatorWriter) RequestRandomWords(ctx context.Context, opts *bind.TransactOptions, req *RandomWordsRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: requestRandomWords: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("vrf: requestRandomWords: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRequestRandomWords(req.KeyHash, req.SubID, req.RequestConfirmations, req.CallbackGasLimit, req.NumWords, EncodeExtraArgsV1(req.NativePayment))
	if err != nil {
		return nil, fmt.Errorf("vrf: requestRandomWords: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("vrf: requestRandomWords: %w", MapRevertError(err))
	}

	return signed, nil
}

// Migrate moves req.SubID with its balances and consumers to req.NewCoordinator, which the owner must have registered.
func (w *CoordinatorWriter) Migrate(ctx context.Context, opts *bind.TransactOptions, req *MigrateRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: migrate: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("vrf: migrate: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeMigrate(req.SubID, req.NewCoordinator)
	if err != nil {
		return nil, fmt.Errorf("vrf: migrate: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("vrf: migrate: %w", MapRevertError(err))
	}

	return signed, nil
}
