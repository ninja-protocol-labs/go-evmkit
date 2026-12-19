package erc1271

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// IsValidSignatureRequest is isValidSignature(hash, signature)'s input on Account, where an empty Signature is allowed (ERC-7739 detection).
type IsValidSignatureRequest struct {
	Account   *types.Address
	Hash      [32]byte
	Signature []byte
}

func NewIsValidSignatureRequest(account *types.Address, hash [32]byte, signature []byte) *IsValidSignatureRequest {
	return &IsValidSignatureRequest{
		Account:   account,
		Hash:      hash,
		Signature: signature,
	}
}

func (r *IsValidSignatureRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}

	return nil
}
