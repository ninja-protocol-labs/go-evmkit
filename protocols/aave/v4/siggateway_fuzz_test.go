package v4

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzDecodeSignatureGatewayResultsNeverPanic$' -fuzztime=10s ./protocols/aave/v4
func FuzzDecodeSignatureGatewayResultsNeverPanic(f *testing.F) {
	f.Add(make([]byte, 64))
	f.Add(append(make([]byte, 32), 0xff))
	f.Add([]byte{0x01})

	f.Fuzz(func(t *testing.T, data []byte) {
		for _, decode := range []func([]byte) (*ActionResult, error){DecodeSupplyWithSig, DecodeWithdrawWithSig, DecodeBorrowWithSig, DecodeRepayWithSig} {
			result, err := decode(data)
			if err == nil {
				require.GreaterOrEqual(t, len(data), 64)
				require.Zero(t, new(big.Int).SetBytes(data[:32]).Cmp(result.Shares))
				require.Zero(t, new(big.Int).SetBytes(data[32:64]).Cmp(result.Amount))
			}
		}
		sep, err := DecodeDomainSeparator(data)
		if err == nil {
			require.GreaterOrEqual(t, len(data), 32)
			require.Equal(t, data[:32], sep.Bytes())
		}
		typehash, err := DecodeTypehash(data)
		if err == nil {
			require.Equal(t, data[:32], typehash.Bytes())
		}
		n, err := DecodeNonces(data)
		if err == nil {
			require.Zero(t, new(big.Int).SetBytes(data[:32]).Cmp(n))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzPackKeyNonceRoundTrip$' -fuzztime=10s ./protocols/aave/v4
func FuzzPackKeyNonceRoundTrip(f *testing.F) {
	f.Add([]byte{0x05}, uint64(3))
	f.Add(make([]byte, 24), ^uint64(0))
	f.Add(append([]byte{0x01}, make([]byte, 24)...), uint64(0))

	f.Fuzz(func(t *testing.T, raw []byte, seq uint64) {
		key := new(big.Int).SetBytes(raw)
		n, err := PackKeyNonce(key, seq)
		if key.BitLen() > 192 {
			require.Error(t, err)
			return
		}
		require.NoError(t, err)
		require.LessOrEqual(t, n.BitLen(), 256)
		gotKey, gotSeq, err := UnpackKeyNonce(n)
		require.NoError(t, err)
		require.Zero(t, key.Cmp(gotKey))
		require.Equal(t, seq, gotSeq)
	})
}

// go test -run '^$' -fuzz '^FuzzSignatureGatewayIntentSignRecoversSigner$' -fuzztime=10s ./protocols/aave/v4
func FuzzSignatureGatewayIntentSignRecoversSigner(f *testing.F) {
	f.Add([]byte{0x0b, 0x1d}, []byte{0x07}, []byte{0x0f, 0x42, 0x40}, []byte{0x05}, uint64(3), int64(1_800_000_000))
	f.Add([]byte{0x01}, []byte{}, []byte{0xff}, make([]byte, 24), ^uint64(0), int64(0))
	f.Add(make([]byte, 33), make([]byte, 33), make([]byte, 32), []byte{0x01}, uint64(0), int64(-1))

	f.Fuzz(func(t *testing.T, secret, id, amount, nonceKey []byte, seq uint64, deadline int64) {
		key, err := types.NewPrivateKeyFromBig(new(big.Int).SetBytes(secret))
		if err != nil {
			return
		}
		signer := core.PubkeyToAddress(key.PublicKey())
		gateway := types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F")
		spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
		domain := NewSignatureGatewayDomain(big.NewInt(43114), gateway)
		nonce, err := PackKeyNonce(new(big.Int).SetBytes(nonceKey), seq)
		if err != nil {
			return
		}
		intent := NewSupplyIntent(spoke, new(big.Int).SetBytes(id), new(big.Int).SetBytes(amount), signer, nonce, big.NewInt(deadline))

		sig, err := intent.Sign(domain, key)
		if verr := intent.Validate(); verr != nil {
			require.EqualError(t, err, "aavev4: supplyIntent: hash: "+verr.Error())
			return
		}
		require.NoError(t, err)
		digest, err := intent.Hash(domain)
		require.NoError(t, err)
		pub, err := sig.ECRecover(digest)
		require.NoError(t, err)
		require.True(t, core.PubkeyToAddress(pub).Equal(signer))
		require.Contains(t, []byte{27, 28}, sig.LegacyBytes()[64])

		data, err := EncodeSupplyWithSig(intent, sig.LegacyBytes())
		require.NoError(t, err)
		vals, err := supplyWithSigFn.DecodeCall(data)
		require.NoError(t, err)
		require.Equal(t, sig.LegacyBytes(), vals[1])
		params := vals[0].([]any)
		require.True(t, signer.Equal(params[3].(*types.Address)))
		require.Zero(t, nonce.Cmp(params[4].(*big.Int)))
	})
}

// go test -run '^$' -fuzz '^FuzzSetUserPositionManagersIntentRoundTrip$' -fuzztime=10s ./protocols/aave/v4
func FuzzSetUserPositionManagersIntentRoundTrip(f *testing.F) {
	f.Add([]byte{0x6e, 0x3b}, uint8(2), true, []byte{0x05}, []byte{0x6b, 0x49, 0xd2, 0x00})
	f.Add([]byte{}, uint8(0), false, []byte{}, []byte{})
	f.Add(make([]byte, 20), uint8(9), true, make([]byte, 33), make([]byte, 32))

	f.Fuzz(func(t *testing.T, who []byte, count uint8, approve bool, nonce, deadline []byte) {
		user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
		updates := make([]*PositionManagerUpdate, count%8)
		for i := range updates {
			updates[i] = NewPositionManagerUpdate(types.NewAddressFromBytes(append(who, byte(i))), approve != (i%2 == 1))
		}
		n := new(big.Int).SetBytes(nonce)
		d := new(big.Int).SetBytes(deadline)
		intent := NewSetUserPositionManagersIntent(user, updates, n, d)

		data, err := EncodeSetUserPositionManagersWithSig(intent, []byte{0x01})
		if n.BitLen() > 256 || d.BitLen() > 256 {
			require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
			return
		}
		require.NoError(t, err)
		vals, err := setUserPositionManagersWithSigFn.DecodeCall(data)
		require.NoError(t, err)
		params := vals[0].([]any)
		require.True(t, user.Equal(params[0].(*types.Address)))
		got := params[1].([]any)
		require.Len(t, got, len(updates))
		for i := range got {
			pair := got[i].([]any)
			require.True(t, updates[i].PositionManager.Equal(pair[0].(*types.Address)))
			require.Equal(t, updates[i].Approve, pair[1])
		}
		require.Zero(t, n.Cmp(params[2].(*big.Int)))
		require.Zero(t, d.Cmp(params[3].(*big.Int)))
	})
}
