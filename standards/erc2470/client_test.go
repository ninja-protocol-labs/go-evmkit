package erc2470

import (
	"context"
	"encoding/json/jsontext"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1014"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestDeploySignsAndSends(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	factory := types.MustNewAddressFromHex("0x4e59b44847b379578588920cA78FbF26c0B4956C")
	deployment := deploy.NewContractDeployment([]byte{0x60, 0x80, 0x60, 0x40}, abi.NewTypes(abi.String, abi.Uint8), []any{"token", uint8(18)})
	deterministic := deploy.NewDeterministicContractDeployment(deployment, [32]byte{0x01, 0x02, 0x03})
	data, err := EncodeDeploy(deterministic)
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(7).
		WithGasLimit(3_000_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	var raw []byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Once()

	signed, err := NewERC2470Writer(c).Deploy(t.Context(), bind.NewTransactOptions(key, tmpl), deploy.NewCreate2Request(factory, deterministic))
	require.NoError(t, err)
	hash, err := signed.Hash()
	require.NoError(t, err)
	require.True(t, hash.Equal(core.Keccak256(raw)))
	require.Equal(t, uint64(7), signed.AddressNonce())

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(factory))
	require.Equal(t, "0", dyn.Value.String())
	require.Equal(t, data, dyn.Data)
	got, err := decoded.Sender()
	require.NoError(t, err)
	require.True(t, got.Equal(sender))
}

func TestDeployAddress(t *testing.T) {
	factory := types.MustNewAddressFromHex("0x4e59b44847b379578588920cA78FbF26c0B4956C")
	deployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment([]byte{0x60, 0x80}, abi.NewTypes(abi.Uint8), []any{uint8(1)}), [32]byte{0x09})
	initCode, err := deployment.InitCode()
	require.NoError(t, err)

	got, err := NewERC2470Writer(nil).DeployAddress(deploy.NewCreate2Request(factory, deployment))
	require.NoError(t, err)
	require.True(t, got.Equal(eip1014.Address(factory, deployment.Salt, initCode)))

	other, err := NewERC2470Writer(nil).DeployAddress(deploy.NewCreate2Request(DefaultSingletonFactory(), deployment))
	require.NoError(t, err)
	require.False(t, other.Equal(got))

	_, err = NewERC2470Writer(nil).DeployAddress(&deploy.Create2Request{})
	require.EqualError(t, err, "erc2470: deployAddress: "+(&deploy.Create2Request{}).Validate().Error())
	_, err = NewERC2470Writer(nil).DeployAddress(deploy.NewCreate2Request(factory, deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment([]byte{0x60}, abi.NewTypes(abi.Uint256), nil), [32]byte{})))
	require.ErrorContains(t, err, "erc2470: deployAddress: deploy: initCode: ")
}

func TestCallDeployReturnsSimulatedAddress(t *testing.T) {
	factory := types.MustNewAddressFromHex("0xce0042B868300000d44A59004Da54A005ffdcf9f")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	deployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment([]byte{0x60, 0x80}, nil, nil), [32]byte{0x05})
	calldata, err := EncodeDeploy(deployment)
	require.NoError(t, err)
	deployed := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	deployedWord, err := abi.Pack(abi.NewTypes(abi.Address), deployed)
	require.NoError(t, err)
	zeroWord, err := abi.Pack(abi.NewTypes(abi.Address), types.ZeroAddress())
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, factory.String(), call.To)
		require.Equal(t, from.String(), call.From)
		require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
		require.Equal(t, "0x1b4", params[1])
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(deployedWord)
		return nil
	}).Once()

	got, err := NewERC2470Reader(c).CallDeploy(t.Context(), bind.NewCallOptions().WithFrom(from).WithBlock("0x1b4"), deploy.NewCreate2Request(factory, deployment))
	require.NoError(t, err)
	require.True(t, got.Equal(deployed))

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(zeroWord)
		return nil
	}).Once()

	got, err = NewERC2470Reader(c).CallDeploy(t.Context(), nil, deploy.NewCreate2Request(factory, deployment))
	require.Nil(t, got)
	require.ErrorIs(t, err, ErrDeploymentFailed)
	require.EqualError(t, err, "erc2470: callDeploy: deployment failed")
}

func TestCallDeployRejectsMalformedResult(t *testing.T) {
	factory := types.MustNewAddressFromHex("0xce0042B868300000d44A59004Da54A005ffdcf9f")
	deployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment([]byte{0x60, 0x80}, nil, nil), [32]byte{0x05})

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Once()

			got, err := NewERC2470Reader(c).CallDeploy(t.Context(), nil, deploy.NewCreate2Request(factory, deployment))
			require.Nil(t, got)
			require.ErrorContains(t, err, "erc2470: callDeploy: ")
			require.NotErrorIs(t, err, ErrDeploymentFailed)
		})
	}

	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(revert).Once()
	got, err := NewERC2470Reader(c).CallDeploy(t.Context(), nil, deploy.NewCreate2Request(factory, deployment))
	require.Nil(t, got)
	require.ErrorIs(t, err, revert)
}

func TestInvalidRequestsDoNotCallRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	factory := types.MustNewAddressFromHex("0x4e59b44847b379578588920cA78FbF26c0B4956C")
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	badArgs := deploy.NewContractDeployment([]byte{0x60}, abi.NewTypes(abi.Uint256), nil)
	c := mocks.NewClient(t)

	_, err = NewERC2470Writer(c).Deploy(t.Context(), opts, deploy.NewCreate2Request(factory, nil))
	require.EqualError(t, err, "erc2470: deploy: "+deploy.NewCreate2Request(factory, nil).Validate().Error())
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = NewERC2470Writer(c).Deploy(t.Context(), opts, deploy.NewCreate2Request(factory, deploy.NewDeterministicContractDeployment(badArgs, [32]byte{})))
	require.ErrorContains(t, err, "erc2470: deploy: erc2470: encodeDeploy: ")

	_, err = NewERC2470Reader(c).CallDeploy(t.Context(), nil, &deploy.Create2Request{Factory: factory})
	require.EqualError(t, err, "erc2470: callDeploy: "+(&deploy.Create2Request{Factory: factory}).Validate().Error())
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = NewERC2470Reader(c).CallDeploy(t.Context(), nil, deploy.NewCreate2Request(factory, deploy.NewDeterministicContractDeployment(badArgs, [32]byte{})))
	require.ErrorContains(t, err, "erc2470: callDeploy: erc2470: encodeDeploy: ")
}

func TestCallsPropagateContext(t *testing.T) {
	type marker struct{}
	ctx := context.WithValue(t.Context(), marker{}, "erc2470")
	factory := types.MustNewAddressFromHex("0xce0042B868300000d44A59004Da54A005ffdcf9f")
	deployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment([]byte{0x60, 0x80}, nil, nil), [32]byte{0x05})
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	deployedWord, err := abi.Pack(abi.NewTypes(abi.Address), types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(got context.Context, e rpc.Element) error {
		require.Equal(t, "erc2470", got.Value(marker{}))
		if e.Method == rpc.MethodETHSendRawTransaction {
			raw, err := encoding.Hex.Decode(e.Params.([]any)[0].(string))
			require.NoError(t, err)
			*e.Result.(*string) = core.Keccak256(raw).String()
			return nil
		}
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(deployedWord)
		return nil
	}).Twice()

	client := New(c)
	_, err = client.CallDeploy(ctx, nil, deploy.NewCreate2Request(factory, deployment))
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(0).
		WithGasLimit(500_000).
		WithGasFeeCap(big.NewInt(2)).
		WithGasTipCap(big.NewInt(1))
	_, err = client.Deploy(ctx, bind.NewTransactOptions(key, tmpl), deploy.NewCreate2Request(factory, deployment))
	require.NoError(t, err)
}
