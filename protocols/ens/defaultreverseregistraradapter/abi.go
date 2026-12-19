package defaultreverseregistraradapter

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/defaultreverseregistrar"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// Interface ids the adapter reports through supportsInterface, besides ERC-165.
var (
	IDefaultReverseRegistrarAdapterID = [4]byte{0x1c, 0x94, 0x67, 0x34}
	IContractNamerID                  = [4]byte{0x6f, 0x3f, 0xf7, 0x26}
)

var (
	setNameFn                 = abi.NewFunction("setName", abi.NewTypes(abi.Address, abi.String), nil)
	setNameWithHCAFn          = abi.NewFunction("setNameWithHCA", abi.NewTypes(abi.Address, abi.String), nil)
	defaultReverseRegistrarFn = abi.NewFunction("DEFAULT_REVERSE_REGISTRAR", nil, abi.NewTypes(abi.Address))
	standaloneHCAFactoryFn    = abi.NewFunction("STANDALONE_HCA_FACTORY", nil, abi.NewTypes(abi.Address))
	contractNamerFn           = abi.NewFunction("CONTRACT_NAMER", nil, abi.NewTypes(abi.Address))
	isContractNamerFn         = abi.NewFunction("isContractNamer", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))

	errUnauthorizedNamer       = abi.NewError("UnauthorizedNamer", abi.NewTypes(abi.Address))
	errHCADeploymentNotTrusted = abi.NewError("HCADeploymentNotTrusted", abi.NewTypes(abi.Address))
	errHCAOwnerMismatch        = abi.NewError("HCAOwnerMismatch", abi.NewTypes(abi.Address, abi.Address))
)

var (
	ErrUnauthorizedNamer       = errors.New("unauthorized namer")
	ErrHCADeploymentNotTrusted = errors.New("hca deployment not trusted")
	ErrHCAOwnerMismatch        = errors.New("hca owner mismatch")
	ErrUnknown                 = errors.New("unknown revert")
)

// EncodeSetName returns the calldata for setName(account, name).
func EncodeSetName(account *types.Address, name string) ([]byte, error) {
	calldata, err := setNameFn.EncodeCall(account, name)
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistraradapter: encodeSetName: %w", err)
	}
	return calldata, nil
}

// EncodeSetNameWithHCA returns the calldata for setNameWithHCA(account, name).
func EncodeSetNameWithHCA(account *types.Address, name string) ([]byte, error) {
	calldata, err := setNameWithHCAFn.EncodeCall(account, name)
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistraradapter: encodeSetNameWithHCA: %w", err)
	}
	return calldata, nil
}

// EncodeDefaultReverseRegistrar returns the calldata for DEFAULT_REVERSE_REGISTRAR().
func EncodeDefaultReverseRegistrar() []byte {
	return defaultReverseRegistrarFn.SelectorBytes()
}

// EncodeStandaloneHCAFactory returns the calldata for STANDALONE_HCA_FACTORY().
func EncodeStandaloneHCAFactory() []byte {
	return standaloneHCAFactoryFn.SelectorBytes()
}

// EncodeContractNamer returns the calldata for CONTRACT_NAMER().
func EncodeContractNamer() []byte {
	return contractNamerFn.SelectorBytes()
}

// DecodeAddress decodes the address the immutable getters return.
func DecodeAddress(data []byte) (*types.Address, error) {
	v, err := defaultReverseRegistrarFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistraradapter: decodeAddress: %w", err)
	}
	return v, nil
}

// EncodeIsContractNamer returns the calldata for isContractNamer(namer).
func EncodeIsContractNamer(namer *types.Address) ([]byte, error) {
	calldata, err := isContractNamerFn.EncodeCall(namer)
	if err != nil {
		return nil, fmt.Errorf("defaultreverseregistraradapter: encodeIsContractNamer: %w", err)
	}
	return calldata, nil
}

// DecodeIsContractNamer decodes isContractNamer's bool.
func DecodeIsContractNamer(data []byte) (bool, error) {
	v, err := isContractNamerFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("defaultreverseregistraradapter: decodeIsContractNamer: %w", err)
	}
	return v, nil
}

// DecodeError maps adapter revert data to typed errors and falls back to defaultreverseregistrar's mapping for other reverts.
func DecodeError(data []byte) error {
	if len(data) < 4 {
		return fmt.Errorf("%w: 0x%x", ErrUnknown, data)
	}

	var sel abi.Selector
	copy(sel[:], data[:4])

	switch sel {
	case errUnauthorizedNamer.Selector(), errHCADeploymentNotTrusted.Selector():
		sentinel, decoder := ErrUnauthorizedNamer, errUnauthorizedNamer
		if sel == errHCADeploymentNotTrusted.Selector() {
			sentinel, decoder = ErrHCADeploymentNotTrusted, errHCADeploymentNotTrusted
		}
		vals, err := decoder.Decode(data)
		if err != nil {
			return sentinel
		}
		addr, ok := vals[0].(*types.Address)
		if !ok {
			return sentinel
		}
		return NewAddressError(sentinel, addr)
	case errHCAOwnerMismatch.Selector():
		vals, err := errHCAOwnerMismatch.Decode(data)
		if err != nil {
			return ErrHCAOwnerMismatch
		}
		account, ok := vals[0].(*types.Address)
		if !ok {
			return ErrHCAOwnerMismatch
		}
		hcaOwner, ok := vals[1].(*types.Address)
		if !ok {
			return ErrHCAOwnerMismatch
		}
		return NewHCAOwnerMismatchError(account, hcaOwner)
	}

	mapped := defaultreverseregistrar.DecodeError(data)
	if errors.Is(mapped, defaultreverseregistrar.ErrUnknown) {
		return fmt.Errorf("%w: 0x%x", ErrUnknown, data)
	}
	return mapped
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
