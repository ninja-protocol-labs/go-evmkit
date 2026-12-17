package erc5805

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc6372"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectors(t *testing.T) {
	for _, tc := range []struct {
		fn   *abi.Function
		want string
	}{
		{getVotesFn, "0x9ab24eb0"},
		{getPastVotesFn, "0x3a46b1a8"},
		{getPastTotalSupplyFn, "0x8e539e8c"},
		{delegatesFn, "0x587cde1e"},
		{noncesFn, "0x7ecebe00"},
		{delegateFn, "0x5c19a95c"},
		{delegateBySigFn, "0xc3cda520"},
	} {
		require.Equal(t, tc.want, tc.fn.Selector().String(), tc.fn.Signature())
	}
}

func TestEventTopics(t *testing.T) {
	for _, tc := range []struct {
		event  *abi.Event
		topic  string
		topics int
	}{
		{delegateChangedEvent, "0x3134e8a2e6d97e929a7e54011ea5485d7d196dd5f0ba4d4ef95803e8e3fc257f", 4},
		{delegateVotesChangedEvent, "0xdec2bacdd2f05b59de34da9b523dff8be42e5e38e818c82fdb0bae774387a724", 2},
	} {
		topic0, ok := tc.event.Topic0()
		require.True(t, ok)
		require.Equal(t, tc.topic, topic0.String())
		require.Equal(t, tc.topics, tc.event.TopicCount())
	}
}

func TestErrorSelectors(t *testing.T) {
	require.Equal(t, "0x4683af0e", errExpiredSignature.Selector().String())
	require.Equal(t, "0xecd3f81e", errFutureLookup.Selector().String())
	require.Equal(t, "0x752d88c0", errInvalidAccountNonce.Selector().String())
	require.Equal(t, "0xf645eedf", errInvalidSignature.Selector().String())
	require.Equal(t, "0xfce698f7", errInvalidSignatureLength.Selector().String())
	require.Equal(t, "0xd78bce0c", errInvalidSignatureS.Selector().String())
}

func TestEncodeMatchesCast(t *testing.T) {
	account := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	padded := "0000000000000000000000002222222222222222222222222222222222222222"

	getVotes, err := EncodeGetVotes(account)
	require.NoError(t, err)
	require.Equal(t, "0x9ab24eb0"+padded, encoding.Hex.EncodePrefixed(getVotes))

	delegates, err := EncodeDelegates(account)
	require.NoError(t, err)
	require.Equal(t, "0x587cde1e"+padded, encoding.Hex.EncodePrefixed(delegates))

	nonces, err := EncodeNonces(account)
	require.NoError(t, err)
	require.Equal(t, "0x7ecebe00"+padded, encoding.Hex.EncodePrefixed(nonces))

	delegate, err := EncodeDelegate(account)
	require.NoError(t, err)
	require.Equal(t, "0x5c19a95c"+padded, encoding.Hex.EncodePrefixed(delegate))

	getPastVotes, err := EncodeGetPastVotes(account, big.NewInt(1000))
	require.NoError(t, err)
	require.Equal(t, "0x3a46b1a8"+padded+"00000000000000000000000000000000000000000000000000000000000003e8", encoding.Hex.EncodePrefixed(getPastVotes))

	getPastTotalSupply, err := EncodeGetPastTotalSupply(big.NewInt(1000))
	require.NoError(t, err)
	require.Equal(t, "0x8e539e8c00000000000000000000000000000000000000000000000000000000000003e8", encoding.Hex.EncodePrefixed(getPastTotalSupply))
}

func TestDelegationSignsTheCastDigest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	delegatee := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	domain := eip712.NewDomain("evmkit votes", DefaultVersion, big.NewInt(11155111), contract, nil)
	delegation := NewDelegation(delegatee, big.NewInt(7), big.NewInt(1800000000))

	require.Equal(t, "Delegation(address delegatee,uint256 nonce,uint256 expiry)", delegationTypes.EncodeType(primaryType))
	require.Equal(t, "0xe48329057bfd03d55e49b547132e39cffd9c1820ad7b9d4c5307691425d15adf", delegationTypes.TypeHash(primaryType).String())
	structHash, err := delegationTypes.HashStruct(primaryType, map[string]any{delegateeName: delegatee, nonceName: big.NewInt(7), expiryName: big.NewInt(1800000000)})
	require.NoError(t, err)
	require.Equal(t, "0x2340b6d68673630e6dcf74cc36561dd99b667e6842a5e19bc6a365a107665eef", structHash.String())
	separator, err := eip712.DomainSeparator(domain)
	require.NoError(t, err)
	require.Equal(t, "0x7e986d8b3deeb6217402d60578f59336d286e178296afa3e6e9a4c444efdb2d6", separator.String())

	digest, err := delegation.Hash(domain)
	require.NoError(t, err)
	require.Equal(t, "0xe54a5ba3bf2e2c49e707e4b42eb3ef479f4c03cdd1cb7ce25aefc3abb5d34111", digest.String())

	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	nilSig, err := delegation.Sign(domain, nil)
	require.ErrorIs(t, err, core.ErrSignerUnset)
	require.Nil(t, nilSig)
	sig, err := delegation.Sign(domain, key)
	require.NoError(t, err)
	require.Equal(t, "0xb57889195496a8c54d5db15d4865c1a5313c2a3a3ab4a673df8040a5f2f1e6503e610e37357457b6926f8361c20f4aaac705682278d433d221f315d22daf79091b", encoding.Hex.EncodePrefixed(sig.LegacyBytes()))
	require.Equal(t, uint64(27), sig.LegacyV().Uint64())

	calldata, err := EncodeDelegateBySig(delegatee, big.NewInt(7), big.NewInt(1800000000), sig)
	require.NoError(t, err)
	require.Equal(t, "0xc3cda520"+
		"0000000000000000000000002222222222222222222222222222222222222222"+
		"0000000000000000000000000000000000000000000000000000000000000007"+
		"000000000000000000000000000000000000000000000000000000006b49d200"+
		"000000000000000000000000000000000000000000000000000000000000001b"+
		"b57889195496a8c54d5db15d4865c1a5313c2a3a3ab4a673df8040a5f2f1e650"+
		"3e610e37357457b6926f8361c20f4aaac705682278d433d221f315d22daf7909", encoding.Hex.EncodePrefixed(calldata))

	for i, variant := range []*Delegation{
		NewDelegation(types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333"), big.NewInt(7), big.NewInt(1800000000)),
		NewDelegation(delegatee, big.NewInt(8), big.NewInt(1800000000)),
		NewDelegation(delegatee, big.NewInt(7), big.NewInt(1800000001)),
	} {
		h, err := variant.Hash(domain)
		require.NoError(t, err)
		require.NotEqual(t, digest.String(), h.String(), "variant %d", i)
	}
	otherChain, err := delegation.Hash(eip712.NewDomain("evmkit votes", DefaultVersion, big.NewInt(1), contract, nil))
	require.NoError(t, err)
	require.NotEqual(t, digest.String(), otherChain.String())

	bad, err := NewDelegation(nil, big.NewInt(7), big.NewInt(1)).Hash(domain)
	require.ErrorContains(t, err, "erc5805: hash: ")
	require.Nil(t, bad)
	badSig, err := NewDelegation(delegatee, nil, big.NewInt(1)).Sign(domain, key)
	require.ErrorContains(t, err, "erc5805: hash: ")
	require.Nil(t, badSig)
}

func TestEncodeRejectsNilArguments(t *testing.T) {
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sig, err := NewDelegation(addr, big.NewInt(0), big.NewInt(1)).Sign(eip712.NewDomain("x", DefaultVersion, big.NewInt(1), addr, nil), key)
	require.NoError(t, err)

	_, err = EncodeGetVotes(nil)
	require.Error(t, err)
	_, err = EncodeGetPastVotes(addr, nil)
	require.Error(t, err)
	_, err = EncodeGetPastTotalSupply(nil)
	require.Error(t, err)
	_, err = EncodeDelegates(nil)
	require.Error(t, err)
	_, err = EncodeNonces(nil)
	require.Error(t, err)
	_, err = EncodeDelegate(nil)
	require.Error(t, err)
	_, err = EncodeDelegateBySig(nil, big.NewInt(0), big.NewInt(1), sig)
	require.ErrorContains(t, err, "erc5805: encodeDelegateBySig: ")
	_, err = EncodeDelegateBySig(addr, big.NewInt(0), nil, sig)
	require.ErrorContains(t, err, "erc5805: encodeDelegateBySig: ")
	for _, empty := range []*types.Signature{nil, {}} {
		_, err = EncodeDelegateBySig(addr, big.NewInt(0), big.NewInt(1), empty)
		require.EqualError(t, err, "erc5805: encodeDelegateBySig: signature is nil or empty")
	}
	_, err = EncodeGetPastVotes(addr, new(big.Int).Lsh(big.NewInt(1), 256))
	require.Error(t, err)
}

func TestDecodeResults(t *testing.T) {
	word, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000002a")
	require.NoError(t, err)

	for _, decode := range []func([]byte) (*big.Int, error){DecodeGetVotes, DecodeGetPastVotes, DecodeGetPastTotalSupply, DecodeNonces} {
		got, err := decode(word)
		require.NoError(t, err)
		require.Equal(t, int64(42), got.Int64())

		got, err = decode([]byte{0x01})
		require.Error(t, err)
		require.Nil(t, got)

		got, err = decode(nil)
		require.Error(t, err)
		require.Nil(t, got)
	}

	addrWord, err := encoding.Hex.Decode("0x0000000000000000000000002222222222222222222222222222222222222222")
	require.NoError(t, err)
	delegate, err := DecodeDelegates(addrWord)
	require.NoError(t, err)
	require.True(t, delegate.Equal(types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")))

	zero, err := DecodeDelegates(make([]byte, 32))
	require.NoError(t, err)
	require.True(t, zero.Equal(types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")))

	dirty, err := encoding.Hex.Decode("0x0000000000000000000000012222222222222222222222222222222222222222")
	require.NoError(t, err)
	delegate, err = DecodeDelegates(dirty)
	require.ErrorContains(t, err, "erc5805: decodeDelegates: ")
	require.Nil(t, delegate)
}

func TestMapRevertError(t *testing.T) {
	addr := "0000000000000000000000001111111111111111111111111111111111111111"
	word := "000000000000000000000000000000000000000000000000000000000000002a"
	for _, tc := range []struct {
		name   string
		revert string
		want   error
	}{
		{"expired signature", "0x4683af0e" + word, ErrExpiredSignature},
		{"future lookup", "0xecd3f81e" + word + word, ErrFutureLookup},
		{"invalid account nonce", "0x752d88c0" + addr + word, ErrInvalidAccountNonce},
		{"ecdsa invalid signature", "0xf645eedf", ErrInvalidSignature},
		{"ecdsa invalid length", "0xfce698f7" + word, ErrInvalidSignature},
		{"ecdsa invalid s", "0xd78bce0c" + word, ErrInvalidSignature},
		{"erc6372 inconsistent clock", "0x6ff07140", erc6372.ErrInconsistentClock},
		{"unknown", "0xdeadbeef", ErrUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + tc.revert + `"`)}
			mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", rpcErr))
			require.ErrorIs(t, mapped, tc.want)
			require.ErrorIs(t, mapped, rpcErr)
		})
	}

	unknown := MapRevertError(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)})
	require.NotErrorIs(t, unknown, erc6372.ErrUnknown, "an unmapped revert surfaces as erc5805.ErrUnknown only")

	for _, data := range []string{``, `"0x"`, `"0x4683af"`, `"0xzz"`, `42`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		require.Equal(t, error(rpcErr), MapRevertError(rpcErr), data)
	}
	transport := errors.New("dial tcp: connection refused")
	require.Equal(t, transport, MapRevertError(transport))
	require.NoError(t, MapRevertError(nil))
}

func TestEncodeDelegateBySigTakesWalletSignatures(t *testing.T) {
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sig, err := NewDelegation(addr, big.NewInt(0), big.NewInt(1)).Sign(eip712.NewDomain("x", DefaultVersion, big.NewInt(1), addr, nil), key)
	require.NoError(t, err)
	wallet, err := types.NewSignatureFromBytes(sig.LegacyBytes())
	require.NoError(t, err)

	fromSDK, err := EncodeDelegateBySig(addr, big.NewInt(0), big.NewInt(1), sig)
	require.NoError(t, err)
	fromWallet, err := EncodeDelegateBySig(addr, big.NewInt(0), big.NewInt(1), wallet)
	require.NoError(t, err)
	require.Equal(t, fromSDK, fromWallet)
	require.Equal(t, sig.LegacyBytes()[64], fromWallet[4+3*32+31])
	require.Contains(t, []byte{27, 28}, fromWallet[4+3*32+31])
}
