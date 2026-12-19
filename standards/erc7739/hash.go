package erc7739

import (
	"encoding/binary"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
)

// TypedDataSignTypehash returns keccak256("TypedDataSign(" ‖ Name ‖ " contents,…,bytes32 salt)" ‖ Type).
func TypedDataSignTypehash(desc *ContentsDescription) (*types.Hash, error) {
	if err := desc.Validate(); err != nil {
		return nil, fmt.Errorf("erc7739: typedDataSignTypehash: %w", err)
	}
	return core.Keccak256([]byte("TypedDataSign(" + desc.Name + typedDataSignFields + desc.Type)), nil
}

// TypedDataSignStructHash hashes TypedDataSign{contents, account's name, version, chainId, verifyingContract, salt}, encoding unset members as zero.
func TypedDataSignStructHash(desc *ContentsDescription, contents [32]byte, account *erc5267.EIP712Domain) (*types.Hash, error) {
	if account == nil {
		return nil, fmt.Errorf("erc7739: typedDataSignStructHash: %w: account domain is nil", ErrInvalidAccountDomain)
	}
	typehash, err := TypedDataSignTypehash(desc)
	if err != nil {
		return nil, fmt.Errorf("erc7739: typedDataSignStructHash: %w", err)
	}

	chainID := new(big.Int)
	if account.ChainID != nil {
		chainID = account.ChainID
	}
	if chainID.Sign() < 0 || chainID.BitLen() > 256 {
		return nil, fmt.Errorf("erc7739: typedDataSignStructHash: %w: chain id %s is not a uint256", ErrInvalidAccountDomain, chainID)
	}
	var chainWord, contractWord, saltWord [32]byte
	chainID.FillBytes(chainWord[:])
	if account.VerifyingContract != nil {
		copy(contractWord[12:], account.VerifyingContract.Bytes())
	}
	if account.Salt != nil {
		copy(saltWord[:], account.Salt.Bytes())
	}

	buf := make([]byte, 0, 32*7)
	buf = append(buf, typehash.Bytes()...)
	buf = append(buf, contents[:]...)
	buf = append(buf, core.Keccak256([]byte(account.Name)).Bytes()...)
	buf = append(buf, core.Keccak256([]byte(account.Version)).Bytes()...)
	buf = append(buf, chainWord[:]...)
	buf = append(buf, contractWord[:]...)
	buf = append(buf, saltWord[:]...)
	return core.Keccak256(buf), nil
}

// TypedDataSignHash returns the digest the account's signer signs for contents under the app's domain separator.
func TypedDataSignHash(appDomainSeparator, contents [32]byte, desc *ContentsDescription, account *erc5267.EIP712Domain) (*types.Hash, error) {
	structHash, err := TypedDataSignStructHash(desc, contents, account)
	if err != nil {
		return nil, fmt.Errorf("erc7739: typedDataSignHash: %w", err)
	}
	return eip712.TypedDataHash(types.NewHashFromBytes(appDomainSeparator[:]), structHash), nil
}

// PersonalSignStructHash returns keccak256(PersonalSignTypehash ‖ hash) for an EIP-191 hash.
func PersonalSignStructHash(hash [32]byte) *types.Hash {
	return core.Keccak256(append(PersonalSignTypehash[:], hash[:]...))
}

// PersonalSignHash returns the digest the account's signer signs for an EIP-191 hash, under the account's own domain separator.
func PersonalSignHash(account *erc5267.EIP712Domain, hash [32]byte) (*types.Hash, error) {
	domain, err := account.Domain()
	if err != nil {
		return nil, fmt.Errorf("erc7739: personalSignHash: %w: %w", ErrInvalidAccountDomain, err)
	}
	digest, err := eip712.FinalizeHash(domain, PersonalSignStructHash(hash))
	if err != nil {
		return nil, fmt.Errorf("erc7739: personalSignHash: %w", err)
	}
	return digest, nil
}

// DecodeTypedDataSignature splits an encoded TypedDataSign signature from the end, as OpenZeppelin's ERC7739Utils does.
func DecodeTypedDataSignature(data []byte) (*TypedDataSignature, error) {
	if len(data) < 66 {
		return nil, fmt.Errorf("erc7739: decodeTypedDataSignature: %w: %d bytes, need at least 66", ErrInvalidSignatureEncoding, len(data))
	}
	descrEnd := len(data) - 2
	descrLen := int(binary.BigEndian.Uint16(data[descrEnd:]))
	if len(data) < 66+descrLen {
		return nil, fmt.Errorf("erc7739: decodeTypedDataSignature: %w: description length %d overruns %d bytes", ErrInvalidSignatureEncoding, descrLen, len(data))
	}
	contentsEnd := descrEnd - descrLen
	separatorEnd := contentsEnd - 32
	signatureEnd := separatorEnd - 32

	return &TypedDataSignature{
		Signature:           append([]byte{}, data[:signatureEnd]...),
		AppDomainSeparator:  [32]byte(data[signatureEnd:separatorEnd]),
		Contents:            [32]byte(data[separatorEnd:contentsEnd]),
		ContentsDescription: string(data[contentsEnd:descrEnd]),
	}, nil
}
