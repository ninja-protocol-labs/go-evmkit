package v3

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

// go test -run '^$' -fuzz '^FuzzDelegationWithSigSignRecovers$' -fuzztime=10s ./protocols/aave/v3
func FuzzDelegationWithSigSignRecovers(f *testing.F) {
	f.Add(make([]byte, 20), []byte{0x01}, []byte{}, []byte{0x6b, 0x49, 0xd2, 0x00}, uint64(84532), false)
	f.Add([]byte{0x42}, make([]byte, 33), []byte{0xff}, make([]byte, 32), uint64(1), true)

	f.Fuzz(func(t *testing.T, delegateeRaw, valueRaw, nonceRaw, deadlineRaw []byte, chainID uint64, negative bool) {
		key, err := types.NewPrivateKeyFromBig(big.NewInt(0xde1))
		require.NoError(t, err)
		debt := types.MustNewAddressFromHex("0x562abf6562d6A2b165aDa02b5946bc3E7b4dD653")
		domain := eip712.NewDomain("Aave Variable Debt WETH", DelegationDomainVersion, new(big.Int).SetUint64(chainID), debt, nil)
		value := new(big.Int).SetBytes(valueRaw)
		if negative {
			value.Neg(value)
		}
		nonce := new(big.Int).SetBytes(nonceRaw)
		deadline := new(big.Int).SetBytes(deadlineRaw)
		d := NewDelegationWithSig(types.NewAddressFromBytes(delegateeRaw), value, nonce, deadline)

		digest, err := d.Hash(domain)
		if value.Sign() < 0 || value.BitLen() > 256 || nonce.BitLen() > 256 || deadline.BitLen() > 256 {
			require.Nil(t, digest)
			require.Error(t, err)
			return
		}
		require.NoError(t, err)
		again, err := d.Hash(domain)
		require.NoError(t, err)
		require.True(t, again.Equal(digest))

		sig, err := d.Sign(domain, key)
		require.NoError(t, err)
		pub, err := sig.ECRecover(digest)
		require.NoError(t, err)
		require.True(t, core.PubkeyToAddress(pub).Equal(core.PubkeyToAddress(key.PublicKey())))

		data, err := EncodeDelegationWithSig(debt, d.Delegatee, d.Value, d.Deadline, sig)
		require.NoError(t, err)
		vals, err := delegationWithSigFn.DecodeCall(data)
		require.NoError(t, err)
		require.True(t, vals[1].(*types.Address).Equal(d.Delegatee))
		require.Zero(t, d.Value.Cmp(vals[2].(*big.Int)))
		require.Zero(t, d.Deadline.Cmp(vals[3].(*big.Int)))
	})
}

// go test -run '^$' -fuzz '^FuzzExtractBorrowAllowanceDelegationsNeverPanics$' -fuzztime=10s ./protocols/aave/v3
func FuzzExtractBorrowAllowanceDelegationsNeverPanics(f *testing.F) {
	topic, _ := borrowAllowanceDelegatedEvent.Topic0()
	f.Add(topic[:], make([]byte, 32), make([]byte, 32), make([]byte, 32), make([]byte, 32))
	f.Add(topic[:], []byte{}, []byte{0x01}, []byte{}, make([]byte, 31))
	f.Add(make([]byte, 32), []byte{}, []byte{}, []byte{}, []byte{0x01})

	f.Fuzz(func(t *testing.T, topic0, topic1, topic2, topic3, data []byte) {
		log := core.Log{
			Address: types.MustNewAddressFromHex("0x562abf6562d6A2b165aDa02b5946bc3E7b4dD653"),
			Topics:  []types.Hash{*types.NewHashFromBytes(topic0), *types.NewHashFromBytes(topic1), *types.NewHashFromBytes(topic2), *types.NewHashFromBytes(topic3)},
			Data:    data,
		}
		events, err := ExtractBorrowAllowanceDelegations([]core.Log{log})
		if err != nil {
			require.Nil(t, events)
			return
		}
		require.LessOrEqual(t, len(events), 1)
		if len(events) == 1 {
			require.GreaterOrEqual(t, len(data), 32)
			require.NotNil(t, events[0].Amount)
			require.LessOrEqual(t, events[0].Amount.BitLen(), 256)
		}
	})
}
