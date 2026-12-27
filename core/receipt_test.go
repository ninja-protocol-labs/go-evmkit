package core

import (
	"encoding/json/v2"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestReceiptUnmarshalStatus(t *testing.T) {
	cases := []struct {
		status  string
		want    bool
		wantErr string
	}{
		{`"0x1"`, true, ""},
		{`"0x0"`, false, ""},
		{`"0x01"`, true, ""},
		{`"0x00"`, false, ""},
		{`"0x2"`, false, "core: receipt: status 0x2 is neither 0x0 nor 0x1"},
		{`"0xff"`, false, "core: receipt: status 0xff is neither 0x0 nor 0x1"},
		{`"0x100"`, false, "core: receipt: status 0x100 is neither 0x0 nor 0x1"},
		{`"0xffffffffffffffff"`, false, "core: receipt: status 0xffffffffffffffff is neither 0x0 nor 0x1"},
		{`"0x10000000000000001"`, false, "core: receipt: status: "},
		{`""`, false, "core: receipt: status: "},
		{`"1"`, true, ""},
		{`"0xg"`, false, "core: receipt: status: "},
		{`1`, false, "core: receipt: "},
		{`null`, false, "core: receipt: missing status"},
	}
	for _, c := range cases {
		data := fmt.Sprintf(`{"transactionHash":%q,"blockHash":%q,"blockNumber":"0x10","gasUsed":"0x5208","logs":[],"status":%s}`,
			Keccak256([]byte("tx")).String(), Keccak256([]byte("block")).String(), c.status)

		var r Receipt
		err := json.Unmarshal([]byte(data), &r)
		if c.wantErr == "" {
			require.NoError(t, err, c.status)
			require.Equal(t, c.want, r.Status, c.status)
			require.True(t, r.Mined(), c.status)
			require.Equal(t, c.want, r.Success(), c.status)
			continue
		}
		require.ErrorContains(t, err, c.wantErr, c.status)
		require.False(t, r.Mined(), c.status)
	}
}

func TestReceiptUnmarshalEffectiveGasPrice(t *testing.T) {
	cases := []struct {
		price   string
		want    string
		wantErr string
	}{
		{`"0x5b8d80"`, "6000000", ""},
		{`"0x0"`, "0", ""},
		{`"0xffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"`, "115792089237316195423570985008687907853269984665640564039457584007913129639935", ""},
		{`null`, "", ""},
		{`"0xg"`, "", "core: receipt: effectiveGasPrice: "},
		{`""`, "", "core: receipt: effectiveGasPrice: "},
		{`1`, "", "core: receipt: "},
	}
	for _, c := range cases {
		data := fmt.Sprintf(`{"transactionHash":%q,"blockHash":%q,"blockNumber":"0x10","status":"0x1","gasUsed":"0x5208","logs":[],"effectiveGasPrice":%s}`,
			Keccak256([]byte("tx")).String(), Keccak256([]byte("block")).String(), c.price)

		var r Receipt
		err := json.Unmarshal([]byte(data), &r)
		if c.wantErr != "" {
			require.ErrorContains(t, err, c.wantErr, c.price)
			continue
		}
		require.NoError(t, err, c.price)
		if c.want == "" {
			require.Nil(t, r.EffectiveGasPrice, c.price)
			continue
		}
		require.Equal(t, c.want, r.EffectiveGasPrice.String(), c.price)
	}
}

func TestReceiptUnmarshalAllFields(t *testing.T) {
	txHash := Keccak256([]byte("tx"))
	blockHash := Keccak256([]byte("block"))
	topic := Keccak256([]byte("topic"))
	data := fmt.Sprintf(`{
		"type":"0x3",
		"transactionHash":%q,
		"transactionIndex":"0x2",
		"blockHash":%q,
		"blockNumber":"0x10",
		"from":"0x00000000000000000000000000000000000000aa",
		"to":"0x00000000000000000000000000000000000000bb",
		"status":"0x1",
		"cumulativeGasUsed":"0x10000",
		"gasUsed":"0x5208",
		"effectiveGasPrice":"0x3b9aca00",
		"contractAddress":null,
		"logsBloom":"0x0102",
		"blobGasUsed":"0x20000",
		"blobGasPrice":"0x1",
		"l1Fee":"0x99",
		"logs":[{
			"address":"0x00000000000000000000000000000000000000cc",
			"topics":[%q],
			"data":"0xdead",
			"blockHash":%q,
			"blockNumber":"0x10",
			"blockTimestamp":"0x6553f100",
			"transactionHash":%q,
			"transactionIndex":"0x2",
			"logIndex":"0x5",
			"removed":false
		}]
	}`, txHash.String(), blockHash.String(), topic.String(), blockHash.String(), txHash.String())

	var r Receipt
	require.NoError(t, json.Unmarshal([]byte(data), &r))
	require.Equal(t, uint8(3), r.Type)
	require.True(t, r.TxHash.Equal(txHash))
	require.Equal(t, uint64(2), r.TransactionIndex)
	require.True(t, r.BlockHash.Equal(blockHash))
	require.Equal(t, uint64(16), r.BlockNumber)
	require.True(t, r.From.Equal(types.MustNewAddressFromHex("0x00000000000000000000000000000000000000aa")))
	require.True(t, r.To.Equal(types.MustNewAddressFromHex("0x00000000000000000000000000000000000000bb")))
	require.True(t, r.Success())
	require.Equal(t, uint64(0x10000), r.CumulativeGasUsed)
	require.Equal(t, uint64(21000), r.GasUsed)
	require.Equal(t, "1000000000", r.EffectiveGasPrice.String())
	require.Nil(t, r.ContractAddress)
	require.Equal(t, []byte{0x01, 0x02}, r.LogsBloom)
	require.Equal(t, uint64(0x20000), r.BlobGasUsed)
	require.Equal(t, "1", r.BlobGasPrice.String())
	require.JSONEq(t, data, string(r.Raw))

	require.Len(t, r.Logs, 1)
	l := r.Logs[0]
	require.True(t, l.Address.Equal(types.MustNewAddressFromHex("0x00000000000000000000000000000000000000cc")))
	require.Len(t, l.Topics, 1)
	require.True(t, l.Topics[0].Equal(topic))
	require.Equal(t, []byte{0xde, 0xad}, l.Data)
	require.True(t, l.BlockHash.Equal(blockHash))
	require.Equal(t, uint64(16), l.BlockNumber)
	require.Equal(t, uint64(0x6553f100), l.BlockTimestamp)
	require.True(t, l.TxHash.Equal(txHash))
	require.Equal(t, uint64(2), l.TransactionIndex)
	require.Equal(t, uint64(5), l.LogIndex)
	require.False(t, l.Removed)
	require.NotEmpty(t, l.Raw)
}

func TestReceiptUnmarshalNullResets(t *testing.T) {
	data := fmt.Sprintf(`{"transactionHash":%q,"blockHash":%q,"blockNumber":"0x10","status":"0x1","gasUsed":"0x5208","logs":[]}`,
		Keccak256([]byte("tx")).String(), Keccak256([]byte("block")).String())

	var r Receipt
	require.NoError(t, json.Unmarshal([]byte(data), &r))
	require.True(t, r.Mined())

	require.NoError(t, json.Unmarshal([]byte(`null`), &r))
	require.False(t, r.Mined())
	require.False(t, r.Success())
	require.Nil(t, r.Raw)

	var nilReceipt *Receipt
	require.False(t, nilReceipt.Mined())
	require.False(t, nilReceipt.Success())
}

func TestReceiptUnmarshalRejectsInconsistentLogs(t *testing.T) {
	txHash := Keccak256([]byte("tx")).String()
	blockHash := Keccak256([]byte("block")).String()
	other := Keccak256([]byte("other")).String()
	cases := []struct {
		log     string
		wantErr string
	}{
		{fmt.Sprintf(`{"address":"0x00000000000000000000000000000000000000cc","topics":[],"data":"0x","blockNumber":"0x10","transactionHash":%q,"logIndex":"0x0"}`, other), "core: receipt: logs[0]: transactionHash "},
		{fmt.Sprintf(`{"address":"0x00000000000000000000000000000000000000cc","topics":[],"data":"0x","blockNumber":"0x11","transactionHash":%q,"logIndex":"0x0"}`, txHash), "core: receipt: logs[0]: blockNumber 17, not 16"},
		{fmt.Sprintf(`{"address":"0x00000000000000000000000000000000000000cc","topics":[],"data":"0x","blockHash":%q,"blockNumber":"0x10","transactionHash":%q,"logIndex":"0x0"}`, other, txHash), "core: receipt: logs[0]: blockHash "},
		{fmt.Sprintf(`{"topics":[],"data":"0x","blockNumber":"0x10","transactionHash":%q,"logIndex":"0x0"}`, txHash), "core: log: missing address"},
		{fmt.Sprintf(`{"address":"0x00000000000000000000000000000000000000cc","data":"0x","blockNumber":"0x10","transactionHash":%q,"logIndex":"0x0"}`, txHash), "core: log: missing topics"},
		{fmt.Sprintf(`{"address":"0x00000000000000000000000000000000000000cc","topics":[],"blockNumber":"0x10","transactionHash":%q,"logIndex":"0x0"}`, txHash), "core: log: missing data"},
		{fmt.Sprintf(`{"address":"0x00000000000000000000000000000000000000cc","topics":[],"data":"0x","blockNumber":"0x10","transactionHash":%q}`, txHash), "core: log: missing logIndex"},
	}
	for _, c := range cases {
		data := fmt.Sprintf(`{"transactionHash":%q,"blockHash":%q,"blockNumber":"0x10","status":"0x1","gasUsed":"0x5208","logs":[%s]}`, txHash, blockHash, c.log)

		var r Receipt
		require.ErrorContains(t, json.Unmarshal([]byte(data), &r), c.wantErr, c.log)
		require.False(t, r.Mined(), c.log)
	}
}

func TestReceiptReusedReceiverKeepsNoStaleFields(t *testing.T) {
	txHash := Keccak256([]byte("tx"))
	blockHash := Keccak256([]byte("block"))
	full := fmt.Sprintf(`{"type":"0x3","transactionHash":%q,"blockHash":%q,"blockNumber":"0x10","to":"0x00000000000000000000000000000000000000bb","status":"0x1","gasUsed":"0x5208","effectiveGasPrice":"0x3b9aca00","blobGasUsed":"0x20000","blobGasPrice":"0x1","logs":[{"address":"0x00000000000000000000000000000000000000cc","topics":[],"data":"0x","blockHash":%q,"blockNumber":"0x10","transactionHash":%q,"transactionIndex":"0x0","logIndex":"0x0","removed":false}]}`,
		txHash.String(), blockHash.String(), blockHash.String(), txHash.String())
	bad := fmt.Sprintf(`{"transactionHash":%q,"blockHash":%q,"blockNumber":"0x11","status":"0x2","gasUsed":"0x1","logs":[]}`, txHash.String(), blockHash.String())
	bare := fmt.Sprintf(`{"transactionHash":%q,"blockHash":%q,"blockNumber":"0x12","status":"0x0","gasUsed":"0x1","logs":[]}`, txHash.String(), blockHash.String())

	var r Receipt
	require.NoError(t, json.Unmarshal([]byte(full), &r))
	require.Error(t, json.Unmarshal([]byte(bad), &r))
	require.Equal(t, uint64(0x10), r.BlockNumber)
	require.True(t, r.Success())
	require.Len(t, r.Logs, 1)
	require.JSONEq(t, full, string(r.Raw))

	require.NoError(t, json.Unmarshal([]byte(bare), &r))
	require.Equal(t, uint64(0x12), r.BlockNumber)
	require.False(t, r.Success())
	require.Zero(t, r.Type)
	require.Nil(t, r.To)
	require.Nil(t, r.EffectiveGasPrice)
	require.Nil(t, r.BlobGasPrice)
	require.Zero(t, r.BlobGasUsed)
	require.Empty(t, r.Logs)
	require.JSONEq(t, bare, string(r.Raw))
}
