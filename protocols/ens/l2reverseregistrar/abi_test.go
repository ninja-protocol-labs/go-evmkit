package l2reverseregistrar

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/defaultreverseregistrar"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestInterfaceIDs(t *testing.T) {
	require.Equal(t, erc165.InterfaceID{0x57, 0x05, 0x75, 0x88}, IL2ReverseRegistrarID)
	require.Equal(t, erc165.InterfaceID{0x4e, 0xc3, 0xbd, 0x23}, IStandaloneReverseRegistrarID)

	xor := erc165.NewInterfaceID(
		setNameFn.Selector(),
		setNameForAddrFn.Selector(),
		setNameForAddrWithSignatureFn.Selector(),
		setNameForOwnableWithSignatureFn.Selector(),
	)
	require.Equal(t, IL2ReverseRegistrarID, xor)
	require.Equal(t, IStandaloneReverseRegistrarID, erc165.NewInterfaceID(nameForAddrFn.Selector()))
	require.Equal(t, 3600, MaxSignatureExpiry)
}

func TestSelectorsAndTopics(t *testing.T) {
	require.Equal(t, "0xc47f0027", encoding.Hex.EncodePrefixed(setNameFn.SelectorBytes()))
	require.Equal(t, "0xc9119941", encoding.Hex.EncodePrefixed(setNameForAddrFn.SelectorBytes()))
	require.Equal(t, "0x64752d0b", encoding.Hex.EncodePrefixed(setNameForAddrWithSignatureFn.SelectorBytes()))
	require.Equal(t, "0x3e1ec1e5", encoding.Hex.EncodePrefixed(setNameForOwnableWithSignatureFn.SelectorBytes()))
	require.Equal(t, "0x4ec3bd23", encoding.Hex.EncodePrefixed(nameForAddrFn.SelectorBytes()))
	require.Equal(t, "0x1fe93ea8", encoding.Hex.EncodePrefixed(EncodeCoinType()))

	for want, e := range map[string]*abi.Error{
		"0xd7a2ae6a": errUnauthorised,
		"0x4570a024": errNotOwnerOfContract,
		"0x8537a00b": errCoinTypeNotFound,
		"0x8baa579f": errInvalidSignature,
		"0x0819bdcd": errSignatureExpired,
		"0x5e4989ee": errSignatureExpiryTooHigh,
	} {
		sel := e.Selector()
		require.Equal(t, want, encoding.Hex.EncodePrefixed(sel[:]))
	}

	topic, ok := nameForAddrChangedEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0x8af7a4c7007a33f680904f3b64733396b730fef22d79555dee29801ca2e479a9", encoding.Hex.EncodePrefixed(topic[:]))
}

func TestSignatureHashes(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x00000BeEF055f7934784D6d81b6BC86665630dbA")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	owned := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	coinTypes := []*big.Int{big.NewInt(2147568180), big.NewInt(60)}

	hash, err := SetNameForAddrHash(contract, addr, 1700000000, "evmkit.eth", coinTypes)
	require.NoError(t, err)
	require.Equal(t, "0xa497b27efdfbb4a738eacac752c19674c4be195cafe90c3b054add92345bef8d", hash.String())
	bare, err := SetNameForAddrHash(contract, addr, 1700000000, "evmkit.eth", nil)
	require.NoError(t, err)
	require.Equal(t, "0xfbcfa41de4750eede30418de166ba8448b8d7ca8bb0565e5abde703057fc262e", bare.String())
	ownable, err := SetNameForOwnableHash(contract, owned, addr, 1700000000, "evmkit.eth", coinTypes)
	require.NoError(t, err)
	require.Equal(t, "0x053cd806f117e65965a1b5095a424d56876e163168954ba7a85ad4a9ffb2a306", ownable.String())

	other, err := SetNameForAddrHash(contract, addr, 1700000000, "evmkit.eth", []*big.Int{big.NewInt(60), big.NewInt(2147568180)})
	require.NoError(t, err)
	require.NotEqual(t, hash.String(), other.String())
	drr, err := defaultreverseregistrar.SetNameForAddrHash(contract, addr, 1700000000, "evmkit.eth")
	require.NoError(t, err)
	require.NotEqual(t, bare.String(), drr.String())

	_, err = SetNameForAddrHash(nil, addr, 1, "x", nil)
	require.EqualError(t, err, "l2reverseregistrar: setNameForAddrHash: contract or addr is nil")
	_, err = SetNameForAddrHash(contract, addr, 1, "x", []*big.Int{nil})
	require.EqualError(t, err, "l2reverseregistrar: setNameForAddrHash: coinTypes[0] is not a uint256")
	_, err = SetNameForAddrHash(contract, addr, 1, "x", []*big.Int{big.NewInt(-1)})
	require.EqualError(t, err, "l2reverseregistrar: setNameForAddrHash: coinTypes[0] is not a uint256")
	_, err = SetNameForOwnableHash(contract, nil, addr, 1, "x", nil)
	require.EqualError(t, err, "l2reverseregistrar: setNameForOwnableHash: contract, contractAddr or owner is nil")
	_, err = SetNameForOwnableHash(contract, owned, addr, 1, "x", []*big.Int{new(big.Int).Lsh(big.NewInt(1), 256)})
	require.EqualError(t, err, "l2reverseregistrar: setNameForOwnableHash: coinTypes[0] is not a uint256")
}

func TestEncodeCalls(t *testing.T) {
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	owned := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	coinTypes := []*big.Int{big.NewInt(2147568180), big.NewInt(60)}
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
	withSignature, err := EncodeSetNameForAddrWithSignature(addr, 1700000000, "evmkit.eth", coinTypes, signature)
	require.NoError(t, err)
	require.Equal(t, "0x64752d0b0000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000006553f10000000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000e00000000000000000000000000000000000000000000000000000000000000140000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e6574680000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000080014a34000000000000000000000000000000000000000000000000000000000000003c0000000000000000000000000000000000000000000000000000000000000041ababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababab00000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(withSignature))
	ownable, err := EncodeSetNameForOwnableWithSignature(owned, addr, 1700000000, "evmkit.eth", coinTypes, signature)
	require.NoError(t, err)
	require.Equal(t, "0x3e1ec1e500000000000000000000000022222222222222222222222222222222222222220000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000006553f10000000000000000000000000000000000000000000000000000000000000000c000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000000160000000000000000000000000000000000000000000000000000000000000000a65766d6b69742e6574680000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000080014a34000000000000000000000000000000000000000000000000000000000000003c0000000000000000000000000000000000000000000000000000000000000041ababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababababab00000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(ownable))
	nameForAddr, err := EncodeNameForAddr(addr)
	require.NoError(t, err)
	require.Equal(t, "0x4ec3bd230000000000000000000000001111111111111111111111111111111111111111", encoding.Hex.EncodePrefixed(nameForAddr))
}

func TestEncodeCallsRejectNilAddresses(t *testing.T) {
	_, err := EncodeSetNameForAddr(nil, "x")
	require.ErrorContains(t, err, "l2reverseregistrar: encodeSetNameForAddr: ")
	_, err = EncodeSetNameForAddrWithSignature(nil, 1, "x", nil, []byte{0x01})
	require.ErrorContains(t, err, "l2reverseregistrar: encodeSetNameForAddrWithSignature: ")
	_, err = EncodeSetNameForOwnableWithSignature(nil, nil, 1, "x", nil, []byte{0x01})
	require.ErrorContains(t, err, "l2reverseregistrar: encodeSetNameForOwnableWithSignature: ")
	_, err = EncodeNameForAddr(nil)
	require.ErrorContains(t, err, "l2reverseregistrar: encodeNameForAddr: ")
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

	raw, err = encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000080014a34")
	require.NoError(t, err)
	coinType, err := DecodeCoinType(raw)
	require.NoError(t, err)
	require.Equal(t, "2147568180", coinType.String())
}

func TestDecodeReturnsRejectMalformedData(t *testing.T) {
	_, err := DecodeNameForAddr(nil)
	require.ErrorContains(t, err, "l2reverseregistrar: decodeNameForAddr: ")
	_, err = DecodeNameForAddr(make([]byte, 31))
	require.ErrorContains(t, err, "l2reverseregistrar: decodeNameForAddr: ")
	_, err = DecodeCoinType(nil)
	require.ErrorContains(t, err, "l2reverseregistrar: decodeCoinType: ")
	_, err = DecodeCoinType(make([]byte, 31))
	require.ErrorContains(t, err, "l2reverseregistrar: decodeCoinType: ")
}

func TestDecodeError(t *testing.T) {
	tests := []struct {
		name string
		data string
		want error
		msg  string
	}{
		{"Unauthorised", "0xd7a2ae6a", ErrUnauthorised, "unauthorised"},
		{"NotOwnerOfContract", "0x4570a024", ErrNotOwnerOfContract, "not owner of contract"},
		{"CoinTypeNotFound", "0x8537a00b", ErrCoinTypeNotFound, "coin type not found"},
		{"InvalidSignature", "0x8baa579f", defaultreverseregistrar.ErrInvalidSignature, "invalid signature"},
		{"SignatureExpired", "0x0819bdcd", ErrSignatureExpired, "signature expired"},
		{"SignatureExpiryTooHigh", "0x5e4989ee", ErrSignatureExpiryTooHigh, "signature expiry too high"},
		{"Error(string)", "0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000036e6f700000000000000000000000000000000000000000000000000000000000", ErrUnknown, "unknown revert: nop"},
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

	for _, data := range []string{``, `"0x"`, `"0xzz"`, `"0xd7a2"`, `{"x":1}`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		require.Equal(t, rpcErr, MapRevertError(rpcErr), data)
	}

	var rpcErr *rpc.ResponseError

	unauthorised := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xd7a2ae6a"`)}
	mapped := MapRevertError(fmt.Errorf("rpc: eth_estimateGas: %w", unauthorised))
	require.ErrorIs(t, mapped, ErrUnauthorised)
	require.ErrorAs(t, mapped, &rpcErr)
	require.ErrorContains(t, mapped, "unauthorised: rpc: eth_estimateGas: ")

	unknown := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}
	mapped = MapRevertError(unknown)
	require.ErrorIs(t, mapped, ErrUnknown)
	require.EqualError(t, mapped, "unknown revert: 0xdeadbeef: "+unknown.Error())
}
