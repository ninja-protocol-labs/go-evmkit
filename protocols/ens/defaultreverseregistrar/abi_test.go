package defaultreverseregistrar

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestInterfaceIDs(t *testing.T) {
	require.Equal(t, [4]byte{0x0c, 0x44, 0xfe, 0xda}, IDefaultReverseRegistrarID)
	require.Equal(t, [4]byte{0x4e, 0xc3, 0xbd, 0x23}, IStandaloneReverseRegistrarID)

	var xor [4]byte
	for _, fn := range []*abi.Function{setNameFn, setNameForAddrWithSignatureFn, setNameForAddrFn} {
		sel := fn.Selector()
		for i := range xor {
			xor[i] ^= sel[i]
		}
	}
	require.Equal(t, IDefaultReverseRegistrarID, xor)
	require.Equal(t, IStandaloneReverseRegistrarID, [4]byte(nameForAddrFn.Selector()))
	require.Equal(t, 3600, MaxSignatureExpiry)
}

func TestSelectorsAndTopics(t *testing.T) {
	require.Equal(t, "0xc47f0027", encoding.Hex.EncodePrefixed(setNameFn.SelectorBytes()))
	require.Equal(t, "0xc9119941", encoding.Hex.EncodePrefixed(setNameForAddrFn.SelectorBytes()))
	require.Equal(t, "0x012a67bc", encoding.Hex.EncodePrefixed(setNameForAddrWithSignatureFn.SelectorBytes()))
	require.Equal(t, "0x4ec3bd23", encoding.Hex.EncodePrefixed(nameForAddrFn.SelectorBytes()))
	require.Equal(t, "0xda8c229e", encoding.Hex.EncodePrefixed(controllersFn.SelectorBytes()))
	require.Equal(t, "0xe0dba60f", encoding.Hex.EncodePrefixed(setControllerFn.SelectorBytes()))
	require.Equal(t, "0x715018a6", encoding.Hex.EncodePrefixed(renounceOwnershipFn.SelectorBytes()))

	sel := errInvalidSignature.Selector()
	require.Equal(t, "0x8baa579f", encoding.Hex.EncodePrefixed(sel[:]))
	sel = errSignatureExpired.Selector()
	require.Equal(t, "0x0819bdcd", encoding.Hex.EncodePrefixed(sel[:]))
	sel = errSignatureExpiryTooHigh.Selector()
	require.Equal(t, "0x5e4989ee", encoding.Hex.EncodePrefixed(sel[:]))

	topic, ok := nameForAddrChangedEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0x8af7a4c7007a33f680904f3b64733396b730fef22d79555dee29801ca2e479a9", encoding.Hex.EncodePrefixed(topic[:]))
	topic, ok = controllerChangedEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0x4c97694570a07277810af7e5669ffd5f6a2d6b74b6e9a274b8b870fd5114cf87", encoding.Hex.EncodePrefixed(topic[:]))
}

func TestSetNameForAddrHash(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x4F382928805ba0e23B30cFB75fC9E848e82DFD47")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	hash, err := SetNameForAddrHash(contract, addr, 1700000000, "evmkit.eth")
	require.NoError(t, err)
	require.Equal(t, "0x7969b221957189c7dd0c8ab7345b6614930085cd391390da8dffcf61c943e41e", hash.String())

	other, err := SetNameForAddrHash(types.MustNewAddressFromHex("0x283F227c4Bd38ecE252C4Ae7ECE650B0e913f1f9"), addr, 1700000000, "evmkit.eth")
	require.NoError(t, err)
	require.NotEqual(t, hash.String(), other.String())
	other, err = SetNameForAddrHash(contract, addr, 1700000001, "evmkit.eth")
	require.NoError(t, err)
	require.NotEqual(t, hash.String(), other.String())
	other, err = SetNameForAddrHash(contract, addr, 1700000000, "")
	require.NoError(t, err)
	require.NotEqual(t, hash.String(), other.String())

	_, err = SetNameForAddrHash(nil, addr, 1, "x")
	require.EqualError(t, err, "defaultreverseregistrar: setNameForAddrHash: contract or addr is nil")
	_, err = SetNameForAddrHash(contract, nil, 1, "x")
	require.EqualError(t, err, "defaultreverseregistrar: setNameForAddrHash: contract or addr is nil")
}

func TestEncodeCalls(t *testing.T) {
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	controller := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	signature := make([]byte, 65)
	for i := range signature {
		signature[i] = 0xab
	}

	setName, err := EncodeSetName("evmkit.eth")
	require.NoError(t, err)
	require.Equal(t, "0xc47f00270000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e65746800000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(setName))
	setNameForAddr, err := EncodeSetNameForAddr(addr, "evmkit.eth")
	require.NoError(t, err)
	require.Equal(t, "0xc911994100000000000000000000000011111111111111111111111111111111111111110000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e65746800000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(setNameForAddr))
	withSignature, err := EncodeSetNameForAddrWithSignature(addr, 1700000000, "evmkit.eth", signature)
	require.NoError(t, err)
	require.Equal(t, "0x012a67bc0000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000006553f100000000000000000000000000000000000000000000000000000000000000008000000000000000000000000000000000000000000000000000000000000000c0000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e657468000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000041ababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababab00000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(withSignature))
	nameForAddr, err := EncodeNameForAddr(addr)
	require.NoError(t, err)
	require.Equal(t, "0x4ec3bd230000000000000000000000001111111111111111111111111111111111111111", encoding.Hex.EncodePrefixed(nameForAddr))
	controllers, err := EncodeControllers(controller)
	require.NoError(t, err)
	require.Equal(t, "0xda8c229e0000000000000000000000002222222222222222222222222222222222222222", encoding.Hex.EncodePrefixed(controllers))
	setController, err := EncodeSetController(controller, true)
	require.NoError(t, err)
	require.Equal(t, "0xe0dba60f00000000000000000000000022222222222222222222222222222222222222220000000000000000000000000000000000000000000000000000000000000001", encoding.Hex.EncodePrefixed(setController))
	require.Equal(t, "0x715018a6", encoding.Hex.EncodePrefixed(EncodeRenounceOwnership()))
}

func TestEncodeCallsRejectNilAddresses(t *testing.T) {
	_, err := EncodeSetNameForAddr(nil, "x")
	require.ErrorContains(t, err, "defaultreverseregistrar: encodeSetNameForAddr: ")
	_, err = EncodeSetNameForAddrWithSignature(nil, 1, "x", []byte{0x01})
	require.ErrorContains(t, err, "defaultreverseregistrar: encodeSetNameForAddrWithSignature: ")
	_, err = EncodeNameForAddr(nil)
	require.ErrorContains(t, err, "defaultreverseregistrar: encodeNameForAddr: ")
	_, err = EncodeControllers(nil)
	require.ErrorContains(t, err, "defaultreverseregistrar: encodeControllers: ")
	_, err = EncodeSetController(nil, true)
	require.ErrorContains(t, err, "defaultreverseregistrar: encodeSetController: ")
}

func TestDecodeReturns(t *testing.T) {
	raw, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e65746800000000000000000000000000000000000000000000")
	require.NoError(t, err)
	name, err := DecodeNameForAddr(raw)
	require.NoError(t, err)
	require.Equal(t, "evmkit.eth", name)

	raw, err = encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	name, err = DecodeNameForAddr(raw)
	require.NoError(t, err)
	require.Empty(t, name)

	raw, err = encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	enabled, err := DecodeControllers(raw)
	require.NoError(t, err)
	require.True(t, enabled)
	enabled, err = DecodeControllers(make([]byte, 32))
	require.NoError(t, err)
	require.False(t, enabled)
}

func TestDecodeReturnsRejectMalformedData(t *testing.T) {
	_, err := DecodeNameForAddr(nil)
	require.ErrorContains(t, err, "defaultreverseregistrar: decodeNameForAddr: ")
	_, err = DecodeNameForAddr(make([]byte, 31))
	require.ErrorContains(t, err, "defaultreverseregistrar: decodeNameForAddr: ")
	_, err = DecodeControllers(nil)
	require.ErrorContains(t, err, "defaultreverseregistrar: decodeControllers: ")
	two := make([]byte, 32)
	two[31] = 2
	_, err = DecodeControllers(two)
	require.ErrorContains(t, err, "defaultreverseregistrar: decodeControllers: ")
}

func TestDecodeError(t *testing.T) {
	tests := []struct {
		name string
		data string
		want error
		msg  string
	}{
		{"InvalidSignature", "0x8baa579f", ErrInvalidSignature, "invalid signature"},
		{"SignatureExpired", "0x0819bdcd", ErrSignatureExpired, "signature expired"},
		{"SignatureExpiryTooHigh", "0x5e4989ee", ErrSignatureExpiryTooHigh, "signature expiry too high"},
		{"not a controller", "0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000028436f6e74726f6c6c61626c653a2043616c6c6572206973206e6f74206120636f6e74726f6c6c6572000000000000000000000000000000000000000000000000", ErrNotController, "caller is not a controller"},
		{"not the owner", "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000204f776e61626c653a2063616c6c6572206973206e6f7420746865206f776e6572", erc173.ErrUnauthorizedAccount, "caller is not the owner"},
		{"zero owner", "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000264f776e61626c653a206e6577206f776e657220697320746865207a65726f20616464726573730000000000000000000000000000000000000000000000000000", erc173.ErrInvalidOwner, "invalid owner"},
		{"other reason", "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000036e6f700000000000000000000000000000000000000000000000000000000000", ErrUnknown, "unknown revert: nop"},
		{"truncated Error(string)", "0x08c379a0", ErrUnknown, "unknown revert: 0x08c379a0"},
		{"unknown selector", "0xdeadbeef", ErrUnknown, "unknown revert: 0xdeadbeef"},
		{"short", "0x0102", ErrUnknown, "unknown revert: 0x0102"},
		{"empty", "0x", ErrUnknown, "unknown revert: 0x"},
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

	for _, data := range []string{``, `"0x"`, `"0xzz"`, `"0x8baa"`, `{"x":1}`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		require.Equal(t, rpcErr, MapRevertError(rpcErr), data)
	}

	var rpcErr *rpc.ResponseError

	expired := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x0819bdcd"`)}
	mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", expired))
	require.ErrorIs(t, mapped, ErrSignatureExpired)
	require.ErrorAs(t, mapped, &rpcErr)
	require.ErrorContains(t, mapped, "signature expired: rpc: eth_call: ")

	owner := &rpc.ResponseError{Code: 3, Message: "execution reverted: Ownable: caller is not the owner", Data: jsontext.Value(`"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000204f776e61626c653a2063616c6c6572206973206e6f7420746865206f776e6572"`)}
	mapped = MapRevertError(owner)
	require.ErrorIs(t, mapped, erc173.ErrUnauthorizedAccount)
	require.NotErrorIs(t, mapped, ErrUnknown)
	require.ErrorAs(t, mapped, &rpcErr)

	unknown := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}
	mapped = MapRevertError(unknown)
	require.ErrorIs(t, mapped, ErrUnknown)
	require.EqualError(t, mapped, "unknown revert: 0xdeadbeef: "+unknown.Error())
}
