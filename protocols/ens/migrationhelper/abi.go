package migrationhelper

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/lockedmigrationcontroller"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/universalresolver"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/unlockedmigrationcontroller"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var (
	migrationDataT = abi.Tuple(abi.String, abi.Address, abi.Address, abi.Address)

	rootRegistryFn       = abi.NewFunction("ROOT_REGISTRY", nil, abi.NewTypes(abi.Address))
	unlockedControllerFn = abi.NewFunction("UNLOCKED_CONTROLLER", nil, abi.NewTypes(abi.Address))
	lockedControllerFn   = abi.NewFunction("LOCKED_CONTROLLER", nil, abi.NewTypes(abi.Address))
	nameWrapperFn        = abi.NewFunction("NAME_WRAPPER", nil, abi.NewTypes(abi.Address))
	contractNamerFn      = abi.NewFunction("CONTRACT_NAMER", nil, abi.NewTypes(abi.Address))
	isContractNamerFn    = abi.NewFunction("isContractNamer", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	migrateFn            = abi.NewFunction("migrate", abi.NewTypes(
		abi.Slice(migrationDataT),
		abi.Slice(abi.Slice(migrationDataT)),
		abi.Slice(abi.Slice(migrationDataT)),
		abi.Slice(abi.Tuple(abi.Bytes, abi.Slice(abi.Slice(migrationDataT)))),
	), nil)

	errWrappedOwnerMismatch = abi.NewError("WrappedOwnerMismatch", abi.NewTypes(abi.Uint256))
	errParentNotMigrated    = abi.NewError("ParentNotMigrated", abi.NewTypes(abi.Bytes))
	errNotApprovedOperator  = abi.NewError("NotApprovedOperator", abi.NewTypes(abi.Address, abi.Address))
	errResolutionError      = abi.NewError("ResolutionError", abi.NewTypes(abi.Address, abi.Bytes))
)

var (
	ErrWrappedOwnerMismatch = errors.New("wrapped owner mismatch")
	ErrParentNotMigrated    = errors.New("parent not migrated")
	ErrNotApprovedOperator  = errors.New("not approved operator")
)

// EncodeMigrate returns the calldata for migrate(unwrapped, unlockedGroups, lockedGroups, lockedChildrenGroups), DNS-encoding each parent name.
func EncodeMigrate(unwrapped []*unlockedmigrationcontroller.MigrationData, unlockedGroups, lockedGroups [][]*unlockedmigrationcontroller.MigrationData, lockedChildren []*LockedChildren) ([]byte, error) {
	for i, md := range unwrapped {
		if err := md.Validate(); err != nil {
			return nil, fmt.Errorf("migrationhelper: encodeMigrate: unwrapped[%d]: %w", i, err)
		}
	}
	if err := validateGroups(unlockedGroups); err != nil {
		return nil, fmt.Errorf("migrationhelper: encodeMigrate: unlockedGroups%w", err)
	}
	if err := validateGroups(lockedGroups); err != nil {
		return nil, fmt.Errorf("migrationhelper: encodeMigrate: lockedGroups%w", err)
	}
	for i, children := range lockedChildren {
		if err := children.Validate(); err != nil {
			return nil, fmt.Errorf("migrationhelper: encodeMigrate: lockedChildren[%d]: %w", i, err)
		}
	}

	tuple := func(md *unlockedmigrationcontroller.MigrationData) []any {
		return []any{md.Label, md.Owner, md.Subregistry, md.Resolver}
	}
	groupTuples := func(groups [][]*unlockedmigrationcontroller.MigrationData) []any {
		out := make([]any, len(groups))
		for i, group := range groups {
			mds := make([]any, len(group))
			for j, md := range group {
				mds[j] = tuple(md)
			}
			out[i] = mds
		}
		return out
	}

	unwrappedTuples := make([]any, len(unwrapped))
	for i, md := range unwrapped {
		unwrappedTuples[i] = tuple(md)
	}
	childrenTuples := make([]any, len(lockedChildren))
	for i, children := range lockedChildren {
		parent, err := universalresolver.EncodeName(children.ParentName)
		if err != nil {
			return nil, fmt.Errorf("migrationhelper: encodeMigrate: lockedChildren[%d]: %w", i, err)
		}
		childrenTuples[i] = []any{parent, groupTuples(children.Groups)}
	}

	calldata, err := migrateFn.EncodeCall(unwrappedTuples, groupTuples(unlockedGroups), groupTuples(lockedGroups), childrenTuples)
	if err != nil {
		return nil, fmt.Errorf("migrationhelper: encodeMigrate: %w", err)
	}
	return calldata, nil
}

// EncodeRootRegistry returns the calldata for ROOT_REGISTRY().
func EncodeRootRegistry() []byte {
	return rootRegistryFn.SelectorBytes()
}

// EncodeUnlockedController returns the calldata for UNLOCKED_CONTROLLER().
func EncodeUnlockedController() []byte {
	return unlockedControllerFn.SelectorBytes()
}

// EncodeLockedController returns the calldata for LOCKED_CONTROLLER().
func EncodeLockedController() []byte {
	return lockedControllerFn.SelectorBytes()
}

// EncodeNameWrapper returns the calldata for NAME_WRAPPER().
func EncodeNameWrapper() []byte {
	return nameWrapperFn.SelectorBytes()
}

// EncodeContractNamer returns the calldata for CONTRACT_NAMER().
func EncodeContractNamer() []byte {
	return contractNamerFn.SelectorBytes()
}

// DecodeAddress decodes the address the immutable getters return.
func DecodeAddress(data []byte) (*types.Address, error) {
	v, err := rootRegistryFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("migrationhelper: decodeAddress: %w", err)
	}
	return v, nil
}

// EncodeIsContractNamer returns the calldata for isContractNamer(namer).
func EncodeIsContractNamer(namer *types.Address) ([]byte, error) {
	calldata, err := isContractNamerFn.EncodeCall(namer)
	if err != nil {
		return nil, fmt.Errorf("migrationhelper: encodeIsContractNamer: %w", err)
	}
	return calldata, nil
}

// DecodeIsContractNamer decodes isContractNamer's bool.
func DecodeIsContractNamer(data []byte) (bool, error) {
	v, err := isContractNamerFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("migrationhelper: decodeIsContractNamer: %w", err)
	}
	return v, nil
}

// DecodeError maps the helper's own errors (ResolutionError as universalresolver's) to typed errors and leaves the controllers' and registries' reverts to lockedmigrationcontroller.DecodeError.
func DecodeError(data []byte) error {
	if len(data) < 4 {
		return lockedmigrationcontroller.DecodeError(data)
	}

	var sel abi.Selector
	copy(sel[:], data[:4])

	switch sel {
	case errWrappedOwnerMismatch.Selector():
		vals, err := errWrappedOwnerMismatch.Decode(data)
		if err != nil {
			return ErrWrappedOwnerMismatch
		}
		tokenID, ok := vals[0].(*big.Int)
		if !ok {
			return ErrWrappedOwnerMismatch
		}
		return unlockedmigrationcontroller.NewTokenError(ErrWrappedOwnerMismatch, tokenID)
	case errParentNotMigrated.Selector():
		vals, err := errParentNotMigrated.Decode(data)
		if err != nil {
			return ErrParentNotMigrated
		}
		name, ok := vals[0].([]byte)
		if !ok {
			return ErrParentNotMigrated
		}
		return NewParentNotMigratedError(name)
	case errNotApprovedOperator.Selector():
		vals, err := errNotApprovedOperator.Decode(data)
		if err != nil {
			return ErrNotApprovedOperator
		}
		nft, ok := vals[0].(*types.Address)
		if !ok {
			return ErrNotApprovedOperator
		}
		owner, ok := vals[1].(*types.Address)
		if !ok {
			return ErrNotApprovedOperator
		}
		return NewNotApprovedOperatorError(nft, owner)
	case errResolutionError.Selector():
		return universalresolver.DecodeError(data)
	}

	return lockedmigrationcontroller.DecodeError(data)
}

// MapRevertError maps a revert in err to DecodeError's result, keeping err in the chain; empty revert data is left as is.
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
