package merkl

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IDistributorWriter = (*DistributorWriter)(nil)

// IDistributorWriter sends the Distributor calls of reward claimers; disputes, tree updates and the governance setters are left out.
type IDistributorWriter interface {
	Claim(ctx context.Context, opts *bind.TransactOptions, req *ClaimRequest) (core.Transaction, error)
	ClaimWithRecipient(ctx context.Context, opts *bind.TransactOptions, req *ClaimWithRecipientRequest) (core.Transaction, error)
	ToggleOperator(ctx context.Context, opts *bind.TransactOptions, req *OperatorRequest) (core.Transaction, error)
	SetClaimRecipient(ctx context.Context, opts *bind.TransactOptions, req *SetClaimRecipientRequest) (core.Transaction, error)
}

// DistributorWriter signs and sends Distributor transactions over a Client.
type DistributorWriter struct {
	c rpc.Client
}

func NewDistributorWriter(c rpc.Client) *DistributorWriter {
	return &DistributorWriter{
		c: c,
	}
}

// Claim sends claim, paying each leaf's unclaimed part to its stored claim recipient or else its user.
func (w *DistributorWriter) Claim(ctx context.Context, opts *bind.TransactOptions, req *ClaimRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("merkl: claim: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("merkl: claim: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaim(req.Leaves)
	if err != nil {
		return nil, fmt.Errorf("merkl: claim: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("merkl: claim: %w", MapRevertError(err))
	}

	return signed, nil
}

// ClaimWithRecipient sends claimWithRecipient, paying the sender's own leaves to their non-zero Recipient and calling its onClaim when Data is set.
func (w *DistributorWriter) ClaimWithRecipient(ctx context.Context, opts *bind.TransactOptions, req *ClaimWithRecipientRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("merkl: claimWithRecipient: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("merkl: claimWithRecipient: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimWithRecipient(req.Leaves)
	if err != nil {
		return nil, fmt.Errorf("merkl: claimWithRecipient: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("merkl: claimWithRecipient: %w", MapRevertError(err))
	}

	return signed, nil
}

// ToggleOperator sends toggleOperator, flipping whether req.Operator may claim for req.User, the sender.
func (w *DistributorWriter) ToggleOperator(ctx context.Context, opts *bind.TransactOptions, req *OperatorRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("merkl: toggleOperator: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("merkl: toggleOperator: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeToggleOperator(req.User, req.Operator)
	if err != nil {
		return nil, fmt.Errorf("merkl: toggleOperator: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("merkl: toggleOperator: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetClaimRecipient sends setClaimRecipient, routing the sender's claims of req.Token to req.Recipient.
func (w *DistributorWriter) SetClaimRecipient(ctx context.Context, opts *bind.TransactOptions, req *SetClaimRecipientRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("merkl: setClaimRecipient: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("merkl: setClaimRecipient: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetClaimRecipient(req.Recipient, req.Token)
	if err != nil {
		return nil, fmt.Errorf("merkl: setClaimRecipient: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("merkl: setClaimRecipient: %w", MapRevertError(err))
	}

	return signed, nil
}
