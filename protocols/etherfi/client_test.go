package etherfi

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestEtherFiUintReadsSendCallAndDecode(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x308861A430be4cce5502d0A12724771Fc6DaF216")
	eeth := types.MustNewAddressFromHex("0x35fA164735182de50811E8e2E824cFb9B6118ac2")
	weeth := types.MustNewAddressFromHex("0xCd5fE23C85820F7B72D0926FC9b05b43E359b7ee")
	nft := types.MustNewAddressFromHex("0x7d5706f6ef3F89B3951E23e557CDFBC3239D4E2c")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1234))
	require.NoError(t, err)
	idWord, err := abi.Pack(abi.NewTypes(abi.Uint32), uint32(1234))
	require.NoError(t, err)
	amount := "00000000000000000000000000000000000000000000000000000000000003e8"
	userArg := "000000000000000000000000000000000000000000000000000000000000dead"

	for _, tc := range []struct {
		name     string
		to       *types.Address
		calldata string
		result   []byte
		call     func(c rpc.Client) (*big.Int, error)
	}{
		{"getTotalPooledEther", pool, "0x37cfdaca", word, func(c rpc.Client) (*big.Int, error) {
			return NewLiquidityPool(c).GetTotalPooledEther(t.Context(), nil, NewEtherFiRequest(pool))
		}},
		{"amountForShare", pool, "0x561bddf8" + amount, word, func(c rpc.Client) (*big.Int, error) {
			return NewLiquidityPool(c).AmountForShare(t.Context(), nil, NewAmountRequest(pool, big.NewInt(1000)))
		}},
		{"sharesForAmount", pool, "0x3a53acb0" + amount, word, func(c rpc.Client) (*big.Int, error) {
			return NewLiquidityPool(c).SharesForAmount(t.Context(), nil, NewAmountRequest(pool, big.NewInt(1000)))
		}},
		{"sharesForWithdrawalAmount", pool, "0x917266fa" + amount, word, func(c rpc.Client) (*big.Int, error) {
			return NewLiquidityPool(c).SharesForWithdrawalAmount(t.Context(), nil, NewAmountRequest(pool, big.NewInt(1000)))
		}},
		{"getTotalEtherClaimOf", pool, "0x51199700" + userArg, word, func(c rpc.Client) (*big.Int, error) {
			return NewLiquidityPool(c).GetTotalEtherClaimOf(t.Context(), nil, NewAccountRequest(pool, user))
		}},
		{"minWithdrawAmount", pool, "0x457e1a49", word, func(c rpc.Client) (*big.Int, error) {
			return NewLiquidityPool(c).MinWithdrawAmount(t.Context(), nil, NewEtherFiRequest(pool))
		}},
		{"maxWithdrawAmount", pool, "0xf516440c", word, func(c rpc.Client) (*big.Int, error) {
			return NewLiquidityPool(c).MaxWithdrawAmount(t.Context(), nil, NewEtherFiRequest(pool))
		}},
		{"shares", eeth, "0xce7c2ac2" + userArg, word, func(c rpc.Client) (*big.Int, error) {
			return NewEETH(c).Shares(t.Context(), nil, NewAccountRequest(eeth, user))
		}},
		{"totalShares", eeth, "0x3a98ef39", word, func(c rpc.Client) (*big.Int, error) {
			return NewEETH(c).TotalShares(t.Context(), nil, NewEtherFiRequest(eeth))
		}},
		{"getRate", weeth, "0x679aefce", word, func(c rpc.Client) (*big.Int, error) {
			return NewWeETH(c).GetRate(t.Context(), nil, NewEtherFiRequest(weeth))
		}},
		{"getEETHByWeETH", weeth, "0x94626044" + amount, word, func(c rpc.Client) (*big.Int, error) {
			return NewWeETH(c).GetEETHByWeETH(t.Context(), nil, NewAmountRequest(weeth, big.NewInt(1000)))
		}},
		{"getWeETHByEETH", weeth, "0xd044fe9b" + amount, word, func(c rpc.Client) (*big.Int, error) {
			return NewWeETH(c).GetWeETHByEETH(t.Context(), nil, NewAmountRequest(weeth, big.NewInt(1000)))
		}},
		{"getClaimableAmount", nft, "0x7d8ca242" + amount, word, func(c rpc.Client) (*big.Int, error) {
			return NewWithdrawRequestNFT(c).GetClaimableAmount(t.Context(), nil, NewRequestIDRequest(nft, big.NewInt(1000)))
		}},
		{"nextRequestId", nft, "0x6a84a985", idWord, func(c rpc.Client) (*big.Int, error) {
			return NewWithdrawRequestNFT(c).NextRequestID(t.Context(), nil, NewEtherFiRequest(nft))
		}},
		{"lastFinalizedRequestId", nft, "0x667a739e", idWord, func(c rpc.Client) (*big.Int, error) {
			return NewWithdrawRequestNFT(c).LastFinalizedRequestID(t.Context(), nil, NewEtherFiRequest(nft))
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
				require.Equal(t, tc.to.String(), call.To)
				require.Equal(t, tc.calldata, call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "latest", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(c)
			require.NoError(t, err)
			require.Equal(t, "1234", got.String())
		})
	}
}

func TestEtherFiBoolAddressAndRequestReads(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x308861A430be4cce5502d0A12724771Fc6DaF216")
	eeth := types.MustNewAddressFromHex("0x35fA164735182de50811E8e2E824cFb9B6118ac2")
	weeth := types.MustNewAddressFromHex("0xCd5fE23C85820F7B72D0926FC9b05b43E359b7ee")
	nft := types.MustNewAddressFromHex("0x7d5706f6ef3F89B3951E23e557CDFBC3239D4E2c")
	yes, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	eethWord, err := abi.Pack(abi.NewTypes(abi.Address), eeth)
	require.NoError(t, err)
	nftWord, err := abi.Pack(abi.NewTypes(abi.Address), nft)
	require.NoError(t, err)
	poolWord, err := abi.Pack(abi.NewTypes(abi.Address), pool)
	require.NoError(t, err)
	request, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000002fc4e113cf3c35671000000000000000000000000000000000000000000000002af67a8c8696d605200000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	id := "0000000000000000000000000000000000000000000000000000000000014ec3"
	amountOfEETH, ok := new(big.Int).SetString("55073975846645749361", 10)
	require.True(t, ok)
	shareOfEETH, ok := new(big.Int).SetString("49532744605373390930", 10)
	require.True(t, ok)

	for _, tc := range []struct {
		name     string
		to       *types.Address
		calldata string
		result   []byte
		read     func(c rpc.Client) (any, error)
		want     any
	}{
		{"pool paused", pool, "0x5c975abb", yes, func(c rpc.Client) (any, error) {
			return NewLiquidityPool(c).Paused(t.Context(), nil, NewEtherFiRequest(pool))
		}, true},
		{"eeth paused", eeth, "0x5c975abb", yes, func(c rpc.Client) (any, error) {
			return NewEETH(c).Paused(t.Context(), nil, NewEtherFiRequest(eeth))
		}, true},
		{"weeth paused", weeth, "0x5c975abb", yes, func(c rpc.Client) (any, error) {
			return NewWeETH(c).Paused(t.Context(), nil, NewEtherFiRequest(weeth))
		}, true},
		{"nft paused", nft, "0x5c975abb", yes, func(c rpc.Client) (any, error) {
			return NewWithdrawRequestNFT(c).Paused(t.Context(), nil, NewEtherFiRequest(nft))
		}, true},
		{"isFinalized", nft, "0x33727c4d" + id, yes, func(c rpc.Client) (any, error) {
			return NewWithdrawRequestNFT(c).IsFinalized(t.Context(), nil, NewRequestIDRequest(nft, big.NewInt(85699)))
		}, true},
		{"isValid", nft, "0xf577a500" + id, yes, func(c rpc.Client) (any, error) {
			return NewWithdrawRequestNFT(c).IsValid(t.Context(), nil, NewRequestIDRequest(nft, big.NewInt(85699)))
		}, true},
		{"pool eETH", pool, "0x0de371e2", eethWord, func(c rpc.Client) (any, error) {
			return NewLiquidityPool(c).EETH(t.Context(), nil, NewEtherFiRequest(pool))
		}, eeth},
		{"weeth eETH", weeth, "0x0de371e2", eethWord, func(c rpc.Client) (any, error) {
			return NewWeETH(c).EETH(t.Context(), nil, NewEtherFiRequest(weeth))
		}, eeth},
		{"withdrawRequestNFT", pool, "0x71cb700f", nftWord, func(c rpc.Client) (any, error) {
			return NewLiquidityPool(c).WithdrawRequestNFT(t.Context(), nil, NewEtherFiRequest(pool))
		}, nft},
		{"weeth liquidityPool", weeth, "0x665a11ca", poolWord, func(c rpc.Client) (any, error) {
			return NewWeETH(c).LiquidityPool(t.Context(), nil, NewEtherFiRequest(weeth))
		}, pool},
		{"nft liquidityPool", nft, "0x665a11ca", poolWord, func(c rpc.Client) (any, error) {
			return NewWithdrawRequestNFT(c).LiquidityPool(t.Context(), nil, NewEtherFiRequest(nft))
		}, pool},
		{"getRequest", nft, "0xc58343ef" + id, request, func(c rpc.Client) (any, error) {
			return NewWithdrawRequestNFT(c).GetRequest(t.Context(), nil, NewRequestIDRequest(nft, big.NewInt(85699)))
		}, NewWithdrawRequest(amountOfEETH, shareOfEETH, true, 0)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				call := e.Params.([]any)[0].(*rpc.CallArgs)
				require.Equal(t, tc.to.String(), call.To)
				require.Equal(t, tc.calldata, call.Data)
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.read(c)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestEtherFiReadsRejectInvalidRequestWithoutRPC(t *testing.T) {
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	opts := bind.NewCallOptions().WithFrom(user)
	c := mocks.NewClient(t)
	lp, e, w, n := NewLiquidityPool(c), NewEETH(c), NewWeETH(c), NewWithdrawRequestNFT(c)
	ctx := t.Context()

	for name, call := range map[string]func() (any, error){
		"getTotalPooledEther":       func() (any, error) { return lp.GetTotalPooledEther(ctx, nil, &EtherFiRequest{}) },
		"amountForShare":            func() (any, error) { return lp.AmountForShare(ctx, nil, &AmountRequest{}) },
		"sharesForAmount":           func() (any, error) { return lp.SharesForAmount(ctx, nil, &AmountRequest{}) },
		"sharesForWithdrawalAmount": func() (any, error) { return lp.SharesForWithdrawalAmount(ctx, nil, &AmountRequest{}) },
		"getTotalEtherClaimOf":      func() (any, error) { return lp.GetTotalEtherClaimOf(ctx, nil, &AccountRequest{}) },
		"minWithdrawAmount":         func() (any, error) { return lp.MinWithdrawAmount(ctx, nil, &EtherFiRequest{}) },
		"maxWithdrawAmount":         func() (any, error) { return lp.MaxWithdrawAmount(ctx, nil, &EtherFiRequest{}) },
		"paused":                    func() (any, error) { return lp.Paused(ctx, nil, &EtherFiRequest{}) },
		"eETH":                      func() (any, error) { return lp.EETH(ctx, nil, &EtherFiRequest{}) },
		"withdrawRequestNFT":        func() (any, error) { return lp.WithdrawRequestNFT(ctx, nil, &EtherFiRequest{}) },
		"callDeposit":               func() (any, error) { return lp.CallDeposit(ctx, opts, &DepositRequest{}) },
		"callRequestWithdraw":       func() (any, error) { return lp.CallRequestWithdraw(ctx, opts, &RequestWithdrawRequest{}) },
		"callRequestWithdrawWithPermit": func() (any, error) {
			return lp.CallRequestWithdrawWithPermit(ctx, opts, &RequestWithdrawWithPermitRequest{})
		},
		"shares":                 func() (any, error) { return e.Shares(ctx, nil, &AccountRequest{}) },
		"totalShares":            func() (any, error) { return e.TotalShares(ctx, nil, &EtherFiRequest{}) },
		"getRate":                func() (any, error) { return w.GetRate(ctx, nil, &EtherFiRequest{}) },
		"getEETHByWeETH":         func() (any, error) { return w.GetEETHByWeETH(ctx, nil, &AmountRequest{}) },
		"getWeETHByEETH":         func() (any, error) { return w.GetWeETHByEETH(ctx, nil, &AmountRequest{}) },
		"liquidityPool":          func() (any, error) { return w.LiquidityPool(ctx, nil, &EtherFiRequest{}) },
		"callWrap":               func() (any, error) { return w.CallWrap(ctx, opts, &WrapRequest{}) },
		"callWrapWithPermit":     func() (any, error) { return w.CallWrapWithPermit(ctx, opts, &WrapWithPermitRequest{}) },
		"callUnwrap":             func() (any, error) { return w.CallUnwrap(ctx, opts, &UnwrapRequest{}) },
		"getRequest":             func() (any, error) { return n.GetRequest(ctx, nil, &RequestIDRequest{}) },
		"getClaimableAmount":     func() (any, error) { return n.GetClaimableAmount(ctx, nil, &RequestIDRequest{}) },
		"isFinalized":            func() (any, error) { return n.IsFinalized(ctx, nil, &RequestIDRequest{}) },
		"isValid":                func() (any, error) { return n.IsValid(ctx, nil, &RequestIDRequest{}) },
		"nextRequestID":          func() (any, error) { return n.NextRequestID(ctx, nil, &EtherFiRequest{}) },
		"lastFinalizedRequestID": func() (any, error) { return n.LastFinalizedRequestID(ctx, nil, &EtherFiRequest{}) },
		"callClaimWithdraw":      func() (any, error) { return nil, n.CallClaimWithdraw(ctx, opts, &ClaimWithdrawRequest{}) },
		"callBatchClaimWithdraw": func() (any, error) { return nil, n.CallBatchClaimWithdraw(ctx, opts, &BatchClaimWithdrawRequest{}) },
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.EqualError(t, err, "etherfi: "+name+": invalid request: contract is nil", name)
	}
}

func TestCallDepositSendsAmountAsValue(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x308861A430be4cce5502d0A12724771Fc6DaF216")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	opts := bind.NewCallOptions().WithFrom(user)
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(899385668891928))
	require.NoError(t, err)

	for _, tc := range []struct {
		referral *types.Address
		data     string
	}{
		{nil, "0xd0e30db0"},
		{user, "0xf340fa01000000000000000000000000000000000000000000000000000000000000dead"},
	} {
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			call := e.Params.([]any)[0].(*rpc.CallArgs)
			require.Equal(t, pool.String(), call.To)
			require.Equal(t, user.String(), call.From)
			require.Equal(t, "0x38d7ea4c68000", call.Value)
			require.Equal(t, tc.data, call.Data)
			*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
			return nil
		}).Once()

		shares, err := NewLiquidityPool(c).CallDeposit(t.Context(), opts, NewDepositRequest(pool, big.NewInt(1e15), tc.referral))
		require.NoError(t, err)
		require.Equal(t, "899385668891928", shares.String())
		require.Nil(t, opts.Value)
	}

	_, err = NewLiquidityPool(mocks.NewClient(t)).CallDeposit(t.Context(), bind.NewCallOptions().WithFrom(user).WithValue(big.NewInt(1)), NewDepositRequest(pool, big.NewInt(1), nil))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.EqualError(t, err, "etherfi: callDeposit: invalid options: value must be nil, the request amount is sent")

	for _, o := range []*bind.CallOptions{nil, bind.NewCallOptions(), bind.NewCallOptions().WithFrom(types.ZeroAddress())} {
		_, err := NewLiquidityPool(mocks.NewClient(t)).CallDeposit(t.Context(), o, NewDepositRequest(pool, big.NewInt(1), nil))
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, "etherfi: callDeposit: invalid request: opts.From is unset, and eETH would mint to the zero address")
	}
}

func TestNonpayableCallsReturnResultAndCheckOptions(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x308861A430be4cce5502d0A12724771Fc6DaF216")
	weeth := types.MustNewAddressFromHex("0xCd5fE23C85820F7B72D0926FC9b05b43E359b7ee")
	nft := types.MustNewAddressFromHex("0x7d5706f6ef3F89B3951E23e557CDFBC3239D4E2c")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	r, ok := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	require.True(t, ok)
	sig, err := types.NewSignatureFromRSV(r, r, 0)
	require.NoError(t, err)
	permit := NewPermitInput(big.NewInt(1000), big.NewInt(1767225600), sig)
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(85700))
	require.NoError(t, err)

	for _, tc := range []struct {
		name    string
		to      *types.Address
		prefix  string
		fromWhy string
		call    func(c rpc.Client, o *bind.CallOptions) (*big.Int, error)
	}{
		{"callRequestWithdraw", pool, "0x397a1b28", "the pool would pull the zero address's eETH", func(c rpc.Client, o *bind.CallOptions) (*big.Int, error) {
			return NewLiquidityPool(c).CallRequestWithdraw(t.Context(), o, NewRequestWithdrawRequest(pool, user, big.NewInt(1000)))
		}},
		{"callRequestWithdrawWithPermit", pool, "0x03dcfbdc", "the pool would pull the zero address's eETH", func(c rpc.Client, o *bind.CallOptions) (*big.Int, error) {
			return NewLiquidityPool(c).CallRequestWithdrawWithPermit(t.Context(), o, NewRequestWithdrawWithPermitRequest(pool, user, big.NewInt(1000), permit))
		}},
		{"callWrap", weeth, "0xea598cb0", "weETH would pull the zero address's eETH", func(c rpc.Client, o *bind.CallOptions) (*big.Int, error) {
			return NewWeETH(c).CallWrap(t.Context(), o, NewWrapRequest(weeth, big.NewInt(1000)))
		}},
		{"callWrapWithPermit", weeth, "0x2c04709e", "weETH would pull the zero address's eETH", func(c rpc.Client, o *bind.CallOptions) (*big.Int, error) {
			return NewWeETH(c).CallWrapWithPermit(t.Context(), o, NewWrapWithPermitRequest(weeth, big.NewInt(1000), permit))
		}},
		{"callUnwrap", weeth, "0xde0e9a3e", "weETH would burn the zero address's balance", func(c rpc.Client, o *bind.CallOptions) (*big.Int, error) {
			return NewWeETH(c).CallUnwrap(t.Context(), o, NewUnwrapRequest(weeth, big.NewInt(1000)))
		}},
		{"callClaimWithdraw", nft, "0xb13acedd", "the blacklist check would run on the zero address", func(c rpc.Client, o *bind.CallOptions) (*big.Int, error) {
			return big.NewInt(85700), NewWithdrawRequestNFT(c).CallClaimWithdraw(t.Context(), o, NewClaimWithdrawRequest(nft, big.NewInt(85700)))
		}},
		{"callBatchClaimWithdraw", nft, "0x24fccdcf", "the blacklist check would run on the zero address", func(c rpc.Client, o *bind.CallOptions) (*big.Int, error) {
			return big.NewInt(85700), NewWithdrawRequestNFT(c).CallBatchClaimWithdraw(t.Context(), o, NewBatchClaimWithdrawRequest(nft, []*big.Int{big.NewInt(85700)}))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				call := e.Params.([]any)[0].(*rpc.CallArgs)
				require.Equal(t, tc.to.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Empty(t, call.Value)
				require.Equal(t, tc.prefix, call.Data[:10])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
				return nil
			}).Once()

			got, err := tc.call(c, bind.NewCallOptions().WithFrom(user))
			require.NoError(t, err)
			require.Equal(t, "85700", got.String())

			for _, o := range []*bind.CallOptions{nil, bind.NewCallOptions(), bind.NewCallOptions().WithFrom(types.ZeroAddress())} {
				_, err := tc.call(mocks.NewClient(t), o)
				require.ErrorIs(t, err, bind.ErrInvalidRequest)
				require.EqualError(t, err, "etherfi: "+tc.name+": invalid request: opts.From is unset, and "+tc.fromWhy)
			}

			_, err = tc.call(mocks.NewClient(t), bind.NewCallOptions().WithFrom(user).WithValue(big.NewInt(1)))
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, "etherfi: "+tc.name+": invalid request: value 1 sent to a nonpayable function")
		})
	}
}

func TestEtherFiReadsRejectMalformedResult(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x308861A430be4cce5502d0A12724771Fc6DaF216")
	nft := types.MustNewAddressFromHex("0x7d5706f6ef3F89B3951E23e557CDFBC3239D4E2c")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(6)

			for name, call := range map[string]func() (any, error){
				"getTotalPooledEther": func() (any, error) {
					return NewLiquidityPool(c).GetTotalPooledEther(t.Context(), nil, NewEtherFiRequest(pool))
				},
				"paused": func() (any, error) {
					return NewLiquidityPool(c).Paused(t.Context(), nil, NewEtherFiRequest(pool))
				},
				"eETH": func() (any, error) {
					return NewLiquidityPool(c).EETH(t.Context(), nil, NewEtherFiRequest(pool))
				},
				"callDeposit": func() (any, error) {
					return NewLiquidityPool(c).CallDeposit(t.Context(), bind.NewCallOptions().WithFrom(user), NewDepositRequest(pool, big.NewInt(1), nil))
				},
				"getRequest": func() (any, error) {
					return NewWithdrawRequestNFT(c).GetRequest(t.Context(), nil, NewRequestIDRequest(nft, big.NewInt(1)))
				},
				"nextRequestID": func() (any, error) {
					return NewWithdrawRequestNFT(c).NextRequestID(t.Context(), nil, NewEtherFiRequest(nft))
				},
			} {
				_, err := call()
				require.ErrorContains(t, err, "etherfi: "+name+": ", name)
			}
		})
	}
}

func TestEtherFiReadsMapRevertAndKeepTransportErrors(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x308861A430be4cce5502d0A12724771Fc6DaF216")
	weeth := types.MustNewAddressFromHex("0xCd5fE23C85820F7B72D0926FC9b05b43E359b7ee")
	nft := types.MustNewAddressFromHex("0x7d5706f6ef3F89B3951E23e557CDFBC3239D4E2c")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	opts := bind.NewCallOptions().WithFrom(user)
	transferStr, err := abi.Pack(abi.NewTypes(abi.String), "ERC20: transfer amount exceeds balance")
	require.NoError(t, err)

	for _, tc := range []struct {
		data string
		want error
		call func(c rpc.Client) error
	}{
		{"0x2c5211c6", ErrInvalidAmount, func(c rpc.Client) error {
			_, err := NewLiquidityPool(c).CallDeposit(t.Context(), opts, NewDepositRequest(pool, big.NewInt(1), nil))
			return err
		}},
		{"0xab35696f", ErrPaused, func(c rpc.Client) error {
			_, err := NewLiquidityPool(c).CallDeposit(t.Context(), opts, NewDepositRequest(pool, big.NewInt(1e15), nil))
			return err
		}},
		{"0x9abc7491", ErrInvalidWithdrawalAmount, func(c rpc.Client) error {
			_, err := NewLiquidityPool(c).CallRequestWithdraw(t.Context(), opts, NewRequestWithdrawRequest(pool, user, big.NewInt(1)))
			return err
		}},
		{"0x8d6f21e1", erc20.ErrInsufficientAllowance, func(c rpc.Client) error {
			_, err := NewWeETH(c).CallWrap(t.Context(), opts, NewWrapRequest(weeth, big.NewInt(1e15)))
			return err
		}},
		{"0x08c379a0" + encoding.Hex.Encode(transferStr), erc20.ErrInsufficientBalance, func(c rpc.Client) error {
			_, err := NewWeETH(c).CallUnwrap(t.Context(), opts, NewUnwrapRequest(weeth, big.NewInt(1e15)))
			return err
		}},
		{"0xd399e3e5", ErrRequestNotFinalized, func(c rpc.Client) error {
			return NewWithdrawRequestNFT(c).CallClaimWithdraw(t.Context(), opts, NewClaimWithdrawRequest(nft, big.NewInt(85700)))
		}},
		{"0x4b13b31e", ErrRequestNotFound, func(c rpc.Client) error {
			_, err := NewWithdrawRequestNFT(c).IsValid(t.Context(), nil, NewRequestIDRequest(nft, big.NewInt(1)))
			return err
		}},
	} {
		revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + tc.data + `"`)}
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", revert)).Once()
		err := tc.call(c)
		require.ErrorIs(t, err, tc.want, tc.data)
		require.ErrorIs(t, err, revert, tc.data)
	}

	dial := errors.New("dial tcp: connection refused")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	rate, err := NewWeETH(c).GetRate(t.Context(), nil, NewEtherFiRequest(weeth))
	require.Nil(t, rate)
	require.ErrorIs(t, err, dial)
	require.NotErrorIs(t, err, ErrUnknown)
}

func TestEtherFiWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	pool := types.MustNewAddressFromHex("0x308861A430be4cce5502d0A12724771Fc6DaF216")
	weeth := types.MustNewAddressFromHex("0xCd5fE23C85820F7B72D0926FC9b05b43E359b7ee")
	nft := types.MustNewAddressFromHex("0x7d5706f6ef3F89B3951E23e557CDFBC3239D4E2c")
	r, ok := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	require.True(t, ok)
	sig, err := types.NewSignatureFromRSV(r, r, 0)
	require.NoError(t, err)
	permit := NewPermitInput(big.NewInt(1000), big.NewInt(1767225600), sig)
	amount := "00000000000000000000000000000000000000000000000000000000000003e8"

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(4).
		WithGasLimit(250_000).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	for _, tc := range []struct {
		name   string
		to     *types.Address
		value  string
		prefix string
		send   func(c rpc.Client, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"deposit", pool, "1000000000000000", "0xd0e30db0", func(c rpc.Client, opts *bind.TransactOptions) (core.Transaction, error) {
			return NewLiquidityPool(c).Deposit(t.Context(), opts, NewDepositRequest(pool, big.NewInt(1e15), nil))
		}},
		{"depositWithReferral", pool, "1000000000000000", "0xf340fa01", func(c rpc.Client, opts *bind.TransactOptions) (core.Transaction, error) {
			return NewLiquidityPool(c).Deposit(t.Context(), opts, NewDepositRequest(pool, big.NewInt(1e15), sender))
		}},
		{"requestWithdraw", pool, "0", "0x397a1b28", func(c rpc.Client, opts *bind.TransactOptions) (core.Transaction, error) {
			return NewLiquidityPool(c).RequestWithdraw(t.Context(), opts, NewRequestWithdrawRequest(pool, sender, big.NewInt(1000)))
		}},
		{"requestWithdrawWithPermit", pool, "0", "0x03dcfbdc", func(c rpc.Client, opts *bind.TransactOptions) (core.Transaction, error) {
			return NewLiquidityPool(c).RequestWithdrawWithPermit(t.Context(), opts, NewRequestWithdrawWithPermitRequest(pool, sender, big.NewInt(1000), permit))
		}},
		{"wrap", weeth, "0", "0xea598cb0" + amount, func(c rpc.Client, opts *bind.TransactOptions) (core.Transaction, error) {
			return NewWeETH(c).Wrap(t.Context(), opts, NewWrapRequest(weeth, big.NewInt(1000)))
		}},
		{"wrapWithPermit", weeth, "0", "0x2c04709e" + amount, func(c rpc.Client, opts *bind.TransactOptions) (core.Transaction, error) {
			return NewWeETH(c).WrapWithPermit(t.Context(), opts, NewWrapWithPermitRequest(weeth, big.NewInt(1000), permit))
		}},
		{"unwrap", weeth, "0", "0xde0e9a3e" + amount, func(c rpc.Client, opts *bind.TransactOptions) (core.Transaction, error) {
			return NewWeETH(c).Unwrap(t.Context(), opts, NewUnwrapRequest(weeth, big.NewInt(1000)))
		}},
		{"claimWithdraw", nft, "0", "0xb13acedd" + amount, func(c rpc.Client, opts *bind.TransactOptions) (core.Transaction, error) {
			return NewWithdrawRequestNFT(c).ClaimWithdraw(t.Context(), opts, NewClaimWithdrawRequest(nft, big.NewInt(1000)))
		}},
		{"batchClaimWithdraw", nft, "0", "0x24fccdcf", func(c rpc.Client, opts *bind.TransactOptions) (core.Transaction, error) {
			return NewWithdrawRequestNFT(c).BatchClaimWithdraw(t.Context(), opts, NewBatchClaimWithdrawRequest(nft, []*big.Int{big.NewInt(1000)}))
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

			opts := bind.NewTransactOptions(key, tmpl)
			signed, err := tc.send(c, opts)
			require.NoError(t, err)
			require.Equal(t, uint64(4), signed.AddressNonce())
			require.Nil(t, opts.Value)

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(tc.to))
			require.Equal(t, tc.value, dyn.Value.String())
			require.Equal(t, tc.prefix, encoding.Hex.EncodePrefixed(dyn.Data)[:len(tc.prefix)])
			got, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, got.Equal(sender))
		})
	}
}

func TestEtherFiWritesRejectWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	pool := types.MustNewAddressFromHex("0x308861A430be4cce5502d0A12724771Fc6DaF216")
	weeth := types.MustNewAddressFromHex("0xCd5fE23C85820F7B72D0926FC9b05b43E359b7ee")
	nft := types.MustNewAddressFromHex("0x7d5706f6ef3F89B3951E23e557CDFBC3239D4E2c")
	withValue := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(1))
	c := mocks.NewClient(t)
	ctx := t.Context()
	lp, w, n := NewLiquidityPool(c), NewWeETH(c), NewWithdrawRequestNFT(c)

	signed, err := lp.Deposit(ctx, withValue, NewDepositRequest(pool, big.NewInt(1), nil))
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.EqualError(t, err, "etherfi: deposit: invalid options: value must be nil, the request amount is sent")

	signed, err = lp.Deposit(ctx, nil, NewDepositRequest(pool, big.NewInt(1), nil))
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.EqualError(t, err, "etherfi: deposit: invalid options: options are nil")

	for name, send := range map[string]func() (core.Transaction, error){
		"requestWithdraw": func() (core.Transaction, error) {
			return lp.RequestWithdraw(ctx, withValue, NewRequestWithdrawRequest(pool, pool, big.NewInt(1)))
		},
		"wrap": func() (core.Transaction, error) { return w.Wrap(ctx, withValue, NewWrapRequest(weeth, big.NewInt(1))) },
		"unwrap": func() (core.Transaction, error) {
			return w.Unwrap(ctx, withValue, NewUnwrapRequest(weeth, big.NewInt(1)))
		},
		"claimWithdraw": func() (core.Transaction, error) {
			return n.ClaimWithdraw(ctx, withValue, NewClaimWithdrawRequest(nft, big.NewInt(1)))
		},
	} {
		signed, err := send()
		require.Nil(t, signed, name)
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.EqualError(t, err, "etherfi: "+name+": invalid request: value 1 sent to a nonpayable function", name)
	}

	signed, err = w.Wrap(ctx, nil, NewWrapRequest(weeth, big.NewInt(1)))
	require.Nil(t, signed)
	require.ErrorIs(t, err, bind.ErrInvalidOptions)

	for name, send := range map[string]func() (core.Transaction, error){
		"deposit": func() (core.Transaction, error) {
			return lp.Deposit(ctx, nil, NewDepositRequest(types.ZeroAddress(), big.NewInt(1), nil))
		},
		"requestWithdraw": func() (core.Transaction, error) {
			return lp.RequestWithdraw(ctx, nil, NewRequestWithdrawRequest(pool, nil, big.NewInt(1)))
		},
		"requestWithdrawWithPermit": func() (core.Transaction, error) {
			return lp.RequestWithdrawWithPermit(ctx, nil, NewRequestWithdrawWithPermitRequest(pool, pool, big.NewInt(1), nil))
		},
		"wrap": func() (core.Transaction, error) { return w.Wrap(ctx, nil, NewWrapRequest(weeth, nil)) },
		"wrapWithPermit": func() (core.Transaction, error) {
			return w.WrapWithPermit(ctx, nil, NewWrapWithPermitRequest(weeth, big.NewInt(1), nil))
		},
		"unwrap": func() (core.Transaction, error) {
			return w.Unwrap(ctx, nil, NewUnwrapRequest(types.ZeroAddress(), big.NewInt(1)))
		},
		"claimWithdraw": func() (core.Transaction, error) { return n.ClaimWithdraw(ctx, nil, NewClaimWithdrawRequest(nft, nil)) },
		"batchClaimWithdraw": func() (core.Transaction, error) {
			return n.BatchClaimWithdraw(ctx, nil, NewBatchClaimWithdrawRequest(nft, nil))
		},
	} {
		signed, err := send()
		require.Nil(t, signed, name)
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "etherfi: "+name+": invalid request: ", name)
	}
}

func TestEtherFiWritesMapEstimateRevert(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	pool := types.MustNewAddressFromHex("0x308861A430be4cce5502d0A12724771Fc6DaF216")
	nft := types.MustNewAddressFromHex("0x7d5706f6ef3F89B3951E23e557CDFBC3239D4E2c")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(5).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	for _, tc := range []struct {
		data string
		want error
		send func(c rpc.Client) (core.Transaction, error)
	}{
		{"0x73dbe986000000000000000000000000000000000000000000000000000000000000dead", ErrBlacklisted, func(c rpc.Client) (core.Transaction, error) {
			return NewLiquidityPool(c).Deposit(t.Context(), bind.NewTransactOptions(key, tmpl), NewDepositRequest(pool, big.NewInt(1e15), nil))
		}},
		{"0xd399e3e5", ErrRequestNotFinalized, func(c rpc.Client) (core.Transaction, error) {
			return NewWithdrawRequestNFT(c).ClaimWithdraw(t.Context(), bind.NewTransactOptions(key, tmpl), NewClaimWithdrawRequest(nft, big.NewInt(85700)))
		}},
	} {
		revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + tc.data + `"`)}
		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
			return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, revert)
		}).Once()

		signed, err := tc.send(c)
		require.Nil(t, signed, tc.data)
		require.ErrorIs(t, err, tc.want, tc.data)
		require.ErrorIs(t, err, revert, tc.data)
	}
}

func TestEtherFiWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x11d0))
	require.NoError(t, err)
	pool := types.MustNewAddressFromHex("0x308861A430be4cce5502d0A12724771Fc6DaF216")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(9).
		WithGasLimit(250_000).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "insufficient funds for gas * price + value"}).Twice()

	signed, err := NewLiquidityPool(c).Deposit(t.Context(), bind.NewTransactOptions(key, tmpl), NewDepositRequest(pool, big.NewInt(1e15), nil))
	require.ErrorContains(t, err, "etherfi: deposit: ")
	require.ErrorContains(t, err, "insufficient funds")
	require.NotErrorIs(t, err, ErrUnknown)
	require.NotNil(t, signed)
	require.Equal(t, uint64(9), signed.AddressNonce())
}

func TestTokensAndNFTPromoteStandards(t *testing.T) {
	eeth := types.MustNewAddressFromHex("0x35fA164735182de50811E8e2E824cFb9B6118ac2")
	weeth := types.MustNewAddressFromHex("0xCd5fE23C85820F7B72D0926FC9b05b43E359b7ee")
	nft := types.MustNewAddressFromHex("0x7d5706f6ef3F89B3951E23e557CDFBC3239D4E2c")
	owner := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(42))
	require.NoError(t, err)
	ownerWord, err := abi.Pack(abi.NewTypes(abi.Address), owner)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	for _, tc := range []struct {
		to       *types.Address
		calldata string
		result   []byte
	}{
		{eeth, "0x70a08231000000000000000000000000000000000000000000000000000000000000dead", word},
		{weeth, "0x70a08231000000000000000000000000000000000000000000000000000000000000dead", word},
		{nft, "0x6352211e000000000000000000000000000000000000000000000000000000000000002a", ownerWord},
	} {
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			call := e.Params.([]any)[0].(*rpc.CallArgs)
			require.Equal(t, tc.to.String(), call.To)
			require.Equal(t, tc.calldata, call.Data)
			*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
			return nil
		}).Once()
	}

	balance, err := NewEETH(c).BalanceOf(t.Context(), nil, erc20.NewBalanceOfRequest(eeth, owner))
	require.NoError(t, err)
	require.Equal(t, "42", balance.String())
	balance, err = NewWeETH(c).BalanceOf(t.Context(), nil, erc20.NewBalanceOfRequest(weeth, owner))
	require.NoError(t, err)
	require.Equal(t, "42", balance.String())
	got, err := NewWithdrawRequestNFT(c).OwnerOf(t.Context(), nil, erc721.NewOwnerOfRequest(nft, big.NewInt(42)))
	require.NoError(t, err)
	require.Equal(t, owner, got)
}
