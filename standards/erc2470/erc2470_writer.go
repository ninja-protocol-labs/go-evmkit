package erc2470

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1014"
)

var _ IERC2470Writer = (*ERC2470Writer)(nil)

// IERC2470Writer is the Singleton Factory write surface, which is a deploy.ICreate2Deployer.
type IERC2470Writer interface {
	deploy.ICreate2Deployer
}

// ERC2470Writer signs and sends Singleton Factory deployments over a Client.
type ERC2470Writer struct {
	c rpc.Client
}

// NewERC2470Writer returns an ERC2470Writer sending deployments via c.
func NewERC2470Writer(c rpc.Client) *ERC2470Writer {
	return &ERC2470Writer{
		c: c,
	}
}

// Deploy sends deploy(initCode, salt) to req.Factory, signed by opts.Signer.
// The factory does not revert on a failed CREATE2, so check CallDeploy first or the code at DeployAddress afterwards.
func (w *ERC2470Writer) Deploy(ctx context.Context, opts *bind.TransactOptions, req *deploy.Create2Request) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc2470: deploy: %w", err)
	}

	calldata, err := EncodeDeploy(req.Deployment)
	if err != nil {
		return nil, fmt.Errorf("erc2470: deploy: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Factory, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc2470: deploy: %w", err)
	}

	return signed, nil
}

// DeployAddress returns the address req deploys to through req.Factory (EIP-1014).
func (w *ERC2470Writer) DeployAddress(req *deploy.Create2Request) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc2470: deployAddress: %w", err)
	}

	initCode, err := req.Deployment.InitCode()
	if err != nil {
		return nil, fmt.Errorf("erc2470: deployAddress: %w", err)
	}

	return eip1014.Address(req.Factory, req.Deployment.Salt, initCode), nil
}
