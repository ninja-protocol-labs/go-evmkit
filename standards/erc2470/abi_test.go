package erc2470

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
)

func TestEncodeDeploy(t *testing.T) {
	deployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment([]byte{0x60, 0x80}, abi.NewTypes(abi.Uint8), []any{uint8(9)}), [32]byte{0xaa, 0xbb})
	initCode, err := deployment.InitCode()
	require.NoError(t, err)

	got, err := EncodeDeploy(deployment)
	require.NoError(t, err)
	require.Equal(t, []byte{0x4a, 0xf6, 0x3f, 0x02}, got[:4])
	require.Equal(t, "deploy(bytes,bytes32)", deployFn.Signature())

	vals, err := deployFn.DecodeCall(got)
	require.NoError(t, err)
	require.Equal(t, initCode, vals[0])
	require.Equal(t, deployment.Salt[:], vals[1])

	_, err = EncodeDeploy(deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment([]byte{0x60}, abi.NewTypes(abi.Uint256), nil), [32]byte{}))
	require.ErrorContains(t, err, "erc2470: encodeDeploy: ")

	got, err = EncodeDeploy(nil)
	require.Nil(t, got)
	require.EqualError(t, err, "erc2470: encodeDeploy: invalid request: deployment is nil")
	got, err = EncodeDeploy(deploy.NewDeterministicContractDeployment(nil, [32]byte{0x01}))
	require.Nil(t, got)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)

	got, err = EncodeDeploy(deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(nil, nil, nil), [32]byte{}))
	require.NoError(t, err)
	vals, err = deployFn.DecodeCall(got)
	require.NoError(t, err)
	require.Empty(t, vals[0])
}

func TestConstantsReturnCopies(t *testing.T) {
	defaultSingletonFactoryCopy := DefaultSingletonFactory()
	*defaultSingletonFactoryCopy = types.Address{}
	require.NotEqual(t, defaultSingletonFactoryCopy.String(), DefaultSingletonFactory().String())
}
