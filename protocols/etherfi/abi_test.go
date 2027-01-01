package etherfi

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestEtherFiEncodersMatchCast(t *testing.T) {
	account := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	r, ok := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	require.True(t, ok)
	s, ok := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
	require.True(t, ok)
	sig27, err := types.NewSignatureFromRSV(r, s, 0)
	require.NoError(t, err)
	sig28, err := types.NewSignatureFromRSV(r, s, 1)
	require.NoError(t, err)

	depositWithReferral, err := EncodeDepositWithReferral(account)
	require.NoError(t, err)
	requestWithdraw, err := EncodeRequestWithdraw(account, big.NewInt(1000000000000000))
	require.NoError(t, err)
	requestWithdrawWithPermit, err := EncodeRequestWithdrawWithPermit(account, big.NewInt(1000), NewPermitInput(big.NewInt(1000), big.NewInt(1767225600), sig27))
	require.NoError(t, err)
	wrapWithPermit, err := EncodeWrapWithPermit(big.NewInt(1000), NewPermitInput(big.NewInt(1000), big.NewInt(1767225600), sig28))
	require.NoError(t, err)
	batchClaim, err := EncodeBatchClaimWithdraw([]*big.Int{big.NewInt(85700), big.NewInt(85701)})
	require.NoError(t, err)

	oneArg := map[string]func(*big.Int) ([]byte, error){
		"0x561bddf8": EncodeAmountForShare,
		"0x3a53acb0": EncodeSharesForAmount,
		"0x917266fa": EncodeSharesForWithdrawalAmount,
		"0xea598cb0": EncodeWrap,
		"0xde0e9a3e": EncodeUnwrap,
		"0x94626044": EncodeGetEETHByWeETH,
		"0xd044fe9b": EncodeGetWeETHByEETH,
		"0xb13acedd": EncodeClaimWithdraw,
		"0xc58343ef": EncodeGetRequest,
		"0x7d8ca242": EncodeGetClaimableAmount,
		"0x33727c4d": EncodeIsFinalized,
		"0xf577a500": EncodeIsValid,
	}
	for selector, encode := range oneArg {
		got, err := encode(big.NewInt(1000))
		require.NoError(t, err, selector)
		require.Equal(t, selector+"00000000000000000000000000000000000000000000000000000000000003e8", encoding.Hex.EncodePrefixed(got))
	}

	accountArg := map[string]func(*types.Address) ([]byte, error){
		"0x51199700": EncodeGetTotalEtherClaimOf,
		"0xce7c2ac2": EncodeShares,
	}
	for selector, encode := range accountArg {
		got, err := encode(account)
		require.NoError(t, err, selector)
		require.Equal(t, selector+"000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", encoding.Hex.EncodePrefixed(got))
	}

	for _, tc := range []struct {
		got  []byte
		want string
	}{
		{EncodeDeposit(), "0xd0e30db0"},
		{depositWithReferral, "0xf340fa01000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"},
		{requestWithdraw, "0x397a1b28000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d5200000000000000000000000000000000000000000000000000038d7ea4c68000"},
		{requestWithdrawWithPermit, "0x03dcfbdc000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d5200000000000000000000000000000000000000000000000000000000000003e800000000000000000000000000000000000000000000000000000000000003e8000000000000000000000000000000000000000000000000000000006955b900000000000000000000000000000000000000000000000000000000000000001b11111111111111111111111111111111111111111111111111111111111111112222222222222222222222222222222222222222222222222222222222222222"},
		{wrapWithPermit, "0x2c04709e00000000000000000000000000000000000000000000000000000000000003e800000000000000000000000000000000000000000000000000000000000003e8000000000000000000000000000000000000000000000000000000006955b900000000000000000000000000000000000000000000000000000000000000001c11111111111111111111111111111111111111111111111111111111111111112222222222222222222222222222222222222222222222222222222222222222"},
		{batchClaim, "0x24fccdcf000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000014ec40000000000000000000000000000000000000000000000000000000000014ec5"},
		{EncodeGetTotalPooledEther(), "0x37cfdaca"},
		{EncodeMinWithdrawAmount(), "0x457e1a49"},
		{EncodeMaxWithdrawAmount(), "0xf516440c"},
		{EncodePaused(), "0x5c975abb"},
		{EncodeEETH(), "0x0de371e2"},
		{EncodeWithdrawRequestNFT(), "0x71cb700f"},
		{EncodeGetRate(), "0x679aefce"},
		{EncodeLiquidityPool(), "0x665a11ca"},
		{EncodeTotalShares(), "0x3a98ef39"},
		{EncodeNextRequestID(), "0x6a84a985"},
		{EncodeLastFinalizedRequestID(), "0x667a739e"},
	} {
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got))
	}
}

func TestEtherFiEncodersRejectBadInput(t *testing.T) {
	account := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)

	_, err := EncodeWrap(tooBig)
	require.ErrorContains(t, err, "etherfi: encodeWrap: ")
	_, err = EncodeUnwrap(big.NewInt(-1))
	require.ErrorContains(t, err, "etherfi: encodeUnwrap: ")
	_, err = EncodeRequestWithdraw(account, nil)
	require.ErrorContains(t, err, "etherfi: encodeRequestWithdraw: ")
	_, err = EncodeBatchClaimWithdraw([]*big.Int{tooBig})
	require.ErrorContains(t, err, "etherfi: encodeBatchClaimWithdraw: ")
	_, err = EncodeRequestWithdrawWithPermit(account, big.NewInt(1), nil)
	require.EqualError(t, err, "etherfi: encodeRequestWithdrawWithPermit: permit signature is nil or empty")
	_, err = EncodeWrapWithPermit(big.NewInt(1), NewPermitInput(big.NewInt(1), big.NewInt(1), &types.Signature{}))
	require.EqualError(t, err, "etherfi: encodeWrapWithPermit: permit signature is nil or empty")
}

func TestEtherFiUintDecoders(t *testing.T) {
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1111870062630675160))
	require.NoError(t, err)

	for name, decode := range map[string]func([]byte) (*big.Int, error){
		"decodeDeposit":                   DecodeDeposit,
		"decodeRequestWithdraw":           DecodeRequestWithdraw,
		"decodeGetTotalPooledEther":       DecodeGetTotalPooledEther,
		"decodeAmountForShare":            DecodeAmountForShare,
		"decodeSharesForAmount":           DecodeSharesForAmount,
		"decodeSharesForWithdrawalAmount": DecodeSharesForWithdrawalAmount,
		"decodeGetTotalEtherClaimOf":      DecodeGetTotalEtherClaimOf,
		"decodeMinWithdrawAmount":         DecodeMinWithdrawAmount,
		"decodeMaxWithdrawAmount":         DecodeMaxWithdrawAmount,
		"decodeWrap":                      DecodeWrap,
		"decodeUnwrap":                    DecodeUnwrap,
		"decodeGetRate":                   DecodeGetRate,
		"decodeGetEETHByWeETH":            DecodeGetEETHByWeETH,
		"decodeGetWeETHByEETH":            DecodeGetWeETHByEETH,
		"decodeShares":                    DecodeShares,
		"decodeTotalShares":               DecodeTotalShares,
		"decodeGetClaimableAmount":        DecodeGetClaimableAmount,
	} {
		got, err := decode(word)
		require.NoError(t, err, name)
		require.Equal(t, "1111870062630675160", got.String(), name)

		_, err = decode(word[:31])
		require.ErrorContains(t, err, "etherfi: "+name+": ", name)
	}
}

func TestEtherFiRequestIDDecoders(t *testing.T) {
	word, err := abi.Pack(abi.NewTypes(abi.Uint32), uint32(85700))
	require.NoError(t, err)
	wide, err := abi.Pack(abi.NewTypes(abi.Uint256), new(big.Int).Lsh(big.NewInt(1), 32))
	require.NoError(t, err)

	for name, decode := range map[string]func([]byte) (*big.Int, error){
		"decodeNextRequestID":          DecodeNextRequestID,
		"decodeLastFinalizedRequestID": DecodeLastFinalizedRequestID,
	} {
		got, err := decode(word)
		require.NoError(t, err, name)
		require.Equal(t, "85700", got.String(), name)

		_, err = decode(wide)
		require.ErrorContains(t, err, "etherfi: "+name+": ", name)
	}
}

func TestEtherFiBoolAndAddressDecoders(t *testing.T) {
	yes, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	dirty := make([]byte, 32)
	dirty[31] = 2

	for name, decode := range map[string]func([]byte) (bool, error){
		"decodePaused":      DecodePaused,
		"decodeIsFinalized": DecodeIsFinalized,
		"decodeIsValid":     DecodeIsValid,
	} {
		got, err := decode(yes)
		require.NoError(t, err, name)
		require.True(t, got, name)

		_, err = decode(dirty)
		require.ErrorContains(t, err, "etherfi: "+name+": ", name)
	}

	pool := types.MustNewAddressFromHex("0x308861A430be4cce5502d0A12724771Fc6DaF216")
	word, err := abi.Pack(abi.NewTypes(abi.Address), pool)
	require.NoError(t, err)

	for name, decode := range map[string]func([]byte) (*types.Address, error){
		"decodeEETH":               DecodeEETH,
		"decodeWithdrawRequestNFT": DecodeWithdrawRequestNFT,
		"decodeLiquidityPool":      DecodeLiquidityPool,
	} {
		got, err := decode(word)
		require.NoError(t, err, name)
		require.Equal(t, pool, got, name)

		_, err = decode(word[:31])
		require.ErrorContains(t, err, "etherfi: "+name+": ", name)
	}
}

func TestDecodeGetRequest(t *testing.T) {
	data, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000002fc4e113cf3c35671000000000000000000000000000000000000000000000002af67a8c8696d605200000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)

	got, err := DecodeGetRequest(data)
	require.NoError(t, err)
	require.Equal(t, "55073975846645749361", got.AmountOfEETH.String())
	require.Equal(t, "49532744605373390930", got.ShareOfEETH.String())
	require.True(t, got.IsValid)
	require.Equal(t, uint32(0), got.FeeGwei)

	_, err = DecodeGetRequest(data[:96])
	require.ErrorContains(t, err, "etherfi: decodeGetRequest: ")
}

func TestDecodeErrorMapsCustomErrors(t *testing.T) {
	for _, tc := range []struct {
		data string
		want error
	}{
		{"0xab35696f", ErrPaused},
		{"0xf09e3afd0000000000000000000000000000000000000000000000000000000069000000", ErrPaused},
		{"0x73dbe986000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52", ErrBlacklisted},
		{"0x2c5211c6", ErrInvalidAmount},
		{"0x9abc7491", ErrInvalidWithdrawalAmount},
		{"0xd399e3e5", ErrRequestNotFinalized},
		{"0x4b13b31e", ErrRequestNotFound},
		{"0x1f2a2005", ErrZeroAmount},
		{"0x8d6f21e1", erc20.ErrInsufficientAllowance},
	} {
		data, err := encoding.Hex.Decode(tc.data)
		require.NoError(t, err)
		err = DecodeError(data)
		require.ErrorIs(t, err, tc.want, tc.data)
		require.EqualError(t, err, tc.want.Error()+": "+tc.data)
	}

	for abiErr, want := range map[*abi.Error]error{
		errContractPaused:                 ErrPaused,
		errContractPausedUntil:            ErrPaused,
		errBlacklistedUser:                ErrBlacklisted,
		errInvalidUser:                    ErrZeroAddress,
		errAddressZero:                    ErrZeroAddress,
		errZeroAddress:                    ErrZeroAddress,
		errZeroAmount:                     ErrZeroAmount,
		errIncorrectCaller:                ErrIncorrectCaller,
		errInvalidAmount:                  ErrInvalidAmount,
		errInvalidWithdrawalAmount:        ErrInvalidWithdrawalAmount,
		errInvalidShareAmount:             ErrInvalidShareAmount,
		errInsufficientLiquidity:          ErrInsufficientLiquidity,
		errSendFail:                       ErrSendFailed,
		errEthTransferFailed:              ErrSendFailed,
		errEETHRateDeflation:              ErrRateDeflation,
		errWeETHUnderbacked:               ErrUnderbacked,
		errRequestNotFound:                ErrRequestNotFound,
		errRequestNotValid:                ErrRequestNotValid,
		errRequestNotFinalized:            ErrRequestNotFinalized,
		errInsufficientEscrow:             ErrInsufficientEscrow,
		errBurnAmountExceedsBalance:       erc20.ErrInsufficientBalance,
		errTransferAmountExceedsBalance:   erc20.ErrInsufficientBalance,
		errAllowanceBelowZero:             erc20.ErrInsufficientAllowance,
		errTransferAmountExceedsAllowance: erc20.ErrInsufficientAllowance,
		errExpiredDeadline:                erc2612.ErrExpiredSignature,
		errInvalidSignature:               erc2612.ErrInvalidSigner,
	} {
		sel := abiErr.Selector()
		require.ErrorIs(t, DecodeError(sel[:]), want, abiErr.Name())
	}
	require.Len(t, customErrors, 26)
}

func TestDecodeErrorMapsRevertReasons(t *testing.T) {
	for _, tc := range []struct {
		reason string
		want   error
	}{
		{"ERC20: transfer amount exceeds balance", erc20.ErrInsufficientBalance},
		{"ERC20: burn amount exceeds balance", erc20.ErrInsufficientBalance},
		{"ERC20: insufficient allowance", erc20.ErrInsufficientAllowance},
		{"ERC20: decreased allowance below zero", erc20.ErrInsufficientAllowance},
		{"ERC20: transfer from the zero address", erc20.ErrInvalidSender},
		{"ERC20: burn from the zero address", erc20.ErrInvalidSender},
		{"ERC20: transfer to the zero address", erc20.ErrInvalidReceiver},
		{"ERC20: mint to the zero address", erc20.ErrInvalidReceiver},
		{"ERC20: approve from the zero address", erc20.ErrInvalidApprover},
		{"ERC20: approve to the zero address", erc20.ErrInvalidSpender},
		{"ERC20Permit: expired deadline", erc2612.ErrExpiredSignature},
		{"ERC20Permit: invalid signature", erc2612.ErrInvalidSigner},
		{"ERC721: address zero is not a valid owner", erc721.ErrInvalidOwner},
		{"ERC721: invalid token ID", erc721.ErrNonexistentToken},
		{"ERC721: approval to current owner", erc721.ErrInvalidOperator},
		{"ERC721: approve to caller", erc721.ErrInvalidOperator},
		{"ERC721: approve caller is not token owner or approved for all", erc721.ErrInvalidApprover},
		{"ERC721: caller is not token owner or approved", erc721.ErrInsufficientApproval},
		{"ERC721: transfer from incorrect owner", erc721.ErrIncorrectOwner},
		{"ERC721: transfer to the zero address", erc721.ErrInvalidReceiver},
		{"ERC721: transfer to non ERC721Receiver implementer", erc721.ErrInvalidReceiver},
		{"ERC721: mint to the zero address", erc721.ErrInvalidReceiver},
	} {
		packed, err := abi.Pack(abi.NewTypes(abi.String), tc.reason)
		require.NoError(t, err)
		err = DecodeError(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...))
		require.ErrorIs(t, err, tc.want, tc.reason)
		require.Equal(t, tc.want, err, tc.reason)
	}
}

func TestDecodeErrorFallsBackToUnknown(t *testing.T) {
	packed, err := abi.Pack(abi.NewTypes(abi.String), "ReentrancyGuard: reentrant call")
	require.NoError(t, err)

	err = DecodeError(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...))
	require.ErrorIs(t, err, ErrUnknown)
	require.EqualError(t, err, "unknown revert: ReentrancyGuard: reentrant call")

	err = DecodeError([]byte{0xde, 0xad, 0xbe, 0xef})
	require.ErrorIs(t, err, ErrUnknown)
	require.EqualError(t, err, "unknown revert: 0xdeadbeef")

	err = DecodeError(nil)
	require.ErrorIs(t, err, ErrUnknown)
}

func TestMapRevertError(t *testing.T) {
	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x2c5211c6"`)}
	mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", revert))
	require.ErrorIs(t, mapped, ErrInvalidAmount)
	require.ErrorIs(t, mapped, revert)

	empty := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x"`)}
	mapped = MapRevertError(empty)
	require.ErrorIs(t, mapped, empty)
	require.NotErrorIs(t, mapped, ErrUnknown)

	dial := errors.New("dial tcp: connection refused")
	require.Equal(t, dial, MapRevertError(dial))

	require.NoError(t, MapRevertError(nil))
	var nilRPC *rpc.ResponseError
	require.NoError(t, MapRevertError(nilRPC))
}
