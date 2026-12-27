package core

import (
	"encoding/json/v2"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestBlockDecodesHashesAndHeader(t *testing.T) {
	raw := `{"baseFeePerGas":"0x3b9aca00","blobGasUsed":"0x20000","difficulty":"0x0","excessBlobGas":"0x0","extraData":"0x6265617665726275696c642e6f7267","gasLimit":"0x1c9c380","gasUsed":"0xa410","hash":"0x1111111111111111111111111111111111111111111111111111111111111111","logsBloom":"0x00","miner":"0x95222290dd7278aa3ddd389cc1e1d165cc4bafe5","mixHash":"0x2222222222222222222222222222222222222222222222222222222222222222","nonce":"0x0000000000000000","number":"0x1406f40","parentBeaconBlockRoot":"0x3333333333333333333333333333333333333333333333333333333333333333","parentHash":"0x4444444444444444444444444444444444444444444444444444444444444444","receiptsRoot":"0x5555555555555555555555555555555555555555555555555555555555555555","requestsHash":"0x6666666666666666666666666666666666666666666666666666666666666666","sha3Uncles":"0x1dcc4de8dec75d7aab85b567b6ccd41ad312451b948a7413f0a142fd40d49347","size":"0x2a1","stateRoot":"0x7777777777777777777777777777777777777777777777777777777777777777","timestamp":"0x6750a1b3","transactions":["0x1ebfb8e6f81a2919793072fc5edd7905f5e3eb9d8224623024b0ef8a1e9dc687","0x3309648f6bc5bd69ef09e674bb34596516eea51e30613c6e3773a0fb2f312143"],"transactionsRoot":"0x8888888888888888888888888888888888888888888888888888888888888888","uncles":[],"withdrawals":[{"index":"0x4a1b2c3","validatorIndex":"0x10f2a","address":"0xb9d7934878b5fb9610b3fe8a5e441e8fad7e293f","amount":"0x1198bce"}],"withdrawalsRoot":"0x9999999999999999999999999999999999999999999999999999999999999999","totalDifficulty":"0xc70d815d562d3cfa955"}`

	var b Block
	require.NoError(t, json.Unmarshal([]byte(raw), &b))
	require.True(t, b.Found())
	require.Equal(t, uint64(0x1406f40), b.Number)
	require.Equal(t, "0x1111111111111111111111111111111111111111111111111111111111111111", b.Hash.String())
	require.Equal(t, "0x4444444444444444444444444444444444444444444444444444444444444444", b.ParentHash.String())
	require.Equal(t, uint64(0x6750a1b3), b.Timestamp)
	require.True(t, b.Miner.Equal(types.MustNewAddressFromHex("0x95222290dd7278aa3ddd389cc1e1d165cc4bafe5")))
	require.Equal(t, uint64(30_000_000), b.GasLimit)
	require.Equal(t, uint64(0xa410), b.GasUsed)
	require.Equal(t, "1000000000", b.BaseFeePerGas.String())
	require.Zero(t, b.Difficulty.Sign())
	require.Equal(t, make([]byte, 8), b.Nonce)
	require.Equal(t, []byte("beaverbuild.org"), b.ExtraData)
	require.Equal(t, uint64(0x2a1), b.Size)
	require.Equal(t, uint64(0x20000), b.BlobGasUsed)
	require.Zero(t, b.ExcessBlobGas)
	require.NotNil(t, b.WithdrawalsRoot)
	require.NotNil(t, b.ParentBeaconBlockRoot)
	require.NotNil(t, b.RequestsHash)
	require.Empty(t, b.Uncles)
	require.Len(t, b.TxHashes, 2)
	require.Equal(t, "0x1ebfb8e6f81a2919793072fc5edd7905f5e3eb9d8224623024b0ef8a1e9dc687", b.TxHashes[0].String())
	require.Equal(t, "0x3309648f6bc5bd69ef09e674bb34596516eea51e30613c6e3773a0fb2f312143", b.TxHashes[1].String())
	require.Nil(t, b.Transactions)
	require.Len(t, b.Withdrawals, 1)
	require.Equal(t, uint64(0x4a1b2c3), b.Withdrawals[0].Index)
	require.Equal(t, uint64(0x10f2a), b.Withdrawals[0].ValidatorIndex)
	require.True(t, b.Withdrawals[0].Address.Equal(types.MustNewAddressFromHex("0xb9d7934878b5fb9610b3fe8a5e441e8fad7e293f")))
	require.Equal(t, uint64(0x1198bce), b.Withdrawals[0].Amount)
	require.JSONEq(t, raw, string(b.Raw))
}

func TestBlockDecodesFullTransactions(t *testing.T) {
	raw := `{"number":"0x31d4f63","hash":"0xabababababababababababababababababababababababababababababababab","parentHash":"0x4444444444444444444444444444444444444444444444444444444444444444","timestamp":"0x1","gasLimit":"0x1c9c380","gasUsed":"0x5208","transactions":[{"accessList":[],"blockHash":"0xabababababababababababababababababababababababababababababababab","blockNumber":"0x31d4f63","transactionIndex":"0x0","chainId":"0xaa37dc","gas":"0x5208","gasPrice":"0xf433a","input":"0x","maxFeePerGas":"0xf4434","maxPriorityFeePerGas":"0xf4240","nonce":"0x0","r":"0xe91ef180de596ed9fcc2a8a85c93f8cc5ad2f4c3d202d5516c10c5f3bc89af8b","s":"0x49d12b570594b02dc72c494480fa23f1c0e205afafde1adfbfbb276aa56cb1fd","to":"0xdc18dc84d6414bfb712a631798c5cf014dab9afd","type":"0x2","v":"0x1","value":"0x3e8","yParity":"0x1","hash":"0x1ebfb8e6f81a2919793072fc5edd7905f5e3eb9d8224623024b0ef8a1e9dc687"},{"type":"0x7e","from":"0xdeaddeaddeaddeaddeaddeaddeaddeaddead0001","to":"0x4200000000000000000000000000000000000015","value":"0x0","gas":"0xf4240","input":"0x098999be","nonce":"0x59c1a0f","hash":"0x88cced1e8bb819d3772f3d17895d8cb04bf0beacf525a05d6386f6f22775dd4e","blockHash":"0xabababababababababababababababababababababababababababababababab","blockNumber":"0x31d4f63","transactionIndex":"0x1"}]}`

	var b Block
	require.NoError(t, json.Unmarshal([]byte(raw), &b))
	require.Len(t, b.Transactions, 2)
	require.Len(t, b.TxHashes, 2)
	require.Equal(t, "0x1ebfb8e6f81a2919793072fc5edd7905f5e3eb9d8224623024b0ef8a1e9dc687", b.TxHashes[0].String())
	require.Equal(t, "0x88cced1e8bb819d3772f3d17895d8cb04bf0beacf525a05d6386f6f22775dd4e", b.TxHashes[1].String())
	require.True(t, b.Transactions[0].Mined())
	require.IsType(t, &DynamicFeeTx{}, b.Transactions[0].Tx)
	hash, err := b.Transactions[0].Tx.Hash()
	require.NoError(t, err)
	require.True(t, hash.Equal(&b.TxHashes[0]))
	require.Equal(t, uint8(0x7e), b.Transactions[1].Type)
	require.Nil(t, b.Transactions[1].Tx)
	require.Nil(t, b.BaseFeePerGas)
	require.Nil(t, b.Withdrawals)
}

func TestBlockPendingEmptyAndNull(t *testing.T) {
	var pending Block
	require.NoError(t, json.Unmarshal([]byte(`{"number":"0x10","hash":null,"nonce":null,"miner":null,"parentHash":"0x4444444444444444444444444444444444444444444444444444444444444444","timestamp":"0x1","gasLimit":"0x1","gasUsed":"0x0","transactions":[]}`), &pending))
	require.True(t, pending.Found())
	require.Nil(t, pending.Hash)
	require.Nil(t, pending.Miner)
	require.Nil(t, pending.Nonce)
	require.Empty(t, pending.TxHashes)
	require.Nil(t, pending.Transactions)

	require.NoError(t, json.Unmarshal([]byte(`null`), &pending))
	require.False(t, pending.Found())

	var nilBlock *Block
	require.False(t, nilBlock.Found())
}

func TestBlockRejectsMalformed(t *testing.T) {
	base := `{"number":"0x31d4f63","hash":"0xabababababababababababababababababababababababababababababababab","parentHash":"0x4444444444444444444444444444444444444444444444444444444444444444","timestamp":"0x1","gasLimit":"0x1c9c380","gasUsed":"0x0","transactions":[],"withdrawals":[{"index":"0x1","validatorIndex":"0x2","address":"0xb9d7934878b5fb9610b3fe8a5e441e8fad7e293f","amount":"0x3"}]}`
	tx := `{"type":"0x7e","from":"0xdeaddeaddeaddeaddeaddeaddeaddeaddead0001","value":"0x0","gas":"0x1","input":"0x","nonce":"0x1","hash":"0x88cced1e8bb819d3772f3d17895d8cb04bf0beacf525a05d6386f6f22775dd4e","blockHash":"0xabababababababababababababababababababababababababababababababab","blockNumber":"0x31d4f63"}`
	for _, tc := range []struct {
		name    string
		raw     string
		wantErr string
	}{
		{"missing number", strings.Replace(base, `"number":"0x31d4f63",`, ``, 1), "core: block: missing number"},
		{"missing parentHash", strings.Replace(base, `"parentHash":"0x4444444444444444444444444444444444444444444444444444444444444444",`, ``, 1), "core: block: missing parentHash"},
		{"missing timestamp", strings.Replace(base, `"timestamp":"0x1",`, ``, 1), "core: block: missing timestamp"},
		{"missing transactions", strings.Replace(base, `"transactions":[],`, ``, 1), "core: block: missing transactions"},
		{"bad gasUsed", strings.Replace(base, `"gasUsed":"0x0"`, `"gasUsed":"0xzz"`, 1), "core: block: gasUsed: "},
		{"number not a string", strings.Replace(base, `"number":"0x31d4f63"`, `"number":5`, 1), "core: block: "},
		{"bad hash in list", strings.Replace(base, `"transactions":[]`, `"transactions":["0x12"]`, 1), "core: block: transactions[0]: "},
		{"hash after object", strings.Replace(base, `"transactions":[]`, `"transactions":[`+tx+`,"0x88cced1e8bb819d3772f3d17895d8cb04bf0beacf525a05d6386f6f22775dd4e"]`, 1), "core: block: transactions[1]: string, not a transaction object"},
		{"object after hash", strings.Replace(base, `"transactions":[]`, `"transactions":["0x88cced1e8bb819d3772f3d17895d8cb04bf0beacf525a05d6386f6f22775dd4e",`+tx+`]`, 1), "core: block: transactions[1]: "},
		{"null transaction", strings.Replace(base, `"transactions":[]`, `"transactions":[`+tx+`,null]`, 1), "core: block: transactions[1]: null, not a transaction object"},
		{"transaction without hash", strings.Replace(base, `"transactions":[]`, `"transactions":[`+strings.Replace(tx, `"hash":"0x88cced1e8bb819d3772f3d17895d8cb04bf0beacf525a05d6386f6f22775dd4e",`, ``, 1)+`]`, 1), "core: block: transactions[0]: missing hash"},
		{"transaction from another block hash", strings.Replace(base, `"transactions":[]`, `"transactions":[`+strings.Replace(tx, `"blockHash":"0xabab`, `"blockHash":"0xcdab`, 1)+`]`, 1), "core: block: transactions[0]: blockHash "},
		{"transaction from another block number", strings.Replace(base, `"transactions":[]`, `"transactions":[`+strings.Replace(tx, `"blockNumber":"0x31d4f63"`, `"blockNumber":"0x31d4f64"`, 1)+`]`, 1), "core: block: transactions[0]: blockNumber 52252516, block is 52252515"},
		{"malformed transaction", strings.Replace(base, `"transactions":[]`, `"transactions":[`+strings.Replace(tx, `"nonce":"0x1",`, ``, 1)+`]`, 1), "core: block: transactions[0]: core: transaction: missing nonce"},
		{"withdrawal without amount", strings.Replace(base, `,"amount":"0x3"`, ``, 1), "core: block: withdrawals[0]: missing amount"},
		{"withdrawal bad address", strings.Replace(base, `"address":"0xb9d7934878b5fb9610b3fe8a5e441e8fad7e293f"`, `"address":"0x12"`, 1), "core: block: withdrawals[0]: address: "},
	} {
		var b Block
		require.ErrorContains(t, json.Unmarshal([]byte(tc.raw), &b), tc.wantErr, tc.name)
		require.False(t, b.Found(), tc.name)
	}
}

func TestBlockReusedReceiverKeepsNoStaleFields(t *testing.T) {
	full := `{"number":"0x31d4f63","hash":"0xabababababababababababababababababababababababababababababababab","parentHash":"0x4444444444444444444444444444444444444444444444444444444444444444","timestamp":"0x1","gasLimit":"0x1c9c380","gasUsed":"0x0","baseFeePerGas":"0x7","transactions":["0x1ebfb8e6f81a2919793072fc5edd7905f5e3eb9d8224623024b0ef8a1e9dc687"],"withdrawals":[{"index":"0x1","validatorIndex":"0x2","address":"0xb9d7934878b5fb9610b3fe8a5e441e8fad7e293f","amount":"0x3"}],"withdrawalsRoot":"0x9999999999999999999999999999999999999999999999999999999999999999"}`
	bad := `{"number":"0x31d4f64","hash":"0xabababababababababababababababababababababababababababababababab","parentHash":"0x4444444444444444444444444444444444444444444444444444444444444444","timestamp":"0x2","gasLimit":"0x1c9c380","gasUsed":"0x0","transactions":["0x12"]}`
	bare := `{"number":"0x10","hash":"0xcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcd","parentHash":"0x4444444444444444444444444444444444444444444444444444444444444444","timestamp":"0x3","gasLimit":"0x1","gasUsed":"0x0","transactions":[]}`

	var b Block
	require.NoError(t, json.Unmarshal([]byte(full), &b))
	require.Error(t, json.Unmarshal([]byte(bad), &b))
	require.Equal(t, uint64(0x31d4f63), b.Number)
	require.Len(t, b.TxHashes, 1)
	require.Len(t, b.Withdrawals, 1)
	require.JSONEq(t, full, string(b.Raw))

	require.NoError(t, json.Unmarshal([]byte(bare), &b))
	require.Equal(t, uint64(0x10), b.Number)
	require.Equal(t, uint64(3), b.Timestamp)
	require.Nil(t, b.BaseFeePerGas)
	require.Nil(t, b.Withdrawals)
	require.Nil(t, b.WithdrawalsRoot)
	require.Empty(t, b.TxHashes)
	require.JSONEq(t, bare, string(b.Raw))
}
