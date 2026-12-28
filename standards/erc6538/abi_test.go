package erc6538

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorsAndTopics(t *testing.T) {
	cases := []struct {
		name string
		got  abi.Selector
		want string
	}{
		{"registerKeys", registerKeysFn.Selector(), "0x042c7aa3"},
		{"registerKeysOnBehalf", registerKeysOnBehalfFn.Selector(), "0x428d3d0b"},
		{"incrementNonce", incrementNonceFn.Selector(), "0x627cdcb9"},
		{"DOMAIN_SEPARATOR", domainSeparatorFn.Selector(), "0x3644e515"},
		{"stealthMetaAddressOf", stealthMetaAddressOfFn.Selector(), "0x7aa8b5ad"},
		{"ERC6538REGISTRY_ENTRY_TYPE_HASH", entryTypeHashFn.Selector(), "0xfe04b106"},
		{"nonceOf", nonceOfFn.Selector(), "0xed2a2d64"},
		{"ERC6538Registry__InvalidSignature", errInvalidSignature.Selector(), "0xc5c2e661"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got[:]))
		})
	}

	events := []struct {
		name  string
		event *abi.Event
		want  string
	}{
		{"StealthMetaAddressSet", stealthMetaAddressSetEvent, "0x4e739a47dfa4fd3cfa92f8fe760cebe125565927e5c422cb28e7aa388a067af9"},
		{"NonceIncremented", nonceIncrementedEvent, "0xa82a649bbd060c9099cd7b7326e2b0dc9e9af0836480e0f849dc9eaa79710b3b"},
	}
	for _, tc := range events {
		t.Run(tc.name, func(t *testing.T) {
			topic, ok := tc.event.Topic0()
			require.True(t, ok)
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(topic[:]))
		})
	}
}

func TestCalldataGoldens(t *testing.T) {
	registrant := types.MustNewAddressFromHex("0xBC9512A5181070fDBE794Eb261622463c1414C1F")
	meta, err := encoding.Hex.Decode("0x033404e82cd2a92321d51e13064ec13a0fb0192a9fdaaca1cfb47b37bd27ec13970390ad5eca026c05ab5cf4d620a2ac65241b11df004ddca360e954db1b26e3846e")
	require.NoError(t, err)
	sig, err := encoding.Hex.Decode("0x03f6b6047794d4cd45f0a9525509d5f195949d298cbb0b9ab2410ce2a99ebba76c502aad238b8f6eba088f4d8982f5557ced553fc18fadb2aa426f58a2ea555d1b")
	require.NoError(t, err)

	registerKeys, err := EncodeRegisterKeys(big.NewInt(1), meta)
	require.NoError(t, err)
	onBehalf, err := EncodeRegisterKeysOnBehalf(registrant, big.NewInt(1), sig, meta)
	require.NoError(t, err)
	metaOf, err := EncodeStealthMetaAddressOf(registrant, big.NewInt(1))
	require.NoError(t, err)
	nonceOf, err := EncodeNonceOf(registrant)
	require.NoError(t, err)

	cases := []struct {
		name string
		got  []byte
		want string
	}{
		{"registerKeys", registerKeys, "0x042c7aa3000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000042033404e82cd2a92321d51e13064ec13a0fb0192a9fdaaca1cfb47b37bd27ec13970390ad5eca026c05ab5cf4d620a2ac65241b11df004ddca360e954db1b26e3846e000000000000000000000000000000000000000000000000000000000000"},
		{"registerKeysOnBehalf", onBehalf, "0x428d3d0b000000000000000000000000bc9512a5181070fdbe794eb261622463c1414c1f000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000800000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000004103f6b6047794d4cd45f0a9525509d5f195949d298cbb0b9ab2410ce2a99ebba76c502aad238b8f6eba088f4d8982f5557ced553fc18fadb2aa426f58a2ea555d1b000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000042033404e82cd2a92321d51e13064ec13a0fb0192a9fdaaca1cfb47b37bd27ec13970390ad5eca026c05ab5cf4d620a2ac65241b11df004ddca360e954db1b26e3846e000000000000000000000000000000000000000000000000000000000000"},
		{"stealthMetaAddressOf", metaOf, "0x7aa8b5ad000000000000000000000000bc9512a5181070fdbe794eb261622463c1414c1f0000000000000000000000000000000000000000000000000000000000000001"},
		{"nonceOf", nonceOf, "0xed2a2d64000000000000000000000000bc9512a5181070fdbe794eb261622463c1414c1f"},
		{"incrementNonce", EncodeIncrementNonce(), "0x627cdcb9"},
		{"DOMAIN_SEPARATOR", EncodeDomainSeparator(), "0x3644e515"},
		{"ERC6538REGISTRY_ENTRY_TYPE_HASH", EncodeEntryTypeHash(), "0xfe04b106"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got))
		})
	}

	empty, err := EncodeRegisterKeys(big.NewInt(1), nil)
	require.NoError(t, err)
	vals, err := registerKeysFn.DecodeCall(empty)
	require.NoError(t, err)
	require.Empty(t, vals[1])
	empty, err = EncodeRegisterKeysOnBehalf(registrant, big.NewInt(1), nil, nil)
	require.NoError(t, err)
	vals, err = registerKeysOnBehalfFn.DecodeCall(empty)
	require.NoError(t, err)
	require.Empty(t, vals[2])
	require.Empty(t, vals[3])

	_, err = EncodeRegisterKeys(nil, meta)
	require.ErrorContains(t, err, "erc6538: encodeRegisterKeys")
	_, err = EncodeRegisterKeysOnBehalf(registrant, big.NewInt(-1), sig, meta)
	require.ErrorContains(t, err, "erc6538: encodeRegisterKeysOnBehalf")
	_, err = EncodeStealthMetaAddressOf(registrant, nil)
	require.ErrorContains(t, err, "erc6538: encodeStealthMetaAddressOf")
	_, err = EncodeNonceOf(nil)
	require.ErrorContains(t, err, "erc6538: encodeNonceOf")
}

func TestDecodeReturns(t *testing.T) {
	ret, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000042033404e82cd2a92321d51e13064ec13a0fb0192a9fdaaca1cfb47b37bd27ec13970390ad5eca026c05ab5cf4d620a2ac65241b11df004ddca360e954db1b26e3846e000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	meta, err := DecodeStealthMetaAddressOf(ret)
	require.NoError(t, err)
	require.Equal(t, "0x033404e82cd2a92321d51e13064ec13a0fb0192a9fdaaca1cfb47b37bd27ec13970390ad5eca026c05ab5cf4d620a2ac65241b11df004ddca360e954db1b26e3846e", encoding.Hex.EncodePrefixed(meta))

	unset, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	meta, err = DecodeStealthMetaAddressOf(unset)
	require.NoError(t, err)
	require.Empty(t, meta)

	word, err := encoding.Hex.Decode("0x95d530ac2fd1da91a8a07bcf7ff9030d4346342e30b5090de4453e4c771991c1")
	require.NoError(t, err)
	h, err := DecodeBytes32(word)
	require.NoError(t, err)
	require.Equal(t, "0x95d530ac2fd1da91a8a07bcf7ff9030d4346342e30b5090de4453e4c771991c1", h.String())

	seven, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000007")
	require.NoError(t, err)
	n, err := DecodeNonceOf(seven)
	require.NoError(t, err)
	require.Zero(t, n.Cmp(big.NewInt(7)))

	_, err = DecodeStealthMetaAddressOf(seven)
	require.ErrorContains(t, err, "erc6538: decodeStealthMetaAddressOf")
	_, err = DecodeBytes32(seven[:31])
	require.ErrorContains(t, err, "erc6538: decodeBytes32")
	_, err = DecodeNonceOf(nil)
	require.ErrorContains(t, err, "erc6538: decodeNonceOf")
}

func TestDecodeErrorAndMapRevertError(t *testing.T) {
	require.ErrorIs(t, DecodeError([]byte{0xc5, 0xc2, 0xe6, 0x61}), ErrInvalidSignature)
	require.ErrorIs(t, DecodeError([]byte{0xde, 0xad, 0xbe, 0xef}), ErrUnknown)
	require.ErrorIs(t, DecodeError(nil), ErrUnknown)

	mapped := MapRevertError(fmt.Errorf("rpc: %s: %w", rpc.MethodETHCall, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xc5c2e661"`)}))
	require.ErrorIs(t, mapped, ErrInvalidSignature)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, mapped, &rpcErr)

	cases := []struct {
		name string
		err  error
	}{
		{"plain", errors.New("boom")},
		{"empty revert", &rpc.ResponseError{Code: 3, Message: "execution reverted"}},
		{"unknown selector", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}},
		{"short data", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xc5c2"`)}},
		{"not a string", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`{"a":1}`)}},
		{"bad hex", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xzz"`)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.err, MapRevertError(tc.err))
		})
	}
	require.NoError(t, MapRevertError(nil))
}

func TestConstantsReturnCopies(t *testing.T) {
	registryEntryTypehashCopy := RegistryEntryTypehash()
	*registryEntryTypehashCopy = types.Hash{}
	require.NotEqual(t, registryEntryTypehashCopy.String(), RegistryEntryTypehash().String())
}
