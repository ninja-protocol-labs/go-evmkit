package calibur

import (
	"context"
	"encoding/json/v2"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc7821"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExecuteSignedSendsFromFeePayer(t *testing.T) {
	feePayer, err := types.NewPrivateKeyFromBig(big.NewInt(0xfee))
	require.NoError(t, err)
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	call := NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{{To: account, Data: []byte{0x01}}}, true), big.NewInt(0), RootKeyHash(), nil, nil)
	wrapped, err := WrapSignature(append(make([]byte, 64), 0x1b), nil)
	require.NoError(t, err)
	calldata, err := EncodeExecuteSigned(call, wrapped)
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(84532)).
		WithNonce(3).
		WithGasLimit(200_000).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000))

	var raw []byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Once()

	signed, err := NewCaliburWriter(c).ExecuteSigned(t.Context(), bind.NewTransactOptions(feePayer, tmpl), NewExecuteSignedRequest(account, call, wrapped))
	require.NoError(t, err)
	hash, err := signed.Hash()
	require.NoError(t, err)
	require.True(t, hash.Equal(core.Keccak256(raw)))

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(account))
	require.Equal(t, calldata, dyn.Data)
	from, err := decoded.Sender()
	require.NoError(t, err)
	require.True(t, from.Equal(core.PubkeyToAddress(feePayer.PublicKey())))
}

func TestCallExecuteSignedMapsRevert(t *testing.T) {
	raw, err := json.Marshal("0x756688fe")
	require.NoError(t, err)
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	relayer := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, account.String(), call.To)
		require.Equal(t, relayer.String(), call.From)
		return &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: raw}
	}).Once()

	err = NewCaliburReader(c).CallExecuteSigned(t.Context(), bind.NewCallOptions().WithFrom(relayer), NewExecuteSignedRequest(account, NewSignedBatchedCall(BatchedCall{}, big.NewInt(0), RootKeyHash(), nil, nil), []byte{0x01}))
	require.ErrorIs(t, err, ErrInvalidNonce)
}

func TestGetSeqAndDomainSeparatorClient(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, account.String(), call.To)
		require.Equal(t, "0x6a1ea88d0000000000000000000000000000000000000000000000000000000000000000", call.Data)
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000002"
		return nil
	}).Once()
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, "0xf698da25", e.Params.([]any)[0].(*rpc.CallArgs).Data)
		*e.Result.(*string) = "0xd69a84545ea383e9646b5fbb6b7dcbe405fd04e5af5f8516a9c125d7be34d052"
		return nil
	}).Once()

	seq, err := NewCaliburReader(c).GetSeq(t.Context(), nil, NewGetSeqRequest(account, big.NewInt(0)))
	require.NoError(t, err)
	require.Equal(t, int64(2), seq.Int64())

	sep, err := NewCaliburReader(c).DomainSeparator(t.Context(), nil, NewDomainSeparatorRequest(account))
	require.NoError(t, err)
	require.Equal(t, "0xd69a84545ea383e9646b5fbb6b7dcbe405fd04e5af5f8516a9c125d7be34d052", sep.String())
}

func TestClientRejectsInvalidRequests(t *testing.T) {
	client := New(mocks.NewClient(t))

	_, err := client.ExecuteSigned(t.Context(), nil, nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorIs(t, client.CallExecuteSigned(t.Context(), nil, nil), bind.ErrInvalidRequest)
	_, err = client.GetSeq(t.Context(), nil, NewGetSeqRequest(nil, big.NewInt(0)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = client.DomainSeparator(t.Context(), nil, nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}

func TestIsValidSignatureIsPromotedFromERC1271(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, account.String(), call.To)
		require.Equal(t, "0x1626ba7e", call.Data[:10])
		*e.Result.(*string) = "0x1626ba7e00000000000000000000000000000000000000000000000000000000"
		return nil
	}).Once()

	var client ICalibur = New(c)
	ok, err := client.IsValidSignature(t.Context(), nil, erc1271.NewIsValidSignatureRequest(account, [32]byte{0x01}, append(make([]byte, 64), 0x1b)))
	require.NoError(t, err)
	require.True(t, ok)
}

func TestSupportsExecutionModeIsPromotedFromERC7821(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	supportsData, err := erc7821.EncodeSupportsExecutionMode(erc7821.ModeBatch())
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, account.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(supportsData), call.Data)
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Once()

	var client ICalibur = New(c)
	ok, err := client.SupportsExecutionMode(t.Context(), nil, erc7821.NewSupportsExecutionModeRequest(account, erc7821.ModeBatch()))
	require.NoError(t, err)
	require.True(t, ok)
}
