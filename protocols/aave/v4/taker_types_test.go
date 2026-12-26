package v4

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestTakerRequestsValidate(t *testing.T) {
	taker := types.MustNewAddressFromHex("0x6c044c0D3801499bCAbfAd458B70880bc518e9F7")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.NewAddressFromBytes(nil)
	id := big.NewInt(7)
	one := big.NewInt(1)
	wide := new(big.Int).Lsh(big.NewInt(1), 256)

	require.NoError(t, NewTakerAllowanceRequest(taker, spoke, id, user, user).Validate())
	require.EqualError(t, (*TakerAllowanceRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, NewTakerAllowanceRequest(nil, spoke, id, user, user).Validate(), "invalid request: contract is nil")
	require.EqualError(t, NewTakerAllowanceRequest(taker, zero, id, user, user).Validate(), "invalid request: spoke is the zero address")
	require.EqualError(t, NewTakerAllowanceRequest(taker, spoke, nil, user, user).Validate(), "invalid request: reserveId is nil")
	require.EqualError(t, NewTakerAllowanceRequest(taker, spoke, id, nil, user).Validate(), "invalid request: owner is nil")
	require.EqualError(t, NewTakerAllowanceRequest(taker, spoke, id, user, zero).Validate(), "invalid request: spender is the zero address")

	for name, build := range map[string]func(c, s *types.Address, id *big.Int, sp *types.Address, amount *big.Int) interface{ Validate() error }{
		"approveWithdraw": func(c, s *types.Address, id *big.Int, sp *types.Address, amount *big.Int) interface{ Validate() error } {
			return NewApproveWithdrawRequest(c, s, id, sp, amount)
		},
		"approveBorrow": func(c, s *types.Address, id *big.Int, sp *types.Address, amount *big.Int) interface{ Validate() error } {
			return NewApproveBorrowRequest(c, s, id, sp, amount)
		},
	} {
		require.NoError(t, build(taker, spoke, id, user, one).Validate(), name)
		require.NoError(t, build(taker, spoke, id, user, big.NewInt(0)).Validate(), name)
		require.NoError(t, build(taker, spoke, id, user, MaxAmount()).Validate(), name)
		require.EqualError(t, build(zero, spoke, id, user, one).Validate(), "invalid request: contract is the zero address", name)
		require.EqualError(t, build(taker, nil, id, user, one).Validate(), "invalid request: spoke is nil", name)
		require.EqualError(t, build(taker, spoke, wide, user, one).Validate(), "invalid request: reserveId is out of uint256 range", name)
		require.EqualError(t, build(taker, spoke, id, nil, one).Validate(), "invalid request: spender is nil", name)
		require.EqualError(t, build(taker, spoke, id, zero, one).Validate(), "invalid request: spender is the zero address", name)
		require.EqualError(t, build(taker, spoke, id, user, nil).Validate(), "invalid request: amount is nil", name)
		require.EqualError(t, build(taker, spoke, id, user, big.NewInt(-1)).Validate(), "invalid request: amount is out of uint256 range", name)
	}

	for name, build := range map[string]func(c, s *types.Address, id *big.Int, o *types.Address) interface{ Validate() error }{
		"renounceWithdrawAllowance": func(c, s *types.Address, id *big.Int, o *types.Address) interface{ Validate() error } {
			return NewRenounceWithdrawAllowanceRequest(c, s, id, o)
		},
		"renounceBorrowAllowance": func(c, s *types.Address, id *big.Int, o *types.Address) interface{ Validate() error } {
			return NewRenounceBorrowAllowanceRequest(c, s, id, o)
		},
	} {
		require.NoError(t, build(taker, spoke, id, user).Validate(), name)
		require.EqualError(t, build(nil, spoke, id, user).Validate(), "invalid request: contract is nil", name)
		require.EqualError(t, build(taker, zero, id, user).Validate(), "invalid request: spoke is the zero address", name)
		require.EqualError(t, build(taker, spoke, big.NewInt(-1), user).Validate(), "invalid request: reserveId is out of uint256 range", name)
		require.EqualError(t, build(taker, spoke, id, nil).Validate(), "invalid request: owner is nil", name)
		require.EqualError(t, build(taker, spoke, id, zero).Validate(), "invalid request: owner is the zero address", name)
	}

	for name, build := range map[string]func(c, s *types.Address, id, amount *big.Int, u *types.Address) interface{ Validate() error }{
		"withdrawOnBehalfOf": func(c, s *types.Address, id, amount *big.Int, u *types.Address) interface{ Validate() error } {
			return NewWithdrawOnBehalfOfRequest(c, s, id, amount, u)
		},
		"borrowOnBehalfOf": func(c, s *types.Address, id, amount *big.Int, u *types.Address) interface{ Validate() error } {
			return NewBorrowOnBehalfOfRequest(c, s, id, amount, u)
		},
	} {
		require.NoError(t, build(taker, spoke, id, one, user).Validate(), name)
		require.NoError(t, build(taker, spoke, id, MaxAmount(), user).Validate(), name)
		require.EqualError(t, build(nil, spoke, id, one, user).Validate(), "invalid request: contract is nil", name)
		require.EqualError(t, build(taker, nil, id, one, user).Validate(), "invalid request: spoke is nil", name)
		require.EqualError(t, build(taker, spoke, nil, one, user).Validate(), "invalid request: reserveId is nil", name)
		require.EqualError(t, build(taker, spoke, id, wide, user).Validate(), "invalid request: amount is out of uint256 range", name)
		require.EqualError(t, build(taker, spoke, id, one, zero).Validate(), "invalid request: onBehalfOf is the zero address", name)
		err := build(taker, spoke, id, big.NewInt(0), user).Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorIs(t, err, ErrInvalidAmount, name)
		require.EqualError(t, err, "invalid request: invalid amount: amount is zero", name)
	}

	require.EqualError(t, (*ApproveWithdrawRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, (*ApproveBorrowRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, (*RenounceWithdrawAllowanceRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, (*RenounceBorrowAllowanceRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, (*WithdrawOnBehalfOfRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, (*BorrowOnBehalfOfRequest)(nil).Validate(), "invalid request: request is nil")
}
