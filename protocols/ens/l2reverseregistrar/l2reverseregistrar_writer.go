package l2reverseregistrar

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IL2ReverseRegistrarWriter = (*L2ReverseRegistrarWriter)(nil)

// IL2ReverseRegistrarWriter is the write surface of IL2ReverseRegistrar.
type IL2ReverseRegistrarWriter interface {
	SetName(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, error)
	SetNameForAddr(ctx context.Context, opts *bind.TransactOptions, req *SetNameForAddrRequest) (core.Transaction, error)
	SetNameForAddrWithSignature(ctx context.Context, opts *bind.TransactOptions, req *SetNameForAddrWithSignatureRequest) (core.Transaction, error)
	SetNameForOwnableWithSignature(ctx context.Context, opts *bind.TransactOptions, req *SetNameForOwnableWithSignatureRequest) (core.Transaction, error)
}

// L2ReverseRegistrarWriter implements IL2ReverseRegistrarWriter over a Client.
type L2ReverseRegistrarWriter struct {
	c rpc.Client
}

// NewL2ReverseRegistrarWriter returns a L2ReverseRegistrarWriter calling contracts via c.
func NewL2ReverseRegistrarWriter(c rpc.Client) *L2ReverseRegistrarWriter {
	return &L2ReverseRegistrarWriter{
		c: c,
	}
}

// SetName sets the sender's primary name on this chain to req.Name.
func (w *L2ReverseRegistrarWriter) SetName(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("l2reverseregistrar: setName: %w", err)
	}

	calldata, err := EncodeSetName(req.Name)
	if err != nil {
		return nil, fmt.Errorf("l2reverseregistrar: setName: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("l2reverseregistrar: setName: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetNameForAddr sets req.Addr's primary name, and the sender must be req.Addr or the Ownable owner of contract req.Addr.
func (w *L2ReverseRegistrarWriter) SetNameForAddr(ctx context.Context, opts *bind.TransactOptions, req *SetNameForAddrRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("l2reverseregistrar: setNameForAddr: %w", err)
	}

	calldata, err := EncodeSetNameForAddr(req.Addr, req.Name)
	if err != nil {
		return nil, fmt.Errorf("l2reverseregistrar: setNameForAddr: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("l2reverseregistrar: setNameForAddr: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetNameForAddrWithSignature relays req.Addr's signed name for any paying sender, and the expiry must be within MaxSignatureExpiry of the block.
func (w *L2ReverseRegistrarWriter) SetNameForAddrWithSignature(ctx context.Context, opts *bind.TransactOptions, req *SetNameForAddrWithSignatureRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("l2reverseregistrar: setNameForAddrWithSignature: %w", err)
	}

	calldata, err := EncodeSetNameForAddrWithSignature(req.Addr, req.SignatureExpiry, req.Name, req.CoinTypes, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("l2reverseregistrar: setNameForAddrWithSignature: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("l2reverseregistrar: setNameForAddrWithSignature: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetNameForOwnableWithSignature relays a contract's name signed by its Ownable owner, and any sender may pay.
func (w *L2ReverseRegistrarWriter) SetNameForOwnableWithSignature(ctx context.Context, opts *bind.TransactOptions, req *SetNameForOwnableWithSignatureRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("l2reverseregistrar: setNameForOwnableWithSignature: %w", err)
	}

	calldata, err := EncodeSetNameForOwnableWithSignature(req.ContractAddr, req.Owner, req.SignatureExpiry, req.Name, req.CoinTypes, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("l2reverseregistrar: setNameForOwnableWithSignature: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("l2reverseregistrar: setNameForOwnableWithSignature: %w", MapRevertError(err))
	}

	return signed, nil
}
