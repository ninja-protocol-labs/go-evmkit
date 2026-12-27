package erc5564

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestCallAnnounceSendsCall(t *testing.T) {
	announcer := types.MustNewAddressFromHex("0x55649E01B5Df198D18D95b5cc5051630cfD45564")
	stealth := types.MustNewAddressFromHex("0x72D36c03d29929f81853e273670f82C40576A102")
	sender := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	calldata, err := EncodeAnnounce(big.NewInt(1), stealth, []byte{0x02, 0x03}, []byte{0xbc})
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, announcer.String(), call.To)
		require.Equal(t, sender.String(), call.From)
		require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
		*e.Result.(*string) = "0x"
		return nil
	}).Once()

	err = NewERC5564AnnouncerReader(c).CallAnnounce(t.Context(), bind.NewCallOptions().WithFrom(sender), NewAnnounceRequest(announcer, big.NewInt(1), stealth, []byte{0x02, 0x03}, []byte{0xbc}))
	require.NoError(t, err)
}

func TestCallAnnounceWrapsRPCErrors(t *testing.T) {
	boom := errors.New("boom")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(boom).Once()

	err := NewERC5564AnnouncerReader(c).CallAnnounce(t.Context(), nil, NewAnnounceRequest(types.MustNewAddressFromHex("0x55649E01B5Df198D18D95b5cc5051630cfD45564"), big.NewInt(1), types.MustNewAddressFromHex("0x72D36c03d29929f81853e273670f82C40576A102"), nil, []byte{0xbc}))
	require.ErrorIs(t, err, boom)
	require.ErrorContains(t, err, "erc5564: announce: ")
}

func TestAnnounceBuildsTransaction(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5564))
	require.NoError(t, err)
	announcer := types.MustNewAddressFromHex("0x55649E01B5Df198D18D95b5cc5051630cfD45564")
	stealth := types.MustNewAddressFromHex("0x72D36c03d29929f81853e273670f82C40576A102")
	calldata, err := EncodeAnnounce(big.NewInt(1), stealth, []byte{0x02, 0x03}, []byte{0xbc, 0x01})
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(5).
		WithGasLimit(60_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	var raw []byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
		var err error
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Once()

	signed, err := NewERC5564AnnouncerWriter(c).Announce(t.Context(), bind.NewTransactOptions(key, tmpl), NewAnnounceRequest(announcer, big.NewInt(1), stealth, []byte{0x02, 0x03}, []byte{0xbc, 0x01}))
	require.NoError(t, err)
	hash, err := signed.Hash()
	require.NoError(t, err)
	require.True(t, hash.Equal(core.Keccak256(raw)))
	require.Equal(t, uint64(5), signed.AddressNonce())

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(announcer))
	require.Equal(t, calldata, dyn.Data)
}

func TestAnnounceRejectsBadInput(t *testing.T) {
	announcer := types.MustNewAddressFromHex("0x55649E01B5Df198D18D95b5cc5051630cfD45564")
	stealth := types.MustNewAddressFromHex("0x72D36c03d29929f81853e273670f82C40576A102")

	signed, err := NewERC5564AnnouncerWriter(mocks.NewClient(t)).Announce(t.Context(), nil, NewAnnounceRequest(announcer, big.NewInt(1), stealth, nil, []byte{0xbc}))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.Nil(t, signed)

	_, err = NewERC5564AnnouncerWriter(mocks.NewClient(t)).Announce(t.Context(), nil, NewAnnounceRequest(announcer, big.NewInt(1), stealth, nil, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	err = NewERC5564AnnouncerReader(mocks.NewClient(t)).CallAnnounce(t.Context(), nil, NewAnnounceRequest(nil, big.NewInt(1), stealth, nil, []byte{0xbc}))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}

func TestNewCallsAnnouncerThroughClient(t *testing.T) {
	announcer := types.MustNewAddressFromHex("0x55649E01B5Df198D18D95b5cc5051630cfD45564")
	stealth := types.MustNewAddressFromHex("0x72D36c03d29929f81853e273670f82C40576A102")
	calldata, err := EncodeAnnounce(big.NewInt(1), stealth, []byte{0x02}, []byte{0xbc})
	require.NoError(t, err)
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, announcer.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
		*e.Result.(*string) = "0x"
		return nil
	}).Once()

	e := New(c)
	require.NotNil(t, e.ERC5564AnnouncerReader)
	require.NotNil(t, e.ERC5564AnnouncerWriter)
	require.NoError(t, e.CallAnnounce(t.Context(), nil, NewAnnounceRequest(announcer, big.NewInt(1), stealth, []byte{0x02}, []byte{0xbc})))
}
