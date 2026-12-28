package erc3009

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		fn        *abi.Function
		signature string
		selector  string
	}{
		{authorizationStateFn, "authorizationState(address,bytes32)", "0xe94a0102"},
		{transferWithAuthorizationFn, "transferWithAuthorization(address,address,uint256,uint256,uint256,bytes32,uint8,bytes32,bytes32)", "0xe3ee160e"},
		{receiveWithAuthorizationFn, "receiveWithAuthorization(address,address,uint256,uint256,uint256,bytes32,uint8,bytes32,bytes32)", "0xef55bec6"},
		{cancelAuthorizationFn, "cancelAuthorization(address,bytes32,uint8,bytes32,bytes32)", "0x5a049a70"},
	} {
		require.Equal(t, tc.signature, tc.fn.Signature())
		require.Equal(t, tc.selector, encoding.Hex.EncodePrefixed(tc.fn.SelectorBytes()), tc.signature)
		require.Equal(t, core.Keccak256([]byte(tc.signature)).Bytes()[:4], tc.fn.SelectorBytes(), tc.signature)
	}
}

func TestEventSignatures(t *testing.T) {
	for _, tc := range []struct {
		event     *abi.Event
		signature string
		topic0    string
	}{
		{authorizationUsedEvent, "AuthorizationUsed(address,bytes32)", "0x98de503528ee59b575ef0c0a2576a82497bfc029a5685b209e9ec333479b10a5"},
		{authorizationCanceledEvent, "AuthorizationCanceled(address,bytes32)", "0x1cdd46ff242716cdaa72d159d339a485b3438398348d68f09d7c8c0a59353d81"},
	} {
		require.Equal(t, tc.signature, tc.event.Signature())
		topic0, ok := tc.event.Topic0()
		require.True(t, ok)
		require.Equal(t, tc.topic0, encoding.Hex.EncodePrefixed(topic0[:]))
		require.Equal(t, 3, tc.event.TopicCount())
	}
}

func TestCustomErrorSignatures(t *testing.T) {
	for _, tc := range []struct {
		err       *abi.Error
		signature string
	}{
		{errInvalidSignature, "ERC3009InvalidSignature()"},
		{errInvalidAuthorizationTime, "ERC3009InvalidAuthorizationTime(uint256,uint256)"},
		{errUsedAuthorization, "ERC3009UsedAuthorization(address,bytes32)"},
		{errECDSAInvalidSignature, "ECDSAInvalidSignature()"},
		{errECDSAInvalidSignatureLen, "ECDSAInvalidSignatureLength(uint256)"},
		{errECDSAInvalidSignatureS, "ECDSAInvalidSignatureS(bytes32)"},
	} {
		require.Equal(t, tc.signature, tc.err.Signature())
		sel := tc.err.Selector()
		require.Equal(t, core.Keccak256([]byte(tc.signature)).Bytes()[:4], sel[:], tc.signature)
	}
}

func TestTypehashesMatchSpec(t *testing.T) {
	for _, tc := range []struct {
		schemaHash *types.Hash
		encoded    string
		want       *types.Hash
		spec       string
	}{
		{transferWithAuthorizationTypes.TypeHash(transferWithAuthorizationType), transferWithAuthorizationTypes.EncodeType(transferWithAuthorizationType), TransferWithAuthorizationTypehash(), "TransferWithAuthorization(address from,address to,uint256 value,uint256 validAfter,uint256 validBefore,bytes32 nonce)"},
		{receiveWithAuthorizationTypes.TypeHash(receiveWithAuthorizationType), receiveWithAuthorizationTypes.EncodeType(receiveWithAuthorizationType), ReceiveWithAuthorizationTypehash(), "ReceiveWithAuthorization(address from,address to,uint256 value,uint256 validAfter,uint256 validBefore,bytes32 nonce)"},
		{cancelAuthorizationTypes.TypeHash(cancelAuthorizationType), cancelAuthorizationTypes.EncodeType(cancelAuthorizationType), CancelAuthorizationTypehash(), "CancelAuthorization(address authorizer,bytes32 nonce)"},
	} {
		require.Equal(t, tc.spec, tc.encoded)
		require.True(t, tc.want.Equal(core.Keccak256([]byte(tc.spec))), tc.spec)
		require.True(t, tc.want.Equal(tc.schemaHash), tc.spec)
	}
}

func TestEncodeAuthorizationState(t *testing.T) {
	authorizer := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	nonce := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")

	data, err := EncodeAuthorizationState(authorizer, nonce)
	require.NoError(t, err)
	require.Equal(t, "0xe94a0102"+"0000000000000000000000006667c8dc9fbfec411e7c1ee2b24de960149f930f"+"0102030405060708091011121314151617181920212223242526272829303132", encoding.Hex.EncodePrefixed(data))

	_, err = EncodeAuthorizationState(authorizer, nil)
	require.EqualError(t, err, "erc3009: encodeAuthorizationState: nonce is nil")
	_, err = EncodeAuthorizationState(nil, nonce)
	require.ErrorContains(t, err, "erc3009: encodeAuthorizationState: ")
}

func TestDecodeAuthorizationState(t *testing.T) {
	for _, tc := range []struct {
		data string
		want bool
	}{
		{"0x0000000000000000000000000000000000000000000000000000000000000000", false},
		{"0x0000000000000000000000000000000000000000000000000000000000000001", true},
	} {
		data, err := encoding.Hex.Decode(tc.data)
		require.NoError(t, err)
		got, err := DecodeAuthorizationState(data)
		require.NoError(t, err)
		require.Equal(t, tc.want, got)
	}

	for _, data := range []string{"0x", "0x01", "0x0000000000000000000000000000000000000000000000000000000000000002"} {
		raw, err := encoding.Hex.Decode(data)
		require.NoError(t, err)
		_, err = DecodeAuthorizationState(raw)
		require.ErrorContains(t, err, "erc3009: decodeAuthorizationState: ", data)
	}
}

func TestEncodeTransferAndReceiveWithAuthorization(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	sig, err := key.Sign(types.NewHashFromBytes([]byte("some digest")))
	require.NoError(t, err)
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	to := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	value := big.NewInt(12345)
	validAfter := big.NewInt(100)
	validBefore := big.NewInt(1_900_000_000)
	nonce := types.MustNewHashFromHex("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")

	transferData, err := EncodeTransferWithAuthorization(NewTransferWithAuthorization(from, to, value, validAfter, validBefore, nonce), sig)
	require.NoError(t, err)
	receiveData, err := EncodeReceiveWithAuthorization(NewReceiveWithAuthorization(from, to, value, validAfter, validBefore, nonce), sig)
	require.NoError(t, err)
	require.Equal(t, "0xe3ee160e", encoding.Hex.EncodePrefixed(transferData[:4]))
	require.Equal(t, "0xef55bec6", encoding.Hex.EncodePrefixed(receiveData[:4]))
	require.Equal(t, transferData[4:], receiveData[4:])
	require.Len(t, transferData, 4+9*32)

	for _, tc := range []struct {
		fn   *abi.Function
		data []byte
	}{
		{transferWithAuthorizationFn, transferData},
		{receiveWithAuthorizationFn, receiveData},
	} {
		vals, err := tc.fn.DecodeCall(tc.data)
		require.NoError(t, err)
		require.True(t, vals[0].(*types.Address).Equal(from))
		require.True(t, vals[1].(*types.Address).Equal(to))
		require.Zero(t, value.Cmp(vals[2].(*big.Int)))
		require.Zero(t, validAfter.Cmp(vals[3].(*big.Int)))
		require.Zero(t, validBefore.Cmp(vals[4].(*big.Int)))
		require.Equal(t, nonce.Bytes(), vals[5])
		require.Equal(t, uint8(sig.LegacyV().Uint64()), vals[6])
		require.Contains(t, []uint8{27, 28}, vals[6])
		require.Equal(t, sig.R().FillBytes(make([]byte, 32)), vals[7])
		require.Equal(t, sig.S().FillBytes(make([]byte, 32)), vals[8])
	}
}

func TestEncodeCancelAuthorization(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	sig, err := key.Sign(types.NewHashFromBytes([]byte("some digest")))
	require.NoError(t, err)
	authorizer := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	nonce := types.MustNewHashFromHex("0xbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")

	data, err := EncodeCancelAuthorization(NewCancelAuthorization(authorizer, nonce), sig)
	require.NoError(t, err)
	require.Equal(t, "0x5a049a70", encoding.Hex.EncodePrefixed(data[:4]))
	require.Len(t, data, 4+5*32)

	vals, err := cancelAuthorizationFn.DecodeCall(data)
	require.NoError(t, err)
	require.True(t, vals[0].(*types.Address).Equal(authorizer))
	require.Equal(t, nonce.Bytes(), vals[1])
	require.Equal(t, uint8(sig.LegacyV().Uint64()), vals[2])
	require.Equal(t, sig.R().FillBytes(make([]byte, 32)), vals[3])
	require.Equal(t, sig.S().FillBytes(make([]byte, 32)), vals[4])
}

func TestEncodeWritesRejectInvalidInput(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	sig, err := key.Sign(types.NewHashFromBytes([]byte("some digest")))
	require.NoError(t, err)
	address := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	nonce := types.MustNewHashFromHex("0xbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")

	_, err = EncodeTransferWithAuthorization(&TransferWithAuthorization{}, sig)
	require.EqualError(t, err, "erc3009: encodeTransferWithAuthorization: invalid request: from is nil")
	for _, empty := range []*types.Signature{nil, {}} {
		_, err = EncodeTransferWithAuthorization(NewTransferWithAuthorization(address, address, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce), empty)
		require.EqualError(t, err, "erc3009: encodeTransferWithAuthorization: signature is nil or empty")
	}
	_, err = EncodeTransferWithAuthorization(NewTransferWithAuthorization(address, address, big.NewInt(-1), big.NewInt(0), big.NewInt(1), nonce), sig)
	require.ErrorContains(t, err, "erc3009: encodeTransferWithAuthorization: ")

	_, err = EncodeReceiveWithAuthorization(NewReceiveWithAuthorization(address, address, big.NewInt(1), big.NewInt(5), big.NewInt(5), nonce), sig)
	require.EqualError(t, err, "erc3009: encodeReceiveWithAuthorization: invalid request: validAfter 5 is not before validBefore 5")
	for _, empty := range []*types.Signature{nil, {}} {
		_, err = EncodeReceiveWithAuthorization(NewReceiveWithAuthorization(address, address, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce), empty)
		require.EqualError(t, err, "erc3009: encodeReceiveWithAuthorization: signature is nil or empty")
	}

	_, err = EncodeCancelAuthorization(NewCancelAuthorization(address, nil), sig)
	require.EqualError(t, err, "erc3009: encodeCancelAuthorization: invalid request: nonce is nil")
	for _, empty := range []*types.Signature{nil, {}} {
		_, err = EncodeCancelAuthorization(NewCancelAuthorization(address, nonce), empty)
		require.EqualError(t, err, "erc3009: encodeCancelAuthorization: signature is nil or empty")
	}
}

func TestMapRevertError(t *testing.T) {
	authorizer := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	nonce := types.MustNewHashFromHex("0xbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
	timeArgs, err := abi.Pack(errInvalidAuthorizationTime.Inputs(), big.NewInt(10), big.NewInt(20))
	require.NoError(t, err)
	usedArgs, err := abi.Pack(errUsedAuthorization.Inputs(), authorizer, nonce.Bytes())
	require.NoError(t, err)
	lenArgs, err := abi.Pack(errECDSAInvalidSignatureLen.Inputs(), big.NewInt(64))
	require.NoError(t, err)
	sArgs, err := abi.Pack(errECDSAInvalidSignatureS.Inputs(), nonce.Bytes())
	require.NoError(t, err)
	balanceSel := abi.NewError("ERC20InsufficientBalance", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256)).Selector()
	balanceArgs, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256), authorizer, big.NewInt(1), big.NewInt(2))
	require.NoError(t, err)
	receiverSel := abi.NewError("ERC20InvalidReceiver", abi.NewTypes(abi.Address)).Selector()
	receiverArgs, err := abi.Pack(abi.NewTypes(abi.Address), authorizer)
	require.NoError(t, err)
	invalidSel := errInvalidSignature.Selector()
	timeSel := errInvalidAuthorizationTime.Selector()
	usedSel := errUsedAuthorization.Selector()
	ecdsaSel := errECDSAInvalidSignature.Selector()
	lenSel := errECDSAInvalidSignatureLen.Selector()
	sSel := errECDSAInvalidSignatureS.Selector()

	for _, tc := range []struct {
		name   string
		revert []byte
		want   error
	}{
		{"invalid signature", invalidSel[:], ErrInvalidSignature},
		{"invalid authorization time", append(append([]byte{}, timeSel[:]...), timeArgs...), ErrInvalidAuthorizationTime},
		{"used authorization", append(append([]byte{}, usedSel[:]...), usedArgs...), ErrUsedAuthorization},
		{"ecdsa invalid signature", ecdsaSel[:], ErrInvalidSignature},
		{"ecdsa invalid length", append(append([]byte{}, lenSel[:]...), lenArgs...), ErrInvalidSignature},
		{"ecdsa invalid s", append(append([]byte{}, sSel[:]...), sArgs...), ErrInvalidSignature},
		{"erc20 insufficient balance", append(append([]byte{}, balanceSel[:]...), balanceArgs...), erc20.ErrInsufficientBalance},
		{"erc20 invalid receiver", append(append([]byte{}, receiverSel[:]...), receiverArgs...), erc20.ErrInvalidReceiver},
		{"unknown selector", []byte{0xde, 0xad, 0xbe, 0xef}, ErrUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(tc.revert) + `"`)}
			wrapped := fmt.Errorf("rpc: eth_call: %w", raw)

			got := MapRevertError(wrapped)
			require.ErrorIs(t, got, tc.want)
			require.ErrorIs(t, got, raw)
			for _, other := range []error{ErrInvalidSignature, ErrInvalidAuthorizationTime, ErrUsedAuthorization, ErrUnknown, erc20.ErrInsufficientBalance, erc20.ErrInvalidReceiver, erc20.ErrUnknown} {
				if !errors.Is(other, tc.want) {
					require.NotErrorIs(t, got, other)
				}
			}
		})
	}
}

func TestMapRevertErrorPassesThroughNilAndUndecodable(t *testing.T) {
	require.NoError(t, MapRevertError(nil))
	var success *rpc.ResponseError
	require.NoError(t, MapRevertError(success))

	plain := fmt.Errorf("dial tcp: connection refused")
	require.Same(t, plain, MapRevertError(plain))
	empty := &rpc.ResponseError{Code: 3, Message: "execution reverted"}
	require.Same(t, empty, MapRevertError(empty))
	notString := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`5`)}
	require.Same(t, notString, MapRevertError(notString))
	notHex := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xzz"`)}
	require.Same(t, notHex, MapRevertError(notHex))
	short := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x0102"`)}
	require.Same(t, short, MapRevertError(short))
}

func TestEncodeTransferWithAuthorizationMatchesRealBaseUSDCCalldata(t *testing.T) {
	from := types.MustNewAddressFromHex("0x52af3E6D13f7C13EC887A2E69058A1432aa5B768")
	to := types.MustNewAddressFromHex("0x44adC7d3199486730d6346F2dC2424De97124700")
	nonce := types.MustNewHashFromHex("0x83808926f1f1aa03ac1cc9df37fb07cbbf5fdfa1fdc91b94d918281c8c9039e1")
	sigBytes, err := encoding.Hex.Decode("0xf26022bd3fc3fa1a36971b3c281f65f36f60e2ddc9644e4afe895f1eb6e02591" + "01b2158e135c4df586521938de5dd2e04c38a9ea5c24c9de3bc4ab5ffe49b857" + "01")
	require.NoError(t, err)
	sig, err := types.NewSignatureFromBytes(sigBytes)
	require.NoError(t, err)

	data, err := EncodeTransferWithAuthorization(NewTransferWithAuthorization(from, to, big.NewInt(1000), big.NewInt(1796132424), big.NewInt(1796132594), nonce), sig)
	require.NoError(t, err)
	require.Equal(t, "0xe3ee160e"+
		"00000000000000000000000052af3e6d13f7c13ec887a2e69058a1432aa5b768"+
		"00000000000000000000000044adc7d3199486730d6346f2dc2424de97124700"+
		"00000000000000000000000000000000000000000000000000000000000003e8"+
		"000000000000000000000000000000000000000000000000000000006b0ece48"+
		"000000000000000000000000000000000000000000000000000000006b0ecef2"+
		"83808926f1f1aa03ac1cc9df37fb07cbbf5fdfa1fdc91b94d918281c8c9039e1"+
		"000000000000000000000000000000000000000000000000000000000000001c"+
		"f26022bd3fc3fa1a36971b3c281f65f36f60e2ddc9644e4afe895f1eb6e02591"+
		"01b2158e135c4df586521938de5dd2e04c38a9ea5c24c9de3bc4ab5ffe49b857", encoding.Hex.EncodePrefixed(data))
}

func TestConstantsReturnCopies(t *testing.T) {
	transferWithAuthorizationTypehashCopy := TransferWithAuthorizationTypehash()
	*transferWithAuthorizationTypehashCopy = types.Hash{}
	require.NotEqual(t, transferWithAuthorizationTypehashCopy.String(), TransferWithAuthorizationTypehash().String())
	receiveWithAuthorizationTypehashCopy := ReceiveWithAuthorizationTypehash()
	*receiveWithAuthorizationTypehashCopy = types.Hash{}
	require.NotEqual(t, receiveWithAuthorizationTypehashCopy.String(), ReceiveWithAuthorizationTypehash().String())
	cancelAuthorizationTypehashCopy := CancelAuthorizationTypehash()
	*cancelAuthorizationTypehashCopy = types.Hash{}
	require.NotEqual(t, cancelAuthorizationTypehashCopy.String(), CancelAuthorizationTypehash().String())
}
