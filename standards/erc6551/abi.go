package erc6551

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var (
	createAccountFn = abi.NewFunction("createAccount", abi.NewTypes(abi.Address, abi.Bytes32, abi.Uint256, abi.Address, abi.Uint256), abi.NewTypes(abi.Address))
	accountFn       = abi.NewFunction("account", abi.NewTypes(abi.Address, abi.Bytes32, abi.Uint256, abi.Address, abi.Uint256), abi.NewTypes(abi.Address))
	tokenFn         = abi.NewFunction("token", nil, abi.NewTypes(abi.Uint256, abi.Address, abi.Uint256))
	stateFn         = abi.NewFunction("state", nil, abi.NewTypes(abi.Uint256))
	isValidSignerFn = abi.NewFunction("isValidSigner", abi.NewTypes(abi.Address, abi.Bytes), abi.NewTypes(abi.Bytes4))
	executeFn       = abi.NewFunction("execute", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes, abi.Uint8), abi.NewTypes(abi.Bytes))
)

var accountCreatedEvent = abi.NewEvent("ERC6551AccountCreated", []abi.EventParam{{Type: abi.Address}, {Type: abi.Address, Indexed: true}, {Type: abi.Bytes32}, {Type: abi.Uint256}, {Type: abi.Address, Indexed: true}, {Type: abi.Uint256, Indexed: true}}, false)

var errAccountCreationFailed = abi.NewError("AccountCreationFailed", nil)

// ErrAccountCreationFailed is the registry's AccountCreationFailed: CREATE2 of the account failed.
var (
	ErrAccountCreationFailed = errors.New("account creation failed")
	ErrUnknown               = errors.New("unknown revert")
)

// Interface ids and the magic value from the specification.
var (
	AccountInterfaceID    = erc165.InterfaceID{0x6f, 0xaf, 0xf5, 0xf1}
	ExecutableInterfaceID = erc165.InterfaceID{0x51, 0x94, 0x54, 0x47}
	validSignerMagic      = [4]byte{0x52, 0x3e, 0x32, 0x60}
)

// ValidSignerMagic returns the bytes4 isValidSigner returns for a valid signer.
func ValidSignerMagic() [4]byte {
	return validSignerMagic
}

// EncodeCreateAccount returns the calldata for createAccount(implementation, salt, chainId, tokenContract, tokenId).
func EncodeCreateAccount(b *Binding) ([]byte, error) {
	if err := b.Validate(); err != nil {
		return nil, fmt.Errorf("erc6551: encodeCreateAccount: %w", err)
	}
	data, err := createAccountFn.EncodeCall(b.Implementation, b.Salt[:], b.ChainID, b.TokenContract, b.TokenID)
	if err != nil {
		return nil, fmt.Errorf("erc6551: encodeCreateAccount: %w", err)
	}
	return data, nil
}

// EncodeAccount returns the calldata for account(implementation, salt, chainId, tokenContract, tokenId).
func EncodeAccount(b *Binding) ([]byte, error) {
	if err := b.Validate(); err != nil {
		return nil, fmt.Errorf("erc6551: encodeAccount: %w", err)
	}
	data, err := accountFn.EncodeCall(b.Implementation, b.Salt[:], b.ChainID, b.TokenContract, b.TokenID)
	if err != nil {
		return nil, fmt.Errorf("erc6551: encodeAccount: %w", err)
	}
	return data, nil
}

// EncodeToken returns the calldata for token().
func EncodeToken() []byte {
	data, _ := tokenFn.EncodeCall()
	return data
}

// EncodeState returns the calldata for state().
func EncodeState() []byte {
	data, _ := stateFn.EncodeCall()
	return data
}

// EncodeIsValidSigner returns the calldata for isValidSigner(signer, context).
func EncodeIsValidSigner(signer *types.Address, context []byte) ([]byte, error) {
	if context == nil {
		context = []byte{}
	}
	data, err := isValidSignerFn.EncodeCall(signer, context)
	if err != nil {
		return nil, fmt.Errorf("erc6551: encodeIsValidSigner: %w", err)
	}
	return data, nil
}

// EncodeExecute returns the calldata for execute(to, value, data, operation).
func EncodeExecute(to *types.Address, value *big.Int, data []byte, operation Operation) ([]byte, error) {
	if data == nil {
		data = []byte{}
	}
	calldata, err := executeFn.EncodeCall(to, value, data, uint8(operation))
	if err != nil {
		return nil, fmt.Errorf("erc6551: encodeExecute: %w", err)
	}
	return calldata, nil
}

// DecodeAddress decodes the account address createAccount and account return.
func DecodeAddress(data []byte) (*types.Address, error) {
	vals, err := accountFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("erc6551: decodeAddress: %w", err)
	}
	a, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("erc6551: decodeAddress: unexpected decoded type %T", vals[0])
	}
	return a, nil
}

// DecodeToken decodes token()'s (chainId, tokenContract, tokenId).
func DecodeToken(data []byte) (*Token, error) {
	vals, err := tokenFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("erc6551: decodeToken: %w", err)
	}
	chainID, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("erc6551: decodeToken: unexpected decoded type for chainId: %T", vals[0])
	}
	tokenContract, ok := vals[1].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("erc6551: decodeToken: unexpected decoded type for tokenContract: %T", vals[1])
	}
	tokenID, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("erc6551: decodeToken: unexpected decoded type for tokenId: %T", vals[2])
	}
	return NewToken(chainID, tokenContract, tokenID), nil
}

// DecodeState decodes state()'s uint256.
func DecodeState(data []byte) (*big.Int, error) {
	vals, err := stateFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("erc6551: decodeState: %w", err)
	}
	n, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("erc6551: decodeState: unexpected decoded type %T", vals[0])
	}
	return n, nil
}

// DecodeIsValidSigner decodes isValidSigner's bytes4.
func DecodeIsValidSigner(data []byte) ([4]byte, error) {
	vals, err := isValidSignerFn.DecodeReturn(data)
	if err != nil {
		return [4]byte{}, fmt.Errorf("erc6551: decodeIsValidSigner: %w", err)
	}
	b, ok := vals[0].([]byte)
	if !ok || len(b) != 4 {
		return [4]byte{}, fmt.Errorf("erc6551: decodeIsValidSigner: unexpected decoded value %T", vals[0])
	}
	return [4]byte(b), nil
}

// DecodeExecute decodes the bytes execute returns.
func DecodeExecute(data []byte) ([]byte, error) {
	vals, err := executeFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("erc6551: decodeExecute: %w", err)
	}
	b, ok := vals[0].([]byte)
	if !ok {
		return nil, fmt.Errorf("erc6551: decodeExecute: unexpected decoded type %T", vals[0])
	}
	return b, nil
}

// DecodeError maps revert data to ErrAccountCreationFailed, or wraps it in ErrUnknown.
func DecodeError(data []byte) error {
	if len(data) >= 4 && abi.Selector(data[:4]) == errAccountCreationFailed.Selector() {
		return ErrAccountCreationFailed
	}
	return fmt.Errorf("%w: %s", ErrUnknown, encoding.Hex.EncodePrefixed(data))
}

// MapRevertError wraps a known registry revert in err with its sentinel and returns anything else, such as a call execute bubbled up, unchanged.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}

	data, ok := rpcErr.RevertData()
	if !ok {
		return err
	}

	decoded := DecodeError(data)
	if errors.Is(decoded, ErrUnknown) {
		return err
	}
	return fmt.Errorf("%w: %w", decoded, err)
}
