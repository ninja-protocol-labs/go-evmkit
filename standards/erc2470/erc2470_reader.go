package erc2470

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
)

var _ IERC2470Reader = (*ERC2470Reader)(nil)

// IERC2470Reader is the Singleton Factory read surface: the deploy simulation.
type IERC2470Reader interface {
	CallDeploy(ctx context.Context, opts *bind.CallOptions, req *deploy.Create2Request) (*types.Address, error)
}

// ERC2470Reader simulates Singleton Factory deployments over a Client.
type ERC2470Reader struct {
	c rpc.Client
}

// NewERC2470Reader returns an ERC2470Reader calling the factory via c.
func NewERC2470Reader(c rpc.Client) *ERC2470Reader {
	return &ERC2470Reader{
		c: c,
	}
}

// CallDeploy runs deploy(initCode, salt) via eth_call, returning the address it would deploy to or ErrDeploymentFailed when the factory returns the zero address.
func (r *ERC2470Reader) CallDeploy(ctx context.Context, opts *bind.CallOptions, req *deploy.Create2Request) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc2470: callDeploy: %w", err)
	}

	calldata, err := EncodeDeploy(req.Deployment)
	if err != nil {
		return nil, fmt.Errorf("erc2470: callDeploy: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Factory, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc2470: callDeploy: %w", err)
	}

	addr, err := deployFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("erc2470: callDeploy: %w", err)
	}

	if addr.Equal(types.ZeroAddress()) {
		return nil, fmt.Errorf("erc2470: callDeploy: %w", ErrDeploymentFailed)
	}

	return addr, nil
}
