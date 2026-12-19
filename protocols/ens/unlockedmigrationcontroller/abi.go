package unlockedmigrationcontroller

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/permissionedregistry"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip137"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1155"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// Interface ids the controller reports through supportsInterface, besides ERC-165.
var (
	IERC1155ReceiverID = [4]byte{0x4e, 0x23, 0x12, 0xe0}
	IERC721ReceiverID  = [4]byte{0x15, 0x0b, 0x7a, 0x02}
	IContractNamerID   = [4]byte{0x6f, 0x3f, 0xf7, 0x26}
)

// WrappedErrorPrefix starts the Error(string) reason the controller wraps typed errors in, so they survive the NameWrapper's ERC-1155 callback.
const WrappedErrorPrefix = "WrappedError::0x"

var (
	migrationDataT = abi.Tuple(abi.String, abi.Address, abi.Address, abi.Address)

	nameWrapperFn     = abi.NewFunction("NAME_WRAPPER", nil, abi.NewTypes(abi.Address))
	graveyardFn       = abi.NewFunction("GRAVEYARD", nil, abi.NewTypes(abi.Address))
	ethRegistryFn     = abi.NewFunction("ETH_REGISTRY", nil, abi.NewTypes(abi.Address))
	contractNamerFn   = abi.NewFunction("CONTRACT_NAMER", nil, abi.NewTypes(abi.Address))
	isContractNamerFn = abi.NewFunction("isContractNamer", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))

	migrationDataArgs      = abi.NewTypes(migrationDataT)
	migrationDataBatchArgs = abi.NewTypes(abi.Slice(migrationDataT))

	errInvalidData               = abi.NewError("InvalidData", nil)
	errInvalidOwner              = abi.NewError("InvalidOwner", nil)
	errNameDataMismatch          = abi.NewError("NameDataMismatch", abi.NewTypes(abi.Uint256))
	errNameIsLocked              = abi.NewError("NameIsLocked", abi.NewTypes(abi.Uint256))
	errUnauthorizedCaller        = abi.NewError("UnauthorizedCaller", abi.NewTypes(abi.Address))
	errERC1155InvalidArrayLength = abi.NewError("ERC1155InvalidArrayLength", abi.NewTypes(abi.Uint256, abi.Uint256))
)

var (
	ErrInvalidData        = errors.New("invalid migration data")
	ErrInvalidOwner       = errors.New("invalid owner")
	ErrNameDataMismatch   = errors.New("name data mismatch")
	ErrNameIsLocked       = errors.New("name is locked")
	ErrUnauthorizedCaller = errors.New("unauthorized caller")
	ErrInvalidArrayLength = errors.New("invalid array length")
	ErrUnknown            = errors.New("unknown revert")
)

// UnwrappedTokenID returns the v1 BaseRegistrar token id of label: its labelhash.
func UnwrappedTokenID(label string) *big.Int {
	return new(big.Int).SetBytes(eip137.Labelhash(label).Bytes())
}

// WrappedTokenID returns the v1 NameWrapper token id of label: the namehash of label.eth.
func WrappedTokenID(label string) *big.Int {
	return new(big.Int).SetBytes(eip137.Namehash(label + ".eth").Bytes())
}

// EncodeMigrationData returns abi.encode(md), the data an unwrapped or single wrapped transfer carries.
func EncodeMigrationData(md *MigrationData) ([]byte, error) {
	if err := md.Validate(); err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: encodeMigrationData: %w", err)
	}
	data, err := abi.Pack(migrationDataArgs, []any{md.Label, md.Owner, md.Subregistry, md.Resolver})
	if err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: encodeMigrationData: %w", err)
	}
	return data, nil
}

// EncodeMigrationDataBatch returns abi.encode(mds), the data a batch wrapped transfer carries.
func EncodeMigrationDataBatch(mds []MigrationData) ([]byte, error) {
	tuples := make([]any, len(mds))
	for i, md := range mds {
		if err := md.Validate(); err != nil {
			return nil, fmt.Errorf("unlockedmigrationcontroller: encodeMigrationDataBatch: data[%d]: %w", i, err)
		}
		tuples[i] = []any{md.Label, md.Owner, md.Subregistry, md.Resolver}
	}
	data, err := abi.Pack(migrationDataBatchArgs, tuples)
	if err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: encodeMigrationDataBatch: %w", err)
	}
	return data, nil
}

// EncodeMigrateUnwrapped returns the BaseRegistrar safeTransferFrom(from, controller, labelhash, data) calldata that migrates md.
func EncodeMigrateUnwrapped(from, controller *types.Address, md *MigrationData) ([]byte, error) {
	data, err := EncodeMigrationData(md)
	if err != nil {
		return nil, err
	}
	calldata, err := erc721.EncodeSafeTransferFromWithData(from, controller, UnwrappedTokenID(md.Label), data)
	if err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: encodeMigrateUnwrapped: %w", err)
	}
	return calldata, nil
}

// EncodeMigrateWrapped returns the NameWrapper safeTransferFrom(from, controller, namehash, 1, data) calldata that migrates md.
func EncodeMigrateWrapped(from, controller *types.Address, md *MigrationData) ([]byte, error) {
	data, err := EncodeMigrationData(md)
	if err != nil {
		return nil, err
	}
	calldata, err := erc1155.EncodeSafeTransferFrom(from, controller, WrappedTokenID(md.Label), big.NewInt(1), data)
	if err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: encodeMigrateWrapped: %w", err)
	}
	return calldata, nil
}

// EncodeMigrateWrappedBatch returns the NameWrapper safeBatchTransferFrom calldata that migrates every md in one transfer.
func EncodeMigrateWrappedBatch(from, controller *types.Address, mds []MigrationData) ([]byte, error) {
	data, err := EncodeMigrationDataBatch(mds)
	if err != nil {
		return nil, err
	}
	ids, values := make([]*big.Int, len(mds)), make([]*big.Int, len(mds))
	for i, md := range mds {
		ids[i], values[i] = WrappedTokenID(md.Label), big.NewInt(1)
	}
	calldata, err := erc1155.EncodeSafeBatchTransferFrom(from, controller, ids, values, data)
	if err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: encodeMigrateWrappedBatch: %w", err)
	}
	return calldata, nil
}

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

// EncodeContractNamer returns the calldata for CONTRACT_NAMER().
func EncodeContractNamer() []byte {
	return contractNamerFn.SelectorBytes()
}

// DecodeAddress decodes the address the immutable getters return.
func DecodeAddress(data []byte) (*types.Address, error) {
	v, err := nameWrapperFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: decodeAddress: %w", err)
	}
	return v, nil
}

// EncodeIsContractNamer returns the calldata for isContractNamer(namer).
func EncodeIsContractNamer(namer *types.Address) ([]byte, error) {
	calldata, err := isContractNamerFn.EncodeCall(namer)
	if err != nil {
		return nil, fmt.Errorf("unlockedmigrationcontroller: encodeIsContractNamer: %w", err)
	}
	return calldata, nil
}

// DecodeIsContractNamer decodes isContractNamer's bool.
func DecodeIsContractNamer(data []byte) (bool, error) {
	v, err := isContractNamerFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("unlockedmigrationcontroller: decodeIsContractNamer: %w", err)
	}
	return v, nil
}

// DecodeError unwraps WrappedError reasons, maps the controller's errors to typed errors and the v2 registry's to permissionedregistry's.
func DecodeError(data []byte) error {
	if len(data) < 4 {
		return fmt.Errorf("%w: 0x%x", ErrUnknown, data)
	}

	var sel abi.Selector
	copy(sel[:], data[:4])

	switch sel {
	case errInvalidData.Selector():
		return ErrInvalidData
	case errInvalidOwner.Selector():
		return ErrInvalidOwner
	case errNameDataMismatch.Selector(), errNameIsLocked.Selector():
		sentinel, decoder := ErrNameDataMismatch, errNameDataMismatch
		if sel == errNameIsLocked.Selector() {
			sentinel, decoder = ErrNameIsLocked, errNameIsLocked
		}
		vals, err := decoder.Decode(data)
		if err != nil {
			return sentinel
		}
		tokenID, ok := vals[0].(*big.Int)
		if !ok {
			return sentinel
		}
		return NewTokenError(sentinel, tokenID)
	case errUnauthorizedCaller.Selector():
		vals, err := errUnauthorizedCaller.Decode(data)
		if err != nil {
			return ErrUnauthorizedCaller
		}
		caller, ok := vals[0].(*types.Address)
		if !ok {
			return ErrUnauthorizedCaller
		}
		return NewUnauthorizedCallerError(caller)
	case errERC1155InvalidArrayLength.Selector():
		return ErrInvalidArrayLength
	}

	if reason, err := abi.DecodeRevert(data); err == nil {
		if hexData, ok := strings.CutPrefix(reason, WrappedErrorPrefix); ok {
			if inner, err := encoding.Hex.Decode(hexData); err == nil && len(inner) >= 4 {
				return DecodeError(inner)
			}
		}
		return fmt.Errorf("%w: %s", ErrUnknown, reason)
	}

	if mapped := permissionedregistry.DecodeError(data); !errors.Is(mapped, permissionedregistry.ErrUnknown) {
		return mapped
	}
	return fmt.Errorf("%w: 0x%x", ErrUnknown, data)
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
