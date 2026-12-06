// Package defaultreverseregistrar is a client for ENS's DefaultReverseRegistrar, the ENSIP-19 default.reverse registrar that holds an address's primary name on every chain.
package defaultreverseregistrar

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
)

// IDefaultReverseRegistrar mirrors IDefaultReverseRegistrar and IStandaloneReverseRegistrar, plus Controllable and its Ownable parent.
type IDefaultReverseRegistrar interface {
	erc173.IERC173

	NameForAddr(ctx context.Context, opts *bind.CallOptions, req *AddrRequest) (string, error)
	Controllers(ctx context.Context, opts *bind.CallOptions, req *ControllerRequest) (bool, error)
	CallSetNameForAddrWithSignature(ctx context.Context, opts *bind.CallOptions, req *SetNameForAddrWithSignatureRequest) error

	SetName(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, *types.Hash, error)
	SetNameForAddr(ctx context.Context, opts *bind.TransactOptions, req *SetNameForAddrRequest) (core.Transaction, *types.Hash, error)
	SetNameForAddrWithSignature(ctx context.Context, opts *bind.TransactOptions, req *SetNameForAddrWithSignatureRequest) (core.Transaction, *types.Hash, error)
	SetController(ctx context.Context, opts *bind.TransactOptions, req *SetControllerRequest) (core.Transaction, *types.Hash, error)
	RenounceOwnership(ctx context.Context, opts *bind.TransactOptions, req *ContractRequest) (core.Transaction, *types.Hash, error)
}

var _ IDefaultReverseRegistrar = (*DefaultReverseRegistrar)(nil)

// DefaultReverseRegistrar calls any DefaultReverseRegistrar over a Client; it holds no contract address.
type DefaultReverseRegistrar struct {
	*erc173.ERC173

	c rpc.Client
}

// New returns a DefaultReverseRegistrar calling deployments via cli.
func New(cli rpc.Client) *DefaultReverseRegistrar {
	return &DefaultReverseRegistrar{
		ERC173: erc173.New(cli),
		c:      cli,
	}
}

// NameForAddr returns req.Addr's default primary name, "" if unset.
func (d *DefaultReverseRegistrar) NameForAddr(ctx context.Context, opts *bind.CallOptions, req *AddrRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("defaultreverseregistrar: nameForAddr: %w", err)
	}

	calldata, err := EncodeNameForAddr(req.Addr)
	if err != nil {
		return "", fmt.Errorf("defaultreverseregistrar: nameForAddr: %w", err)
	}

	raw, err := bind.Call(ctx, d.c, opts, req.Contract, calldata)
	if err != nil {
		return "", fmt.Errorf("defaultreverseregistrar: nameForAddr: %w", MapRevertError(err))
	}

	return DecodeNameForAddr(raw)
}

// Controllers reports whether req.Controller may call setNameForAddr.
func (d *DefaultReverseRegistrar) Controllers(ctx context.Context, opts *bind.CallOptions, req *ControllerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("defaultreverseregistrar: controllers: %w", err)
	}

	calldata, err := EncodeControllers(req.Controller)
	if err != nil {
		return false, fmt.Errorf("defaultreverseregistrar: controllers: %w", err)
	}

	raw, err := bind.Call(ctx, d.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("defaultreverseregistrar: controllers: %w", MapRevertError(err))
	}

	return DecodeControllers(raw)
}

// CallSetNameForAddrWithSignature simulates SetNameForAddrWithSignature with eth_call, checking the signature and expiry before a relay pays gas.
func (d *DefaultReverseRegistrar) CallSetNameForAddrWithSignature(ctx context.Context, opts *bind.CallOptions, req *SetNameForAddrWithSignatureRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("defaultreverseregistrar: callSetNameForAddrWithSignature: %w", err)
	}

	calldata, err := EncodeSetNameForAddrWithSignature(req.Addr, req.SignatureExpiry, req.Name, req.Signature)
	if err != nil {
		return fmt.Errorf("defaultreverseregistrar: callSetNameForAddrWithSignature: %w", err)
	}

	if _, err := bind.Call(ctx, d.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("defaultreverseregistrar: callSetNameForAddrWithSignature: %w", MapRevertError(err))
	}
	return nil
}

// SetName sets the sender's default primary name to req.Name.
func (d *DefaultReverseRegistrar) SetName(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("defaultreverseregistrar: setName: %w", err)
	}

	calldata, err := EncodeSetName(req.Name)
	if err != nil {
		return nil, nil, fmt.Errorf("defaultreverseregistrar: setName: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, d.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("defaultreverseregistrar: setName: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetNameForAddr sets req.Addr's default primary name; the sender must be a controller.
func (d *DefaultReverseRegistrar) SetNameForAddr(ctx context.Context, opts *bind.TransactOptions, req *SetNameForAddrRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("defaultreverseregistrar: setNameForAddr: %w", err)
	}

	calldata, err := EncodeSetNameForAddr(req.Addr, req.Name)
	if err != nil {
		return nil, nil, fmt.Errorf("defaultreverseregistrar: setNameForAddr: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, d.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("defaultreverseregistrar: setNameForAddr: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetNameForAddrWithSignature relays req.Addr's signed name; any sender may pay, and the expiry must be within MaxSignatureExpiry of the block.
func (d *DefaultReverseRegistrar) SetNameForAddrWithSignature(ctx context.Context, opts *bind.TransactOptions, req *SetNameForAddrWithSignatureRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("defaultreverseregistrar: setNameForAddrWithSignature: %w", err)
	}

	calldata, err := EncodeSetNameForAddrWithSignature(req.Addr, req.SignatureExpiry, req.Name, req.Signature)
	if err != nil {
		return nil, nil, fmt.Errorf("defaultreverseregistrar: setNameForAddrWithSignature: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, d.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("defaultreverseregistrar: setNameForAddrWithSignature: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetController enables or disables req.Controller; the sender must be the owner.
func (d *DefaultReverseRegistrar) SetController(ctx context.Context, opts *bind.TransactOptions, req *SetControllerRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("defaultreverseregistrar: setController: %w", err)
	}

	calldata, err := EncodeSetController(req.Controller, req.Enabled)
	if err != nil {
		return nil, nil, fmt.Errorf("defaultreverseregistrar: setController: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, d.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("defaultreverseregistrar: setController: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// TransferOwnership shadows erc173's to map the v4 Ownable Error(string) reasons; the zero address is rejected with erc173.ErrInvalidOwner.
func (d *DefaultReverseRegistrar) TransferOwnership(ctx context.Context, opts *bind.TransactOptions, req *erc173.TransferOwnershipRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("defaultreverseregistrar: transferOwnership: %w", err)
	}

	calldata, err := erc173.EncodeTransferOwnership(req.NewOwner)
	if err != nil {
		return nil, nil, fmt.Errorf("defaultreverseregistrar: transferOwnership: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, d.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("defaultreverseregistrar: transferOwnership: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// RenounceOwnership drops the owner for good, freezing the controller set; the sender must be the owner.
func (d *DefaultReverseRegistrar) RenounceOwnership(ctx context.Context, opts *bind.TransactOptions, req *ContractRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("defaultreverseregistrar: renounceOwnership: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, d.c, opts, req.Contract, EncodeRenounceOwnership())
	if err != nil {
		return signed, nil, fmt.Errorf("defaultreverseregistrar: renounceOwnership: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
