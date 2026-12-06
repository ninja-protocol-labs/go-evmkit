package reverseregistraradapter

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/reverseregistrar"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestInterfaceIDs(t *testing.T) {
	var xor [4]byte
	for _, fn := range []*abi.Function{claimFn, claimWithHCAFn, reverseRegistrarFn} {
		sel := fn.Selector()
		for i := range xor {
			xor[i] ^= sel[i]
		}
	}
	require.Equal(t, [4]byte{0x7d, 0xee, 0xbf, 0x61}, IReverseRegistrarAdapterID)
	require.Equal(t, IReverseRegistrarAdapterID, xor)
	require.Equal(t, [4]byte{0x6f, 0x3f, 0xf7, 0x26}, IContractNamerID)
	require.Equal(t, IContractNamerID, [4]byte(isContractNamerFn.Selector()))
}

func TestSelectors(t *testing.T) {
	require.Equal(t, "0x21c0b342", encoding.Hex.EncodePrefixed(claimFn.SelectorBytes()))
	require.Equal(t, "0xc90695df", encoding.Hex.EncodePrefixed(claimWithHCAFn.SelectorBytes()))
	require.Equal(t, "0x952899fc", encoding.Hex.EncodePrefixed(reverseRegistrarFn.SelectorBytes()))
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
	resolver := types.MustNewAddressFromHex("0xE99638b40E4Fff0129D56f03b55b6bbC4BBE49b5")

	claim, err := EncodeClaim(account, resolver)
	require.NoError(t, err)
	require.Equal(t, "0x21c0b3420000000000000000000000003333333333333333333333333333333333333333000000000000000000000000e99638b40e4fff0129d56f03b55b6bbc4bbe49b5", encoding.Hex.EncodePrefixed(claim))
	claimWithHCA, err := EncodeClaimWithHCA(account, resolver)
	require.NoError(t, err)
	require.Equal(t, "0xc90695df0000000000000000000000003333333333333333333333333333333333333333000000000000000000000000e99638b40e4fff0129d56f03b55b6bbc4bbe49b5", encoding.Hex.EncodePrefixed(claimWithHCA))
	isNamer, err := EncodeIsContractNamer(namer)
	require.NoError(t, err)
	require.Equal(t, "0x6f3ff7260000000000000000000000002222222222222222222222222222222222222222", encoding.Hex.EncodePrefixed(isNamer))
	require.Equal(t, "0x952899fc", encoding.Hex.EncodePrefixed(EncodeReverseRegistrar()))
	require.Equal(t, "0x976d13cf", encoding.Hex.EncodePrefixed(EncodeStandaloneHCAFactory()))
	require.Equal(t, "0x48ee1bcc", encoding.Hex.EncodePrefixed(EncodeContractNamer()))

	_, err = EncodeClaim(nil, resolver)
	require.ErrorContains(t, err, "reverseregistraradapter: encodeClaim: ")
	_, err = EncodeClaimWithHCA(account, nil)
	require.ErrorContains(t, err, "reverseregistraradapter: encodeClaimWithHCA: ")
	_, err = EncodeIsContractNamer(nil)
	require.ErrorContains(t, err, "reverseregistraradapter: encodeIsContractNamer: ")
}

func TestDecodeReturns(t *testing.T) {
	raw, err := encoding.Hex.Decode("0x6c565f5962910234e508cf7d919c839acda68c4f926654a88758125c33817e53")
	require.NoError(t, err)
	node, err := DecodeNode(raw)
	require.NoError(t, err)
	require.Equal(t, "0x6c565f5962910234e508cf7d919c839acda68c4f926654a88758125c33817e53", node.String())

	raw, err = encoding.Hex.Decode("0x000000000000000000000000a0a1abcdae1a2a4a2ef8e9113ff0e02dd81dc0c6")
	require.NoError(t, err)
	registrar, err := DecodeAddress(raw)
	require.NoError(t, err)
	require.True(t, registrar.Equal(types.MustNewAddressFromHex("0xA0a1AbcDAe1a2a4A2EF8e9113Ff0e02DD81DC0C6")))

	namer, err := DecodeIsContractNamer(make([]byte, 32))
	require.NoError(t, err)
	require.False(t, namer)

	_, err = DecodeNode(make([]byte, 31))
	require.ErrorContains(t, err, "reverseregistraradapter: decodeNode: ")
	dirty := make([]byte, 32)
	dirty[0] = 1
	_, err = DecodeAddress(dirty)
	require.ErrorContains(t, err, "reverseregistraradapter: decodeAddress: ")
	two := make([]byte, 32)
	two[31] = 2
	_, err = DecodeIsContractNamer(two)
	require.ErrorContains(t, err, "reverseregistraradapter: decodeIsContractNamer: ")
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
		{"registrar unauthorised", "0x08c379a00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000005b526576657273655265676973747261723a2043616c6c6572206973206e6f74206120636f6e74726f6c6c6572206f7220617574686f72697365642062792061646472657373206f7220746865206164647265737320697473656c660000000000", reverseregistrar.ErrUnauthorised, "caller is not a controller or authorised by address"},
		{"registrar not owner", "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000204f776e61626c653a2063616c6c6572206973206e6f7420746865206f776e6572", erc173.ErrUnauthorizedAccount, "caller is not the owner"},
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
			require.NotErrorIs(t, err, reverseregistrar.ErrUnknown)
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
	require.NotErrorIs(t, mapped, reverseregistrar.ErrUnknown)
	require.EqualError(t, mapped, "unknown revert: 0xdeadbeef: "+unknown.Error())
}
