// Package eip634 is a client for EIP-634 ENS text records, mirroring IERC634 with supportsInterface promoted from *erc165.ERC165.
package eip634

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// IERC634 mirrors IERC634 plus the ERC-165 it requires.
type IERC634 interface {
	erc165.IERC165

	Text(ctx context.Context, opts *bind.CallOptions, req *TextRequest) (string, error)
}

var _ IERC634 = (*EIP634)(nil)

// EIP634 calls any EIP-634 resolver over a Client; it holds no contract address.
type EIP634 struct {
	*erc165.ERC165

	c rpc.Client
}

// New returns an EIP634 calling resolvers via cli.
func New(cli rpc.Client) *EIP634 {
	return &EIP634{
		ERC165: erc165.New(cli),
		c:      cli,
	}
}

// Text calls text(req.Node, req.Key) on the resolver req.Contract; "" means the key is not set.
func (e *EIP634) Text(ctx context.Context, opts *bind.CallOptions, req *TextRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("eip634: text: %w", err)
	}

	calldata, err := EncodeText(req.Node, req.Key)
	if err != nil {
		return "", fmt.Errorf("eip634: text: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return "", fmt.Errorf("eip634: text: %w", err)
	}

	text, err := DecodeText(data)
	if err != nil {
		return "", fmt.Errorf("eip634: text: %w", err)
	}
	return text, nil
}
