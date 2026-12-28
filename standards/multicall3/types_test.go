package multicall3

import (
	"math/big"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestFunctionSelectors(t *testing.T) {
	tests := []struct {
		fn        *abi.Function
		signature string
		selector  string
	}{
		{aggregate, "aggregate((address,bytes)[])", "252dba42"},
		{aggregate3, "aggregate3((address,bool,bytes)[])", "82ad56cb"},
		{aggregate3Value, "aggregate3Value((address,bool,uint256,bytes)[])", "174dea71"},
		{blockAndAggregate, "blockAndAggregate((address,bytes)[])", "c3077fa9"},
		{tryAggregate, "tryAggregate(bool,(address,bytes)[])", "bce38bd7"},
		{tryBlockAndAggregate, "tryBlockAndAggregate(bool,(address,bytes)[])", "399542e9"},
		{getBasefee, "getBasefee()", "3e64a696"},
		{getBlockHash, "getBlockHash(uint256)", "ee82ac5e"},
		{getBlockNumber, "getBlockNumber()", "42cbb15c"},
		{getChainId, "getChainId()", "3408e470"},
		{getCurrentBlockCoinbase, "getCurrentBlockCoinbase()", "a8b0574e"},
		{getCurrentBlockDiff, "getCurrentBlockDifficulty()", "72425d9d"},
		{getCurrentBlockGasLimit, "getCurrentBlockGasLimit()", "86d516e8"},
		{getCurrentBlockTime, "getCurrentBlockTimestamp()", "0f28c97d"},
		{getEthBalance, "getEthBalance(address)", "4d2301cc"},
		{getLastBlockHash, "getLastBlockHash()", "27e86d6e"},
	}

	for _, tt := range tests {
		t.Run(tt.signature, func(t *testing.T) {
			require.Equal(t, tt.signature, tt.fn.Signature())
			sel := tt.fn.Selector()
			require.Equal(t, tt.selector, encoding.Hex.Encode(sel[:]))
		})
	}
}

func TestFunctionsMatchSolidityDeclarations(t *testing.T) {
	const (
		call3  = "(address target, bool allowFailure, bytes callData)"
		result = "(bool success, bytes returnData)"
	)

	parsed, err := abi.ParseFunction("function aggregate3("+call3+"[] calldata calls) external payable returns ("+result+"[] memory returnData)", nil)
	require.NoError(t, err)
	require.Equal(t, aggregate3.Signature(), parsed.Signature())
	require.Equal(t, aggregate3.Outputs(), parsed.Outputs())
}

func TestRequestsValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xcA11bde05977b3631167028862bE2a173976CA11")
	a := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	b := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"aggregate nil", (*AggregateRequest)(nil).Validate(), "invalid request: request is nil"},
		{"aggregate empty", (&AggregateRequest{}).Validate(), "invalid request: contract is nil"},
		{"aggregate nil contract", (&AggregateRequest{Calls: []Call{NewCall(a, nil)}}).Validate(), "invalid request: contract is nil"},
		{"aggregate nil calls", (&AggregateRequest{Contract: contract}).Validate(), "invalid request: calls is empty"},
		{"aggregate empty calls", (&AggregateRequest{Contract: contract, Calls: []Call{}}).Validate(), "invalid request: calls is empty"},
		{"aggregate nil first target", (&AggregateRequest{Contract: contract, Calls: []Call{{}, {}}}).Validate(), "invalid request: calls[0].target is nil"},
		{"aggregate nil second target", (&AggregateRequest{Contract: contract, Calls: []Call{NewCall(a, nil), NewCall(nil, []byte{1})}}).Validate(), "invalid request: calls[1].target is nil"},
		{"aggregate valid", (&AggregateRequest{Contract: contract, Calls: []Call{NewCall(a, nil), NewCall(b, []byte{1})}}).Validate(), ""},
		{"blockAndAggregate nil", (*BlockAndAggregateRequest)(nil).Validate(), "invalid request: request is nil"},
		{"blockAndAggregate empty", (&BlockAndAggregateRequest{}).Validate(), "invalid request: contract is nil"},
		{"blockAndAggregate nil contract", (&BlockAndAggregateRequest{Calls: []Call{NewCall(a, nil)}}).Validate(), "invalid request: contract is nil"},
		{"blockAndAggregate nil calls", (&BlockAndAggregateRequest{Contract: contract}).Validate(), "invalid request: calls is empty"},
		{"blockAndAggregate empty calls", (&BlockAndAggregateRequest{Contract: contract, Calls: []Call{}}).Validate(), "invalid request: calls is empty"},
		{"blockAndAggregate nil first target", (&BlockAndAggregateRequest{Contract: contract, Calls: []Call{{}, {}}}).Validate(), "invalid request: calls[0].target is nil"},
		{"blockAndAggregate nil second target", (&BlockAndAggregateRequest{Contract: contract, Calls: []Call{NewCall(a, nil), NewCall(nil, []byte{1})}}).Validate(), "invalid request: calls[1].target is nil"},
		{"blockAndAggregate valid", (&BlockAndAggregateRequest{Contract: contract, Calls: []Call{NewCall(a, nil), NewCall(b, []byte{1})}}).Validate(), ""},
		{"tryAggregate nil", (*TryAggregateRequest)(nil).Validate(), "invalid request: request is nil"},
		{"tryAggregate empty", (&TryAggregateRequest{}).Validate(), "invalid request: contract is nil"},
		{"tryAggregate nil contract", (&TryAggregateRequest{RequireSuccess: true, Calls: []Call{NewCall(a, nil)}}).Validate(), "invalid request: contract is nil"},
		{"tryAggregate nil calls", (&TryAggregateRequest{Contract: contract, RequireSuccess: true}).Validate(), "invalid request: calls is empty"},
		{"tryAggregate nil first target", (&TryAggregateRequest{Contract: contract, Calls: []Call{{}, {}}}).Validate(), "invalid request: calls[0].target is nil"},
		{"tryAggregate nil second target", (&TryAggregateRequest{Contract: contract, Calls: []Call{NewCall(a, nil), NewCall(nil, nil)}}).Validate(), "invalid request: calls[1].target is nil"},
		{"tryAggregate valid", (&TryAggregateRequest{Contract: contract, RequireSuccess: true, Calls: []Call{NewCall(a, nil)}}).Validate(), ""},
		{"tryAggregate valid without requireSuccess", (&TryAggregateRequest{Contract: contract, Calls: []Call{NewCall(a, nil)}}).Validate(), ""},
		{"tryBlockAndAggregate nil", (*TryBlockAndAggregateRequest)(nil).Validate(), "invalid request: request is nil"},
		{"tryBlockAndAggregate empty", (&TryBlockAndAggregateRequest{}).Validate(), "invalid request: contract is nil"},
		{"tryBlockAndAggregate nil contract", (&TryBlockAndAggregateRequest{RequireSuccess: true, Calls: []Call{NewCall(a, nil)}}).Validate(), "invalid request: contract is nil"},
		{"tryBlockAndAggregate nil calls", (&TryBlockAndAggregateRequest{Contract: contract, RequireSuccess: true}).Validate(), "invalid request: calls is empty"},
		{"tryBlockAndAggregate nil first target", (&TryBlockAndAggregateRequest{Contract: contract, Calls: []Call{{}, {}}}).Validate(), "invalid request: calls[0].target is nil"},
		{"tryBlockAndAggregate nil second target", (&TryBlockAndAggregateRequest{Contract: contract, Calls: []Call{NewCall(a, nil), NewCall(nil, nil)}}).Validate(), "invalid request: calls[1].target is nil"},
		{"tryBlockAndAggregate valid", (&TryBlockAndAggregateRequest{Contract: contract, RequireSuccess: true, Calls: []Call{NewCall(a, nil)}}).Validate(), ""},
		{"tryBlockAndAggregate valid without requireSuccess", (&TryBlockAndAggregateRequest{Contract: contract, Calls: []Call{NewCall(a, nil)}}).Validate(), ""},
		{"aggregate3 nil", (*Aggregate3Request)(nil).Validate(), "invalid request: request is nil"},
		{"aggregate3 empty", (&Aggregate3Request{}).Validate(), "invalid request: contract is nil"},
		{"aggregate3 nil contract", (&Aggregate3Request{Calls: []Call3{NewCall3(a, true, nil)}}).Validate(), "invalid request: contract is nil"},
		{"aggregate3 nil calls", (&Aggregate3Request{Contract: contract}).Validate(), "invalid request: calls is empty"},
		{"aggregate3 nil first target", (&Aggregate3Request{Contract: contract, Calls: []Call3{NewCall3(nil, true, nil), {}}}).Validate(), "invalid request: calls[0].target is nil"},
		{"aggregate3 nil second target", (&Aggregate3Request{Contract: contract, Calls: []Call3{NewCall3(a, false, nil), NewCall3(nil, true, []byte{1})}}).Validate(), "invalid request: calls[1].target is nil"},
		{"aggregate3 valid", (&Aggregate3Request{Contract: contract, Calls: []Call3{NewCall3(a, false, nil), NewCall3(b, true, []byte{1})}}).Validate(), ""},
		{"aggregate3Value nil", (*Aggregate3ValueRequest)(nil).Validate(), "invalid request: request is nil"},
		{"aggregate3Value empty", (&Aggregate3ValueRequest{}).Validate(), "invalid request: contract is nil"},
		{"aggregate3Value nil contract", (&Aggregate3ValueRequest{Calls: []Call3Value{NewCall3Value(a, true, big.NewInt(1), nil)}}).Validate(), "invalid request: contract is nil"},
		{"aggregate3Value nil calls", (&Aggregate3ValueRequest{Contract: contract}).Validate(), "invalid request: calls is empty"},
		{"aggregate3Value nil first target", (&Aggregate3ValueRequest{Contract: contract, Calls: []Call3Value{NewCall3Value(nil, true, big.NewInt(1), nil), {}}}).Validate(), "invalid request: calls[0].target is nil"},
		{"aggregate3Value nil first value", (&Aggregate3ValueRequest{Contract: contract, Calls: []Call3Value{NewCall3Value(a, true, nil, nil), {}}}).Validate(), "invalid request: calls[0].value is nil"},
		{"aggregate3Value value above uint256", (&Aggregate3ValueRequest{Contract: contract, Calls: []Call3Value{NewCall3Value(a, true, new(big.Int).Lsh(big.NewInt(1), 256), nil)}}).Validate(), "invalid request: calls[0].value 115792089237316195423570985008687907853269984665640564039457584007913129639936 exceeds uint256"},
		{"aggregate3Value max uint256 value", (&Aggregate3ValueRequest{Contract: contract, Calls: []Call3Value{NewCall3Value(a, true, new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1)), nil)}}).Validate(), ""},
		{"aggregate3Value total above uint256", (&Aggregate3ValueRequest{Contract: contract, Calls: []Call3Value{NewCall3Value(a, true, new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1)), nil), NewCall3Value(a, true, big.NewInt(1), nil)}}).Validate(), "invalid request: total value 115792089237316195423570985008687907853269984665640564039457584007913129639936 exceeds uint256"},
		{"aggregate3Value negative first value", (&Aggregate3ValueRequest{Contract: contract, Calls: []Call3Value{NewCall3Value(a, true, big.NewInt(-1), nil), {}}}).Validate(), "invalid request: calls[0].value is negative"},
		{"aggregate3Value nil second target", (&Aggregate3ValueRequest{Contract: contract, Calls: []Call3Value{NewCall3Value(a, true, big.NewInt(1), nil), NewCall3Value(nil, true, nil, nil)}}).Validate(), "invalid request: calls[1].target is nil"},
		{"aggregate3Value nil second value", (&Aggregate3ValueRequest{Contract: contract, Calls: []Call3Value{NewCall3Value(a, true, big.NewInt(1), nil), NewCall3Value(b, true, nil, nil)}}).Validate(), "invalid request: calls[1].value is nil"},
		{"aggregate3Value valid", (&Aggregate3ValueRequest{Contract: contract, Calls: []Call3Value{NewCall3Value(a, true, big.NewInt(1), nil), NewCall3Value(b, false, big.NewInt(0), []byte{1})}}).Validate(), ""},
		{"getBasefee nil", (*GetBasefeeRequest)(nil).Validate(), "invalid request: request is nil"},
		{"getBasefee empty", (&GetBasefeeRequest{}).Validate(), "invalid request: contract is nil"},
		{"getBasefee valid", (&GetBasefeeRequest{Contract: contract}).Validate(), ""},
		{"getBlockNumber nil", (*GetBlockNumberRequest)(nil).Validate(), "invalid request: request is nil"},
		{"getBlockNumber empty", (&GetBlockNumberRequest{}).Validate(), "invalid request: contract is nil"},
		{"getBlockNumber valid", (&GetBlockNumberRequest{Contract: contract}).Validate(), ""},
		{"getChainId nil", (*GetChainIDRequest)(nil).Validate(), "invalid request: request is nil"},
		{"getChainId empty", (&GetChainIDRequest{}).Validate(), "invalid request: contract is nil"},
		{"getChainId valid", (&GetChainIDRequest{Contract: contract}).Validate(), ""},
		{"getCurrentBlockCoinbase nil", (*GetCurrentBlockCoinbaseRequest)(nil).Validate(), "invalid request: request is nil"},
		{"getCurrentBlockCoinbase empty", (&GetCurrentBlockCoinbaseRequest{}).Validate(), "invalid request: contract is nil"},
		{"getCurrentBlockCoinbase valid", (&GetCurrentBlockCoinbaseRequest{Contract: contract}).Validate(), ""},
		{"getCurrentBlockDifficulty nil", (*GetCurrentBlockDifficultyRequest)(nil).Validate(), "invalid request: request is nil"},
		{"getCurrentBlockDifficulty empty", (&GetCurrentBlockDifficultyRequest{}).Validate(), "invalid request: contract is nil"},
		{"getCurrentBlockDifficulty valid", (&GetCurrentBlockDifficultyRequest{Contract: contract}).Validate(), ""},
		{"getCurrentBlockGasLimit nil", (*GetCurrentBlockGasLimitRequest)(nil).Validate(), "invalid request: request is nil"},
		{"getCurrentBlockGasLimit empty", (&GetCurrentBlockGasLimitRequest{}).Validate(), "invalid request: contract is nil"},
		{"getCurrentBlockGasLimit valid", (&GetCurrentBlockGasLimitRequest{Contract: contract}).Validate(), ""},
		{"getCurrentBlockTimestamp nil", (*GetCurrentBlockTimestampRequest)(nil).Validate(), "invalid request: request is nil"},
		{"getCurrentBlockTimestamp empty", (&GetCurrentBlockTimestampRequest{}).Validate(), "invalid request: contract is nil"},
		{"getCurrentBlockTimestamp valid", (&GetCurrentBlockTimestampRequest{Contract: contract}).Validate(), ""},
		{"getLastBlockHash nil", (*GetLastBlockHashRequest)(nil).Validate(), "invalid request: request is nil"},
		{"getLastBlockHash empty", (&GetLastBlockHashRequest{}).Validate(), "invalid request: contract is nil"},
		{"getLastBlockHash valid", (&GetLastBlockHashRequest{Contract: contract}).Validate(), ""},
		{"getBlockHash nil", (*GetBlockHashRequest)(nil).Validate(), "invalid request: request is nil"},
		{"getBlockHash empty", (&GetBlockHashRequest{}).Validate(), "invalid request: contract is nil"},
		{"getBlockHash nil contract", (&GetBlockHashRequest{BlockNumber: big.NewInt(1)}).Validate(), "invalid request: contract is nil"},
		{"getBlockHash nil block number", (&GetBlockHashRequest{Contract: contract}).Validate(), "invalid request: block number is nil"},
		{"getBlockHash valid", (&GetBlockHashRequest{Contract: contract, BlockNumber: big.NewInt(1)}).Validate(), ""},
		{"getBlockHash zero block number", (&GetBlockHashRequest{Contract: contract, BlockNumber: big.NewInt(0)}).Validate(), ""},
		{"getEthBalance nil", (*GetEthBalanceRequest)(nil).Validate(), "invalid request: request is nil"},
		{"getEthBalance empty", (&GetEthBalanceRequest{}).Validate(), "invalid request: contract is nil"},
		{"getEthBalance nil contract", (&GetEthBalanceRequest{Addr: a}).Validate(), "invalid request: contract is nil"},
		{"getEthBalance nil addr", (&GetEthBalanceRequest{Contract: contract}).Validate(), "invalid request: addr is nil"},
		{"getEthBalance valid", (&GetEthBalanceRequest{Contract: contract, Addr: a}).Validate(), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.want == "" {
				require.NoError(t, tc.err)
				return
			}
			require.ErrorIs(t, tc.err, bind.ErrInvalidRequest)
			require.EqualError(t, tc.err, tc.want)
		})
	}
}

func TestNewRequestsSetFields(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xcA11bde05977b3631167028862bE2a173976CA11")
	a := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	calls := []Call{NewCall(a, []byte{1})}
	calls3 := []Call3{NewCall3(a, true, []byte{1})}
	calls3Value := []Call3Value{NewCall3Value(a, true, big.NewInt(5), []byte{1})}

	require.Equal(t, &AggregateRequest{Contract: contract, Calls: calls}, NewAggregateRequest(contract, calls))
	require.Equal(t, &TryAggregateRequest{Contract: contract, RequireSuccess: true, Calls: calls}, NewTryAggregateRequest(contract, true, calls))
	require.Equal(t, &BlockAndAggregateRequest{Contract: contract, Calls: calls}, NewBlockAndAggregateRequest(contract, calls))
	require.Equal(t, &TryBlockAndAggregateRequest{Contract: contract, RequireSuccess: true, Calls: calls}, NewTryBlockAndAggregateRequest(contract, true, calls))
	require.Equal(t, &Aggregate3Request{Contract: contract, Calls: calls3}, NewAggregate3Request(contract, calls3))
	require.Equal(t, &Aggregate3ValueRequest{Contract: contract, Calls: calls3Value}, NewAggregate3ValueRequest(contract, calls3Value))
	require.Equal(t, &GetBasefeeRequest{Contract: contract}, NewGetBasefeeRequest(contract))
	require.Equal(t, &GetBlockHashRequest{Contract: contract, BlockNumber: big.NewInt(9)}, NewGetBlockHashRequest(contract, big.NewInt(9)))
	require.Equal(t, &GetBlockNumberRequest{Contract: contract}, NewGetBlockNumberRequest(contract))
	require.Equal(t, &GetChainIDRequest{Contract: contract}, NewGetChainIDRequest(contract))
	require.Equal(t, &GetCurrentBlockCoinbaseRequest{Contract: contract}, NewGetCurrentBlockCoinbaseRequest(contract))
	require.Equal(t, &GetCurrentBlockDifficultyRequest{Contract: contract}, NewGetCurrentBlockDifficultyRequest(contract))
	require.Equal(t, &GetCurrentBlockGasLimitRequest{Contract: contract}, NewGetCurrentBlockGasLimitRequest(contract))
	require.Equal(t, &GetCurrentBlockTimestampRequest{Contract: contract}, NewGetCurrentBlockTimestampRequest(contract))
	require.Equal(t, &GetEthBalanceRequest{Contract: contract, Addr: a}, NewGetEthBalanceRequest(contract, a))
	require.Equal(t, &GetLastBlockHashRequest{Contract: contract}, NewGetLastBlockHashRequest(contract))
}

func TestNewCallsSetFields(t *testing.T) {
	a := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")

	require.Equal(t, Call{Target: a, CallData: []byte{1}}, NewCall(a, []byte{1}))
	require.Equal(t, Call3{Target: a, CallData: []byte{1}, AllowFailure: true}, NewCall3(a, true, []byte{1}))
	require.Equal(t, Call3Value{Target: a, CallData: []byte{1}, AllowFailure: true, Value: big.NewInt(5)}, NewCall3Value(a, true, big.NewInt(5), []byte{1}))
	require.Equal(t, Result{Success: true, ReturnData: []byte{2}}, NewResult(true, []byte{2}))
}

func TestAggregate3ValueRequestTotalValue(t *testing.T) {
	a := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	huge, ok := new(big.Int).SetString("115792089237316195423570985008687907853269984665640564039457584007913129639935", 10)
	require.True(t, ok)

	for _, tc := range []struct {
		name  string
		calls []Call3Value
		want  string
	}{
		{"no calls", nil, "0"},
		{"one call", []Call3Value{NewCall3Value(a, true, big.NewInt(7), nil)}, "7"},
		{"many calls", []Call3Value{NewCall3Value(a, true, big.NewInt(1), nil), NewCall3Value(a, false, big.NewInt(0), nil), NewCall3Value(a, true, big.NewInt(1_000_000_000_000_000_000), nil)}, "1000000000000000001"},
		{"nil value skipped", []Call3Value{NewCall3Value(a, true, nil, nil), NewCall3Value(a, true, big.NewInt(3), nil)}, "3"},
		{"beyond uint256", []Call3Value{NewCall3Value(a, true, huge, nil), NewCall3Value(a, true, big.NewInt(1), nil)}, "115792089237316195423570985008687907853269984665640564039457584007913129639936"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, NewAggregate3ValueRequest(a, tc.calls).TotalValue().String())
		})
	}

	first := big.NewInt(7)
	req := NewAggregate3ValueRequest(a, []Call3Value{NewCall3Value(a, true, first, nil), NewCall3Value(a, true, big.NewInt(3), nil)})
	require.Equal(t, "10", req.TotalValue().String())
	require.Equal(t, "10", req.TotalValue().String())
	require.Equal(t, big.NewInt(7), first)
}

func TestRequestsRejectOutOfRangeAmounts(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	top := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	over := new(big.Int).Lsh(big.NewInt(1), 256)

	for _, tc := range []struct {
		msg   string
		build func(x *big.Int) interface{ Validate() error }
	}{
		{"invalid request: block number is out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewGetBlockHashRequest(contract, x) }},
	} {
		for _, x := range []*big.Int{big.NewInt(-1), over} {
			r := tc.build(x)
			err := r.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest, "%T %s", r, x)
			require.EqualError(t, err, tc.msg, "%T %s", r, x)
		}
		require.NoError(t, tc.build(top).Validate(), tc.msg)
	}
}

func TestNewNestedCalls(t *testing.T) {
	mc := types.MustNewAddressFromHex("0xcA11bde05977b3631167028862bE2a173976CA11")
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	owner := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	ethData, err := EncodeGetEthBalance(owner)
	require.NoError(t, err)
	inner := NewCalls3()
	inner.Add(token, true, []byte{0x70, 0xa0, 0x82, 0x31})
	innerData, err := EncodeAggregate3(inner)
	require.NoError(t, err)

	calls := NewNestedCalls(mc, ethData, innerData, EncodeGetChainID())
	require.Len(t, calls, 3)
	for _, c := range calls {
		require.True(t, c.Target == mc)
	}
	require.Equal(t, ethData, calls[0].CallData)
	require.Equal(t, innerData, calls[1].CallData)

	manual := []Call{NewCall(mc, ethData), NewCall(mc, innerData), NewCall(mc, EncodeGetChainID())}
	want, err := EncodeAggregate(manual)
	require.NoError(t, err)
	got, err := EncodeAggregate(calls)
	require.NoError(t, err)
	require.Equal(t, want, got)

	calls.Add(token, []byte{0x01})
	require.Len(t, calls, 4)
	require.True(t, calls[3].Target == token)
	require.NoError(t, NewAggregateRequest(mc, calls).Validate())

	empty := NewNestedCalls(mc)
	require.NotNil(t, empty)
	require.Empty(t, empty)
	require.Error(t, NewAggregateRequest(mc, empty).Validate())
	require.Error(t, NewAggregateRequest(mc, NewNestedCalls(nil, ethData)).Validate())
}

func TestNewCalls(t *testing.T) {
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	b := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	empty := NewCalls()
	require.NotNil(t, empty)
	require.Empty(t, empty)

	two := NewCalls(NewCall(a, []byte{0x01}), NewCall(b, []byte{0x02}))
	require.Len(t, two, 2)
	require.Equal(t, a, two[0].Target)
	require.Equal(t, []byte{0x02}, two[1].CallData)

	existing := []Call{NewCall(a, []byte{0x0a}), NewCall(b, []byte{0x0b})}
	spread := NewCalls(existing...)
	spread[0] = NewCall(b, []byte{0xff})
	require.Equal(t, a, existing[0].Target)
	require.Equal(t, []byte{0x0a}, existing[0].CallData)
	require.True(t, spread[1].Target == existing[1].Target)
}

func TestNewCalls3(t *testing.T) {
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	empty := NewCalls3()
	require.NotNil(t, empty)
	require.Empty(t, empty)

	existing := []Call3{NewCall3(a, true, []byte{0x01}), NewCall3(a, false, []byte{0x02})}
	spread := NewCalls3(existing...)
	spread[0].AllowFailure = false
	require.True(t, existing[0].AllowFailure)
	require.Equal(t, existing[1], spread[1])
}

func TestCallsAdd(t *testing.T) {
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	b := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	var calls Calls
	calls.Add(a, []byte{0x01}).Add(b, []byte{0x02})
	calls.Add(a, nil)
	require.Equal(t, []Call{NewCall(a, []byte{0x01}), NewCall(b, []byte{0x02}), NewCall(a, nil)}, []Call(calls))

	same := calls.Add(b, []byte{0x03})
	require.True(t, same == &calls)
	require.Len(t, calls, 4)

	fromNew := NewCalls(NewCall(a, []byte{0x0a}))
	fromNew.Add(b, []byte{0x0b})
	require.Len(t, fromNew, 2)

	var c3 Calls3
	c3.Add(a, true, []byte{0x01}).Add(b, false, []byte{0x02})
	require.Equal(t, []Call3{NewCall3(a, true, []byte{0x01}), NewCall3(b, false, []byte{0x02})}, []Call3(c3))
	require.True(t, c3.Add(a, true, nil) == &c3)
	require.Len(t, c3, 3)
}

func TestCallsAddInLoop(t *testing.T) {
	var calls Calls
	var calls3 Calls3
	for i := range 1000 {
		target := types.NewAddressFromBytes([]byte{byte(i), byte(i >> 8)})
		calls.Add(target, []byte{byte(i)})
		calls3.Add(target, i%2 == 0, []byte{byte(i)})
	}
	require.Len(t, calls, 1000)
	require.Len(t, calls3, 1000)
	for i := range 1000 {
		require.Equal(t, types.NewAddressFromBytes([]byte{byte(i), byte(i >> 8)}), calls[i].Target)
		require.Equal(t, []byte{byte(i)}, calls[i].CallData)
		require.Equal(t, i%2 == 0, calls3[i].AllowFailure)
	}
	buf := make(Calls, 0, 4)
	first := &buf[:1][0]
	buf.Add(nil, nil).Add(nil, nil).Add(nil, nil).Add(nil, nil)
	require.Len(t, buf, 4)
	require.Equal(t, 4, cap(buf))
	require.True(t, first == &buf[0])
}

func TestCallsCopyBranchesFromSharedBase(t *testing.T) {
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	b := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	c := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")

	base := append(make(Calls, 0, 8), NewCall(a, []byte{0x01}))
	left := base.Copy()
	left.Add(b, []byte{0x02})
	right := base.Copy()
	right.Add(c, []byte{0x03})
	require.Len(t, base, 1)
	require.Equal(t, b, left[1].Target)
	require.Equal(t, c, right[1].Target)

	base3 := append(make(Calls3, 0, 8), NewCall3(a, true, []byte{0x01}))
	left3 := base3.Copy()
	left3.Add(b, false, []byte{0x02})
	right3 := base3.Copy()
	right3.Add(c, true, []byte{0x03})
	require.Len(t, base3, 1)
	require.Equal(t, b, left3[1].Target)
	require.Equal(t, c, right3[1].Target)
	require.False(t, left3[1].AllowFailure)
}

func TestCallsCopyConcurrentBranches(t *testing.T) {
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	base := append(make(Calls, 0, 64), NewCall(a, []byte{0x01}))
	base3 := append(make(Calls3, 0, 64), NewCall3(a, true, []byte{0x01}))

	var wg sync.WaitGroup
	out := make([]Calls, 16)
	out3 := make([]Calls3, 16)
	for i := range 16 {
		wg.Go(func() {
			target := types.NewAddressFromBytes([]byte{byte(i)})
			own := base.Copy()
			own.Add(target, []byte{byte(i)}).Add(target, []byte{byte(i), byte(i)})
			out[i] = own
			own3 := base3.Copy()
			own3.Add(target, i%2 == 0, []byte{byte(i)})
			out3[i] = own3
		})
	}
	wg.Wait()

	for i := range 16 {
		require.Len(t, out[i], 3)
		require.Equal(t, []byte{byte(i)}, out[i][1].CallData)
		require.Equal(t, []byte{byte(i), byte(i)}, out[i][2].CallData)
		require.Equal(t, i%2 == 0, out3[i][1].AllowFailure)
		require.Equal(t, []byte{byte(i)}, out3[i][1].CallData)
	}
	require.Len(t, base, 1)
	require.Len(t, base3, 1)
}

func TestCallsCopy(t *testing.T) {
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	var orig Calls
	orig.Add(a, []byte{0x01, 0x02}).Add(nil, nil).Add(a, []byte{})
	cp := orig.Copy()
	require.Equal(t, orig, cp)
	require.Nil(t, cp[1].Target)
	require.Nil(t, cp[1].CallData)
	require.NotNil(t, cp[2].CallData)

	*orig[0].Target = *types.MustNewAddressFromHex("0x9999999999999999999999999999999999999999")
	orig[0].CallData[0] = 0xff
	require.Equal(t, "0x1111111111111111111111111111111111111111", cp[0].Target.String())
	require.Equal(t, []byte{0x01, 0x02}, cp[0].CallData)
	require.False(t, cp[0].Target == cp[2].Target)

	cp.Add(a, nil)
	require.Len(t, orig, 3)

	var nilCalls Calls
	require.Nil(t, nilCalls.Copy())
	require.Nil(t, (*Calls)(nil).Copy())
	empty := NewCalls()
	require.NotNil(t, empty.Copy())
}

func TestCalls3Copy(t *testing.T) {
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	var orig Calls3
	orig.Add(a, true, []byte{0x01}).Add(nil, false, nil)
	cp := orig.Copy()
	require.Equal(t, orig, cp)

	*orig[0].Target = *types.MustNewAddressFromHex("0x9999999999999999999999999999999999999999")
	orig[0].CallData[0] = 0xff
	orig[0].AllowFailure = false
	require.Equal(t, "0x1111111111111111111111111111111111111111", cp[0].Target.String())
	require.Equal(t, []byte{0x01}, cp[0].CallData)
	require.True(t, cp[0].AllowFailure)
	require.Nil(t, cp[1].Target)

	var nilCalls3 Calls3
	require.Nil(t, nilCalls3.Copy())
	require.Nil(t, (*Calls3)(nil).Copy())
}

func TestCall3ValueCopy(t *testing.T) {
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	orig := NewCall3Value(a, true, big.NewInt(1000), []byte{0x01, 0x02})
	cp := orig.Copy()
	require.Equal(t, orig, cp)

	*orig.Target = *types.MustNewAddressFromHex("0x9999999999999999999999999999999999999999")
	orig.CallData[0] = 0xff
	orig.Value.SetInt64(7)
	orig.AllowFailure = false
	require.Equal(t, "0x1111111111111111111111111111111111111111", cp.Target.String())
	require.Equal(t, []byte{0x01, 0x02}, cp.CallData)
	require.Equal(t, "1000", cp.Value.String())
	require.True(t, cp.AllowFailure)

	empty := NewCall3Value(nil, false, nil, nil).Copy()
	require.Nil(t, empty.Target)
	require.Nil(t, empty.Value)
	require.Nil(t, empty.CallData)

	want, err := EncodeAggregate3Value([]Call3Value{NewCall3Value(a, false, big.NewInt(5), []byte{0x03})})
	require.NoError(t, err)
	got, err := EncodeAggregate3Value([]Call3Value{NewCall3Value(a, false, big.NewInt(5), []byte{0x03}).Copy()})
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestCallsEncodeLikeManualSlices(t *testing.T) {
	mc := types.MustNewAddressFromHex("0xcA11bde05977b3631167028862bE2a173976CA11")
	owner := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	ethData, err := EncodeGetEthBalance(owner)
	require.NoError(t, err)

	manual := []Call{
		NewCall(mc, ethData),
		NewCall(mc, EncodeGetChainID()),
		NewCall(mc, EncodeGetCurrentBlockTimestamp()),
	}
	var built Calls
	built.Add(mc, ethData).Add(mc, EncodeGetChainID()).Add(mc, EncodeGetCurrentBlockTimestamp())

	want, err := EncodeAggregate(manual)
	require.NoError(t, err)
	got, err := EncodeAggregate(built)
	require.NoError(t, err)
	require.Equal(t, want, got)

	req := NewAggregateRequest(mc, built)
	require.NoError(t, req.Validate())
	require.Equal(t, manual, req.Calls)

	var innerCalls Calls3
	innerCalls.Add(owner, true, []byte{0x01}).Add(owner, false, nil)
	inner, err := EncodeAggregate3(innerCalls)
	require.NoError(t, err)
	manual3 := []Call3{
		NewCall3(mc, false, ethData),
		NewCall3(mc, true, inner),
		NewCall3(mc, false, EncodeGetBlockNumber()),
	}
	var built3 Calls3
	built3.Add(mc, false, ethData).Add(mc, true, inner).Add(mc, false, EncodeGetBlockNumber())
	want, err = EncodeAggregate3(manual3)
	require.NoError(t, err)
	got, err = EncodeAggregate3(built3)
	require.NoError(t, err)
	require.Equal(t, want, got)

	req3 := NewAggregate3Request(mc, built3)
	require.NoError(t, req3.Validate())

	require.Error(t, NewAggregateRequest(mc, NewCalls()).Validate())
	require.Error(t, NewAggregate3Request(mc, NewCalls3()).Validate())
}

func TestConstantsReturnCopies(t *testing.T) {
	defaultMulticall3AddressCopy := DefaultMulticall3Address()
	*defaultMulticall3AddressCopy = types.Address{}
	require.NotEqual(t, defaultMulticall3AddressCopy.String(), DefaultMulticall3Address().String())
}
