package erc7540

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectors(t *testing.T) {
	for _, tc := range []struct {
		fn   *abi.Function
		want string
	}{
		{requestDepositFn, "0x85b77f45"},
		{pendingDepositRequestFn, "0x26c6f96c"},
		{claimableDepositRequestFn, "0x995ea21a"},
		{depositWithControllerFn, "0x2e2d2984"},
		{mintWithControllerFn, "0xda39b3e7"},
		{requestRedeemFn, "0x7d41c86e"},
		{pendingRedeemRequestFn, "0xf5a23d8d"},
		{claimableRedeemRequestFn, "0xeaed1d07"},
		{setOperatorFn, "0x558a7297"},
		{isOperatorFn, "0xb6363cf2"},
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
		{depositRequestEvent, "0xbb58420bb8ce44e11b84e214cc0de10ce5e7c24d0355b2815c3d758b514cae72", 4},
		{redeemRequestEvent, "0x1fdc681a13d8c5da54e301c7ce6542dcde4581e4725043fdab2db12ddc574506", 4},
		{operatorSetEvent, "0xceb576d9f15e4e200fdb5096d64d5dfd667e16def20c1eefd14256d8e3faa267", 3},
	} {
		topic0, ok := tc.event.Topic0()
		require.True(t, ok)
		require.Equal(t, tc.topic, topic0.String())
		require.Equal(t, tc.topics, tc.event.TopicCount())
	}
}

func TestInterfaceIDs(t *testing.T) {
	require.Equal(t, OperatorInterfaceID, erc165.NewInterfaceID(isOperatorFn.Selector(), setOperatorFn.Selector()))
	require.Equal(t, DepositInterfaceID, erc165.NewInterfaceID(requestDepositFn.Selector(), pendingDepositRequestFn.Selector(), claimableDepositRequestFn.Selector(), depositWithControllerFn.Selector(), mintWithControllerFn.Selector()))
	require.Equal(t, RedeemInterfaceID, erc165.NewInterfaceID(requestRedeemFn.Selector(), pendingRedeemRequestFn.Selector(), claimableRedeemRequestFn.Selector()))
}

func TestErrorSelectors(t *testing.T) {
	require.Equal(t, "0xffed6ea3", errInvalidOperator.Selector().String())
	require.Equal(t, "0xd487041c", errInvalidSelfOperator.Selector().String())
	require.Equal(t, "0xa2ccf7db", errAsyncDeposit.Selector().String())
	require.Equal(t, "0x7a84e7e8", errDepositInsufficientPendingAss.Selector().String())
}

func TestEncodeMatchesCast(t *testing.T) {
	controller := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	owner := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	got, err := EncodeRequestDeposit(big.NewInt(1000), controller, owner)
	require.NoError(t, err)
	require.Equal(t, "0x85b77f45"+
		"00000000000000000000000000000000000000000000000000000000000003e8"+
		"0000000000000000000000001111111111111111111111111111111111111111"+
		"0000000000000000000000002222222222222222222222222222222222222222", encoding.Hex.EncodePrefixed(got))

	for _, tc := range []struct {
		name   string
		encode func() ([]byte, error)
		want   string
	}{
		{"requestRedeem", func() ([]byte, error) { return EncodeRequestRedeem(big.NewInt(1000), controller, owner) }, "0x7d41c86e"},
		{"depositWithController", func() ([]byte, error) { return EncodeDepositWithController(big.NewInt(1000), controller, owner) }, "0x2e2d2984"},
		{"mintWithController", func() ([]byte, error) { return EncodeMintWithController(big.NewInt(1000), controller, owner) }, "0xda39b3e7"},
	} {
		data, err := tc.encode()
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want+encoding.Hex.Encode(got[4:]), encoding.Hex.EncodePrefixed(data), tc.name)
	}

	for _, tc := range []struct {
		name   string
		encode func() ([]byte, error)
		want   string
	}{
		{"pendingDepositRequest", func() ([]byte, error) { return EncodePendingDepositRequest(big.NewInt(7), controller) }, "0x26c6f96c"},
		{"claimableDepositRequest", func() ([]byte, error) { return EncodeClaimableDepositRequest(big.NewInt(7), controller) }, "0x995ea21a"},
		{"pendingRedeemRequest", func() ([]byte, error) { return EncodePendingRedeemRequest(big.NewInt(7), controller) }, "0xf5a23d8d"},
		{"claimableRedeemRequest", func() ([]byte, error) { return EncodeClaimableRedeemRequest(big.NewInt(7), controller) }, "0xeaed1d07"},
	} {
		data, err := tc.encode()
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want+
			"0000000000000000000000000000000000000000000000000000000000000007"+
			"0000000000000000000000001111111111111111111111111111111111111111", encoding.Hex.EncodePrefixed(data), tc.name)
	}

	setOperator, err := EncodeSetOperator(controller, true)
	require.NoError(t, err)
	require.Equal(t, "0x558a7297"+
		"0000000000000000000000001111111111111111111111111111111111111111"+
		"0000000000000000000000000000000000000000000000000000000000000001", encoding.Hex.EncodePrefixed(setOperator))

	isOperator, err := EncodeIsOperator(controller, owner)
	require.NoError(t, err)
	require.Equal(t, "0xb6363cf2"+
		"0000000000000000000000001111111111111111111111111111111111111111"+
		"0000000000000000000000002222222222222222222222222222222222222222", encoding.Hex.EncodePrefixed(isOperator))
}

func TestEncodeRejectsNilArguments(t *testing.T) {
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	_, err := EncodeRequestDeposit(nil, addr, addr)
	require.Error(t, err)
	_, err = EncodeRequestRedeem(big.NewInt(1), nil, addr)
	require.Error(t, err)
	_, err = EncodePendingDepositRequest(big.NewInt(0), nil)
	require.Error(t, err)
	_, err = EncodeSetOperator(nil, true)
	require.Error(t, err)
	_, err = EncodeIsOperator(addr, nil)
	require.Error(t, err)
}

func TestDecodeResults(t *testing.T) {
	word, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000002a")
	require.NoError(t, err)

	for _, decode := range []func([]byte) (*big.Int, error){
		DecodeRequestDeposit, DecodePendingDepositRequest, DecodeClaimableDepositRequest, DecodeDepositWithController,
		DecodeMintWithController, DecodeRequestRedeem, DecodePendingRedeemRequest, DecodeClaimableRedeemRequest,
	} {
		got, err := decode(word)
		require.NoError(t, err)
		require.Equal(t, int64(42), got.Int64())

		got, err = decode([]byte{0x01})
		require.Error(t, err)
		require.Nil(t, got)
	}

	trueWord, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	for _, decode := range []func([]byte) (bool, error){DecodeSetOperator, DecodeIsOperator} {
		got, err := decode(trueWord)
		require.NoError(t, err)
		require.True(t, got)

		got, err = decode(make([]byte, 32))
		require.NoError(t, err)
		require.False(t, got)

		_, err = decode(nil)
		require.Error(t, err)
	}
}

func TestMapRevertError(t *testing.T) {
	addr := "0000000000000000000000001111111111111111111111111111111111111111"
	word := "000000000000000000000000000000000000000000000000000000000000002a"
	for _, tc := range []struct {
		name   string
		revert string
		want   error
	}{
		{"invalid operator", "0xffed6ea3" + addr + addr, ErrInvalidOperator},
		{"invalid self operator", "0xd487041c" + addr, ErrInvalidSelfOperator},
		{"sync deposit", errSyncDeposit.Selector().String(), ErrSyncDeposit},
		{"async deposit", "0xa2ccf7db", ErrAsyncDeposit},
		{"sync redeem", errSyncRedeem.Selector().String(), ErrSyncRedeem},
		{"async redeem", errAsyncRedeem.Selector().String(), ErrAsyncRedeem},
		{"insufficient assets", errInsufficientAssets.Selector().String(), ErrInsufficientAssets},
		{"deposit pending", "0x7a84e7e8" + word + word, ErrDepositInsufficientPendingAsset},
		{"redeem pending", errRedeemInsufficientPendingSh.Selector().String() + word + word, ErrRedeemInsufficientPendingShares},
		{"erc4626 max deposit", "0x79012fb2" + addr + word + word, erc4626.ErrExceededMaxDeposit},
		{"erc20 allowance", "0xfb8f41b2" + addr + word + word, erc20.ErrInsufficientAllowance},
		{"unknown", "0xdeadbeef", erc4626.ErrUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + tc.revert + `"`)}
			mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", rpcErr))
			require.ErrorIs(t, mapped, tc.want)
			require.ErrorIs(t, mapped, rpcErr)
		})
	}

	transport := errors.New("dial tcp: connection refused")
	require.Equal(t, transport, MapRevertError(transport))
	require.NoError(t, MapRevertError(nil))
}
