package erc4494

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

func TestConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")
	spender := types.MustNewAddressFromHex("0x7777777777777777777777777777777777777777")

	require.Equal(t, &Permit{Spender: spender, TokenID: big.NewInt(1), Nonce: big.NewInt(2), Deadline: big.NewInt(3)}, NewPermit(spender, big.NewInt(1), big.NewInt(2), big.NewInt(3)))
	require.Equal(t, &NoncesRequest{Contract: contract, TokenID: big.NewInt(1)}, NewNoncesRequest(contract, big.NewInt(1)))
	require.Equal(t, &DomainSeparatorRequest{Contract: contract}, NewDomainSeparatorRequest(contract))
	require.Equal(t, &PermitRequest{Contract: contract, Spender: spender, TokenID: big.NewInt(1), Deadline: big.NewInt(3), Signature: []byte{9}}, NewPermitRequest(contract, spender, big.NewInt(1), big.NewInt(3), []byte{9}))
}

func TestValidate(t *testing.T) {
	addr := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")
	one := big.NewInt(1)
	neg := big.NewInt(-1)

	tests := []struct {
		name string
		req  interface{ Validate() error }
		msg  string
	}{
		{"Permit nil", (*Permit)(nil), "invalid request: permit is nil"},
		{"Permit spender", NewPermit(nil, one, one, one), "invalid request: spender is nil"},
		{"Permit token id nil", NewPermit(addr, nil, one, one), "invalid request: token id is nil or out of uint256 range"},
		{"Permit token id negative", NewPermit(addr, neg, one, one), "invalid request: token id is nil or out of uint256 range"},
		{"Permit nonce nil", NewPermit(addr, one, nil, one), "invalid request: nonce is nil or out of uint256 range"},
		{"Permit nonce negative", NewPermit(addr, one, neg, one), "invalid request: nonce is nil or out of uint256 range"},
		{"Permit deadline nil", NewPermit(addr, one, one, nil), "invalid request: deadline is nil or out of uint256 range"},
		{"Permit deadline negative", NewPermit(addr, one, one, neg), "invalid request: deadline is nil or out of uint256 range"},
		{"NoncesRequest nil", (*NoncesRequest)(nil), "invalid request: request is nil"},
		{"NoncesRequest contract", NewNoncesRequest(nil, one), "invalid request: contract is nil"},
		{"NoncesRequest token id nil", NewNoncesRequest(addr, nil), "invalid request: token id is nil or out of uint256 range"},
		{"NoncesRequest token id negative", NewNoncesRequest(addr, neg), "invalid request: token id is nil or out of uint256 range"},
		{"DomainSeparatorRequest nil", (*DomainSeparatorRequest)(nil), "invalid request: request is nil"},
		{"DomainSeparatorRequest contract", NewDomainSeparatorRequest(nil), "invalid request: contract is nil"},
		{"PermitRequest nil", (*PermitRequest)(nil), "invalid request: request is nil"},
		{"PermitRequest contract", NewPermitRequest(nil, addr, one, one, []byte{1}), "invalid request: contract is nil"},
		{"PermitRequest spender", NewPermitRequest(addr, nil, one, one, []byte{1}), "invalid request: spender is nil"},
		{"PermitRequest token id nil", NewPermitRequest(addr, addr, nil, one, []byte{1}), "invalid request: token id is nil or out of uint256 range"},
		{"PermitRequest token id negative", NewPermitRequest(addr, addr, neg, one, []byte{1}), "invalid request: token id is nil or out of uint256 range"},
		{"PermitRequest deadline nil", NewPermitRequest(addr, addr, one, nil, []byte{1}), "invalid request: deadline is nil or out of uint256 range"},
		{"PermitRequest deadline negative", NewPermitRequest(addr, addr, one, neg, []byte{1}), "invalid request: deadline is nil or out of uint256 range"},
		{"PermitRequest signature nil", NewPermitRequest(addr, addr, one, one, nil), "invalid request: signature is empty"},
		{"PermitRequest signature empty", NewPermitRequest(addr, addr, one, one, []byte{}), "invalid request: signature is empty"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.msg)
		})
	}

	for _, ok := range []interface{ Validate() error }{
		NewPermit(addr, big.NewInt(0), big.NewInt(0), big.NewInt(0)),
		NewNoncesRequest(addr, big.NewInt(0)),
		NewDomainSeparatorRequest(addr),
		NewPermitRequest(addr, types.ZeroAddress(), big.NewInt(0), big.NewInt(0), []byte{1}),
	} {
		require.NoError(t, ok.Validate())
	}
}

func TestHashAndSign(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	owner := core.PubkeyToAddress(key.PublicKey())
	token := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")
	spender := types.MustNewAddressFromHex("0x7777777777777777777777777777777777777777")
	domain := eip712.NewDomain("evmkit test ERC4494", DefaultVersion, big.NewInt(11155111), token, nil)
	permit := NewPermit(spender, big.NewInt(42), big.NewInt(3), big.NewInt(1767225600))

	digest, err := permit.Hash(domain)
	require.NoError(t, err)
	sig, err := permit.Sign(domain, key)
	require.NoError(t, err)
	pub, err := sig.ECRecover(digest)
	require.NoError(t, err)
	require.True(t, core.PubkeyToAddress(pub).Equal(owner))
	require.True(t, sig.IsLowS())

	for _, changed := range []*Permit{
		NewPermit(owner, big.NewInt(42), big.NewInt(3), big.NewInt(1767225600)),
		NewPermit(spender, big.NewInt(43), big.NewInt(3), big.NewInt(1767225600)),
		NewPermit(spender, big.NewInt(42), big.NewInt(4), big.NewInt(1767225600)),
		NewPermit(spender, big.NewInt(42), big.NewInt(3), big.NewInt(1767225601)),
	} {
		other, err := changed.Hash(domain)
		require.NoError(t, err)
		require.False(t, other.Equal(digest))
	}
	otherChain, err := permit.Hash(eip712.NewDomain("evmkit test ERC4494", DefaultVersion, big.NewInt(1), token, nil))
	require.NoError(t, err)
	require.False(t, otherChain.Equal(digest))

	digest, err = NewPermit(nil, big.NewInt(1), big.NewInt(0), big.NewInt(0)).Hash(domain)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc4494: hash: invalid request: spender is nil")
	require.Nil(t, digest)
	sig, err = NewPermit(spender, nil, big.NewInt(0), big.NewInt(0)).Sign(domain, key)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, sig)
	digest, err = permit.Hash(nil)
	require.ErrorContains(t, err, "erc4494: hash: ")
	require.Nil(t, digest)
}

func TestRequestsRejectOutOfRangeAmounts(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	one := big.NewInt(1)
	top := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	over := new(big.Int).Lsh(big.NewInt(1), 256)

	for _, tc := range []struct {
		msg   string
		build func(x *big.Int) interface{ Validate() error }
	}{
		{"invalid request: token id is nil or out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewPermit(to, x, one, one) }},
		{"invalid request: nonce is nil or out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewPermit(to, one, x, one) }},
		{"invalid request: deadline is nil or out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewPermit(to, one, one, x) }},
		{"invalid request: token id is nil or out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewNoncesRequest(contract, x) }},
		{"invalid request: token id is nil or out of uint256 range", func(x *big.Int) interface{ Validate() error } {
			return NewPermitRequest(contract, to, x, one, []byte{1})
		}},
		{"invalid request: deadline is nil or out of uint256 range", func(x *big.Int) interface{ Validate() error } {
			return NewPermitRequest(contract, to, one, x, []byte{1})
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
