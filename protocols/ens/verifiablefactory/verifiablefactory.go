// Package verifiablefactory is a client for ENS's VerifiableFactory, which deploys CREATE2 clone proxies that can prove they came from it, and for the UUPSProxyLogic those proxies run.
package verifiablefactory

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// IVerifiableFactory mirrors IVerifiableFactory and the IUUPSProxy / IProxyAuthorization surface of the proxies it deploys.
type IVerifiableFactory interface {
	ProxyLogic(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	PredictProxyAddress(ctx context.Context, opts *bind.CallOptions, req *PredictProxyAddressRequest) (*types.Address, error)
	VerifyContract(ctx context.Context, opts *bind.CallOptions, req *VerifyContractRequest) (*types.Address, error)
	CallDeployProxy(ctx context.Context, opts *bind.CallOptions, req *DeployProxyRequest) (*types.Address, error)
	GetVerifiableProxyData(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*VerifiableProxyData, error)
	VerifiableProxyFactory(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	CanUpgradeFrom(ctx context.Context, opts *bind.CallOptions, req *CanUpgradeFromRequest) (bool, error)
	CallUpgradeToAndCall(ctx context.Context, opts *bind.CallOptions, req *UpgradeToAndCallRequest) error

	DeployProxy(ctx context.Context, opts *bind.TransactOptions, req *DeployProxyRequest) (core.Transaction, *types.Hash, error)
	UpgradeToAndCall(ctx context.Context, opts *bind.TransactOptions, req *UpgradeToAndCallRequest) (core.Transaction, *types.Hash, error)
}

var _ IVerifiableFactory = (*VerifiableFactory)(nil)

// VerifiableFactory calls any VerifiableFactory and its proxies over a Client; it holds no contract address.
type VerifiableFactory struct {
	c rpc.Client
}

// New returns a VerifiableFactory calling deployments via cli.
func New(cli rpc.Client) *VerifiableFactory {
	return &VerifiableFactory{
		c: cli,
	}
}

// ProxyLogic returns the UUPSProxyLogic every proxy of the factory delegates to.
func (f *VerifiableFactory) ProxyLogic(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("verifiablefactory: proxyLogic: %w", err)
	}

	raw, err := bind.Call(ctx, f.c, opts, req.Contract, EncodeProxyLogic())
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: proxyLogic: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// PredictProxyAddress returns where req.Deployer's req.Salt proxy lives, deployed or not.
func (f *VerifiableFactory) PredictProxyAddress(ctx context.Context, opts *bind.CallOptions, req *PredictProxyAddressRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("verifiablefactory: predictProxyAddress: %w", err)
	}

	calldata, err := EncodePredictProxyAddress(req.Deployer, req.Salt)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: predictProxyAddress: %w", err)
	}

	raw, err := bind.Call(ctx, f.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: predictProxyAddress: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// VerifyContract returns req.Proxy's current implementation if the factory deployed it, otherwise a *VerificationFailedError.
func (f *VerifiableFactory) VerifyContract(ctx context.Context, opts *bind.CallOptions, req *VerifyContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("verifiablefactory: verifyContract: %w", err)
	}

	calldata, err := EncodeVerifyContract(req.Proxy)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: verifyContract: %w", err)
	}

	raw, err := bind.Call(ctx, f.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: verifyContract: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// CallDeployProxy simulates DeployProxy with eth_call, returning the proxy address or the initializer's revert.
func (f *VerifiableFactory) CallDeployProxy(ctx context.Context, opts *bind.CallOptions, req *DeployProxyRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("verifiablefactory: callDeployProxy: %w", err)
	}

	calldata, err := EncodeDeployProxy(req.Implementation, req.Salt, req.Data)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: callDeployProxy: %w", err)
	}

	raw, err := bind.Call(ctx, f.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: callDeployProxy: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// GetVerifiableProxyData returns the salt and implementation of the verifiable proxy req.Contract.
func (f *VerifiableFactory) GetVerifiableProxyData(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*VerifiableProxyData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("verifiablefactory: getVerifiableProxyData: %w", err)
	}

	raw, err := bind.Call(ctx, f.c, opts, req.Contract, EncodeGetVerifiableProxyData())
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: getVerifiableProxyData: %w", MapRevertError(err))
	}

	return DecodeGetVerifiableProxyData(raw)
}

// VerifiableProxyFactory returns the factory that created the UUPSProxyLogic req.Contract, or behind the proxy req.Contract.
func (f *VerifiableFactory) VerifiableProxyFactory(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("verifiablefactory: verifiableProxyFactory: %w", err)
	}

	raw, err := bind.Call(ctx, f.c, opts, req.Contract, EncodeVerifiableProxyFactory())
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: verifiableProxyFactory: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// CanUpgradeFrom reports whether the implementation req.Contract accepts proxies currently on req.PreviousImplementation.
func (f *VerifiableFactory) CanUpgradeFrom(ctx context.Context, opts *bind.CallOptions, req *CanUpgradeFromRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("verifiablefactory: canUpgradeFrom: %w", err)
	}

	calldata, err := EncodeCanUpgradeFrom(req.PreviousImplementation)
	if err != nil {
		return false, fmt.Errorf("verifiablefactory: canUpgradeFrom: %w", err)
	}

	raw, err := bind.Call(ctx, f.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("verifiablefactory: canUpgradeFrom: %w", MapRevertError(err))
	}

	return DecodeCanUpgradeFrom(raw)
}

// CallUpgradeToAndCall simulates UpgradeToAndCall with eth_call.
func (f *VerifiableFactory) CallUpgradeToAndCall(ctx context.Context, opts *bind.CallOptions, req *UpgradeToAndCallRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("verifiablefactory: callUpgradeToAndCall: %w", err)
	}

	calldata, err := EncodeUpgradeToAndCall(req.NewImplementation, req.Data)
	if err != nil {
		return fmt.Errorf("verifiablefactory: callUpgradeToAndCall: %w", err)
	}

	if _, err := bind.Call(ctx, f.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("verifiablefactory: callUpgradeToAndCall: %w", MapRevertError(err))
	}
	return nil
}

// DeployProxy deploys a clone proxy at PredictProxyAddress(sender, req.Salt) and initializes it on req.Implementation with req.Data.
func (f *VerifiableFactory) DeployProxy(ctx context.Context, opts *bind.TransactOptions, req *DeployProxyRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("verifiablefactory: deployProxy: %w", err)
	}

	calldata, err := EncodeDeployProxy(req.Implementation, req.Salt, req.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("verifiablefactory: deployProxy: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, f.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("verifiablefactory: deployProxy: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// UpgradeToAndCall moves the proxy req.Contract to req.NewImplementation once it accepts the current one; the implementation authorizes the sender.
func (f *VerifiableFactory) UpgradeToAndCall(ctx context.Context, opts *bind.TransactOptions, req *UpgradeToAndCallRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("verifiablefactory: upgradeToAndCall: %w", err)
	}

	calldata, err := EncodeUpgradeToAndCall(req.NewImplementation, req.Data)
	if err != nil {
		return nil, nil, fmt.Errorf("verifiablefactory: upgradeToAndCall: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, f.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("verifiablefactory: upgradeToAndCall: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
