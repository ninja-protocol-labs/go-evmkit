package erc2771

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

func TestConstructors(t *testing.T) {
	from := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	to := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	forwarder := types.MustNewAddressFromHex("0x5555555555555555555555555555555555555555")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	request := NewForwardRequest(from, to, big.NewInt(1), big.NewInt(2), big.NewInt(3), 4, []byte{5})
	sig, err := request.Sign(eip712.NewDomain("f", "1", big.NewInt(1), forwarder, nil), key)
	require.NoError(t, err)
	signed := NewForwardRequestData(request, sig)

	require.Equal(t, &ForwardRequest{From: from, To: to, Value: big.NewInt(1), Gas: big.NewInt(2), Nonce: big.NewInt(3), Deadline: 4, Data: []byte{5}}, request)
	require.Equal(t, &ForwardRequestData{Request: request, Signature: sig}, signed)
	require.Equal(t, &ContractRequest{Contract: to}, NewContractRequest(to))
	require.Equal(t, &IsTrustedForwarderRequest{Contract: to, Forwarder: forwarder}, NewIsTrustedForwarderRequest(to, forwarder))
	require.Equal(t, &NoncesRequest{Contract: forwarder, Owner: from}, NewNoncesRequest(forwarder, from))
	require.Equal(t, &VerifyRequest{Contract: forwarder, Request: signed}, NewVerifyRequest(forwarder, signed))
	require.Equal(t, &ExecuteRequest{Contract: forwarder, Request: signed}, NewExecuteRequest(forwarder, signed))
	require.Equal(t, &ExecuteBatchRequest{Contract: forwarder, Requests: []ForwardRequestData{*signed}, RefundReceiver: from}, NewExecuteBatchRequest(forwarder, []ForwardRequestData{*signed}, from))
	require.Equal(t, &ExecutedForwardRequestEvent{Contract: forwarder, Signer: from, Nonce: big.NewInt(3), Success: true}, NewExecutedForwardRequestEvent(forwarder, from, big.NewInt(3), true))
	require.Equal(t, &InvalidSignerError{Signer: to, From: from}, NewInvalidSignerError(to, from))
	require.Equal(t, &MismatchedValueError{RequestedValue: big.NewInt(1), MsgValue: big.NewInt(2)}, NewMismatchedValueError(big.NewInt(1), big.NewInt(2)))
	require.Equal(t, &ExpiredRequestError{Deadline: 9}, NewExpiredRequestError(9))
	require.Equal(t, &UntrustfulTargetError{Target: to, Forwarder: forwarder}, NewUntrustfulTargetError(to, forwarder))
}

func TestTypedErrors(t *testing.T) {
	a := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	b := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")

	for _, tc := range []struct {
		err  error
		want error
		msg  string
	}{
		{NewInvalidSignerError(a, b), ErrInvalidSigner, "invalid signer: recovered 0x3333333333333333333333333333333333333333, request from 0x4444444444444444444444444444444444444444"},
		{NewMismatchedValueError(big.NewInt(10), big.NewInt(0)), ErrMismatchedValue, "mismatched value: requested 10, sent 0"},
		{NewExpiredRequestError(MaxDeadline), ErrExpiredRequest, "expired request: deadline 281474976710655"},
		{NewUntrustfulTargetError(a, b), ErrUntrustfulTarget, "untrustful target: 0x3333333333333333333333333333333333333333 does not trust forwarder 0x4444444444444444444444444444444444444444"},
	} {
		require.ErrorIs(t, tc.err, tc.want)
		require.EqualError(t, tc.err, tc.msg)
		require.Equal(t, tc.want, errors.Unwrap(tc.err))
		for _, other := range []error{ErrNoRefundReceiver, ErrFailedCall, ErrInsufficientBalance, ErrUnknown} {
			require.NotErrorIs(t, tc.err, other)
		}
	}
}

func TestForwardRequestValidate(t *testing.T) {
	addr := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")

	tests := []struct {
		name string
		req  *ForwardRequest
		msg  string
	}{
		{"nil", nil, "invalid request: forward request is nil"},
		{"from", NewForwardRequest(nil, addr, big.NewInt(0), big.NewInt(0), big.NewInt(0), 0, nil), "invalid request: from is nil"},
		{"to", NewForwardRequest(addr, nil, big.NewInt(0), big.NewInt(0), big.NewInt(0), 0, nil), "invalid request: to is nil"},
		{"value nil", NewForwardRequest(addr, addr, nil, big.NewInt(0), big.NewInt(0), 0, nil), "invalid request: value is nil or out of uint256 range"},
		{"value negative", NewForwardRequest(addr, addr, big.NewInt(-1), big.NewInt(0), big.NewInt(0), 0, nil), "invalid request: value is nil or out of uint256 range"},
		{"gas nil", NewForwardRequest(addr, addr, big.NewInt(0), nil, big.NewInt(0), 0, nil), "invalid request: gas is nil or out of uint256 range"},
		{"gas negative", NewForwardRequest(addr, addr, big.NewInt(0), big.NewInt(-1), big.NewInt(0), 0, nil), "invalid request: gas is nil or out of uint256 range"},
		{"nonce nil", NewForwardRequest(addr, addr, big.NewInt(0), big.NewInt(0), nil, 0, nil), "invalid request: nonce is nil or out of uint256 range"},
		{"nonce negative", NewForwardRequest(addr, addr, big.NewInt(0), big.NewInt(0), big.NewInt(-1), 0, nil), "invalid request: nonce is nil or out of uint256 range"},
		{"deadline", NewForwardRequest(addr, addr, big.NewInt(0), big.NewInt(0), big.NewInt(0), MaxDeadline+1, nil), "invalid request: deadline 281474976710656 exceeds uint48"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.msg)
		})
	}

	require.NoError(t, NewForwardRequest(addr, addr, big.NewInt(0), big.NewInt(0), big.NewInt(0), MaxDeadline, nil).Validate())
	require.Equal(t, uint64(281474976710655), MaxDeadline)
}

func TestHashAndSignRejectInvalidRequest(t *testing.T) {
	addr := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	domain := eip712.NewDomain("f", "1", big.NewInt(1), addr, nil)
	bad := NewForwardRequest(addr, nil, big.NewInt(0), big.NewInt(0), big.NewInt(0), 0, nil)

	digest, err := bad.Hash(domain)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc2771: hash: invalid request: to is nil")
	require.Nil(t, digest)
	sig, err := bad.Sign(domain, key)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, sig)

	digest, err = NewForwardRequest(addr, addr, big.NewInt(0), big.NewInt(0), big.NewInt(0), 0, nil).Hash(nil)
	require.ErrorContains(t, err, "erc2771: hash: ")
	require.Nil(t, digest)
}

func TestSignatureRecoversToFrom(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	from := core.PubkeyToAddress(key.PublicKey())
	to := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	domain := eip712.NewDomain("evmkit forwarder", "1", big.NewInt(11155111), to, nil)
	request := NewForwardRequest(from, to, big.NewInt(1), big.NewInt(50000), big.NewInt(7), 1767225600, []byte("hello"))

	sig, err := request.Sign(domain, key)
	require.NoError(t, err)
	digest, err := request.Hash(domain)
	require.NoError(t, err)
	pub, err := sig.ECRecover(digest)
	require.NoError(t, err)
	require.True(t, core.PubkeyToAddress(pub).Equal(from))
	require.True(t, sig.IsLowS())

	for _, changed := range []*ForwardRequest{
		NewForwardRequest(from, to, big.NewInt(2), big.NewInt(50000), big.NewInt(7), 1767225600, []byte("hello")),
		NewForwardRequest(from, to, big.NewInt(1), big.NewInt(50001), big.NewInt(7), 1767225600, []byte("hello")),
		NewForwardRequest(from, to, big.NewInt(1), big.NewInt(50000), big.NewInt(8), 1767225600, []byte("hello")),
		NewForwardRequest(from, to, big.NewInt(1), big.NewInt(50000), big.NewInt(7), 1767225601, []byte("hello")),
		NewForwardRequest(from, to, big.NewInt(1), big.NewInt(50000), big.NewInt(7), 1767225600, []byte("hellp")),
		NewForwardRequest(from, from, big.NewInt(1), big.NewInt(50000), big.NewInt(7), 1767225600, []byte("hello")),
		NewForwardRequest(to, to, big.NewInt(1), big.NewInt(50000), big.NewInt(7), 1767225600, []byte("hello")),
	} {
		other, err := changed.Hash(domain)
		require.NoError(t, err)
		require.False(t, other.Equal(digest))
	}
	otherDomain, err := request.Hash(eip712.NewDomain("evmkit forwarder", "1", big.NewInt(1), to, nil))
	require.NoError(t, err)
	require.False(t, otherDomain.Equal(digest))
}

func TestRequestsValidate(t *testing.T) {
	addr := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	request := NewForwardRequest(addr, addr, big.NewInt(0), big.NewInt(0), big.NewInt(0), 0, nil)
	sig, err := request.Sign(eip712.NewDomain("f", "1", big.NewInt(1), addr, nil), key)
	require.NoError(t, err)
	signed := NewForwardRequestData(request, sig)

	tests := []struct {
		name string
		req  interface{ Validate() error }
		msg  string
	}{
		{"ForwardRequestData nil", (*ForwardRequestData)(nil), "invalid request: forward request data is nil"},
		{"ForwardRequestData request", NewForwardRequestData(nil, sig), "invalid request: forward request is nil"},
		{"ForwardRequestData signature nil", NewForwardRequestData(request, nil), "invalid request: signature is nil or empty"},
		{"ForwardRequestData signature empty", NewForwardRequestData(request, &types.Signature{}), "invalid request: signature is nil or empty"},
		{"ContractRequest nil", (*ContractRequest)(nil), "invalid request: request is nil"},
		{"ContractRequest contract", NewContractRequest(nil), "invalid request: contract is nil"},
		{"IsTrustedForwarderRequest nil", (*IsTrustedForwarderRequest)(nil), "invalid request: request is nil"},
		{"IsTrustedForwarderRequest contract", NewIsTrustedForwarderRequest(nil, addr), "invalid request: contract is nil"},
		{"IsTrustedForwarderRequest forwarder", NewIsTrustedForwarderRequest(addr, nil), "invalid request: forwarder is nil"},
		{"NoncesRequest nil", (*NoncesRequest)(nil), "invalid request: request is nil"},
		{"NoncesRequest contract", NewNoncesRequest(nil, addr), "invalid request: contract is nil"},
		{"NoncesRequest owner", NewNoncesRequest(addr, nil), "invalid request: owner is nil"},
		{"VerifyRequest nil", (*VerifyRequest)(nil), "invalid request: request is nil"},
		{"VerifyRequest contract", NewVerifyRequest(nil, signed), "invalid request: contract is nil"},
		{"VerifyRequest request", NewVerifyRequest(addr, nil), "invalid request: forward request data is nil"},
		{"ExecuteRequest nil", (*ExecuteRequest)(nil), "invalid request: request is nil"},
		{"ExecuteRequest contract", NewExecuteRequest(nil, signed), "invalid request: contract is nil"},
		{"ExecuteRequest signature", NewExecuteRequest(addr, NewForwardRequestData(request, nil)), "invalid request: signature is nil or empty"},
		{"ExecuteBatchRequest nil", (*ExecuteBatchRequest)(nil), "invalid request: request is nil"},
		{"ExecuteBatchRequest contract", NewExecuteBatchRequest(nil, nil, nil), "invalid request: contract is nil"},
		{"ExecuteBatchRequest element", NewExecuteBatchRequest(addr, []ForwardRequestData{*signed, {}}, nil), "requests[1]: invalid request: forward request is nil"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.msg)
		})
	}

	for _, ok := range []interface{ Validate() error }{
		signed,
		NewContractRequest(addr),
		NewIsTrustedForwarderRequest(addr, addr),
		NewNoncesRequest(addr, addr),
		NewVerifyRequest(addr, signed),
		NewExecuteRequest(addr, signed),
		NewExecuteBatchRequest(addr, nil, nil),
		NewExecuteBatchRequest(addr, []ForwardRequestData{*signed, *signed}, addr),
	} {
		require.NoError(t, ok.Validate())
	}
}

func TestExecuteBatchTotalValue(t *testing.T) {
	addr := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")

	require.Zero(t, NewExecuteBatchRequest(addr, nil, nil).TotalValue().Sign())
	batch := NewExecuteBatchRequest(addr, []ForwardRequestData{
		*NewForwardRequestData(NewForwardRequest(addr, addr, big.NewInt(3), big.NewInt(0), big.NewInt(0), 0, nil), nil),
		*NewForwardRequestData(NewForwardRequest(addr, addr, big.NewInt(0), big.NewInt(0), big.NewInt(1), 0, nil), nil),
		*NewForwardRequestData(NewForwardRequest(addr, addr, new(big.Int).Lsh(big.NewInt(1), 200), big.NewInt(0), big.NewInt(2), 0, nil), nil),
	}, nil)
	want := new(big.Int).Add(new(big.Int).Lsh(big.NewInt(1), 200), big.NewInt(3))
	require.Zero(t, want.Cmp(batch.TotalValue()))
	require.Equal(t, int64(3), batch.Requests[0].Request.Value.Int64())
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
		{"invalid request: value is nil or out of uint256 range", func(x *big.Int) interface{ Validate() error } {
			return NewForwardRequest(contract, to, x, one, one, 1, nil)
		}},
		{"invalid request: gas is nil or out of uint256 range", func(x *big.Int) interface{ Validate() error } {
			return NewForwardRequest(contract, to, one, x, one, 1, nil)
		}},
		{"invalid request: nonce is nil or out of uint256 range", func(x *big.Int) interface{ Validate() error } {
			return NewForwardRequest(contract, to, one, one, x, 1, nil)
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
