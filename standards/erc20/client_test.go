package erc20

import (
	"context"
	"encoding/json/jsontext"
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

func TestReadsSendCallAndDecode(t *testing.T) {
	token := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	spender := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	amount := big.NewInt(12345)
	opts := bind.NewCallOptions().WithFrom(owner).WithBlock("0x1b4")

	amountWord, err := abi.Pack(abi.NewTypes(abi.Uint256), amount)
	require.NoError(t, err)
	trueWord, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	nameWord, err := abi.Pack(abi.NewTypes(abi.String), "USD Coin")
	require.NoError(t, err)
	symbolWord, err := abi.Pack(abi.NewTypes(abi.String), "USDC")
	require.NoError(t, err)
	decimalsWord, err := abi.Pack(abi.NewTypes(abi.Uint8), uint8(6))
	require.NoError(t, err)

	balanceOfData, err := EncodeBalanceOf(owner)
	require.NoError(t, err)
	allowanceData, err := EncodeAllowance(owner, spender)
	require.NoError(t, err)
	transferData, err := EncodeTransfer(spender, amount)
	require.NoError(t, err)
	approveData, err := EncodeApprove(spender, amount)
	require.NoError(t, err)
	transferFromData, err := EncodeTransferFrom(owner, spender, amount)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(e *ERC20) (any, error)
		want     string
	}{
		{
			"totalSupply",
			EncodeTotalSupply(),
			amountWord,
			func(e *ERC20) (any, error) {
				return e.TotalSupply(t.Context(), opts, NewTotalSupplyRequest(token))
			},
			"12345",
		},
		{
			"balanceOf",
			balanceOfData,
			amountWord,
			func(e *ERC20) (any, error) {
				return e.BalanceOf(t.Context(), opts, NewBalanceOfRequest(token, owner))
			},
			"12345",
		},
		{
			"allowance",
			allowanceData,
			amountWord,
			func(e *ERC20) (any, error) {
				return e.Allowance(t.Context(), opts, NewAllowanceRequest(token, owner, spender))
			},
			"12345",
		},
		{
			"name",
			EncodeName(),
			nameWord,
			func(e *ERC20) (any, error) {
				return e.Name(t.Context(), opts, NewNameRequest(token))
			},
			"USD Coin",
		},
		{
			"symbol",
			EncodeSymbol(),
			symbolWord,
			func(e *ERC20) (any, error) {
				return e.Symbol(t.Context(), opts, NewSymbolRequest(token))
			},
			"USDC",
		},
		{
			"decimals",
			EncodeDecimals(),
			decimalsWord,
			func(e *ERC20) (any, error) {
				return e.Decimals(t.Context(), opts, NewDecimalsRequest(token))
			},
			"6",
		},
		{
			"callTransfer",
			transferData,
			trueWord,
			func(e *ERC20) (any, error) {
				return e.CallTransfer(t.Context(), opts, NewTransferRequest(token, spender, amount))
			},
			"true",
		},
		{
			"callApprove",
			approveData,
			trueWord,
			func(e *ERC20) (any, error) {
				return e.CallApprove(t.Context(), opts, NewApproveRequest(token, spender, amount))
			},
			"true",
		},
		{
			"callTransferFrom",
			transferFromData,
			trueWord,
			func(e *ERC20) (any, error) {
				return e.CallTransferFrom(t.Context(), opts, NewTransferFromRequest(token, owner, spender, amount))
			},
			"true",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				require.Len(t, params, 2)
				call, ok := params[0].(*rpc.CallArgs)
				require.True(t, ok)
				require.Equal(t, token.String(), call.To)
				require.Equal(t, owner.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x1b4", params[1])

				result, ok := e.Result.(*string)
				require.True(t, ok)
				*result = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(New(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestReadsMapRevertToSentinel(t *testing.T) {
	token := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	spender := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")

	insufficientArgs, err := abi.Pack(errInsufficientBalance.Inputs(), spender, big.NewInt(1), big.NewInt(2))
	require.NoError(t, err)
	insufficientSel := errInsufficientBalance.Selector()
	insufficient := append(append([]byte{}, insufficientSel[:]...), insufficientArgs...)

	for _, tc := range []struct {
		name   string
		data   string
		want   error
		wantNo error
	}{
		{"insufficient balance", `"` + encoding.Hex.EncodePrefixed(insufficient) + `"`, ErrInsufficientBalance, ErrUnknown},
		{"unknown selector", `"0xdeadbeef"`, ErrUnknown, ErrInsufficientBalance},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(tc.data)}).Once()

			ok, err := NewERC20Reader(c).CallTransfer(t.Context(), nil, NewTransferRequest(token, spender, big.NewInt(1)))
			require.False(t, ok)
			require.ErrorIs(t, err, tc.want)
			require.NotErrorIs(t, err, tc.wantNo)
			var rpcErr *rpc.ResponseError
			require.ErrorAs(t, err, &rpcErr)
		})
	}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "header not found"}).Once()

	n, err := NewERC20Reader(c).BalanceOf(t.Context(), nil, NewBalanceOfRequest(token, spender))
	require.Nil(t, n)
	require.NotErrorIs(t, err, ErrUnknown)
	require.ErrorContains(t, err, "header not found")
}

func TestWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	token := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	spender := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	amount := big.NewInt(12345)

	transferData, err := EncodeTransfer(spender, amount)
	require.NoError(t, err)
	approveData, err := EncodeApprove(spender, amount)
	require.NoError(t, err)
	transferFromData, err := EncodeTransferFrom(owner, spender, amount)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(e *ERC20Writer, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{
			"transfer",
			transferData,
			func(e *ERC20Writer, opts *bind.TransactOptions) (core.Transaction, error) {
				return e.Transfer(t.Context(), opts, NewTransferRequest(token, spender, amount))
			},
		},
		{
			"approve",
			approveData,
			func(e *ERC20Writer, opts *bind.TransactOptions) (core.Transaction, error) {
				return e.Approve(t.Context(), opts, NewApproveRequest(token, spender, amount))
			},
		},
		{
			"transferFrom",
			transferFromData,
			func(e *ERC20Writer, opts *bind.TransactOptions) (core.Transaction, error) {
				return e.TransferFrom(t.Context(), opts, NewTransferFromRequest(token, owner, spender, amount))
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(1)).
				WithNonce(7).
				WithGasLimit(80_000).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			var raw []byte
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				require.Len(t, params, 1)
				rawHex, ok := params[0].(string)
				require.True(t, ok)
				raw, err = encoding.Hex.Decode(rawHex)
				require.NoError(t, err)
				*e.Result.(*string) = core.Keccak256(raw).String()
				return nil
			}).Once()

			signed, err := tc.send(NewERC20Writer(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))
			require.Equal(t, uint64(7), signed.AddressNonce())

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(token))
			require.Zero(t, dyn.Value.Sign())
			require.Equal(t, tc.calldata, dyn.Data)
			from, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, from.Equal(sender))
		})
	}
}

func TestWritesMapEstimateRevertToSentinel(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	token := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	spender := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")

	args, err := abi.Pack(errInsufficientBalance.Inputs(), spender, big.NewInt(0), big.NewInt(1))
	require.NoError(t, err)
	sel := errInsufficientBalance.Selector()
	revert := append(append([]byte{}, sel[:]...), args...)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(7).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, 1, elems.Len())
		require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
		return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(revert) + `"`)})
	}).Once()

	signed, err := NewERC20Writer(c).Transfer(t.Context(), bind.NewTransactOptions(key, tmpl), NewTransferRequest(token, spender, big.NewInt(1)))
	require.ErrorIs(t, err, ErrInsufficientBalance)
	require.Nil(t, signed)
}

func TestMetadataBatchesThroughMulticall(t *testing.T) {
	multicall := types.MustNewAddressFromHex("0xca11bde05977b3631167028862be2a173976ca11")
	token := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")

	nameWord, err := abi.Pack(abi.NewTypes(abi.String), "USD Coin")
	require.NoError(t, err)
	symbolWord, err := abi.Pack(abi.NewTypes(abi.String), "USDC")
	require.NoError(t, err)
	decimalsWord, err := abi.Pack(abi.NewTypes(abi.Uint8), uint8(6))
	require.NoError(t, err)
	supplyWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1_000_000))
	require.NoError(t, err)
	result, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), []any{
		[]any{true, nameWord},
		[]any{true, symbolWord},
		[]any{true, decimalsWord},
		[]any{true, supplyWord},
	})
	require.NoError(t, err)
	calldata, err := EncodeMetadata(token, false)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, multicall.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
		return nil
	}).Once()

	m, err := NewERC20BatchReader(c).Metadata(t.Context(), nil, NewMetadataRequest(multicall, token, false))
	require.NoError(t, err)
	require.Equal(t, "USD Coin", m.Name)
	require.Equal(t, "USDC", m.Symbol)
	require.Equal(t, uint8(6), m.Decimals)
	require.Zero(t, big.NewInt(1_000_000).Cmp(m.TotalSupply))
}

func TestBalanceBatchesKeepRowOrderWhenRowsFail(t *testing.T) {
	multicall := types.MustNewAddressFromHex("0xca11bde05977b3631167028862be2a173976ca11")
	account := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	other := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	tokens := []types.Address{
		*types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"),
		*types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"),
		*types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333"),
		*types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444"),
	}
	accounts := []types.Address{*account, *other, *account, *other}

	tenWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(10))
	require.NoError(t, err)
	fortyWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(40))
	require.NoError(t, err)
	result, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Bool, abi.Bytes))), []any{
		[]any{true, tenWord},
		[]any{false, []byte{0xde, 0xad, 0xbe, 0xef}},
		[]any{true, []byte{0x01}},
		[]any{true, fortyWord},
	})
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, multicall.String(), e.Params.([]any)[0].(*rpc.CallArgs).To)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
		return nil
	}).Twice()
	r := NewERC20BatchReader(c)

	byToken, err := r.AddressBalances(t.Context(), nil, NewAddressBalancesRequest(multicall, account, tokens, true))
	require.NoError(t, err)
	require.Len(t, byToken.Tokens, 4)
	require.True(t, byToken.Address.Equal(account))
	require.True(t, (&byToken.Tokens[0]).Token.Equal(&tokens[0]))
	require.NoError(t, (&byToken.Tokens[0]).Err)
	require.Zero(t, big.NewInt(10).Cmp((&byToken.Tokens[0]).Amount))
	require.True(t, (&byToken.Tokens[1]).Token.Equal(&tokens[1]))
	require.ErrorIs(t, (&byToken.Tokens[1]).Err, ErrUnknown)
	require.ErrorContains(t, (&byToken.Tokens[1]).Err, "0xdeadbeef")
	require.Nil(t, (&byToken.Tokens[1]).Amount)
	require.True(t, (&byToken.Tokens[2]).Token.Equal(&tokens[2]))
	require.Error(t, (&byToken.Tokens[2]).Err)
	require.Nil(t, (&byToken.Tokens[2]).Amount)
	require.True(t, (&byToken.Tokens[3]).Token.Equal(&tokens[3]))
	require.NoError(t, (&byToken.Tokens[3]).Err)
	require.Zero(t, big.NewInt(40).Cmp((&byToken.Tokens[3]).Amount))

	pairs, err := r.BalancePairs(t.Context(), nil, NewBalancePairsRequest(multicall, tokens, accounts, true))
	require.NoError(t, err)
	require.Len(t, pairs, 4)
	require.True(t, (&pairs[0]).Token.Equal(&tokens[0]))
	require.True(t, (&pairs[0]).Address.Equal(account))
	require.Zero(t, big.NewInt(10).Cmp((&pairs[0]).Amount))
	require.True(t, (&pairs[1]).Token.Equal(&tokens[1]))
	require.True(t, (&pairs[1]).Address.Equal(other))
	require.ErrorIs(t, (&pairs[1]).Err, ErrUnknown)
	require.True(t, (&pairs[2]).Token.Equal(&tokens[2]))
	require.True(t, (&pairs[2]).Address.Equal(account))
	require.Error(t, (&pairs[2]).Err)
	require.True(t, (&pairs[3]).Token.Equal(&tokens[3]))
	require.True(t, (&pairs[3]).Address.Equal(other))
	require.NoError(t, (&pairs[3]).Err)
	require.Zero(t, big.NewInt(40).Cmp((&pairs[3]).Amount))
}

func TestReadsRejectMalformedResult(t *testing.T) {
	token := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")

	for _, result := range []string{"0x", "0xzz", "0x01", "0x" + "00", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(3)
			e := New(c)

			n, err := e.BalanceOf(t.Context(), nil, NewBalanceOfRequest(token, owner))
			require.Error(t, err)
			require.Nil(t, n)
			require.ErrorContains(t, err, "erc20: balanceOf: ")

			name, err := e.Name(t.Context(), nil, NewNameRequest(token))
			require.Error(t, err)
			require.Empty(t, name)

			m, err := e.Metadata(t.Context(), nil, NewMetadataRequest(owner, token, false))
			require.Error(t, err)
			require.Nil(t, m)
		})
	}
}

func TestBoolCallsAcceptEmptyReturn(t *testing.T) {
	token := types.MustNewAddressFromHex("0xdAC17F958D2ee523a2206206994597C13D831ec7")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	spender := types.MustNewAddressFromHex("0x000000000022D473030F116dDEE9F6B43aC78BA3")
	opts := bind.NewCallOptions().WithFrom(owner)

	for _, tc := range []struct {
		name string
		call func(e *ERC20Reader) (bool, error)
	}{
		{"transfer", func(e *ERC20Reader) (bool, error) {
			return e.CallTransfer(t.Context(), opts, NewTransferRequest(token, spender, big.NewInt(1)))
		}},
		{"approve", func(e *ERC20Reader) (bool, error) {
			return e.CallApprove(t.Context(), opts, NewApproveRequest(token, spender, big.NewInt(1)))
		}},
		{"transferFrom", func(e *ERC20Reader) (bool, error) {
			return e.CallTransferFrom(t.Context(), opts, NewTransferFromRequest(token, owner, spender, big.NewInt(1)))
		}},
	} {
		for _, result := range []struct {
			name string
			raw  string
			want bool
		}{
			{"empty", "0x", true},
			{"true", "0x" + "0000000000000000000000000000000000000000000000000000000000000001", true},
			{"false", "0x" + "0000000000000000000000000000000000000000000000000000000000000000", false},
		} {
			t.Run(tc.name+"/"+result.name, func(t *testing.T) {
				c := mocks.NewClient(t)
				c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
					require.Equal(t, rpc.MethodETHCall, e.Method)
					*e.Result.(*string) = result.raw
					return nil
				}).Once()

				ok, err := tc.call(NewERC20Reader(c))
				require.NoError(t, err)
				require.Equal(t, result.want, ok)
			})
		}

		t.Run(tc.name+"/short", func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = "0x01"
				return nil
			}).Once()

			ok, err := tc.call(NewERC20Reader(c))
			require.Error(t, err)
			require.False(t, ok)
		})
	}
}

func TestCallsPropagateContext(t *testing.T) {
	type marker struct{}
	ctx := context.WithValue(t.Context(), marker{}, "erc20")
	token := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	owner := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	amountWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(got context.Context, e rpc.Element) error {
		require.Equal(t, "erc20", got.Value(marker{}))
		if e.Method == rpc.MethodETHSendRawTransaction {
			raw, err := encoding.Hex.Decode(e.Params.([]any)[0].(string))
			require.NoError(t, err)
			*e.Result.(*string) = core.Keccak256(raw).String()
			return nil
		}
		if e.Method == rpc.MethodETHCall {
			*e.Result.(*string) = encoding.Hex.EncodePrefixed(amountWord)
		}
		return nil
	}).Twice()

	_, err = NewERC20Reader(c).BalanceOf(ctx, nil, NewBalanceOfRequest(token, owner))
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(1).
		WithGasLimit(60_000).
		WithGasFeeCap(big.NewInt(2)).
		WithGasTipCap(big.NewInt(1))
	_, err = NewERC20Writer(c).Transfer(ctx, bind.NewTransactOptions(key, tmpl), NewTransferRequest(token, owner, big.NewInt(1)))
	require.NoError(t, err)
}

func TestWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	token := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	to := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(9).
		WithGasLimit(60_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	var raw []byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		if e.Method == rpc.MethodETHGetTransactionByHash {
			return nil
		}
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		return &rpc.ResponseError{Code: -32000, Message: "nonce too low"}
	}).Twice()

	signed, err := NewERC20Writer(c).Transfer(t.Context(), bind.NewTransactOptions(key, tmpl), NewTransferRequest(token, to, big.NewInt(5)))
	require.Error(t, err)
	require.ErrorContains(t, err, "erc20: transfer: ")
	require.ErrorContains(t, err, "nonce too low")
	require.NotErrorIs(t, err, ErrUnknown)
	require.NotNil(t, signed)
	require.Equal(t, uint64(9), signed.AddressNonce())
	signedHash, err := signed.Hash()
	require.NoError(t, err)
	require.True(t, signedHash.Equal(core.Keccak256(raw)))
}

func TestWritesHonourBuilderTypeAndValue(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	token := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	to := types.MustNewAddressFromHex("0xba12222222228d8ba445958a75a0704d566bf2c8")
	calldata, err := EncodeApprove(to, big.NewInt(0))
	require.NoError(t, err)

	tmpl := tx.NewLegacyTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(56)).
		WithNonce(3).
		WithGasLimit(50_000).
		WithGasPrice(big.NewInt(3_000_000_000))

	var raw []byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Once()

	_, err = NewERC20Writer(c).Approve(t.Context(), bind.NewTransactOptions(key, tmpl).WithValue(big.NewInt(77)), NewApproveRequest(token, to, big.NewInt(0)))
	require.NoError(t, err)

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	legacy, ok := decoded.(*core.LegacyTx)
	require.True(t, ok, "got %T", decoded)
	require.Zero(t, big.NewInt(56).Cmp(legacy.ChainID))
	require.Equal(t, uint64(3), legacy.Nonce)
	require.Equal(t, uint64(50_000), legacy.GasLimit)
	require.Zero(t, big.NewInt(3_000_000_000).Cmp(legacy.GasPrice))
	require.Zero(t, big.NewInt(77).Cmp(legacy.Value))
	require.True(t, legacy.To.Equal(token))
	require.Equal(t, calldata, legacy.Data)
}

func TestMapRevertErrorPassesThroughNilAndUndecodable(t *testing.T) {
	require.NoError(t, MapRevertError(nil))
	var success *rpc.ResponseError
	require.NoError(t, MapRevertError(success))

	plain := fmt.Errorf("dial tcp: connection refused")
	require.Same(t, plain, MapRevertError(plain))
	empty := &rpc.ResponseError{Code: 3, Message: "execution reverted"}
	require.Same(t, empty, MapRevertError(empty))
	params := &rpc.ResponseError{Code: -32602, Message: "invalid params", Data: jsontext.Value(`"0xe450d38c"`)}
	require.Same(t, params, MapRevertError(params))
	require.ErrorIs(t, MapRevertError(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xe450d38c"`)}), ErrInsufficientBalance)
}
