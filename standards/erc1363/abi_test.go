package erc1363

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
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectors(t *testing.T) {
	for _, tc := range []struct {
		fn   *abi.Function
		want string
	}{
		{transferAndCallFn, "0x1296ee62"},
		{transferAndCallWithDataFn, "0x4000aea0"},
		{transferFromAndCallFn, "0xd8fbe994"},
		{transferFromAndCallWithDataFn, "0xc1d34b89"},
		{approveAndCallFn, "0x3177029f"},
		{approveAndCallWithDataFn, "0xcae9ca51"},
		{onTransferReceivedFn, "0x88a7ca5c"},
		{onApprovalReceivedFn, "0x7b04a2d0"},
	} {
		require.Equal(t, tc.want, tc.fn.Selector().String(), tc.fn.Signature())
	}
}

func TestInterfaceIDs(t *testing.T) {
	id := erc165.NewInterfaceID(
		transferAndCallFn.Selector(),
		transferAndCallWithDataFn.Selector(),
		transferFromAndCallFn.Selector(),
		transferFromAndCallWithDataFn.Selector(),
		approveAndCallFn.Selector(),
		approveAndCallWithDataFn.Selector(),
	)
	require.Equal(t, InterfaceID, id)
	require.Equal(t, ReceiverInterfaceID, erc165.NewInterfaceID(onTransferReceivedFn.Selector()))
	require.Equal(t, SpenderInterfaceID, erc165.NewInterfaceID(onApprovalReceivedFn.Selector()))
	require.Equal(t, "0xb0202a11", InterfaceID.String())
}

func TestErrorSelectors(t *testing.T) {
	require.Equal(t, "0x231b03ae", errTransferFailed.Selector().String())
	require.Equal(t, "0xb56855e6", errTransferFromFailed.Selector().String())
	require.Equal(t, "0x50e555c4", errApproveFailed.Selector().String())
	require.Equal(t, "0x8a96cd9c", errInvalidReceiver.Selector().String())
	require.Equal(t, "0xdeb6d3ed", errInvalidSpender.Selector().String())
}

func TestEncodeMatchesCast(t *testing.T) {
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	b := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	padA := "0000000000000000000000001111111111111111111111111111111111111111"
	padB := "0000000000000000000000002222222222222222222222222222222222222222"
	amount := "00000000000000000000000000000000000000000000000000000000000003e8"

	withData, err := EncodeTransferAndCallWithData(a, big.NewInt(1000), []byte{0xc0, 0xff, 0xee})
	require.NoError(t, err)
	require.Equal(t, "0x4000aea0"+padA+amount+
		"0000000000000000000000000000000000000000000000000000000000000060"+
		"0000000000000000000000000000000000000000000000000000000000000003"+
		"c0ffee0000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(withData))

	fromEmptyData, err := EncodeTransferFromAndCallWithData(a, b, big.NewInt(1000), []byte{})
	require.NoError(t, err)
	require.Equal(t, "0xc1d34b89"+padA+padB+amount+
		"0000000000000000000000000000000000000000000000000000000000000080"+
		"0000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(fromEmptyData))

	transfer, err := EncodeTransferAndCall(a, big.NewInt(1000))
	require.NoError(t, err)
	require.Equal(t, "0x1296ee62"+padA+amount, encoding.Hex.EncodePrefixed(transfer))
	transferFrom, err := EncodeTransferFromAndCall(a, b, big.NewInt(1000))
	require.NoError(t, err)
	require.Equal(t, "0xd8fbe994"+padA+padB+amount, encoding.Hex.EncodePrefixed(transferFrom))
	approve, err := EncodeApproveAndCall(b, big.NewInt(1000))
	require.NoError(t, err)
	require.Equal(t, "0x3177029f"+padB+amount, encoding.Hex.EncodePrefixed(approve))
	approveWithData, err := EncodeApproveAndCallWithData(b, big.NewInt(1000), []byte{0xc0, 0xff, 0xee})
	require.NoError(t, err)
	require.Equal(t, "0xcae9ca51"+padB+amount+
		"0000000000000000000000000000000000000000000000000000000000000060"+
		"0000000000000000000000000000000000000000000000000000000000000003"+
		"c0ffee0000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(approveWithData))

	received, err := EncodeOnTransferReceived(a, b, big.NewInt(1000), []byte{0xc0, 0xff, 0xee})
	require.NoError(t, err)
	require.Equal(t, "0x88a7ca5c"+padA+padB+amount+
		"0000000000000000000000000000000000000000000000000000000000000080"+
		"0000000000000000000000000000000000000000000000000000000000000003"+
		"c0ffee0000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(received))

	approved, err := EncodeOnApprovalReceived(a, big.NewInt(1000), nil)
	require.NoError(t, err)
	require.Equal(t, "0x7b04a2d0"+padA+amount+
		"0000000000000000000000000000000000000000000000000000000000000060"+
		"0000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(approved))
}

func TestEncodeRejectsNilArguments(t *testing.T) {
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	_, err := EncodeTransferAndCall(nil, big.NewInt(1))
	require.ErrorContains(t, err, "erc1363: encodeTransferAndCall: ")
	_, err = EncodeTransferAndCallWithData(a, nil, []byte{})
	require.ErrorContains(t, err, "erc1363: encodeTransferAndCallWithData: ")
	_, err = EncodeTransferFromAndCall(a, nil, big.NewInt(1))
	require.Error(t, err)
	_, err = EncodeTransferFromAndCallWithData(nil, a, big.NewInt(1), []byte{})
	require.Error(t, err)
	_, err = EncodeApproveAndCall(nil, big.NewInt(1))
	require.Error(t, err)
	_, err = EncodeApproveAndCallWithData(a, big.NewInt(-1), []byte{})
	require.Error(t, err)
	_, err = EncodeOnTransferReceived(a, nil, big.NewInt(1), nil)
	require.ErrorContains(t, err, "erc1363: encodeOnTransferReceived: ")
	_, err = EncodeOnApprovalReceived(nil, big.NewInt(1), nil)
	require.ErrorContains(t, err, "erc1363: encodeOnApprovalReceived: ")
}

func TestDecodeResults(t *testing.T) {
	trueWord, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	dirty, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000002")
	require.NoError(t, err)

	for _, decode := range []func([]byte) (bool, error){
		DecodeTransferAndCall, DecodeTransferAndCallWithData, DecodeTransferFromAndCall,
		DecodeTransferFromAndCallWithData, DecodeApproveAndCall, DecodeApproveAndCallWithData,
	} {
		got, err := decode(trueWord)
		require.NoError(t, err)
		require.True(t, got)

		got, err = decode(make([]byte, 32))
		require.NoError(t, err)
		require.False(t, got)

		got, err = decode(dirty)
		require.Error(t, err)
		require.False(t, got)

		got, err = decode(nil)
		require.Error(t, err)
		require.False(t, got)
	}

	magic, err := encoding.Hex.Decode("0x88a7ca5c00000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	retval, err := DecodeOnTransferReceived(magic)
	require.NoError(t, err)
	require.Equal(t, [4]byte(ReceiverInterfaceID), retval)

	spenderMagic, err := encoding.Hex.Decode("0x7b04a2d000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	retval, err = DecodeOnApprovalReceived(spenderMagic)
	require.NoError(t, err)
	require.Equal(t, [4]byte(SpenderInterfaceID), retval)

	dirtyBytes4, err := encoding.Hex.Decode("0x88a7ca5c00000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	retval, err = DecodeOnTransferReceived(dirtyBytes4)
	require.ErrorContains(t, err, "erc1363: decodeOnTransferReceived: ")
	require.Zero(t, retval)

	retval, err = DecodeOnApprovalReceived([]byte{0x7b, 0x04, 0xa2, 0xd0})
	require.ErrorContains(t, err, "erc1363: decodeOnApprovalReceived: ")
	require.Zero(t, retval)
}

func TestMapRevertError(t *testing.T) {
	addr := "0000000000000000000000001111111111111111111111111111111111111111"
	word := "000000000000000000000000000000000000000000000000000000000000002a"
	for _, tc := range []struct {
		name   string
		revert string
		want   error
	}{
		{"transfer failed", "0x231b03ae" + addr + word, ErrTransferFailed},
		{"transferFrom failed", "0xb56855e6" + addr + addr + word, ErrTransferFromFailed},
		{"approve failed", "0x50e555c4" + addr + word, ErrApproveFailed},
		{"invalid receiver", "0x8a96cd9c" + addr, ErrInvalidReceiver},
		{"invalid spender", "0xdeb6d3ed" + addr, ErrInvalidSpender},
		{"erc20 insufficient balance", "0xe450d38c" + addr + word + word, erc20.ErrInsufficientBalance},
		{"erc20 insufficient allowance", "0xfb8f41b2" + addr + word + word, erc20.ErrInsufficientAllowance},
		{"receiver custom error bubbles", "0x66435bc088a7ca5c00000000000000000000000000000000000000000000000000000000", ErrUnknown},
		{"receiver panic bubbles", "0x4e487b710000000000000000000000000000000000000000000000000000000000000012", ErrUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + tc.revert + `"`)}
			mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", rpcErr))
			require.ErrorIs(t, mapped, tc.want)
			require.ErrorIs(t, mapped, rpcErr)
		})
	}

	unknown := MapRevertError(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)})
	require.NotErrorIs(t, unknown, erc20.ErrUnknown, "an unmapped revert surfaces as erc1363.ErrUnknown only")

	for _, data := range []string{``, `"0x"`, `"0x8a96cd"`, `"0xzz"`, `42`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		require.Equal(t, error(rpcErr), MapRevertError(rpcErr), data)
	}
	transport := errors.New("dial tcp: connection refused")
	require.Equal(t, transport, MapRevertError(transport))
	require.NoError(t, MapRevertError(nil))
}
