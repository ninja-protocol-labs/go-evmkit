package verifiablefactory

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IVerifiableFactoryWriter = (*VerifiableFactoryWriter)(nil)

// IVerifiableFactoryWriter is the write surface of IVerifiableFactory.
type IVerifiableFactoryWriter interface {
	DeployProxy(ctx context.Context, opts *bind.TransactOptions, req *DeployProxyRequest) (core.Transaction, error)
	UpgradeToAndCall(ctx context.Context, opts *bind.TransactOptions, req *UpgradeToAndCallRequest) (core.Transaction, error)
}

// VerifiableFactoryWriter implements IVerifiableFactoryWriter over a Client.
type VerifiableFactoryWriter struct {
	c rpc.Client
}

// NewVerifiableFactoryWriter returns a VerifiableFactoryWriter calling contracts via c.
func NewVerifiableFactoryWriter(c rpc.Client) *VerifiableFactoryWriter {
	return &VerifiableFactoryWriter{
		c: c,
	}
}

// DeployProxy deploys a clone proxy at PredictProxyAddress(sender, req.Salt) and initializes it on req.Implementation with req.Data.
func (w *VerifiableFactoryWriter) DeployProxy(ctx context.Context, opts *bind.TransactOptions, req *DeployProxyRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("verifiablefactory: deployProxy: %w", err)
	}

	calldata, err := EncodeDeployProxy(req.Implementation, req.Salt, req.Data)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: deployProxy: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("verifiablefactory: deployProxy: %w", MapRevertError(err))
	}

	return signed, nil
}

// UpgradeToAndCall moves the proxy req.Contract to req.NewImplementation once it accepts the current one, and the implementation authorizes the sender.
func (w *VerifiableFactoryWriter) UpgradeToAndCall(ctx context.Context, opts *bind.TransactOptions, req *UpgradeToAndCallRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("verifiablefactory: upgradeToAndCall: %w", err)
	}

	calldata, err := EncodeUpgradeToAndCall(req.NewImplementation, req.Data)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: upgradeToAndCall: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("verifiablefactory: upgradeToAndCall: %w", MapRevertError(err))
	}

	return signed, nil
}
