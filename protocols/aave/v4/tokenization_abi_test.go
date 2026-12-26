package v4

import (
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestTokenizationSpokeFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"tokenizationHubFn", tokenizationHubFn, "0x365a86fc"},
		{"tokenizationAssetIDFn", tokenizationAssetIDFn, "0x44de240a"},
		{"permitNonceNamespaceFn", permitNonceNamespaceFn, "0x29135a16"},
		{"permitTypehashFn", permitTypehashFn, "0x30adf81f"},
		{"depositTypehashFn", depositTypehashFn, "0x48825e94"},
		{"mintTypehashFn", mintTypehashFn, "0xf76fc35e"},
		{"redeemTypehashFn", redeemTypehashFn, "0x85a99879"},
		{"usePermitNonceFn", usePermitNonceFn, "0xea52e157"},
		{"renounceAllowanceFn", renounceAllowanceFn, "0xaf5f243b"},
		{"depositWithPermitFn", depositWithPermitFn, "0x50921b23"},
		{"tokenizedDepositWithSigFn", tokenizedDepositWithSigFn, "0x187da2bf"},
		{"tokenizedMintWithSigFn", tokenizedMintWithSigFn, "0x6a2f1440"},
		{"tokenizedWithdrawWithSigFn", tokenizedWithdrawWithSigFn, "0xab449ed0"},
		{"tokenizedRedeemWithSigFn", tokenizedRedeemWithSigFn, "0x0028b104"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestTokenizationSpokeEventTopics(t *testing.T) {
	topic, ok := setTokenizationSpokeImmutablesEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0x808040ca2aecea41673ac4029f18fd4d2279c5c841920cf62b5df586ffd1c122", encoding.Hex.EncodePrefixed(topic[:]))
	require.Equal(t, 3, setTokenizationSpokeImmutablesEvent.TopicCount())
}

func TestTokenizationSpokeParameterlessCalldata(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
		want string
	}{
		{"hub", EncodeTokenizationHub(), "0x365a86fc"},
		{"assetId", EncodeTokenizationAssetID(), "0x44de240a"},
		{"permitNonceNamespace", EncodePermitNonceNamespace(), "0x29135a16"},
		{"permitTypehash", EncodePermitTypehash(), "0x30adf81f"},
		{"depositTypehash", EncodeDepositTypehash(), "0x48825e94"},
		{"mintTypehash", EncodeMintTypehash(), "0xf76fc35e"},
		{"withdrawTypehash", EncodeWithdrawTypehash(), "0x76c5d758"},
		{"redeemTypehash", EncodeRedeemTypehash(), "0x85a99879"},
		{"usePermitNonce", EncodeUsePermitNonce(), "0xea52e157"},
		{"maxAllowedSpokeCap", EncodeMaxAllowedSpokeCap(), "0xa0b3d9d8"},
	} {
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.data), tc.name)
	}
}

func TestTokenizationSpokeCalldata(t *testing.T) {
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	receiver := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	amount := big.NewInt(1_000_000)
	nonce, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	deadline := big.NewInt(1_800_000_000)
	sig, err := encoding.Hex.Decode("0x" + strings.Repeat("ab", 65))
	require.NoError(t, err)
	tail := "000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52" +
		"00000000000000000000000000000000000000000000000000000000000f4240" +
		"00000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485" +
		"0000000000000000000000000000000000000000000000050000000000000003" +
		"000000000000000000000000000000000000000000000000000000006b49d200" +
		"00000000000000000000000000000000000000000000000000000000000000c0" +
		"0000000000000000000000000000000000000000000000000000000000000041" + strings.Repeat("ab", 65) + strings.Repeat("00", 31)

	data, err := EncodeTokenizedDepositWithSig(NewTokenizedDepositIntent(user, amount, receiver, nonce, deadline), sig)
	require.NoError(t, err)
	require.Equal(t, "0x187da2bf"+tail, encoding.Hex.EncodePrefixed(data))
	data, err = EncodeTokenizedMintWithSig(NewTokenizedMintIntent(user, amount, receiver, nonce, deadline), sig)
	require.NoError(t, err)
	require.Equal(t, "0x6a2f1440"+tail, encoding.Hex.EncodePrefixed(data))
	data, err = EncodeTokenizedWithdrawWithSig(NewTokenizedWithdrawIntent(user, amount, receiver, nonce, deadline), sig)
	require.NoError(t, err)
	require.Equal(t, "0xab449ed0"+tail, encoding.Hex.EncodePrefixed(data))
	data, err = EncodeTokenizedRedeemWithSig(NewTokenizedRedeemIntent(user, amount, receiver, nonce, deadline), sig)
	require.NoError(t, err)
	require.Equal(t, "0x0028b104"+tail, encoding.Hex.EncodePrefixed(data))

	data, err = EncodeRenounceAllowance(user)
	require.NoError(t, err)
	require.Equal(t, "0xaf5f243b000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", encoding.Hex.EncodePrefixed(data))

	permit, err := types.NewSignatureFromHex("0x" + strings.Repeat("11", 32) + strings.Repeat("22", 32) + "01")
	require.NoError(t, err)
	data, err = EncodeDepositWithPermit(amount, receiver, deadline, permit)
	require.NoError(t, err)
	require.Equal(t, "0x50921b23"+
		"00000000000000000000000000000000000000000000000000000000000f4240"+
		"00000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485"+
		"000000000000000000000000000000000000000000000000000000006b49d200"+
		"000000000000000000000000000000000000000000000000000000000000001c"+
		strings.Repeat("11", 32)+strings.Repeat("22", 32), encoding.Hex.EncodePrefixed(data))

	_, err = EncodeDepositWithPermit(amount, receiver, deadline, nil)
	require.EqualError(t, err, "aavev4: encodeDepositWithPermit: signature is nil or empty")
	_, err = EncodeDepositWithPermit(big.NewInt(-1), receiver, deadline, permit)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev4: encodeDepositWithPermit: ")
	_, err = EncodeTokenizedDepositWithSig(nil, sig)
	require.EqualError(t, err, "aavev4: encodeTokenizedDepositWithSig: params are nil")
	_, err = EncodeTokenizedMintWithSig(nil, sig)
	require.EqualError(t, err, "aavev4: encodeTokenizedMintWithSig: params are nil")
	_, err = EncodeTokenizedWithdrawWithSig(nil, sig)
	require.EqualError(t, err, "aavev4: encodeTokenizedWithdrawWithSig: params are nil")
	_, err = EncodeTokenizedRedeemWithSig(nil, sig)
	require.EqualError(t, err, "aavev4: encodeTokenizedRedeemWithSig: params are nil")
	_, err = EncodeTokenizedRedeemWithSig(NewTokenizedRedeemIntent(user, big.NewInt(-1), receiver, nonce, deadline), sig)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev4: encodeTokenizedRedeemWithSig: ")
}

func TestTokenizationSpokeDecode(t *testing.T) {
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(990))
	require.NoError(t, err)

	for name, decode := range map[string]func([]byte) (*big.Int, error){
		"decodeTokenizationAssetID":      DecodeTokenizationAssetID,
		"decodePermitNonceNamespace":     DecodePermitNonceNamespace,
		"decodeDepositWithPermit":        DecodeDepositWithPermit,
		"decodeTokenizedDepositWithSig":  DecodeTokenizedDepositWithSig,
		"decodeTokenizedMintWithSig":     DecodeTokenizedMintWithSig,
		"decodeTokenizedWithdrawWithSig": DecodeTokenizedWithdrawWithSig,
		"decodeTokenizedRedeemWithSig":   DecodeTokenizedRedeemWithSig,
	} {
		out, err := decode(word)
		require.NoError(t, err, name)
		require.Zero(t, big.NewInt(990).Cmp(out), name)

		out, err = decode(word[:31])
		require.Nil(t, out, name)
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}

	huge, err := abi.Pack(abi.NewTypes(abi.Uint256), new(big.Int).Lsh(big.NewInt(1), 192))
	require.NoError(t, err)
	_, err = DecodePermitNonceNamespace(huge)
	require.ErrorContains(t, err, "aavev4: decodePermitNonceNamespace: ")

	hubWord, err := abi.Pack(abi.NewTypes(abi.Address), types.MustNewAddressFromHex("0xCca852Bc40e560adC3b1Cc58CA5b55638ce826c9"))
	require.NoError(t, err)
	hub, err := DecodeTokenizationHub(hubWord)
	require.NoError(t, err)
	require.Equal(t, "0xCca852Bc40e560adC3b1Cc58CA5b55638ce826c9", hub.String())
	hub, err = DecodeTokenizationHub(hubWord[:16])
	require.Nil(t, hub)
	require.ErrorContains(t, err, "aavev4: decodeTokenizationHub: ")
}
