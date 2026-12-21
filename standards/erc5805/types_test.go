package erc5805

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

func TestConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	a := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	b := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	n := big.NewInt(5)
	m := big.NewInt(6)
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sig, err := NewDelegation(a, n, m).Sign(eip712.NewDomain("x", DefaultVersion, big.NewInt(1), contract, nil), key)
	require.NoError(t, err)

	require.Equal(t, &Delegation{Delegatee: a, Nonce: n, Expiry: m}, NewDelegation(a, n, m))
	require.Equal(t, &GetVotesRequest{Contract: contract, Account: a}, NewGetVotesRequest(contract, a))
	require.Equal(t, &GetPastVotesRequest{Contract: contract, Account: a, Timepoint: n}, NewGetPastVotesRequest(contract, a, n))
	require.Equal(t, &GetPastTotalSupplyRequest{Contract: contract, Timepoint: n}, NewGetPastTotalSupplyRequest(contract, n))
	require.Equal(t, &DelegatesRequest{Contract: contract, Account: a}, NewDelegatesRequest(contract, a))
	require.Equal(t, &NoncesRequest{Contract: contract, Owner: a}, NewNoncesRequest(contract, a))
	require.Equal(t, &DelegateRequest{Contract: contract, Delegatee: a}, NewDelegateRequest(contract, a))
	require.Equal(t, &DelegateBySigRequest{Contract: contract, Delegatee: a, Nonce: n, Expiry: m, Signature: sig}, NewDelegateBySigRequest(contract, a, n, m, sig))
	require.Equal(t, &DelegateChangedEvent{Contract: contract, Delegator: a, FromDelegate: b, ToDelegate: a}, NewDelegateChangedEvent(contract, a, b, a))
	require.Equal(t, &DelegateVotesChangedEvent{Contract: contract, Delegate: a, PreviousBalance: n, NewBalance: m}, NewDelegateVotesChangedEvent(contract, a, n, m))
}

func TestRequestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	a := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	zeroAddr := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	zero := big.NewInt(0)
	one := big.NewInt(1)
	neg := big.NewInt(-1)
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sig, err := NewDelegation(a, zero, one).Sign(eip712.NewDomain("x", DefaultVersion, big.NewInt(1), contract, nil), key)
	require.NoError(t, err)

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"getVotes nil", (*GetVotesRequest)(nil).Validate(), "invalid request: request is nil"},
		{"getVotes contract", NewGetVotesRequest(nil, a).Validate(), "invalid request: contract is nil"},
		{"getVotes account", NewGetVotesRequest(contract, nil).Validate(), "invalid request: account is nil"},
		{"getVotes zero account ok", NewGetVotesRequest(contract, zeroAddr).Validate(), ""},
		{"getPastVotes nil", (*GetPastVotesRequest)(nil).Validate(), "invalid request: request is nil"},
		{"getPastVotes contract", NewGetPastVotesRequest(nil, a, one).Validate(), "invalid request: contract is nil"},
		{"getPastVotes account", NewGetPastVotesRequest(contract, nil, one).Validate(), "invalid request: account is nil"},
		{"getPastVotes timepoint nil", NewGetPastVotesRequest(contract, a, nil).Validate(), "invalid request: timepoint is nil"},
		{"getPastVotes timepoint negative", NewGetPastVotesRequest(contract, a, neg).Validate(), "invalid request: timepoint is out of uint256 range"},
		{"getPastVotes timepoint zero ok", NewGetPastVotesRequest(contract, a, zero).Validate(), ""},
		{"getPastTotalSupply nil", (*GetPastTotalSupplyRequest)(nil).Validate(), "invalid request: request is nil"},
		{"getPastTotalSupply contract", NewGetPastTotalSupplyRequest(nil, one).Validate(), "invalid request: contract is nil"},
		{"getPastTotalSupply timepoint nil", NewGetPastTotalSupplyRequest(contract, nil).Validate(), "invalid request: timepoint is nil"},
		{"getPastTotalSupply timepoint negative", NewGetPastTotalSupplyRequest(contract, neg).Validate(), "invalid request: timepoint is out of uint256 range"},
		{"getPastTotalSupply ok", NewGetPastTotalSupplyRequest(contract, one).Validate(), ""},
		{"delegates nil", (*DelegatesRequest)(nil).Validate(), "invalid request: request is nil"},
		{"delegates contract", NewDelegatesRequest(nil, a).Validate(), "invalid request: contract is nil"},
		{"delegates account", NewDelegatesRequest(contract, nil).Validate(), "invalid request: account is nil"},
		{"delegates ok", NewDelegatesRequest(contract, a).Validate(), ""},
		{"nonces nil", (*NoncesRequest)(nil).Validate(), "invalid request: request is nil"},
		{"nonces contract", NewNoncesRequest(nil, a).Validate(), "invalid request: contract is nil"},
		{"nonces owner", NewNoncesRequest(contract, nil).Validate(), "invalid request: owner is nil"},
		{"nonces ok", NewNoncesRequest(contract, a).Validate(), ""},
		{"delegate nil", (*DelegateRequest)(nil).Validate(), "invalid request: request is nil"},
		{"delegate contract", NewDelegateRequest(nil, a).Validate(), "invalid request: contract is nil"},
		{"delegate delegatee", NewDelegateRequest(contract, nil).Validate(), "invalid request: delegatee is nil"},
		{"delegate to zero address ok", NewDelegateRequest(contract, zeroAddr).Validate(), ""},
		{"delegateBySig nil", (*DelegateBySigRequest)(nil).Validate(), "invalid request: request is nil"},
		{"delegateBySig empty", (&DelegateBySigRequest{}).Validate(), "invalid request: contract is nil"},
		{"delegateBySig delegatee", NewDelegateBySigRequest(contract, nil, zero, one, sig).Validate(), "invalid request: delegatee is nil"},
		{"delegateBySig nonce nil", NewDelegateBySigRequest(contract, a, nil, one, sig).Validate(), "invalid request: nonce is nil"},
		{"delegateBySig nonce negative", NewDelegateBySigRequest(contract, a, neg, one, sig).Validate(), "invalid request: nonce is out of uint256 range"},
		{"delegateBySig expiry nil", NewDelegateBySigRequest(contract, a, zero, nil, sig).Validate(), "invalid request: expiry is nil"},
		{"delegateBySig expiry negative", NewDelegateBySigRequest(contract, a, zero, neg, sig).Validate(), "invalid request: expiry is out of uint256 range"},
		{"delegateBySig signature", NewDelegateBySigRequest(contract, a, zero, one, nil).Validate(), "invalid request: signature is nil or empty"},
		{"delegateBySig empty signature", NewDelegateBySigRequest(contract, a, zero, one, &types.Signature{}).Validate(), "invalid request: signature is nil or empty"},
		{"delegateBySig expired still valid client-side", NewDelegateBySigRequest(contract, a, zero, zero, sig).Validate(), ""},
		{"delegateBySig ok", NewDelegateBySigRequest(contract, a, zero, one, sig).Validate(), ""},
	} {
		if tc.want == "" {
			require.NoError(t, tc.err, tc.name)
			continue
		}
		require.ErrorIs(t, tc.err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, tc.err, tc.want, tc.name)
	}
}

func TestNilDelegationHashAndSignReturnInvalidRequest(t *testing.T) {
	key, err := types.GeneratePrivateKey()
	require.NoError(t, err)
	contract := types.MustNewAddressFromHex("0xbc4ca0eda7647a8ab7c2061c2e118a18a936f13d")
	domain := eip712.NewDomain("evmkit votes", DefaultVersion, big.NewInt(1), contract, nil)
	var d *Delegation

	h, err := d.Hash(domain)
	require.Nil(t, h)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc5805: hash: invalid request: delegation is nil")

	sig, err := d.Sign(domain, key)
	require.Nil(t, sig)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc5805: hash: invalid request: delegation is nil")
}

func TestRequestsRejectOutOfRangeAmounts(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	one := big.NewInt(1)
	top := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	over := new(big.Int).Lsh(big.NewInt(1), 256)
	sig, err := types.NewSignatureFromRSV(one, one, 0)
	require.NoError(t, err)

	for _, tc := range []struct {
		msg   string
		build func(x *big.Int) interface{ Validate() error }
	}{
		{"invalid request: timepoint is out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewGetPastVotesRequest(contract, to, x) }},
		{"invalid request: timepoint is out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewGetPastTotalSupplyRequest(contract, x) }},
		{"invalid request: nonce is out of uint256 range", func(x *big.Int) interface{ Validate() error } {
			return NewDelegateBySigRequest(contract, to, x, one, sig)
		}},
		{"invalid request: expiry is out of uint256 range", func(x *big.Int) interface{ Validate() error } {
			return NewDelegateBySigRequest(contract, to, one, x, sig)
		}},
	} {
		for _, x := range []*big.Int{big.NewInt(-1), over} {
			r := tc.build(x)
			err := r.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest, "%T %s", r, x)
			require.EqualError(t, err, tc.msg, "%T %s", r, x)
		}
		require.NoError(t, tc.build(top).Validate(), tc.msg)
	}
}
