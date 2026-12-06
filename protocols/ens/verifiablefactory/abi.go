package verifiablefactory

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1967"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var (
	proxyLogicFn             = abi.NewFunction("proxyLogic", nil, abi.NewTypes(abi.Address))
	deployProxyFn            = abi.NewFunction("deployProxy", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes), abi.NewTypes(abi.Address))
	predictProxyAddressFn    = abi.NewFunction("predictProxyAddress", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Address))
	verifyContractFn         = abi.NewFunction("verifyContract", abi.NewTypes(abi.Address), abi.NewTypes(abi.Address))
	getVerifiableProxyDataFn = abi.NewFunction("getVerifiableProxyData", nil, abi.NewTypes(abi.Bytes32, abi.Address))
	verifiableProxyFactoryFn = abi.NewFunction("verifiableProxyFactory", nil, abi.NewTypes(abi.Address))
	initializeFn             = abi.NewFunction("initialize", abi.NewTypes(abi.Address, abi.Bytes), nil)
	upgradeToAndCallFn       = abi.NewFunction("upgradeToAndCall", abi.NewTypes(abi.Address, abi.Bytes), nil)
	canUpgradeFromFn         = abi.NewFunction("canUpgradeFrom", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))

	errVerificationFailed                = abi.NewError("VerificationFailed", abi.NewTypes(abi.Address))
	errInitializationFailed              = abi.NewError("InitializationFailed", nil)
	errImplementationCannotBeZeroAddress = abi.NewError("ImplementationCannotBeZeroAddress", nil)
	errAlreadyInitialized                = abi.NewError("AlreadyInitialized", nil)
	errImplementationNotSet              = abi.NewError("ImplementationNotSet", nil)
	errInvalidUpgradeTarget              = abi.NewError("InvalidUpgradeTarget", abi.NewTypes(abi.Address, abi.Address))
	errUpgradeNotAllowedInContext        = abi.NewError("UpgradeNotAllowedInContext", nil)
	errUnexpectedUpgrade                 = abi.NewError("UnexpectedUpgrade", nil)

	proxyDeployedEvent = abi.NewEvent("ProxyDeployed", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Address},
	}, false)
)

var (
	ErrUnknown                           = errors.New("unknown revert")
	ErrVerificationFailed                = errors.New("proxy verification failed")
	ErrInitializationFailed              = errors.New("proxy initialization failed")
	ErrImplementationCannotBeZeroAddress = errors.New("implementation is the zero address")
	ErrAlreadyInitialized                = errors.New("proxy already initialized")
	ErrImplementationNotSet              = errors.New("proxy implementation not set")
	ErrInvalidUpgradeTarget              = errors.New("invalid upgrade target")
	ErrUpgradeNotAllowedInContext        = errors.New("implementation changed outside upgradeToAndCall")
	ErrUnexpectedUpgrade                 = errors.New("upgrade landed on an unexpected implementation")
)

// proxyCreationPrefix and proxyCreationSuffix wrap the logic address in CloneProxyBytecode's 87-byte creation code, which ends with the outer salt.
var (
	proxyCreationPrefix = []byte{0x3d, 0x60, 0x4d, 0x80, 0x60, 0x0a, 0x3d, 0x39, 0x81, 0xf3, 0x36, 0x3d, 0x3d, 0x37, 0x3d, 0x3d, 0x3d, 0x36, 0x3d, 0x73}
	proxyCreationSuffix = []byte{0x5a, 0xf4, 0x3d, 0x82, 0x80, 0x3e, 0x90, 0x3d, 0x91, 0x60, 0x2b, 0x57, 0xfd, 0x5b, 0xf3}
)

// OuterSalt returns keccak256(abi.encode(deployer, salt)), the CREATE2 salt deployProxy uses and getVerifiableProxyData reports.
func OuterSalt(deployer *types.Address, salt *big.Int) (*types.Hash, error) {
	encoded, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), deployer, salt)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: outerSalt: %w", err)
	}
	return core.Keccak256(encoded), nil
}

// ComputeProxyAddress returns the address factory deploys deployer's salt proxy at, offline; proxyLogic is the factory's proxyLogic().
func ComputeProxyAddress(factory, proxyLogic, deployer *types.Address, salt *big.Int) (*types.Address, error) {
	if factory == nil || proxyLogic == nil || deployer == nil || salt == nil {
		return nil, errors.New("verifiablefactory: computeProxyAddress: factory, proxy logic, deployer and salt are required")
	}
	outer, err := OuterSalt(deployer, salt)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: computeProxyAddress: %w", err)
	}

	creation := make([]byte, 0, 87)
	creation = append(creation, proxyCreationPrefix...)
	creation = append(creation, proxyLogic.Bytes()...)
	creation = append(creation, proxyCreationSuffix...)
	creation = append(creation, outer.Bytes()...)

	preimage := make([]byte, 0, 85)
	preimage = append(preimage, 0xff)
	preimage = append(preimage, factory.Bytes()...)
	preimage = append(preimage, outer.Bytes()...)
	preimage = append(preimage, core.Keccak256(creation).Bytes()...)
	return types.NewAddressFromBytes(core.Keccak256(preimage).Bytes()[12:]), nil
}

// EncodeProxyLogic returns the calldata for proxyLogic().
func EncodeProxyLogic() []byte {
	return proxyLogicFn.SelectorBytes()
}

// EncodeDeployProxy returns the calldata for deployProxy(implementation, salt, data); nil data encodes as empty bytes.
func EncodeDeployProxy(implementation *types.Address, salt *big.Int, data []byte) ([]byte, error) {
	if data == nil {
		data = []byte{}
	}
	calldata, err := deployProxyFn.EncodeCall(implementation, salt, data)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: encodeDeployProxy: %w", err)
	}
	return calldata, nil
}

// EncodePredictProxyAddress returns the calldata for predictProxyAddress(deployer, salt).
func EncodePredictProxyAddress(deployer *types.Address, salt *big.Int) ([]byte, error) {
	calldata, err := predictProxyAddressFn.EncodeCall(deployer, salt)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: encodePredictProxyAddress: %w", err)
	}
	return calldata, nil
}

// EncodeVerifyContract returns the calldata for verifyContract(proxy).
func EncodeVerifyContract(proxy *types.Address) ([]byte, error) {
	calldata, err := verifyContractFn.EncodeCall(proxy)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: encodeVerifyContract: %w", err)
	}
	return calldata, nil
}

// EncodeGetVerifiableProxyData returns the calldata for getVerifiableProxyData().
func EncodeGetVerifiableProxyData() []byte {
	return getVerifiableProxyDataFn.SelectorBytes()
}

// EncodeVerifiableProxyFactory returns the calldata for verifiableProxyFactory().
func EncodeVerifiableProxyFactory() []byte {
	return verifiableProxyFactoryFn.SelectorBytes()
}

// EncodeInitialize returns the calldata for initialize(implementation, data), which only the factory's deployProxy can call successfully.
func EncodeInitialize(implementation *types.Address, data []byte) ([]byte, error) {
	if data == nil {
		data = []byte{}
	}
	calldata, err := initializeFn.EncodeCall(implementation, data)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: encodeInitialize: %w", err)
	}
	return calldata, nil
}

// EncodeUpgradeToAndCall returns the calldata for upgradeToAndCall(newImplementation, data); nil data encodes as empty bytes.
func EncodeUpgradeToAndCall(newImplementation *types.Address, data []byte) ([]byte, error) {
	if data == nil {
		data = []byte{}
	}
	calldata, err := upgradeToAndCallFn.EncodeCall(newImplementation, data)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: encodeUpgradeToAndCall: %w", err)
	}
	return calldata, nil
}

// EncodeCanUpgradeFrom returns the calldata for canUpgradeFrom(previousImplementation).
func EncodeCanUpgradeFrom(previousImplementation *types.Address) ([]byte, error) {
	calldata, err := canUpgradeFromFn.EncodeCall(previousImplementation)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: encodeCanUpgradeFrom: %w", err)
	}
	return calldata, nil
}

// DecodeAddress decodes the single address of proxyLogic, deployProxy, predictProxyAddress, verifyContract and verifiableProxyFactory.
func DecodeAddress(data []byte) (*types.Address, error) {
	addr, err := proxyLogicFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: decodeAddress: %w", err)
	}
	return addr, nil
}

// DecodeGetVerifiableProxyData decodes getVerifiableProxyData()'s salt and implementation.
func DecodeGetVerifiableProxyData(data []byte) (*VerifiableProxyData, error) {
	vals, err := getVerifiableProxyDataFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("verifiablefactory: decodeGetVerifiableProxyData: %w", err)
	}
	salt, ok := vals[0].([]byte)
	if !ok {
		return nil, fmt.Errorf("verifiablefactory: decodeGetVerifiableProxyData: unexpected decoded type for salt: %T", vals[0])
	}
	implementation, ok := vals[1].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("verifiablefactory: decodeGetVerifiableProxyData: unexpected decoded type for implementation: %T", vals[1])
	}
	return NewVerifiableProxyData(types.NewHashFromBytes(salt), implementation), nil
}

// DecodeCanUpgradeFrom decodes canUpgradeFrom's bool.
func DecodeCanUpgradeFrom(data []byte) (bool, error) {
	ok, err := canUpgradeFromFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("verifiablefactory: decodeCanUpgradeFrom: %w", err)
	}
	return ok, nil
}

// ExtractProxyDeployed pulls every ProxyDeployed log out of logs; filter by Contract afterward.
func ExtractProxyDeployed(logs []tx.Log) ([]ProxyDeployedEvent, error) {
	var events []ProxyDeployedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !proxyDeployedEvent.Matches(topic0) || len(log.Topics) != proxyDeployedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("verifiablefactory: extractProxyDeployed: logs[%d]: %w", i, err)
		}
		vals, err := proxyDeployedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("verifiablefactory: extractProxyDeployed: logs[%d]: %w", i, err)
		}
		sender, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("verifiablefactory: extractProxyDeployed: logs[%d]: unexpected decoded type for sender: %T", i, vals[0])
		}
		proxy, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("verifiablefactory: extractProxyDeployed: logs[%d]: unexpected decoded type for proxyAddress: %T", i, vals[1])
		}
		salt, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("verifiablefactory: extractProxyDeployed: logs[%d]: unexpected decoded type for salt: %T", i, vals[2])
		}
		implementation, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("verifiablefactory: extractProxyDeployed: logs[%d]: unexpected decoded type for implementation: %T", i, vals[3])
		}
		events = append(events, *NewProxyDeployedEvent(log.Address, sender, proxy, salt, implementation))
	}
	return events, nil
}

// DecodeError maps factory and UUPSProxyLogic revert data to sentinels or typed errors; anything else is ErrUnknown.
func DecodeError(data []byte) error {
	if len(data) < 4 {
		return fmt.Errorf("%w: 0x%x", ErrUnknown, data)
	}

	var sel abi.Selector
	copy(sel[:], data[:4])

	switch sel {
	case errVerificationFailed.Selector():
		vals, err := errVerificationFailed.Decode(data)
		if err != nil {
			return ErrVerificationFailed
		}
		proxy, ok := vals[0].(*types.Address)
		if !ok {
			return ErrVerificationFailed
		}
		return NewVerificationFailedError(proxy)
	case errInitializationFailed.Selector():
		return ErrInitializationFailed
	case errImplementationCannotBeZeroAddress.Selector():
		return ErrImplementationCannotBeZeroAddress
	case errAlreadyInitialized.Selector():
		return ErrAlreadyInitialized
	case errImplementationNotSet.Selector():
		return ErrImplementationNotSet
	case errInvalidUpgradeTarget.Selector():
		vals, err := errInvalidUpgradeTarget.Decode(data)
		if err != nil {
			return ErrInvalidUpgradeTarget
		}
		current, ok := vals[0].(*types.Address)
		if !ok {
			return ErrInvalidUpgradeTarget
		}
		newImplementation, ok := vals[1].(*types.Address)
		if !ok {
			return ErrInvalidUpgradeTarget
		}
		return NewInvalidUpgradeTargetError(current, newImplementation)
	case errUpgradeNotAllowedInContext.Selector():
		return ErrUpgradeNotAllowedInContext
	case errUnexpectedUpgrade.Selector():
		return ErrUnexpectedUpgrade
	default:
		return fmt.Errorf("%w: 0x%x", ErrUnknown, data)
	}
}

// MapRevertError decodes a revert with DecodeError, deferring to erc1967.MapRevertError for OpenZeppelin proxy and UUPS errors; a transport failure is returned unchanged.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}
	if !ok {
		return err
	}

	var hexData string
	if len(rpcErr.Data) == 0 || json.Unmarshal(rpcErr.Data, &hexData) != nil {
		return fmt.Errorf("%w: %w", ErrUnknown, err)
	}
	data, decErr := encoding.Hex.Decode(hexData)
	if decErr != nil {
		return fmt.Errorf("%w: %w", ErrUnknown, err)
	}

	decoded := DecodeError(data)
	if errors.Is(decoded, ErrUnknown) {
		if mapped := erc1967.MapRevertError(err); !errors.Is(mapped, erc1967.ErrUnknown) {
			return mapped
		}
	}
	return fmt.Errorf("%w: %w", decoded, err)
}
