package defaultreverseregistrar

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IDefaultReverseRegistrarReader = (*DefaultReverseRegistrarReader)(nil)

// IDefaultReverseRegistrarReader is the read surface of IDefaultReverseRegistrar.
type IDefaultReverseRegistrarReader interface {
	NameForAddr(ctx context.Context, opts *bind.CallOptions, req *AddrRequest) (string, error)
	Controllers(ctx context.Context, opts *bind.CallOptions, req *ControllerRequest) (bool, error)
	CallSetNameForAddrWithSignature(ctx context.Context, opts *bind.CallOptions, req *SetNameForAddrWithSignatureRequest) error
}

// DefaultReverseRegistrarReader implements IDefaultReverseRegistrarReader over a Client.
type DefaultReverseRegistrarReader struct {
	c rpc.Client
}

// NewDefaultReverseRegistrarReader returns a DefaultReverseRegistrarReader calling contracts via c.
func NewDefaultReverseRegistrarReader(c rpc.Client) *DefaultReverseRegistrarReader {
	return &DefaultReverseRegistrarReader{
		c: c,
	}
}

// NameForAddr returns req.Addr's default primary name, "" if unset.
func (r *DefaultReverseRegistrarReader) NameForAddr(ctx context.Context, opts *bind.CallOptions, req *AddrRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("defaultreverseregistrar: nameForAddr: %w", err)
	}

	calldata, err := EncodeNameForAddr(req.Addr)
	if err != nil {
		return "", fmt.Errorf("defaultreverseregistrar: nameForAddr: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return "", fmt.Errorf("defaultreverseregistrar: nameForAddr: %w", MapRevertError(err))
	}

	return DecodeNameForAddr(raw)
}

// Controllers reports whether req.Controller may call setNameForAddr.
func (r *DefaultReverseRegistrarReader) Controllers(ctx context.Context, opts *bind.CallOptions, req *ControllerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("defaultreverseregistrar: controllers: %w", err)
	}

	calldata, err := EncodeControllers(req.Controller)
	if err != nil {
		return false, fmt.Errorf("defaultreverseregistrar: controllers: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("defaultreverseregistrar: controllers: %w", MapRevertError(err))
	}

	return DecodeControllers(raw)
}

// CallSetNameForAddrWithSignature simulates SetNameForAddrWithSignature with eth_call, checking the signature and expiry before a relay pays gas.
func (r *DefaultReverseRegistrarReader) CallSetNameForAddrWithSignature(ctx context.Context, opts *bind.CallOptions, req *SetNameForAddrWithSignatureRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("defaultreverseregistrar: callSetNameForAddrWithSignature: %w", err)
	}

	calldata, err := EncodeSetNameForAddrWithSignature(req.Addr, req.SignatureExpiry, req.Name, req.Signature)
	if err != nil {
		return fmt.Errorf("defaultreverseregistrar: callSetNameForAddrWithSignature: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("defaultreverseregistrar: callSetNameForAddrWithSignature: %w", MapRevertError(err))
	}
	return nil
}
