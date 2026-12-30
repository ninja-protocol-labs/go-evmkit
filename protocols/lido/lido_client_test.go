package lido

import (
	"context"
	"encoding/json/jsontext"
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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestLidoUintReadsSendCallAndDecode(t *testing.T) {
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	beef := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x197d8bd")
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(797949761936416))
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata string
		call     func(r *LidoReader) (*big.Int, error)
	}{
		{"sharesOf", "0xf5eb42dc000000000000000000000000000000000000000000000000000000000000dead", func(r *LidoReader) (*big.Int, error) {
			return r.SharesOf(t.Context(), opts, NewSharesOfRequest(steth, user))
		}},
		{"getSharesByPooledEth", "0x1920845100000000000000000000000000000000000000000000000000038d7ea4c68000", func(r *LidoReader) (*big.Int, error) {
			return r.GetSharesByPooledEth(t.Context(), opts, NewPooledEthRequest(steth, big.NewInt(1_000_000_000_000_000)))
		}},
		{"getPooledEthByShares", "0x7a28fb880000000000000000000000000000000000000000000000000000000000000007", func(r *LidoReader) (*big.Int, error) {
			return r.GetPooledEthByShares(t.Context(), opts, NewSharesRequest(steth, big.NewInt(7)))
		}},
		{"getPooledEthBySharesRoundUp", "0x0103349c0000000000000000000000000000000000000000000000000000000000000007", func(r *LidoReader) (*big.Int, error) {
			return r.GetPooledEthBySharesRoundUp(t.Context(), opts, NewSharesRequest(steth, big.NewInt(7)))
		}},
		{"getTotalPooledEther", "0x37cfdaca", func(r *LidoReader) (*big.Int, error) {
			return r.GetTotalPooledEther(t.Context(), opts, NewLidoRequest(steth))
		}},
		{"getTotalShares", "0xd5002f2e", func(r *LidoReader) (*big.Int, error) {
			return r.GetTotalShares(t.Context(), opts, NewLidoRequest(steth))
		}},
		{"getBufferedEther", "0x47b714e0", func(r *LidoReader) (*big.Int, error) {
			return r.GetBufferedEther(t.Context(), opts, NewLidoRequest(steth))
		}},
		{"getCurrentStakeLimit", "0x609c4c6c", func(r *LidoReader) (*big.Int, error) {
			return r.GetCurrentStakeLimit(t.Context(), opts, NewLidoRequest(steth))
		}},
		{"getContractVersion", "0x8aa10435", func(r *LidoReader) (*big.Int, error) {
			return r.GetContractVersion(t.Context(), opts, NewLidoRequest(steth))
		}},
		{"transferShares", "0x8fcb4e5b000000000000000000000000000000000000000000000000000000000000beef0000000000000000000000000000000000000000000000000000000000000005", func(r *LidoReader) (*big.Int, error) {
			return r.CallTransferShares(t.Context(), opts, NewTransferSharesRequest(steth, beef, big.NewInt(5)))
		}},
		{"transferSharesFrom", "0x6d780459000000000000000000000000000000000000000000000000000000000000dead000000000000000000000000000000000000000000000000000000000000beef0000000000000000000000000000000000000000000000000000000000000005", func(r *LidoReader) (*big.Int, error) {
			return r.CallTransferSharesFrom(t.Context(), opts, NewTransferSharesFromRequest(steth, user, beef, big.NewInt(5)))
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
				require.Equal(t, steth.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, tc.calldata, call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "0x197d8bd", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
				return nil
			}).Once()

			got, err := tc.call(NewLidoReader(c))
			require.NoError(t, err)
			require.Equal(t, "797949761936416", got.String())
		})
	}
}

func TestLidoStructReadsDecode(t *testing.T) {
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	locator := types.MustNewAddressFromHex("0xC1d0b3DE6792Bf6b4b37EccdcC24e45978Cfd2Eb")
	trueWord, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	locatorWord, err := abi.Pack(abi.NewTypes(abi.Address), locator)
	require.NoError(t, err)
	info, err := abi.Pack(abi.NewTypes(abi.Bool, abi.Bool, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256), false, true, big.NewInt(150_000), big.NewInt(150_000), big.NewInt(6400), big.NewInt(149_984), big.NewInt(26728989))
	require.NoError(t, err)
	domain, err := abi.Pack(abi.NewTypes(abi.String, abi.String, abi.Uint256, abi.Address), "Liquid staked Ether 2.0", "2", big.NewInt(1), steth)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	for _, result := range [][]byte{trueWord, locatorWord, info, domain} {
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
			return nil
		}).Once()
	}
	r := NewLidoReader(c)
	req := NewLidoRequest(steth)

	paused, err := r.IsStakingPaused(t.Context(), nil, req)
	require.NoError(t, err)
	require.True(t, paused)
	gotLocator, err := r.GetLidoLocator(t.Context(), nil, req)
	require.NoError(t, err)
	require.True(t, gotLocator.Equal(locator))
	gotInfo, err := r.GetStakeLimitFullInfo(t.Context(), nil, req)
	require.NoError(t, err)
	require.Equal(t, NewStakeLimitInfo(false, true, big.NewInt(150_000), big.NewInt(150_000), big.NewInt(6400), big.NewInt(149_984), big.NewInt(26728989)), gotInfo)
	gotDomain, err := r.EIP712Domain(t.Context(), nil, req)
	require.NoError(t, err)
	require.Equal(t, "Liquid staked Ether 2.0", gotDomain.Name)
	require.Equal(t, "2", gotDomain.Version)
	require.Equal(t, "1", gotDomain.ChainID.String())
	require.True(t, gotDomain.VerifyingContract.Equal(steth))
}

func TestLidoReadsRejectInvalidRequestWithoutRPC(t *testing.T) {
	r := NewLidoReader(mocks.NewClient(t))
	ctx := t.Context()

	for name, call := range map[string]func() (any, error){
		"sharesOf":                    func() (any, error) { return r.SharesOf(ctx, nil, &SharesOfRequest{}) },
		"getSharesByPooledEth":        func() (any, error) { return r.GetSharesByPooledEth(ctx, nil, &PooledEthRequest{}) },
		"getPooledEthByShares":        func() (any, error) { return r.GetPooledEthByShares(ctx, nil, &SharesRequest{}) },
		"getPooledEthBySharesRoundUp": func() (any, error) { return r.GetPooledEthBySharesRoundUp(ctx, nil, &SharesRequest{}) },
		"getTotalPooledEther":         func() (any, error) { return r.GetTotalPooledEther(ctx, nil, &LidoRequest{}) },
		"getTotalShares":              func() (any, error) { return r.GetTotalShares(ctx, nil, &LidoRequest{}) },
		"getBufferedEther":            func() (any, error) { return r.GetBufferedEther(ctx, nil, &LidoRequest{}) },
		"getCurrentStakeLimit":        func() (any, error) { return r.GetCurrentStakeLimit(ctx, nil, &LidoRequest{}) },
		"getStakeLimitFullInfo":       func() (any, error) { return r.GetStakeLimitFullInfo(ctx, nil, &LidoRequest{}) },
		"isStakingPaused":             func() (any, error) { return r.IsStakingPaused(ctx, nil, &LidoRequest{}) },
		"getContractVersion":          func() (any, error) { return r.GetContractVersion(ctx, nil, &LidoRequest{}) },
		"getLidoLocator":              func() (any, error) { return r.GetLidoLocator(ctx, nil, &LidoRequest{}) },
		"eip712Domain":                func() (any, error) { return r.EIP712Domain(ctx, nil, &LidoRequest{}) },
		"submit":                      func() (any, error) { return r.CallSubmit(ctx, nil, &SubmitRequest{}) },
		"transferShares":              func() (any, error) { return r.CallTransferShares(ctx, nil, &TransferSharesRequest{}) },
		"transferSharesFrom":          func() (any, error) { return r.CallTransferSharesFrom(ctx, nil, &TransferSharesFromRequest{}) },
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.EqualError(t, err, "lido: "+name+": invalid request: contract is nil", name)
	}
}

func TestLidoReadsRejectMalformedResult(t *testing.T) {
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(6)
			r := NewLidoReader(c)
			req := NewLidoRequest(steth)

			for name, call := range map[string]func() (any, error){
				"sharesOf":              func() (any, error) { return r.SharesOf(t.Context(), nil, NewSharesOfRequest(steth, user)) },
				"getTotalPooledEther":   func() (any, error) { return r.GetTotalPooledEther(t.Context(), nil, req) },
				"getStakeLimitFullInfo": func() (any, error) { return r.GetStakeLimitFullInfo(t.Context(), nil, req) },
				"isStakingPaused":       func() (any, error) { return r.IsStakingPaused(t.Context(), nil, req) },
				"getLidoLocator":        func() (any, error) { return r.GetLidoLocator(t.Context(), nil, req) },
				"eip712Domain":          func() (any, error) { return r.EIP712Domain(t.Context(), nil, req) },
			} {
				_, err := call()
				require.ErrorContains(t, err, "lido: "+name+": ", name)
			}
		})
	}
}

func TestLidoReadsMapRevertAndKeepTransportErrors(t *testing.T) {
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	packed, err := abi.Pack(abi.NewTypes(abi.String), "ETH_TOO_LARGE")
	require.NoError(t, err)
	data := encoding.Hex.EncodePrefixed(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...))

	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted: ETH_TOO_LARGE", Data: jsontext.Value(`"` + data + `"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", revert)).Once()
	shares, err := NewLidoReader(c).GetSharesByPooledEth(t.Context(), nil, NewPooledEthRequest(steth, new(big.Int).Lsh(big.NewInt(1), 200)))
	require.Nil(t, shares)
	require.ErrorIs(t, err, ErrAmountTooLarge)
	require.ErrorIs(t, err, revert)
	require.ErrorContains(t, err, "lido: getSharesByPooledEth: amount too large: ")

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	total, err := NewLidoReader(c).GetTotalShares(t.Context(), nil, NewLidoRequest(steth))
	require.Nil(t, total)
	require.ErrorIs(t, err, dial)
	require.NotErrorIs(t, err, ErrUnknown)
}

func TestCallSubmitSendsAmountAsValue(t *testing.T) {
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(797949761936416))
	require.NoError(t, err)
	opts := bind.NewCallOptions().WithFrom(user)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, steth.String(), call.To)
		require.Equal(t, user.String(), call.From)
		require.Equal(t, "0x38d7ea4c68000", call.Value)
		require.Equal(t, "0xa1903eab0000000000000000000000000000000000000000000000000000000000000000", call.Data)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
		return nil
	}).Once()

	shares, err := NewLidoReader(c).CallSubmit(t.Context(), opts, NewSubmitRequest(steth, zero, big.NewInt(1_000_000_000_000_000)))
	require.NoError(t, err)
	require.Equal(t, "797949761936416", shares.String())
	require.Nil(t, opts.Value)

	shares, err = NewLidoReader(mocks.NewClient(t)).CallSubmit(t.Context(), bind.NewCallOptions().WithFrom(user).WithValue(big.NewInt(1)), NewSubmitRequest(steth, zero, big.NewInt(1)))
	require.Nil(t, shares)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.EqualError(t, err, "lido: submit: invalid options: value must be nil, the request amount is sent")
}

func TestSubmitSignsAndSendsAmountAsValue(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	referral := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	calldata, err := EncodeSubmit(referral)
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(3).
		WithGasLimit(120_000).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))
	opts := bind.NewTransactOptions(key, tmpl)

	var raw []byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Once()

	signed, err := NewLido(c).Submit(t.Context(), opts, NewSubmitRequest(steth, referral, big.NewInt(1_000_000_000_000_000)))
	require.NoError(t, err)
	hash, err := signed.Hash()
	require.NoError(t, err)
	require.True(t, hash.Equal(core.Keccak256(raw)))
	require.Nil(t, opts.Value)

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(steth))
	require.Equal(t, "1000000000000000", dyn.Value.String())
	require.Equal(t, calldata, dyn.Data)
	got, err := decoded.Sender()
	require.NoError(t, err)
	require.True(t, got.Equal(sender))
}

func TestTransferSharesWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	owner := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	recipient := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	transferData, err := EncodeTransferShares(recipient, big.NewInt(5))
	require.NoError(t, err)
	transferFromData, err := EncodeTransferSharesFrom(owner, recipient, big.NewInt(5))
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(4).
		WithGasLimit(90_000).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	for _, tc := range []struct {
		name string
		data []byte
		send func(w *LidoWriter) (core.Transaction, error)
	}{
		{"transferShares", transferData, func(w *LidoWriter) (core.Transaction, error) {
			return w.TransferShares(t.Context(), bind.NewTransactOptions(key, tmpl), NewTransferSharesRequest(steth, recipient, big.NewInt(5)))
		}},
		{"transferSharesFrom", transferFromData, func(w *LidoWriter) (core.Transaction, error) {
			return w.TransferSharesFrom(t.Context(), bind.NewTransactOptions(key, tmpl), NewTransferSharesFromRequest(steth, owner, recipient, big.NewInt(5)))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var raw []byte
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
				raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
				require.NoError(t, err)
				*e.Result.(*string) = core.Keccak256(raw).String()
				return nil
			}).Once()

			signed, err := tc.send(NewLidoWriter(c))
			require.NoError(t, err)
			require.Equal(t, uint64(4), signed.AddressNonce())

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(steth))
			require.Equal(t, "0", dyn.Value.String())
			require.Equal(t, tc.data, dyn.Data)
		})
	}
}

func TestLidoWritesRejectWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	recipient := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	w := NewLidoWriter(mocks.NewClient(t))
	ctx := t.Context()

	for _, tc := range []struct {
		send func() (core.Transaction, error)
		is   error
		want string
	}{
		{func() (core.Transaction, error) {
			return w.Submit(ctx, bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), &SubmitRequest{})
		}, bind.ErrInvalidRequest, "lido: submit: invalid request: contract is nil"},
		{func() (core.Transaction, error) {
			return w.Submit(ctx, nil, NewSubmitRequest(steth, recipient, big.NewInt(1)))
		}, bind.ErrInvalidOptions, "lido: submit: invalid options: options are nil"},
		{func() (core.Transaction, error) {
			return w.Submit(ctx, bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(1)), NewSubmitRequest(steth, recipient, big.NewInt(1)))
		}, bind.ErrInvalidOptions, "lido: submit: invalid options: value must be nil, the request amount is sent"},
		{func() (core.Transaction, error) {
			return w.TransferShares(ctx, nil, NewTransferSharesRequest(steth, nil, big.NewInt(1)))
		}, bind.ErrInvalidRequest, "lido: transferShares: invalid request: recipient is nil"},
		{func() (core.Transaction, error) {
			return w.TransferShares(ctx, bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(1)), NewTransferSharesRequest(steth, recipient, big.NewInt(1)))
		}, bind.ErrInvalidRequest, "lido: transferShares: invalid request: value 1 sent to a nonpayable function"},
		{func() (core.Transaction, error) {
			return w.TransferShares(ctx, nil, NewTransferSharesRequest(steth, recipient, big.NewInt(1)))
		}, bind.ErrInvalidOptions, "lido: transferShares: bind: transact: invalid options: options is nil"},
		{func() (core.Transaction, error) {
			return w.TransferSharesFrom(ctx, nil, NewTransferSharesFromRequest(steth, nil, recipient, big.NewInt(1)))
		}, bind.ErrInvalidRequest, "lido: transferSharesFrom: invalid request: sender is nil"},
		{func() (core.Transaction, error) {
			return w.TransferSharesFrom(ctx, bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(2)), NewTransferSharesFromRequest(steth, recipient, recipient, big.NewInt(1)))
		}, bind.ErrInvalidRequest, "lido: transferSharesFrom: invalid request: value 2 sent to a nonpayable function"},
	} {
		signed, err := tc.send()
		require.Nil(t, signed, tc.want)
		require.ErrorIs(t, err, tc.is, tc.want)
		require.EqualError(t, err, tc.want)
	}
}

func TestLidoWritesMapEstimateRevert(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	recipient := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(5).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	for _, tc := range []struct {
		reason string
		want   error
		send   func(w *LidoWriter) (core.Transaction, error)
	}{
		{"STAKING_PAUSED", ErrStakingPaused, func(w *LidoWriter) (core.Transaction, error) {
			return w.Submit(t.Context(), bind.NewTransactOptions(key, tmpl), NewSubmitRequest(steth, recipient, big.NewInt(1)))
		}},
		{"ZERO_DEPOSIT", ErrZeroDeposit, func(w *LidoWriter) (core.Transaction, error) {
			return w.Submit(t.Context(), bind.NewTransactOptions(key, tmpl), NewSubmitRequest(steth, recipient, big.NewInt(0)))
		}},
		{"BALANCE_EXCEEDED", erc20.ErrInsufficientBalance, func(w *LidoWriter) (core.Transaction, error) {
			return w.TransferShares(t.Context(), bind.NewTransactOptions(key, tmpl), NewTransferSharesRequest(steth, recipient, big.NewInt(1)))
		}},
		{"ALLOWANCE_EXCEEDED", erc20.ErrInsufficientAllowance, func(w *LidoWriter) (core.Transaction, error) {
			return w.TransferSharesFrom(t.Context(), bind.NewTransactOptions(key, tmpl), NewTransferSharesFromRequest(steth, recipient, recipient, big.NewInt(1)))
		}},
	} {
		packed, err := abi.Pack(abi.NewTypes(abi.String), tc.reason)
		require.NoError(t, err)
		revert := &rpc.ResponseError{Code: 3, Message: "execution reverted: " + tc.reason, Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...)) + `"`)}
		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
			return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, revert)
		}).Once()

		signed, err := tc.send(NewLidoWriter(c))
		require.Nil(t, signed, tc.reason)
		require.ErrorIs(t, err, tc.want, tc.reason)
		require.ErrorIs(t, err, revert, tc.reason)
	}
}

func TestLidoWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	recipient := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(9).
		WithGasLimit(120_000).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "insufficient funds for gas * price + value"}).Twice()

	signed, err := NewLidoWriter(c).Submit(t.Context(), bind.NewTransactOptions(key, tmpl), NewSubmitRequest(steth, recipient, big.NewInt(1)))
	require.ErrorContains(t, err, "lido: submit: ")
	require.ErrorContains(t, err, "insufficient funds")
	require.NotErrorIs(t, err, ErrUnknown)
	require.NotNil(t, signed)
	require.Equal(t, uint64(9), signed.AddressNonce())
}

func TestLidoPromotesERC20AndPermit(t *testing.T) {
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	owner := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	balanceOfData, err := erc20.EncodeBalanceOf(owner)
	require.NoError(t, err)
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(42))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, steth.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(balanceOfData), call.Data)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
		return nil
	}).Once()
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, "0x7ecebe00000000000000000000000000000000000000000000000000000000000000dead", call.Data)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
		return nil
	}).Once()
	l := NewLido(c)

	balance, err := l.BalanceOf(t.Context(), nil, erc20.NewBalanceOfRequest(steth, owner))
	require.NoError(t, err)
	require.Equal(t, "42", balance.String())
	nonce, err := l.Nonces(t.Context(), nil, erc2612.NewNoncesRequest(steth, owner))
	require.NoError(t, err)
	require.Equal(t, "42", nonce.String())
}

func TestLidoCallsRequireFromAndRejectValue(t *testing.T) {
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	wsteth := types.MustNewAddressFromHex("0x7f39C581F595B53c5cb19bD0b3f8dA6c935E2Ca0")
	queue := types.MustNewAddressFromHex("0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	sig, err := types.NewSignatureFromRSV(big.NewInt(1), big.NewInt(1), 0)
	require.NoError(t, err)
	amounts := []*big.Int{big.NewInt(1000)}
	permit := NewPermitInput(big.NewInt(1000), big.NewInt(1), sig)
	l := NewLidoReader(mocks.NewClient(t))
	w := NewWstETHReader(mocks.NewClient(t))
	q := NewWithdrawalQueueReader(mocks.NewClient(t))

	for name, call := range map[string]func(opts *bind.CallOptions) error{
		"transferShares": func(opts *bind.CallOptions) error {
			_, err := l.CallTransferShares(t.Context(), opts, NewTransferSharesRequest(steth, user, big.NewInt(5)))
			return err
		},
		"transferSharesFrom": func(opts *bind.CallOptions) error {
			_, err := l.CallTransferSharesFrom(t.Context(), opts, NewTransferSharesFromRequest(steth, user, user, big.NewInt(5)))
			return err
		},
		"wrap": func(opts *bind.CallOptions) error {
			_, err := w.CallWrap(t.Context(), opts, NewWrapRequest(wsteth, big.NewInt(1000)))
			return err
		},
		"unwrap": func(opts *bind.CallOptions) error {
			_, err := w.CallUnwrap(t.Context(), opts, NewUnwrapRequest(wsteth, big.NewInt(1000)))
			return err
		},
		"requestWithdrawals": func(opts *bind.CallOptions) error {
			_, err := q.CallRequestWithdrawals(t.Context(), opts, NewRequestWithdrawalsRequest(queue, amounts, user))
			return err
		},
		"requestWithdrawalsWstETH": func(opts *bind.CallOptions) error {
			_, err := q.CallRequestWithdrawalsWstETH(t.Context(), opts, NewRequestWithdrawalsRequest(queue, amounts, user))
			return err
		},
		"requestWithdrawalsWithPermit": func(opts *bind.CallOptions) error {
			_, err := q.CallRequestWithdrawalsWithPermit(t.Context(), opts, NewRequestWithdrawalsWithPermitRequest(queue, amounts, user, permit))
			return err
		},
		"requestWithdrawalsWstETHWithPermit": func(opts *bind.CallOptions) error {
			_, err := q.CallRequestWithdrawalsWstETHWithPermit(t.Context(), opts, NewRequestWithdrawalsWithPermitRequest(queue, amounts, user, permit))
			return err
		},
	} {
		for _, opts := range []*bind.CallOptions{nil, bind.NewCallOptions(), bind.NewCallOptions().WithFrom(types.ZeroAddress())} {
			err := call(opts)
			require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
			require.ErrorContains(t, err, "lido: "+name+": invalid request: opts.From is unset", name)
		}
		err := call(bind.NewCallOptions().WithFrom(user).WithValue(big.NewInt(1)))
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.EqualError(t, err, "lido: "+name+": invalid request: value 1 sent to a nonpayable function", name)
	}

	for _, opts := range []*bind.CallOptions{nil, bind.NewCallOptions().WithFrom(types.ZeroAddress())} {
		_, err := l.CallSubmit(t.Context(), opts, NewSubmitRequest(steth, types.ZeroAddress(), big.NewInt(1)))
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, "lido: submit: invalid request: opts.From is unset, and stETH would mint to the zero address")
	}
}
