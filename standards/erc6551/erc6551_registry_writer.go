package erc6551

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC6551RegistryWriter = (*ERC6551RegistryWriter)(nil)

// IERC6551RegistryWriter is the write surface of IERC6551Registry.
type IERC6551RegistryWriter interface {
	CreateAccount(ctx context.Context, opts *bind.TransactOptions, req *AccountRequest) (core.Transaction, error)
}

// ERC6551RegistryWriter implements IERC6551RegistryWriter over a Client.
type ERC6551RegistryWriter struct {
	c rpc.Client
}

// NewERC6551RegistryWriter returns an ERC6551RegistryWriter calling contracts via c.
func NewERC6551RegistryWriter(c rpc.Client) *ERC6551RegistryWriter {
	return &ERC6551RegistryWriter{
		c: c,
	}
}

// CreateAccount sends createAccount, which emits ERC6551AccountCreated only when it deploys.
func (w *ERC6551RegistryWriter) CreateAccount(ctx context.Context, opts *bind.TransactOptions, req *AccountRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6551: createAccount: %w", err)
	}

	calldata, err := EncodeCreateAccount(req.Binding)
	if err != nil {
		return nil, fmt.Errorf("erc6551: createAccount: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc6551: createAccount: %w", MapRevertError(err))
	}
	return signed, nil
}
