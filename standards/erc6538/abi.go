package erc6538

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var (
	registerKeysFn         = abi.NewFunction("registerKeys", abi.NewTypes(abi.Uint256, abi.Bytes), nil)
	registerKeysOnBehalfFn = abi.NewFunction("registerKeysOnBehalf", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes, abi.Bytes), nil)
	incrementNonceFn       = abi.NewFunction("incrementNonce", nil, nil)
	domainSeparatorFn      = abi.NewFunction("DOMAIN_SEPARATOR", nil, abi.NewTypes(abi.Bytes32))
	stealthMetaAddressOfFn = abi.NewFunction("stealthMetaAddressOf", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Bytes))
	entryTypeHashFn        = abi.NewFunction("ERC6538REGISTRY_ENTRY_TYPE_HASH", nil, abi.NewTypes(abi.Bytes32))
	nonceOfFn              = abi.NewFunction("nonceOf", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
)

var (
	stealthMetaAddressSetEvent = abi.NewEvent("StealthMetaAddressSet", []abi.EventParam{{Type: abi.Address, Indexed: true}, {Type: abi.Uint256, Indexed: true}, {Type: abi.Bytes}}, false)
	nonceIncrementedEvent      = abi.NewEvent("NonceIncremented", []abi.EventParam{{Type: abi.Address, Indexed: true}, {Type: abi.Uint256}}, false)
)

var errInvalidSignature = abi.NewError("ERC6538Registry__InvalidSignature", nil)

// ErrInvalidSignature is ERC6538Registry__InvalidSignature, raised only when a contract registrant rejects the signature, while a bad EOA signature reverts without data.
var (
	ErrInvalidSignature = errors.New("invalid signature")
	ErrUnknown          = errors.New("unknown revert")
)

// RegistryEntryTypehash is keccak256("Erc6538RegistryEntry(uint256 schemeId,bytes stealthMetaAddress,uint256 nonce)").
var RegistryEntryTypehash = types.MustNewHashFromHex("0xad167d3025c204a322703b7e9c41f6179d0d174570f484391f50080b960d41d6")

// EncodeRegisterKeys returns the calldata for registerKeys(schemeId, stealthMetaAddress).
func EncodeRegisterKeys(schemeID *big.Int, stealthMetaAddress []byte) ([]byte, error) {
	if stealthMetaAddress == nil {
		stealthMetaAddress = []byte{}
	}
	data, err := registerKeysFn.EncodeCall(schemeID, stealthMetaAddress)
	if err != nil {
		return nil, fmt.Errorf("erc6538: encodeRegisterKeys: %w", err)
	}
	return data, nil
}

// EncodeRegisterKeysOnBehalf returns the calldata for registerKeysOnBehalf(registrant, schemeId, signature, stealthMetaAddress).
func EncodeRegisterKeysOnBehalf(registrant *types.Address, schemeID *big.Int, signature, stealthMetaAddress []byte) ([]byte, error) {
	if signature == nil {
		signature = []byte{}
	}
	if stealthMetaAddress == nil {
		stealthMetaAddress = []byte{}
	}
	data, err := registerKeysOnBehalfFn.EncodeCall(registrant, schemeID, signature, stealthMetaAddress)
	if err != nil {
		return nil, fmt.Errorf("erc6538: encodeRegisterKeysOnBehalf: %w", err)
	}
	return data, nil
}

// EncodeIncrementNonce returns the calldata for incrementNonce().
func EncodeIncrementNonce() []byte {
	data, _ := incrementNonceFn.EncodeCall()
	return data
}

// EncodeDomainSeparator returns the calldata for DOMAIN_SEPARATOR().
func EncodeDomainSeparator() []byte {
	data, _ := domainSeparatorFn.EncodeCall()
	return data
}

// EncodeEntryTypeHash returns the calldata for ERC6538REGISTRY_ENTRY_TYPE_HASH().
func EncodeEntryTypeHash() []byte {
	data, _ := entryTypeHashFn.EncodeCall()
	return data
}

// EncodeStealthMetaAddressOf returns the calldata for stealthMetaAddressOf(registrant, schemeId).
func EncodeStealthMetaAddressOf(registrant *types.Address, schemeID *big.Int) ([]byte, error) {
	data, err := stealthMetaAddressOfFn.EncodeCall(registrant, schemeID)
	if err != nil {
		return nil, fmt.Errorf("erc6538: encodeStealthMetaAddressOf: %w", err)
	}
	return data, nil
}

// EncodeNonceOf returns the calldata for nonceOf(registrant).
func EncodeNonceOf(registrant *types.Address) ([]byte, error) {
	data, err := nonceOfFn.EncodeCall(registrant)
	if err != nil {
		return nil, fmt.Errorf("erc6538: encodeNonceOf: %w", err)
	}
	return data, nil
}

// DecodeBytes32 decodes the bytes32 returned by DOMAIN_SEPARATOR or ERC6538REGISTRY_ENTRY_TYPE_HASH.
func DecodeBytes32(data []byte) (*types.Hash, error) {
	vals, err := domainSeparatorFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("erc6538: decodeBytes32: %w", err)
	}
	h, ok := vals[0].([]byte)
	if !ok {
		return nil, fmt.Errorf("erc6538: decodeBytes32: unexpected decoded type %T", vals[0])
	}
	return types.NewHashFromBytes(h), nil
}

// DecodeStealthMetaAddressOf decodes stealthMetaAddressOf's bytes, which are empty when nothing is registered.
func DecodeStealthMetaAddressOf(data []byte) ([]byte, error) {
	vals, err := stealthMetaAddressOfFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("erc6538: decodeStealthMetaAddressOf: %w", err)
	}
	b, ok := vals[0].([]byte)
	if !ok {
		return nil, fmt.Errorf("erc6538: decodeStealthMetaAddressOf: unexpected decoded type %T", vals[0])
	}
	return b, nil
}

// DecodeNonceOf decodes nonceOf's uint256.
func DecodeNonceOf(data []byte) (*big.Int, error) {
	vals, err := nonceOfFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("erc6538: decodeNonceOf: %w", err)
	}
	n, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("erc6538: decodeNonceOf: unexpected decoded type %T", vals[0])
	}
	return n, nil
}

// DecodeError maps revert data to ErrInvalidSignature, or wraps it in ErrUnknown.
func DecodeError(data []byte) error {
	if len(data) >= 4 && abi.Selector(data[:4]) == errInvalidSignature.Selector() {
		return ErrInvalidSignature
	}
	return fmt.Errorf("%w: %s", ErrUnknown, encoding.Hex.EncodePrefixed(data))
}

// MapRevertError wraps a known registry revert in err with its sentinel and returns anything else unchanged.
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
	if errors.Is(decoded, ErrUnknown) {
		return err
	}
	return fmt.Errorf("%w: %w", decoded, err)
}
