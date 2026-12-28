package erc7598

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc3009"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		fn        *abi.Function
		signature string
		selector  string
	}{
		{transferWithAuthorizationTypehashFn, "TRANSFER_WITH_AUTHORIZATION_TYPEHASH()", "0xa0cc6a68"},
		{receiveWithAuthorizationTypehashFn, "RECEIVE_WITH_AUTHORIZATION_TYPEHASH()", "0x7f2eecc3"},
		{cancelAuthorizationTypehashFn, "CANCEL_AUTHORIZATION_TYPEHASH()", "0xd9169487"},
		{transferWithSignatureFn, "transferWithAuthorization(address,address,uint256,uint256,uint256,bytes32,bytes)", "0xcf092995"},
		{receiveWithSignatureFn, "receiveWithAuthorization(address,address,uint256,uint256,uint256,bytes32,bytes)", "0x88b7ab63"},
		{cancelWithSignatureFn, "cancelAuthorization(address,bytes32,bytes)", "0xb7b72899"},
	} {
		require.Equal(t, tc.signature, tc.fn.Signature())
		require.Equal(t, tc.selector, encoding.Hex.EncodePrefixed(tc.fn.SelectorBytes()), tc.signature)
		require.Equal(t, core.Keccak256([]byte(tc.signature)).Bytes()[:4], tc.fn.SelectorBytes(), tc.signature)
	}
}

func TestEncodeTypehashGetters(t *testing.T) {
	require.Equal(t, "0xa0cc6a68", encoding.Hex.EncodePrefixed(EncodeTransferWithAuthorizationTypehash()))
	require.Equal(t, "0x7f2eecc3", encoding.Hex.EncodePrefixed(EncodeReceiveWithAuthorizationTypehash()))
	require.Equal(t, "0xd9169487", encoding.Hex.EncodePrefixed(EncodeCancelAuthorizationTypehash()))
}

func TestDecodeTypehashGetters(t *testing.T) {
	for _, tc := range []struct {
		name   string
		decode func([]byte) ([]byte, error)
		want   *types.Hash
		prefix string
	}{
		{"transfer", DecodeTransferWithAuthorizationTypehash, erc3009.TransferWithAuthorizationTypehash(), "erc7598: decodeTransferWithAuthorizationTypehash: "},
		{"receive", DecodeReceiveWithAuthorizationTypehash, erc3009.ReceiveWithAuthorizationTypehash(), "erc7598: decodeReceiveWithAuthorizationTypehash: "},
		{"cancel", DecodeCancelAuthorizationTypehash, erc3009.CancelAuthorizationTypehash(), "erc7598: decodeCancelAuthorizationTypehash: "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.decode(tc.want.Bytes())
			require.NoError(t, err)
			require.Equal(t, tc.want.Bytes(), got)

			for _, data := range []string{"0x", "0x01", "0x" + "00000000000000000000000000000000000000000000000000000000000000"} {
				raw, err := encoding.Hex.Decode(data)
				require.NoError(t, err)
				_, err = tc.decode(raw)
				require.ErrorContains(t, err, tc.prefix, data)
			}
		})
	}
}

func TestEncodeTransferWithSignatureMatchesCast(t *testing.T) {
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	nonce := types.MustNewHashFromHex("0xabababababababababababababababababababababababababababababababab")
	signature, err := encoding.Hex.Decode("0x1111111111111111111111111111111111111111111111111111111111111111" + "2222222222222222222222222222222222222222222222222222222222222222" + "1b")
	require.NoError(t, err)

	data, err := EncodeTransferWithSignature(erc3009.NewTransferWithAuthorization(from, to, big.NewInt(1_000_000), big.NewInt(0), big.NewInt(1_700_000_000), nonce), signature)
	require.NoError(t, err)
	require.Equal(t, "0xcf092995"+
		"0000000000000000000000001111111111111111111111111111111111111111"+
		"0000000000000000000000002222222222222222222222222222222222222222"+
		"00000000000000000000000000000000000000000000000000000000000f4240"+
		"0000000000000000000000000000000000000000000000000000000000000000"+
		"000000000000000000000000000000000000000000000000000000006553f100"+
		"abababababababababababababababababababababababababababababababab"+
		"00000000000000000000000000000000000000000000000000000000000000e0"+
		"0000000000000000000000000000000000000000000000000000000000000041"+
		"1111111111111111111111111111111111111111111111111111111111111111"+
		"2222222222222222222222222222222222222222222222222222222222222222"+
		"1b00000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))
}

func TestEncodeReceiveWithSignatureMatchesCast(t *testing.T) {
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	nonce := types.MustNewHashFromHex("0xabababababababababababababababababababababababababababababababab")

	data, err := EncodeReceiveWithSignature(erc3009.NewReceiveWithAuthorization(from, to, big.NewInt(1_000_000), big.NewInt(0), big.NewInt(1_700_000_000), nonce), []byte{0xde, 0xad, 0xbe, 0xef})
	require.NoError(t, err)
	require.Equal(t, "0x88b7ab63"+
		"0000000000000000000000001111111111111111111111111111111111111111"+
		"0000000000000000000000002222222222222222222222222222222222222222"+
		"00000000000000000000000000000000000000000000000000000000000f4240"+
		"0000000000000000000000000000000000000000000000000000000000000000"+
		"000000000000000000000000000000000000000000000000000000006553f100"+
		"abababababababababababababababababababababababababababababababab"+
		"00000000000000000000000000000000000000000000000000000000000000e0"+
		"0000000000000000000000000000000000000000000000000000000000000004"+
		"deadbeef00000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))
}

func TestEncodeCancelWithSignatureMatchesCast(t *testing.T) {
	authorizer := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	nonce := types.MustNewHashFromHex("0xabababababababababababababababababababababababababababababababab")
	signature, err := encoding.Hex.Decode("0x1111111111111111111111111111111111111111111111111111111111111111" + "2222222222222222222222222222222222222222222222222222222222222222" + "1b")
	require.NoError(t, err)

	data, err := EncodeCancelWithSignature(erc3009.NewCancelAuthorization(authorizer, nonce), signature)
	require.NoError(t, err)
	require.Equal(t, "0xb7b72899"+
		"0000000000000000000000001111111111111111111111111111111111111111"+
		"abababababababababababababababababababababababababababababababab"+
		"0000000000000000000000000000000000000000000000000000000000000060"+
		"0000000000000000000000000000000000000000000000000000000000000041"+
		"1111111111111111111111111111111111111111111111111111111111111111"+
		"2222222222222222222222222222222222222222222222222222222222222222"+
		"1b00000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))
}

func TestEncodeWithSignatureRoundTripsWalletSignature(t *testing.T) {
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
	signature := sig.LegacyBytes()

	transferData, err := EncodeTransferWithSignature(erc3009.NewTransferWithAuthorization(from, to, value, validAfter, validBefore, nonce), signature)
	require.NoError(t, err)
	receiveData, err := EncodeReceiveWithSignature(erc3009.NewReceiveWithAuthorization(from, to, value, validAfter, validBefore, nonce), signature)
	require.NoError(t, err)
	require.Equal(t, transferData[4:], receiveData[4:])
	require.Len(t, transferData, 4+7*32+32+96)

	for _, tc := range []struct {
		fn   *abi.Function
		data []byte
	}{
		{transferWithSignatureFn, transferData},
		{receiveWithSignatureFn, receiveData},
	} {
		vals, err := tc.fn.DecodeCall(tc.data)
		require.NoError(t, err)
		require.True(t, vals[0].(*types.Address).Equal(from))
		require.True(t, vals[1].(*types.Address).Equal(to))
		require.Zero(t, value.Cmp(vals[2].(*big.Int)))
		require.Zero(t, validAfter.Cmp(vals[3].(*big.Int)))
		require.Zero(t, validBefore.Cmp(vals[4].(*big.Int)))
		require.Equal(t, nonce.Bytes(), vals[5])
		require.Equal(t, signature, vals[6])
		require.Contains(t, []byte{27, 28}, vals[6].([]byte)[64])
	}

	cancelData, err := EncodeCancelWithSignature(erc3009.NewCancelAuthorization(from, nonce), signature)
	require.NoError(t, err)
	vals, err := cancelWithSignatureFn.DecodeCall(cancelData)
	require.NoError(t, err)
	require.True(t, vals[0].(*types.Address).Equal(from))
	require.Equal(t, nonce.Bytes(), vals[1])
	require.Equal(t, signature, vals[2])
}

func TestEncodeWithSignatureRejectsInvalidInput(t *testing.T) {
	address := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	nonce := types.MustNewHashFromHex("0xbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
	signature := []byte{0x01}

	_, err := EncodeTransferWithSignature(&erc3009.TransferWithAuthorization{}, signature)
	require.EqualError(t, err, "erc7598: encodeTransferWithSignature: invalid request: from is nil")
	for _, empty := range [][]byte{nil, {}} {
		_, err = EncodeTransferWithSignature(erc3009.NewTransferWithAuthorization(address, address, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce), empty)
		require.EqualError(t, err, "erc7598: encodeTransferWithSignature: signature is empty")
	}
	_, err = EncodeTransferWithSignature(erc3009.NewTransferWithAuthorization(address, address, big.NewInt(-1), big.NewInt(0), big.NewInt(1), nonce), signature)
	require.ErrorContains(t, err, "erc7598: encodeTransferWithSignature: ")

	_, err = EncodeReceiveWithSignature(erc3009.NewReceiveWithAuthorization(address, address, big.NewInt(1), big.NewInt(5), big.NewInt(5), nonce), signature)
	require.EqualError(t, err, "erc7598: encodeReceiveWithSignature: invalid request: validAfter 5 is not before validBefore 5")
	for _, empty := range [][]byte{nil, {}} {
		_, err = EncodeReceiveWithSignature(erc3009.NewReceiveWithAuthorization(address, address, big.NewInt(1), big.NewInt(0), big.NewInt(1), nonce), empty)
		require.EqualError(t, err, "erc7598: encodeReceiveWithSignature: signature is empty")
	}

	_, err = EncodeCancelWithSignature(erc3009.NewCancelAuthorization(address, nil), signature)
	require.EqualError(t, err, "erc7598: encodeCancelWithSignature: invalid request: nonce is nil")
	for _, empty := range [][]byte{nil, {}} {
		_, err = EncodeCancelWithSignature(erc3009.NewCancelAuthorization(address, nonce), empty)
		require.EqualError(t, err, "erc7598: encodeCancelWithSignature: signature is empty")
	}
}

func TestRevertReasonsMatchVendoredSource(t *testing.T) {
	var source []byte
	for _, name := range []string{"FiatTokenV1.sol", "FiatTokenV2_2.sol", "EIP3009.sol", "ECRecover.sol", "Pausable.sol", "Blacklistable.sol"} {
		b, err := os.ReadFile(filepath.Join("solidity", name))
		require.NoError(t, err)
		source = append(source, b...)
	}

	for _, reason := range []string{reasonInvalidSignature, reasonECRecoverInvalidLength, reasonECRecoverInvalidS, reasonECRecoverInvalidV, reasonECRecoverInvalid, reasonNotYetValid, reasonExpired, reasonUsedAuthorization, reasonCallerMustBePayee, reasonTransferExceedsBalance, reasonTransferFromZeroAddress, reasonTransferToZeroAddress, reasonPaused, reasonAccountBlacklisted, reasonBalanceAccountBlacklisted} {
		require.Contains(t, string(source), `"`+reason+`"`, reason)
	}

	data, err := abi.NewFunction("Error", abi.NewTypes(abi.String), nil).EncodeCall(reasonInvalidSignature)
	require.NoError(t, err)
	require.Equal(t, "0x08c379a0"+
		"0000000000000000000000000000000000000000000000000000000000000020"+
		"000000000000000000000000000000000000000000000000000000000000001e"+
		"46696174546f6b656e56323a20696e76616c6964207369676e61747572650000", encoding.Hex.EncodePrefixed(data))
}

func TestMapRevertError(t *testing.T) {
	errorFn := abi.NewFunction("Error", abi.NewTypes(abi.String), nil)
	authorizer := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	nonce := types.MustNewHashFromHex("0xbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
	usedSel := abi.NewError("ERC3009UsedAuthorization", abi.NewTypes(abi.Address, abi.Bytes32)).Selector()
	usedArgs, err := abi.Pack(abi.NewTypes(abi.Address, abi.Bytes32), authorizer, nonce.Bytes())
	require.NoError(t, err)
	ozInvalidSel := abi.NewError("ERC3009InvalidSignature", nil).Selector()
	panicData, err := abi.NewFunction("Panic", abi.NewTypes(abi.Uint256), nil).EncodeCall(big.NewInt(0x11))
	require.NoError(t, err)

	for _, tc := range []struct {
		name   string
		reason string
		raw    []byte
		want   error
	}{
		{"invalid signature", "FiatTokenV2: invalid signature", nil, erc3009.ErrInvalidSignature},
		{"ecrecover length", "ECRecover: invalid signature length", nil, erc3009.ErrInvalidSignature},
		{"ecrecover s", "ECRecover: invalid signature 's' value", nil, erc3009.ErrInvalidSignature},
		{"ecrecover v", "ECRecover: invalid signature 'v' value", nil, erc3009.ErrInvalidSignature},
		{"ecrecover zero", "ECRecover: invalid signature", nil, erc3009.ErrInvalidSignature},
		{"not yet valid", "FiatTokenV2: authorization is not yet valid", nil, erc3009.ErrInvalidAuthorizationTime},
		{"expired", "FiatTokenV2: authorization is expired", nil, erc3009.ErrInvalidAuthorizationTime},
		{"used", "FiatTokenV2: authorization is used or canceled", nil, erc3009.ErrUsedAuthorization},
		{"caller must be payee", "FiatTokenV2: caller must be the payee", nil, erc20.ErrInvalidReceiver},
		{"transfer to zero", "ERC20: transfer to the zero address", nil, erc20.ErrInvalidReceiver},
		{"transfer from zero", "ERC20: transfer from the zero address", nil, erc20.ErrInvalidSender},
		{"exceeds balance", "ERC20: transfer amount exceeds balance", nil, erc20.ErrInsufficientBalance},
		{"paused", "Pausable: paused", nil, ErrPaused},
		{"blacklisted", "Blacklistable: account is blacklisted", nil, ErrBlacklisted},
		{"balance blacklisted", "FiatTokenV2_2: Account is blacklisted", nil, ErrBlacklisted},
		{"unknown reason", "FiatToken: caller is not a minter", nil, erc3009.ErrUnknown},
		{"reason prefix only", "FiatTokenV2: invalid signature ", nil, erc3009.ErrUnknown},
		{"panic", "", panicData, erc3009.ErrUnknown},
		{"oz used authorization", "", append(append([]byte{}, usedSel[:]...), usedArgs...), erc3009.ErrUsedAuthorization},
		{"oz invalid signature", "", ozInvalidSel[:], erc3009.ErrInvalidSignature},
		{"unknown selector", "", []byte{0xde, 0xad, 0xbe, 0xef}, erc3009.ErrUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			revert := tc.raw
			if revert == nil {
				revert, err = errorFn.EncodeCall(tc.reason)
				require.NoError(t, err)
			}
			raw := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(revert) + `"`)}
			wrapped := fmt.Errorf("rpc: eth_call: %w", raw)

			got := MapRevertError(wrapped)
			require.ErrorIs(t, got, tc.want)
			require.ErrorIs(t, got, raw)
			for _, other := range []error{erc3009.ErrInvalidSignature, erc3009.ErrInvalidAuthorizationTime, erc3009.ErrUsedAuthorization, erc3009.ErrUnknown, erc20.ErrInsufficientBalance, erc20.ErrInvalidReceiver, erc20.ErrInvalidSender, erc20.ErrUnknown, ErrPaused, ErrBlacklisted} {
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
