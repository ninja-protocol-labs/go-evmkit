package verifiablefactory

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ContractRequest targets a view without arguments on Contract: the factory, its proxy logic or a verifiable proxy.
type ContractRequest struct {
	Contract *types.Address
}

func NewContractRequest(contract *types.Address) *ContractRequest {
	return &ContractRequest{
		Contract: contract,
	}
}

func (r *ContractRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// PredictProxyAddressRequest is the input of predictProxyAddress(Deployer, Salt) on Contract.
type PredictProxyAddressRequest struct {
	Contract *types.Address
	Deployer *types.Address
	Salt     *big.Int
}

func NewPredictProxyAddressRequest(contract, deployer *types.Address, salt *big.Int) *PredictProxyAddressRequest {
	return &PredictProxyAddressRequest{
		Contract: contract,
		Deployer: deployer,
		Salt:     salt,
	}
}

func (r *PredictProxyAddressRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if r.Deployer == nil {
		return fmt.Errorf("%w: deployer is nil", bind.ErrInvalidRequest)
	}
	if r.Salt == nil {
		return fmt.Errorf("%w: salt is nil", bind.ErrInvalidRequest)
	}
	if !ops.IsUint(r.Salt, 256) {
		return fmt.Errorf("%w: salt is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// VerifyContractRequest is the input of verifyContract(Proxy) on Contract.
type VerifyContractRequest struct {
	Contract *types.Address
	Proxy    *types.Address
}

func NewVerifyContractRequest(contract, proxy *types.Address) *VerifyContractRequest {
	return &VerifyContractRequest{
		Contract: contract,
		Proxy:    proxy,
	}
}

func (r *VerifyContractRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if r.Proxy == nil {
		return fmt.Errorf("%w: proxy is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// DeployProxyRequest is the input of deployProxy(Implementation, Salt, Data) on Contract, where a nil Data skips the initializer call.
type DeployProxyRequest struct {
	Contract       *types.Address
	Implementation *types.Address
	Salt           *big.Int
	Data           []byte
}

func NewDeployProxyRequest(contract, implementation *types.Address, salt *big.Int, data []byte) *DeployProxyRequest {
	return &DeployProxyRequest{
		Contract:       contract,
		Implementation: implementation,
		Salt:           salt,
		Data:           data,
	}
}

func (r *DeployProxyRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if r.Implementation == nil {
		return fmt.Errorf("%w: implementation is nil", bind.ErrInvalidRequest)
	}
	if r.Salt == nil {
		return fmt.Errorf("%w: salt is nil", bind.ErrInvalidRequest)
	}
	if !ops.IsUint(r.Salt, 256) {
		return fmt.Errorf("%w: salt is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// CanUpgradeFromRequest is the input of canUpgradeFrom(PreviousImplementation) on the candidate implementation Contract.
type CanUpgradeFromRequest struct {
	Contract               *types.Address
	PreviousImplementation *types.Address
}

func NewCanUpgradeFromRequest(contract, previousImplementation *types.Address) *CanUpgradeFromRequest {
	return &CanUpgradeFromRequest{
		Contract:               contract,
		PreviousImplementation: previousImplementation,
	}
}

func (r *CanUpgradeFromRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if r.PreviousImplementation == nil {
		return fmt.Errorf("%w: previous implementation is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// UpgradeToAndCallRequest is the input of upgradeToAndCall(NewImplementation, Data) on the verifiable proxy Contract.
type UpgradeToAndCallRequest struct {
	Contract          *types.Address
	NewImplementation *types.Address
	Data              []byte
}

func NewUpgradeToAndCallRequest(contract, newImplementation *types.Address, data []byte) *UpgradeToAndCallRequest {
	return &UpgradeToAndCallRequest{
		Contract:          contract,
		NewImplementation: newImplementation,
		Data:              data,
	}
}

func (r *UpgradeToAndCallRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if r.NewImplementation == nil {
		return fmt.Errorf("%w: new implementation is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// VerifiableProxyData is getVerifiableProxyData(): the CREATE2 salt baked into the proxy's code and its current implementation.
type VerifiableProxyData struct {
	Salt           *types.Hash
	Implementation *types.Address
}

func NewVerifiableProxyData(salt *types.Hash, implementation *types.Address) *VerifiableProxyData {
	return &VerifiableProxyData{
		Salt:           salt,
		Implementation: implementation,
	}
}

// ProxyDeployedEvent is a ProxyDeployed(sender, proxyAddress, salt, implementation) log emitted by the factory Contract.
type ProxyDeployedEvent struct {
	Contract       *types.Address
	Sender         *types.Address
	Proxy          *types.Address
	Salt           *big.Int
	Implementation *types.Address
}

func NewProxyDeployedEvent(contract, sender, proxy *types.Address, salt *big.Int, implementation *types.Address) *ProxyDeployedEvent {
	return &ProxyDeployedEvent{
		Contract:       contract,
		Sender:         sender,
		Proxy:          proxy,
		Salt:           salt,
		Implementation: implementation,
	}
}

// VerificationFailedError is VerificationFailed(proxy): Proxy has no code or was not deployed by this factory.
type VerificationFailedError struct {
	Proxy *types.Address
}

func NewVerificationFailedError(proxy *types.Address) *VerificationFailedError {
	return &VerificationFailedError{
		Proxy: proxy,
	}
}

// Error formats the revert with its decoded arguments.
func (e *VerificationFailedError) Error() string {
	return fmt.Sprintf("%s: %s", ErrVerificationFailed, e.Proxy)
}

// Unwrap returns ErrVerificationFailed, so errors.Is matches it.
func (e *VerificationFailedError) Unwrap() error {
	return ErrVerificationFailed
}

// InvalidUpgradeTargetError is InvalidUpgradeTarget(current, new): New's canUpgradeFrom(Current) returned false.
type InvalidUpgradeTargetError struct {
	Current *types.Address
	New     *types.Address
}

func NewInvalidUpgradeTargetError(current, newImplementation *types.Address) *InvalidUpgradeTargetError {
	return &InvalidUpgradeTargetError{
		Current: current,
		New:     newImplementation,
	}
}

// Error formats the revert with its decoded arguments.
func (e *InvalidUpgradeTargetError) Error() string {
	return fmt.Sprintf("%s: %s cannot upgrade from %s", ErrInvalidUpgradeTarget, e.New, e.Current)
}

// Unwrap returns ErrInvalidUpgradeTarget, so errors.Is matches it.
func (e *InvalidUpgradeTargetError) Unwrap() error {
	return ErrInvalidUpgradeTarget
}
