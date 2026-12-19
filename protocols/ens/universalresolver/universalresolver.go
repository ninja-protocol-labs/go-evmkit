// Package universalresolver is a client for the ENS UniversalResolver (ENSIP-23), resolving ENSv1 and ENSv2 names with CCIP Read and a local ENSIP-21 batch gateway.
package universalresolver

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip3668"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// IUniversalResolver mirrors UniversalResolverV2 behind UpgradableUniversalResolverProxy, minus the proxy's admin writes.
type IUniversalResolver interface {
	erc165.IERC165

	FindResolver(ctx context.Context, opts *bind.CallOptions, req *NameRequest) (*FindResolverResult, error)
	RequireResolver(ctx context.Context, opts *bind.CallOptions, req *NameRequest) (*ResolverInfo, error)
	Resolve(ctx context.Context, opts *bind.CallOptions, req *ResolveRequest) (*ResolveResult, error)
	ResolveWithGateways(ctx context.Context, opts *bind.CallOptions, req *ResolveWithGatewaysRequest) (*ResolveResult, error)
	ResolveWithResolver(ctx context.Context, opts *bind.CallOptions, req *ResolveWithResolverRequest) (*ResolveResult, error)
	ResolveWithNormalization(ctx context.Context, opts *bind.CallOptions, req *ResolveWithNormalizationRequest) (*ResolveResult, error)
	ResolveWithGatewaysAndNormalization(ctx context.Context, opts *bind.CallOptions, req *ResolveWithGatewaysAndNormalizationRequest) (*ResolveResult, error)
	Reverse(ctx context.Context, opts *bind.CallOptions, req *ReverseRequest) (*ReverseResult, error)
	ReverseWithGateways(ctx context.Context, opts *bind.CallOptions, req *ReverseWithGatewaysRequest) (*ReverseResult, error)
	ReverseWithNormalization(ctx context.Context, opts *bind.CallOptions, req *ReverseWithNormalizationRequest) (*ReverseResult, error)
	ReverseWithGatewaysAndNormalization(ctx context.Context, opts *bind.CallOptions, req *ReverseWithGatewaysAndNormalizationRequest) (*ReverseResult, error)
	Normalize(ctx context.Context, opts *bind.CallOptions, req *NormalizeRequest) (*NormalizeResult, error)
	IsENSv2(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (bool, error)
	BatchGatewayProvider(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	RootRegistry(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	ContractNamer(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *IsContractNamerRequest) (bool, error)
	Implementation(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	Admin(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
}

var _ IUniversalResolver = (*UniversalResolver)(nil)

// Option configures a UniversalResolver.
type Option func(*options)

type options struct {
	gateway    eip3668.Gateway
	maxLookups int
}

// WithGateway sets the gateway each lookup goes through, which the local batch gateway always wraps.
// On servers use eip3668.NewHTTPGateway(eip3668.NewRestrictedHTTPClient(nil)).
func WithGateway(gateway eip3668.Gateway) Option {
	return func(o *options) {
		o.gateway = gateway
	}
}

// WithMaxLookups sets the CCIP Read lookup limit (eip3668.DefaultMaxLookups if unset).
func WithMaxLookups(n int) Option {
	return func(o *options) {
		o.maxLookups = n
	}
}

// UniversalResolver calls any UniversalResolver deployment over a Client and holds no contract address.
type UniversalResolver struct {
	*erc165.ERC165

	c    rpc.Client
	ccip *eip3668.EIP3668
}

// New returns a UniversalResolver calling deployments via c, following lookups through a local batch gateway.
func New(c rpc.Client, opts ...Option) *UniversalResolver {
	o := &options{}
	for _, opt := range opts {
		opt(o)
	}
	return &UniversalResolver{
		ERC165: erc165.New(c),
		c:      c,
		ccip:   eip3668.New(c, eip3668.WithGateway(NewBatchGateway(o.gateway)), eip3668.WithMaxLookups(o.maxLookups)),
	}
}

// FindResolver returns the registry's resolver for req.Name without checking it.
func (u *UniversalResolver) FindResolver(ctx context.Context, opts *bind.CallOptions, req *NameRequest) (*FindResolverResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("universalresolver: findResolver: %w", err)
	}

	calldata, err := EncodeFindResolver(req.Name)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: findResolver: %w", err)
	}

	raw, err := bind.Call(ctx, u.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: findResolver: %w", MapRevertError(err))
	}

	return DecodeFindResolver(raw)
}

// RequireResolver returns the validated resolver for req.Name, or ErrResolverNotFound / ErrResolverNotContract.
func (u *UniversalResolver) RequireResolver(ctx context.Context, opts *bind.CallOptions, req *NameRequest) (*ResolverInfo, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("universalresolver: requireResolver: %w", err)
	}

	calldata, err := EncodeRequireResolver(req.Name)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: requireResolver: %w", err)
	}

	raw, err := bind.Call(ctx, u.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: requireResolver: %w", MapRevertError(err))
	}

	return DecodeRequireResolver(raw)
}

// Resolve answers req.Data for req.Name through the deployment's batch gateways, following CCIP Read lookups.
func (u *UniversalResolver) Resolve(ctx context.Context, opts *bind.CallOptions, req *ResolveRequest) (*ResolveResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("universalresolver: resolve: %w", err)
	}

	calldata, err := EncodeResolve(req.Name, req.Data)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: resolve: %w", err)
	}

	answer, err := u.ccip.Call(ctx, opts, eip3668.NewCallRequest(req.Contract, calldata))
	if err != nil {
		return nil, fmt.Errorf("universalresolver: resolve: %w", MapRevertError(err))
	}

	result, resolver, err := DecodeResolve(answer.Return)
	if err != nil {
		return nil, err
	}
	return NewResolveResult(result, resolver, answer.Lookups), nil
}

// ResolveWithGateways is Resolve with req.Gateways in place of the deployment's batch gateways.
func (u *UniversalResolver) ResolveWithGateways(ctx context.Context, opts *bind.CallOptions, req *ResolveWithGatewaysRequest) (*ResolveResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("universalresolver: resolveWithGateways: %w", err)
	}

	calldata, err := EncodeResolveWithGateways(req.Name, req.Data, req.Gateways)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: resolveWithGateways: %w", err)
	}

	answer, err := u.ccip.Call(ctx, opts, eip3668.NewCallRequest(req.Contract, calldata))
	if err != nil {
		return nil, fmt.Errorf("universalresolver: resolveWithGateways: %w", MapRevertError(err))
	}

	result, resolver, err := DecodeResolve(answer.Return)
	if err != nil {
		return nil, err
	}
	return NewResolveResult(result, resolver, answer.Lookups), nil
}

// ResolveWithResolver calls req.Resolver directly, skipping the registry, and the result's Resolver echoes req.Resolver.
func (u *UniversalResolver) ResolveWithResolver(ctx context.Context, opts *bind.CallOptions, req *ResolveWithResolverRequest) (*ResolveResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("universalresolver: resolveWithResolver: %w", err)
	}

	calldata, err := EncodeResolveWithResolver(req.Resolver, req.Name, req.Data, req.Gateways)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: resolveWithResolver: %w", err)
	}

	answer, err := u.ccip.Call(ctx, opts, eip3668.NewCallRequest(req.Contract, calldata))
	if err != nil {
		return nil, fmt.Errorf("universalresolver: resolveWithResolver: %w", MapRevertError(err))
	}

	result, err := DecodeResolveWithResolver(answer.Return)
	if err != nil {
		return nil, err
	}
	return NewResolveResult(result, req.Resolver, answer.Lookups), nil
}

// ResolveWithNormalization normalizes req.Name on-chain first, failing an unnormalized input with *NormalizationChangedNameError carrying the answer.
func (u *UniversalResolver) ResolveWithNormalization(ctx context.Context, opts *bind.CallOptions, req *ResolveWithNormalizationRequest) (*ResolveResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("universalresolver: resolveWithNormalization: %w", err)
	}

	calldata, err := EncodeResolveWithNormalization(req.Name, req.Data, req.ENSIP15)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: resolveWithNormalization: %w", err)
	}

	answer, err := u.ccip.Call(ctx, opts, eip3668.NewCallRequest(req.Contract, calldata))
	if err != nil {
		return nil, fmt.Errorf("universalresolver: resolveWithNormalization: %w", MapRevertError(err))
	}

	result, resolver, err := DecodeResolve(answer.Return)
	if err != nil {
		return nil, err
	}
	return NewResolveResult(result, resolver, answer.Lookups), nil
}

// ResolveWithGatewaysAndNormalization is ResolveWithNormalization with req.Gateways in place of the deployment's batch gateways.
func (u *UniversalResolver) ResolveWithGatewaysAndNormalization(ctx context.Context, opts *bind.CallOptions, req *ResolveWithGatewaysAndNormalizationRequest) (*ResolveResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("universalresolver: resolveWithGatewaysAndNormalization: %w", err)
	}

	calldata, err := EncodeResolveWithGatewaysAndNormalization(req.Name, req.Data, req.Gateways, req.ENSIP15)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: resolveWithGatewaysAndNormalization: %w", err)
	}

	answer, err := u.ccip.Call(ctx, opts, eip3668.NewCallRequest(req.Contract, calldata))
	if err != nil {
		return nil, fmt.Errorf("universalresolver: resolveWithGatewaysAndNormalization: %w", MapRevertError(err))
	}

	result, resolver, err := DecodeResolve(answer.Return)
	if err != nil {
		return nil, err
	}
	return NewResolveResult(result, resolver, answer.Lookups), nil
}

// Reverse returns req.LookupAddress's ENSIP-19 primary name for req.CoinType, verified by forward resolution.
func (u *UniversalResolver) Reverse(ctx context.Context, opts *bind.CallOptions, req *ReverseRequest) (*ReverseResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("universalresolver: reverse: %w", err)
	}

	calldata, err := EncodeReverse(req.LookupAddress, req.CoinType)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: reverse: %w", err)
	}

	answer, err := u.ccip.Call(ctx, opts, eip3668.NewCallRequest(req.Contract, calldata))
	if err != nil {
		return nil, fmt.Errorf("universalresolver: reverse: %w", MapRevertError(err))
	}

	primary, resolver, reverseResolver, err := DecodeReverse(answer.Return)
	if err != nil {
		return nil, err
	}
	return NewReverseResult(primary, resolver, reverseResolver, answer.Lookups), nil
}

// ReverseWithGateways is Reverse with req.Gateways in place of the deployment's batch gateways.
func (u *UniversalResolver) ReverseWithGateways(ctx context.Context, opts *bind.CallOptions, req *ReverseWithGatewaysRequest) (*ReverseResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("universalresolver: reverseWithGateways: %w", err)
	}

	calldata, err := EncodeReverseWithGateways(req.LookupAddress, req.CoinType, req.Gateways)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: reverseWithGateways: %w", err)
	}

	answer, err := u.ccip.Call(ctx, opts, eip3668.NewCallRequest(req.Contract, calldata))
	if err != nil {
		return nil, fmt.Errorf("universalresolver: reverseWithGateways: %w", MapRevertError(err))
	}

	primary, resolver, reverseResolver, err := DecodeReverse(answer.Return)
	if err != nil {
		return nil, err
	}
	return NewReverseResult(primary, resolver, reverseResolver, answer.Lookups), nil
}

// ReverseWithNormalization is Reverse that fails with ErrPrimaryNameNotNormalized when the primary name is not ENSIP-15 normalized.
func (u *UniversalResolver) ReverseWithNormalization(ctx context.Context, opts *bind.CallOptions, req *ReverseWithNormalizationRequest) (*ReverseResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("universalresolver: reverseWithNormalization: %w", err)
	}

	calldata, err := EncodeReverseWithNormalization(req.LookupAddress, req.CoinType, req.ENSIP15)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: reverseWithNormalization: %w", err)
	}

	answer, err := u.ccip.Call(ctx, opts, eip3668.NewCallRequest(req.Contract, calldata))
	if err != nil {
		return nil, fmt.Errorf("universalresolver: reverseWithNormalization: %w", MapRevertError(err))
	}

	primary, resolver, reverseResolver, err := DecodeReverse(answer.Return)
	if err != nil {
		return nil, err
	}
	return NewReverseResult(primary, resolver, reverseResolver, answer.Lookups), nil
}

// ReverseWithGatewaysAndNormalization is ReverseWithNormalization with req.Gateways in place of the deployment's batch gateways.
func (u *UniversalResolver) ReverseWithGatewaysAndNormalization(ctx context.Context, opts *bind.CallOptions, req *ReverseWithGatewaysAndNormalizationRequest) (*ReverseResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("universalresolver: reverseWithGatewaysAndNormalization: %w", err)
	}

	calldata, err := EncodeReverseWithGatewaysAndNormalization(req.LookupAddress, req.CoinType, req.Gateways, req.ENSIP15)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: reverseWithGatewaysAndNormalization: %w", err)
	}

	answer, err := u.ccip.Call(ctx, opts, eip3668.NewCallRequest(req.Contract, calldata))
	if err != nil {
		return nil, fmt.Errorf("universalresolver: reverseWithGatewaysAndNormalization: %w", MapRevertError(err))
	}

	primary, resolver, reverseResolver, err := DecodeReverse(answer.Return)
	if err != nil {
		return nil, err
	}
	return NewReverseResult(primary, resolver, reverseResolver, answer.Lookups), nil
}

// Normalize normalizes the DNS-encoded req.Name label by label with the req.ENSIP15 contract.
func (u *UniversalResolver) Normalize(ctx context.Context, opts *bind.CallOptions, req *NormalizeRequest) (*NormalizeResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("universalresolver: normalize: %w", err)
	}

	calldata, err := EncodeNormalize(req.Name, req.ENSIP15)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: normalize: %w", err)
	}

	raw, err := bind.Call(ctx, u.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: normalize: %w", MapRevertError(err))
	}

	return DecodeNormalize(raw)
}

// IsENSv2 reports whether the deployment resolves through the ENSv2 registries.
func (u *UniversalResolver) IsENSv2(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("universalresolver: isENSv2: %w", err)
	}

	raw, err := bind.Call(ctx, u.c, opts, req.Contract, EncodeIsENSv2())
	if err != nil {
		return false, fmt.Errorf("universalresolver: isENSv2: %w", MapRevertError(err))
	}

	return DecodeIsENSv2(raw)
}

// BatchGatewayProvider returns the contract whose gateways() Resolve and Reverse hand to the batch gateway.
func (u *UniversalResolver) BatchGatewayProvider(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("universalresolver: batchGatewayProvider: %w", err)
	}

	raw, err := bind.Call(ctx, u.c, opts, req.Contract, EncodeBatchGatewayProvider())
	if err != nil {
		return nil, fmt.Errorf("universalresolver: batchGatewayProvider: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// RootRegistry returns ROOT_REGISTRY, the ENSv2 root registry name traversal starts from.
func (u *UniversalResolver) RootRegistry(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("universalresolver: rootRegistry: %w", err)
	}

	raw, err := bind.Call(ctx, u.c, opts, req.Contract, EncodeRootRegistry())
	if err != nil {
		return nil, fmt.Errorf("universalresolver: rootRegistry: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// ContractNamer returns CONTRACT_NAMER, the contract isContractNamer delegates to.
func (u *UniversalResolver) ContractNamer(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("universalresolver: contractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, u.c, opts, req.Contract, EncodeContractNamer())
	if err != nil {
		return nil, fmt.Errorf("universalresolver: contractNamer: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// IsContractNamer reports whether req.Namer may name contracts, as CONTRACT_NAMER answers.
func (u *UniversalResolver) IsContractNamer(ctx context.Context, opts *bind.CallOptions, req *IsContractNamerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("universalresolver: isContractNamer: %w", err)
	}

	calldata, err := EncodeIsContractNamer(req.Namer)
	if err != nil {
		return false, fmt.Errorf("universalresolver: isContractNamer: %w", err)
	}

	raw, err := bind.Call(ctx, u.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("universalresolver: isContractNamer: %w", MapRevertError(err))
	}

	return DecodeIsContractNamer(raw)
}

// Implementation returns the address an UpgradableUniversalResolverProxy forwards to.
func (u *UniversalResolver) Implementation(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("universalresolver: implementation: %w", err)
	}

	raw, err := bind.Call(ctx, u.c, opts, req.Contract, EncodeImplementation())
	if err != nil {
		return nil, fmt.Errorf("universalresolver: implementation: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}

// Admin returns the account allowed to upgrade an UpgradableUniversalResolverProxy (zero once renounced).
func (u *UniversalResolver) Admin(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("universalresolver: admin: %w", err)
	}

	raw, err := bind.Call(ctx, u.c, opts, req.Contract, EncodeAdmin())
	if err != nil {
		return nil, fmt.Errorf("universalresolver: admin: %w", MapRevertError(err))
	}

	return DecodeAddress(raw)
}
