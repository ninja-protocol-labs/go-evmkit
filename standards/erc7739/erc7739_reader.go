package erc7739

import (
	"context"
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
)

var _ IERC7739Reader = (*ERC7739Reader)(nil)

// IERC7739Reader is the read surface of IERC7739.
type IERC7739Reader interface {
	SupportsERC7739(ctx context.Context, opts *bind.CallOptions, req *SupportsERC7739Request) (bool, error)
	IsValidTypedDataSignature(ctx context.Context, opts *bind.CallOptions, req *IsValidTypedDataSignatureRequest) (bool, error)
}

// ERC7739Reader implements IERC7739Reader over a Client.
type ERC7739Reader struct {
	c       rpc.Client
	erc1271 *erc1271.ERC1271
}

// NewERC7739Reader returns an ERC7739Reader calling contracts via c.
func NewERC7739Reader(c rpc.Client) *ERC7739Reader {
	return &ERC7739Reader{
		c:       c,
		erc1271: erc1271.New(c),
	}
}

// SupportsERC7739 reports whether req.Account returns SupportMagic for isValidSignature(SupportHash, ""), where a revert is false and no code is erc1271.ErrNotImplementedERC1271.
func (r *ERC7739Reader) SupportsERC7739(ctx context.Context, opts *bind.CallOptions, req *SupportsERC7739Request) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc7739: supportsERC7739: %w", err)
	}

	calldata, err := erc1271.EncodeIsValidSignature(SupportHash, []byte{})
	if err != nil {
		return false, fmt.Errorf("erc7739: supportsERC7739: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Account, calldata)
	if rpcErr, ok := errors.AsType[*rpc.ResponseError](err); ok && rpcErr.Reverted() {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("erc7739: supportsERC7739: %w", erc1271.MapRevertError(err))
	}

	magic, err := erc1271.DecodeIsValidSignature(data)
	if err != nil {
		return false, fmt.Errorf("erc7739: supportsERC7739: %w: %w", erc1271.ErrNotImplementedERC1271, err)
	}

	return magic == SupportMagic, nil
}

// IsValidTypedDataSignature encodes req.Signature and asks req.Account to verify it against the app hash it carries.
func (r *ERC7739Reader) IsValidTypedDataSignature(ctx context.Context, opts *bind.CallOptions, req *IsValidTypedDataSignatureRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc7739: isValidTypedDataSignature: %w", err)
	}

	encoded, err := req.Signature.Encode()
	if err != nil {
		return false, fmt.Errorf("erc7739: isValidTypedDataSignature: %w", err)
	}

	valid, err := r.erc1271.IsValidSignature(ctx, opts, erc1271.NewIsValidSignatureRequest(req.Account, [32]byte(req.Signature.AppHash().Bytes()), encoded))
	if err != nil {
		return false, fmt.Errorf("erc7739: isValidTypedDataSignature: %w", err)
	}

	return valid, nil
}
