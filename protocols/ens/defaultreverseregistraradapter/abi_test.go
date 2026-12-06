package defaultreverseregistraradapter

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/defaultreverseregistrar"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestInterfaceIDs(t *testing.T) {
	var xor [4]byte
	for _, fn := range []*abi.Function{setNameFn, setNameWithHCAFn, defaultReverseRegistrarFn} {
		sel := fn.Selector()
		for i := range xor {
			xor[i] ^= sel[i]
		}
	}
	require.Equal(t, [4]byte{0x1c, 0x94, 0x67, 0x34}, IDefaultReverseRegistrarAdapterID)
	require.Equal(t, IDefaultReverseRegistrarAdapterID, xor)
	require.Equal(t, [4]byte{0x6f, 0x3f, 0xf7, 0x26}, IContractNamerID)
	require.Equal(t, IContractNamerID, [4]byte(isContractNamerFn.Selector()))
}

func TestSelectors(t *testing.T) {
	require.Equal(t, "0x3121db1c", encoding.Hex.EncodePrefixed(setNameFn.SelectorBytes()))
	require.Equal(t, "0xab863445", encoding.Hex.EncodePrefixed(setNameWithHCAFn.SelectorBytes()))
	require.Equal(t, "0x8633886d", encoding.Hex.EncodePrefixed(defaultReverseRegistrarFn.SelectorBytes()))
	require.Equal(t, "0x976d13cf", encoding.Hex.EncodePrefixed(standaloneHCAFactoryFn.SelectorBytes()))
	require.Equal(t, "0x48ee1bcc", encoding.Hex.EncodePrefixed(contractNamerFn.SelectorBytes()))

	sel := errUnauthorizedNamer.Selector()
	require.Equal(t, "0x0d1b7e4e", encoding.Hex.EncodePrefixed(sel[:]))
	sel = errHCADeploymentNotTrusted.Selector()
	require.Equal(t, "0x8d859048", encoding.Hex.EncodePrefixed(sel[:]))
	sel = errHCAOwnerMismatch.Selector()
	require.Equal(t, "0xa8f2205f", encoding.Hex.EncodePrefixed(sel[:]))
}

func TestEncodeCalls(t *testing.T) {
	account := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	namer := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	setName, err := EncodeSetName(account, "alice.eth")
	require.NoError(t, err)
	require.Equal(t, "0x3121db1c000000000000000000000000333333333333333333333333333333333333333300000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000009616c6963652e6574680000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(setName))
	cleared, err := EncodeSetName(account, "")
	require.NoError(t, err)
	require.Equal(t, "0x3121db1c000000000000000000000000333333333333333333333333333333333333333300000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(cleared))
	withHCA, err := EncodeSetNameWithHCA(account, "alice.eth")
	require.NoError(t, err)
	require.Equal(t, "0xab863445000000000000000000000000333333333333333333333333333333333333333300000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000009616c6963652e6574680000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(withHCA))
	isNamer, err := EncodeIsContractNamer(namer)
	require.NoError(t, err)
	require.Equal(t, "0x6f3ff7260000000000000000000000002222222222222222222222222222222222222222", encoding.Hex.EncodePrefixed(isNamer))
	require.Equal(t, "0x8633886d", encoding.Hex.EncodePrefixed(EncodeDefaultReverseRegistrar()))
	require.Equal(t, "0x976d13cf", encoding.Hex.EncodePrefixed(EncodeStandaloneHCAFactory()))
	require.Equal(t, "0x48ee1bcc", encoding.Hex.EncodePrefixed(EncodeContractNamer()))

	_, err = EncodeSetName(nil, "alice.eth")
	require.ErrorContains(t, err, "defaultreverseregistraradapter: encodeSetName: ")
	_, err = EncodeSetNameWithHCA(nil, "alice.eth")
	require.ErrorContains(t, err, "defaultreverseregistraradapter: encodeSetNameWithHCA: ")
	_, err = EncodeIsContractNamer(nil)
	require.ErrorContains(t, err, "defaultreverseregistraradapter: encodeIsContractNamer: ")
}

func TestDecodeReturns(t *testing.T) {
	raw, err := encoding.Hex.Decode("0x0000000000000000000000004f382928805ba0e23b30cfb75fc9e848e82dfd47")
	require.NoError(t, err)
	registrar, err := DecodeAddress(raw)
	require.NoError(t, err)
	require.True(t, registrar.Equal(types.MustNewAddressFromHex("0x4F382928805ba0e23B30cFB75fC9E848e82DFD47")))

	one := make([]byte, 32)
	one[31] = 1
	namer, err := DecodeIsContractNamer(one)
	require.NoError(t, err)
	require.True(t, namer)

	dirty := make([]byte, 32)
	dirty[0] = 1
	_, err = DecodeAddress(dirty)
	require.ErrorContains(t, err, "defaultreverseregistraradapter: decodeAddress: ")
	_, err = DecodeAddress(make([]byte, 31))
	require.ErrorContains(t, err, "defaultreverseregistraradapter: decodeAddress: ")
	two := make([]byte, 32)
	two[31] = 2
	_, err = DecodeIsContractNamer(two)
	require.ErrorContains(t, err, "defaultreverseregistraradapter: decodeIsContractNamer: ")
}

func TestDecodeError(t *testing.T) {
	tests := []struct {
		name string
		data string
		want error
		msg  string
	}{
		{"UnauthorizedNamer", "0x0d1b7e4e0000000000000000000000002222222222222222222222222222222222222222", ErrUnauthorizedNamer, "unauthorized namer: 0x2222222222222222222222222222222222222222"},
		{"HCADeploymentNotTrusted", "0x8d8590480000000000000000000000002222222222222222222222222222222222222222", ErrHCADeploymentNotTrusted, "hca deployment not trusted: 0x2222222222222222222222222222222222222222"},
		{"HCAOwnerMismatch", "0xa8f2205f00000000000000000000000022222222222222222222222222222222222222220000000000000000000000003333333333333333333333333333333333333333", ErrHCAOwnerMismatch, "hca owner mismatch: account 0x2222222222222222222222222222222222222222, hca owner 0x3333333333333333333333333333333333333333"},
		{"UnauthorizedNamer truncated", "0x0d1b7e4e", ErrUnauthorizedNamer, "unauthorized namer"},
		{"HCADeploymentNotTrusted truncated", "0x8d85904800", ErrHCADeploymentNotTrusted, "hca deployment not trusted"},
		{"HCAOwnerMismatch truncated", "0xa8f2205f", ErrHCAOwnerMismatch, "hca owner mismatch"},
		{"registrar not controller", "0x08c379a000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000028436f6e74726f6c6c61626c653a2043616c6c6572206973206e6f74206120636f6e74726f6c6c6572000000000000000000000000000000000000000000000000", defaultreverseregistrar.ErrNotController, "caller is not a controller"},
		{"registrar not owner", "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000204f776e61626c653a2063616c6c6572206973206e6f7420746865206f776e6572", erc173.ErrUnauthorizedAccount, "caller is not the owner"},
		{"registrar invalid signature", "0x8baa579f", defaultreverseregistrar.ErrInvalidSignature, "invalid signature"},
		{"other reason", "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000036e6f700000000000000000000000000000000000000000000000000000000000", ErrUnknown, "unknown revert: 0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000036e6f700000000000000000000000000000000000000000000000000000000000"},
		{"unknown selector", "0xdeadbeef", ErrUnknown, "unknown revert: 0xdeadbeef"},
		{"short", "0x0102", ErrUnknown, "unknown revert: 0x0102"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := encoding.Hex.Decode(tc.data)
			require.NoError(t, err)
			err = DecodeError(raw)
			require.ErrorIs(t, err, tc.want)
			require.NotErrorIs(t, err, defaultreverseregistrar.ErrUnknown)
			require.EqualError(t, err, tc.msg)
		})
	}
}

func TestDecodeErrorTypedFields(t *testing.T) {
	raw, err := encoding.Hex.Decode("0x0d1b7e4e0000000000000000000000002222222222222222222222222222222222222222")
	require.NoError(t, err)
	namer, ok := errors.AsType[*AddressError](DecodeError(raw))
	require.True(t, ok)
	require.Equal(t, ErrUnauthorizedNamer, namer.Err)
	require.True(t, namer.Address.Equal(types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")))
	require.NotErrorIs(t, namer, ErrHCADeploymentNotTrusted)

	raw, err = encoding.Hex.Decode("0x8d8590480000000000000000000000002222222222222222222222222222222222222222")
	require.NoError(t, err)
	hca, ok := errors.AsType[*AddressError](DecodeError(raw))
	require.True(t, ok)
	require.Equal(t, ErrHCADeploymentNotTrusted, hca.Err)
	require.NotErrorIs(t, hca, ErrUnauthorizedNamer)

	raw, err = encoding.Hex.Decode("0xa8f2205f00000000000000000000000022222222222222222222222222222222222222220000000000000000000000003333333333333333333333333333333333333333")
	require.NoError(t, err)
	mismatch, ok := errors.AsType[*HCAOwnerMismatchError](DecodeError(raw))
	require.True(t, ok)
	require.True(t, mismatch.Account.Equal(types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")))
	require.True(t, mismatch.HCAOwner.Equal(types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")))
}

func TestMapRevertError(t *testing.T) {
	require.NoError(t, MapRevertError(nil))
	var success *rpc.ResponseError
	require.NoError(t, MapRevertError(success))

	plain := errors.New("dial tcp: connection refused")
	require.Equal(t, plain, MapRevertError(plain))

	for _, data := range []string{``, `"0x"`, `"0xzz"`, `"0x0d1b"`, `{"x":1}`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		require.Equal(t, rpcErr, MapRevertError(rpcErr), data)
	}

	var rpcErr *rpc.ResponseError
	namer := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x0d1b7e4e0000000000000000000000002222222222222222222222222222222222222222"`)}
	mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", namer))
	require.ErrorIs(t, mapped, ErrUnauthorizedNamer)
	_, ok := errors.AsType[*AddressError](mapped)
	require.True(t, ok)
	require.ErrorAs(t, mapped, &rpcErr)
	require.ErrorContains(t, mapped, "unauthorized namer: 0x2222222222222222222222222222222222222222: rpc: eth_call: ")

	unknown := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}
	mapped = MapRevertError(unknown)
	require.ErrorIs(t, mapped, ErrUnknown)
	require.NotErrorIs(t, mapped, defaultreverseregistrar.ErrUnknown)
	require.EqualError(t, mapped, "unknown revert: 0xdeadbeef: "+unknown.Error())
}
