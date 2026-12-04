package tx

import (
	"context"
	"encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
)

func TestParseTransactionRealNodeAnswers(t *testing.T) {
	for _, tc := range []struct {
		name   string
		raw    string
		sender string
		check  func(t *testing.T, txn core.Transaction)
	}{
		{
			"type-4 sponsored delegation on OP Sepolia",
			`{"accessList":[],"authorizationList":[{"address":"0xca11bde05977b3631167028862be2a173976ca11","chainId":"0xaa37dc","nonce":"0x0","r":"0xbf05576f27a640ecbdfa42f26afbbf424edcf8d6041b55057e22a74415adef85","s":"0x7bacef50fb9591c81050fdc9728c34c017443553a03c81349f198ab0635ba8a4","yParity":"0x0"}],"blockNumber":"0x31d4f6e","chainId":"0xaa37dc","gas":"0xed3a","gasPrice":"0x1313ca","input":"0x42cbb15c","maxFeePerGas":"0x1314c4","maxPriorityFeePerGas":"0x1312d0","nonce":"0x91","r":"0x8219698ad2473e022b1b6b76ffd20c700f565b0d22c7a515d65a5f397421a0f0","s":"0x3308c8c7a9d2f3f57cb33d4ceca68585af72c4881d1cb9dd87615ed7790291f5","to":"0xa24a15724b7bd3e218d935049ac37939849060c2","type":"0x4","v":"0x0","value":"0x0","yParity":"0x0","hash":"0x3309648f6bc5bd69ef09e674bb34596516eea51e30613c6e3773a0fb2f312143"}`,
			"0x833e1d0b8bc979d49d57b65dcf18364694b16d52",
			func(t *testing.T, txn core.Transaction) {
				setCode, ok := txn.(*core.SetCodeTx)
				require.True(t, ok)
				require.Equal(t, uint64(0x91), setCode.Nonce)
				require.Equal(t, "1250000", setCode.GasTipCap.String())
				require.Equal(t, "1250500", setCode.GasFeeCap.String())
				require.Len(t, setCode.AuthList, 1)
				authority, err := setCode.AuthList[0].Authority()
				require.NoError(t, err)
				require.True(t, authority.Equal(types.MustNewAddressFromHex("0xa24a15724b7bd3e218d935049ac37939849060c2")))
			},
		},
		{
			"type-2 transfer on OP Sepolia",
			`{"accessList":[],"blockNumber":"0x31d4f63","chainId":"0xaa37dc","gas":"0x5208","gasPrice":"0xf433a","input":"0x","maxFeePerGas":"0xf4434","maxPriorityFeePerGas":"0xf4240","nonce":"0x0","r":"0xe91ef180de596ed9fcc2a8a85c93f8cc5ad2f4c3d202d5516c10c5f3bc89af8b","s":"0x49d12b570594b02dc72c494480fa23f1c0e205afafde1adfbfbb276aa56cb1fd","to":"0xdc18dc84d6414bfb712a631798c5cf014dab9afd","type":"0x2","v":"0x1","value":"0x3e8","yParity":"0x1","hash":"0x1ebfb8e6f81a2919793072fc5edd7905f5e3eb9d8224623024b0ef8a1e9dc687"}`,
			"",
			func(t *testing.T, txn core.Transaction) {
				dyn, ok := txn.(*core.DynamicFeeTx)
				require.True(t, ok)
				require.Equal(t, "1000", dyn.Value.String())
				require.Empty(t, dyn.Data)
				require.Empty(t, dyn.AccessList)
			},
		},
		{
			"legacy EIP-155 transfer on Ethereum",
			`{"type":"0x0","chainId":"0x1","nonce":"0x0","gasPrice":"0x77359400","gas":"0x5208","to":"0x1ccca1468c8efc284c95255dba892a605f4298f3","value":"0x43828961a5cc00","input":"0x","r":"0x18a64ed405fa4176e795c7758377af1db02b7c65132a8e74444d10e49256449","s":"0x13591cbb52554b58ebeaad4f3a864cf0c0f04d3266e3e2f2602b98817465e987","v":"0x25","hash":"0xd6017b2e16a8420f2a12047eedb7fbfc501adba2ea6958adf9785bc9a436a5fc","blockNumber":"0x1953a4f","from":"0xa03ac821f0c60ed1ddafa8f11a539e3543ff71c6"}`,
			"0xa03ac821f0c60ed1ddafa8f11a539e3543ff71c6",
			func(t *testing.T, txn core.Transaction) {
				legacy, ok := txn.(*core.LegacyTx)
				require.True(t, ok)
				require.Equal(t, "1", legacy.ChainID.String())
				require.Equal(t, "2000000000", legacy.GasPrice.String())
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var raw map[string]any
			require.NoError(t, json.Unmarshal([]byte(tc.raw), &raw))

			txn, err := ParseTransaction(raw)
			require.NoError(t, err)
			hash, err := txn.Hash()
			require.NoError(t, err)
			require.Equal(t, raw["hash"], hash.String())
			if tc.sender != "" {
				sender, err := txn.Sender()
				require.NoError(t, err)
				require.True(t, sender.Equal(types.MustNewAddressFromHex(tc.sender)))
			}
			tc.check(t, txn)

			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHGetTransactionByHash, e.Method)
				require.Equal(t, []any{raw["hash"]}, e.Params)
				*e.Result.(*map[string]any) = raw
				return nil
			}).Once()
			fetched, err := GetTransaction(t.Context(), c, types.MustNewHashFromHex(raw["hash"].(string)))
			require.NoError(t, err)
			require.False(t, fetched.Pending)
			require.NotZero(t, fetched.BlockNumber)
			fetchedHash, err := fetched.Tx.Hash()
			require.NoError(t, err)
			require.True(t, fetchedHash.Equal(hash))
		})
	}
}

func TestParseTransactionAcceptsProviderVariants(t *testing.T) {
	var untyped map[string]any
	require.NoError(t, json.Unmarshal([]byte(`{"chainId":"0x1","nonce":"0x0","gasPrice":"0x77359400","gas":"0x5208","to":"0x1ccca1468c8efc284c95255dba892a605f4298f3","value":"0x43828961a5cc00","input":"0x","r":"0x18a64ed405fa4176e795c7758377af1db02b7c65132a8e74444d10e49256449","s":"0x13591cbb52554b58ebeaad4f3a864cf0c0f04d3266e3e2f2602b98817465e987","v":"0x25"}`), &untyped))
	legacy, err := ParseTransaction(untyped)
	require.NoError(t, err)
	hash, err := legacy.Hash()
	require.NoError(t, err)
	require.Equal(t, "0xd6017b2e16a8420f2a12047eedb7fbfc501adba2ea6958adf9785bc9a436a5fc", hash.String())

	var nestedV map[string]any
	require.NoError(t, json.Unmarshal([]byte(`{"accessList":[],"authorizationList":[{"address":"0xca11bde05977b3631167028862be2a173976ca11","chainId":"0xaa37dc","nonce":"0x0","r":"0xbf05576f27a640ecbdfa42f26afbbf424edcf8d6041b55057e22a74415adef85","s":"0x7bacef50fb9591c81050fdc9728c34c017443553a03c81349f198ab0635ba8a4","v":"0x0"}],"chainId":"0xaa37dc","gas":"0xed3a","input":"0x42cbb15c","maxFeePerGas":"0x1314c4","maxPriorityFeePerGas":"0x1312d0","nonce":"0x91","r":"0x8219698ad2473e022b1b6b76ffd20c700f565b0d22c7a515d65a5f397421a0f0","s":"0x3308c8c7a9d2f3f57cb33d4ceca68585af72c4881d1cb9dd87615ed7790291f5","to":"0xa24a15724b7bd3e218d935049ac37939849060c2","type":"0x4","v":"0x0","value":"0x0"}`), &nestedV))
	setCode, err := ParseTransaction(nestedV)
	require.NoError(t, err)
	hash, err = setCode.Hash()
	require.NoError(t, err)
	require.Equal(t, "0x3309648f6bc5bd69ef09e674bb34596516eea51e30613c6e3773a0fb2f312143", hash.String())

	var typedWithoutFee map[string]any
	require.NoError(t, json.Unmarshal([]byte(`{"nonce":"0x0","gas":"0x5208","input":"0x","value":"0x0","r":"0x1","s":"0x1","v":"0x25"}`), &typedWithoutFee))
	_, err = ParseTransaction(typedWithoutFee)
	require.ErrorContains(t, err, "missing type")
}

func TestGetTransactionPendingNotFoundAndTampered(t *testing.T) {
	pendingJSON := `{"accessList":[],"blockNumber":null,"chainId":"0xaa37dc","gas":"0x5208","input":"0x","maxFeePerGas":"0xf4434","maxPriorityFeePerGas":"0xf4240","nonce":"0x0","r":"0xe91ef180de596ed9fcc2a8a85c93f8cc5ad2f4c3d202d5516c10c5f3bc89af8b","s":"0x49d12b570594b02dc72c494480fa23f1c0e205afafde1adfbfbb276aa56cb1fd","to":"0xdc18dc84d6414bfb712a631798c5cf014dab9afd","type":"0x2","v":"0x1","value":"0x3e8","yParity":"0x1"}`
	hash := types.MustNewHashFromHex("0x1ebfb8e6f81a2919793072fc5edd7905f5e3eb9d8224623024b0ef8a1e9dc687")

	var pending map[string]any
	require.NoError(t, json.Unmarshal([]byte(pendingJSON), &pending))
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*map[string]any) = pending
		return nil
	}).Once()
	fetched, err := GetTransaction(t.Context(), c, hash)
	require.NoError(t, err)
	require.True(t, fetched.Pending)
	require.Zero(t, fetched.BlockNumber)

	missing := mocks.NewClient(t)
	missing.EXPECT().Call(mock.Anything, mock.Anything).Return(nil).Once()
	got, err := GetTransaction(t.Context(), missing, hash)
	require.ErrorIs(t, err, ErrTransactionNotFound)
	require.Nil(t, got)

	var tampered map[string]any
	require.NoError(t, json.Unmarshal([]byte(pendingJSON), &tampered))
	tampered["value"] = "0x3e9"
	forged := mocks.NewClient(t)
	forged.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*map[string]any) = tampered
		return nil
	}).Once()
	got, err = GetTransaction(t.Context(), forged, hash)
	require.ErrorIs(t, err, ErrTransactionHashMismatch)
	require.Nil(t, got)

	got, err = GetTransaction(t.Context(), mocks.NewClient(t), nil)
	require.ErrorContains(t, err, "hash is nil")
	require.Nil(t, got)
}

func TestParseTransactionRejectsUnsupportedAndMalformed(t *testing.T) {
	base := `{"accessList":[],"chainId":"0xaa37dc","gas":"0x5208","input":"0x","maxFeePerGas":"0xf4434","maxPriorityFeePerGas":"0xf4240","nonce":"0x0","r":"0xe91ef180de596ed9fcc2a8a85c93f8cc5ad2f4c3d202d5516c10c5f3bc89af8b","s":"0x49d12b570594b02dc72c494480fa23f1c0e205afafde1adfbfbb276aa56cb1fd","to":"0xdc18dc84d6414bfb712a631798c5cf014dab9afd","type":"0x2","yParity":"0x1","value":"0x3e8"}`
	for _, tc := range []struct {
		name    string
		mutate  func(raw map[string]any)
		wantIs  error
		wantErr string
	}{
		{"access list type", func(raw map[string]any) { raw["type"] = "0x1" }, ErrUnsupportedTxType, ""},
		{"blob type", func(raw map[string]any) { raw["type"] = "0x3" }, ErrUnsupportedTxType, ""},
		{"OP deposit", func(raw map[string]any) { raw["type"] = "0x7e" }, ErrUnsupportedTxType, ""},
		{"missing type", func(raw map[string]any) { delete(raw, "type") }, nil, "missing type"},
		{"missing nonce", func(raw map[string]any) { delete(raw, "nonce") }, nil, "missing nonce"},
		{"bad gas", func(raw map[string]any) { raw["gas"] = "0xzz" }, nil, "gas: "},
		{"missing input", func(raw map[string]any) { delete(raw, "input") }, nil, "missing input"},
		{"to wrong type", func(raw map[string]any) { raw["to"] = 1 }, nil, "to: unexpected type"},
		{"missing fee cap", func(raw map[string]any) { delete(raw, "maxFeePerGas") }, nil, "missing maxFeePerGas"},
		{"parity 2", func(raw map[string]any) { raw["yParity"] = "0x2" }, nil, "is neither 0 nor 1"},
		{"falls back to v", func(raw map[string]any) { delete(raw, "yParity"); raw["v"] = "0x5" }, nil, "v 5 is neither 0 nor 1"},
		{"access list wrong type", func(raw map[string]any) { raw["accessList"] = "x" }, nil, "accessList: unexpected type"},
		{"access list missing address", func(raw map[string]any) { raw["accessList"] = []any{map[string]any{}} }, nil, "accessList[0]: missing address"},
		{"type-4 without authorization list", func(raw map[string]any) { raw["type"] = "0x4" }, nil, "missing authorizationList"},
		{"legacy invalid v", func(raw map[string]any) { raw["type"] = "0x0"; raw["gasPrice"] = "0x1"; raw["v"] = "0x1" }, nil, "invalid v 1"},
	} {
		var raw map[string]any
		require.NoError(t, json.Unmarshal([]byte(base), &raw), tc.name)
		tc.mutate(raw)

		txn, err := ParseTransaction(raw)
		require.Nil(t, txn, tc.name)
		require.Error(t, err, tc.name)
		if tc.wantIs != nil {
			require.ErrorIs(t, err, tc.wantIs, tc.name)
		}
		require.ErrorContains(t, err, tc.wantErr, tc.name)
	}
}

func TestNewFetchedTransaction(t *testing.T) {
	txn := &core.DynamicFeeTx{Nonce: 3}
	got := NewFetchedTransaction(txn, false, 42)
	require.Same(t, txn, got.Tx)
	require.False(t, got.Pending)
	require.Equal(t, uint64(42), got.BlockNumber)
}
