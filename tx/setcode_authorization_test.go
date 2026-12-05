package tx

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
)

func TestSetCodePackRejectsForeignChainAuthorization(t *testing.T) {
	key, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0xe05fcC23807536bEe418f142D19fa0d21BB0cfF7")
	auth := core.Authorization{ChainID: big.NewInt(10), Address: types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"), Nonce: 0}
	require.NoError(t, auth.Sign(key))

	packed, err := NewSetCodeTxConfig(from, to, big.NewInt(0), nil, []core.Authorization{auth}).
		WithChainID(big.NewInt(8453)).WithNonce(5).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2)).
		Pack(t.Context(), mocks.NewClient(t))
	require.ErrorIs(t, err, ErrAuthorizationChainID)
	require.EqualError(t, err, "tx: pack set code tx: authorization 0: authorization chain id does not match the tx chain id: 10, tx 8453")
	require.Nil(t, packed)
}

func TestSetCodePackAcceptsMatchingAndAnyChainAuthorization(t *testing.T) {
	key, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0xe05fcC23807536bEe418f142D19fa0d21BB0cfF7")
	delegate := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	for _, chainID := range []*big.Int{big.NewInt(8453), big.NewInt(0)} {
		auth := core.Authorization{ChainID: chainID, Address: delegate, Nonce: 0}
		require.NoError(t, auth.Sign(key))

		packed, err := NewSetCodeTxConfig(from, to, big.NewInt(0), nil, []core.Authorization{auth}).
			WithChainID(big.NewInt(8453)).WithNonce(5).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2)).
			Pack(t.Context(), mocks.NewClient(t))
		require.NoError(t, err, chainID)
		require.Equal(t, core.SetCodeTxType, packed.Type())
	}
}

func TestSetCodePackRejectsAuthorizationWithoutChainID(t *testing.T) {
	key, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0xe05fcC23807536bEe418f142D19fa0d21BB0cfF7")
	auth := core.Authorization{ChainID: big.NewInt(0), Address: types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"), Nonce: 0}
	require.NoError(t, auth.Sign(key))
	auth.ChainID = nil

	packed, err := NewSetCodeTxConfig(from, to, big.NewInt(0), nil, []core.Authorization{auth}).
		WithChainID(big.NewInt(8453)).WithNonce(5).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2)).
		Pack(t.Context(), mocks.NewClient(t))
	require.ErrorIs(t, err, ErrAuthorizationChainID)
	require.EqualError(t, err, "tx: pack set code tx: authorization 0: authorization chain id does not match the tx chain id: chainId is required")
	require.Nil(t, packed)

	estimated, err := NewSetCodeTxConfig(from, to, big.NewInt(0), nil, []core.Authorization{auth}).
		WithChainID(big.NewInt(8453)).WithNonce(5).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2)).
		Pack(t.Context(), mocks.NewClient(t))
	require.ErrorIs(t, err, ErrAuthorizationChainID)
	require.EqualError(t, err, "tx: gasLimit: authorization 0: authorization chain id does not match the tx chain id: chainId is required")
	require.Nil(t, estimated)
}

func TestSetCodePackRejectsSelfSponsoredAuthorizationNonce(t *testing.T) {
	key, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	from := core.PubkeyToAddress(key.PublicKey())

	for _, tc := range []struct {
		name  string
		nonce uint64
		want  string
	}{
		{"same as tx nonce", 5, "tx: pack set code tx: authorization 0: self-sponsored authorization nonce must follow the tx nonce and earlier self authorizations: nonce 5, want 6 (tx nonce 5)"},
		{"tx nonce + 2", 7, "tx: pack set code tx: authorization 0: self-sponsored authorization nonce must follow the tx nonce and earlier self authorizations: nonce 7, want 6 (tx nonce 5)"},
		{"below tx nonce", 4, "tx: pack set code tx: authorization 0: self-sponsored authorization nonce must follow the tx nonce and earlier self authorizations: nonce 4, want 6 (tx nonce 5)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			auth := core.Authorization{ChainID: big.NewInt(8453), Address: types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"), Nonce: tc.nonce}
			require.NoError(t, auth.Sign(key))

			packed, err := NewSetCodeTxConfig(from, from, big.NewInt(0), nil, []core.Authorization{auth}).
				WithChainID(big.NewInt(8453)).WithNonce(5).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2)).
				Pack(t.Context(), mocks.NewClient(t))
			require.ErrorIs(t, err, ErrAuthorizationNonce)
			require.EqualError(t, err, tc.want)
			require.Nil(t, packed)
		})
	}
}

func TestSetCodePackAcceptsConsecutiveSelfAuthorizations(t *testing.T) {
	key, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	otherKey, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	from := core.PubkeyToAddress(key.PublicKey())
	delegate := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	first := core.Authorization{ChainID: big.NewInt(8453), Address: delegate, Nonce: 6}
	require.NoError(t, first.Sign(key))
	other := core.Authorization{ChainID: big.NewInt(8453), Address: delegate, Nonce: 0}
	require.NoError(t, other.Sign(otherKey))
	second := core.Authorization{ChainID: big.NewInt(0), Address: types.ZeroAddress(), Nonce: 7}
	require.NoError(t, second.Sign(key))

	packed, err := NewSetCodeTxConfig(from, from, big.NewInt(0), nil, []core.Authorization{first, other, second}).
		WithChainID(big.NewInt(8453)).WithNonce(5).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2)).
		Pack(t.Context(), mocks.NewClient(t))
	require.NoError(t, err)
	require.Len(t, packed.(*core.SetCodeTx).AuthList, 3)
}

func TestSetCodePackRejectsRepeatedSelfAuthorizationNonce(t *testing.T) {
	key, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	from := core.PubkeyToAddress(key.PublicKey())
	delegate := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	for _, tc := range []struct {
		name   string
		second uint64
		want   string
	}{
		{"same as first", 6, "tx: pack set code tx: authorization 1: self-sponsored authorization nonce must follow the tx nonce and earlier self authorizations: nonce 6, want 7 (tx nonce 5)"},
		{"skips one", 8, "tx: pack set code tx: authorization 1: self-sponsored authorization nonce must follow the tx nonce and earlier self authorizations: nonce 8, want 7 (tx nonce 5)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first := core.Authorization{ChainID: big.NewInt(8453), Address: delegate, Nonce: 6}
			require.NoError(t, first.Sign(key))
			second := core.Authorization{ChainID: big.NewInt(8453), Address: delegate, Nonce: tc.second}
			require.NoError(t, second.Sign(key))

			packed, err := NewSetCodeTxConfig(from, from, big.NewInt(0), nil, []core.Authorization{first, second}).
				WithChainID(big.NewInt(8453)).WithNonce(5).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2)).
				Pack(t.Context(), mocks.NewClient(t))
			require.ErrorIs(t, err, ErrAuthorizationNonce)
			require.EqualError(t, err, tc.want)
			require.Nil(t, packed)
		})
	}
}

func TestSetCodePackAcceptsSelfSponsoredNextNonce(t *testing.T) {
	key, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	from := core.PubkeyToAddress(key.PublicKey())
	auth := core.Authorization{ChainID: big.NewInt(8453), Address: types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"), Nonce: 6}
	require.NoError(t, auth.Sign(key))

	packed, err := NewSetCodeTxConfig(from, from, big.NewInt(0), nil, []core.Authorization{auth}).
		WithChainID(big.NewInt(8453)).WithNonce(5).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2)).
		Pack(t.Context(), mocks.NewClient(t))
	require.NoError(t, err)
	require.Equal(t, uint64(5), packed.AddressNonce())
}

func TestSetCodePackSkipsNonceCheckForSponsoredAuthority(t *testing.T) {
	sponsor := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	authorityKey, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	auth := core.Authorization{ChainID: big.NewInt(8453), Address: types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"), Nonce: 5}
	require.NoError(t, auth.Sign(authorityKey))

	packed, err := NewSetCodeTxConfig(sponsor, core.PubkeyToAddress(authorityKey.PublicKey()), big.NewInt(0), nil, []core.Authorization{auth}).
		WithChainID(big.NewInt(8453)).WithNonce(5).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2)).
		Pack(t.Context(), mocks.NewClient(t))
	require.NoError(t, err)
	require.Equal(t, core.SetCodeTxType, packed.Type())
}

func TestSetCodePackSkipsNonceCheckForUnsignedAuthorization(t *testing.T) {
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	auth := core.Authorization{ChainID: big.NewInt(8453), Address: types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"), Nonce: 5}

	packed, err := NewSetCodeTxConfig(from, from, big.NewInt(0), nil, []core.Authorization{auth}).
		WithChainID(big.NewInt(8453)).WithNonce(5).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2)).
		Pack(t.Context(), mocks.NewClient(t))
	require.NoError(t, err)
	require.Equal(t, core.SetCodeTxType, packed.Type())
}
