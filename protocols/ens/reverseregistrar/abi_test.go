package reverseregistrar

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorsAndTopics(t *testing.T) {
	require.Equal(t, "0x65669631", encoding.Hex.EncodePrefixed(claimForAddrFn.SelectorBytes()))
	require.Equal(t, "0x7a806d6b", encoding.Hex.EncodePrefixed(setNameForAddrFn.SelectorBytes()))
	require.Equal(t, "0xc66485b2", encoding.Hex.EncodePrefixed(setDefaultResolverFn.SelectorBytes()))
	require.Equal(t, "0x828eab0e", encoding.Hex.EncodePrefixed(defaultResolverFn.SelectorBytes()))
	require.Equal(t, "0x3f15457f", encoding.Hex.EncodePrefixed(ensFn.SelectorBytes()))
	require.Equal(t, "0xda8c229e", encoding.Hex.EncodePrefixed(controllersFn.SelectorBytes()))
	require.Equal(t, "0xe0dba60f", encoding.Hex.EncodePrefixed(setControllerFn.SelectorBytes()))
	require.Equal(t, "0x715018a6", encoding.Hex.EncodePrefixed(renounceOwnershipFn.SelectorBytes()))

	topic, ok := reverseClaimedEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0x6ada868dd3058cf77a48a74489fd7963688e5464b2b0fa957ace976243270e92", encoding.Hex.EncodePrefixed(topic[:]))
	topic, ok = defaultResolverChangedEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0xeae17a84d9eb83d8c8eb317f9e7d64857bc363fa51674d996c023f4340c577cf", encoding.Hex.EncodePrefixed(topic[:]))
	topic, ok = controllerChangedEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0x4c97694570a07277810af7e5669ffd5f6a2d6b74b6e9a274b8b870fd5114cf87", encoding.Hex.EncodePrefixed(topic[:]))
}

func TestEncodeCalls(t *testing.T) {
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	owner := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	resolver := types.MustNewAddressFromHex("0xE99638b40E4Fff0129D56f03b55b6bbC4BBE49b5")

	claim, err := EncodeClaimForAddr(addr, owner, resolver)
	require.NoError(t, err)
	require.Equal(t, "0x6566963100000000000000000000000011111111111111111111111111111111111111110000000000000000000000002222222222222222222222222222222222222222000000000000000000000000e99638b40e4fff0129d56f03b55b6bbc4bbe49b5", encoding.Hex.EncodePrefixed(claim))
	setName, err := EncodeSetNameForAddr(addr, owner, resolver, "evmkit.eth")
	require.NoError(t, err)
	require.Equal(t, "0x7a806d6b00000000000000000000000011111111111111111111111111111111111111110000000000000000000000002222222222222222222222222222222222222222000000000000000000000000e99638b40e4fff0129d56f03b55b6bbc4bbe49b50000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e65746800000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(setName))
	setDefault, err := EncodeSetDefaultResolver(resolver)
	require.NoError(t, err)
	require.Equal(t, "0xc66485b2000000000000000000000000e99638b40e4fff0129d56f03b55b6bbc4bbe49b5", encoding.Hex.EncodePrefixed(setDefault))
	controllers, err := EncodeControllers(owner)
	require.NoError(t, err)
	require.Equal(t, "0xda8c229e0000000000000000000000002222222222222222222222222222222222222222", encoding.Hex.EncodePrefixed(controllers))
	setController, err := EncodeSetController(owner, false)
	require.NoError(t, err)
	require.Equal(t, "0xe0dba60f00000000000000000000000022222222222222222222222222222222222222220000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(setController))
	require.Equal(t, "0x828eab0e", encoding.Hex.EncodePrefixed(EncodeDefaultResolver()))
	require.Equal(t, "0x3f15457f", encoding.Hex.EncodePrefixed(EncodeENS()))
	require.Equal(t, "0x715018a6", encoding.Hex.EncodePrefixed(EncodeRenounceOwnership()))
}

func TestEncodeCallsRejectNilAddresses(t *testing.T) {
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	_, err := EncodeClaimForAddr(addr, nil, addr)
	require.ErrorContains(t, err, "reverseregistrar: encodeClaimForAddr: ")
	_, err = EncodeSetNameForAddr(addr, addr, nil, "x")
	require.ErrorContains(t, err, "reverseregistrar: encodeSetNameForAddr: ")
	_, err = EncodeSetDefaultResolver(nil)
	require.ErrorContains(t, err, "reverseregistrar: encodeSetDefaultResolver: ")
	_, err = EncodeControllers(nil)
	require.ErrorContains(t, err, "reverseregistrar: encodeControllers: ")
	_, err = EncodeSetController(nil, true)
	require.ErrorContains(t, err, "reverseregistrar: encodeSetController: ")
}

func TestDecodeReturns(t *testing.T) {
	raw, err := encoding.Hex.Decode("0x00000000000000000000000000000000000c2e074ec69a0dfb2997ba6c7d2e1e")
	require.NoError(t, err)
	registry, err := DecodeAddress(raw)
	require.NoError(t, err)
	require.True(t, registry.Equal(types.MustNewAddressFromHex("0x00000000000C2E074eC69A0dFb2997BA6C7d2e1e")))

	raw, err = encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	enabled, err := DecodeControllers(raw)
	require.NoError(t, err)
	require.True(t, enabled)

	_, err = DecodeAddress(make([]byte, 31))
	require.ErrorContains(t, err, "reverseregistrar: decodeAddress: ")
	dirty := make([]byte, 32)
	dirty[0] = 1
	_, err = DecodeAddress(dirty)
	require.ErrorContains(t, err, "reverseregistrar: decodeAddress: ")
	two := make([]byte, 32)
	two[31] = 2
	_, err = DecodeControllers(two)
	require.ErrorContains(t, err, "reverseregistrar: decodeControllers: ")
}

func TestDecodeError(t *testing.T) {
	tests := []struct {
		name string
		data string
		want error
		msg  string
	}{
		{"unauthorised", "0x08c379a00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000005b526576657273655265676973747261723a2043616c6c6572206973206e6f74206120636f6e74726f6c6c6572206f7220617574686f72697365642062792061646472657373206f7220746865206164647265737320697473656c660000000000", ErrUnauthorised, "caller is not a controller or authorised by address"},
		{"zero resolver", "0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000030526576657273655265676973747261723a205265736f6c7665722061646472657373206d757374206e6f74206265203000000000000000000000000000000000", ErrZeroResolver, "resolver address must not be 0"},
		{"not the owner", "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000204f776e61626c653a2063616c6c6572206973206e6f7420746865206f776e6572", erc173.ErrUnauthorizedAccount, "caller is not the owner"},
		{"zero owner", "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000264f776e61626c653a206e6577206f776e657220697320746865207a65726f20616464726573730000000000000000000000000000000000000000000000000000", erc173.ErrInvalidOwner, "invalid owner"},
		{"other reason", "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000036e6f700000000000000000000000000000000000000000000000000000000000", ErrUnknown, "unknown revert: nop"},
		{"panic", "0x4e487b710000000000000000000000000000000000000000000000000000000000000011", ErrUnknown, "unknown revert: panic code 0x11"},
		{"truncated Error(string)", "0x08c379a0", ErrUnknown, "unknown revert: 0x08c379a0"},
		{"unknown selector", "0xdeadbeef", ErrUnknown, "unknown revert: 0xdeadbeef"},
		{"short", "0x0102", ErrUnknown, "unknown revert: 0x0102"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := encoding.Hex.Decode(tc.data)
			require.NoError(t, err)
			err = DecodeError(raw)
			require.ErrorIs(t, err, tc.want)
			require.EqualError(t, err, tc.msg)
		})
	}
}

func TestMapRevertError(t *testing.T) {
	require.NoError(t, MapRevertError(nil))
	var success *rpc.ResponseError
	require.NoError(t, MapRevertError(success))

	plain := errors.New("dial tcp: connection refused")
	require.Equal(t, plain, MapRevertError(plain))

	for _, data := range []string{``, `"0x"`, `"0xzz"`, `"0x08c3"`, `{"x":1}`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		require.Equal(t, rpcErr, MapRevertError(rpcErr), data)
	}

	var rpcErr *rpc.ResponseError

	unauthorised := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x08c379a00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000005b526576657273655265676973747261723a2043616c6c6572206973206e6f74206120636f6e74726f6c6c6572206f7220617574686f72697365642062792061646472657373206f7220746865206164647265737320697473656c660000000000"`)}
	mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", unauthorised))
	require.ErrorIs(t, mapped, ErrUnauthorised)
	require.ErrorAs(t, mapped, &rpcErr)
	require.ErrorContains(t, mapped, "caller is not a controller or authorised by address: rpc: eth_call: ")

	unknown := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}
	mapped = MapRevertError(unknown)
	require.ErrorIs(t, mapped, ErrUnknown)
	require.EqualError(t, mapped, "unknown revert: 0xdeadbeef: "+unknown.Error())
}
