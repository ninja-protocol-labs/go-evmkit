package nodeinterface

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestGasEstimateComponentsSendsCallAndDecodes(t *testing.T) {
	from := types.MustNewAddressFromHex("0x833e1d0b8bc979d49d57b65dcf18364694b16d52")
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	calldata, err := EncodeGasEstimateComponents(to, false, []byte{0x01, 0x02})
	require.NoError(t, err)
	result, err := abi.Pack(gasEstimateComponentsFn.Outputs(), uint64(85_358), uint64(63_440), big.NewInt(10_000_000), big.NewInt(251_409_610))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, DefaultNodeInterfaceAddress().String(), call.To)
		require.Equal(t, from.String(), call.From)
		require.Equal(t, "0x2a", call.Value)
		require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
		require.Equal(t, "0x10", params[1])
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
		return nil
	}).Once()

	got, err := NewNodeInterfaceReader(c).GasEstimateComponents(t.Context(), bind.NewCallOptions().WithFrom(from).WithValue(big.NewInt(42)).WithBlock("0x10"), NewGasEstimateComponentsRequest(DefaultNodeInterfaceAddress(), to, false, []byte{0x01, 0x02}))
	require.NoError(t, err)
	require.Equal(t, uint64(85_358), got.GasEstimate)
	require.Equal(t, uint64(63_440), got.GasEstimateForL1)
	require.Equal(t, "10000000", got.BaseFee.String())
	require.Equal(t, "251409610", got.L1BaseFeeEstimate.String())
}

func TestGasEstimateL1ComponentSendsCallAndDecodes(t *testing.T) {
	calldata, err := EncodeGasEstimateL1Component(types.NewAddressFromBytes(nil), true, []byte{0x60, 0x80})
	require.NoError(t, err)
	result, err := abi.Pack(gasEstimateL1ComponentFn.Outputs(), uint64(723), big.NewInt(20_048_000), big.NewInt(5_732_726))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, DefaultNodeInterfaceAddress().String(), call.To)
		require.Empty(t, call.From)
		require.Empty(t, call.Value)
		require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
		require.Equal(t, rpc.BlockTagLatest, params[1])
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
		return nil
	}).Once()

	got, err := NewNodeInterfaceReader(c).GasEstimateL1Component(t.Context(), nil, NewGasEstimateL1ComponentRequest(DefaultNodeInterfaceAddress(), nil, true, []byte{0x60, 0x80}))
	require.NoError(t, err)
	require.Equal(t, uint64(723), got.GasEstimateForL1)
	require.Equal(t, "20048000", got.BaseFee.String())
}

func TestReadsRejectInvalidRequestWithoutRPC(t *testing.T) {
	n := NewNodeInterfaceReader(mocks.NewClient(t))

	components, err := n.GasEstimateComponents(t.Context(), nil, &GasEstimateComponentsRequest{})
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "nodeinterface: gasEstimateComponents: invalid request: contract is nil")
	require.Nil(t, components)

	l1, err := n.GasEstimateL1Component(t.Context(), nil, &GasEstimateL1ComponentRequest{})
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "nodeinterface: gasEstimateL1Component: invalid request: contract is nil")
	require.Nil(t, l1)

	posterGas, err := n.AuthorizationPosterGas(t.Context(), nil, &AuthorizationPosterGasRequest{})
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "nodeinterface: authorizationPosterGas: invalid request: contract is nil")
	require.Zero(t, posterGas)

	posterGas, err = n.AuthorizationPosterGas(t.Context(), nil, NewAuthorizationPosterGasRequest(DefaultNodeInterfaceAddress(), types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD"), nil, []core.Authorization{{ChainID: big.NewInt(1), Address: types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")}}))
	require.ErrorIs(t, err, core.ErrUnsigned)
	require.Zero(t, posterGas)
}

func TestReadsSurfaceRPCAndDecodeErrors(t *testing.T) {
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")

	failing := mocks.NewClient(t)
	failing.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x"`)}).Twice()
	_, err := NewNodeInterfaceReader(failing).GasEstimateComponents(t.Context(), nil, NewGasEstimateComponentsRequest(DefaultNodeInterfaceAddress(), to, false, nil))
	require.ErrorContains(t, err, "nodeinterface: gasEstimateComponents: ")
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)
	_, err = NewNodeInterfaceReader(failing).GasEstimateL1Component(t.Context(), nil, NewGasEstimateL1ComponentRequest(DefaultNodeInterfaceAddress(), to, false, nil))
	require.ErrorAs(t, err, &rpcErr)

	for _, result := range []string{"0x", "0x01", "0xzz"} {
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			*e.Result.(*string) = result
			return nil
		}).Twice()
		components, err := NewNodeInterfaceReader(c).GasEstimateComponents(t.Context(), nil, NewGasEstimateComponentsRequest(DefaultNodeInterfaceAddress(), to, false, nil))
		require.ErrorContains(t, err, "nodeinterface: gasEstimateComponents: ", result)
		require.Nil(t, components)
		l1, err := NewNodeInterfaceReader(c).GasEstimateL1Component(t.Context(), nil, NewGasEstimateL1ComponentRequest(DefaultNodeInterfaceAddress(), to, false, nil))
		require.ErrorContains(t, err, "nodeinterface: gasEstimateL1Component: ", result)
		require.Nil(t, l1)
	}
}

func TestGasEstimateL1ComponentElement(t *testing.T) {
	from := types.MustNewAddressFromHex("0x833e1d0b8bc979d49d57b65dcf18364694b16d52")
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	override := rpc.NewStateOverride().WithBalance(from, big.NewInt(1))
	result := NewGasEstimateL1Component(9, big.NewInt(9), big.NewInt(9))

	e, err := GasEstimateL1ComponentElement("l1", bind.NewCallOptions().WithFrom(from).WithValue(big.NewInt(1)).WithBlock("0x20").WithStateOverride(override), NewGasEstimateL1ComponentRequest(DefaultNodeInterfaceAddress(), to, false, []byte{0x01}), result)
	require.NoError(t, err)
	require.Equal(t, "l1", e.ID)
	require.Equal(t, rpc.MethodETHCall, e.Method)
	params := e.Params.([]any)
	require.Len(t, params, 3)
	require.Same(t, override, params[2])
	require.Equal(t, "0x20", params[1])
	call := params[0].(*rpc.CallArgs)
	require.Equal(t, DefaultNodeInterfaceAddress().String(), call.To)
	require.Equal(t, from.String(), call.From)
	require.Equal(t, "0x1", call.Value)
	require.Same(t, result, e.Result)
	require.Equal(t, GasEstimateL1Component{}, *result)

	word, err := abi.Pack(gasEstimateL1ComponentFn.Outputs(), uint64(77), big.NewInt(1), big.NewInt(2))
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal([]byte(`"`+encoding.Hex.EncodePrefixed(word)+`"`), e.Result))
	require.Equal(t, uint64(77), result.GasEstimateForL1)

	for _, tc := range []struct {
		name   string
		opts   *bind.CallOptions
		req    *GasEstimateL1ComponentRequest
		result *GasEstimateL1Component
		target error
		want   string
	}{
		{"nil request", nil, nil, &GasEstimateL1Component{}, bind.ErrInvalidRequest, "nodeinterface: gasEstimateL1Component: invalid request: request is nil"},
		{"nil result", nil, NewGasEstimateL1ComponentRequest(DefaultNodeInterfaceAddress(), to, false, nil), nil, bind.ErrInvalidRequest, "nodeinterface: gasEstimateL1Component: invalid request: result is nil"},
		{"negative value", bind.NewCallOptions().WithValue(big.NewInt(-1)), NewGasEstimateL1ComponentRequest(DefaultNodeInterfaceAddress(), to, false, nil), &GasEstimateL1Component{}, bind.ErrInvalidOptions, "nodeinterface: gasEstimateL1Component: invalid options: value: "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, err := GasEstimateL1ComponentElement("l1", tc.opts, tc.req, tc.result)
			require.ErrorIs(t, err, tc.target)
			require.ErrorContains(t, err, tc.want)
			require.Equal(t, rpc.Element{}, e)
		})
	}
}

func TestAuthorizationPosterGasBatchesBothCallsAtOneBlock(t *testing.T) {
	from := types.MustNewAddressFromHex("0x833e1d0b8bc979d49d57b65dcf18364694b16d52")
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	keyA, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	keyB, err := types.NewPrivateKeyFromBig(big.NewInt(0xb0b))
	require.NoError(t, err)
	authA := core.Authorization{ChainID: big.NewInt(46630), Address: to, Nonce: 1}
	require.NoError(t, authA.Sign(keyA))
	authB := core.Authorization{ChainID: big.NewInt(0), Address: types.NewAddressFromBytes(nil), Nonce: 4}
	require.NoError(t, authB.Sign(keyB))
	authBytes, err := core.EncodeAuthorizationList([]core.Authorization{authA, authB})
	require.NoError(t, err)
	data := []byte{0xca, 0xfe}
	override := rpc.NewStateOverride().WithBalance(from, big.NewInt(1))

	for _, tc := range []struct {
		name           string
		base, withAuth uint64
		want           uint64
	}{
		{"robinhood testnet scale", 63_440, 135_440, 82_286},
		{"arbitrum one scale", 723, 1_500, 888},
		{"equal", 5, 5, 0},
		{"smaller", 9, 5, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
				require.Equal(t, 2, elems.Len())
				for i, wantData := range [][]byte{data, append(append([]byte{}, data...), authBytes...)} {
					require.Equal(t, rpc.MethodETHCall, elems.GetMethod(i))
					params := elems.GetParams(i).([]any)
					require.Equal(t, "0x5", params[1])
					require.Same(t, override, params[2])
					call := params[0].(*rpc.CallArgs)
					require.Equal(t, DefaultNodeInterfaceAddress().String(), call.To)
					require.Equal(t, from.String(), call.From)
					require.Equal(t, "0x7", call.Value)
					raw, err := encoding.Hex.Decode(call.Data)
					require.NoError(t, err)
					vals, err := gasEstimateL1ComponentFn.DecodeCall(raw)
					require.NoError(t, err)
					require.True(t, vals[0].(*types.Address).Equal(to))
					require.False(t, vals[1].(bool))
					require.Equal(t, wantData, vals[2])
				}
				baseWord, err := abi.Pack(gasEstimateL1ComponentFn.Outputs(), tc.base, big.NewInt(1), big.NewInt(1))
				require.NoError(t, err)
				authWord, err := abi.Pack(gasEstimateL1ComponentFn.Outputs(), tc.withAuth, big.NewInt(1), big.NewInt(1))
				require.NoError(t, err)
				require.NoError(t, json.Unmarshal([]byte(`"`+encoding.Hex.EncodePrefixed(baseWord)+`"`), elems.GetResult(0)))
				return json.Unmarshal([]byte(`"`+encoding.Hex.EncodePrefixed(authWord)+`"`), elems.GetResult(1))
			}).Once()

			got, err := NewNodeInterfaceReader(c).AuthorizationPosterGas(t.Context(), bind.NewCallOptions().WithFrom(from).WithValue(big.NewInt(7)).WithBlock("0x5").WithStateOverride(override), NewAuthorizationPosterGasRequest(DefaultNodeInterfaceAddress(), to, data, []core.Authorization{authA, authB}))
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestAuthorizationPosterGasSurfacesBatchError(t *testing.T) {
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	auth := core.Authorization{ChainID: big.NewInt(1), Address: to, Nonce: 0}
	require.NoError(t, auth.Sign(key))

	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: %s: %w", rpc.MethodETHCall, &rpc.ResponseError{Code: -32601, Message: "the method does not exist"})).Once()

	got, err := NewNodeInterfaceReader(c).AuthorizationPosterGas(t.Context(), nil, NewAuthorizationPosterGasRequest(DefaultNodeInterfaceAddress(), to, nil, []core.Authorization{auth}))
	require.ErrorContains(t, err, "nodeinterface: authorizationPosterGas: rpc: eth_call: ")
	var rpcErr *rpc.ResponseError
	require.True(t, errors.As(err, &rpcErr))
	require.Zero(t, got)
}

func TestAuthorizationPosterGasRetriesOnceWhenPricesDiffer(t *testing.T) {
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	auth := core.Authorization{ChainID: big.NewInt(1), Address: to, Nonce: 0}
	require.NoError(t, auth.Sign(key))

	for _, tc := range []struct {
		name                       string
		firstBaseFee, firstL1Price int64
		secondBaseFee, secondL1    int64
		wantCalls                  int
		want                       uint64
		wantErr                    string
	}{
		{"same prices", 10, 20, 10, 20, 1, 1_143, ""},
		{"base fee moved then settled", 11, 20, 10, 20, 2, 1_143, ""},
		{"L1 price moved then settled", 10, 21, 10, 20, 2, 1_143, ""},
		{"base fee keeps moving", 11, 20, 12, 20, 2, 0, "nodeinterface: prices changed between the poster gas calls: base fee 10 vs 12, L1 base fee estimate 20 vs 20"},
		{"L1 price keeps moving", 10, 21, 10, 22, 2, 0, "nodeinterface: prices changed between the poster gas calls: base fee 10 vs 10, L1 base fee estimate 20 vs 22"},
	} {
		calls := 0
		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			calls++
			withAuthBaseFee, withAuthL1 := tc.firstBaseFee, tc.firstL1Price
			if calls == 2 {
				withAuthBaseFee, withAuthL1 = tc.secondBaseFee, tc.secondL1
			}
			baseWord, err := abi.Pack(gasEstimateL1ComponentFn.Outputs(), uint64(1_000), big.NewInt(10), big.NewInt(20))
			require.NoError(t, err)
			authWord, err := abi.Pack(gasEstimateL1ComponentFn.Outputs(), uint64(2_000), big.NewInt(withAuthBaseFee), big.NewInt(withAuthL1))
			require.NoError(t, err)
			require.NoError(t, json.Unmarshal([]byte(`"`+encoding.Hex.EncodePrefixed(baseWord)+`"`), elems.GetResult(0)))
			return json.Unmarshal([]byte(`"`+encoding.Hex.EncodePrefixed(authWord)+`"`), elems.GetResult(1))
		}).Times(tc.wantCalls)

		got, err := NewNodeInterfaceReader(c).AuthorizationPosterGas(t.Context(), nil, NewAuthorizationPosterGasRequest(DefaultNodeInterfaceAddress(), to, nil, []core.Authorization{auth}))
		require.Equal(t, tc.wantCalls, calls, tc.name)
		if tc.wantErr != "" {
			require.ErrorIs(t, err, ErrPriceMoved, tc.name)
			require.EqualError(t, err, tc.wantErr, tc.name)
			require.Zero(t, got, tc.name)
			continue
		}
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, got, tc.name)
	}
}

func TestAuthorizationPosterGasRejectsBadAuthorizationsWithoutRPC(t *testing.T) {
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	auth := core.Authorization{ChainID: big.NewInt(1), Address: to, Nonce: 0}
	require.NoError(t, auth.Sign(key))

	for _, tc := range []struct {
		name    string
		auths   []core.Authorization
		wantErr string
	}{
		{"chain id overflow", []core.Authorization{{ChainID: new(big.Int).Lsh(big.NewInt(1), 256), Address: to, Signature: auth.Signature}}, "nodeinterface: authorizationPosterGas: core: encode authorization list: authorization 0: chainId: "},
	} {
		c := mocks.NewClient(t)
		got, err := NewNodeInterfaceReader(c).AuthorizationPosterGas(t.Context(), nil, NewAuthorizationPosterGasRequest(DefaultNodeInterfaceAddress(), to, nil, tc.auths))
		require.ErrorContains(t, err, tc.wantErr, tc.name)
		require.Zero(t, got, tc.name)

		cfg := tx.NewSetCodeTxConfigurator(to, to, nil, nil, tc.auths)
		_, err = NewSetCodeTxBuilder(DefaultNodeInterfaceAddress()).Build(t.Context(), cfg, c)
		require.ErrorContains(t, err, "nodeinterface: set code builder: ", tc.name)
	}
}

func TestCallsPropagateContext(t *testing.T) {
	type marker struct{}
	ctx := context.WithValue(t.Context(), marker{}, "nodeinterface")
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(got context.Context, e rpc.Element) error {
		require.Equal(t, "nodeinterface", got.Value(marker{}))
		return errors.New("stop")
	}).Twice()
	_, _ = NewNodeInterfaceReader(c).GasEstimateComponents(ctx, nil, NewGasEstimateComponentsRequest(DefaultNodeInterfaceAddress(), to, false, nil))
	_, _ = NewNodeInterfaceReader(c).GasEstimateL1Component(ctx, nil, NewGasEstimateL1ComponentRequest(DefaultNodeInterfaceAddress(), to, false, nil))
}

func TestCallsGoToTheGivenNodeInterface(t *testing.T) {
	custom := types.MustNewAddressFromHex("0x00000000000000000000000000000000000000Ca")
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	auth := core.Authorization{ChainID: big.NewInt(1), Address: to, Nonce: 0}
	require.NoError(t, auth.Sign(key))
	componentsWord, err := abi.Pack(gasEstimateComponentsFn.Outputs(), uint64(1), uint64(1), big.NewInt(1), big.NewInt(1))
	require.NoError(t, err)
	l1Word, err := abi.Pack(gasEstimateL1ComponentFn.Outputs(), uint64(1), big.NewInt(1), big.NewInt(1))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, custom.String(), e.Params.([]any)[0].(*rpc.CallArgs).To)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(componentsWord)
		return nil
	}).Once()
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, custom.String(), e.Params.([]any)[0].(*rpc.CallArgs).To)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(l1Word)
		return nil
	}).Once()
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		for i := range elems.Len() {
			require.Equal(t, custom.String(), elems.GetParams(i).([]any)[0].(*rpc.CallArgs).To)
			require.NoError(t, json.Unmarshal([]byte(`"`+encoding.Hex.EncodePrefixed(l1Word)+`"`), elems.GetResult(i)))
		}
		return nil
	}).Once()

	n := NewNodeInterfaceReader(c)
	_, err = n.GasEstimateComponents(t.Context(), nil, NewGasEstimateComponentsRequest(custom, to, false, nil))
	require.NoError(t, err)
	_, err = n.GasEstimateL1Component(t.Context(), nil, NewGasEstimateL1ComponentRequest(custom, to, false, nil))
	require.NoError(t, err)
	_, err = n.AuthorizationPosterGas(t.Context(), nil, NewAuthorizationPosterGasRequest(custom, to, nil, []core.Authorization{auth}))
	require.NoError(t, err)
}

func TestRestOfNodeInterfaceReadsSendCallAndDecode(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x00000000000000000000000000000000000000C8")
	from := types.MustNewAddressFromHex("0x833e1d0b8bc979d49d57b65dcf18364694b16d52")
	opts := bind.NewCallOptions().WithFrom(from).WithBlock("0x1b4")
	blockHash := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")
	branch := types.MustNewHashFromHex("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	uintWord, err := abi.Pack(abi.NewTypes(abi.Uint64), uint64(77))
	require.NoError(t, err)
	genesisWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(22_207_817))
	require.NoError(t, err)
	rangeWord, err := abi.Pack(l2BlockRangeForL1Fn.Outputs(), uint64(10), uint64(12))
	require.NoError(t, err)
	outboxWord, err := abi.Pack(constructOutboxProofFn.Outputs(), blockHash.Bytes(), branch.Bytes(), []any{branch.Bytes()})
	require.NoError(t, err)
	legacyWord, err := abi.Pack(legacyLookupMessageBatchProofFn.Outputs(), []any{branch.Bytes()}, big.NewInt(1), from, contract, big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5), []byte{0x09})
	require.NoError(t, err)
	outboxData, err := EncodeConstructOutboxProof(4, 1)
	require.NoError(t, err)
	batchData, err := EncodeFindBatchContainingBlock(500)
	require.NoError(t, err)
	confirmationsData, err := EncodeGetL1Confirmations(blockHash)
	require.NoError(t, err)
	legacyData, err := EncodeLegacyLookupMessageBatchProof(big.NewInt(6), 2)
	require.NoError(t, err)
	l1NumData, err := EncodeBlockL1Num(600)
	require.NoError(t, err)
	rangeData, err := EncodeL2BlockRangeForL1(700)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(n *NodeInterface) (any, error)
		want     string
	}{
		{
			"constructOutboxProof",
			outboxData,
			outboxWord,
			func(n *NodeInterface) (any, error) {
				p, err := n.ConstructOutboxProof(t.Context(), opts, NewConstructOutboxProofRequest(contract, 4, 1))
				if err != nil {
					return nil, err
				}
				return p.Send.String() + " " + p.Root.String() + " " + p.Proof[0].String(), nil
			},
			blockHash.String() + " " + branch.String() + " " + branch.String(),
		},
		{
			"findBatchContainingBlock",
			batchData,
			uintWord,
			func(n *NodeInterface) (any, error) {
				return n.FindBatchContainingBlock(t.Context(), opts, NewFindBatchContainingBlockRequest(contract, 500))
			},
			"77",
		},
		{
			"getL1Confirmations",
			confirmationsData,
			uintWord,
			func(n *NodeInterface) (any, error) {
				return n.GetL1Confirmations(t.Context(), opts, NewGetL1ConfirmationsRequest(contract, blockHash))
			},
			"77",
		},
		{
			"legacyLookupMessageBatchProof",
			legacyData,
			legacyWord,
			func(n *NodeInterface) (any, error) {
				p, err := n.LegacyLookupMessageBatchProof(t.Context(), opts, NewLegacyLookupMessageBatchProofRequest(contract, big.NewInt(6), 2))
				if err != nil {
					return nil, err
				}
				return fmt.Sprint(p.Path, p.L2Sender, p.L1Dest, p.L2Block, p.L1Block, p.Timestamp, p.Amount, p.CalldataForL1), nil
			},
			fmt.Sprint(big.NewInt(1), from, contract, big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5), []byte{0x09}),
		},
		{
			"nitroGenesisBlock",
			EncodeNitroGenesisBlock(),
			genesisWord,
			func(n *NodeInterface) (any, error) {
				return n.NitroGenesisBlock(t.Context(), opts, NewNitroGenesisBlockRequest(contract))
			},
			"22207817",
		},
		{
			"blockL1Num",
			l1NumData,
			uintWord,
			func(n *NodeInterface) (any, error) {
				return n.BlockL1Num(t.Context(), opts, NewBlockL1NumRequest(contract, 600))
			},
			"77",
		},
		{
			"l2BlockRangeForL1",
			rangeData,
			rangeWord,
			func(n *NodeInterface) (any, error) {
				r, err := n.L2BlockRangeForL1(t.Context(), opts, NewL2BlockRangeForL1Request(contract, 700))
				if err != nil {
					return nil, err
				}
				return fmt.Sprint(r.FirstBlock, r.LastBlock), nil
			},
			"10 12",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params := e.Params.([]any)
				call := params[0].(*rpc.CallArgs)
				require.Equal(t, contract.String(), call.To)
				require.Equal(t, from.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(New(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestRestOfNodeInterfaceReadsRejectMalformedResult(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x00000000000000000000000000000000000000C8")
	blockHash := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")

	for _, result := range []string{"0x", "0x01", "0xzz"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(7)
			n := NewNodeInterfaceReader(c)

			outbox, err := n.ConstructOutboxProof(t.Context(), nil, NewConstructOutboxProofRequest(contract, 2, 0))
			require.ErrorContains(t, err, "nodeinterface: constructOutboxProof: ")
			require.Nil(t, outbox)
			batch, err := n.FindBatchContainingBlock(t.Context(), nil, NewFindBatchContainingBlockRequest(contract, 1))
			require.ErrorContains(t, err, "nodeinterface: findBatchContainingBlock: ")
			require.Zero(t, batch)
			confirmations, err := n.GetL1Confirmations(t.Context(), nil, NewGetL1ConfirmationsRequest(contract, blockHash))
			require.ErrorContains(t, err, "nodeinterface: getL1Confirmations: ")
			require.Zero(t, confirmations)
			legacy, err := n.LegacyLookupMessageBatchProof(t.Context(), nil, NewLegacyLookupMessageBatchProofRequest(contract, big.NewInt(1), 0))
			require.ErrorContains(t, err, "nodeinterface: legacyLookupMessageBatchProof: ")
			require.Nil(t, legacy)
			genesis, err := n.NitroGenesisBlock(t.Context(), nil, NewNitroGenesisBlockRequest(contract))
			require.ErrorContains(t, err, "nodeinterface: nitroGenesisBlock: ")
			require.Nil(t, genesis)
			l1Num, err := n.BlockL1Num(t.Context(), nil, NewBlockL1NumRequest(contract, 1))
			require.ErrorContains(t, err, "nodeinterface: blockL1Num: ")
			require.Zero(t, l1Num)
			blockRange, err := n.L2BlockRangeForL1(t.Context(), nil, NewL2BlockRangeForL1Request(contract, 1))
			require.ErrorContains(t, err, "nodeinterface: l2BlockRangeForL1: ")
			require.Nil(t, blockRange)
		})
	}
}

func TestRestOfNodeInterfaceRejectInvalidRequestWithoutRPC(t *testing.T) {
	n := NewNodeInterfaceReader(mocks.NewClient(t))

	gas, err := n.EstimateRetryableTicket(t.Context(), nil, &EstimateRetryableTicketRequest{})
	require.EqualError(t, err, "nodeinterface: estimateRetryableTicket: invalid request: contract is nil")
	require.Zero(t, gas)
	outbox, err := n.ConstructOutboxProof(t.Context(), nil, NewConstructOutboxProofRequest(DefaultNodeInterfaceAddress(), 1, 1))
	require.EqualError(t, err, "nodeinterface: constructOutboxProof: invalid request: leaf 1 is not below size 1")
	require.Nil(t, outbox)
	batch, err := n.FindBatchContainingBlock(t.Context(), nil, &FindBatchContainingBlockRequest{})
	require.EqualError(t, err, "nodeinterface: findBatchContainingBlock: invalid request: contract is nil")
	require.Zero(t, batch)
	confirmations, err := n.GetL1Confirmations(t.Context(), nil, NewGetL1ConfirmationsRequest(DefaultNodeInterfaceAddress(), nil))
	require.EqualError(t, err, "nodeinterface: getL1Confirmations: invalid request: blockHash is nil")
	require.Zero(t, confirmations)
	legacy, err := n.LegacyLookupMessageBatchProof(t.Context(), nil, NewLegacyLookupMessageBatchProofRequest(DefaultNodeInterfaceAddress(), nil, 0))
	require.EqualError(t, err, "nodeinterface: legacyLookupMessageBatchProof: invalid request: batchNum is nil")
	require.Nil(t, legacy)
	genesis, err := n.NitroGenesisBlock(t.Context(), nil, &NitroGenesisBlockRequest{})
	require.EqualError(t, err, "nodeinterface: nitroGenesisBlock: invalid request: contract is nil")
	require.Nil(t, genesis)
	l1Num, err := n.BlockL1Num(t.Context(), nil, &BlockL1NumRequest{})
	require.EqualError(t, err, "nodeinterface: blockL1Num: invalid request: contract is nil")
	require.Zero(t, l1Num)
	blockRange, err := n.L2BlockRangeForL1(t.Context(), nil, &L2BlockRangeForL1Request{})
	require.EqualError(t, err, "nodeinterface: l2BlockRangeForL1: invalid request: contract is nil")
	require.Nil(t, blockRange)
}

func TestEstimateRetryableTicketUsesEstimateGas(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x00000000000000000000000000000000000000C8")
	sender := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	refund := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	override := rpc.NewStateOverride().WithBalance(sender, big.NewInt(1))
	deposit := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
	creation, err := EncodeEstimateRetryableTicket(sender, deposit, types.NewAddressFromBytes(nil), big.NewInt(0), refund, refund, []byte{0x60})
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHEstimateGas, e.Method)
		params := e.Params.([]any)
		require.Len(t, params, 3)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Empty(t, call.From)
		require.Equal(t, "0x5", call.Value)
		require.Equal(t, encoding.Hex.EncodePrefixed(creation), call.Data)
		require.Equal(t, "0x20", params[1])
		require.Same(t, override, params[2])
		*e.Result.(*string) = "0x1d4c0"
		return nil
	}).Once()

	gas, err := NewNodeInterfaceReader(c).EstimateRetryableTicket(t.Context(), bind.NewCallOptions().WithFrom(sender).WithValue(big.NewInt(5)).WithBlock("0x20").WithStateOverride(override), NewEstimateRetryableTicketRequest(contract, sender, deposit, nil, big.NewInt(0), refund, refund, []byte{0x60}))
	require.NoError(t, err)
	require.Equal(t, uint64(120_000), gas)

	failing := mocks.NewClient(t)
	failing.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "insufficient funds"}).Once()
	_, err = NewNodeInterfaceReader(failing).EstimateRetryableTicket(t.Context(), nil, NewEstimateRetryableTicketRequest(contract, sender, deposit, refund, big.NewInt(0), refund, refund, nil))
	require.ErrorContains(t, err, "nodeinterface: estimateRetryableTicket: ")
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)

	garbage := mocks.NewClient(t)
	garbage.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0xzz"
		return nil
	}).Once()
	_, err = NewNodeInterfaceReader(garbage).EstimateRetryableTicket(t.Context(), nil, NewEstimateRetryableTicketRequest(contract, sender, deposit, refund, big.NewInt(0), refund, refund, nil))
	require.ErrorContains(t, err, "nodeinterface: estimateRetryableTicket: ")
}
