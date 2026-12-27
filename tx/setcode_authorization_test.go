package tx

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
)

func TestSetCodeBuildRejectsEmptyAuthorizationList(t *testing.T) {
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0xe05fcC23807536bEe418f142D19fa0d21BB0cfF7")

	for _, list := range [][]core.Authorization{nil, {}} {
		packedCfg := NewSetCodeTxConfigurator(from, to, big.NewInt(0), nil, list).
			WithChainID(big.NewInt(8453)).WithNonce(5).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
		packed, err := NewSetCodeTxBuilder().Build(t.Context(), packedCfg, mocks.NewClient(t))
		require.EqualError(t, err, "tx: set code builder: authorizationList is required")
		require.Nil(t, packed)
	}
}

func TestSetCodeBuildRejectsForeignChainAuthorization(t *testing.T) {
	key, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0xe05fcC23807536bEe418f142D19fa0d21BB0cfF7")
	auth := core.Authorization{ChainID: big.NewInt(10), Address: types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"), Nonce: 0}
	require.NoError(t, auth.Sign(key))

	packedCfg := NewSetCodeTxConfigurator(from, to, big.NewInt(0), nil, []core.Authorization{auth}).
		WithChainID(big.NewInt(8453)).WithNonce(5).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
	packed, err := NewSetCodeTxBuilder().Build(t.Context(), packedCfg, mocks.NewClient(t))
	require.ErrorIs(t, err, ErrAuthorizationChainID)
	require.EqualError(t, err, "tx: build set code tx: authorization 0: authorization chain id does not match the tx chain id: 10, tx 8453")
	require.Nil(t, packed)
}

func TestSetCodeBuildAcceptsMatchingAndAnyChainAuthorization(t *testing.T) {
	key, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0xe05fcC23807536bEe418f142D19fa0d21BB0cfF7")
	delegate := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	for _, chainID := range []*big.Int{big.NewInt(8453), big.NewInt(0)} {
		auth := core.Authorization{ChainID: chainID, Address: delegate, Nonce: 0}
		require.NoError(t, auth.Sign(key))

		packedCfg := NewSetCodeTxConfigurator(from, to, big.NewInt(0), nil, []core.Authorization{auth}).
			WithChainID(big.NewInt(8453)).WithNonce(5).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
		packed, err := NewSetCodeTxBuilder().Build(t.Context(), packedCfg, mocks.NewClient(t))
		require.NoError(t, err, chainID)
		require.Equal(t, core.SetCodeTxType, packed.Type())
	}
}

func TestSetCodeBuildRejectsAuthorizationWithoutChainID(t *testing.T) {
	key, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0xe05fcC23807536bEe418f142D19fa0d21BB0cfF7")
	auth := core.Authorization{ChainID: big.NewInt(0), Address: types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"), Nonce: 0}
	require.NoError(t, auth.Sign(key))
	auth.ChainID = nil

	packedCfg := NewSetCodeTxConfigurator(from, to, big.NewInt(0), nil, []core.Authorization{auth}).
		WithChainID(big.NewInt(8453)).WithNonce(5).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
	packed, err := NewSetCodeTxBuilder().Build(t.Context(), packedCfg, mocks.NewClient(t))
	require.ErrorIs(t, err, ErrAuthorizationChainID)
	require.EqualError(t, err, "tx: build set code tx: authorization 0: authorization chain id does not match the tx chain id: chainId is required")
	require.Nil(t, packed)

	estimatedCfg := NewSetCodeTxConfigurator(from, to, big.NewInt(0), nil, []core.Authorization{auth}).
		WithChainID(big.NewInt(8453)).WithNonce(5).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
	estimated, err := NewSetCodeTxBuilder().Build(t.Context(), estimatedCfg, mocks.NewClient(t))
	require.ErrorIs(t, err, ErrAuthorizationChainID)
	require.EqualError(t, err, "tx: gasLimit: authorization 0: authorization chain id does not match the tx chain id: chainId is required")
	require.Nil(t, estimated)
}

func TestSetCodeBuildRejectsSelfSponsoredAuthorizationNonce(t *testing.T) {
	key, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	from := core.PubkeyToAddress(key.PublicKey())

	for _, tc := range []struct {
		name  string
		nonce uint64
		want  string
	}{
		{"same as tx nonce", 5, "tx: build set code tx: authorization 0: self-sponsored authorization nonce must follow the tx nonce and earlier self authorizations: nonce 5, not 6 (tx nonce 5)"},
		{"tx nonce + 2", 7, "tx: build set code tx: authorization 0: self-sponsored authorization nonce must follow the tx nonce and earlier self authorizations: nonce 7, not 6 (tx nonce 5)"},
		{"below tx nonce", 4, "tx: build set code tx: authorization 0: self-sponsored authorization nonce must follow the tx nonce and earlier self authorizations: nonce 4, not 6 (tx nonce 5)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			auth := core.Authorization{ChainID: big.NewInt(8453), Address: types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"), Nonce: tc.nonce}
			require.NoError(t, auth.Sign(key))

			packedCfg := NewSetCodeTxConfigurator(from, from, big.NewInt(0), nil, []core.Authorization{auth}).
				WithChainID(big.NewInt(8453)).WithNonce(5).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
			packed, err := NewSetCodeTxBuilder().Build(t.Context(), packedCfg, mocks.NewClient(t))
			require.ErrorIs(t, err, ErrAuthorizationNonce)
			require.EqualError(t, err, tc.want)
			require.Nil(t, packed)
		})
	}
}

func TestSetCodeBuildAcceptsConsecutiveSelfAuthorizations(t *testing.T) {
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

	packedCfg := NewSetCodeTxConfigurator(from, from, big.NewInt(0), nil, []core.Authorization{first, other, second}).
		WithChainID(big.NewInt(8453)).WithNonce(5).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
	packed, err := NewSetCodeTxBuilder().Build(t.Context(), packedCfg, mocks.NewClient(t))
	require.NoError(t, err)
	require.Len(t, packed.(*core.SetCodeTx).AuthList, 3)
}

func TestSetCodeBuildRejectsRepeatedSelfAuthorizationNonce(t *testing.T) {
	key, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	from := core.PubkeyToAddress(key.PublicKey())
	delegate := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	for _, tc := range []struct {
		name   string
		second uint64
		want   string
	}{
		{"same as first", 6, "tx: build set code tx: authorization 1: self-sponsored authorization nonce must follow the tx nonce and earlier self authorizations: nonce 6, not 7 (tx nonce 5)"},
		{"skips one", 8, "tx: build set code tx: authorization 1: self-sponsored authorization nonce must follow the tx nonce and earlier self authorizations: nonce 8, not 7 (tx nonce 5)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first := core.Authorization{ChainID: big.NewInt(8453), Address: delegate, Nonce: 6}
			require.NoError(t, first.Sign(key))
			second := core.Authorization{ChainID: big.NewInt(8453), Address: delegate, Nonce: tc.second}
			require.NoError(t, second.Sign(key))

			packedCfg := NewSetCodeTxConfigurator(from, from, big.NewInt(0), nil, []core.Authorization{first, second}).
				WithChainID(big.NewInt(8453)).WithNonce(5).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
			packed, err := NewSetCodeTxBuilder().Build(t.Context(), packedCfg, mocks.NewClient(t))
			require.ErrorIs(t, err, ErrAuthorizationNonce)
			require.EqualError(t, err, tc.want)
			require.Nil(t, packed)
		})
	}
}

func TestSetCodeBuildAcceptsSelfSponsoredNextNonce(t *testing.T) {
	key, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	from := core.PubkeyToAddress(key.PublicKey())
	auth := core.Authorization{ChainID: big.NewInt(8453), Address: types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"), Nonce: 6}
	require.NoError(t, auth.Sign(key))

	packedCfg := NewSetCodeTxConfigurator(from, from, big.NewInt(0), nil, []core.Authorization{auth}).
		WithChainID(big.NewInt(8453)).WithNonce(5).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
	packed, err := NewSetCodeTxBuilder().Build(t.Context(), packedCfg, mocks.NewClient(t))
	require.NoError(t, err)
	require.Equal(t, uint64(5), packed.AddressNonce())
}

func TestSetCodeBuildSkipsNonceCheckForSponsoredAuthority(t *testing.T) {
	sponsor := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	authorityKey, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	auth := core.Authorization{ChainID: big.NewInt(8453), Address: types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"), Nonce: 5}
	require.NoError(t, auth.Sign(authorityKey))

	packedCfg := NewSetCodeTxConfigurator(sponsor, core.PubkeyToAddress(authorityKey.PublicKey()), big.NewInt(0), nil, []core.Authorization{auth}).
		WithChainID(big.NewInt(8453)).WithNonce(5).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
	packed, err := NewSetCodeTxBuilder().Build(t.Context(), packedCfg, mocks.NewClient(t))
	require.NoError(t, err)
	require.Equal(t, core.SetCodeTxType, packed.Type())
}

func TestSetCodeBuildSkipsNonceCheckForUnsignedAuthorization(t *testing.T) {
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	auth := core.Authorization{ChainID: big.NewInt(8453), Address: types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"), Nonce: 5}

	packedCfg := NewSetCodeTxConfigurator(from, from, big.NewInt(0), nil, []core.Authorization{auth}).
		WithChainID(big.NewInt(8453)).WithNonce(5).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))
	packed, err := NewSetCodeTxBuilder().Build(t.Context(), packedCfg, mocks.NewClient(t))
	require.NoError(t, err)
	require.Equal(t, core.SetCodeTxType, packed.Type())
}

func TestBuildSetCodeReturnsConcreteTx(t *testing.T) {
	key, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	from := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0xe05fcC23807536bEe418f142D19fa0d21BB0cfF7")
	auth := core.Authorization{ChainID: big.NewInt(8453), Address: types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"), Nonce: 0}
	require.NoError(t, auth.Sign(key))
	cfg := NewSetCodeTxConfigurator(from, to, big.NewInt(0), nil, []core.Authorization{auth}).
		WithChainID(big.NewInt(8453)).WithNonce(5).WithGasLimit(100_000).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(2))

	sc, err := NewSetCodeTxBuilder().BuildSetCode(t.Context(), cfg, mocks.NewClient(t))
	require.NoError(t, err)
	require.Zero(t, big.NewInt(8453).Cmp(sc.ChainID))
	require.Equal(t, uint64(5), sc.Nonce)
	require.Equal(t, uint64(100_000), sc.GasLimit)
	require.Zero(t, big.NewInt(1).Cmp(sc.GasTipCap))
	require.Zero(t, big.NewInt(2).Cmp(sc.GasFeeCap))
	require.True(t, sc.To.Equal(to))
	require.Len(t, sc.AuthList, 1)

	packed, err := NewSetCodeTxBuilder().Build(t.Context(), cfg, mocks.NewClient(t))
	require.NoError(t, err)
	require.Equal(t, sc, packed)

	packed, err = NewSetCodeTxBuilder().Build(t.Context(), NewDynamicFeeTxConfigurator(from, to, nil, nil), mocks.NewClient(t))
	require.ErrorIs(t, err, ErrConfiguratorMismatch)
	require.Nil(t, packed)
}
