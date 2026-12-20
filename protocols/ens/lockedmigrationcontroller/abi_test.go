package lockedmigrationcontroller

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/unlockedmigrationcontroller"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectors(t *testing.T) {
	for want, calldata := range map[string][]byte{
		"0x192cf07d": EncodeNameWrapper(),
		"0x5c1a6b68": EncodeGraveyard(),
		"0x47500708": EncodeETHRegistry(),
		"0x18ad9b71": EncodeVerifiableFactory(),
		"0x547c9d2d": EncodeWrapperRegistryImpl(),
		"0xf923b685": EncodePublicResolverSet(),
		"0xffeb4a30": EncodePublicResolver(),
		"0x48ee1bcc": EncodeContractNamer(),
		"0x6e7a2116": EncodeWrappedNode(),
		"0x9b224b1d": EncodeWrappedName(),
	} {
		require.Equal(t, want, encoding.Hex.EncodePrefixed(calldata))
	}

	namer, err := EncodeIsContractNamer(types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"))
	require.NoError(t, err)
	require.Equal(t, "0x6f3ff7260000000000000000000000002222222222222222222222222222222222222222", encoding.Hex.EncodePrefixed(namer))
	_, err = EncodeIsContractNamer(nil)
	require.ErrorContains(t, err, "lockedmigrationcontroller: encodeIsContractNamer: ")
	require.Equal(t, unlockedmigrationcontroller.IContractNamerID, erc165.NewInterfaceID(isContractNamerFn.Selector()))

	for want, e := range map[string]*abi.Error{
		"0x1bfe8f0a": errNameNotLocked,
		"0xa4f07713": errFrozenTokenApproval,
	} {
		sel := e.Selector()
		require.Equal(t, want, encoding.Hex.EncodePrefixed(sel[:]))
	}
}

func TestDecodeReturns(t *testing.T) {
	raw, err := encoding.Hex.Decode("0x000000000000000000000000da70306c98e97ece36f997a21368e53298572991")
	require.NoError(t, err)
	factory, err := DecodeAddress(raw)
	require.NoError(t, err)
	require.Equal(t, "0xDa70306C98E97eCe36F997a21368e53298572991", factory.String())

	raw, err = encoding.Hex.Decode("0x93cdeb708b7545dc668eb9280176169d1c33cfd8ed6f04690a0bcc88a93fc4ae")
	require.NoError(t, err)
	node, err := DecodeWrappedNode(raw)
	require.NoError(t, err)
	require.Equal(t, "0x93cdeb708b7545dc668eb9280176169d1c33cfd8ed6f04690a0bcc88a93fc4ae", node.String())

	raw, err = encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000050365746800000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	name, err := DecodeWrappedName(raw)
	require.NoError(t, err)
	require.Equal(t, []byte("\x03eth\x00"), name)

	raw, err = encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	namer, err := DecodeIsContractNamer(raw)
	require.NoError(t, err)
	require.True(t, namer)

	dirty := make([]byte, 32)
	dirty[0] = 1
	_, err = DecodeAddress(dirty)
	require.ErrorContains(t, err, "lockedmigrationcontroller: decodeAddress: ")
	_, err = DecodeWrappedNode(dirty[:31])
	require.ErrorContains(t, err, "lockedmigrationcontroller: decodeWrappedNode: ")
	_, err = DecodeWrappedName(dirty)
	require.ErrorContains(t, err, "lockedmigrationcontroller: decodeWrappedName: ")
	_, err = DecodeIsContractNamer(dirty)
	require.ErrorContains(t, err, "lockedmigrationcontroller: decodeIsContractNamer: ")
}

func TestDecodeError(t *testing.T) {
	tests := []struct {
		name string
		data string
		want error
		msg  string
	}{
		{"NameNotLocked", "0x1bfe8f0a881871fc093eb89c3fdef658714f9e7d93a85830b400b4a0b6d61f70ef2849fc", ErrNameNotLocked, "name is not locked: token 0x881871fc093eb89c3fdef658714f9e7d93a85830b400b4a0b6d61f70ef2849fc"},
		{"FrozenTokenApproval", "0xa4f07713881871fc093eb89c3fdef658714f9e7d93a85830b400b4a0b6d61f70ef2849fc", ErrFrozenTokenApproval, "frozen token approval: token 0x881871fc093eb89c3fdef658714f9e7d93a85830b400b4a0b6d61f70ef2849fc"},
		{"wrapped NameNotLocked", "0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000058577261707065644572726f723a3a30783162666538663061383831383731666330393365623839633366646566363538373134663965376439336138353833306234303062346130623664363166373065663238343966630000000000000000", ErrNameNotLocked, "name is not locked: token 0x881871fc093eb89c3fdef658714f9e7d93a85830b400b4a0b6d61f70ef2849fc"},
		{"wrapped FrozenTokenApproval", "0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000058577261707065644572726f723a3a30786134663037373133383831383731666330393365623839633366646566363538373134663965376439336138353833306234303062346130623664363166373065663238343966630000000000000000", ErrFrozenTokenApproval, "frozen token approval: token 0x881871fc093eb89c3fdef658714f9e7d93a85830b400b4a0b6d61f70ef2849fc"},
		{"wrapped InvalidOwner", "0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000018577261707065644572726f723a3a307834396532376366660000000000000000", unlockedmigrationcontroller.ErrInvalidOwner, "invalid owner"},
		{"wrapped NameDataMismatch", "0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000058577261707065644572726f723a3a30786564656333353639383831383731666330393365623839633366646566363538373134663965376439336138353833306234303062346130623664363166373065663238343966630000000000000000", unlockedmigrationcontroller.ErrNameDataMismatch, "name data mismatch: token 0x881871fc093eb89c3fdef658714f9e7d93a85830b400b4a0b6d61f70ef2849fc"},
		{"wrapped UnauthorizedCaller", "0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000058577261707065644572726f723a3a30786438366164396366303030303030303030303030303030303030303030303030616630316137353139363237336137656564356337343434356162353366336130613737356639390000000000000000", unlockedmigrationcontroller.ErrUnauthorizedCaller, "unauthorized caller: 0xAF01A75196273a7eEd5C74445Ab53f3A0a775F99"},
		{"InvalidData", "0x5cb045db", unlockedmigrationcontroller.ErrInvalidData, "invalid migration data"},
		{"NameNotLocked truncated", "0x1bfe8f0a", ErrNameNotLocked, "name is not locked"},
		{"FrozenTokenApproval truncated", "0xa4f0771300", ErrFrozenTokenApproval, "frozen token approval"},
		{"NameWrapper OperationProhibited", "0xa2a72013881871fc093eb89c3fdef658714f9e7d93a85830b400b4a0b6d61f70ef2849fc", unlockedmigrationcontroller.ErrUnknown, "unknown revert: 0xa2a72013881871fc093eb89c3fdef658714f9e7d93a85830b400b4a0b6d61f70ef2849fc"},
		{"NameWrapper reason", "0x08c379a00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000002a455243313135353a20696e73756666696369656e742062616c616e636520666f72207472616e7366657200000000000000000000000000000000000000000000", unlockedmigrationcontroller.ErrUnknown, "unknown revert: ERC1155: insufficient balance for transfer"},
		{"short", "0x0102", unlockedmigrationcontroller.ErrUnknown, "unknown revert: 0x0102"},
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

func TestDecodeErrorTypedFields(t *testing.T) {
	raw, err := encoding.Hex.Decode("0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000058577261707065644572726f723a3a30783162666538663061383831383731666330393365623839633366646566363538373134663965376439336138353833306234303062346130623664363166373065663238343966630000000000000000")
	require.NoError(t, err)
	notLocked, ok := errors.AsType[*unlockedmigrationcontroller.TokenError](DecodeError(raw))
	require.True(t, ok)
	require.Equal(t, ErrNameNotLocked, notLocked.Err)
	require.Zero(t, notLocked.TokenID.Cmp(unlockedmigrationcontroller.WrappedTokenID("widget")))
	require.NotErrorIs(t, notLocked, unlockedmigrationcontroller.ErrNameIsLocked)

	raw, err = encoding.Hex.Decode("0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000058577261707065644572726f723a3a30786134663037373133383831383731666330393365623839633366646566363538373134663965376439336138353833306234303062346130623664363166373065663238343966630000000000000000")
	require.NoError(t, err)
	frozen, ok := errors.AsType[*unlockedmigrationcontroller.TokenError](DecodeError(raw))
	require.True(t, ok)
	require.Equal(t, ErrFrozenTokenApproval, frozen.Err)
	require.Zero(t, frozen.TokenID.Cmp(unlockedmigrationcontroller.WrappedTokenID("widget")))

	raw, err = encoding.Hex.Decode("0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000058577261707065644572726f723a3a30786438366164396366303030303030303030303030303030303030303030303030616630316137353139363237336137656564356337343434356162353366336130613737356639390000000000000000")
	require.NoError(t, err)
	caller, ok := errors.AsType[*unlockedmigrationcontroller.UnauthorizedCallerError](DecodeError(raw))
	require.True(t, ok)
	require.Equal(t, "0xAF01A75196273a7eEd5C74445Ab53f3A0a775F99", caller.Caller.String())
}

func TestMapRevertError(t *testing.T) {
	require.NoError(t, MapRevertError(nil))
	var success *rpc.ResponseError
	require.NoError(t, MapRevertError(success))

	plain := errors.New("dial tcp: connection refused")
	require.Equal(t, plain, MapRevertError(plain))

	for _, data := range []string{``, `"0x"`, `"0xzz"`, `"0x1bfe"`, `{"x":1}`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		require.Equal(t, rpcErr, MapRevertError(rpcErr), data)
	}

	var rpcErr *rpc.ResponseError
	wrapped := &rpc.ResponseError{Code: 3, Message: "execution reverted: WrappedError::0x1bfe8f0a…", Data: jsontext.Value(`"0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000058577261707065644572726f723a3a30783162666538663061383831383731666330393365623839633366646566363538373134663965376439336138353833306234303062346130623664363166373065663238343966630000000000000000"`)}
	mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", wrapped))
	require.ErrorIs(t, mapped, ErrNameNotLocked)
	require.ErrorAs(t, mapped, &rpcErr)
	require.ErrorContains(t, mapped, "name is not locked: token 0x881871fc")

	unknown := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}
	mapped = MapRevertError(unknown)
	require.ErrorIs(t, mapped, unlockedmigrationcontroller.ErrUnknown)
	require.EqualError(t, mapped, "unknown revert: 0xdeadbeef: "+unknown.Error())
}
