package erc5805

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

// go test -run '^$' -fuzz '^FuzzDecodersDoNotPanic$' -fuzztime=10s ./standards/erc5805
func FuzzDecodersDoNotPanic(f *testing.F) {
	f.Add([]byte{}, []byte{}, []byte{})
	f.Add(make([]byte, 32), make([]byte, 32), make([]byte, 64))
	f.Add([]byte{0x01}, []byte{0xff}, []byte{0x00, 0x01})

	changedTopic, ok := delegateChangedEvent.Topic0()
	if !ok {
		f.Fatal("DelegateChanged has no topic0")
	}
	votesTopic, ok := delegateVotesChangedEvent.Topic0()
	if !ok {
		f.Fatal("DelegateVotesChanged has no topic0")
	}

	f.Fuzz(func(t *testing.T, data, topic1, topic2 []byte) {
		for _, decode := range []func([]byte) (*big.Int, error){DecodeGetVotes, DecodeGetPastVotes, DecodeGetPastTotalSupply, DecodeNonces} {
			out, err := decode(data)
			if err != nil {
				require.Nil(t, out)
			} else {
				require.GreaterOrEqual(t, out.Sign(), 0)
			}
		}
		delegate, err := DecodeDelegates(data)
		if err != nil {
			require.Nil(t, delegate)
		}

		changes, err := ExtractDelegateChanges([]core.Log{{
			Topics: []types.Hash{*types.NewHashFromBytes(changedTopic[:]), *types.NewHashFromBytes(topic1), *types.NewHashFromBytes(topic2), *types.NewHashFromBytes(topic1)},
			Data:   data,
		}})
		if err != nil {
			require.Nil(t, changes)
		} else {
			require.Len(t, changes, 1)
		}
		votes, err := ExtractDelegateVotesChanges([]core.Log{{
			Topics: []types.Hash{*types.NewHashFromBytes(votesTopic[:]), *types.NewHashFromBytes(topic1)},
			Data:   data,
		}})
		if err != nil {
			require.Nil(t, votes)
		} else {
			require.Len(t, votes, 1)
			require.GreaterOrEqual(t, votes[0].PreviousBalance.Sign(), 0)
			require.GreaterOrEqual(t, votes[0].NewBalance.Sign(), 0)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDelegationHashBindsEveryField$' -fuzztime=10s ./standards/erc5805
func FuzzDelegationHashBindsEveryField(f *testing.F) {
	f.Add([]byte{0x22}, uint64(0), uint64(1800000000), uint64(1))
	f.Add([]byte{}, uint64(1)<<63, uint64(0), uint64(11155111))

	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	f.Fuzz(func(t *testing.T, delegateeBytes []byte, nonce, expiry, chainID uint64) {
		delegatee := types.NewAddressFromBytes(delegateeBytes)
		domain := eip712.NewDomain("evmkit votes", DefaultVersion, new(big.Int).SetUint64(chainID), contract, nil)
		base, err := NewDelegation(delegatee, new(big.Int).SetUint64(nonce), new(big.Int).SetUint64(expiry)).Hash(domain)
		require.NoError(t, err)

		again, err := NewDelegation(delegatee, new(big.Int).SetUint64(nonce), new(big.Int).SetUint64(expiry)).Hash(domain)
		require.NoError(t, err)
		require.Equal(t, base.String(), again.String())

		nextNonce, err := NewDelegation(delegatee, new(big.Int).Add(new(big.Int).SetUint64(nonce), big.NewInt(1)), new(big.Int).SetUint64(expiry)).Hash(domain)
		require.NoError(t, err)
		require.NotEqual(t, base.String(), nextNonce.String())

		nextExpiry, err := NewDelegation(delegatee, new(big.Int).SetUint64(nonce), new(big.Int).Add(new(big.Int).SetUint64(expiry), big.NewInt(1))).Hash(domain)
		require.NoError(t, err)
		require.NotEqual(t, base.String(), nextExpiry.String())

		otherChain, err := NewDelegation(delegatee, new(big.Int).SetUint64(nonce), new(big.Int).SetUint64(expiry)).Hash(eip712.NewDomain("evmkit votes", DefaultVersion, new(big.Int).Add(new(big.Int).SetUint64(chainID), big.NewInt(1)), contract, nil))
		require.NoError(t, err)
		require.NotEqual(t, base.String(), otherChain.String())
	})
}
