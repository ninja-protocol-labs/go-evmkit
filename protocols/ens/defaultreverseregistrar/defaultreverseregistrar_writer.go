package defaultreverseregistrar

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
)

var _ IDefaultReverseRegistrarWriter = (*DefaultReverseRegistrarWriter)(nil)

// IDefaultReverseRegistrarWriter is the write surface of IDefaultReverseRegistrar.
type IDefaultReverseRegistrarWriter interface {
	SetName(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, error)
	SetNameForAddr(ctx context.Context, opts *bind.TransactOptions, req *SetNameForAddrRequest) (core.Transaction, error)
	SetNameForAddrWithSignature(ctx context.Context, opts *bind.TransactOptions, req *SetNameForAddrWithSignatureRequest) (core.Transaction, error)
	SetController(ctx context.Context, opts *bind.TransactOptions, req *SetControllerRequest) (core.Transaction, error)
	RenounceOwnership(ctx context.Context, opts *bind.TransactOptions, req *ContractRequest) (core.Transaction, error)
	TransferOwnership(ctx context.Context, opts *bind.TransactOptions, req *erc173.TransferOwnershipRequest) (core.Transaction, error)
}

// DefaultReverseRegistrarWriter implements IDefaultReverseRegistrarWriter over a Client.
type DefaultReverseRegistrarWriter struct {
	c rpc.Client
}

// NewDefaultReverseRegistrarWriter returns a DefaultReverseRegistrarWriter calling contracts via c.
func NewDefaultReverseRegistrarWriter(c rpc.Client) *DefaultReverseRegistrarWriter {
	return &DefaultReverseRegistrarWriter{
		c: c,
	}
}

// SetName sets the sender's default primary name to req.Name.
func (w *DefaultReverseRegistrarWriter) SetName(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("defaultreverseregistrar: setName: %w", err)
	}

	calldata, err := EncodeSetName(req.Name)
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistrar: setName: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("defaultreverseregistrar: setName: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetNameForAddr sets req.Addr's default primary name, and the sender must be a controller.
func (w *DefaultReverseRegistrarWriter) SetNameForAddr(ctx context.Context, opts *bind.TransactOptions, req *SetNameForAddrRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("defaultreverseregistrar: setNameForAddr: %w", err)
	}

	calldata, err := EncodeSetNameForAddr(req.Addr, req.Name)
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistrar: setNameForAddr: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("defaultreverseregistrar: setNameForAddr: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetNameForAddrWithSignature relays req.Addr's signed name from any paying sender, with the expiry within MaxSignatureExpiry of the block.
func (w *DefaultReverseRegistrarWriter) SetNameForAddrWithSignature(ctx context.Context, opts *bind.TransactOptions, req *SetNameForAddrWithSignatureRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("defaultreverseregistrar: setNameForAddrWithSignature: %w", err)
	}

	calldata, err := EncodeSetNameForAddrWithSignature(req.Addr, req.SignatureExpiry, req.Name, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistrar: setNameForAddrWithSignature: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("defaultreverseregistrar: setNameForAddrWithSignature: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetController enables or disables req.Controller, and the sender must be the owner.
func (w *DefaultReverseRegistrarWriter) SetController(ctx context.Context, opts *bind.TransactOptions, req *SetControllerRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("defaultreverseregistrar: setController: %w", err)
	}

	calldata, err := EncodeSetController(req.Controller, req.Enabled)
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistrar: setController: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("defaultreverseregistrar: setController: %w", MapRevertError(err))
	}

	return signed, nil
}

// RenounceOwnership drops the owner for good, freezing the controller set, and the sender must be the owner.
func (w *DefaultReverseRegistrarWriter) RenounceOwnership(ctx context.Context, opts *bind.TransactOptions, req *ContractRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("defaultreverseregistrar: renounceOwnership: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, EncodeRenounceOwnership())
	if err != nil {
		return signed, fmt.Errorf("defaultreverseregistrar: renounceOwnership: %w", MapRevertError(err))
	}

	return signed, nil
}

// TransferOwnership shadows erc173's to map the v4 Ownable Error(string) reasons, rejecting the zero address with erc173.ErrInvalidOwner.
func (w *DefaultReverseRegistrarWriter) TransferOwnership(ctx context.Context, opts *bind.TransactOptions, req *erc173.TransferOwnershipRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("defaultreverseregistrar: transferOwnership: %w", err)
	}

	calldata, err := erc173.EncodeTransferOwnership(req.NewOwner)
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistrar: transferOwnership: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("defaultreverseregistrar: transferOwnership: %w", MapRevertError(err))
	}

	return signed, nil
}
