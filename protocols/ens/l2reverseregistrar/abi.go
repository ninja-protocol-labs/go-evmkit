package l2reverseregistrar

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/defaultreverseregistrar"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip191"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// Interface ids the L2ReverseRegistrar reports through supportsInterface, besides ERC-165.
var (
	IL2ReverseRegistrarID         = [4]byte{0x57, 0x05, 0x75, 0x88}
	IStandaloneReverseRegistrarID = defaultreverseregistrar.IStandaloneReverseRegistrarID
)

// MaxSignatureExpiry is how far past the current block timestamp a signature expiry may be, in seconds.
const MaxSignatureExpiry = defaultreverseregistrar.MaxSignatureExpiry

var (
	setNameFn                        = abi.NewFunction("setName", abi.NewTypes(abi.String), nil)
	setNameForAddrFn                 = abi.NewFunction("setNameForAddr", abi.NewTypes(abi.Address, abi.String), nil)
	setNameForAddrWithSignatureFn    = abi.NewFunction("setNameForAddrWithSignature", abi.NewTypes(abi.Address, abi.Uint256, abi.String, abi.Slice(abi.Uint256), abi.Bytes), nil)
	setNameForOwnableWithSignatureFn = abi.NewFunction("setNameForOwnableWithSignature", abi.NewTypes(abi.Address, abi.Address, abi.Uint256, abi.String, abi.Slice(abi.Uint256), abi.Bytes), nil)
	nameForAddrFn                    = abi.NewFunction("nameForAddr", abi.NewTypes(abi.Address), abi.NewTypes(abi.String))
	coinTypeFn                       = abi.NewFunction("coinType", nil, abi.NewTypes(abi.Uint256))

	errUnauthorised       = abi.NewError("Unauthorised", nil)
	errNotOwnerOfContract = abi.NewError("NotOwnerOfContract", nil)
	errCoinTypeNotFound   = abi.NewError("CoinTypeNotFound", nil)

	errInvalidSignature       = abi.NewError("InvalidSignature", nil)
	errSignatureExpired       = abi.NewError("SignatureExpired", nil)
	errSignatureExpiryTooHigh = abi.NewError("SignatureExpiryTooHigh", nil)
)

// Events from IStandaloneReverseRegistrar, for decoding logs via Event.Decode.
var nameForAddrChangedEvent = abi.NewEvent("NameForAddrChanged", []abi.EventParam{
	{Type: abi.Address, Indexed: true},
	{Type: abi.String},
}, false)

// Signature sentinels are shared with defaultreverseregistrar, whose SignatureUtils reverts the same errors.
var (
	ErrUnauthorised           = errors.New("unauthorised")
	ErrNotOwnerOfContract     = errors.New("not owner of contract")
	ErrCoinTypeNotFound       = errors.New("coin type not found")
	ErrInvalidSignature       = defaultreverseregistrar.ErrInvalidSignature
	ErrSignatureExpired       = defaultreverseregistrar.ErrSignatureExpired
	ErrSignatureExpiryTooHigh = defaultreverseregistrar.ErrSignatureExpiryTooHigh
	ErrUnknown                = errors.New("unknown revert")
)

// SetNameForAddrHash is the EIP-191 digest addr signs for setNameForAddrWithSignature on contract, which ERC-1271 and ERC-6492 signers sign too.
func SetNameForAddrHash(contract, addr *types.Address, signatureExpiry uint64, name string, coinTypes []*big.Int) (*types.Hash, error) {
	if contract == nil || addr == nil {
		return nil, errors.New("l2reverseregistrar: setNameForAddrHash: contract or addr is nil")
	}
	packed := make([]byte, 0, 20+4+20+32+len(name)+32*len(coinTypes))
	packed = append(packed, contract.Bytes()...)
	packed = append(packed, setNameForAddrWithSignatureFn.SelectorBytes()...)
	packed = append(packed, addr.Bytes()...)
	packed = append(packed, new(big.Int).SetUint64(signatureExpiry).FillBytes(make([]byte, 32))...)
	packed = append(packed, name...)
	for i, ct := range coinTypes {
		if ct == nil || ct.Sign() < 0 || ct.BitLen() > 256 {
			return nil, fmt.Errorf("l2reverseregistrar: setNameForAddrHash: coinTypes[%d] is not a uint256", i)
		}
		packed = append(packed, ct.FillBytes(make([]byte, 32))...)
	}
	return eip191.Hash(core.Keccak256(packed).Bytes()), nil
}

// SetNameForOwnableHash is the EIP-191 digest owner signs for setNameForOwnableWithSignature naming contractAddr on contract.
func SetNameForOwnableHash(contract, contractAddr, owner *types.Address, signatureExpiry uint64, name string, coinTypes []*big.Int) (*types.Hash, error) {
	if contract == nil || contractAddr == nil || owner == nil {
		return nil, errors.New("l2reverseregistrar: setNameForOwnableHash: contract, contractAddr or owner is nil")
	}
	packed := make([]byte, 0, 20+4+20+20+32+len(name)+32*len(coinTypes))
	packed = append(packed, contract.Bytes()...)
	packed = append(packed, setNameForOwnableWithSignatureFn.SelectorBytes()...)
	packed = append(packed, contractAddr.Bytes()...)
	packed = append(packed, owner.Bytes()...)
	packed = append(packed, new(big.Int).SetUint64(signatureExpiry).FillBytes(make([]byte, 32))...)
	packed = append(packed, name...)
	for i, ct := range coinTypes {
		if ct == nil || ct.Sign() < 0 || ct.BitLen() > 256 {
			return nil, fmt.Errorf("l2reverseregistrar: setNameForOwnableHash: coinTypes[%d] is not a uint256", i)
		}
		packed = append(packed, ct.FillBytes(make([]byte, 32))...)
	}
	return eip191.Hash(core.Keccak256(packed).Bytes()), nil
}

// EncodeSetName returns the calldata for setName(name), naming the caller.
func EncodeSetName(name string) ([]byte, error) {
	calldata, err := setNameFn.EncodeCall(name)
	if err != nil {
		return nil, fmt.Errorf("l2reverseregistrar: encodeSetName: %w", err)
	}
	return calldata, nil
}

// EncodeSetNameForAddr returns the calldata for setNameForAddr(addr, name), which addr itself or the owner of contract addr may send.
func EncodeSetNameForAddr(addr *types.Address, name string) ([]byte, error) {
	calldata, err := setNameForAddrFn.EncodeCall(addr, name)
	if err != nil {
		return nil, fmt.Errorf("l2reverseregistrar: encodeSetNameForAddr: %w", err)
	}
	return calldata, nil
}

// EncodeSetNameForAddrWithSignature returns the calldata for setNameForAddrWithSignature(addr, signatureExpiry, name, coinTypes, signature).
func EncodeSetNameForAddrWithSignature(addr *types.Address, signatureExpiry uint64, name string, coinTypes []*big.Int, signature []byte) ([]byte, error) {
	cts := make([]any, len(coinTypes))
	for i, ct := range coinTypes {
		cts[i] = ct
	}
	calldata, err := setNameForAddrWithSignatureFn.EncodeCall(addr, new(big.Int).SetUint64(signatureExpiry), name, cts, signature)
	if err != nil {
		return nil, fmt.Errorf("l2reverseregistrar: encodeSetNameForAddrWithSignature: %w", err)
	}
	return calldata, nil
}

// EncodeSetNameForOwnableWithSignature returns the calldata for setNameForOwnableWithSignature(contractAddr, owner, signatureExpiry, name, coinTypes, signature).
func EncodeSetNameForOwnableWithSignature(contractAddr, owner *types.Address, signatureExpiry uint64, name string, coinTypes []*big.Int, signature []byte) ([]byte, error) {
	cts := make([]any, len(coinTypes))
	for i, ct := range coinTypes {
		cts[i] = ct
	}
	calldata, err := setNameForOwnableWithSignatureFn.EncodeCall(contractAddr, owner, new(big.Int).SetUint64(signatureExpiry), name, cts, signature)
	if err != nil {
		return nil, fmt.Errorf("l2reverseregistrar: encodeSetNameForOwnableWithSignature: %w", err)
	}
	return calldata, nil
}

// EncodeNameForAddr returns the calldata for nameForAddr(addr).
func EncodeNameForAddr(addr *types.Address) ([]byte, error) {
	calldata, err := nameForAddrFn.EncodeCall(addr)
	if err != nil {
		return nil, fmt.Errorf("l2reverseregistrar: encodeNameForAddr: %w", err)
	}
	return calldata, nil
}

// DecodeNameForAddr decodes nameForAddr's string, where an unnamed address yields "".
func DecodeNameForAddr(data []byte) (string, error) {
	v, err := nameForAddrFn.DecodeSingleReturn[string](data)
	if err != nil {
		return "", fmt.Errorf("l2reverseregistrar: decodeNameForAddr: %w", err)
	}
	return v, nil
}

// EncodeCoinType returns the calldata for coinType().
func EncodeCoinType() []byte {
	return coinTypeFn.SelectorBytes()
}

// DecodeCoinType decodes coinType's uint256, the ENSIP-11 coin type of the registrar's chain.
func DecodeCoinType(data []byte) (*big.Int, error) {
	v, err := coinTypeFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("l2reverseregistrar: decodeCoinType: %w", err)
	}
	return v, nil
}

// DecodeError maps L2ReverseRegistrar revert data to its sentinel.
func DecodeError(data []byte) error {
	if len(data) < 4 {
		return fmt.Errorf("%w: 0x%x", ErrUnknown, data)
	}

	var sel abi.Selector
	copy(sel[:], data[:4])

	switch sel {
	case errUnauthorised.Selector():
		return ErrUnauthorised
	case errNotOwnerOfContract.Selector():
		return ErrNotOwnerOfContract
	case errCoinTypeNotFound.Selector():
		return ErrCoinTypeNotFound
	case errInvalidSignature.Selector():
		return ErrInvalidSignature
	case errSignatureExpired.Selector():
		return ErrSignatureExpired
	case errSignatureExpiryTooHigh.Selector():
		return ErrSignatureExpiryTooHigh
	}

	if reason, err := abi.DecodeRevert(data); err == nil {
		return fmt.Errorf("%w: %s", ErrUnknown, reason)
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
