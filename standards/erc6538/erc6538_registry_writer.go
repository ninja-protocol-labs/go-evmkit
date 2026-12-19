package erc6538

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC6538RegistryWriter = (*ERC6538RegistryWriter)(nil)

// IERC6538RegistryWriter is the write surface of IERC6538Registry.
type IERC6538RegistryWriter interface {
	RegisterKeys(ctx context.Context, opts *bind.TransactOptions, req *RegisterKeysRequest) (core.Transaction, error)
	RegisterKeysOnBehalf(ctx context.Context, opts *bind.TransactOptions, req *RegisterKeysOnBehalfRequest) (core.Transaction, error)
	IncrementNonce(ctx context.Context, opts *bind.TransactOptions, req *ContractRequest) (core.Transaction, error)
}

// ERC6538RegistryWriter implements IERC6538RegistryWriter over a Client.
type ERC6538RegistryWriter struct {
	c rpc.Client
}

// NewERC6538RegistryWriter returns an ERC6538RegistryWriter calling contracts via c.
func NewERC6538RegistryWriter(c rpc.Client) *ERC6538RegistryWriter {
	return &ERC6538RegistryWriter{
		c: c,
	}
}

// RegisterKeys sends registerKeys, registering the sender's stealth meta-address.
func (w *ERC6538RegistryWriter) RegisterKeys(ctx context.Context, opts *bind.TransactOptions, req *RegisterKeysRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6538: registerKeys: %w", err)
	}

	calldata, err := EncodeRegisterKeys(req.SchemeID, req.StealthMetaAddress)
	if err != nil {
		return nil, fmt.Errorf("erc6538: registerKeys: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc6538: registerKeys: %w", MapRevertError(err))
	}
	return signed, nil
}

// RegisterKeysOnBehalf sends registerKeysOnBehalf, which consumes the registrant's nonce.
func (w *ERC6538RegistryWriter) RegisterKeysOnBehalf(ctx context.Context, opts *bind.TransactOptions, req *RegisterKeysOnBehalfRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6538: registerKeysOnBehalf: %w", err)
	}

	calldata, err := EncodeRegisterKeysOnBehalf(req.Registrant, req.SchemeID, req.Signature, req.StealthMetaAddress)
	if err != nil {
		return nil, fmt.Errorf("erc6538: registerKeysOnBehalf: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc6538: registerKeysOnBehalf: %w", MapRevertError(err))
	}
	return signed, nil
}

// IncrementNonce sends incrementNonce, voiding the sender's outstanding signatures.
func (w *ERC6538RegistryWriter) IncrementNonce(ctx context.Context, opts *bind.TransactOptions, req *ContractRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6538: incrementNonce: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, EncodeIncrementNonce())
	if err != nil {
		return signed, fmt.Errorf("erc6538: incrementNonce: %w", MapRevertError(err))
	}
	return signed, nil
}
