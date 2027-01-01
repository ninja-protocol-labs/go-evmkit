package etherfi

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzAmountRequestsRoundTrip$' -fuzztime=10s ./protocols/etherfi
func FuzzAmountRequestsRoundTrip(f *testing.F) {
	f.Add([]byte{0x03, 0xe8}, false)
	f.Add(make([]byte, 33), true)
	f.Add([]byte{}, false)

	f.Fuzz(func(t *testing.T, amountRaw []byte, negative bool) {
		if len(amountRaw) > 40 {
			amountRaw = amountRaw[:40]
		}
		pool := types.MustNewAddressFromHex("0x308861A430be4cce5502d0A12724771Fc6DaF216")
		weeth := types.MustNewAddressFromHex("0xCd5fE23C85820F7B72D0926FC9b05b43E359b7ee")
		nft := types.MustNewAddressFromHex("0x7d5706f6ef3F89B3951E23e557CDFBC3239D4E2c")
		amount := new(big.Int).SetBytes(amountRaw)
		if negative {
			amount.Neg(amount)
		}

		errs := []error{
			NewAmountRequest(pool, amount).Validate(),
			NewRequestIDRequest(nft, amount).Validate(),
			NewDepositRequest(pool, amount, nil).Validate(),
			NewRequestWithdrawRequest(pool, pool, amount).Validate(),
			NewWrapRequest(weeth, amount).Validate(),
			NewUnwrapRequest(weeth, amount).Validate(),
			NewClaimWithdrawRequest(nft, amount).Validate(),
			NewBatchClaimWithdrawRequest(nft, []*big.Int{amount}).Validate(),
		}
		if amount.Sign() < 0 || amount.BitLen() > 256 {
			for _, err := range errs {
				require.ErrorIs(t, err, bind.ErrInvalidRequest)
			}
			return
		}
		for _, err := range errs {
			require.NoError(t, err)
		}

		for _, tc := range []struct {
			encode func(*big.Int) ([]byte, error)
			decode func([]byte) ([]any, error)
		}{
			{EncodeAmountForShare, amountForShareFn.DecodeCall},
			{EncodeSharesForAmount, sharesForAmountFn.DecodeCall},
			{EncodeSharesForWithdrawalAmount, sharesForWithdrawalAmountFn.DecodeCall},
			{EncodeWrap, wrapFn.DecodeCall},
			{EncodeUnwrap, unwrapFn.DecodeCall},
			{EncodeGetEETHByWeETH, getEETHByWeETHFn.DecodeCall},
			{EncodeGetWeETHByEETH, getWeETHByeETHFn.DecodeCall},
			{EncodeClaimWithdraw, claimWithdrawFn.DecodeCall},
			{EncodeGetRequest, getRequestFn.DecodeCall},
			{EncodeGetClaimableAmount, getClaimableAmountFn.DecodeCall},
			{EncodeIsFinalized, isFinalizedFn.DecodeCall},
			{EncodeIsValid, isValidFn.DecodeCall},
		} {
			data, err := tc.encode(amount)
			require.NoError(t, err)
			vals, err := tc.decode(data)
			require.NoError(t, err)
			require.Zero(t, amount.Cmp(vals[0].(*big.Int)))
		}

		data, err := EncodeRequestWithdraw(pool, amount)
		require.NoError(t, err)
		vals, err := requestWithdrawFn.DecodeCall(data)
		require.NoError(t, err)
		require.Equal(t, pool, vals[0])
		require.Zero(t, amount.Cmp(vals[1].(*big.Int)))
	})
}

// go test -run '^$' -fuzz '^FuzzDecodersDoNotPanic$' -fuzztime=10s ./protocols/etherfi
func FuzzDecodersDoNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 128))
	f.Add(append(make([]byte, 31), 0x01))
	f.Add(append(make([]byte, 31), 0x80))

	f.Fuzz(func(t *testing.T, data []byte) {
		for _, decode := range []func([]byte) (*big.Int, error){
			DecodeDeposit,
			DecodeRequestWithdraw,
			DecodeGetTotalPooledEther,
			DecodeAmountForShare,
			DecodeSharesForAmount,
			DecodeSharesForWithdrawalAmount,
			DecodeGetTotalEtherClaimOf,
			DecodeMinWithdrawAmount,
			DecodeMaxWithdrawAmount,
			DecodeWrap,
			DecodeUnwrap,
			DecodeGetRate,
			DecodeGetEETHByWeETH,
			DecodeGetWeETHByEETH,
			DecodeShares,
			DecodeTotalShares,
			DecodeGetClaimableAmount,
			DecodeNextRequestID,
			DecodeLastFinalizedRequestID,
		} {
			if v, err := decode(data); err != nil {
				require.Nil(t, v)
			} else {
				require.LessOrEqual(t, v.BitLen(), 256)
			}
		}
		for _, decode := range []func([]byte) (*types.Address, error){DecodeEETH, DecodeWithdrawRequestNFT, DecodeLiquidityPool} {
			if v, err := decode(data); err != nil {
				require.Nil(t, v)
			}
		}
		for _, decode := range []func([]byte) (bool, error){DecodePaused, DecodeIsFinalized, DecodeIsValid} {
			if v, err := decode(data); err != nil {
				require.False(t, v)
			}
		}
		if v, err := DecodeGetRequest(data); err != nil {
			require.Nil(t, v)
		} else {
			require.LessOrEqual(t, v.AmountOfEETH.BitLen(), 96)
			require.LessOrEqual(t, v.ShareOfEETH.BitLen(), 96)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorDoesNotPanic$' -fuzztime=10s ./protocols/etherfi
func FuzzDecodeErrorDoesNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x2c, 0x52, 0x11, 0xc6})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add(append([]byte{0x08, 0xc3, 0x79, 0xa0}, make([]byte, 64)...))
	f.Add([]byte{0xde, 0xad, 0xbe, 0xef, 0x00})

	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		if errors.Is(err, ErrUnknown) {
			return
		}
		found := false
		for _, sentinel := range customErrors {
			found = found || errors.Is(err, sentinel)
		}
		for _, sentinel := range revertReasons {
			found = found || errors.Is(err, sentinel)
		}
		require.True(t, found)
	})
}

// go test -run '^$' -fuzz '^FuzzExtractEventsDoNotPanic$' -fuzztime=10s ./protocols/etherfi
func FuzzExtractEventsDoNotPanic(f *testing.F) {
	f.Add(uint8(0), make([]byte, 32), make([]byte, 96))
	f.Add(uint8(1), make([]byte, 32), make([]byte, 96))
	f.Add(uint8(2), make([]byte, 32), make([]byte, 96))
	f.Add(uint8(3), []byte{}, make([]byte, 96))

	f.Fuzz(func(t *testing.T, which uint8, topicsRaw, data []byte) {
		topic0 := []string{
			"0xa241faf62e66ce518d1934ce4c936d806a02289ba483fac23beb8c15755be90d",
			"0xb9da3f3df62c28aca604806cc6ee9678189d7591ef511a77bb040fa8361e9e02",
			"0xe8c5062a529781e00d69c769270eb1f1ae6feb921aa80d238bb7b4b919b1ab22",
			"0x31712d805743a128cf0ab8cdf453da51797d2e6f674bd1e5d77d92e1518e4921",
		}[which%4]
		topics := []types.Hash{*types.MustNewHashFromHex(topic0)}
		for len(topicsRaw) >= 32 && len(topics) < 4 {
			topics = append(topics, *types.NewHashFromBytes(topicsRaw[:32]))
			topicsRaw = topicsRaw[32:]
		}
		logs := []core.Log{{Topics: topics, Data: data}}

		deposits, err := ExtractDeposit(logs)
		if err != nil {
			require.Nil(t, deposits)
		}
		require.LessOrEqual(t, len(deposits), 1)
		withdraws, err := ExtractWithdraw(logs)
		if err != nil {
			require.Nil(t, withdraws)
		}
		require.LessOrEqual(t, len(withdraws), 1)
		created, err := ExtractWithdrawRequestCreated(logs)
		if err != nil {
			require.Nil(t, created)
		}
		require.LessOrEqual(t, len(created), 1)
		claimed, err := ExtractWithdrawRequestClaimed(logs)
		if err != nil {
			require.Nil(t, claimed)
		}
		require.LessOrEqual(t, len(claimed), 1)
	})
}
