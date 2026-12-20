package v3

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzDecodeGetScaledUserBalanceAndSupplyNeverPanics$' -fuzztime=10s ./protocols/aave/v3
func FuzzDecodeGetScaledUserBalanceAndSupplyNeverPanics(f *testing.F) {
	f.Add(make([]byte, 64))
	f.Add(make([]byte, 63))
	f.Add([]byte{0x01})

	f.Fuzz(func(t *testing.T, data []byte) {
		got, err := DecodeGetScaledUserBalanceAndSupply(data)
		if err != nil {
			require.Nil(t, got)
			return
		}
		require.GreaterOrEqual(t, len(data), 64)
		require.NotNil(t, got.ScaledBalance)
		require.NotNil(t, got.ScaledTotalSupply)
	})
}

// go test -run '^$' -fuzz '^FuzzExtractATokenEventsNeverPanic$' -fuzztime=10s ./protocols/aave/v3
func FuzzExtractATokenEventsNeverPanic(f *testing.F) {
	transfer, _ := balanceTransferEvent.Topic0()
	mint, _ := scaledMintEvent.Topic0()
	f.Add(transfer[:], make([]byte, 32), make([]byte, 32), make([]byte, 64))
	f.Add(mint[:], make([]byte, 32), make([]byte, 32), make([]byte, 96))
	f.Add(make([]byte, 32), []byte{}, []byte{}, []byte{0x01})

	f.Fuzz(func(t *testing.T, topic0, topic1, topic2, data []byte) {
		log := core.Log{
			Address: types.MustNewAddressFromHex("0x96e32dE4B1d1617B8c2AE13a88B9cC287239b13f"),
			Topics:  []types.Hash{*types.NewHashFromBytes(topic0), *types.NewHashFromBytes(topic1), *types.NewHashFromBytes(topic2)},
			Data:    data,
		}
		transfers, err := ExtractBalanceTransfers([]core.Log{log})
		if err == nil {
			require.LessOrEqual(t, len(transfers), 1)
		}
		mints, err := ExtractScaledMints([]core.Log{log})
		if err == nil {
			require.LessOrEqual(t, len(mints), 1)
		}
		burns, err := ExtractScaledBurns([]core.Log{log})
		if err == nil {
			require.LessOrEqual(t, len(burns), 1)
		}
	})
}
