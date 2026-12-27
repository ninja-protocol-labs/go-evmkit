package erc4626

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

func TestSelectorsMatchIERC4626(t *testing.T) {
	for _, tc := range []struct {
		fn        *abi.Function
		signature string
		selector  string
	}{
		{assetFn, "asset()", "0x38d52e0f"},
		{totalAssetsFn, "totalAssets()", "0x01e1d114"},
		{convertToSharesFn, "convertToShares(uint256)", "0xc6e6f592"},
		{convertToAssetsFn, "convertToAssets(uint256)", "0x07a2d13a"},
		{maxDepositFn, "maxDeposit(address)", "0x402d267d"},
		{previewDepositFn, "previewDeposit(uint256)", "0xef8b30f7"},
		{depositFn, "deposit(uint256,address)", "0x6e553f65"},
		{maxMintFn, "maxMint(address)", "0xc63d75b6"},
		{previewMintFn, "previewMint(uint256)", "0xb3d7f6b9"},
		{mintFn, "mint(uint256,address)", "0x94bf804d"},
		{maxWithdrawFn, "maxWithdraw(address)", "0xce96cb77"},
		{previewWithdrawFn, "previewWithdraw(uint256)", "0x0a28a477"},
		{withdrawFn, "withdraw(uint256,address,address)", "0xb460af94"},
		{maxRedeemFn, "maxRedeem(address)", "0xd905777e"},
		{previewRedeemFn, "previewRedeem(uint256)", "0x4cdad506"},
		{redeemFn, "redeem(uint256,address,address)", "0xba087652"},
	} {
		require.Equal(t, tc.signature, tc.fn.Signature())
		require.Equal(t, tc.selector, encoding.Hex.EncodePrefixed(tc.fn.SelectorBytes()))
		require.Equal(t, core.Keccak256([]byte(tc.signature)).Bytes()[:4], tc.fn.SelectorBytes())
	}
}

func TestErrorSelectorsMatchOpenZeppelin(t *testing.T) {
	for _, tc := range []struct {
		e         *abi.Error
		signature string
		selector  string
	}{
		{errExceededMaxDeposit, "ERC4626ExceededMaxDeposit(address,uint256,uint256)", "0x79012fb2"},
		{errExceededMaxMint, "ERC4626ExceededMaxMint(address,uint256,uint256)", "0x284ff667"},
		{errExceededMaxWithdraw, "ERC4626ExceededMaxWithdraw(address,uint256,uint256)", "0xfe9cceec"},
		{errExceededMaxRedeem, "ERC4626ExceededMaxRedeem(address,uint256,uint256)", "0xb94abeec"},
		{errSafeERC20FailedOperation, "SafeERC20FailedOperation(address)", "0x5274afe7"},
	} {
		sel := tc.e.Selector()
		require.Equal(t, tc.selector, encoding.Hex.EncodePrefixed(sel[:]), tc.signature)
		require.Equal(t, core.Keccak256([]byte(tc.signature)).Bytes()[:4], sel[:], tc.signature)
	}
}

func TestEventTopicsMatchIERC4626(t *testing.T) {
	require.Equal(t, "0xdcbc1c05240f31ff3ad067ef1ee35ce4997762752e3a095284754544f4c709d7", core.Keccak256([]byte("Deposit(address,address,uint256,uint256)")).String())
	require.True(t, depositEvent.Matches(abi.Topic(core.Keccak256([]byte("Deposit(address,address,uint256,uint256)")).Bytes())))
	require.Equal(t, 3, depositEvent.TopicCount())
	require.Equal(t, "0xfbde797d201c681b91056529119e0b02407c7bb96a4a2c75c01fc9667232c8db", core.Keccak256([]byte("Withdraw(address,address,address,uint256,uint256)")).String())
	require.True(t, withdrawEvent.Matches(abi.Topic(core.Keccak256([]byte("Withdraw(address,address,address,uint256,uint256)")).Bytes())))
	require.Equal(t, 4, withdrawEvent.TopicCount())
}

func TestEncodeCallsMatchCast(t *testing.T) {
	receiver := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	amount := big.NewInt(1_000_000)

	deposit, err := EncodeDeposit(amount, receiver)
	require.NoError(t, err)
	require.Equal(t, "0x6e553f6500000000000000000000000000000000000000000000000000000000000f4240000000000000000000000000ba12222222228d8ba445958a75a0704d566bf2c8", encoding.Hex.EncodePrefixed(deposit))

	withdraw, err := EncodeWithdraw(amount, receiver, owner)
	require.NoError(t, err)
	require.Equal(t, "0xb460af9400000000000000000000000000000000000000000000000000000000000f4240000000000000000000000000ba12222222228d8ba445958a75a0704d566bf2c80000000000000000000000006667c8dc9fbfec411e7c1ee2b24de960149f930f", encoding.Hex.EncodePrefixed(withdraw))

	require.Equal(t, "0x38d52e0f", encoding.Hex.EncodePrefixed(EncodeAsset()))
	require.Equal(t, "0x01e1d114", encoding.Hex.EncodePrefixed(EncodeTotalAssets()))
}

func TestEncodeCallsRoundTrip(t *testing.T) {
	receiver := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	amount := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	for _, tc := range []struct {
		name   string
		fn     *abi.Function
		encode func() ([]byte, error)
		want   []any
	}{
		{
			"convertToShares",
			convertToSharesFn,
			func() ([]byte, error) {
				return EncodeConvertToShares(amount)
			},
			[]any{amount},
		},
		{
			"convertToAssets",
			convertToAssetsFn,
			func() ([]byte, error) {
				return EncodeConvertToAssets(amount)
			},
			[]any{amount},
		},
		{
			"maxDeposit",
			maxDepositFn,
			func() ([]byte, error) {
				return EncodeMaxDeposit(receiver)
			},
			[]any{receiver},
		},
		{
			"previewDeposit",
			previewDepositFn,
			func() ([]byte, error) {
				return EncodePreviewDeposit(amount)
			},
			[]any{amount},
		},
		{
			"deposit",
			depositFn,
			func() ([]byte, error) {
				return EncodeDeposit(amount, receiver)
			},
			[]any{amount, receiver},
		},
		{
			"maxMint",
			maxMintFn,
			func() ([]byte, error) {
				return EncodeMaxMint(receiver)
			},
			[]any{receiver},
		},
		{
			"previewMint",
			previewMintFn,
			func() ([]byte, error) {
				return EncodePreviewMint(amount)
			},
			[]any{amount},
		},
		{
			"mint",
			mintFn,
			func() ([]byte, error) {
				return EncodeMint(amount, receiver)
			},
			[]any{amount, receiver},
		},
		{
			"maxWithdraw",
			maxWithdrawFn,
			func() ([]byte, error) {
				return EncodeMaxWithdraw(owner)
			},
			[]any{owner},
		},
		{
			"previewWithdraw",
			previewWithdrawFn,
			func() ([]byte, error) {
				return EncodePreviewWithdraw(amount)
			},
			[]any{amount},
		},
		{
			"withdraw",
			withdrawFn,
			func() ([]byte, error) {
				return EncodeWithdraw(amount, receiver, owner)
			},
			[]any{amount, receiver, owner},
		},
		{
			"maxRedeem",
			maxRedeemFn,
			func() ([]byte, error) {
				return EncodeMaxRedeem(owner)
			},
			[]any{owner},
		},
		{
			"previewRedeem",
			previewRedeemFn,
			func() ([]byte, error) {
				return EncodePreviewRedeem(amount)
			},
			[]any{amount},
		},
		{
			"redeem",
			redeemFn,
			func() ([]byte, error) {
				return EncodeRedeem(amount, receiver, owner)
			},
			[]any{amount, receiver, owner},
		},
	} {
		data, err := tc.encode()
		require.NoError(t, err, tc.name)
		got, err := tc.fn.DecodeCall(data)
		require.NoError(t, err, tc.name)
		require.Equal(t, fmt.Sprint(tc.want), fmt.Sprint(got), tc.name)
	}
}

func TestEncodeRejectsOutOfRangeAmounts(t *testing.T) {
	receiver := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)

	_, err := EncodeDeposit(tooBig, receiver)
	require.ErrorContains(t, err, "erc4626: encodeDeposit: ")
	_, err = EncodeMint(big.NewInt(-1), receiver)
	require.ErrorContains(t, err, "erc4626: encodeMint: ")
	_, err = EncodeWithdraw(tooBig, receiver, receiver)
	require.ErrorContains(t, err, "erc4626: encodeWithdraw: ")
	_, err = EncodeRedeem(tooBig, receiver, receiver)
	require.ErrorContains(t, err, "erc4626: encodeRedeem: ")
	_, err = EncodeConvertToShares(tooBig)
	require.ErrorContains(t, err, "erc4626: encodeConvertToShares: ")
	_, err = EncodeMaxDeposit(nil)
	require.ErrorContains(t, err, "erc4626: encodeMaxDeposit: ")
}

func TestDecodeAmounts(t *testing.T) {
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(16_573))
	require.NoError(t, err)
	for name, decode := range map[string]func([]byte) (*big.Int, error){
		"totalAssets":     DecodeTotalAssets,
		"convertToShares": DecodeConvertToShares,
		"convertToAssets": DecodeConvertToAssets,
		"maxDeposit":      DecodeMaxDeposit,
		"previewDeposit":  DecodePreviewDeposit,
		"deposit":         DecodeDeposit,
		"maxMint":         DecodeMaxMint,
		"previewMint":     DecodePreviewMint,
		"mint":            DecodeMint,
		"maxWithdraw":     DecodeMaxWithdraw,
		"previewWithdraw": DecodePreviewWithdraw,
		"withdraw":        DecodeWithdraw,
		"maxRedeem":       DecodeMaxRedeem,
		"previewRedeem":   DecodePreviewRedeem,
		"redeem":          DecodeRedeem,
	} {
		got, err := decode(word)
		require.NoError(t, err, name)
		require.Equal(t, "16573", got.String(), name)

		_, err = decode(nil)
		require.ErrorContains(t, err, "erc4626: decode", name)
		_, err = decode(word[:31])
		require.Error(t, err, name)
	}
}

func TestDecodeAsset(t *testing.T) {
	word, err := abi.Pack(abi.NewTypes(abi.Address), types.MustNewAddressFromHex("0x6B175474E89094C44Da98b954EedeAC495271d0F"))
	require.NoError(t, err)
	got, err := DecodeAsset(word)
	require.NoError(t, err)
	require.True(t, got.Equal(types.MustNewAddressFromHex("0x6B175474E89094C44Da98b954EedeAC495271d0F")))

	dirty := append([]byte{}, word...)
	dirty[0] = 0x01
	_, err = DecodeAsset(dirty)
	require.ErrorContains(t, err, "erc4626: decodeAsset: ")
	_, err = DecodeAsset(nil)
	require.ErrorContains(t, err, "erc4626: decodeAsset: ")
}

func TestMapRevertErrorMapsVaultErrors(t *testing.T) {
	receiver := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	for _, tc := range []struct {
		name string
		e    *abi.Error
		args []any
		want error
	}{
		{"maxDeposit", errExceededMaxDeposit, []any{receiver, big.NewInt(2), big.NewInt(1)}, ErrExceededMaxDeposit},
		{"maxMint", errExceededMaxMint, []any{receiver, big.NewInt(2), big.NewInt(1)}, ErrExceededMaxMint},
		{"maxWithdraw", errExceededMaxWithdraw, []any{receiver, big.NewInt(2), big.NewInt(1)}, ErrExceededMaxWithdraw},
		{"maxRedeem", errExceededMaxRedeem, []any{receiver, big.NewInt(2), big.NewInt(1)}, ErrExceededMaxRedeem},
		{"safeERC20", errSafeERC20FailedOperation, []any{receiver}, ErrAssetTransferFailed},
	} {
		args, err := abi.Pack(tc.e.Inputs(), tc.args...)
		require.NoError(t, err, tc.name)
		sel := tc.e.Selector()
		revert := append(append([]byte{}, sel[:]...), args...)
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(revert) + `"`)}

		mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", rpcErr))
		require.ErrorIs(t, mapped, tc.want, tc.name)
		var got *rpc.ResponseError
		require.True(t, errors.As(mapped, &got), tc.name)
		require.NotErrorIs(t, mapped, ErrUnknown, tc.name)
	}
}

func TestMapRevertErrorDefersToERC20(t *testing.T) {
	spender := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	allowance := abi.NewError("ERC20InsufficientAllowance", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256))
	args, err := abi.Pack(allowance.Inputs(), spender, big.NewInt(0), big.NewInt(1))
	require.NoError(t, err)
	sel := allowance.Selector()
	revert := append(append([]byte{}, sel[:]...), args...)
	rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(revert) + `"`)}

	mapped := MapRevertError(rpcErr)
	require.ErrorIs(t, mapped, erc20.ErrInsufficientAllowance)
	require.NotErrorIs(t, mapped, ErrUnknown)

	unknown := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}
	mapped = MapRevertError(unknown)
	require.ErrorIs(t, mapped, ErrUnknown)
	require.NotErrorIs(t, mapped, erc20.ErrUnknown)
}

func TestMapRevertErrorPassesThroughNilAndUndecodable(t *testing.T) {
	require.NoError(t, MapRevertError(nil))
	var nilRPC *rpc.ResponseError
	require.NoError(t, MapRevertError(nilRPC))

	plain := errors.New("dial tcp: refused")
	require.Same(t, plain, MapRevertError(plain))

	for _, data := range []string{``, `42`, `"0xzz"`, `"0x0102"`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		mapped := MapRevertError(rpcErr)
		require.NotErrorIs(t, mapped, ErrUnknown, data)
		var got *rpc.ResponseError
		require.True(t, errors.As(mapped, &got), data)
	}
}
