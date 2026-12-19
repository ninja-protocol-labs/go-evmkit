package tx

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	coremocks "github.com/ninja-protocol-labs/go-evmkit/core/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
)

func TestSignRejectsSignatureFromAnotherKey(t *testing.T) {
	claimed, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	actual, err := types.NewPrivateKeyFromBig(big.NewInt(0xb0b))
	require.NoError(t, err)
	s := coremocks.NewSigner(t)
	s.EXPECT().PublicKey().Return(claimed.PublicKey())
	s.EXPECT().Sign(mock.Anything).RunAndReturn(actual.Sign)
	to := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	cfg := NewDynamicFeeTxConfigurator(nil, to, big.NewInt(1), nil).
		WithChainID(big.NewInt(1)).WithNonce(7).WithGasLimit(21_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
	signed, err := Sign(t.Context(), mocks.NewClient(t), cfg.Builder(), cfg, s)
	require.ErrorIs(t, err, ErrSignerMismatch)
	require.EqualError(t, err, "tx: signer does not match sender: signer "+core.PubkeyToAddress(claimed.PublicKey()).String()+", signature recovers to "+core.PubkeyToAddress(actual.PublicKey()).String())
	require.Nil(t, signed)

	hash, err := Submit(t.Context(), mocks.NewClient(t), cfg.Builder(), cfg, s)
	require.ErrorIs(t, err, ErrSignerMismatch)
	require.Nil(t, hash)
}

func TestSignRejectsSignerOtherThanFromBeforeBuilding(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	from := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	to := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	cfg := NewDynamicFeeTxConfigurator(from, to, big.NewInt(1), nil)
	signed, err := Sign(t.Context(), mocks.NewClient(t), cfg.Builder(), cfg, key)
	require.ErrorIs(t, err, ErrSignerMismatch)
	require.EqualError(t, err, "tx: signer does not match sender: signer "+core.PubkeyToAddress(key.PublicKey()).String()+", sender "+from.String())
	require.Nil(t, signed)
}

func TestSignRejectsMissingInputs(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	cfg := NewDynamicFeeTxConfigurator(nil, nil, nil, nil)
	var typedNil *DynamicFeeTxConfigurator

	_, err = Sign(t.Context(), mocks.NewClient(t), cfg.Builder(), cfg, nil)
	require.EqualError(t, err, "tx: sign: signer is nil or unset")
	_, err = Sign(t.Context(), mocks.NewClient(t), nil, cfg, key)
	require.EqualError(t, err, "tx: sign: builder is nil")
	_, err = Sign(t.Context(), mocks.NewClient(t), cfg.Builder(), nil, key)
	require.EqualError(t, err, "tx: sign: configurator is nil")
	_, err = Sign(t.Context(), mocks.NewClient(t), cfg.Builder(), typedNil, key)
	require.EqualError(t, err, "tx: dynamic fee builder: configurator is nil")
}

func TestSignAndSubmitRejectUnsetSignersWithoutRPC(t *testing.T) {
	cfg := NewDynamicFeeTxConfigurator(nil, nil, nil, nil)
	var typedNil *types.PrivateKey
	noPublicKey := coremocks.NewSigner(t)
	noPublicKey.EXPECT().PublicKey().Return(nil).Times(2)

	for _, tc := range []struct {
		name   string
		signer core.Signer
	}{
		{"typed nil private key", typedNil},
		{"unset private key", new(types.PrivateKey)},
		{"signer without public key", noPublicKey},
	} {
		t.Run(tc.name, func(t *testing.T) {
			signed, err := Sign(t.Context(), mocks.NewClient(t), cfg.Builder(), cfg, tc.signer)
			require.ErrorIs(t, err, core.ErrSignerUnset)
			require.EqualError(t, err, "tx: sign: signer is nil or unset")
			require.Nil(t, signed)

			hash, err := Submit(t.Context(), mocks.NewClient(t), cfg.Builder(), cfg, tc.signer)
			require.ErrorIs(t, err, core.ErrSignerUnset)
			require.EqualError(t, err, "tx: sign: signer is nil or unset")
			require.Nil(t, hash)
		})
	}
}

func TestSignChecksSelfAuthorizationNonceWithoutFrom(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	sponsor, err := types.NewPrivateKeyFromBig(big.NewInt(0x5b0))
	require.NoError(t, err)
	to := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	delegate := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	stale := core.Authorization{ChainID: big.NewInt(1), Address: delegate, Nonce: 7}
	require.NoError(t, stale.Sign(key))
	cfg := NewSetCodeTxConfigurator(nil, to, big.NewInt(0), nil, core.AuthorizationList{stale}).
		WithChainID(big.NewInt(1)).WithNonce(7).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
	signed, err := Sign(t.Context(), mocks.NewClient(t), cfg.Builder(), cfg, key)
	require.ErrorIs(t, err, ErrAuthorizationNonce)
	require.EqualError(t, err, "tx: sign: authorization 0: self-sponsored authorization nonce must follow the tx nonce and earlier self authorizations: nonce 7, want 8 (tx nonce 7)")
	require.Nil(t, signed)

	hash, err := Submit(t.Context(), mocks.NewClient(t), cfg.Builder(), cfg, key)
	require.ErrorIs(t, err, ErrAuthorizationNonce)
	require.Nil(t, hash)

	first := core.Authorization{ChainID: big.NewInt(1), Address: delegate, Nonce: 8}
	require.NoError(t, first.Sign(key))
	second := core.Authorization{ChainID: big.NewInt(1), Address: delegate, Nonce: 9}
	require.NoError(t, second.Sign(key))
	cfg = NewSetCodeTxConfigurator(nil, to, big.NewInt(0), nil, core.AuthorizationList{first, second}).
		WithChainID(big.NewInt(1)).WithNonce(7).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
	signed, err = Sign(t.Context(), mocks.NewClient(t), cfg.Builder(), cfg, key)
	require.NoError(t, err)
	require.Equal(t, uint64(7), signed.AddressNonce())

	sponsored := core.Authorization{ChainID: big.NewInt(1), Address: delegate, Nonce: 3}
	require.NoError(t, sponsored.Sign(key))
	cfg = NewSetCodeTxConfigurator(nil, to, big.NewInt(0), nil, core.AuthorizationList{sponsored}).
		WithChainID(big.NewInt(1)).WithNonce(7).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
	signed, err = Sign(t.Context(), mocks.NewClient(t), cfg.Builder(), cfg, sponsor)
	require.NoError(t, err)
	sender, err := signed.Sender()
	require.NoError(t, err)
	require.True(t, sender.Equal(core.PubkeyToAddress(sponsor.PublicKey())))
}

func TestSignRejectsAuthorizationNoncesPastTheLimit(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	sponsor, err := types.NewPrivateKeyFromBig(big.NewInt(0x5b0))
	require.NoError(t, err)
	to := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	delegate := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	maxNonce := ^uint64(0)

	wrapped := core.Authorization{ChainID: big.NewInt(1), Address: delegate, Nonce: 0}
	require.NoError(t, wrapped.Sign(key))
	cfg := NewSetCodeTxConfigurator(nil, to, big.NewInt(0), nil, core.AuthorizationList{wrapped}).
		WithChainID(big.NewInt(1)).WithNonce(maxNonce).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
	signed, err := Sign(t.Context(), mocks.NewClient(t), cfg.Builder(), cfg, key)
	require.Nil(t, signed)
	require.ErrorIs(t, err, core.ErrNonceMax)
	require.EqualError(t, err, "tx: build set code tx: nonce 2^64-1 is invalid (EIP-2681)")

	cfg = NewSetCodeTxConfigurator(nil, to, big.NewInt(0), nil, core.AuthorizationList{wrapped}).
		WithChainID(big.NewInt(1)).WithNonce(maxNonce - 1).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
	signed, err = Sign(t.Context(), mocks.NewClient(t), cfg.Builder(), cfg, key)
	require.Nil(t, signed)
	require.ErrorIs(t, err, ErrAuthorizationNonce)
	require.ErrorContains(t, err, "authorization 0: ")
	require.ErrorContains(t, err, "nonce 0, no nonce below 2^64-1 follows (tx nonce 18446744073709551614)")

	last := core.Authorization{ChainID: big.NewInt(1), Address: delegate, Nonce: maxNonce - 1}
	require.NoError(t, last.Sign(key))
	next := core.Authorization{ChainID: big.NewInt(1), Address: delegate, Nonce: maxNonce}
	require.NoError(t, next.Sign(sponsor))
	cfg = NewSetCodeTxConfigurator(nil, to, big.NewInt(0), nil, core.AuthorizationList{last}).
		WithChainID(big.NewInt(1)).WithNonce(maxNonce - 2).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
	signed, err = Sign(t.Context(), mocks.NewClient(t), cfg.Builder(), cfg, key)
	require.NoError(t, err)
	require.Equal(t, maxNonce-2, signed.AddressNonce())

	cfg = NewSetCodeTxConfigurator(nil, to, big.NewInt(0), nil, core.AuthorizationList{next}).
		WithChainID(big.NewInt(1)).WithNonce(7).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
	signed, err = Sign(t.Context(), mocks.NewClient(t), cfg.Builder(), cfg, key)
	require.Nil(t, signed)
	require.ErrorIs(t, err, ErrAuthorizationNonceMax)
	require.EqualError(t, err, "tx: build set code tx: authorization 0: authorization nonce 2^64-1 is never applied")
}

func TestSignRejectsOuterNonceMaxForEveryType(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	sponsor, err := types.NewPrivateKeyFromBig(big.NewInt(0x5b0))
	require.NoError(t, err)
	to := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	delegate := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	maxNonce := ^uint64(0)
	auth := core.Authorization{ChainID: big.NewInt(1), Address: delegate, Nonce: 3}
	require.NoError(t, auth.Sign(sponsor))

	legacy := NewLegacyTxConfigurator(nil, to, big.NewInt(0), nil).
		WithChainID(big.NewInt(1)).WithNonce(maxNonce).WithGasLimit(21_000).WithGasPrice(big.NewInt(1))
	signed, err := Sign(t.Context(), mocks.NewClient(t), legacy.Builder(), legacy, key)
	require.Nil(t, signed)
	require.ErrorIs(t, err, core.ErrNonceMax)
	require.EqualError(t, err, "tx: sign: nonce 2^64-1 is invalid (EIP-2681)")
	hash, err := Submit(t.Context(), mocks.NewClient(t), legacy.Builder(), legacy, key)
	require.Nil(t, hash)
	require.ErrorIs(t, err, core.ErrNonceMax)

	dynamic := NewDynamicFeeTxConfigurator(nil, to, big.NewInt(0), nil).
		WithChainID(big.NewInt(1)).WithNonce(maxNonce).WithGasLimit(21_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
	signed, err = Sign(t.Context(), mocks.NewClient(t), dynamic.Builder(), dynamic, key)
	require.Nil(t, signed)
	require.ErrorIs(t, err, core.ErrNonceMax)

	setCode := NewSetCodeTxConfigurator(nil, to, big.NewInt(0), nil, core.AuthorizationList{auth}).
		WithChainID(big.NewInt(1)).WithNonce(maxNonce).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
	signed, err = Sign(t.Context(), mocks.NewClient(t), setCode.Builder(), setCode, key)
	require.Nil(t, signed)
	require.ErrorIs(t, err, core.ErrNonceMax)

	legacy = NewLegacyTxConfigurator(nil, to, big.NewInt(0), nil).
		WithChainID(big.NewInt(1)).WithNonce(maxNonce - 1).WithGasLimit(21_000).WithGasPrice(big.NewInt(1))
	signed, err = Sign(t.Context(), mocks.NewClient(t), legacy.Builder(), legacy, key)
	require.NoError(t, err)
	require.Equal(t, maxNonce-1, signed.AddressNonce())
	dynamic = NewDynamicFeeTxConfigurator(nil, to, big.NewInt(0), nil).
		WithChainID(big.NewInt(1)).WithNonce(maxNonce - 1).WithGasLimit(21_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
	signed, err = Sign(t.Context(), mocks.NewClient(t), dynamic.Builder(), dynamic, key)
	require.NoError(t, err)
	require.Equal(t, maxNonce-1, signed.AddressNonce())
	setCode = NewSetCodeTxConfigurator(nil, to, big.NewInt(0), nil, core.AuthorizationList{auth}).
		WithChainID(big.NewInt(1)).WithNonce(maxNonce - 1).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
	signed, err = Sign(t.Context(), mocks.NewClient(t), setCode.Builder(), setCode, key)
	require.NoError(t, err)
	require.Equal(t, maxNonce-1, signed.AddressNonce())
}
