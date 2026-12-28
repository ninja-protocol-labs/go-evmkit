package lido

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestWithdrawalQueueEncodersMatchCast(t *testing.T) {
	owner := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	wsteth := types.MustNewAddressFromHex("0x7f39C581F595B53c5cb19bD0b3f8dA6c935E2Ca0")
	r, ok := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	require.True(t, ok)
	s, ok := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
	require.True(t, ok)
	sig27, err := types.NewSignatureFromRSV(r, s, 0)
	require.NoError(t, err)
	sig28, err := types.NewSignatureFromRSV(r, s, 1)
	require.NoError(t, err)

	request, err := EncodeRequestWithdrawals([]*big.Int{big.NewInt(1000), big.NewInt(2000)}, owner)
	require.NoError(t, err)
	requestWstETH, err := EncodeRequestWithdrawalsWstETH([]*big.Int{big.NewInt(1000)}, zero)
	require.NoError(t, err)
	requestPermit, err := EncodeRequestWithdrawalsWithPermit([]*big.Int{big.NewInt(1000)}, owner, NewPermitInput(big.NewInt(1000), big.NewInt(1767225600), sig27))
	require.NoError(t, err)
	requestWstETHPermit, err := EncodeRequestWithdrawalsWstETHWithPermit([]*big.Int{big.NewInt(1000)}, owner, NewPermitInput(big.NewInt(1000), big.NewInt(1767225600), sig28))
	require.NoError(t, err)
	requests, err := EncodeGetWithdrawalRequests(owner)
	require.NoError(t, err)
	status, err := EncodeGetWithdrawalStatus([]*big.Int{big.NewInt(7), big.NewInt(9)})
	require.NoError(t, err)
	claimable, err := EncodeGetClaimableEther([]*big.Int{big.NewInt(7)}, []*big.Int{big.NewInt(3)})
	require.NoError(t, err)
	hints, err := EncodeFindCheckpointHints([]*big.Int{big.NewInt(7), big.NewInt(9)}, big.NewInt(1), big.NewInt(500))
	require.NoError(t, err)
	claim, err := EncodeClaimWithdrawal(big.NewInt(7))
	require.NoError(t, err)
	claims, err := EncodeClaimWithdrawals([]*big.Int{big.NewInt(7)}, []*big.Int{big.NewInt(3)})
	require.NoError(t, err)
	claimsTo, err := EncodeClaimWithdrawalsTo([]*big.Int{big.NewInt(7)}, []*big.Int{big.NewInt(3)}, wsteth)
	require.NoError(t, err)

	for _, tc := range []struct {
		got  []byte
		want string
	}{
		{request, "0xd66810420000000000000000000000000000000000000000000000000000000000000040000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000003e800000000000000000000000000000000000000000000000000000000000007d0"},
		{requestWstETH, "0x19aa625700000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000003e8"},
		{requestPermit, "0xacf41e4d00000000000000000000000000000000000000000000000000000000000000e0000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d5200000000000000000000000000000000000000000000000000000000000003e8000000000000000000000000000000000000000000000000000000006955b900000000000000000000000000000000000000000000000000000000000000001b11111111111111111111111111111111111111111111111111111111111111112222222222222222222222222222222222222222222222222222222222222222000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000003e8"},
		{requestWstETHPermit, "0x7951b76f00000000000000000000000000000000000000000000000000000000000000e0000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d5200000000000000000000000000000000000000000000000000000000000003e8000000000000000000000000000000000000000000000000000000006955b900000000000000000000000000000000000000000000000000000000000000001c11111111111111111111111111111111111111111111111111111111111111112222222222222222222222222222222222222222222222222222222222222222000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000003e8"},
		{requests, "0x7d031b65000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"},
		{status, "0xb8c4b85a0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000070000000000000000000000000000000000000000000000000000000000000009"},
		{claimable, "0xc97912d8000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000800000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000003"},
		{hints, "0x62abe3fa0000000000000000000000000000000000000000000000000000000000000060000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000001f4000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000070000000000000000000000000000000000000000000000000000000000000009"},
		{claim, "0xf84444360000000000000000000000000000000000000000000000000000000000000007"},
		{claims, "0xe3afe0a3000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000800000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000003"},
		{claimsTo, "0x5e7eead9000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000a00000000000000000000000007f39c581f595b53c5cb19bd0b3f8da6c935e2ca00000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000003"},
		{EncodeGetLastRequestID(), "0x19c2b4c3"},
		{EncodeGetLastFinalizedRequestID(), "0x4f069a13"},
		{EncodeGetLastCheckpointIndex(), "0x526eae3e"},
		{EncodeGetLockedEtherAmount(), "0xf6fa8a47"},
		{EncodeUnfinalizedRequestNumber(), "0xc2fc7aff"},
		{EncodeUnfinalizedStETH(), "0xd0fb84e8"},
		{EncodeBunkerModeSinceTimestamp(), "0x9b36be58"},
		{EncodeIsBunkerModeActive(), "0x2b95b781"},
		{EncodeIsPaused(), "0xb187bd26"},
		{EncodeMinStETHWithdrawalAmount(), "0x0d25a957"},
		{EncodeMaxStETHWithdrawalAmount(), "0xdb2296cd"},
		{EncodeSTETH(), "0xe00bfe50"},
		{EncodeWSTETH(), "0xd9fb643a"},
	} {
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got))
	}
}

func TestWithdrawalQueueEncodersRejectBadInput(t *testing.T) {
	owner := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)

	_, err := EncodeRequestWithdrawals([]*big.Int{tooBig}, owner)
	require.ErrorContains(t, err, "lido: encodeRequestWithdrawals: ")
	_, err = EncodeRequestWithdrawalsWstETH([]*big.Int{big.NewInt(-1)}, owner)
	require.ErrorContains(t, err, "lido: encodeRequestWithdrawalsWstETH: ")
	_, err = EncodeRequestWithdrawalsWithPermit([]*big.Int{big.NewInt(1)}, owner, nil)
	require.EqualError(t, err, "lido: encodeRequestWithdrawalsWithPermit: permit signature is nil or empty")
	_, err = EncodeRequestWithdrawalsWstETHWithPermit([]*big.Int{big.NewInt(1)}, owner, NewPermitInput(big.NewInt(1), big.NewInt(1), &types.Signature{}))
	require.EqualError(t, err, "lido: encodeRequestWithdrawalsWstETHWithPermit: permit signature is nil or empty")
	_, err = EncodeGetWithdrawalStatus([]*big.Int{tooBig})
	require.ErrorContains(t, err, "lido: encodeGetWithdrawalStatus: ")
	_, err = EncodeGetClaimableEther([]*big.Int{big.NewInt(1)}, []*big.Int{tooBig})
	require.ErrorContains(t, err, "lido: encodeGetClaimableEther: ")
	_, err = EncodeFindCheckpointHints([]*big.Int{big.NewInt(1)}, big.NewInt(-1), big.NewInt(1))
	require.ErrorContains(t, err, "lido: encodeFindCheckpointHints: ")
	_, err = EncodeClaimWithdrawal(tooBig)
	require.ErrorContains(t, err, "lido: encodeClaimWithdrawal: ")
	_, err = EncodeClaimWithdrawals([]*big.Int{tooBig}, []*big.Int{big.NewInt(1)})
	require.ErrorContains(t, err, "lido: encodeClaimWithdrawals: ")
	_, err = EncodeClaimWithdrawalsTo([]*big.Int{big.NewInt(1)}, []*big.Int{tooBig}, owner)
	require.ErrorContains(t, err, "lido: encodeClaimWithdrawalsTo: ")
}

func TestWithdrawalQueueIDListDecoders(t *testing.T) {
	packed, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Uint256)), []*big.Int{big.NewInt(145111), big.NewInt(145112)})
	require.NoError(t, err)
	empty, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Uint256)), []*big.Int{})
	require.NoError(t, err)

	for name, decode := range map[string]func([]byte) ([]*big.Int, error){
		"decodeRequestWithdrawals":    DecodeRequestWithdrawals,
		"decodeGetWithdrawalRequests": DecodeGetWithdrawalRequests,
		"decodeGetClaimableEther":     DecodeGetClaimableEther,
		"decodeFindCheckpointHints":   DecodeFindCheckpointHints,
	} {
		out, err := decode(packed)
		require.NoError(t, err, name)
		require.Len(t, out, 2, name)
		require.Equal(t, "145111", out[0].String(), name)
		require.Equal(t, "145112", out[1].String(), name)

		none, err := decode(empty)
		require.NoError(t, err, name)
		require.Empty(t, none, name)

		bad, err := decode([]byte{0x01})
		require.Nil(t, bad, name)
		require.ErrorContains(t, err, "lido: "+name+": ", name)
	}
}

func TestWithdrawalQueueScalarDecoders(t *testing.T) {
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(145110))
	require.NoError(t, err)
	yes, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	addr, err := abi.Pack(abi.NewTypes(abi.Address), steth)
	require.NoError(t, err)

	for name, decode := range map[string]func([]byte) (*big.Int, error){
		"decodeGetLastRequestId":          DecodeGetLastRequestID,
		"decodeGetLastFinalizedRequestId": DecodeGetLastFinalizedRequestID,
		"decodeGetLastCheckpointIndex":    DecodeGetLastCheckpointIndex,
		"decodeGetLockedEtherAmount":      DecodeGetLockedEtherAmount,
		"decodeUnfinalizedRequestNumber":  DecodeUnfinalizedRequestNumber,
		"decodeUnfinalizedStETH":          DecodeUnfinalizedStETH,
		"decodeBunkerModeSinceTimestamp":  DecodeBunkerModeSinceTimestamp,
		"decodeMinStETHWithdrawalAmount":  DecodeMinStETHWithdrawalAmount,
		"decodeMaxStETHWithdrawalAmount":  DecodeMaxStETHWithdrawalAmount,
	} {
		out, err := decode(word)
		require.NoError(t, err, name)
		require.Equal(t, "145110", out.String(), name)
		bad, err := decode(nil)
		require.Nil(t, bad, name)
		require.ErrorContains(t, err, "lido: "+name+": ", name)
	}

	for name, decode := range map[string]func([]byte) (bool, error){
		"decodeIsBunkerModeActive": DecodeIsBunkerModeActive,
		"decodeIsPaused":           DecodeIsPaused,
	} {
		out, err := decode(yes)
		require.NoError(t, err, name)
		require.True(t, out, name)
		_, err = decode(word)
		require.ErrorContains(t, err, "lido: "+name+": ", name)
	}

	for name, decode := range map[string]func([]byte) (*types.Address, error){
		"decodeSTETH":  DecodeSTETH,
		"decodeWSTETH": DecodeWSTETH,
	} {
		out, err := decode(addr)
		require.NoError(t, err, name)
		require.True(t, out.Equal(steth), name)
		bad, err := decode([]byte{0x01})
		require.Nil(t, bad, name)
		require.ErrorContains(t, err, "lido: "+name+": ", name)
	}
}

func TestDecodeGetWithdrawalStatus(t *testing.T) {
	owner := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	status := abi.Tuple(abi.Uint256, abi.Uint256, abi.Address, abi.Uint256, abi.Bool, abi.Bool)
	packed, err := abi.Pack(abi.NewTypes(abi.Slice(status)), []any{
		[]any{big.NewInt(100_000_000_000_000), big.NewInt(79_794_876_193_641), owner, big.NewInt(1767000000), false, false},
		[]any{big.NewInt(200), big.NewInt(159), owner, big.NewInt(1766000000), true, true},
	})
	require.NoError(t, err)

	statuses, err := DecodeGetWithdrawalStatus(packed)
	require.NoError(t, err)
	require.Len(t, statuses, 2)
	require.Equal(t, *NewWithdrawalRequestStatus(big.NewInt(100_000_000_000_000), big.NewInt(79_794_876_193_641), owner, big.NewInt(1767000000), false, false), statuses[0])
	require.Equal(t, *NewWithdrawalRequestStatus(big.NewInt(200), big.NewInt(159), owner, big.NewInt(1766000000), true, true), statuses[1])

	truncated, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(32), big.NewInt(1))
	require.NoError(t, err)
	for _, data := range [][]byte{nil, {0x01}, truncated} {
		out, err := DecodeGetWithdrawalStatus(data)
		require.Nil(t, out)
		require.ErrorContains(t, err, "lido: decodeGetWithdrawalStatus: ")
	}
}

func TestDecodeErrorMapsWithdrawalQueueErrors(t *testing.T) {
	owner := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	other := types.MustNewAddressFromHex("0xFe81b4a861cF4b58A44aEb42909eB9b080D5A8DB")

	for _, tc := range []struct {
		err  *abi.Error
		args []any
		want error
	}{
		{errResumedExpected, nil, ErrPaused},
		{errRequestAmountTooSmall, []any{big.NewInt(99)}, ErrRequestAmountTooSmall},
		{errRequestAmountTooLarge, []any{big.NewInt(1)}, ErrRequestAmountTooLarge},
		{errRequestIDsNotSorted, nil, ErrRequestIDsNotSorted},
		{errZeroRecipient, nil, ErrZeroRecipient},
		{errArraysLengthMismatch, []any{big.NewInt(2), big.NewInt(1)}, ErrArraysLengthMismatch},
		{errNotOwner, []any{owner, other}, ErrNotOwner},
		{errInvalidRequestID, []any{big.NewInt(0)}, ErrInvalidRequestID},
		{errInvalidRequestIDRange, []any{big.NewInt(0), big.NewInt(9)}, ErrInvalidRequestIDRange},
		{errRequestNotFoundOrNotFinalized, []any{big.NewInt(9)}, ErrRequestNotFoundOrNotFinalized},
		{errRequestAlreadyClaimed, []any{big.NewInt(9)}, ErrRequestAlreadyClaimed},
		{errInvalidHint, []any{big.NewInt(3)}, ErrInvalidHint},
		{errNotEnoughEther, nil, ErrNotEnoughEther},
		{errCantSendValueRecipientMayHaveReverted, nil, ErrRecipientMayHaveReverted},
		{errApprovalToOwner, nil, erc721.ErrInvalidOperator},
		{errApproveToCaller, nil, erc721.ErrInvalidOperator},
		{errNotOwnerOrApprovedForAll, []any{other}, erc721.ErrInvalidApprover},
		{errNotOwnerOrApproved, []any{other}, erc721.ErrInsufficientApproval},
		{errTransferFromIncorrectOwner, []any{other, owner}, erc721.ErrIncorrectOwner},
		{errTransferToZeroAddress, nil, erc721.ErrInvalidReceiver},
		{errTransferFromZeroAddress, nil, erc721.ErrInvalidSender},
		{errTransferToThemselves, nil, erc721.ErrInvalidReceiver},
		{errTransferToNonIERC721Receiver, []any{other}, erc721.ErrInvalidReceiver},
		{errInvalidOwnerAddress, []any{other}, erc721.ErrInvalidOwner},
	} {
		data, err := tc.err.Encode(tc.args...)
		require.NoError(t, err, tc.err.Name())
		mapped := DecodeError(data)
		require.ErrorIs(t, mapped, tc.want, tc.err.Name())
		require.NotErrorIs(t, mapped, ErrUnknown, tc.err.Name())
	}
	require.Len(t, withdrawalQueueErrors, 24)

	small, err := errRequestAmountTooSmall.Encode(big.NewInt(99))
	require.NoError(t, err)
	require.EqualError(t, DecodeError(small), "request amount too small: 0xb89b87c80000000000000000000000000000000000000000000000000000000000000063")
	require.ErrorIs(t, DecodeError([]byte{0x14, 0x37, 0x83, 0x98}), ErrPaused)
}
