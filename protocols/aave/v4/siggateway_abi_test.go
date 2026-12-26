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

func TestSignatureGatewayFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"supplyWithSigFn", supplyWithSigFn, "0xb4f16941"},
		{"withdrawWithSigFn", withdrawWithSigFn, "0x927bce5b"},
		{"borrowWithSigFn", borrowWithSigFn, "0x02bb911f"},
		{"repayWithSigFn", repayWithSigFn, "0x0078e2f1"},
		{"setUsingAsCollateralWithSigFn", setUsingAsCollateralWithSigFn, "0x727c059c"},
		{"updateUserRiskPremiumWithSigFn", updateUserRiskPremiumWithSigFn, "0x5834dfb4"},
		{"updateUserDynamicConfigWithSigFn", updateUserDynamicConfigWithSigFn, "0x53b0c9d6"},
		{"supplyTypehashFn", supplyTypehashFn, "0x0bf9c2d6"},
		{"withdrawTypehashFn", withdrawTypehashFn, "0x76c5d758"},
		{"borrowTypehashFn", borrowTypehashFn, "0x98c8ccb8"},
		{"repayTypehashFn", repayTypehashFn, "0xd4afeb4c"},
		{"setUsingAsCollateralTypehashFn", setUsingAsCollateralTypehashFn, "0x39190b35"},
		{"updateUserRiskPremiumTypehashFn", updateUserRiskPremiumTypehashFn, "0xbe9c7c1f"},
		{"updateUserDynamicConfigTypehashFn", updateUserDynamicConfigTypehashFn, "0x7ae9f6a3"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestSignatureGatewayTypehashCalldata(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
		want string
	}{
		{"supplyTypehash", EncodeSupplyTypehash(), "0x0bf9c2d6"},
		{"withdrawTypehash", EncodeWithdrawTypehash(), "0x76c5d758"},
		{"borrowTypehash", EncodeBorrowTypehash(), "0x98c8ccb8"},
		{"repayTypehash", EncodeRepayTypehash(), "0xd4afeb4c"},
		{"setUsingAsCollateralTypehash", EncodeSetUsingAsCollateralTypehash(), "0x39190b35"},
		{"updateUserRiskPremiumTypehash", EncodeUpdateUserRiskPremiumTypehash(), "0xbe9c7c1f"},
		{"updateUserDynamicConfigTypehash", EncodeUpdateUserDynamicConfigTypehash(), "0x7ae9f6a3"},
	} {
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.data), tc.name)
	}
}

func TestSignatureGatewayWithSigCalldata(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	id := big.NewInt(7)
	amount := big.NewInt(1_000_000)
	nonce, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	deadline := big.NewInt(1_800_000_000)
	sig, err := encoding.Hex.Decode("0x" + strings.Repeat("ab", 65))
	require.NoError(t, err)
	spokeWord := "00000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485"
	idWord := "0000000000000000000000000000000000000000000000000000000000000007"
	amountWord := "00000000000000000000000000000000000000000000000000000000000f4240"
	userWord := "000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"
	nonceWord := "0000000000000000000000000000000000000000000000050000000000000003"
	deadlineWord := "000000000000000000000000000000000000000000000000000000006b49d200"
	sigTail := "0000000000000000000000000000000000000000000000000000000000000041" + strings.Repeat("ab", 65) + strings.Repeat("00", 31)
	amountTail := spokeWord + idWord + amountWord + userWord + nonceWord + deadlineWord + "00000000000000000000000000000000000000000000000000000000000000e0" + sigTail

	for _, tc := range []struct {
		name   string
		encode func() ([]byte, error)
		want   string
	}{
		{"supplyWithSig", func() ([]byte, error) {
			return EncodeSupplyWithSig(NewSupplyIntent(spoke, id, amount, user, nonce, deadline), sig)
		}, "0xb4f16941" + amountTail},
		{"withdrawWithSig", func() ([]byte, error) {
			return EncodeWithdrawWithSig(NewWithdrawIntent(spoke, id, amount, user, nonce, deadline), sig)
		}, "0x927bce5b" + amountTail},
		{"borrowWithSig", func() ([]byte, error) {
			return EncodeBorrowWithSig(NewBorrowIntent(spoke, id, amount, user, nonce, deadline), sig)
		}, "0x02bb911f" + amountTail},
		{"repayWithSig", func() ([]byte, error) {
			return EncodeRepayWithSig(NewRepayIntent(spoke, id, amount, user, nonce, deadline), sig)
		}, "0x0078e2f1" + amountTail},
		{"setUsingAsCollateralWithSig", func() ([]byte, error) {
			return EncodeSetUsingAsCollateralWithSig(NewSetUsingAsCollateralIntent(spoke, id, true, user, nonce, deadline), sig)
		}, "0x727c059c" + spokeWord + idWord + "0000000000000000000000000000000000000000000000000000000000000001" + userWord + nonceWord + deadlineWord + "00000000000000000000000000000000000000000000000000000000000000e0" + sigTail},
		{"updateUserRiskPremiumWithSig", func() ([]byte, error) {
			return EncodeUpdateUserRiskPremiumWithSig(NewUpdateUserRiskPremiumIntent(spoke, user, nonce, deadline), sig)
		}, "0x5834dfb4" + spokeWord + userWord + nonceWord + deadlineWord + "00000000000000000000000000000000000000000000000000000000000000a0" + sigTail},
		{"updateUserDynamicConfigWithSig", func() ([]byte, error) {
			return EncodeUpdateUserDynamicConfigWithSig(NewUpdateUserDynamicConfigIntent(spoke, user, nonce, deadline), sig)
		}, "0x53b0c9d6" + spokeWord + userWord + nonceWord + deadlineWord + "00000000000000000000000000000000000000000000000000000000000000a0" + sigTail},
	} {
		data, err := tc.encode()
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(data), tc.name)
	}

	for name, encode := range map[string]func() ([]byte, error){
		"supplyWithSig":   func() ([]byte, error) { return EncodeSupplyWithSig(nil, sig) },
		"withdrawWithSig": func() ([]byte, error) { return EncodeWithdrawWithSig(nil, sig) },
		"borrowWithSig":   func() ([]byte, error) { return EncodeBorrowWithSig(nil, sig) },
		"repayWithSig":    func() ([]byte, error) { return EncodeRepayWithSig(nil, sig) },
		"setUsingAsCollateralWithSig": func() ([]byte, error) {
			return EncodeSetUsingAsCollateralWithSig(nil, sig)
		},
		"updateUserRiskPremiumWithSig": func() ([]byte, error) {
			return EncodeUpdateUserRiskPremiumWithSig(nil, sig)
		},
		"updateUserDynamicConfigWithSig": func() ([]byte, error) {
			return EncodeUpdateUserDynamicConfigWithSig(nil, sig)
		},
	} {
		_, err := encode()
		require.EqualError(t, err, "aavev4: encode"+strings.ToUpper(name[:1])+name[1:]+": params are nil", name)
	}

	_, err = EncodeSupplyWithSig(NewSupplyIntent(spoke, id, big.NewInt(-1), user, nonce, deadline), sig)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev4: encodeSupplyWithSig: ")
}

func TestSignatureGatewayDecodeActionResults(t *testing.T) {
	pair, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(990), big.NewInt(1_000))
	require.NoError(t, err)

	for name, decode := range map[string]func([]byte) (*ActionResult, error){
		"decodeSupplyWithSig":   DecodeSupplyWithSig,
		"decodeWithdrawWithSig": DecodeWithdrawWithSig,
		"decodeBorrowWithSig":   DecodeBorrowWithSig,
		"decodeRepayWithSig":    DecodeRepayWithSig,
	} {
		out, err := decode(pair)
		require.NoError(t, err, name)
		require.Equal(t, NewActionResult(big.NewInt(990), big.NewInt(1_000)), out, name)

		out, err = decode(pair[:32])
		require.Nil(t, out, name)
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}
}
