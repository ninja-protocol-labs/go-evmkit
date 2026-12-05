// Package erc7739 builds and checks ERC-7739 nested signatures, which bind an ERC-1271 signature to one smart account while keeping the
// signed contents readable; the ERC-1271 and ERC-5267 surfaces are promoted from embedded *erc1271.ERC1271 and *erc5267.ERC5267.
package erc7739

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
)

// IERC7739 mirrors no Solidity interface, since ERC-7739 adds no functions; it embeds the required erc1271 and erc5267 and adds support detection.
type IERC7739 interface {
	erc1271.IERC1271
	erc5267.IERC5267

	SupportsERC7739(ctx context.Context, opts *bind.CallOptions, req *SupportsERC7739Request) (bool, error)
	IsValidTypedDataSignature(ctx context.Context, opts *bind.CallOptions, req *IsValidTypedDataSignatureRequest) (bool, error)
}

var _ IERC7739 = (*ERC7739)(nil)

// ERC7739 calls any ERC-7739 account over a Client; it holds no account address.
type ERC7739 struct {
	*erc1271.ERC1271
	*erc5267.ERC5267

	c rpc.Client
}

// New returns an ERC7739 calling accounts via cli.
func New(cli rpc.Client) *ERC7739 {
	return &ERC7739{
		ERC1271: erc1271.New(cli),
		ERC5267: erc5267.New(cli),
		c:       cli,
	}
}

// SupportsERC7739 reports whether req.Account returns SupportMagic for isValidSignature(SupportHash, ""); a revert is false, no code is erc1271.ErrNotImplementedERC1271.
func (e *ERC7739) SupportsERC7739(ctx context.Context, opts *bind.CallOptions, req *SupportsERC7739Request) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc7739: supportsERC7739: %w", err)
	}

	calldata, err := erc1271.EncodeIsValidSignature(SupportHash, []byte{})
	if err != nil {
		return false, fmt.Errorf("erc7739: supportsERC7739: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Account, calldata)
	if rpcErr, ok := errors.AsType[*rpc.ResponseError](err); ok && rpcErr != nil && (rpcErr.Code == 3 || strings.HasPrefix(rpcErr.Message, "execution reverted")) {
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
func (e *ERC7739) IsValidTypedDataSignature(ctx context.Context, opts *bind.CallOptions, req *IsValidTypedDataSignatureRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc7739: isValidTypedDataSignature: %w", err)
	}

	encoded, err := req.Signature.Encode()
	if err != nil {
		return false, fmt.Errorf("erc7739: isValidTypedDataSignature: %w", err)
	}

	valid, err := e.IsValidSignature(ctx, opts, erc1271.NewIsValidSignatureRequest(req.Account, [32]byte(req.Signature.AppHash().Bytes()), encoded))
	if err != nil {
		return false, fmt.Errorf("erc7739: isValidTypedDataSignature: %w", err)
	}

	return valid, nil
}
