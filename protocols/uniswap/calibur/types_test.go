package calibur

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc7821"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestCaliburDomainMatchesDeployedImplementation(t *testing.T) {
	impl := types.MustNewAddressFromHex("0x000000005c84F8Fd50b21CAC312528A64437030e")

	sep, err := eip712.DomainSeparator(NewCaliburDomain(big.NewInt(84532), impl, impl, 0))
	require.NoError(t, err)
	require.Equal(t, "0xd69a84545ea383e9646b5fbb6b7dcbe405fd04e5af5f8516a9c125d7be34d052", sep.String())
}

func TestNewCaliburDomainSalt(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	impl := types.MustNewAddressFromHex("0x000000005c84F8Fd50b21CAC312528A64437030e")

	domain := NewCaliburDomain(big.NewInt(1), account, impl, 3)
	require.Equal(t, "Calibur", domain.Name)
	require.Equal(t, "1.0.0", domain.Version)
	require.True(t, domain.VerifyingContract.Equal(account))
	require.Equal(t, "0x000000000000000000000003000000005c84f8fd50b21cac312528a64437030e", domain.Salt.String())
}

func TestSignedBatchedCallHashGolden(t *testing.T) {
	impl := types.MustNewAddressFromHex("0x000000005c84F8Fd50b21CAC312528A64437030e")
	call := NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{{To: impl, Value: big.NewInt(7), Data: []byte{0xde, 0xad}}, {}}, true), big.NewInt(5), RootKeyHash(), impl, big.NewInt(123))

	digest, err := call.Hash(NewCaliburDomain(big.NewInt(84532), impl, impl, 0))
	require.NoError(t, err)
	require.Equal(t, "0x7cb98deeb0ad9fe55026d3dbac34bb5a308da76c8b9f12a7c265d51337273418", digest.String())
}

func TestSignedBatchedCallHashTreatsNilAsZero(t *testing.T) {
	impl := types.MustNewAddressFromHex("0x000000005c84F8Fd50b21CAC312528A64437030e")
	domain := NewCaliburDomain(big.NewInt(84532), impl, impl, 0)

	withNil, err := NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{{}}, false), big.NewInt(0), RootKeyHash(), nil, nil).Hash(domain)
	require.NoError(t, err)
	withZero, err := NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{{To: types.ZeroAddress(), Value: big.NewInt(0), Data: []byte{}}}, false), big.NewInt(0), RootKeyHash(), types.ZeroAddress(), big.NewInt(0)).Hash(domain)
	require.NoError(t, err)
	require.True(t, withNil.Equal(withZero))
}

func TestSignedBatchedCallHashChangesWithEveryField(t *testing.T) {
	impl := types.MustNewAddressFromHex("0x000000005c84F8Fd50b21CAC312528A64437030e")
	other := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	domain := NewCaliburDomain(big.NewInt(84532), impl, impl, 0)
	base, err := NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{{To: other, Value: big.NewInt(1), Data: []byte{0x01}}}, true), big.NewInt(0), RootKeyHash(), nil, nil).Hash(domain)
	require.NoError(t, err)

	for _, tc := range []struct {
		name string
		call *SignedBatchedCall
	}{
		{"to", NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{{To: impl, Value: big.NewInt(1), Data: []byte{0x01}}}, true), big.NewInt(0), RootKeyHash(), nil, nil)},
		{"value", NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{{To: other, Value: big.NewInt(2), Data: []byte{0x01}}}, true), big.NewInt(0), RootKeyHash(), nil, nil)},
		{"data", NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{{To: other, Value: big.NewInt(1), Data: []byte{0x02}}}, true), big.NewInt(0), RootKeyHash(), nil, nil)},
		{"revertOnFailure", NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{{To: other, Value: big.NewInt(1), Data: []byte{0x01}}}, false), big.NewInt(0), RootKeyHash(), nil, nil)},
		{"nonce", NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{{To: other, Value: big.NewInt(1), Data: []byte{0x01}}}, true), big.NewInt(1), RootKeyHash(), nil, nil)},
		{"keyHash", NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{{To: other, Value: big.NewInt(1), Data: []byte{0x01}}}, true), big.NewInt(0), [32]byte{0x01}, nil, nil)},
		{"executor", NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{{To: other, Value: big.NewInt(1), Data: []byte{0x01}}}, true), big.NewInt(0), RootKeyHash(), other, nil)},
		{"deadline", NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{{To: other, Value: big.NewInt(1), Data: []byte{0x01}}}, true), big.NewInt(0), RootKeyHash(), nil, big.NewInt(1))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.call.Hash(domain)
			require.NoError(t, err)
			require.False(t, base.Equal(got))
		})
	}

	otherDomain, err := NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{{To: other, Value: big.NewInt(1), Data: []byte{0x01}}}, true), big.NewInt(0), RootKeyHash(), nil, nil).Hash(NewCaliburDomain(big.NewInt(1), impl, impl, 0))
	require.NoError(t, err)
	require.False(t, base.Equal(otherDomain))
}

func TestSignedBatchedCallSignRecoversSigner(t *testing.T) {
	key, err := types.NewPrivateKeyFromHex("0x4c0883a69102937d6231471b5dbb6204fe5129617082792ae468d01a3f362318")
	require.NoError(t, err)
	account := core.PubkeyToAddress(key.PublicKey())
	impl := types.MustNewAddressFromHex("0x000000005c84F8Fd50b21CAC312528A64437030e")
	domain := NewCaliburDomain(big.NewInt(84532), account, impl, 0)
	call := NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{{To: impl}}, true), big.NewInt(0), RootKeyHash(), nil, nil)

	nilSig, err := call.Sign(domain, nil)
	require.ErrorIs(t, err, core.ErrSignerUnset)
	require.Nil(t, nilSig)
	sig, err := call.Sign(domain, key)
	require.NoError(t, err)
	digest, err := call.Hash(domain)
	require.NoError(t, err)
	pub, err := sig.ECRecover(digest)
	require.NoError(t, err)
	require.True(t, core.PubkeyToAddress(pub).Equal(account))
	require.Len(t, sig.LegacyBytes(), 65)
}

func TestSignedBatchedCallValidate(t *testing.T) {
	for _, tc := range []struct {
		name string
		call *SignedBatchedCall
		want string
	}{
		{"nil", nil, "invalid request: signed batched call is nil"},
		{"nil nonce", NewSignedBatchedCall(BatchedCall{}, nil, RootKeyHash(), nil, nil), "invalid request: nonce must be a uint256"},
		{"negative nonce", NewSignedBatchedCall(BatchedCall{}, big.NewInt(-1), RootKeyHash(), nil, nil), "invalid request: nonce must be a uint256"},
		{"negative deadline", NewSignedBatchedCall(BatchedCall{}, big.NewInt(0), RootKeyHash(), nil, big.NewInt(-1)), "invalid request: deadline must be a uint256"},
		{"bad call value", NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{{Value: big.NewInt(-1)}}, true), big.NewInt(0), RootKeyHash(), nil, nil), "calls[0]: invalid request: value must be a uint256"},
		{"empty batch", NewSignedBatchedCall(BatchedCall{}, big.NewInt(0), RootKeyHash(), nil, nil), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestPackNonce(t *testing.T) {
	nonce, err := PackNonce(big.NewInt(0), 0)
	require.NoError(t, err)
	require.Zero(t, nonce.Sign())

	nonce, err = PackNonce(big.NewInt(3), 9)
	require.NoError(t, err)
	nonceHex, err := encoding.Hex.EncodeBig(nonce)
	require.NoError(t, err)
	require.Equal(t, "0x30000000000000009", nonceHex)

	maxKey := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 192), big.NewInt(1))
	nonce, err = PackNonce(maxKey, ^uint64(0))
	require.NoError(t, err)
	require.Equal(t, 256, nonce.BitLen())

	for _, key := range []*big.Int{nil, big.NewInt(-1), new(big.Int).Lsh(big.NewInt(1), 192)} {
		_, err := PackNonce(key, 0)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
	}
}

func TestRequestsValidate(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	call := NewSignedBatchedCall(BatchedCall{}, big.NewInt(0), RootKeyHash(), nil, nil)

	require.Equal(t, &ExecuteSignedRequest{Account: account, SignedBatchedCall: call, WrappedSignature: []byte{0x01}}, NewExecuteSignedRequest(account, call, []byte{0x01}))
	require.Equal(t, &GetSeqRequest{Account: account, Key: big.NewInt(1)}, NewGetSeqRequest(account, big.NewInt(1)))
	require.Equal(t, &DomainSeparatorRequest{Account: account}, NewDomainSeparatorRequest(account))

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"execute nil", (*ExecuteSignedRequest)(nil).Validate(), "invalid request: request is nil"},
		{"execute nil account", NewExecuteSignedRequest(nil, call, []byte{0x01}).Validate(), "invalid request: account is nil"},
		{"execute empty signature", NewExecuteSignedRequest(account, call, nil).Validate(), "invalid request: wrapped signature is empty"},
		{"execute nil call", NewExecuteSignedRequest(account, nil, []byte{0x01}).Validate(), "invalid request: signed batched call is nil"},
		{"getSeq nil", (*GetSeqRequest)(nil).Validate(), "invalid request: request is nil"},
		{"getSeq nil account", NewGetSeqRequest(nil, big.NewInt(0)).Validate(), "invalid request: account is nil"},
		{"getSeq nil key", NewGetSeqRequest(account, nil).Validate(), "invalid request: key must be a uint192"},
		{"getSeq wide key", NewGetSeqRequest(account, new(big.Int).Lsh(big.NewInt(1), 192)).Validate(), "invalid request: key must be a uint192"},
		{"domain nil", (*DomainSeparatorRequest)(nil).Validate(), "invalid request: request is nil"},
		{"domain nil account", NewDomainSeparatorRequest(nil).Validate(), "invalid request: account is nil"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.err, bind.ErrInvalidRequest)
			require.EqualError(t, tc.err, tc.want)
		})
	}

	require.NoError(t, NewExecuteSignedRequest(account, call, []byte{0x01}).Validate())
	require.NoError(t, NewGetSeqRequest(account, big.NewInt(0)).Validate())
	require.NoError(t, NewDomainSeparatorRequest(account).Validate())
}

func TestConstantsReturnCopies(t *testing.T) {
	rootKeyHashCopy := RootKeyHash()
	rootKeyHashCopy[0] ^= 0xff
	require.NotEqual(t, rootKeyHashCopy, RootKeyHash())
}
