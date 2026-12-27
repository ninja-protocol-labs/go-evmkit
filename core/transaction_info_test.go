package core

import (
	"encoding/json/v2"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestTransactionInfoRealNodeAnswers(t *testing.T) {
	for _, tc := range []struct {
		name   string
		raw    string
		sender string
		check  func(t *testing.T, info *TransactionInfo)
	}{
		{
			"type-4 sponsored delegation on OP Sepolia",
			`{"accessList":[],"authorizationList":[{"address":"0xca11bde05977b3631167028862be2a173976ca11","chainId":"0xaa37dc","nonce":"0x0","r":"0xbf05576f27a640ecbdfa42f26afbbf424edcf8d6041b55057e22a74415adef85","s":"0x7bacef50fb9591c81050fdc9728c34c017443553a03c81349f198ab0635ba8a4","yParity":"0x0"}],"blockHash":"0x8f0b7c4b4d1ea0d6f0f0f2b2e2a4d6c8a0b2c4d6e8f0a2b4c6d8e0f2a4b6c8d0","blockNumber":"0x31d4f6e","chainId":"0xaa37dc","from":"0x833e1d0b8bc979d49d57b65dcf18364694b16d52","gas":"0xed3a","gasPrice":"0x1313ca","input":"0x42cbb15c","maxFeePerGas":"0x1314c4","maxPriorityFeePerGas":"0x1312d0","nonce":"0x91","r":"0x8219698ad2473e022b1b6b76ffd20c700f565b0d22c7a515d65a5f397421a0f0","s":"0x3308c8c7a9d2f3f57cb33d4ceca68585af72c4881d1cb9dd87615ed7790291f5","to":"0xa24a15724b7bd3e218d935049ac37939849060c2","transactionIndex":"0x3","type":"0x4","v":"0x0","value":"0x0","yParity":"0x0","hash":"0x3309648f6bc5bd69ef09e674bb34596516eea51e30613c6e3773a0fb2f312143"}`,
			"0x833e1d0b8bc979d49d57b65dcf18364694b16d52",
			func(t *testing.T, info *TransactionInfo) {
				require.True(t, info.Mined())
				require.Equal(t, uint64(0x31d4f6e), info.BlockNumber)
				require.Equal(t, uint64(3), info.TransactionIndex)
				require.Equal(t, "1250250", info.GasPrice.String())
				require.True(t, info.From.Equal(types.MustNewAddressFromHex("0x833e1d0b8bc979d49d57b65dcf18364694b16d52")))
				require.Len(t, info.AuthorizationList, 1)
				setCode, ok := info.Tx.(*SetCodeTx)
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
			func(t *testing.T, info *TransactionInfo) {
				require.Equal(t, uint8(2), info.Type)
				require.Equal(t, "1000", info.Value.String())
				require.Empty(t, info.Input)
				require.Empty(t, info.AccessList)
				dyn, ok := info.Tx.(*DynamicFeeTx)
				require.True(t, ok)
				require.Equal(t, "1000", dyn.Value.String())
			},
		},
		{
			"legacy EIP-155 transfer on Ethereum",
			`{"type":"0x0","chainId":"0x1","nonce":"0x0","gasPrice":"0x77359400","gas":"0x5208","to":"0x1ccca1468c8efc284c95255dba892a605f4298f3","value":"0x43828961a5cc00","input":"0x","r":"0x18a64ed405fa4176e795c7758377af1db02b7c65132a8e74444d10e49256449","s":"0x13591cbb52554b58ebeaad4f3a864cf0c0f04d3266e3e2f2602b98817465e987","v":"0x25","hash":"0xd6017b2e16a8420f2a12047eedb7fbfc501adba2ea6958adf9785bc9a436a5fc","blockNumber":"0x1953a4f","from":"0xa03ac821f0c60ed1ddafa8f11a539e3543ff71c6"}`,
			"0xa03ac821f0c60ed1ddafa8f11a539e3543ff71c6",
			func(t *testing.T, info *TransactionInfo) {
				legacy, ok := info.Tx.(*LegacyTx)
				require.True(t, ok)
				require.Equal(t, "1", legacy.ChainID.String())
				require.Equal(t, "2000000000", legacy.GasPrice.String())
				require.Equal(t, "1", info.ChainID.String())
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var info TransactionInfo
			require.NoError(t, json.Unmarshal([]byte(tc.raw), &info))
			require.True(t, info.Found())
			require.NotEmpty(t, info.Raw)
			hash, err := info.Tx.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(info.Hash))
			if tc.sender != "" {
				sender, err := info.Tx.Sender()
				require.NoError(t, err)
				require.True(t, sender.Equal(types.MustNewAddressFromHex(tc.sender)))
			}
			tc.check(t, &info)
		})
	}
}

func TestTransactionInfoAcceptsProviderVariants(t *testing.T) {
	var legacy TransactionInfo
	require.NoError(t, json.Unmarshal([]byte(`{"chainId":"0x1","nonce":"0x0","gasPrice":"0x77359400","gas":"0x5208","to":"0x1ccca1468c8efc284c95255dba892a605f4298f3","value":"0x43828961a5cc00","input":"0x","r":"0x18a64ed405fa4176e795c7758377af1db02b7c65132a8e74444d10e49256449","s":"0x13591cbb52554b58ebeaad4f3a864cf0c0f04d3266e3e2f2602b98817465e987","v":"0x25"}`), &legacy))
	require.Equal(t, uint8(0), legacy.Type)
	require.False(t, legacy.Mined())
	hash, err := legacy.Tx.Hash()
	require.NoError(t, err)
	require.Equal(t, "0xd6017b2e16a8420f2a12047eedb7fbfc501adba2ea6958adf9785bc9a436a5fc", hash.String())

	var setCode TransactionInfo
	require.NoError(t, json.Unmarshal([]byte(`{"accessList":[],"authorizationList":[{"address":"0xca11bde05977b3631167028862be2a173976ca11","chainId":"0xaa37dc","nonce":"0x0","r":"0xbf05576f27a640ecbdfa42f26afbbf424edcf8d6041b55057e22a74415adef85","s":"0x7bacef50fb9591c81050fdc9728c34c017443553a03c81349f198ab0635ba8a4","v":"0x0"}],"chainId":"0xaa37dc","gas":"0xed3a","input":"0x42cbb15c","maxFeePerGas":"0x1314c4","maxPriorityFeePerGas":"0x1312d0","nonce":"0x91","r":"0x8219698ad2473e022b1b6b76ffd20c700f565b0d22c7a515d65a5f397421a0f0","s":"0x3308c8c7a9d2f3f57cb33d4ceca68585af72c4881d1cb9dd87615ed7790291f5","to":"0xa24a15724b7bd3e218d935049ac37939849060c2","type":"0x4","v":"0x0","value":"0x0"}`), &setCode))
	hash, err = setCode.Tx.Hash()
	require.NoError(t, err)
	require.Equal(t, "0x3309648f6bc5bd69ef09e674bb34596516eea51e30613c6e3773a0fb2f312143", hash.String())

	var typedWithoutFee TransactionInfo
	require.ErrorContains(t, json.Unmarshal([]byte(`{"nonce":"0x0","gas":"0x5208","input":"0x","value":"0x0","r":"0x1","s":"0x1","v":"0x25"}`), &typedWithoutFee), "core: transaction: missing type")
	require.False(t, typedWithoutFee.Found())
}

func TestTransactionInfoKeepsOtherTypesWithoutTx(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw  string
	}{
		{"access list type", `{"type":"0x1","chainId":"0x1","nonce":"0x1","gas":"0x5208","gasPrice":"0x2","to":"0xdc18dc84d6414bfb712a631798c5cf014dab9afd","value":"0x0","input":"0x","accessList":[{"address":"0xdc18dc84d6414bfb712a631798c5cf014dab9afd","storageKeys":["0x0000000000000000000000000000000000000000000000000000000000000001"]}],"r":"0x1","s":"0x1","yParity":"0x0"}`},
		{"blob type", `{"type":"0x3","chainId":"0x1","nonce":"0x1","gas":"0x5208","maxFeePerGas":"0x2","maxPriorityFeePerGas":"0x1","maxFeePerBlobGas":"0x9","blobVersionedHashes":["0x01a915e4d060149eb4365960e6a7a45f334393093061116b197e3240065ff2d8"],"to":"0xdc18dc84d6414bfb712a631798c5cf014dab9afd","value":"0x0","input":"0x","accessList":[],"r":"0x1","s":"0x1","yParity":"0x0"}`},
		{"OP deposit", `{"type":"0x7e","sourceHash":"0x77d7a0e7e1d2a0e6d1f8c0c0a7e0d7b2d1f0e0c0a7e0d7b2d1f0e0c0a7e0d7b2","from":"0xdeaddeaddeaddeaddeaddeaddeaddeaddead0001","to":"0x4200000000000000000000000000000000000015","mint":"0x0","value":"0x0","gas":"0xf4240","input":"0x098999be","nonce":"0x59c1a0f","depositReceiptVersion":"0x1","hash":"0x88cced1e8bb819d3772f3d17895d8cb04bf0beacf525a05d6386f6f22775dd4e","blockHash":"0x1111111111111111111111111111111111111111111111111111111111111111","blockNumber":"0x43f6ed6","transactionIndex":"0x0"}`},
	} {
		var info TransactionInfo
		require.NoError(t, json.Unmarshal([]byte(tc.raw), &info), tc.name)
		require.True(t, info.Found(), tc.name)
		require.Nil(t, info.Tx, tc.name)
		require.NotEmpty(t, info.Raw, tc.name)
	}

	var blob TransactionInfo
	require.NoError(t, json.Unmarshal([]byte(`{"type":"0x3","chainId":"0x1","nonce":"0x1","gas":"0x5208","maxFeePerGas":"0x2","maxPriorityFeePerGas":"0x1","maxFeePerBlobGas":"0x9","blobVersionedHashes":["0x01a915e4d060149eb4365960e6a7a45f334393093061116b197e3240065ff2d8"],"to":"0xdc18dc84d6414bfb712a631798c5cf014dab9afd","value":"0x0","input":"0x","accessList":[],"r":"0x1","s":"0x1","yParity":"0x0"}`), &blob))
	require.Equal(t, uint8(3), blob.Type)
	require.Equal(t, "9", blob.MaxFeePerBlobGas.String())
	require.Len(t, blob.BlobVersionedHashes, 1)

	var deposit TransactionInfo
	require.NoError(t, json.Unmarshal([]byte(`{"type":"0x7e","from":"0xdeaddeaddeaddeaddeaddeaddeaddeaddead0001","to":"0x4200000000000000000000000000000000000015","value":"0x0","gas":"0xf4240","input":"0x098999be","nonce":"0x59c1a0f","blockHash":"0x1111111111111111111111111111111111111111111111111111111111111111","blockNumber":"0x43f6ed6","transactionIndex":"0x0"}`), &deposit))
	require.Equal(t, uint8(0x7e), deposit.Type)
	require.True(t, deposit.Mined())
	require.Equal(t, []byte{0x09, 0x89, 0x99, 0xbe}, deposit.Input)
}

func TestTransactionInfoRejectsMalformed(t *testing.T) {
	base := `{"accessList":[],"chainId":"0xaa37dc","gas":"0x5208","input":"0x","maxFeePerGas":"0xf4434","maxPriorityFeePerGas":"0xf4240","nonce":"0x0","r":"0xe91ef180de596ed9fcc2a8a85c93f8cc5ad2f4c3d202d5516c10c5f3bc89af8b","s":"0x49d12b570594b02dc72c494480fa23f1c0e205afafde1adfbfbb276aa56cb1fd","to":"0xdc18dc84d6414bfb712a631798c5cf014dab9afd","type":"0x2","yParity":"0x1","value":"0x3e8"}`
	for _, tc := range []struct {
		name    string
		mutate  func(raw map[string]any)
		wantErr string
	}{
		{"missing type", func(raw map[string]any) { delete(raw, "type") }, "core: transaction: missing type"},
		{"missing nonce", func(raw map[string]any) { delete(raw, "nonce") }, "core: transaction: missing nonce"},
		{"bad gas", func(raw map[string]any) { raw["gas"] = "0xzz" }, "core: transaction: gas: "},
		{"missing input", func(raw map[string]any) { delete(raw, "input") }, "core: transaction: missing input"},
		{"to wrong type", func(raw map[string]any) { raw["to"] = 1 }, "core: transaction: "},
		{"missing fee cap", func(raw map[string]any) { delete(raw, "maxFeePerGas") }, "core: transaction: missing maxFeePerGas"},
		{"parity 2", func(raw map[string]any) { raw["yParity"] = "0x2" }, "core: transaction: yParity 2 is neither 0 nor 1"},
		{"falls back to v", func(raw map[string]any) { delete(raw, "yParity"); raw["v"] = "0x5" }, "core: transaction: v 5 is neither 0 nor 1"},
		{"v disagrees with yParity", func(raw map[string]any) { raw["v"] = "0x0" }, "core: transaction: v 0 does not match yParity 1"},
		{"bad v next to yParity", func(raw map[string]any) { raw["v"] = "0xzz" }, "core: transaction: v: "},
		{"authorization v disagrees with yParity", func(raw map[string]any) {
			raw["type"] = "0x4"
			raw["to"] = "0x1111111111111111111111111111111111111111"
			raw["authorizationList"] = []any{map[string]any{
				"chainId": "0x1", "address": "0x2222222222222222222222222222222222222222", "nonce": "0x0",
				"yParity": "0x0", "v": "0x1", "r": "0x1", "s": "0x2",
			}}
		}, "core: transaction: authorizationList[0]: v 1 does not match yParity 0"},
		{"access list wrong type", func(raw map[string]any) { raw["accessList"] = "x" }, "core: transaction: "},
		{"access list missing address", func(raw map[string]any) { raw["accessList"] = []any{map[string]any{}} }, "core: transaction: core: accessList[0]: missing address"},
		{"type-4 without authorization list", func(raw map[string]any) { raw["type"] = "0x4" }, "core: transaction: missing authorizationList"},
		{"legacy invalid v", func(raw map[string]any) { raw["type"] = "0x0"; raw["gasPrice"] = "0x1"; raw["v"] = "0x1" }, "core: transaction: invalid v 1"},
		{"legacy v 35 means chain id 0", func(raw map[string]any) { raw["type"] = "0x0"; raw["gasPrice"] = "0x1"; raw["v"] = "0x23" }, "core: transaction: invalid v 35"},
		{"legacy v 36 means chain id 0", func(raw map[string]any) { raw["type"] = "0x0"; raw["gasPrice"] = "0x1"; raw["v"] = "0x24" }, "core: transaction: invalid v 36"},
		{"legacy v 34", func(raw map[string]any) { raw["type"] = "0x0"; raw["gasPrice"] = "0x1"; raw["v"] = "0x22" }, "core: transaction: invalid v 34"},
		{"type over a byte", func(raw map[string]any) { raw["type"] = "0x100" }, "core: transaction: type 0x100 exceeds 0xff"},
	} {
		var raw map[string]any
		require.NoError(t, json.Unmarshal([]byte(base), &raw), tc.name)
		tc.mutate(raw)
		data, err := json.Marshal(raw)
		require.NoError(t, err, tc.name)

		var info TransactionInfo
		require.ErrorContains(t, json.Unmarshal(data, &info), tc.wantErr, tc.name)
		require.False(t, info.Found(), tc.name)
	}
}

func TestTransactionInfoNullResets(t *testing.T) {
	var info TransactionInfo
	require.NoError(t, json.Unmarshal([]byte(`{"type":"0x7e","from":"0xdeaddeaddeaddeaddeaddeaddeaddeaddead0001","value":"0x0","gas":"0x1","input":"0x","nonce":"0x1","blockHash":"0x1111111111111111111111111111111111111111111111111111111111111111","blockNumber":"0x1"}`), &info))
	require.True(t, info.Mined())

	require.NoError(t, json.Unmarshal([]byte(`null`), &info))
	require.False(t, info.Found())
	require.False(t, info.Mined())

	var nilInfo *TransactionInfo
	require.False(t, nilInfo.Found())
	require.False(t, nilInfo.Mined())
}

func TestTransactionInfoTxSharesNoMemoryWithFields(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw  string
	}{
		{"type-4 sponsored delegation on OP Sepolia", `{"accessList":[],"authorizationList":[{"address":"0xca11bde05977b3631167028862be2a173976ca11","chainId":"0xaa37dc","nonce":"0x0","r":"0xbf05576f27a640ecbdfa42f26afbbf424edcf8d6041b55057e22a74415adef85","s":"0x7bacef50fb9591c81050fdc9728c34c017443553a03c81349f198ab0635ba8a4","yParity":"0x0"}],"blockHash":"0x8f0b7c4b4d1ea0d6f0f0f2b2e2a4d6c8a0b2c4d6e8f0a2b4c6d8e0f2a4b6c8d0","blockNumber":"0x31d4f6e","chainId":"0xaa37dc","from":"0x833e1d0b8bc979d49d57b65dcf18364694b16d52","gas":"0xed3a","gasPrice":"0x1313ca","input":"0x42cbb15c","maxFeePerGas":"0x1314c4","maxPriorityFeePerGas":"0x1312d0","nonce":"0x91","r":"0x8219698ad2473e022b1b6b76ffd20c700f565b0d22c7a515d65a5f397421a0f0","s":"0x3308c8c7a9d2f3f57cb33d4ceca68585af72c4881d1cb9dd87615ed7790291f5","to":"0xa24a15724b7bd3e218d935049ac37939849060c2","transactionIndex":"0x3","type":"0x4","v":"0x0","value":"0x0","yParity":"0x0","hash":"0x3309648f6bc5bd69ef09e674bb34596516eea51e30613c6e3773a0fb2f312143"}`},
		{"type-2 transfer on OP Sepolia", `{"accessList":[],"blockNumber":"0x31d4f63","chainId":"0xaa37dc","gas":"0x5208","gasPrice":"0xf433a","input":"0x","maxFeePerGas":"0xf4434","maxPriorityFeePerGas":"0xf4240","nonce":"0x0","r":"0xe91ef180de596ed9fcc2a8a85c93f8cc5ad2f4c3d202d5516c10c5f3bc89af8b","s":"0x49d12b570594b02dc72c494480fa23f1c0e205afafde1adfbfbb276aa56cb1fd","to":"0xdc18dc84d6414bfb712a631798c5cf014dab9afd","type":"0x2","v":"0x1","value":"0x3e8","yParity":"0x1","hash":"0x1ebfb8e6f81a2919793072fc5edd7905f5e3eb9d8224623024b0ef8a1e9dc687"}`},
		{"legacy EIP-155 transfer on Ethereum", `{"type":"0x0","chainId":"0x1","nonce":"0x0","gasPrice":"0x77359400","gas":"0x5208","to":"0x1ccca1468c8efc284c95255dba892a605f4298f3","value":"0x43828961a5cc00","input":"0x","r":"0x18a64ed405fa4176e795c7758377af1db02b7c65132a8e74444d10e49256449","s":"0x13591cbb52554b58ebeaad4f3a864cf0c0f04d3266e3e2f2602b98817465e987","v":"0x25","hash":"0xd6017b2e16a8420f2a12047eedb7fbfc501adba2ea6958adf9785bc9a436a5fc","blockNumber":"0x1953a4f","from":"0xa03ac821f0c60ed1ddafa8f11a539e3543ff71c6"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var info TransactionInfo
			require.NoError(t, json.Unmarshal([]byte(tc.raw), &info))
			before, err := info.Tx.Hash()
			require.NoError(t, err)

			info.Value.SetInt64(45)
			if len(info.Input) > 0 {
				info.Input[0] ^= 0xff
			}
			if info.GasPrice != nil {
				info.GasPrice.SetInt64(9)
			}
			if info.ChainID != nil {
				info.ChainID.SetInt64(9)
			}
			if info.MaxFeePerGas != nil {
				info.MaxFeePerGas.SetInt64(9)
				info.MaxPriorityFeePerGas.SetInt64(9)
			}
			if len(info.AuthorizationList) > 0 {
				info.AuthorizationList[0].Nonce = 99
			}
			to := info.To.Copy()
			info.To.SetBytes([]byte{0x42})

			after, err := info.Tx.Hash()
			require.NoError(t, err)
			require.True(t, after.Equal(before))

			switch tx := info.Tx.(type) {
			case *LegacyTx:
				require.True(t, tx.To.Equal(to))
				tx.To.SetBytes([]byte{0x43})
			case *DynamicFeeTx:
				require.True(t, tx.To.Equal(to))
				tx.To.SetBytes([]byte{0x43})
			case *SetCodeTx:
				require.True(t, tx.To.Equal(to))
				tx.To.SetBytes([]byte{0x43})
			}
			require.Equal(t, "0x0000000000000000000000000000000000000042", info.To.String())
		})
	}
}

func TestTransactionInfoKeepsContractCreationAndUnsupportedTo(t *testing.T) {
	creation := `{"type":"0x0","chainId":"0x1","nonce":"0x0","gasPrice":"0x77359400","gas":"0x5208","to":null,"value":"0x0","input":"0x6000","r":"0x18a64ed405fa4176e795c7758377af1db02b7c65132a8e74444d10e49256449","s":"0x13591cbb52554b58ebeaad4f3a864cf0c0f04d3266e3e2f2602b98817465e987","v":"0x25"}`
	var info TransactionInfo
	require.NoError(t, json.Unmarshal([]byte(creation), &info))
	require.Nil(t, info.To)
	legacy, ok := info.Tx.(*LegacyTx)
	require.True(t, ok)
	require.Nil(t, legacy.To)

	blob := `{"type":"0x3","chainId":"0x1","nonce":"0x0","gas":"0x5208","to":"0x1ccca1468c8efc284c95255dba892a605f4298f3","value":"0x0","input":"0x","maxFeePerGas":"0x1","maxPriorityFeePerGas":"0x1","maxFeePerBlobGas":"0x1","blobVersionedHashes":[],"r":"0x1","s":"0x1","yParity":"0x0"}`
	var other TransactionInfo
	require.NoError(t, json.Unmarshal([]byte(blob), &other))
	require.Nil(t, other.Tx)
	require.Equal(t, "0x1ccca1468c8efc284c95255dba892a605f4298f3", strings.ToLower(other.To.String()))
}

func TestTransactionInfoReusedReceiverKeepsNoStaleFields(t *testing.T) {
	signed := `{"accessList":[],"blockHash":"0xabababababababababababababababababababababababababababababababab","blockNumber":"0x31d4f63","transactionIndex":"0x0","chainId":"0xaa37dc","gas":"0x5208","gasPrice":"0xf433a","input":"0x","maxFeePerGas":"0xf4434","maxPriorityFeePerGas":"0xf4240","nonce":"0x0","r":"0xe91ef180de596ed9fcc2a8a85c93f8cc5ad2f4c3d202d5516c10c5f3bc89af8b","s":"0x49d12b570594b02dc72c494480fa23f1c0e205afafde1adfbfbb276aa56cb1fd","to":"0xdc18dc84d6414bfb712a631798c5cf014dab9afd","type":"0x2","v":"0x1","value":"0x3e8","yParity":"0x1","hash":"0x1ebfb8e6f81a2919793072fc5edd7905f5e3eb9d8224623024b0ef8a1e9dc687"}`
	bad := `{"type":"0x2","gas":"0xzz","value":"0x0","input":"0x","nonce":"0x1"}`
	deposit := `{"type":"0x7e","from":"0xdeaddeaddeaddeaddeaddeaddeaddeaddead0001","value":"0x0","gas":"0x1","input":"0x","nonce":"0x1"}`

	var info TransactionInfo
	require.NoError(t, json.Unmarshal([]byte(signed), &info))
	require.True(t, info.Mined())
	require.Error(t, json.Unmarshal([]byte(bad), &info))
	require.True(t, info.Mined())
	require.IsType(t, &DynamicFeeTx{}, info.Tx)
	require.JSONEq(t, signed, string(info.Raw))

	require.NoError(t, json.Unmarshal([]byte(deposit), &info))
	require.Equal(t, uint8(0x7e), info.Type)
	require.False(t, info.Mined())
	require.Nil(t, info.Tx)
	require.Nil(t, info.Hash)
	require.Nil(t, info.BlockHash)
	require.JSONEq(t, deposit, string(info.Raw))
}
