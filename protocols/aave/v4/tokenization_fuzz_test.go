package v4

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzDecodeTokenizationSpokeResultsNeverPanic$' -fuzztime=10s ./protocols/aave/v4
func FuzzDecodeTokenizationSpokeResultsNeverPanic(f *testing.F) {
	f.Add(make([]byte, 32))
	f.Add(append(make([]byte, 31), 0xff))
	f.Add([]byte{0x01})

	f.Fuzz(func(t *testing.T, data []byte) {
		for _, decode := range []func([]byte) (*big.Int, error){DecodeTokenizationAssetID, DecodeDepositWithPermit, DecodeTokenizedDepositWithSig, DecodeTokenizedMintWithSig, DecodeTokenizedWithdrawWithSig, DecodeTokenizedRedeemWithSig} {
			n, err := decode(data)
			if err == nil {
				require.GreaterOrEqual(t, len(data), 32)
				require.Zero(t, new(big.Int).SetBytes(data[:32]).Cmp(n))
			}
		}
		ns, err := DecodePermitNonceNamespace(data)
		if err == nil {
			require.LessOrEqual(t, ns.BitLen(), 192)
			require.Zero(t, new(big.Int).SetBytes(data[:32]).Cmp(ns))
		}
		hub, err := DecodeTokenizationHub(data)
		if err == nil {
			require.Equal(t, data[12:32], hub.Bytes())
		}
		topic0, ok := setTokenizationSpokeImmutablesEvent.Topic0()
		require.True(t, ok)
		word := append(make([]byte, 32-min(len(data), 32)), data[:min(len(data), 32)]...)
		events, err := ExtractSetTokenizationSpokeImmutables([]core.Log{{Topics: []types.Hash{*types.NewHashFromBytes(topic0[:]), *types.NewHashFromBytes(word), *types.NewHashFromBytes(word)}, Data: data}})
		if err == nil {
			require.Len(t, events, 1)
			require.Equal(t, word[12:], events[0].Hub.Bytes())
			require.Zero(t, new(big.Int).SetBytes(word).Cmp(events[0].AssetID))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzTokenizationSpokeIntentSignRecoversSigner$' -fuzztime=10s ./protocols/aave/v4
func FuzzTokenizationSpokeIntentSignRecoversSigner(f *testing.F) {
	f.Add([]byte{0x0b, 0x1d}, []byte{0x0f, 0x42, 0x40}, []byte{0x05}, uint64(3), int64(1_800_000_000), uint8(0))
	f.Add([]byte{0x01}, []byte{0xff}, make([]byte, 24), ^uint64(0), int64(0), uint8(1))
	f.Add(make([]byte, 33), make([]byte, 33), []byte{0x01}, uint64(0), int64(-1), uint8(3))

	f.Fuzz(func(t *testing.T, secret, amount, nonceKey []byte, seq uint64, deadline int64, kind uint8) {
		key, err := types.NewPrivateKeyFromBig(new(big.Int).SetBytes(secret))
		if err != nil {
			return
		}
		signer := core.PubkeyToAddress(key.PublicKey())
		receiver := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
		domain := NewTokenizationSpokeDomain(big.NewInt(43114), types.MustNewAddressFromHex("0x01D7f7B7CE2123192fECC20bd1caF3e4d9e4C10D"))
		nonce, err := PackKeyNonce(new(big.Int).SetBytes(nonceKey), seq)
		if err != nil {
			return
		}
		a := new(big.Int).SetBytes(amount)
		d := big.NewInt(deadline)

		var sig *types.Signature
		var digest *types.Hash
		var verr error
		var data []byte
		var fn *abi.Function
		switch kind % 4 {
		case 0:
			intent := NewTokenizedDepositIntent(signer, a, receiver, nonce, d)
			verr = intent.Validate()
			sig, err = intent.Sign(domain, key)
			if verr == nil {
				digest, _ = intent.Hash(domain)
				data, _ = EncodeTokenizedDepositWithSig(intent, sig.LegacyBytes())
			}
			fn = tokenizedDepositWithSigFn
		case 1:
			intent := NewTokenizedMintIntent(signer, a, receiver, nonce, d)
			verr = intent.Validate()
			sig, err = intent.Sign(domain, key)
			if verr == nil {
				digest, _ = intent.Hash(domain)
				data, _ = EncodeTokenizedMintWithSig(intent, sig.LegacyBytes())
			}
			fn = tokenizedMintWithSigFn
		case 2:
			intent := NewTokenizedWithdrawIntent(signer, a, receiver, nonce, d)
			verr = intent.Validate()
			sig, err = intent.Sign(domain, key)
			if verr == nil {
				digest, _ = intent.Hash(domain)
				data, _ = EncodeTokenizedWithdrawWithSig(intent, sig.LegacyBytes())
			}
			fn = tokenizedWithdrawWithSigFn
		default:
			intent := NewTokenizedRedeemIntent(signer, a, receiver, nonce, d)
			verr = intent.Validate()
			sig, err = intent.Sign(domain, key)
			if verr == nil {
				digest, _ = intent.Hash(domain)
				data, _ = EncodeTokenizedRedeemWithSig(intent, sig.LegacyBytes())
			}
			fn = tokenizedRedeemWithSigFn
		}
		if verr != nil {
			require.ErrorContains(t, err, verr.Error())
			return
		}
		require.NoError(t, err)
		pub, err := sig.ECRecover(digest)
		require.NoError(t, err)
		require.True(t, core.PubkeyToAddress(pub).Equal(signer))
		require.Contains(t, []byte{27, 28}, sig.LegacyBytes()[64])

		vals, err := fn.DecodeCall(data)
		require.NoError(t, err)
		require.Equal(t, sig.LegacyBytes(), vals[1])
		params := vals[0].([]any)
		require.True(t, signer.Equal(params[0].(*types.Address)))
		require.Zero(t, a.Cmp(params[1].(*big.Int)))
		require.True(t, receiver.Equal(params[2].(*types.Address)))
		require.Zero(t, nonce.Cmp(params[3].(*big.Int)))
		require.Zero(t, d.Cmp(params[4].(*big.Int)))
	})
}
