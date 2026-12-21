package erc1363

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestRequestConstructors(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	a := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	b := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	n := big.NewInt(5)
	data := []byte{0xc0, 0xff, 0xee}

	require.Equal(t, &TransferAndCallRequest{Contract: token, To: a, Amount: n}, NewTransferAndCallRequest(token, a, n))
	require.Equal(t, &TransferAndCallWithDataRequest{Contract: token, To: a, Amount: n, Data: data}, NewTransferAndCallWithDataRequest(token, a, n, data))
	require.Equal(t, &TransferFromAndCallRequest{Contract: token, From: a, To: b, Amount: n}, NewTransferFromAndCallRequest(token, a, b, n))
	require.Equal(t, &TransferFromAndCallWithDataRequest{Contract: token, From: a, To: b, Amount: n, Data: data}, NewTransferFromAndCallWithDataRequest(token, a, b, n, data))
	require.Equal(t, &ApproveAndCallRequest{Contract: token, Spender: a, Amount: n}, NewApproveAndCallRequest(token, a, n))
	require.Equal(t, &ApproveAndCallWithDataRequest{Contract: token, Spender: a, Amount: n, Data: data}, NewApproveAndCallWithDataRequest(token, a, n, data))
}

func TestRequestValidate(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	a := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	one := big.NewInt(1)
	zero := big.NewInt(0)
	neg := big.NewInt(-1)
	data := []byte{0x01}

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"transferAndCall nil", (*TransferAndCallRequest)(nil).Validate(), "invalid request: request is nil"},
		{"transferAndCall contract", NewTransferAndCallRequest(nil, a, one).Validate(), "invalid request: contract is nil"},
		{"transferAndCall to", NewTransferAndCallRequest(token, nil, one).Validate(), "invalid request: to is nil"},
		{"transferAndCall amount nil", NewTransferAndCallRequest(token, a, nil).Validate(), "invalid request: amount is nil"},
		{"transferAndCall amount negative", NewTransferAndCallRequest(token, a, neg).Validate(), "invalid request: amount is out of uint256 range"},
		{"transferAndCall zero ok", NewTransferAndCallRequest(token, a, zero).Validate(), ""},
		{"transferAndCallWithData nil", (*TransferAndCallWithDataRequest)(nil).Validate(), "invalid request: request is nil"},
		{"transferAndCallWithData to", NewTransferAndCallWithDataRequest(token, nil, one, data).Validate(), "invalid request: to is nil"},
		{"transferAndCallWithData amount negative", NewTransferAndCallWithDataRequest(token, a, neg, data).Validate(), "invalid request: amount is out of uint256 range"},
		{"transferAndCallWithData data nil", NewTransferAndCallWithDataRequest(token, a, one, nil).Validate(), "invalid request: data is nil"},
		{"transferAndCallWithData empty data ok", NewTransferAndCallWithDataRequest(token, a, one, []byte{}).Validate(), ""},
		{"transferFromAndCall nil", (*TransferFromAndCallRequest)(nil).Validate(), "invalid request: request is nil"},
		{"transferFromAndCall contract", NewTransferFromAndCallRequest(nil, a, a, one).Validate(), "invalid request: contract is nil"},
		{"transferFromAndCall from", NewTransferFromAndCallRequest(token, nil, a, one).Validate(), "invalid request: from is nil"},
		{"transferFromAndCall to", NewTransferFromAndCallRequest(token, a, nil, one).Validate(), "invalid request: to is nil"},
		{"transferFromAndCall amount", NewTransferFromAndCallRequest(token, a, a, nil).Validate(), "invalid request: amount is nil"},
		{"transferFromAndCall ok", NewTransferFromAndCallRequest(token, a, a, one).Validate(), ""},
		{"transferFromAndCallWithData from", NewTransferFromAndCallWithDataRequest(token, nil, a, one, data).Validate(), "invalid request: from is nil"},
		{"transferFromAndCallWithData amount negative", NewTransferFromAndCallWithDataRequest(token, a, a, neg, data).Validate(), "invalid request: amount is out of uint256 range"},
		{"transferFromAndCallWithData data nil", NewTransferFromAndCallWithDataRequest(token, a, a, one, nil).Validate(), "invalid request: data is nil"},
		{"transferFromAndCallWithData ok", NewTransferFromAndCallWithDataRequest(token, a, a, one, data).Validate(), ""},
		{"approveAndCall nil", (*ApproveAndCallRequest)(nil).Validate(), "invalid request: request is nil"},
		{"approveAndCall contract", NewApproveAndCallRequest(nil, a, one).Validate(), "invalid request: contract is nil"},
		{"approveAndCall spender", NewApproveAndCallRequest(token, nil, one).Validate(), "invalid request: spender is nil"},
		{"approveAndCall amount negative", NewApproveAndCallRequest(token, a, neg).Validate(), "invalid request: amount is out of uint256 range"},
		{"approveAndCall zero ok", NewApproveAndCallRequest(token, a, zero).Validate(), ""},
		{"approveAndCallWithData spender", NewApproveAndCallWithDataRequest(token, nil, one, data).Validate(), "invalid request: spender is nil"},
		{"approveAndCallWithData amount nil", NewApproveAndCallWithDataRequest(token, a, nil, data).Validate(), "invalid request: amount is nil"},
		{"approveAndCallWithData data nil", NewApproveAndCallWithDataRequest(token, a, one, nil).Validate(), "invalid request: data is nil"},
		{"approveAndCallWithData ok", NewApproveAndCallWithDataRequest(token, a, one, data).Validate(), ""},
	} {
		if tc.want == "" {
			require.NoError(t, tc.err, tc.name)
			continue
		}
		require.ErrorIs(t, tc.err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, tc.err, tc.want, tc.name)
	}
}

func TestRequestsRejectOutOfRangeAmounts(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	to := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	top := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	over := new(big.Int).Lsh(big.NewInt(1), 256)

	for _, tc := range []struct {
		msg   string
		build func(x *big.Int) interface{ Validate() error }
	}{
		{"invalid request: amount is out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewTransferAndCallRequest(contract, to, x) }},
		{"invalid request: amount is out of uint256 range", func(x *big.Int) interface{ Validate() error } {
			return NewTransferAndCallWithDataRequest(contract, to, x, []byte{1})
		}},
		{"invalid request: amount is out of uint256 range", func(x *big.Int) interface{ Validate() error } {
			return NewTransferFromAndCallRequest(contract, contract, to, x)
		}},
		{"invalid request: amount is out of uint256 range", func(x *big.Int) interface{ Validate() error } {
			return NewTransferFromAndCallWithDataRequest(contract, contract, to, x, []byte{1})
		}},
		{"invalid request: amount is out of uint256 range", func(x *big.Int) interface{ Validate() error } { return NewApproveAndCallRequest(contract, to, x) }},
		{"invalid request: amount is out of uint256 range", func(x *big.Int) interface{ Validate() error } {
			return NewApproveAndCallWithDataRequest(contract, to, x, []byte{1})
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
