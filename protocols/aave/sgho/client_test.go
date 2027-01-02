package sgho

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestUintReadsSendCallAndDecode(t *testing.T) {
	vault := types.MustNewAddressFromHex("0xE1753F2e00940cC31213dd92013cF019DFE4ca1d")

	for _, tc := range []struct {
		name     string
		calldata string
		call     func(c rpc.Client) (*big.Int, error)
	}{
		{"maxSafeRate", "0x288b651c", func(c rpc.Client) (*big.Int, error) {
			return NewSGho(c).MaxSafeRate(t.Context(), nil, NewSGhoRequest(vault))
		}},
		{"targetRate", "0xcc8fd393", func(c rpc.Client) (*big.Int, error) {
			return NewSGho(c).TargetRate(t.Context(), nil, NewSGhoRequest(vault))
		}},
		{"supplyCap", "0x8f770ad0", func(c rpc.Client) (*big.Int, error) {
			return NewSGho(c).SupplyCap(t.Context(), nil, NewSGhoRequest(vault))
		}},
		{"yieldIndex", "0xfae47729", func(c rpc.Client) (*big.Int, error) {
			return NewSGho(c).YieldIndex(t.Context(), nil, NewSGhoRequest(vault))
		}},
		{"lastUpdate", "0xc0463711", func(c rpc.Client) (*big.Int, error) {
			return NewSGho(c).LastUpdate(t.Context(), nil, NewSGhoRequest(vault))
		}},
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
				require.Equal(t, vault.String(), call.To)
				require.Equal(t, tc.calldata, call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "latest", params[1])
				*e.Result.(*string) = "0x00000000000000000000000000000000000000000000000000000000000004d2"
				return nil
			}).Once()

			got, err := tc.call(c)
			require.NoError(t, err)
			require.Equal(t, "1234", got.String())
		})
	}
}

func TestOtherReadsSendCallAndDecode(t *testing.T) {
	vault := types.MustNewAddressFromHex("0xE1753F2e00940cC31213dd92013cF019DFE4ca1d")
	var calls []string
	results := []string{
		"0x00000000000000000000000040d16fc0246ad3160ccc09b8d0d3a2cd28ae6c2f",
		"0x0000000000000000000000000000000000000000000000000000000000000002",
		"0x0000000000000000000000000000000000000000000000000000000000000001",
		"0x00000000000000000000000000000000000000000000000000000000000001b9000000000000000000000000000000000000000000000000000000006b2c4e4f",
	}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call, ok := e.Params.([]any)[0].(*rpc.CallArgs)
		require.True(t, ok)
		require.Equal(t, vault.String(), call.To)
		calls = append(calls, call.Data)
		*e.Result.(*string) = results[len(calls)-1]
		return nil
	}).Times(4)
	s := NewSGho(c)

	gho, err := s.GHO(t.Context(), nil, NewSGhoRequest(vault))
	require.NoError(t, err)
	require.True(t, gho.Equal(types.MustNewAddressFromHex("0x40D16FC0246aD3160Ccc09B8D0D3A2cD28aE6C2f")))
	revision, err := s.Revision(t.Context(), nil, NewSGhoRequest(vault))
	require.NoError(t, err)
	require.Equal(t, uint64(2), revision)
	paused, err := s.Paused(t.Context(), nil, NewSGhoRequest(vault))
	require.NoError(t, err)
	require.True(t, paused)
	pending, err := s.PendingTargetRate(t.Context(), nil, NewSGhoRequest(vault))
	require.NoError(t, err)
	require.Equal(t, *NewPendingTargetRate(big.NewInt(441), big.NewInt(1798065743)), *pending)
	require.Equal(t, []string{"0xb8d008f3", "0x56fae25d", "0x5c975abb", "0x4d916644"}, calls)
}

func TestDepositWithPermitSimulatesAndSends(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	vault := types.MustNewAddressFromHex("0xE1753F2e00940cC31213dd92013cF019DFE4ca1d")
	receiver := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	r, _ := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	sv, _ := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
	sig, err := types.NewSignatureFromRSV(r, sv, 0)
	require.NoError(t, err)
	req := NewDepositWithPermitRequest(vault, big.NewInt(1_000_000_000_000_000_000), receiver, big.NewInt(1800000000), sig)
	want := "0x03fc97470000000000000000000000000000000000000000000000000de0b6b3a7640000000000000000000000000000000000000000000000000000000000000000dead000000000000000000000000000000000000000000000000000000006b49d200000000000000000000000000000000000000000000000000000000000000001b11111111111111111111111111111111111111111111111111111111111111112222222222222222222222222222222222222222222222222222222222222222"
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(4).
		WithGasLimit(250_000).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call, ok := e.Params.([]any)[0].(*rpc.CallArgs)
		require.True(t, ok)
		require.Equal(t, sender.String(), call.From)
		require.Equal(t, want, call.Data)
		*e.Result.(*string) = "0x00000000000000000000000000000000000000000000000000000000000004d2"
		return nil
	}).Once()
	shares, err := NewSGho(c).CallDepositWithPermit(t.Context(), bind.NewCallOptions().WithFrom(sender), req)
	require.NoError(t, err)
	require.Equal(t, "1234", shares.String())

	_, err = NewSGho(mocks.NewClient(t)).CallDepositWithPermit(t.Context(), nil, req)
	require.EqualError(t, err, "sgho: callDepositWithPermit: invalid request: opts.From is unset, and the permit signer and payer must be the sender")
	_, err = NewSGho(mocks.NewClient(t)).CallDepositWithPermit(t.Context(), bind.NewCallOptions().WithFrom(sender).WithValue(big.NewInt(1)), req)
	require.EqualError(t, err, "sgho: callDepositWithPermit: invalid request: value 1 sent to a nonpayable function")

	var raw []byte
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Once()
	signed, err := NewSGho(c).DepositWithPermit(t.Context(), bind.NewTransactOptions(key, tmpl), req)
	require.NoError(t, err)
	require.Equal(t, uint64(4), signed.AddressNonce())
	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(vault))
	require.Equal(t, "0", dyn.Value.String())
	require.Equal(t, want, encoding.Hex.EncodePrefixed(dyn.Data))
	from, err := decoded.Sender()
	require.NoError(t, err)
	require.True(t, from.Equal(sender))

	signed, err = NewSGho(mocks.NewClient(t)).DepositWithPermit(t.Context(), bind.NewTransactOptions(key, tmpl).WithValue(big.NewInt(1)), req)
	require.Nil(t, signed)
	require.EqualError(t, err, "sgho: depositWithPermit: invalid request: value 1 sent to a nonpayable function")
	signed, err = NewSGho(mocks.NewClient(t)).DepositWithPermit(t.Context(), nil, req)
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
}

func TestRequestsRejectedWithoutRPC(t *testing.T) {
	vault := types.MustNewAddressFromHex("0xE1753F2e00940cC31213dd92013cF019DFE4ca1d")
	c := mocks.NewClient(t)

	_, err := NewSGho(c).TargetRate(t.Context(), nil, nil)
	require.EqualError(t, err, "sgho: targetRate: invalid request: request is nil")
	_, err = NewSGho(c).PendingTargetRate(t.Context(), nil, NewSGhoRequest(nil))
	require.EqualError(t, err, "sgho: pendingTargetRate: invalid request: contract is nil")
	signed, err := NewSGho(c).DepositWithPermit(t.Context(), nil, NewDepositWithPermitRequest(vault, big.NewInt(1), nil, big.NewInt(1), nil))
	require.Nil(t, signed)
	require.EqualError(t, err, "sgho: depositWithPermit: invalid request: receiver is nil")
}

func TestReadsRejectMalformedResult(t *testing.T) {
	vault := types.MustNewAddressFromHex("0xE1753F2e00940cC31213dd92013cF019DFE4ca1d")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x01"
		return nil
	}).Twice()

	_, err := NewSGho(c).PendingTargetRate(t.Context(), nil, NewSGhoRequest(vault))
	require.ErrorContains(t, err, "sgho: pendingTargetRate: sgho: decodePendingTargetRate: ")
	_, err = NewSGho(c).Paused(t.Context(), nil, NewSGhoRequest(vault))
	require.ErrorContains(t, err, "sgho: paused: sgho: decodePaused: ")
}

func TestReadsAndWritesMapReverts(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	vault := types.MustNewAddressFromHex("0xE1753F2e00940cC31213dd92013cF019DFE4ca1d")
	receiver := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	r, _ := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	sv, _ := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
	sig, err := types.NewSignatureFromRSV(r, sv, 0)
	require.NoError(t, err)
	req := NewDepositWithPermitRequest(vault, big.NewInt(1), receiver, big.NewInt(1800000000), sig)
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(5).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))
	zeroShares := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x6edcc523"`)}
	short, err := abi.Pack(abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256), receiver, big.NewInt(0), big.NewInt(1))
	require.NoError(t, err)
	allowance := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xfb8f41b2` + encoding.Hex.Encode(short) + `"`)}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("bind: call: %w", zeroShares)).Once()
	_, err = NewSGho(c).CallDepositWithPermit(t.Context(), bind.NewCallOptions().WithFrom(receiver), req)
	require.ErrorIs(t, err, ErrInvalidShares)
	require.ErrorIs(t, err, zeroShares)

	c = mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
		return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, allowance)
	}).Once()
	signed, err := NewSGho(c).DepositWithPermit(t.Context(), bind.NewTransactOptions(key, tmpl), req)
	require.Nil(t, signed)
	require.ErrorIs(t, err, erc20.ErrInsufficientAllowance)
	require.ErrorIs(t, err, allowance)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "insufficient funds for gas * price + value"}).Twice()
	signed, err = NewSGho(c).DepositWithPermit(t.Context(), bind.NewTransactOptions(key, tmpl.WithGasLimit(250_000)), req)
	require.ErrorContains(t, err, "sgho: depositWithPermit: ")
	require.ErrorContains(t, err, "insufficient funds")
	require.NotErrorIs(t, err, ErrUnknown)
	require.NotNil(t, signed)
}

func TestSGhoPromotesERC4626AndPermit(t *testing.T) {
	vault := types.MustNewAddressFromHex("0xE1753F2e00940cC31213dd92013cF019DFE4ca1d")
	owner := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(42))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
		return nil
	}).Times(3)
	s := NewSGho(c)

	maxDeposit, err := s.MaxDeposit(t.Context(), nil, erc4626.NewMaxDepositRequest(vault, owner))
	require.NoError(t, err)
	require.Equal(t, "42", maxDeposit.String())
	nonce, err := s.Nonces(t.Context(), nil, erc2612.NewNoncesRequest(vault, owner))
	require.NoError(t, err)
	require.Equal(t, "42", nonce.String())
	balance, err := s.BalanceOf(t.Context(), nil, erc20.NewBalanceOfRequest(vault, owner))
	require.NoError(t, err)
	require.Equal(t, "42", balance.String())
}
