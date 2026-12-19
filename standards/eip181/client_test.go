package eip181

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestReadsSendCalldataAndDecode(t *testing.T) {
	registrar := types.MustNewAddressFromHex("0xa58E81fe9b61B5c3fE2AFD33CF304c454AbFc7Cb")
	resolver := types.MustNewAddressFromHex("0x5fBb459C49BB06083C33109fA4f14810eC2Cf358")
	vitalik := types.MustNewAddressFromHex("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		switch call.Data {
		case "0xbffbe61c000000000000000000000000d8da6bf26964af9d7eed9e03e53415d37aa96045":
			require.Equal(t, registrar.String(), call.To)
			*e.Result.(*string) = "0x7aef81fbd30c83431369026d62ee533af8b69f246b63d75b40fe223346e6fa9a"
		case "0x691f34317aef81fbd30c83431369026d62ee533af8b69f246b63d75b40fe223346e6fa9a":
			require.Equal(t, resolver.String(), call.To)
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000b766974616c696b2e657468000000000000000000000000000000000000000000"
		case "0x01ffc9a7691f343100000000000000000000000000000000000000000000000000000000":
			require.Equal(t, resolver.String(), call.To)
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		default:
			t.Fatalf("unexpected calldata %v", call.Data)
		}
		return nil
	}).Times(3)

	var client IEIP181 = New(c)
	node, err := client.Node(t.Context(), nil, NewNodeRequest(registrar, vitalik))
	require.NoError(t, err)
	require.Equal(t, ReverseNode(vitalik), node)
	name, err := client.Name(t.Context(), nil, NewNameRequest(resolver, node))
	require.NoError(t, err)
	require.Equal(t, "vitalik.eth", name)
	supported, err := client.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(resolver, NameInterfaceID))
	require.NoError(t, err)
	require.True(t, supported)
}

func TestReadErrorsAreWrapped(t *testing.T) {
	registrar := types.MustNewAddressFromHex("0xa58E81fe9b61B5c3fE2AFD33CF304c454AbFc7Cb")
	transport := errors.New("dial tcp: connection refused")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(transport).Twice()
	client := New(c)

	node, err := client.Node(t.Context(), nil, NewNodeRequest(registrar, registrar))
	require.ErrorIs(t, err, transport)
	require.ErrorContains(t, err, "eip181: node: ")
	require.Nil(t, node)
	name, err := client.Name(t.Context(), nil, NewNameRequest(registrar, ReverseNode(registrar)))
	require.ErrorIs(t, err, transport)
	require.ErrorContains(t, err, "eip181: name: ")
	require.Empty(t, name)
}

func TestReadsRejectUndecodableReturns(t *testing.T) {
	eoa := types.MustNewAddressFromHex("0x000000000000000000000000000000000000beef")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x"
		return nil
	}).Twice()
	client := New(c)

	node, err := client.Node(t.Context(), nil, NewNodeRequest(eoa, eoa))
	require.ErrorContains(t, err, "eip181: node: eip181: decodeNode: ")
	require.Nil(t, node)
	name, err := client.Name(t.Context(), nil, NewNameRequest(eoa, ReverseNode(eoa)))
	require.ErrorContains(t, err, "eip181: name: eip181: decodeName: ")
	require.Empty(t, name)
}

func TestWritesSendCalldata(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	registrar := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	beef := types.MustNewAddressFromHex("0x000000000000000000000000000000000000beef")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(7).
		WithGasLimit(120_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))
	opts := bind.NewTransactOptions(key, tmpl)

	var raws [][]byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
		raw, err := encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		raws = append(raws, raw)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Times(3)
	client := NewReverseRegistrarWriter(c)

	claimTx, err := client.Claim(t.Context(), opts, NewClaimRequest(registrar, beef))
	require.NoError(t, err)
	claimHash, err := claimTx.Hash()
	require.NoError(t, err)
	claimWithResolverTx, err := client.ClaimWithResolver(t.Context(), opts, NewClaimWithResolverRequest(registrar, beef, zero))
	require.NoError(t, err)
	claimWithResolverHash, err := claimWithResolverTx.Hash()
	require.NoError(t, err)
	signed, err := client.SetName(t.Context(), opts, NewSetNameRequest(registrar, "vitalik.eth"))
	require.NoError(t, err)
	setNameHash, err := signed.Hash()
	require.NoError(t, err)
	require.Equal(t, uint64(7), signed.AddressNonce())

	require.Len(t, raws, 3)
	require.Equal(t, core.Keccak256(raws[0]).String(), claimHash.String())
	require.Equal(t, core.Keccak256(raws[1]).String(), claimWithResolverHash.String())
	require.Equal(t, core.Keccak256(raws[2]).String(), setNameHash.String())
	var calldata []string
	for _, raw := range raws {
		decoded, err := core.DecodeTransaction(raw)
		require.NoError(t, err)
		require.True(t, decoded.(*core.DynamicFeeTx).To.Equal(registrar))
		calldata = append(calldata, encoding.Hex.EncodePrefixed(decoded.(*core.DynamicFeeTx).Data))
	}
	require.Equal(t, []string{
		"0x1e83409a000000000000000000000000000000000000000000000000000000000000beef",
		"0x0f5a5466000000000000000000000000000000000000000000000000000000000000beef0000000000000000000000000000000000000000000000000000000000000000",
		"0xc47f00270000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000b766974616c696b2e657468000000000000000000000000000000000000000000",
	}, calldata)
}

func TestWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(11).
		WithGasLimit(120_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "nonce too low"}).Twice()

	signed, err := NewReverseRegistrarWriter(c).SetName(t.Context(), bind.NewTransactOptions(key, tmpl), NewSetNameRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), "vitalik.eth"))
	require.ErrorContains(t, err, "eip181: setName: ")
	require.ErrorContains(t, err, "nonce too low")
	require.NotNil(t, signed)
	require.Equal(t, uint64(11), signed.AddressNonce())
}

func TestInvalidRequestsDoNotCallRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	client := New(mocks.NewClient(t))
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	registrar := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	for _, req := range []*NodeRequest{nil, NewNodeRequest(nil, registrar), NewNodeRequest(registrar, nil)} {
		_, err = client.Node(t.Context(), nil, req)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "eip181: node: ")
	}
	for _, req := range []*NameRequest{nil, NewNameRequest(nil, ReverseNode(registrar)), NewNameRequest(registrar, nil)} {
		_, err = client.Name(t.Context(), nil, req)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "eip181: name: ")
	}
	for _, req := range []*ClaimRequest{nil, NewClaimRequest(nil, registrar), NewClaimRequest(registrar, nil)} {
		signed, err := client.Claim(t.Context(), opts, req)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "eip181: claim: ")
		require.Nil(t, signed)
	}
	for _, req := range []*ClaimWithResolverRequest{nil, NewClaimWithResolverRequest(registrar, registrar, nil)} {
		signed, err := client.ClaimWithResolver(t.Context(), opts, req)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "eip181: claimWithResolver: ")
		require.Nil(t, signed)
	}
	for _, req := range []*SetNameRequest{nil, NewSetNameRequest(nil, "vitalik.eth")} {
		signed, err := client.SetName(t.Context(), opts, req)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "eip181: setName: ")
		require.Nil(t, signed)
	}
}
