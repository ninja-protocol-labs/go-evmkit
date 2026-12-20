package erc4626

import (
	"encoding/json/jsontext"
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// go test -run '^$' -fuzz '^FuzzDecodersDoNotPanic$' -fuzztime=10s ./standards/erc4626
func FuzzDecodersDoNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 31))
	f.Add(append(make([]byte, 12), make([]byte, 20)...))
	f.Fuzz(func(t *testing.T, data []byte) {
		for _, decode := range []func([]byte) (*big.Int, error){
			DecodeTotalAssets, DecodeConvertToShares, DecodeConvertToAssets,
			DecodeMaxDeposit, DecodePreviewDeposit, DecodeDeposit,
			DecodeMaxMint, DecodePreviewMint, DecodeMint,
			DecodeMaxWithdraw, DecodePreviewWithdraw, DecodeWithdraw,
			DecodeMaxRedeem, DecodePreviewRedeem, DecodeRedeem,
		} {
			got, err := decode(data)
			if err != nil {
				require.Nil(t, got)
				continue
			}
			require.GreaterOrEqual(t, len(data), 32)
			require.Zero(t, new(big.Int).SetBytes(data[:32]).Cmp(got))
		}
		asset, err := DecodeAsset(data)
		if err == nil {
			require.Equal(t, data[12:32], asset.Bytes())
		}
	})
}

// go test -run '^$' -fuzz '^FuzzWriteCalldataRoundTrip$' -fuzztime=10s ./standards/erc4626
func FuzzWriteCalldataRoundTrip(f *testing.F) {
	f.Add([]byte{0x0f, 0x42, 0x40}, make([]byte, 20), make([]byte, 20))
	f.Add(make([]byte, 32), []byte{0xba, 0x12}, []byte{0x66})
	f.Fuzz(func(t *testing.T, amountBytes, receiverBytes, ownerBytes []byte) {
		if len(amountBytes) > 32 || len(receiverBytes) > 20 || len(ownerBytes) > 20 {
			t.Skip()
		}
		amount := new(big.Int).SetBytes(amountBytes)
		receiver := types.NewAddressFromBytes(receiverBytes)
		owner := types.NewAddressFromBytes(ownerBytes)

		deposit, err := EncodeDeposit(amount, receiver)
		require.NoError(t, err)
		vals, err := depositFn.DecodeCall(deposit)
		require.NoError(t, err)
		require.Zero(t, amount.Cmp(vals[0].(*big.Int)))
		require.True(t, receiver.Equal(vals[1].(*types.Address)))

		mint, err := EncodeMint(amount, receiver)
		require.NoError(t, err)
		vals, err = mintFn.DecodeCall(mint)
		require.NoError(t, err)
		require.Zero(t, amount.Cmp(vals[0].(*big.Int)))
		require.True(t, receiver.Equal(vals[1].(*types.Address)))

		withdraw, err := EncodeWithdraw(amount, receiver, owner)
		require.NoError(t, err)
		vals, err = withdrawFn.DecodeCall(withdraw)
		require.NoError(t, err)
		require.Zero(t, amount.Cmp(vals[0].(*big.Int)))
		require.True(t, receiver.Equal(vals[1].(*types.Address)))
		require.True(t, owner.Equal(vals[2].(*types.Address)))

		redeem, err := EncodeRedeem(amount, receiver, owner)
		require.NoError(t, err)
		vals, err = redeemFn.DecodeCall(redeem)
		require.NoError(t, err)
		require.Zero(t, amount.Cmp(vals[0].(*big.Int)))
		require.True(t, receiver.Equal(vals[1].(*types.Address)))
		require.True(t, owner.Equal(vals[2].(*types.Address)))

		require.Nil(t, NewDepositRequest(receiver, amount, receiver).Validate())
		require.Nil(t, NewRedeemRequest(receiver, amount, receiver, owner).Validate())
	})
}

// go test -run '^$' -fuzz '^FuzzExtractRoundTrip$' -fuzztime=10s ./standards/erc4626
func FuzzExtractRoundTrip(f *testing.F) {
	f.Add(make([]byte, 20), make([]byte, 20), make([]byte, 20), []byte{0x07}, []byte{0x05})
	f.Add([]byte{0x42}, []byte{0x8f}, []byte{0xba}, make([]byte, 32), make([]byte, 32))
	f.Fuzz(func(t *testing.T, senderBytes, receiverBytes, ownerBytes, assetsBytes, sharesBytes []byte) {
		if len(senderBytes) > 20 || len(receiverBytes) > 20 || len(ownerBytes) > 20 || len(assetsBytes) > 32 || len(sharesBytes) > 32 {
			t.Skip()
		}
		vault := types.MustNewAddressFromHex("0x83f20f44975d03b1b09e64809b757c47f942beea")
		sender := types.NewAddressFromBytes(senderBytes)
		receiver := types.NewAddressFromBytes(receiverBytes)
		owner := types.NewAddressFromBytes(ownerBytes)
		assets := new(big.Int).SetBytes(assetsBytes)
		shares := new(big.Int).SetBytes(sharesBytes)
		data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), assets, shares)
		require.NoError(t, err)
		depositTopic, ok := depositEvent.Topic0()
		require.True(t, ok)
		withdrawTopic, ok := withdrawEvent.Topic0()
		require.True(t, ok)

		logs := []core.Log{
			{
				Address: vault,
				Topics: []types.Hash{
					*types.NewHashFromBytes(depositTopic[:]),
					*types.NewHashFromBytes(append(make([]byte, 12), sender.Bytes()...)),
					*types.NewHashFromBytes(append(make([]byte, 12), owner.Bytes()...)),
				},
				Data: data,
			},
			{
				Address: vault,
				Topics: []types.Hash{
					*types.NewHashFromBytes(withdrawTopic[:]),
					*types.NewHashFromBytes(append(make([]byte, 12), sender.Bytes()...)),
					*types.NewHashFromBytes(append(make([]byte, 12), receiver.Bytes()...)),
					*types.NewHashFromBytes(append(make([]byte, 12), owner.Bytes()...)),
				},
				Data: data,
			},
		}

		deposits, err := ExtractDeposits(logs)
		require.NoError(t, err)
		require.Len(t, deposits, 1)
		require.True(t, deposits[0].Sender.Equal(sender))
		require.True(t, deposits[0].Owner.Equal(owner))
		require.Zero(t, assets.Cmp(deposits[0].Assets))
		require.Zero(t, shares.Cmp(deposits[0].Shares))

		withdrawals, err := ExtractWithdrawals(logs)
		require.NoError(t, err)
		require.Len(t, withdrawals, 1)
		require.True(t, withdrawals[0].Sender.Equal(sender))
		require.True(t, withdrawals[0].Receiver.Equal(receiver))
		require.True(t, withdrawals[0].Owner.Equal(owner))
		require.Zero(t, assets.Cmp(withdrawals[0].Assets))
		require.Zero(t, shares.Cmp(withdrawals[0].Shares))
	})
}

// go test -run '^$' -fuzz '^FuzzExtractCrashSafety$' -fuzztime=10s ./standards/erc4626
func FuzzExtractCrashSafety(f *testing.F) {
	f.Add(uint8(3), []byte{}, true)
	f.Add(uint8(4), make([]byte, 64), false)
	f.Add(uint8(0), make([]byte, 5), true)
	f.Fuzz(func(t *testing.T, topicCount uint8, data []byte, deposit bool) {
		if topicCount > 6 {
			t.Skip()
		}
		topic0, ok := withdrawEvent.Topic0()
		require.True(t, ok)
		if deposit {
			topic0, ok = depositEvent.Topic0()
			require.True(t, ok)
		}
		topics := make([]types.Hash, topicCount)
		for i := range topics {
			if i == 0 {
				topics[i] = *types.NewHashFromBytes(topic0[:])
				continue
			}
			word := make([]byte, 32)
			if len(data) > 0 {
				word[i%32] = data[0]
			}
			topics[i] = *types.NewHashFromBytes(word)
		}
		logs := []core.Log{{Address: types.ZeroAddress(), Topics: topics, Data: data}}

		deposits, err := ExtractDeposits(logs)
		if err == nil {
			require.LessOrEqual(t, len(deposits), 1)
		}
		withdrawals, err := ExtractWithdrawals(logs)
		if err == nil {
			require.LessOrEqual(t, len(withdrawals), 1)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzMapRevertErrorNeverPanics$' -fuzztime=10s ./standards/erc4626
func FuzzMapRevertErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0x79, 0x01, 0x2f, 0xb2})
	f.Add([]byte{0x52, 0x74, 0xaf, 0xe7, 0x00})
	f.Add([]byte{0xde, 0xad})
	f.Fuzz(func(t *testing.T, revert []byte) {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(revert) + `"`)}
		mapped := MapRevertError(rpcErr)
		require.Error(t, mapped)
		var got *rpc.ResponseError
		require.True(t, errors.As(mapped, &got))
		if len(revert) < 4 {
			require.Same(t, rpcErr, mapped)
		}
	})
}
