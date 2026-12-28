package rpc

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestETHSimulateV1Params(t *testing.T) {
	payload := NewSimulateRequest()
	var result []SimulatedBlock

	e := ETHSimulateV1("1", payload, "0x10", &result)
	require.Equal(t, "1", e.ID)
	require.Equal(t, MethodETHSimulateV1, e.Method)
	require.Equal(t, "eth_simulateV1", e.Method)
	require.Equal(t, []any{payload, "0x10"}, e.Params)
	require.Same(t, &result, e.Result)
}

func TestClientSendsSimulateV1PayloadAndDecodesBlocks(t *testing.T) {
	owner := types.MustNewAddressFromHex("0x8888888888888888888888888888888888888888")
	token := types.MustNewAddressFromHex("0x9999999999999999999999999999999999999999")
	var slot, value [32]byte
	slot[31] = 0x01
	value[31] = 0x2a
	override := NewStateOverride().WithCode(token, []byte{0x00}).WithStateDiff(token, slot, value)
	number, timestamp := uint64(0x11), uint64(0x6750a1b3)

	var gotMethod string
	var gotParams []json.RawMessage
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     string            `json:"id"`
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
		gotMethod = req.Method
		gotParams = req.Params
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"` + req.ID + `","result":[{"number":"0x11","hash":"0xabababababababababababababababababababababababababababababababab","parentHash":"0x4444444444444444444444444444444444444444444444444444444444444444","timestamp":"0x6750a1b3","gasLimit":"0x1c9c380","gasUsed":"0x11412","baseFeePerGas":"0x7","miner":"0x0000000000000000000000000000000000000000","transactions":["0x1111111111111111111111111111111111111111111111111111111111111111","0x2222222222222222222222222222222222222222222222222222222222222222"],"calls":[` +
			`{"status":"0x1","gasUsed":"0xb4a8","returnData":"0x0000000000000000000000000000000000000000000000000000000000000001","logs":[{"address":"0x9999999999999999999999999999999999999999","topics":["0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925"],"data":"0x","blockNumber":"0x11","blockHash":"0xabababababababababababababababababababababababababababababababab","transactionHash":"0x1111111111111111111111111111111111111111111111111111111111111111","transactionIndex":"0x0","logIndex":"0x0"}]},` +
			`{"status":"0x0","gasUsed":"0x5f6a","returnData":"0x","logs":[],"error":{"code":3,"message":"execution reverted","data":"0xfb8f41b2"}}` +
			`]}]}`))
	}))
	defer srv.Close()

	payload := NewSimulateRequest(*NewSimulateBlock(
		*NewCallArgs(owner.String(), "", "0x095ea7b3").WithTo(token.String()),
		*NewCallArgs(owner.String(), "", "0x23b872dd").WithTo(token.String()),
	).WithBlockOverrides(NewBlockOverrides().WithNumber(number).WithTime(timestamp).WithBaseFeePerGas(big.NewInt(7))).WithStateOverrides(override)).WithTraceTransfers()
	var result []SimulatedBlock
	require.NoError(t, NewClient(srv.URL).Call(t.Context(), ETHSimulateV1("sim", payload, BlockTagLatest, &result)))

	require.Equal(t, MethodETHSimulateV1, gotMethod)
	require.Len(t, gotParams, 2)
	require.JSONEq(t, `{
		"blockStateCalls": [{
			"blockOverrides": {"number": "0x11", "time": "0x6750a1b3", "baseFeePerGas": "0x7"},
			"stateOverrides": {
				"0x9999999999999999999999999999999999999999": {
					"code": "0x00",
					"stateDiff": {"0x0000000000000000000000000000000000000000000000000000000000000001": "0x000000000000000000000000000000000000000000000000000000000000002a"}
				}
			},
			"calls": [
				{"from": "0x8888888888888888888888888888888888888888", "to": "0x9999999999999999999999999999999999999999", "data": "0x095ea7b3"},
				{"from": "0x8888888888888888888888888888888888888888", "to": "0x9999999999999999999999999999999999999999", "data": "0x23b872dd"}
			]
		}],
		"traceTransfers": true
	}`, string(gotParams[0]))
	var gotBlock string
	require.NoError(t, json.Unmarshal(gotParams[1], &gotBlock))
	require.Equal(t, BlockTagLatest, gotBlock)

	require.Len(t, result, 1)
	require.Equal(t, uint64(0x11), result[0].Number)
	require.Equal(t, uint64(0x6750a1b3), result[0].Timestamp)
	require.Zero(t, big.NewInt(7).Cmp(result[0].BaseFeePerGas))
	require.Len(t, result[0].TxHashes, 2)
	require.Len(t, result[0].Calls, 2)
	require.True(t, result[0].Calls[0].Status)
	require.Equal(t, uint64(0xb4a8), result[0].Calls[0].GasUsed)
	require.Equal(t, append(make([]byte, 31), 1), result[0].Calls[0].ReturnData)
	require.Len(t, result[0].Calls[0].Logs, 1)
	require.True(t, result[0].Calls[0].Logs[0].Address.Equal(token))
	require.Nil(t, result[0].Calls[0].Error)
	require.False(t, result[0].Calls[1].Status)
	require.Empty(t, result[0].Calls[1].Logs)
	require.Equal(t, &ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"0xfb8f41b2"`)}, result[0].Calls[1].Error)
	require.True(t, result[0].Calls[1].Error.Reverted())
}

func TestBlockOverridesEncodeSetFieldsOnly(t *testing.T) {
	number, timestamp, gasLimit := uint64(16), uint64(1_700_000_000), uint64(30_000_000)
	data, err := jsonv2.Marshal(NewBlockOverrides().
		WithNumber(number).
		WithTime(timestamp).
		WithGasLimit(gasLimit).
		WithFeeRecipient(types.MustNewAddressFromHex("0x95222290dd7278aa3ddd389cc1e1d165cc4bafe5")).
		WithPrevRandao(types.MustNewHashFromHex("0x2222222222222222222222222222222222222222222222222222222222222222")).
		WithBaseFeePerGas(big.NewInt(1_000_000_000)).
		WithBlobBaseFee(big.NewInt(1)).
		WithWithdrawals([]core.Withdrawal{{Index: 1, ValidatorIndex: 2, Address: types.MustNewAddressFromHex("0xb9d7934878b5fb9610b3fe8a5e441e8fad7e293f"), Amount: 3}}))
	require.NoError(t, err)
	require.JSONEq(t, `{"number":"0x10","time":"0x6553f100","gasLimit":"0x1c9c380","feeRecipient":"0x95222290DD7278Aa3Ddd389Cc1E1d165CC4BAfe5","prevRandao":"0x2222222222222222222222222222222222222222222222222222222222222222","baseFeePerGas":"0x3b9aca00","blobBaseFee":"0x1","withdrawals":[{"index":"0x1","validatorIndex":"0x2","address":"0xB9D7934878B5FB9610B3fE8A5e441e8fad7E293f","amount":"0x3"}]}`, string(data))

	data, err = jsonv2.Marshal(NewBlockOverrides())
	require.NoError(t, err)
	require.JSONEq(t, `{}`, string(data))

	data, err = jsonv2.Marshal(NewSimulateRequest(*NewSimulateBlock()))
	require.NoError(t, err)
	require.JSONEq(t, `{"blockStateCalls":[{"calls":[]}]}`, string(data))

	_, err = jsonv2.Marshal(NewBlockOverrides().WithBaseFeePerGas(big.NewInt(-1)))
	require.ErrorContains(t, err, "rpc: blockOverrides: baseFeePerGas: ")
	_, err = jsonv2.Marshal(NewBlockOverrides().WithWithdrawals([]core.Withdrawal{{Amount: 1}}))
	require.ErrorContains(t, err, "rpc: blockOverrides: withdrawals[0]: address is nil")
}

func TestSimulatedBlockRejectsMalformed(t *testing.T) {
	header := `"number":"0x11","hash":"0xabababababababababababababababababababababababababababababababab","parentHash":"0x4444444444444444444444444444444444444444444444444444444444444444","timestamp":"0x1","gasLimit":"0x1c9c380","gasUsed":"0x0","transactions":[],`
	call := `{"status":"0x1","gasUsed":"0x5208","returnData":"0x","logs":[]}`
	for _, tc := range []struct {
		name    string
		raw     string
		wantErr string
	}{
		{"missing header", `{"calls":[` + call + `]}`, "rpc: simulatedBlock: core: block: missing number"},
		{"missing calls", `{` + strings.TrimSuffix(header, ",") + `}`, "rpc: simulatedBlock: missing calls"},
		{"calls not array", `{` + header + `"calls":"x"}`, "rpc: simulatedBlock: "},
		{"missing status", `{` + header + `"calls":[` + strings.Replace(call, `"status":"0x1",`, ``, 1) + `]}`, "rpc: simulatedBlock: calls[0]: invalid status"},
		{"unknown status", `{` + header + `"calls":[` + strings.Replace(call, `"0x1"`, `"0x2"`, 1) + `]}`, "rpc: simulatedBlock: calls[0]: invalid status"},
		{"missing gasUsed", `{` + header + `"calls":[` + strings.Replace(call, `"gasUsed":"0x5208",`, ``, 1) + `]}`, "rpc: simulatedBlock: calls[0]: missing gasUsed"},
		{"bad gasUsed", `{` + header + `"calls":[` + strings.Replace(call, `"0x5208"`, `"0xzz"`, 1) + `]}`, "rpc: simulatedBlock: calls[0]: gasUsed: "},
		{"missing returnData", `{` + header + `"calls":[` + strings.Replace(call, `"returnData":"0x",`, ``, 1) + `]}`, "rpc: simulatedBlock: calls[0]: missing returnData"},
		{"bad returnData", `{` + header + `"calls":[` + strings.Replace(call, `"returnData":"0x"`, `"returnData":"0xz"`, 1) + `]}`, "rpc: simulatedBlock: calls[0]: returnData: "},
		{"log missing address", `{` + header + `"calls":[` + strings.Replace(call, `"logs":[]`, `"logs":[{"topics":[],"data":"0x","blockNumber":"0x11","transactionHash":"0x1111111111111111111111111111111111111111111111111111111111111111","logIndex":"0x0"}]`, 1) + `]}`, "rpc: simulatedBlock: calls[0]: logs[0]: core: log: missing address"},
		{"success with error", `{` + header + `"calls":[` + strings.Replace(call, `"logs":[]`, `"logs":[],"error":{"code":3,"message":"execution reverted","data":"0x"}`, 1) + `]}`, "rpc: simulatedBlock: calls[0]: status 0x1 with an error"},
	} {
		var b SimulatedBlock
		require.ErrorContains(t, b.UnmarshalJSON([]byte(tc.raw)), tc.wantErr, tc.name)
		require.False(t, b.Found(), tc.name)
	}
}

func TestSimulatedBlockAcceptsErrorWithoutCode(t *testing.T) {
	var b SimulatedBlock
	require.NoError(t, b.UnmarshalJSON([]byte(`{"number":"0x11","hash":"0xabababababababababababababababababababababababababababababababab","parentHash":"0x4444444444444444444444444444444444444444444444444444444444444444","timestamp":"0x1","gasLimit":"0x1c9c380","gasUsed":"0x0","transactions":[],"calls":[{"error":{"message":"execution reverted"},"status":"0x0","gasUsed":"0x8f0d180","returnData":"0xfb8f41b2","logs":[]}]}`)))
	require.Len(t, b.Calls, 1)
	require.False(t, b.Calls[0].Status)
	require.Equal(t, []byte{0xfb, 0x8f, 0x41, 0xb2}, b.Calls[0].ReturnData)
	require.Equal(t, &ResponseError{Message: "execution reverted"}, b.Calls[0].Error)
	require.True(t, b.Calls[0].Error.Reverted())
}

func TestSimulateConstructorsSetEveryField(t *testing.T) {
	number, timestamp := uint64(16), uint64(1_700_000_000)
	override := NewStateOverride()
	overrides := NewBlockOverrides().WithNumber(number).WithTime(timestamp)
	calls := []CallArgs{*NewCallArgs("", "", "0x01"), *NewCallArgs("", "", "0x02")}
	block := NewSimulateBlock(calls...).WithBlockOverrides(overrides).WithStateOverrides(override)
	calls[0].Data = "0xff"

	require.Equal(t, &SimulateBlock{BlockOverrides: overrides, StateOverrides: override, Calls: []CallArgs{*NewCallArgs("", "", "0x01"), *NewCallArgs("", "", "0x02")}}, block)

	blocks := []SimulateBlock{*block, *NewSimulateBlock()}
	payload := NewSimulateRequest(blocks...).WithTraceTransfers().WithValidation().WithReturnFullTransactions()
	blocks[1].Calls = calls

	require.Equal(t, &SimulateRequest{
		BlockStateCalls:        []SimulateBlock{*block, {Calls: []CallArgs{}}},
		TraceTransfers:         true,
		Validation:             true,
		ReturnFullTransactions: true,
	}, payload)
	require.Equal(t, &SimulateRequest{BlockStateCalls: []SimulateBlock{}}, NewSimulateRequest())
	require.Equal(t, &BlockOverrides{}, NewBlockOverrides())
}

func TestSimulateCloneSharesNothing(t *testing.T) {
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	b := NewSimulateBlock(*NewCallArgs("0x1111111111111111111111111111111111111111", "0x1", "0x").WithTo(to.String()).WithAccessList(core.AccessList{{Address: to, StorageKeys: []types.Hash{{}}}})).
		WithBlockOverrides(NewBlockOverrides().WithNumber(5).WithBaseFeePerGas(big.NewInt(7)).WithFeeRecipient(to).WithWithdrawals([]core.Withdrawal{{Index: 1, Address: to}})).
		WithStateOverrides(NewStateOverride().WithBalance(to, big.NewInt(9)))
	shared := NewSimulateRequest(*b)
	cloned := shared.Clone()
	before, err := json.Marshal(cloned)
	require.NoError(t, err)

	b.Calls[0].Value = "0x2"
	b.Calls[0].AccessList[0].StorageKeys[0] = *types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001")
	*b.BlockOverrides.Number = 6
	b.BlockOverrides.BaseFeePerGas.SetInt64(8)
	*b.BlockOverrides.FeeRecipient = *types.MustNewAddressFromHex("0x0000000000000000000000000000000000000001")
	*b.BlockOverrides.Withdrawals[0].Address = *types.MustNewAddressFromHex("0x0000000000000000000000000000000000000002")
	b.StateOverrides.WithBalance(to, big.NewInt(10))

	require.Equal(t, "0x2", shared.BlockStateCalls[0].Calls[0].Value)
	after, err := json.Marshal(cloned)
	require.NoError(t, err)
	require.Equal(t, string(before), string(after))
	require.Nil(t, (*SimulateRequest)(nil).Clone())
	require.Nil(t, (*SimulateBlock)(nil).Clone())
	require.Nil(t, (*BlockOverrides)(nil).Clone())
	require.Nil(t, (*CallArgs)(nil).Clone())
}
