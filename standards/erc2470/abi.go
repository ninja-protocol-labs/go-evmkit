package erc2470

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
)

var (
	defaultSingletonFactory = types.MustNewAddressFromHex("0xce0042B868300000d44A59004Da54A005ffdcf9f")

	deployFn = abi.NewFunction("deploy", abi.NewTypes(abi.Bytes, abi.Bytes32), abi.NewTypes(abi.Address))
)

// DefaultSingletonFactory returns the ERC-2470 Singleton Factory, deployed at the same address on chains that support it.
func DefaultSingletonFactory() *types.Address {
	return defaultSingletonFactory.Copy()
}

// ErrDeploymentFailed is returned when the factory's deploy returns the zero address, which is how it reports a failed CREATE2 instead of reverting.
var ErrDeploymentFailed = errors.New("deployment failed")

// EncodeDeploy returns the calldata for deploy(deployment.InitCode(), deployment.Salt).
func EncodeDeploy(deployment *deploy.DeterministicContractDeployment) ([]byte, error) {
	if deployment == nil || deployment.ContractDeployment == nil {
		return nil, fmt.Errorf("erc2470: encodeDeploy: %w: deployment is nil", bind.ErrInvalidRequest)
	}

	initCode, err := deployment.InitCode()
	if err != nil {
		return nil, fmt.Errorf("erc2470: encodeDeploy: %w", err)
	}

	data, err := deployFn.EncodeCall(initCode, deployment.Salt[:])
	if err != nil {
		return nil, fmt.Errorf("erc2470: encodeDeploy: %w", err)
	}

	return data, nil
}
