package reverseregistraradapter

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/reverseregistrar"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// Interface ids the adapter reports through supportsInterface, besides ERC-165.
var (
	IReverseRegistrarAdapterID = [4]byte{0x7d, 0xee, 0xbf, 0x61}
	IContractNamerID           = [4]byte{0x6f, 0x3f, 0xf7, 0x26}
)

var (
	claimFn                = abi.NewFunction("claim", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Bytes32))
	claimWithHCAFn         = abi.NewFunction("claimWithHCA", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Bytes32))
	reverseRegistrarFn     = abi.NewFunction("REVERSE_REGISTRAR", nil, abi.NewTypes(abi.Address))
	standaloneHCAFactoryFn = abi.NewFunction("STANDALONE_HCA_FACTORY", nil, abi.NewTypes(abi.Address))
	contractNamerFn        = abi.NewFunction("CONTRACT_NAMER", nil, abi.NewTypes(abi.Address))
	isContractNamerFn      = abi.NewFunction("isContractNamer", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))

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

// EncodeClaim returns the calldata for claim(account, resolver).
func EncodeClaim(account, resolver *types.Address) ([]byte, error) {
	calldata, err := claimFn.EncodeCall(account, resolver)
	if err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: encodeClaim: %w", err)
	}
	return calldata, nil
}

// EncodeClaimWithHCA returns the calldata for claimWithHCA(account, resolver).
func EncodeClaimWithHCA(account, resolver *types.Address) ([]byte, error) {
	calldata, err := claimWithHCAFn.EncodeCall(account, resolver)
	if err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: encodeClaimWithHCA: %w", err)
	}
	return calldata, nil
}

// DecodeNode decodes the reverse node claim and claimWithHCA return.
func DecodeNode(data []byte) (*types.Hash, error) {
	v, err := claimFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: decodeNode: %w", err)
	}
	return types.NewHashFromBytes(v), nil
}

// EncodeReverseRegistrar returns the calldata for REVERSE_REGISTRAR().
func EncodeReverseRegistrar() []byte {
	return reverseRegistrarFn.SelectorBytes()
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
	v, err := reverseRegistrarFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: decodeAddress: %w", err)
	}
	return v, nil
}

// EncodeIsContractNamer returns the calldata for isContractNamer(namer).
func EncodeIsContractNamer(namer *types.Address) ([]byte, error) {
	calldata, err := isContractNamerFn.EncodeCall(namer)
	if err != nil {
		return nil, fmt.Errorf("reverseregistraradapter: encodeIsContractNamer: %w", err)
	}
	return calldata, nil
}

// DecodeIsContractNamer decodes isContractNamer's bool.
func DecodeIsContractNamer(data []byte) (bool, error) {
	v, err := isContractNamerFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("reverseregistraradapter: decodeIsContractNamer: %w", err)
	}
	return v, nil
}

// DecodeError maps adapter revert data to typed errors and falls back to reverseregistrar's mapping for other reverts.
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

	mapped := reverseregistrar.DecodeError(data)
	if errors.Is(mapped, reverseregistrar.ErrUnknown) {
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
