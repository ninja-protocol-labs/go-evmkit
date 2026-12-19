package verifiablefactory

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IVerifiableFactoryReader = (*VerifiableFactoryReader)(nil)

// IVerifiableFactoryReader is the read surface of IVerifiableFactory.
type IVerifiableFactoryReader interface {
	ProxyLogic(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	PredictProxyAddress(ctx context.Context, opts *bind.CallOptions, req *PredictProxyAddressRequest) (*types.Address, error)
	VerifyContract(ctx context.Context, opts *bind.CallOptions, req *VerifyContractRequest) (*types.Address, error)
	CallDeployProxy(ctx context.Context, opts *bind.CallOptions, req *DeployProxyRequest) (*types.Address, error)
	GetVerifiableProxyData(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*VerifiableProxyData, error)
	VerifiableProxyFactory(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	CanUpgradeFrom(ctx context.Context, opts *bind.CallOptions, req *CanUpgradeFromRequest) (bool, error)
	CallUpgradeToAndCall(ctx context.Context, opts *bind.CallOptions, req *UpgradeToAndCallRequest) error
}

// VerifiableFactoryReader implements IVerifiableFactoryReader over a Client.
type VerifiableFactoryReader struct {
	c rpc.Client
}

// NewVerifiableFactoryReader returns a VerifiableFactoryReader calling contracts via c.
func NewVerifiableFactoryReader(c rpc.Client) *VerifiableFactoryReader {
	return &VerifiableFactoryReader{
		c: c,
	}
}

// ProxyLogic returns the UUPSProxyLogic every proxy of the factory delegates to.
func (r *VerifiableFactoryReader) ProxyLogic(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("verifiablefactory: proxyLogic: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeProxyLogic())
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: proxyLogic: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// PredictProxyAddress returns where req.Deployer's req.Salt proxy lives, deployed or not.
func (r *VerifiableFactoryReader) PredictProxyAddress(ctx context.Context, opts *bind.CallOptions, req *PredictProxyAddressRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("verifiablefactory: predictProxyAddress: %w", err)
	}

	calldata, err := EncodePredictProxyAddress(req.Deployer, req.Salt)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: predictProxyAddress: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: predictProxyAddress: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// VerifyContract returns req.Proxy's current implementation if the factory deployed it, otherwise a *VerificationFailedError.
func (r *VerifiableFactoryReader) VerifyContract(ctx context.Context, opts *bind.CallOptions, req *VerifyContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("verifiablefactory: verifyContract: %w", err)
	}

	calldata, err := EncodeVerifyContract(req.Proxy)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: verifyContract: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: verifyContract: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// CallDeployProxy simulates DeployProxy with eth_call, returning the proxy address or the initializer's revert.
func (r *VerifiableFactoryReader) CallDeployProxy(ctx context.Context, opts *bind.CallOptions, req *DeployProxyRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("verifiablefactory: callDeployProxy: %w", err)
	}

	calldata, err := EncodeDeployProxy(req.Implementation, req.Salt, req.Data)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: callDeployProxy: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: callDeployProxy: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// GetVerifiableProxyData returns the salt and implementation of the verifiable proxy req.Contract.
func (r *VerifiableFactoryReader) GetVerifiableProxyData(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*VerifiableProxyData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("verifiablefactory: getVerifiableProxyData: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetVerifiableProxyData())
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: getVerifiableProxyData: %w", MapRevertError(err))
	}

	return DecodeGetVerifiableProxyData(raw)
}

// VerifiableProxyFactory returns the factory that created the UUPSProxyLogic req.Contract, or behind the proxy req.Contract.
func (r *VerifiableFactoryReader) VerifiableProxyFactory(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("verifiablefactory: verifiableProxyFactory: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVerifiableProxyFactory())
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: verifiableProxyFactory: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// CanUpgradeFrom reports whether the implementation req.Contract accepts proxies currently on req.PreviousImplementation.
func (r *VerifiableFactoryReader) CanUpgradeFrom(ctx context.Context, opts *bind.CallOptions, req *CanUpgradeFromRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("verifiablefactory: canUpgradeFrom: %w", err)
	}

	calldata, err := EncodeCanUpgradeFrom(req.PreviousImplementation)
	if err != nil {
		return false, fmt.Errorf("verifiablefactory: canUpgradeFrom: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("verifiablefactory: canUpgradeFrom: %w", MapRevertError(err))
	}

	return DecodeCanUpgradeFrom(raw)
}

// CallUpgradeToAndCall simulates UpgradeToAndCall with eth_call.
func (r *VerifiableFactoryReader) CallUpgradeToAndCall(ctx context.Context, opts *bind.CallOptions, req *UpgradeToAndCallRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("verifiablefactory: callUpgradeToAndCall: %w", err)
	}

	calldata, err := EncodeUpgradeToAndCall(req.NewImplementation, req.Data)
	if err != nil {
		return fmt.Errorf("verifiablefactory: callUpgradeToAndCall: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("verifiablefactory: callUpgradeToAndCall: %w", MapRevertError(err))
	}
	return nil
}
