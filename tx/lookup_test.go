package tx

import (
	"context"
	"encoding/json/v2"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
)

func TestGetTransactionRebuildsMinedTransaction(t *testing.T) {
	raw := `{"accessList":[],"authorizationList":[{"address":"0xca11bde05977b3631167028862be2a173976ca11","chainId":"0xaa37dc","nonce":"0x0","r":"0xbf05576f27a640ecbdfa42f26afbbf424edcf8d6041b55057e22a74415adef85","s":"0x7bacef50fb9591c81050fdc9728c34c017443553a03c81349f198ab0635ba8a4","yParity":"0x0"}],"blockHash":"0x8f0b7c4b4d1ea0d6f0f0f2b2e2a4d6c8a0b2c4d6e8f0a2b4c6d8e0f2a4b6c8d0","blockNumber":"0x31d4f6e","chainId":"0xaa37dc","gas":"0xed3a","gasPrice":"0x1313ca","input":"0x42cbb15c","maxFeePerGas":"0x1314c4","maxPriorityFeePerGas":"0x1312d0","nonce":"0x91","r":"0x8219698ad2473e022b1b6b76ffd20c700f565b0d22c7a515d65a5f397421a0f0","s":"0x3308c8c7a9d2f3f57cb33d4ceca68585af72c4881d1cb9dd87615ed7790291f5","to":"0xa24a15724b7bd3e218d935049ac37939849060c2","type":"0x4","v":"0x0","value":"0x0","yParity":"0x0","hash":"0x3309648f6bc5bd69ef09e674bb34596516eea51e30613c6e3773a0fb2f312143"}`
	hash := types.MustNewHashFromHex("0x3309648f6bc5bd69ef09e674bb34596516eea51e30613c6e3773a0fb2f312143")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHGetTransactionByHash, e.Method)
		require.Equal(t, []any{hash.String()}, e.Params)
		return json.Unmarshal([]byte(raw), e.Result)
	}).Once()

	info, err := GetTransaction(t.Context(), c, hash)
	require.NoError(t, err)
	require.True(t, info.Mined())
	require.Equal(t, uint64(0x31d4f6e), info.BlockNumber)
	require.IsType(t, &core.SetCodeTx{}, info.Tx)
	got, err := info.Tx.Hash()
	require.NoError(t, err)
	require.True(t, got.Equal(hash))
}

func TestGetTransactionPendingNotFoundTamperedAndUnsupported(t *testing.T) {
	pendingJSON := `{"accessList":[],"blockNumber":null,"blockHash":null,"chainId":"0xaa37dc","gas":"0x5208","input":"0x","maxFeePerGas":"0xf4434","maxPriorityFeePerGas":"0xf4240","nonce":"0x0","r":"0xe91ef180de596ed9fcc2a8a85c93f8cc5ad2f4c3d202d5516c10c5f3bc89af8b","s":"0x49d12b570594b02dc72c494480fa23f1c0e205afafde1adfbfbb276aa56cb1fd","to":"0xdc18dc84d6414bfb712a631798c5cf014dab9afd","type":"0x2","v":"0x1","value":"0x3e8","yParity":"0x1"}`
	hash := types.MustNewHashFromHex("0x1ebfb8e6f81a2919793072fc5edd7905f5e3eb9d8224623024b0ef8a1e9dc687")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		return json.Unmarshal([]byte(pendingJSON), e.Result)
	}).Once()
	info, err := GetTransaction(t.Context(), c, hash)
	require.NoError(t, err)
	require.True(t, info.Found())
	require.False(t, info.Mined())
	require.Zero(t, info.BlockNumber)

	missing := mocks.NewClient(t)
	missing.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		return json.Unmarshal([]byte(`null`), e.Result)
	}).Once()
	info, err = GetTransaction(t.Context(), missing, hash)
	require.ErrorIs(t, err, ErrTransactionNotFound)
	require.Nil(t, info)

	forged := mocks.NewClient(t)
	forged.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		return json.Unmarshal([]byte(strings.Replace(pendingJSON, `"value":"0x3e8"`, `"value":"0x3e9"`, 1)), e.Result)
	}).Once()
	info, err = GetTransaction(t.Context(), forged, hash)
	require.ErrorIs(t, err, ErrTransactionHashMismatch)
	require.Nil(t, info)

	blob := mocks.NewClient(t)
	blob.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		return json.Unmarshal([]byte(strings.Replace(pendingJSON, `"type":"0x2"`, `"type":"0x3"`, 1)), e.Result)
	}).Once()
	info, err = GetTransaction(t.Context(), blob, hash)
	require.ErrorIs(t, err, ErrUnsupportedTxType)
	require.ErrorContains(t, err, "0x3")
	require.Nil(t, info)

	info, err = GetTransaction(t.Context(), mocks.NewClient(t), nil)
	require.ErrorContains(t, err, "hash is nil")
	require.Nil(t, info)
}

func TestGetTransactionRejectsHashAndFromThatContradictTheSignedTx(t *testing.T) {
	pendingJSON := `{"accessList":[],"blockNumber":null,"blockHash":null,"chainId":"0xaa37dc","gas":"0x5208","input":"0x","maxFeePerGas":"0xf4434","maxPriorityFeePerGas":"0xf4240","nonce":"0x0","r":"0xe91ef180de596ed9fcc2a8a85c93f8cc5ad2f4c3d202d5516c10c5f3bc89af8b","s":"0x49d12b570594b02dc72c494480fa23f1c0e205afafde1adfbfbb276aa56cb1fd","to":"0xdc18dc84d6414bfb712a631798c5cf014dab9afd","type":"0x2","v":"0x1","value":"0x3e8","yParity":"0x1"}`
	hash := types.MustNewHashFromHex("0x1ebfb8e6f81a2919793072fc5edd7905f5e3eb9d8224623024b0ef8a1e9dc687")
	var sent core.TransactionInfo
	require.NoError(t, json.Unmarshal([]byte(pendingJSON), &sent))
	sender, err := sent.Tx.Sender()
	require.NoError(t, err)
	withFields := strings.TrimSuffix(pendingJSON, "}")

	both := mocks.NewClient(t)
	both.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		return json.Unmarshal([]byte(withFields+`,"hash":"`+hash.String()+`","from":"`+sender.String()+`"}`), e.Result)
	}).Once()
	info, err := GetTransaction(t.Context(), both, hash)
	require.NoError(t, err)
	require.True(t, info.Hash.Equal(hash))
	require.True(t, info.From.Equal(sender))

	otherHash := mocks.NewClient(t)
	otherHash.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		return json.Unmarshal([]byte(withFields+`,"hash":"0x1111111111111111111111111111111111111111111111111111111111111111"}`), e.Result)
	}).Once()
	info, err = GetTransaction(t.Context(), otherHash, hash)
	require.ErrorIs(t, err, ErrTransactionHashMismatch)
	require.ErrorContains(t, err, "hash field 0x1111111111111111111111111111111111111111111111111111111111111111")
	require.Nil(t, info)

	otherFrom := mocks.NewClient(t)
	otherFrom.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		return json.Unmarshal([]byte(withFields+`,"from":"0x00000000000000000000000000000000000000aa"}`), e.Result)
	}).Once()
	info, err = GetTransaction(t.Context(), otherFrom, hash)
	require.ErrorIs(t, err, ErrTransactionSenderMismatch)
	require.ErrorContains(t, err, "signed by "+sender.String())
	require.Nil(t, info)
}
