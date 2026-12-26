package v4

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestGiverRequestsValidate(t *testing.T) {
	giver := types.MustNewAddressFromHex("0x17A54b8d6D9C68e7fa1C7112AC998EA1BA51d11e")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.NewAddressFromBytes(nil)
	id := big.NewInt(7)
	one := big.NewInt(1)
	wide := new(big.Int).Lsh(big.NewInt(1), 256)

	require.NoError(t, NewPositionManagerRequest(giver).Validate())
	require.EqualError(t, (*PositionManagerRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, NewPositionManagerRequest(nil).Validate(), "invalid request: contract is nil")

	for name, build := range map[string]func(c, s *types.Address, id, amount *big.Int, u *types.Address) interface{ Validate() error }{
		"supplyOnBehalfOf": func(c, s *types.Address, id, amount *big.Int, u *types.Address) interface{ Validate() error } {
			return NewSupplyOnBehalfOfRequest(c, s, id, amount, u)
		},
		"repayOnBehalfOf": func(c, s *types.Address, id, amount *big.Int, u *types.Address) interface{ Validate() error } {
			return NewRepayOnBehalfOfRequest(c, s, id, amount, u)
		},
	} {
		require.NoError(t, build(giver, spoke, id, one, user).Validate(), name)
		require.EqualError(t, build(nil, spoke, id, one, user).Validate(), "invalid request: contract is nil", name)
		require.EqualError(t, build(zero, spoke, id, one, user).Validate(), "invalid request: contract is the zero address", name)
		require.EqualError(t, build(giver, nil, id, one, user).Validate(), "invalid request: spoke is nil", name)
		require.EqualError(t, build(giver, zero, id, one, user).Validate(), "invalid request: spoke is the zero address", name)
		require.EqualError(t, build(giver, spoke, nil, one, user).Validate(), "invalid request: reserveId is nil", name)
		require.EqualError(t, build(giver, spoke, wide, one, user).Validate(), "invalid request: reserveId is out of uint256 range", name)
		require.EqualError(t, build(giver, spoke, big.NewInt(-1), one, user).Validate(), "invalid request: reserveId is out of uint256 range", name)
		require.EqualError(t, build(giver, spoke, id, nil, user).Validate(), "invalid request: amount is nil", name)
		require.EqualError(t, build(giver, spoke, id, wide, user).Validate(), "invalid request: amount is out of uint256 range", name)
		require.EqualError(t, build(giver, spoke, id, one, nil).Validate(), "invalid request: onBehalfOf is nil", name)
		require.EqualError(t, build(giver, spoke, id, one, zero).Validate(), "invalid request: onBehalfOf is the zero address", name)
		err := build(giver, spoke, id, big.NewInt(0), user).Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorIs(t, err, ErrInvalidAmount, name)
		require.EqualError(t, err, "invalid request: invalid amount: amount is zero", name)
	}

	require.NoError(t, NewSupplyOnBehalfOfRequest(giver, spoke, id, MaxAmount(), user).Validate())
	err := NewRepayOnBehalfOfRequest(giver, spoke, id, MaxAmount(), user).Validate()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorIs(t, err, ErrRepayOnBehalfMaxUintNotAllowed)
	require.EqualError(t, err, "invalid request: repay on behalf max uint not allowed: amount is type(uint256).max")
	require.NoError(t, NewRepayOnBehalfOfRequest(giver, spoke, id, new(big.Int).Sub(MaxAmount(), one), user).Validate())

	require.EqualError(t, (*SupplyOnBehalfOfRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, (*RepayOnBehalfOfRequest)(nil).Validate(), "invalid request: request is nil")
}
