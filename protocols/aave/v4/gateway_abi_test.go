package v4

import (
	"encoding/json/jsontext"
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestGatewayFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"nativeTokenWrapperFn", nativeTokenWrapperFn, "0x0b1b9ebf"},
		{"isSpokeRegisteredFn", isSpokeRegisteredFn, "0x6d4f56c0"},
		{"rescueGuardianFn", rescueGuardianFn, "0x99aa7284"},
		{"supplyNativeFn", supplyNativeFn, "0xc504d664"},
		{"supplyAsCollateralNativeFn", supplyAsCollateralNativeFn, "0x614b3341"},
		{"withdrawNativeFn", withdrawNativeFn, "0xa994a998"},
		{"borrowNativeFn", borrowNativeFn, "0x4a32eaaf"},
		{"repayNativeFn", repayNativeFn, "0xf2f61d94"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestGatewayCalldata(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	id := big.NewInt(0)
	amount := big.NewInt(2_000_000_000_000_000)
	tail := "00000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000071afd498d0000"

	require.Equal(t, "0x0b1b9ebf", encoding.Hex.EncodePrefixed(EncodeNativeTokenWrapper()))
	require.Equal(t, "0x99aa7284", encoding.Hex.EncodePrefixed(EncodeRescueGuardian()))
	registered, err := EncodeIsSpokeRegistered(spoke)
	require.NoError(t, err)
	require.Equal(t, "0x6d4f56c000000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485", encoding.Hex.EncodePrefixed(registered))

	for _, tc := range []struct {
		name   string
		encode func(*types.Address, *big.Int, *big.Int) ([]byte, error)
		want   string
	}{
		{"supplyNative", EncodeSupplyNative, "0xc504d664" + tail},
		{"supplyAsCollateralNative", EncodeSupplyAsCollateralNative, "0x614b3341" + tail},
		{"withdrawNative", EncodeWithdrawNative, "0xa994a998" + tail},
		{"borrowNative", EncodeBorrowNative, "0x4a32eaaf" + tail},
		{"repayNative", EncodeRepayNative, "0xf2f61d94" + tail},
	} {
		data, err := tc.encode(spoke, id, amount)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(data), tc.name)

		_, err = tc.encode(spoke, id, big.NewInt(-1))
		require.ErrorIs(t, err, abi.ErrIntegerOutOfRange, tc.name)
		require.ErrorContains(t, err, "aavev4: encode", tc.name)
	}

	max, err := EncodeWithdrawNative(spoke, id, MaxAmount())
	require.NoError(t, err)
	require.Equal(t, "0xa994a99800000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c4850000000000000000000000000000000000000000000000000000000000000000ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff", encoding.Hex.EncodePrefixed(max))
}

func TestGatewayDecodeResults(t *testing.T) {
	weth := types.MustNewAddressFromHex("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2")
	word, err := abi.Pack(abi.NewTypes(abi.Address), weth)
	require.NoError(t, err)
	wrapper, err := DecodeNativeTokenWrapper(word)
	require.NoError(t, err)
	require.True(t, weth.Equal(wrapper))
	guardian, err := DecodeRescueGuardian(word)
	require.NoError(t, err)
	require.True(t, weth.Equal(guardian))

	yes, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	registered, err := DecodeIsSpokeRegistered(yes)
	require.NoError(t, err)
	require.True(t, registered)

	pair, err := abi.Pack(supplyNativeFn.Outputs(), big.NewInt(1_974_471_540_969_692), big.NewInt(2_000_000_000_000_000))
	require.NoError(t, err)
	for name, decode := range map[string]func([]byte) (*ActionResult, error){
		"decodeSupplyNative":             DecodeSupplyNative,
		"decodeSupplyAsCollateralNative": DecodeSupplyAsCollateralNative,
		"decodeWithdrawNative":           DecodeWithdrawNative,
		"decodeBorrowNative":             DecodeBorrowNative,
		"decodeRepayNative":              DecodeRepayNative,
	} {
		out, err := decode(pair)
		require.NoError(t, err, name)
		require.Equal(t, "1974471540969692", out.Shares.String(), name)
		require.Equal(t, "2000000000000000", out.Amount.String(), name)
		_, err = decode(pair[:63])
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}

	for name, decode := range map[string]func([]byte) (any, error){
		"decodeNativeTokenWrapper": func(b []byte) (any, error) { return DecodeNativeTokenWrapper(b) },
		"decodeIsSpokeRegistered":  func(b []byte) (any, error) { return DecodeIsSpokeRegistered(b) },
		"decodeRescueGuardian":     func(b []byte) (any, error) { return DecodeRescueGuardian(b) },
	} {
		_, err := decode([]byte{0x01})
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}
}

func TestGatewayErrorSelectors(t *testing.T) {
	for _, tc := range []struct {
		name     string
		abiErr   *abi.Error
		sentinel error
		want     string
	}{
		{"NativeAmountMismatch", errNativeAmountMismatch, ErrNativeAmountMismatch, "0x677606af"},
		{"NotNativeWrappedAsset", errNotNativeWrappedAsset, ErrNotNativeWrappedAsset, "0x75996463"},
		{"OnlyRescueGuardian", errOnlyRescueGuardian, ErrOnlyRescueGuardian, "0x3a026269"},
		{"SpokeNotRegistered", errSpokeNotRegistered, ErrSpokeNotRegistered, "0x94918724"},
		{"UnsupportedAction", errUnsupportedAction, ErrUnsupportedAction, "0x25e9714f"},
	} {
		sel := tc.abiErr.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
		require.ErrorIs(t, DecodeError(sel[:]), tc.sentinel, tc.name)
	}

	mismatch := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x677606af"`)}
	err := MapRevertError(fmt.Errorf("rpc: eth_estimateGas: %w", mismatch))
	require.ErrorIs(t, err, ErrNativeAmountMismatch)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)
}

func TestSetSelfAsUserPositionManagerWithSigCalldata(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	nonce, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	sig, err := encoding.Hex.Decode("0x" + strings.Repeat("ab", 65))
	require.NoError(t, err)

	sel := setSelfAsUserPositionManagerWithSigFn.Selector()
	require.Equal(t, "0x792151ff", encoding.Hex.EncodePrefixed(sel[:]))

	data, err := EncodeSetSelfAsUserPositionManagerWithSig(spoke, user, true, nonce, big.NewInt(1_800_000_000), sig)
	require.NoError(t, err)
	require.Equal(t, "0x792151ff"+
		"00000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485"+
		"000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"+
		"0000000000000000000000000000000000000000000000000000000000000001"+
		"0000000000000000000000000000000000000000000000050000000000000003"+
		"000000000000000000000000000000000000000000000000000000006b49d200"+
		"00000000000000000000000000000000000000000000000000000000000000c0"+
		"0000000000000000000000000000000000000000000000000000000000000041"+
		strings.Repeat("ab", 65)+strings.Repeat("00", 31), encoding.Hex.EncodePrefixed(data))

	_, err = EncodeSetSelfAsUserPositionManagerWithSig(spoke, user, true, big.NewInt(-1), big.NewInt(1), sig)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev4: encodeSetSelfAsUserPositionManagerWithSig: ")
}
