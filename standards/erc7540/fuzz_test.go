package erc7540

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzDecodersDoNotPanic$' -fuzztime=10s ./standards/erc7540
func FuzzDecodersDoNotPanic(f *testing.F) {
	f.Add([]byte{}, []byte{}, []byte{})
	f.Add(make([]byte, 32), make([]byte, 32), make([]byte, 64))
	f.Add([]byte{0x01}, []byte{0xff}, []byte{0x00, 0x01})

	depositTopic, ok := depositRequestEvent.Topic0()
	if !ok {
		f.Fatal("DepositRequest has no topic0")
	}
	operatorTopic, ok := operatorSetEvent.Topic0()
	if !ok {
		f.Fatal("OperatorSet has no topic0")
	}

	f.Fuzz(func(t *testing.T, data, topic1, topic2 []byte) {
		for _, decode := range []func([]byte) (*big.Int, error){
			DecodeRequestDeposit, DecodePendingDepositRequest, DecodeClaimableDepositRequest, DecodeDepositWithController,
			DecodeMintWithController, DecodeRequestRedeem, DecodePendingRedeemRequest, DecodeClaimableRedeemRequest,
		} {
			out, err := decode(data)
			if err != nil {
				require.Nil(t, out)
			} else {
				require.GreaterOrEqual(t, out.Sign(), 0)
			}
		}
		for _, decode := range []func([]byte) (bool, error){DecodeSetOperator, DecodeIsOperator} {
			out, err := decode(data)
			if err != nil {
				require.False(t, out)
			}
		}

		requests, err := ExtractDepositRequests([]core.Log{{
			Topics: []types.Hash{*types.NewHashFromBytes(depositTopic[:]), *types.NewHashFromBytes(topic1), *types.NewHashFromBytes(topic2), *types.NewHashFromBytes(topic1)},
			Data:   data,
		}})
		if err != nil {
			require.Nil(t, requests)
		}
		sets, err := ExtractOperatorSets([]core.Log{{
			Topics: []types.Hash{*types.NewHashFromBytes(operatorTopic[:]), *types.NewHashFromBytes(topic1), *types.NewHashFromBytes(topic2)},
			Data:   data,
		}})
		if err != nil {
			require.Nil(t, sets)
		}
	})
}
