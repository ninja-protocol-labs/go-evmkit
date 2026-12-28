package erc2771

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
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorsAndTopic(t *testing.T) {
	for want, fn := range map[string]*abi.Function{
		"0x572b6c05": isTrustedForwarderFn,
		"0x7da0a877": trustedForwarderFn,
		"0x7ecebe00": noncesFn,
		"0x19d8d38c": verifyFn,
		"0xdf905caf": executeFn,
		"0xccf96b4a": executeBatchFn,
	} {
		sel := fn.Selector()
		require.Equal(t, want, encoding.Hex.EncodePrefixed(sel[:]))
	}

	for want, e := range map[string]*abi.Error{
		"0x39c6e3b7": errNoRefundReceiver,
		"0xc845a056": errInvalidSigner,
		"0x70647f79": errMismatchedValue,
		"0x94eef58a": errExpiredRequest,
		"0xd2650cd1": errUntrustfulTarget,
		"0xd6bda275": errFailedCall,
		"0xcf479181": errInsufficientBalance,
	} {
		sel := e.Selector()
		require.Equal(t, want, encoding.Hex.EncodePrefixed(sel[:]))
	}

	topic, ok := executedForwardRequestEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0x842fb24a83793558587a3dab2be7674da4a51d09c5542d6dd354e5d0ea70813c", encoding.Hex.EncodePrefixed(topic[:]))
	require.Equal(t, "0x7f96328b83274ebc7c1cf4f7a3abda602b51a78b7fa1d86a2ce353d75e587cac", ForwardRequestTypehash().String())
	require.True(t, core.Keccak256([]byte("ForwardRequest(address from,address to,uint256 value,uint256 gas,uint256 nonce,uint48 deadline,bytes data)")).Equal(ForwardRequestTypehash()))
}

func TestEncodeGoldens(t *testing.T) {
	keyHash := core.Keccak256([]byte("go-evmkit erc2771 golden signer"))
	key, err := types.NewPrivateKeyFromHex(keyHash.String())
	require.NoError(t, err)
	from := core.PubkeyToAddress(key.PublicKey())
	require.Equal(t, "0xF17B5CD0b0A4a929fE5f70Bf422A5f975A189554", from.String())
	to := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	verifying := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")
	refund := types.MustNewAddressFromHex("0x6666666666666666666666666666666666666666")
	data, err := encoding.Hex.Decode("0x1234")
	require.NoError(t, err)
	request := NewForwardRequest(from, to, big.NewInt(7), big.NewInt(200000), big.NewInt(5), 1767225600, data)
	domain := eip712.NewDomain("evmkit forwarder", "1", big.NewInt(11155111), verifying, nil)

	digest, err := request.Hash(domain)
	require.NoError(t, err)
	require.Equal(t, "0x57bf75cfe10cbbfd0db16095d2db33cc64ff0f76a920b5d9f67c594f128f7b0d", digest.String())
	nilSig, err := request.Sign(domain, nil)
	require.ErrorIs(t, err, core.ErrSignerUnset)
	require.Nil(t, nilSig)
	sig, err := request.Sign(domain, key)
	require.NoError(t, err)
	require.Equal(t, "0xa48d790d7352f0442d08ff7235e394cf8c79c93aea7bd933d4dfea39048489fa2c19a2d6597ea17b24da6218850983c1f1844eefa650844c91103af72fc90f531b", encoding.Hex.EncodePrefixed(sig.LegacyBytes()))
	signed := NewForwardRequestData(request, sig)

	tuple := "0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000f17b5cd0b0a4a929fe5f70bf422a5f975a189554000000000000000000000000444444444444444444444444444444444444444400000000000000000000000000000000000000000000000000000000000000070000000000000000000000000000000000000000000000000000000000030d40000000000000000000000000000000000000000000000000000000006955b90000000000000000000000000000000000000000000000000000000000000000e00000000000000000000000000000000000000000000000000000000000000120000000000000000000000000000000000000000000000000000000000000000212340000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000041a48d790d7352f0442d08ff7235e394cf8c79c93aea7bd933d4dfea39048489fa2c19a2d6597ea17b24da6218850983c1f1844eefa650844c91103af72fc90f531b00000000000000000000000000000000000000000000000000000000000000"

	calldata, err := EncodeVerify(signed)
	require.NoError(t, err)
	require.Equal(t, "0x19d8d38c"+tuple, encoding.Hex.EncodePrefixed(calldata))
	calldata, err = EncodeExecute(signed)
	require.NoError(t, err)
	require.Equal(t, "0xdf905caf"+tuple, encoding.Hex.EncodePrefixed(calldata))
	calldata, err = EncodeExecuteBatch([]ForwardRequestData{*signed}, refund)
	require.NoError(t, err)
	require.Equal(t, "0xccf96b4a0000000000000000000000000000000000000000000000000000000000000040000000000000000000000000666666666666666666666666666666666666666600000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000020000000000000000000000000f17b5cd0b0a4a929fe5f70bf422a5f975a189554000000000000000000000000444444444444444444444444444444444444444400000000000000000000000000000000000000000000000000000000000000070000000000000000000000000000000000000000000000000000000000030d40000000000000000000000000000000000000000000000000000000006955b90000000000000000000000000000000000000000000000000000000000000000e00000000000000000000000000000000000000000000000000000000000000120000000000000000000000000000000000000000000000000000000000000000212340000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000041a48d790d7352f0442d08ff7235e394cf8c79c93aea7bd933d4dfea39048489fa2c19a2d6597ea17b24da6218850983c1f1844eefa650844c91103af72fc90f531b00000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(calldata))
	calldata, err = EncodeExecuteBatch(nil, nil)
	require.NoError(t, err)
	require.Equal(t, "0xccf96b4a000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(calldata))

	calldata, err = EncodeNonces(from)
	require.NoError(t, err)
	require.Equal(t, "0x7ecebe00000000000000000000000000f17b5cd0b0a4a929fe5f70bf422a5f975a189554", encoding.Hex.EncodePrefixed(calldata))
	calldata, err = EncodeIsTrustedForwarder(verifying)
	require.NoError(t, err)
	require.Equal(t, "0x572b6c050000000000000000000000005555555555555555555555555555555555555555", encoding.Hex.EncodePrefixed(calldata))
	require.Equal(t, "0x7da0a877", encoding.Hex.EncodePrefixed(EncodeTrustedForwarder()))
}

func TestEncodeNilDataMatchesEmptyBytes(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	from := core.PubkeyToAddress(key.PublicKey())
	to := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	domain := eip712.NewDomain("evmkit forwarder", "1", big.NewInt(1), to, nil)

	withNil := NewForwardRequest(from, to, big.NewInt(0), big.NewInt(1), big.NewInt(0), 0, nil)
	withEmpty := NewForwardRequest(from, to, big.NewInt(0), big.NewInt(1), big.NewInt(0), 0, []byte{})
	nilDigest, err := withNil.Hash(domain)
	require.NoError(t, err)
	emptyDigest, err := withEmpty.Hash(domain)
	require.NoError(t, err)
	require.True(t, nilDigest.Equal(emptyDigest))

	sig, err := withNil.Sign(domain, key)
	require.NoError(t, err)
	nilCall, err := EncodeExecute(NewForwardRequestData(withNil, sig))
	require.NoError(t, err)
	emptyCall, err := EncodeExecute(NewForwardRequestData(withEmpty, sig))
	require.NoError(t, err)
	require.Equal(t, emptyCall, nilCall)

	vals, err := executeFn.DecodeCall(nilCall)
	require.NoError(t, err)
	tuple := vals[0].([]any)
	require.Equal(t, []byte{}, tuple[5])
	require.Len(t, tuple[6], 65)
	require.Contains(t, []byte{27, 28}, tuple[6].([]byte)[64])
}

func TestEncodeRejectsInvalidRequests(t *testing.T) {
	addr := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	request := NewForwardRequest(addr, addr, big.NewInt(0), big.NewInt(1), big.NewInt(0), 1, nil)
	sig, err := request.Sign(eip712.NewDomain("f", "1", big.NewInt(1), addr, nil), key)
	require.NoError(t, err)

	_, err = EncodeVerify(&ForwardRequestData{Signature: sig})
	require.EqualError(t, err, "erc2771: encodeVerify: invalid request: forward request is nil")
	_, err = EncodeExecute(NewForwardRequestData(request, nil))
	require.EqualError(t, err, "erc2771: encodeExecute: invalid request: signature is nil or empty")
	_, err = EncodeExecuteBatch([]ForwardRequestData{*NewForwardRequestData(request, sig), *NewForwardRequestData(nil, sig)}, nil)
	require.EqualError(t, err, "erc2771: encodeExecuteBatch: requests[1]: invalid request: forward request is nil")
	_, err = EncodeNonces(nil)
	require.ErrorContains(t, err, "erc2771: encodeNonces: ")
	_, err = EncodeIsTrustedForwarder(nil)
	require.ErrorContains(t, err, "erc2771: encodeIsTrustedForwarder: ")
}

func TestAppendAndSplitSender(t *testing.T) {
	sender := types.MustNewAddressFromHex("0xF17B5CD0b0A4a929fE5f70Bf422A5f975A189554")
	data, err := encoding.Hex.Decode("0x12345678")
	require.NoError(t, err)

	forwarded, err := AppendSender(data, sender)
	require.NoError(t, err)
	require.Equal(t, "0x12345678f17b5cd0b0a4a929fe5f70bf422a5f975a189554", encoding.Hex.EncodePrefixed(forwarded))
	require.Equal(t, "0x12345678", encoding.Hex.EncodePrefixed(data))

	original, got, err := SplitSender(forwarded)
	require.NoError(t, err)
	require.Equal(t, data, original)
	require.True(t, sender.Equal(got))
	forwarded[0] = 0xff
	require.Equal(t, byte(0x12), original[0])

	onlySender, err := AppendSender(nil, sender)
	require.NoError(t, err)
	original, got, err = SplitSender(onlySender)
	require.NoError(t, err)
	require.Empty(t, original)
	require.True(t, sender.Equal(got))

	_, err = AppendSender(data, nil)
	require.EqualError(t, err, "erc2771: appendSender: sender is nil")
	for _, short := range [][]byte{nil, {}, make([]byte, 19)} {
		original, got, err := SplitSender(short)
		require.EqualError(t, err, fmt.Sprintf("erc2771: splitSender: calldata is %d bytes, shorter than an address", len(short)))
		require.Nil(t, original)
		require.Nil(t, got)
	}
}

func TestDecodeReturns(t *testing.T) {
	trueWord, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	falseWord, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	dirtyWord, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000002")
	require.NoError(t, err)
	addrWord, err := encoding.Hex.Decode("0x0000000000000000000000005555555555555555555555555555555555555555")
	require.NoError(t, err)
	nonceWord, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000002a")
	require.NoError(t, err)

	ok, err := DecodeBool(trueWord)
	require.NoError(t, err)
	require.True(t, ok)
	ok, err = DecodeBool(falseWord)
	require.NoError(t, err)
	require.False(t, ok)
	_, err = DecodeBool(dirtyWord)
	require.ErrorContains(t, err, "erc2771: decodeBool: ")

	addr, err := DecodeAddress(addrWord)
	require.NoError(t, err)
	require.Equal(t, "0x5555555555555555555555555555555555555555", addr.String())
	_, err = DecodeAddress([]byte{1})
	require.ErrorContains(t, err, "erc2771: decodeAddress: ")

	nonce, err := DecodeNonces(nonceWord)
	require.NoError(t, err)
	require.Equal(t, int64(42), nonce.Int64())
	_, err = DecodeNonces(nil)
	require.ErrorContains(t, err, "erc2771: decodeNonces: ")
}

func TestExtractExecutedForwardRequests(t *testing.T) {
	forwarder := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")
	signer := types.MustNewAddressFromHex("0xF17B5CD0b0A4a929fE5f70Bf422A5f975A189554")
	topic0 := types.MustNewHashFromHex("0x842fb24a83793558587a3dab2be7674da4a51d09c5542d6dd354e5d0ea70813c")
	signerTopic := types.MustNewHashFromHex("0x000000000000000000000000f17b5cd0b0a4a929fe5f70bf422a5f975a189554")
	succeeded, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000090000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	failed, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	other := types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")

	events, err := ExtractExecutedForwardRequests([]core.Log{
		{Address: forwarder, Topics: []types.Hash{*topic0, *signerTopic}, Data: succeeded},
		{Address: forwarder, Topics: []types.Hash{*other, *signerTopic}, Data: succeeded},
		{Address: forwarder, Topics: []types.Hash{*topic0}, Data: succeeded},
		{Address: forwarder, Topics: nil, Data: succeeded},
		{Address: forwarder, Topics: []types.Hash{{}}, Data: succeeded},
		{Address: forwarder, Topics: []types.Hash{*topic0, *signerTopic}, Data: failed},
	})
	require.NoError(t, err)
	require.Equal(t, []ExecutedForwardRequestEvent{
		*NewExecutedForwardRequestEvent(forwarder, signer, big.NewInt(9), true),
		*NewExecutedForwardRequestEvent(forwarder, signer, big.NewInt(10), false),
	}, events)

	events, err = ExtractExecutedForwardRequests(nil)
	require.NoError(t, err)
	require.Empty(t, events)

	_, err = ExtractExecutedForwardRequests([]core.Log{{Address: forwarder, Topics: []types.Hash{*topic0, *signerTopic}, Data: succeeded[:32]}})
	require.ErrorContains(t, err, "erc2771: extractExecutedForwardRequests: logs[0]: ")
}

func TestDecodeError(t *testing.T) {
	tests := []struct {
		name string
		data string
		want error
		msg  string
	}{
		{"InvalidSigner", "0xc845a05600000000000000000000000033333333333333333333333333333333333333330000000000000000000000004444444444444444444444444444444444444444", ErrInvalidSigner, "invalid signer: recovered 0x3333333333333333333333333333333333333333, request from 0x4444444444444444444444444444444444444444"},
		{"InvalidSigner truncated", "0xc845a056", ErrInvalidSigner, "invalid signer"},
		{"MismatchedValue", "0x70647f79000000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000000000000000000000000000000000000000003", ErrMismatchedValue, "mismatched value: requested 10, sent 3"},
		{"MismatchedValue truncated", "0x70647f79", ErrMismatchedValue, "mismatched value"},
		{"ExpiredRequest", "0x94eef58a000000000000000000000000000000000000000000000000000000006955b900", ErrExpiredRequest, "expired request: deadline 1767225600"},
		{"ExpiredRequest truncated", "0x94eef58a", ErrExpiredRequest, "expired request"},
		{"UntrustfulTarget", "0xd2650cd100000000000000000000000033333333333333333333333333333333333333330000000000000000000000004444444444444444444444444444444444444444", ErrUntrustfulTarget, "untrustful target: 0x3333333333333333333333333333333333333333 does not trust forwarder 0x4444444444444444444444444444444444444444"},
		{"UntrustfulTarget truncated", "0xd2650cd1", ErrUntrustfulTarget, "untrustful target"},
		{"NoRefundReceiver", "0x39c6e3b7", ErrNoRefundReceiver, "no refund receiver"},
		{"FailedCall", "0xd6bda275", ErrFailedCall, "failed call"},
		{"InsufficientBalance", "0xcf47918100000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000002", ErrInsufficientBalance, "insufficient balance"},
		{"unknown", "0x12345678", ErrUnknown, "unknown revert: 0x12345678"},
		{"short", "0x01", ErrUnknown, "unknown revert: 0x01"},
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

func TestDecodeErrorTypedFields(t *testing.T) {
	decode := map[string]string{
		"signer":    "0xc845a05600000000000000000000000033333333333333333333333333333333333333330000000000000000000000004444444444444444444444444444444444444444",
		"value":     "0x70647f79000000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000000000000000000000000000000000000000003",
		"deadline":  "0x94eef58a000000000000000000000000000000000000000000000000000000006955b900",
		"untrusted": "0xd2650cd100000000000000000000000033333333333333333333333333333333333333330000000000000000000000004444444444444444444444444444444444444444",
	}
	raw := make(map[string][]byte, len(decode))
	for name, hex := range decode {
		b, err := encoding.Hex.Decode(hex)
		require.NoError(t, err)
		raw[name] = b
	}

	signer, ok := errors.AsType[*InvalidSignerError](DecodeError(raw["signer"]))
	require.True(t, ok)
	require.Equal(t, NewInvalidSignerError(types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333"), types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")), signer)
	value, ok := errors.AsType[*MismatchedValueError](DecodeError(raw["value"]))
	require.True(t, ok)
	require.Equal(t, NewMismatchedValueError(big.NewInt(10), big.NewInt(3)), value)
	deadline, ok := errors.AsType[*ExpiredRequestError](DecodeError(raw["deadline"]))
	require.True(t, ok)
	require.Equal(t, NewExpiredRequestError(1767225600), deadline)
	untrusted, ok := errors.AsType[*UntrustfulTargetError](DecodeError(raw["untrusted"]))
	require.True(t, ok)
	require.Equal(t, NewUntrustfulTargetError(types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333"), types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")), untrusted)

	for _, truncated := range []string{"0xc845a056", "0x70647f79", "0x94eef58a", "0xd2650cd1"} {
		b, err := encoding.Hex.Decode(truncated)
		require.NoError(t, err)
		_, ok1 := errors.AsType[*InvalidSignerError](DecodeError(b))
		_, ok2 := errors.AsType[*MismatchedValueError](DecodeError(b))
		_, ok3 := errors.AsType[*ExpiredRequestError](DecodeError(b))
		_, ok4 := errors.AsType[*UntrustfulTargetError](DecodeError(b))
		require.False(t, ok1 || ok2 || ok3 || ok4, truncated)
	}
}

func TestMapRevertError(t *testing.T) {
	require.NoError(t, MapRevertError(nil))
	var nilRPC *rpc.ResponseError
	require.NoError(t, MapRevertError(nilRPC))

	plain := errors.New("dial tcp: connection refused")
	require.Equal(t, plain, MapRevertError(plain))

	for _, data := range []string{``, `"0x"`, `"0xzz"`, `"0xc845"`, `{"x":1}`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		require.Equal(t, rpcErr, MapRevertError(rpcErr), data)
	}

	var rpcErr *rpc.ResponseError
	for _, tc := range []struct {
		data string
		want error
	}{
		{`"0xc845a05600000000000000000000000033333333333333333333333333333333333333330000000000000000000000004444444444444444444444444444444444444444"`, ErrInvalidSigner},
		{`"0x94eef58a000000000000000000000000000000000000000000000000000000006955b900"`, ErrExpiredRequest},
		{`"0xd6bda275"`, ErrFailedCall},
		{`"0x39c6e3b7"`, ErrNoRefundReceiver},
		{`"0x12345678"`, ErrUnknown},
	} {
		mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(tc.data)}))
		require.ErrorIs(t, mapped, tc.want, tc.data)
		require.ErrorAs(t, mapped, &rpcErr, tc.data)
		require.ErrorContains(t, mapped, "rpc: eth_call: ", tc.data)
	}
}

func TestConstantsReturnCopies(t *testing.T) {
	forwardRequestTypehashCopy := ForwardRequestTypehash()
	*forwardRequestTypehashCopy = types.Hash{}
	require.NotEqual(t, forwardRequestTypehashCopy.String(), ForwardRequestTypehash().String())
}
