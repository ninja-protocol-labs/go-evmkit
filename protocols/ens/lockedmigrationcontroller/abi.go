package lockedmigrationcontroller

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/unlockedmigrationcontroller"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var (
	nameWrapperFn         = abi.NewFunction("NAME_WRAPPER", nil, abi.NewTypes(abi.Address))
	graveyardFn           = abi.NewFunction("GRAVEYARD", nil, abi.NewTypes(abi.Address))
	ethRegistryFn         = abi.NewFunction("ETH_REGISTRY", nil, abi.NewTypes(abi.Address))
	verifiableFactoryFn   = abi.NewFunction("VERIFIABLE_FACTORY", nil, abi.NewTypes(abi.Address))
	wrapperRegistryImplFn = abi.NewFunction("WRAPPER_REGISTRY_IMPL", nil, abi.NewTypes(abi.Address))
	publicResolverSetFn   = abi.NewFunction("PUBLIC_RESOLVER_SET", nil, abi.NewTypes(abi.Address))
	publicResolverFn      = abi.NewFunction("PUBLIC_RESOLVER", nil, abi.NewTypes(abi.Address))
	contractNamerFn       = abi.NewFunction("CONTRACT_NAMER", nil, abi.NewTypes(abi.Address))
	isContractNamerFn     = abi.NewFunction("isContractNamer", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	getWrappedNodeFn      = abi.NewFunction("getWrappedNode", nil, abi.NewTypes(abi.Bytes32))
	getWrappedNameFn      = abi.NewFunction("getWrappedName", nil, abi.NewTypes(abi.Bytes))

	errNameNotLocked       = abi.NewError("NameNotLocked", abi.NewTypes(abi.Uint256))
	errFrozenTokenApproval = abi.NewError("FrozenTokenApproval", abi.NewTypes(abi.Uint256))
)

var (
	ErrNameNotLocked       = errors.New("name is not locked")
	ErrFrozenTokenApproval = errors.New("frozen token approval")
)

// EncodeNameWrapper returns the calldata for NAME_WRAPPER().
func EncodeNameWrapper() []byte {
	return nameWrapperFn.SelectorBytes()
}

// EncodeGraveyard returns the calldata for GRAVEYARD().
func EncodeGraveyard() []byte {
	return graveyardFn.SelectorBytes()
}

// EncodeETHRegistry returns the calldata for ETH_REGISTRY().
func EncodeETHRegistry() []byte {
	return ethRegistryFn.SelectorBytes()
}

// EncodeVerifiableFactory returns the calldata for VERIFIABLE_FACTORY().
func EncodeVerifiableFactory() []byte {
	return verifiableFactoryFn.SelectorBytes()
}

// EncodeWrapperRegistryImpl returns the calldata for WRAPPER_REGISTRY_IMPL().
func EncodeWrapperRegistryImpl() []byte {
	return wrapperRegistryImplFn.SelectorBytes()
}

// EncodePublicResolverSet returns the calldata for PUBLIC_RESOLVER_SET().
func EncodePublicResolverSet() []byte {
	return publicResolverSetFn.SelectorBytes()
}

// EncodePublicResolver returns the calldata for PUBLIC_RESOLVER().
func EncodePublicResolver() []byte {
	return publicResolverFn.SelectorBytes()
}

// EncodeContractNamer returns the calldata for CONTRACT_NAMER().
func EncodeContractNamer() []byte {
	return contractNamerFn.SelectorBytes()
}

// EncodeWrappedNode returns the calldata for getWrappedNode().
func EncodeWrappedNode() []byte {
	return getWrappedNodeFn.SelectorBytes()
}

// EncodeWrappedName returns the calldata for getWrappedName().
func EncodeWrappedName() []byte {
	return getWrappedNameFn.SelectorBytes()
}

// DecodeAddress decodes the address the immutable getters return.
func DecodeAddress(data []byte) (*types.Address, error) {
	v, err := nameWrapperFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: decodeAddress: %w", err)
	}
	return v, nil
}

// DecodeWrappedNode decodes getWrappedNode's namehash.
func DecodeWrappedNode(data []byte) (*types.Hash, error) {
	v, err := getWrappedNodeFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: decodeWrappedNode: %w", err)
	}
	return types.NewHashFromBytes(v), nil
}

// DecodeWrappedName decodes getWrappedName's DNS-encoded name.
func DecodeWrappedName(data []byte) ([]byte, error) {
	v, err := getWrappedNameFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: decodeWrappedName: %w", err)
	}
	return v, nil
}

// EncodeIsContractNamer returns the calldata for isContractNamer(namer).
func EncodeIsContractNamer(namer *types.Address) ([]byte, error) {
	calldata, err := isContractNamerFn.EncodeCall(namer)
	if err != nil {
		return nil, fmt.Errorf("lockedmigrationcontroller: encodeIsContractNamer: %w", err)
	}
	return calldata, nil
}

// DecodeIsContractNamer decodes isContractNamer's bool.
func DecodeIsContractNamer(data []byte) (bool, error) {
	v, err := isContractNamerFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("lockedmigrationcontroller: decodeIsContractNamer: %w", err)
	}
	return v, nil
}

// DecodeError maps NameNotLocked and FrozenTokenApproval to unlockedmigrationcontroller.TokenError, unwraps WrappedError reasons, and leaves the rest to unlockedmigrationcontroller.DecodeError.
func DecodeError(data []byte) error {
	if len(data) >= 4 {
		var sel abi.Selector
		copy(sel[:], data[:4])

		if sel == errNameNotLocked.Selector() || sel == errFrozenTokenApproval.Selector() {
			sentinel, decoder := ErrNameNotLocked, errNameNotLocked
			if sel == errFrozenTokenApproval.Selector() {
				sentinel, decoder = ErrFrozenTokenApproval, errFrozenTokenApproval
			}
			vals, err := decoder.Decode(data)
			if err != nil {
				return sentinel
			}
			tokenID, ok := vals[0].(*big.Int)
			if !ok {
				return sentinel
			}
			return unlockedmigrationcontroller.NewTokenError(sentinel, tokenID)
		}

		if reason, err := abi.DecodeRevert(data); err == nil {
			if hexData, ok := strings.CutPrefix(reason, unlockedmigrationcontroller.WrappedErrorPrefix); ok {
				if inner, err := encoding.Hex.Decode(hexData); err == nil && len(inner) >= 4 {
					return DecodeError(inner)
				}
			}
		}
	}

	return unlockedmigrationcontroller.DecodeError(data)
}

// MapRevertError maps a revert in err to DecodeError's result, keeping err in the chain and leaving empty revert data as is.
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

	return fmt.Errorf("%w: %w", DecodeError(data), err)
}
