package ethrenewerv1

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/ethregistrar"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var (
	nameWrapperFn                = abi.NewFunction("NAME_WRAPPER", nil, abi.NewTypes(abi.Address))
	baseRegistrarFn              = abi.NewFunction("BASE_REGISTRAR", nil, abi.NewTypes(abi.Address))
	wrappedControllerFn          = abi.NewFunction("WRAPPED_CONTROLLER", nil, abi.NewTypes(abi.Address))
	syncWrapperFn                = abi.NewFunction("syncWrapper", abi.NewTypes(abi.Slice(abi.String)), nil)
	setRentPriceOracleFn         = abi.NewFunction("setRentPriceOracle", abi.NewTypes(abi.Address), nil)
	setRegistrarResolverFn       = abi.NewFunction("setRegistrarResolver", abi.NewTypes(abi.Address), nil)
	transferRegistrarOwnershipFn = abi.NewFunction("transferRegistrarOwnership", abi.NewTypes(abi.Address), nil)
	renounceOwnershipFn          = abi.NewFunction("renounceOwnership", nil, nil)

	errOwnableUnauthorizedAccount = abi.NewError("OwnableUnauthorizedAccount", abi.NewTypes(abi.Address))
	errOwnableInvalidOwner        = abi.NewError("OwnableInvalidOwner", abi.NewTypes(abi.Address))
)

// baseRegistrarZeroOwnerReason is the v4 Ownable reason BaseRegistrarImplementation reverts with on transferRegistrarOwnership(0).
const baseRegistrarZeroOwnerReason = "Ownable: new owner is the zero address"

// EncodeNameWrapper returns the calldata for NAME_WRAPPER().
func EncodeNameWrapper() []byte {
	return nameWrapperFn.SelectorBytes()
}

// EncodeBaseRegistrar returns the calldata for BASE_REGISTRAR().
func EncodeBaseRegistrar() []byte {
	return baseRegistrarFn.SelectorBytes()
}

// EncodeWrappedController returns the calldata for WRAPPED_CONTROLLER().
func EncodeWrappedController() []byte {
	return wrappedControllerFn.SelectorBytes()
}

// EncodeSyncWrapper returns the calldata for syncWrapper(labels).
func EncodeSyncWrapper(labels []string) ([]byte, error) {
	calldata, err := syncWrapperFn.EncodeCall(labels)
	if err != nil {
		return nil, fmt.Errorf("ethrenewerv1: encodeSyncWrapper: %w", err)
	}
	return calldata, nil
}

// EncodeSetRentPriceOracle returns the calldata for setRentPriceOracle(oracle).
func EncodeSetRentPriceOracle(oracle *types.Address) ([]byte, error) {
	calldata, err := setRentPriceOracleFn.EncodeCall(oracle)
	if err != nil {
		return nil, fmt.Errorf("ethrenewerv1: encodeSetRentPriceOracle: %w", err)
	}
	return calldata, nil
}

// EncodeSetRegistrarResolver returns the calldata for setRegistrarResolver(resolver).
func EncodeSetRegistrarResolver(resolver *types.Address) ([]byte, error) {
	calldata, err := setRegistrarResolverFn.EncodeCall(resolver)
	if err != nil {
		return nil, fmt.Errorf("ethrenewerv1: encodeSetRegistrarResolver: %w", err)
	}
	return calldata, nil
}

// EncodeTransferRegistrarOwnership returns the calldata for transferRegistrarOwnership(newOwner).
func EncodeTransferRegistrarOwnership(newOwner *types.Address) ([]byte, error) {
	calldata, err := transferRegistrarOwnershipFn.EncodeCall(newOwner)
	if err != nil {
		return nil, fmt.Errorf("ethrenewerv1: encodeTransferRegistrarOwnership: %w", err)
	}
	return calldata, nil
}

// EncodeRenounceOwnership returns the calldata for renounceOwnership().
func EncodeRenounceOwnership() []byte {
	return renounceOwnershipFn.SelectorBytes()
}

// DecodeError maps Ownable reverts to the erc173 sentinels and the rest to ethregistrar's mapping, which ETHRenewerV1 shares.
func DecodeError(data []byte) error {
	if len(data) >= 4 {
		var sel abi.Selector
		copy(sel[:], data[:4])

		switch sel {
		case errOwnableUnauthorizedAccount.Selector():
			return erc173.ErrUnauthorizedAccount
		case errOwnableInvalidOwner.Selector():
			return erc173.ErrInvalidOwner
		}

		if reason, err := abi.DecodeRevert(data); err == nil && reason == baseRegistrarZeroOwnerReason {
			return erc173.ErrInvalidOwner
		}
	}

	return ethregistrar.DecodeError(data)
}

// MapRevertError maps a revert in err to DecodeError's result, falling back to the payment token's ERC-20 errors and leaving empty revert data as is.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}
	if !ok || len(rpcErr.Data) == 0 {
		return err
	}

	var hexData string
	if jsonErr := json.Unmarshal(rpcErr.Data, &hexData); jsonErr != nil {
		return err
	}

	data, decErr := encoding.Hex.Decode(hexData)
	if decErr != nil || len(data) < 4 {
		return err
	}

	decoded := DecodeError(data)
	if errors.Is(decoded, ethregistrar.ErrUnknown) {
		if mapped := erc20.MapRevertError(err); !errors.Is(mapped, erc20.ErrUnknown) {
			return mapped
		}
	}
	return fmt.Errorf("%w: %w", decoded, err)
}
