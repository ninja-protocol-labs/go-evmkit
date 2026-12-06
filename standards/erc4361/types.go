package erc4361

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
)

// VerifyRequest is a signed SIWE message as the wallet returned it; Check may be nil to only test the validity window at now.
type VerifyRequest struct {
	Message   string
	Signature []byte
	Check     *CheckOptions
}

func NewVerifyRequest(message string, signature []byte, check *CheckOptions) *VerifyRequest {
	return &VerifyRequest{
		Message:   message,
		Signature: signature,
		Check:     check,
	}
}

func (r *VerifyRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Message == "" {
		return fmt.Errorf("%w: message is empty", bind.ErrInvalidRequest)
	}

	if len(r.Signature) == 0 {
		return fmt.Errorf("%w: signature is empty", bind.ErrInvalidRequest)
	}

	return nil
}
