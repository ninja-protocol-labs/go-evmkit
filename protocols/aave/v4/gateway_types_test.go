package v4

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestGatewayRequestsValidate(t *testing.T) {
	gateway := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	zero := types.NewAddressFromBytes(nil)
	id := big.NewInt(0)
	one := big.NewInt(1)
	wide := new(big.Int).Lsh(big.NewInt(1), 256)

	require.NoError(t, NewGatewayRequest(gateway).Validate())
	require.EqualError(t, (*GatewayRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, NewGatewayRequest(nil).Validate(), "invalid request: contract is nil")

	require.NoError(t, NewIsSpokeRegisteredRequest(gateway, spoke).Validate())
	require.EqualError(t, (*IsSpokeRegisteredRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, NewIsSpokeRegisteredRequest(nil, spoke).Validate(), "invalid request: contract is nil")
	require.EqualError(t, NewIsSpokeRegisteredRequest(gateway, nil).Validate(), "invalid request: spoke is nil")

	for name, build := range map[string]func(c, s *types.Address, id, amount *big.Int) interface{ Validate() error }{
		"supplyNative": func(c, s *types.Address, id, amount *big.Int) interface{ Validate() error } {
			return NewSupplyNativeRequest(c, s, id, amount)
		},
		"supplyAsCollateralNative": func(c, s *types.Address, id, amount *big.Int) interface{ Validate() error } {
			return NewSupplyAsCollateralNativeRequest(c, s, id, amount)
		},
		"withdrawNative": func(c, s *types.Address, id, amount *big.Int) interface{ Validate() error } {
			return NewWithdrawNativeRequest(c, s, id, amount)
		},
		"borrowNative": func(c, s *types.Address, id, amount *big.Int) interface{ Validate() error } {
			return NewBorrowNativeRequest(c, s, id, amount)
		},
		"repayNative": func(c, s *types.Address, id, amount *big.Int) interface{ Validate() error } {
			return NewRepayNativeRequest(c, s, id, amount)
		},
	} {
		require.NoError(t, build(gateway, spoke, id, one).Validate(), name)
		require.NoError(t, build(gateway, spoke, id, MaxAmount()).Validate(), name)
		require.EqualError(t, build(nil, spoke, id, one).Validate(), "invalid request: contract is nil", name)
		require.EqualError(t, build(zero, spoke, id, one).Validate(), "invalid request: contract is the zero address", name)
		require.EqualError(t, build(gateway, nil, id, one).Validate(), "invalid request: spoke is nil", name)
		require.EqualError(t, build(gateway, zero, id, one).Validate(), "invalid request: spoke is the zero address", name)
		require.EqualError(t, build(gateway, spoke, nil, one).Validate(), "invalid request: reserveId is nil", name)
		require.EqualError(t, build(gateway, spoke, wide, one).Validate(), "invalid request: reserveId is out of uint256 range", name)
		require.EqualError(t, build(gateway, spoke, big.NewInt(-1), one).Validate(), "invalid request: reserveId is out of uint256 range", name)
		require.EqualError(t, build(gateway, spoke, id, nil).Validate(), "invalid request: amount is nil", name)
		require.EqualError(t, build(gateway, spoke, id, wide).Validate(), "invalid request: amount is out of uint256 range", name)
		err := build(gateway, spoke, id, big.NewInt(0)).Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorIs(t, err, ErrInvalidAmount, name)
		require.EqualError(t, err, "invalid request: invalid amount: amount is zero", name)
	}

	require.EqualError(t, (*SupplyNativeRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, (*SupplyAsCollateralNativeRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, (*WithdrawNativeRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, (*BorrowNativeRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, (*RepayNativeRequest)(nil).Validate(), "invalid request: request is nil")
}

func TestSetSelfAsUserPositionManagerWithSigRequestValidate(t *testing.T) {
	gateway := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.NewAddressFromBytes(nil)
	one := big.NewInt(1)
	sig := []byte{1}

	r := NewSetSelfAsUserPositionManagerWithSigRequest(gateway, spoke, user, true, one, big.NewInt(2), sig)
	require.Same(t, gateway, r.Contract)
	require.Same(t, spoke, r.Spoke)
	require.Same(t, user, r.OnBehalfOf)
	require.True(t, r.Approve)
	require.Same(t, one, r.Nonce)
	require.Equal(t, "2", r.Deadline.String())
	require.Equal(t, sig, r.Signature)
	require.NoError(t, r.Validate())

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"nil", (*SetSelfAsUserPositionManagerWithSigRequest)(nil).Validate(), "invalid request: request is nil"},
		{"nil contract", NewSetSelfAsUserPositionManagerWithSigRequest(nil, spoke, user, true, one, one, sig).Validate(), "invalid request: contract is nil"},
		{"zero contract", NewSetSelfAsUserPositionManagerWithSigRequest(zero, spoke, user, true, one, one, sig).Validate(), "invalid request: contract is the zero address"},
		{"nil spoke", NewSetSelfAsUserPositionManagerWithSigRequest(gateway, nil, user, true, one, one, sig).Validate(), "invalid request: spoke is nil"},
		{"zero spoke", NewSetSelfAsUserPositionManagerWithSigRequest(gateway, zero, user, true, one, one, sig).Validate(), "invalid request: spoke is the zero address"},
		{"nil onBehalfOf", NewSetSelfAsUserPositionManagerWithSigRequest(gateway, spoke, nil, true, one, one, sig).Validate(), "invalid request: onBehalfOf is nil"},
		{"zero onBehalfOf", NewSetSelfAsUserPositionManagerWithSigRequest(gateway, spoke, zero, true, one, one, sig).Validate(), "invalid request: onBehalfOf is the zero address"},
		{"nil nonce", NewSetSelfAsUserPositionManagerWithSigRequest(gateway, spoke, user, true, nil, one, sig).Validate(), "invalid request: nonce is nil"},
		{"negative nonce", NewSetSelfAsUserPositionManagerWithSigRequest(gateway, spoke, user, true, big.NewInt(-1), one, sig).Validate(), "invalid request: nonce is out of uint256 range"},
		{"nil deadline", NewSetSelfAsUserPositionManagerWithSigRequest(gateway, spoke, user, true, one, nil, sig).Validate(), "invalid request: deadline is nil"},
		{"huge deadline", NewSetSelfAsUserPositionManagerWithSigRequest(gateway, spoke, user, true, one, new(big.Int).Lsh(one, 256), sig).Validate(), "invalid request: deadline is out of uint256 range"},
		{"empty signature", NewSetSelfAsUserPositionManagerWithSigRequest(gateway, spoke, user, true, one, one, nil).Validate(), "invalid request: signature is empty"},
	} {
		require.ErrorIs(t, tc.err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, tc.err, tc.want, tc.name)
	}
}
