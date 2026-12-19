package eip137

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
	registry := types.MustNewAddressFromHex("0x00000000000c2e074ec69a0dfb2997ba6c7d2e1e")
	resolver := types.MustNewAddressFromHex("0x231b0ee14048e9dccd1d247744d114a4eb5e8e63")
	node := Namehash("vitalik.eth")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		switch call.Data {
		case "0x02571be3ee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835":
			require.Equal(t, registry.String(), call.To)
			*e.Result.(*string) = "0x000000000000000000000000d8da6bf26964af9d7eed9e03e53415d37aa96045"
		case "0x0178b8bfee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835":
			require.Equal(t, registry.String(), call.To)
			*e.Result.(*string) = "0x000000000000000000000000231b0ee14048e9dccd1d247744d114a4eb5e8e63"
		case "0x16a25cbdee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835":
			require.Equal(t, registry.String(), call.To)
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000e10"
		case "0x3b3b57deee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835":
			require.Equal(t, resolver.String(), call.To)
			*e.Result.(*string) = "0x000000000000000000000000d8da6bf26964af9d7eed9e03e53415d37aa96045"
		case "0x01ffc9a73b3b57de00000000000000000000000000000000000000000000000000000000":
			require.Equal(t, resolver.String(), call.To)
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		default:
			t.Fatalf("unexpected calldata %v", call.Data)
		}
		return nil
	}).Times(5)

	var client IEIP137 = New(c)
	owner, err := client.Owner(t.Context(), nil, NewNodeRequest(registry, node))
	require.NoError(t, err)
	require.Equal(t, "0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045", owner.String())
	got, err := client.Resolver(t.Context(), nil, NewNodeRequest(registry, node))
	require.NoError(t, err)
	require.True(t, got.Equal(resolver))
	ttl, err := client.TTL(t.Context(), nil, NewNodeRequest(registry, node))
	require.NoError(t, err)
	require.Equal(t, uint64(3600), ttl)
	addr, err := client.Addr(t.Context(), nil, NewNodeRequest(resolver, node))
	require.NoError(t, err)
	require.Equal(t, "0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045", addr.String())
	supported, err := client.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(resolver, AddrInterfaceID))
	require.NoError(t, err)
	require.True(t, supported)
}

func TestReadErrorsAreWrapped(t *testing.T) {
	registry := types.MustNewAddressFromHex("0x00000000000c2e074ec69a0dfb2997ba6c7d2e1e")
	transport := errors.New("dial tcp: connection refused")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(transport).Times(4)
	client := NewRegistryReader(c)
	resolverClient := NewAddrResolverReader(c)

	_, err := client.Owner(t.Context(), nil, NewNodeRequest(registry, Namehash("eth")))
	require.ErrorIs(t, err, transport)
	require.ErrorContains(t, err, "eip137: owner: ")
	_, err = client.Resolver(t.Context(), nil, NewNodeRequest(registry, Namehash("eth")))
	require.ErrorIs(t, err, transport)
	require.ErrorContains(t, err, "eip137: resolver: ")
	ttl, err := client.TTL(t.Context(), nil, NewNodeRequest(registry, Namehash("eth")))
	require.ErrorIs(t, err, transport)
	require.ErrorContains(t, err, "eip137: ttl: ")
	require.Zero(t, ttl)
	_, err = resolverClient.Addr(t.Context(), nil, NewNodeRequest(registry, Namehash("eth")))
	require.ErrorIs(t, err, transport)
	require.ErrorContains(t, err, "eip137: addr: ")
}

func TestReadsRejectUndecodableReturns(t *testing.T) {
	eoa := types.MustNewAddressFromHex("0x000000000000000000000000000000000000beef")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x"
		return nil
	}).Times(4)
	client := NewRegistryReader(c)
	resolverClient := NewAddrResolverReader(c)

	owner, err := client.Owner(t.Context(), nil, NewNodeRequest(eoa, Namehash("eth")))
	require.ErrorContains(t, err, "eip137: owner: eip137: decodeOwner: ")
	require.Nil(t, owner)
	resolver, err := client.Resolver(t.Context(), nil, NewNodeRequest(eoa, Namehash("eth")))
	require.ErrorContains(t, err, "eip137: resolver: eip137: decodeResolver: ")
	require.Nil(t, resolver)
	ttl, err := client.TTL(t.Context(), nil, NewNodeRequest(eoa, Namehash("eth")))
	require.ErrorContains(t, err, "eip137: ttl: eip137: decodeTTL: ")
	require.Zero(t, ttl)
	addr, err := resolverClient.Addr(t.Context(), nil, NewNodeRequest(eoa, Namehash("eth")))
	require.ErrorContains(t, err, "eip137: addr: eip137: decodeAddr: ")
	require.Nil(t, addr)
}

func TestWritesSendCalldata(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	registry := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	beef := types.MustNewAddressFromHex("0x000000000000000000000000000000000000beef")
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(7).
		WithGasLimit(60_000).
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
	}).Times(4)
	client := NewRegistryWriter(c)

	setOwnerTx, err := client.SetOwner(t.Context(), opts, NewSetOwnerRequest(registry, Namehash("foo.eth"), beef))
	require.NoError(t, err)
	setOwnerHash, err := setOwnerTx.Hash()
	require.NoError(t, err)
	setSubnodeOwnerTx, err := client.SetSubnodeOwner(t.Context(), opts, NewSetSubnodeOwnerRequest(registry, Namehash("eth"), Labelhash("foo"), beef))
	require.NoError(t, err)
	setSubnodeOwnerHash, err := setSubnodeOwnerTx.Hash()
	require.NoError(t, err)
	setResolverTx, err := client.SetResolver(t.Context(), opts, NewSetResolverRequest(registry, Namehash("foo.eth"), beef))
	require.NoError(t, err)
	setResolverHash, err := setResolverTx.Hash()
	require.NoError(t, err)
	signed, err := client.SetTTL(t.Context(), opts, NewSetTTLRequest(registry, Namehash("foo.eth"), ^uint64(0)))
	require.NoError(t, err)
	setTTLHash, err := signed.Hash()
	require.NoError(t, err)
	require.Equal(t, uint64(7), signed.AddressNonce())

	require.Len(t, raws, 4)
	require.Equal(t, core.Keccak256(raws[0]).String(), setOwnerHash.String())
	require.Equal(t, core.Keccak256(raws[1]).String(), setSubnodeOwnerHash.String())
	require.Equal(t, core.Keccak256(raws[2]).String(), setResolverHash.String())
	require.Equal(t, core.Keccak256(raws[3]).String(), setTTLHash.String())
	var calldata []string
	for _, raw := range raws {
		decoded, err := core.DecodeTransaction(raw)
		require.NoError(t, err)
		require.True(t, decoded.(*core.DynamicFeeTx).To.Equal(registry))
		calldata = append(calldata, encoding.Hex.EncodePrefixed(decoded.(*core.DynamicFeeTx).Data))
	}
	require.Equal(t, []string{
		"0x5b0fc9c3de9b09fd7c5f901e23a3f19fecc54828e9c848539801e86591bd9801b019f84f000000000000000000000000000000000000000000000000000000000000beef",
		"0x06ab592393cdeb708b7545dc668eb9280176169d1c33cfd8ed6f04690a0bcc88a93fc4ae41b1a0649752af1b28b3dc29a1556eee781e4a4c3a1f7f53f90fa834de098c4d000000000000000000000000000000000000000000000000000000000000beef",
		"0x1896f70ade9b09fd7c5f901e23a3f19fecc54828e9c848539801e86591bd9801b019f84f000000000000000000000000000000000000000000000000000000000000beef",
		"0x14ab9038de9b09fd7c5f901e23a3f19fecc54828e9c848539801e86591bd9801b019f84f000000000000000000000000000000000000000000000000ffffffffffffffff",
	}, calldata)
}

func TestWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	registry := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(11).
		WithGasLimit(60_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "nonce too low"}).Twice()

	signed, err := NewRegistryWriter(c).SetTTL(t.Context(), bind.NewTransactOptions(key, tmpl), NewSetTTLRequest(registry, Namehash("eth"), 60))
	require.ErrorContains(t, err, "eip137: setTTL: ")
	require.ErrorContains(t, err, "nonce too low")
	require.NotNil(t, signed)
	require.Equal(t, uint64(11), signed.AddressNonce())
}

func TestInvalidRequestsDoNotCallRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	c := mocks.NewClient(t)
	reader := NewRegistryReader(c)
	resolverClient := NewAddrResolverReader(c)
	writer := NewRegistryWriter(c)
	opts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	registry := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	for _, req := range []*NodeRequest{nil, NewNodeRequest(nil, Namehash("eth")), NewNodeRequest(registry, nil)} {
		_, err = reader.Owner(t.Context(), nil, req)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "eip137: owner: ")
		_, err = reader.Resolver(t.Context(), nil, req)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "eip137: resolver: ")
		_, err = reader.TTL(t.Context(), nil, req)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "eip137: ttl: ")
		_, err = resolverClient.Addr(t.Context(), nil, req)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "eip137: addr: ")
	}

	signed, err := writer.SetOwner(t.Context(), opts, NewSetOwnerRequest(registry, Namehash("eth"), nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "eip137: setOwner: ")
	require.Nil(t, signed)
	signed, err = writer.SetSubnodeOwner(t.Context(), opts, NewSetSubnodeOwnerRequest(registry, Namehash("eth"), nil, registry))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "eip137: setSubnodeOwner: ")
	require.Nil(t, signed)
	for _, req := range []*SetResolverRequest{nil, NewSetResolverRequest(registry, nil, registry)} {
		signed, err = writer.SetResolver(t.Context(), opts, req)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "eip137: setResolver: ")
		require.Nil(t, signed)
	}
	signed, err = writer.SetTTL(t.Context(), opts, NewSetTTLRequest(nil, Namehash("eth"), 1))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "eip137: setTTL: ")
	require.Nil(t, signed)
}
