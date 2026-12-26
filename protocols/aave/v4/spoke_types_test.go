package v4

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestSpokeRequests(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	hub := types.MustNewAddressFromHex("0xCca852Bc40e560adC3b1Cc58CA5b55638ce826c9")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	id := big.NewInt(7)
	hf := big.NewInt(1_000_000_000_000_000_000)

	r := NewSpokeRequest(spoke)
	require.Equal(t, spoke, r.Contract)
	require.NoError(t, r.Validate())
	rr := NewSpokeReserveRequest(spoke, id)
	require.Equal(t, id, rr.ReserveID)
	require.NoError(t, rr.Validate())
	ur := NewSpokeUserRequest(spoke, user)
	require.Equal(t, user, ur.User)
	require.NoError(t, ur.Validate())
	urr := NewSpokeUserReserveRequest(spoke, id, user)
	require.Equal(t, id, urr.ReserveID)
	require.Equal(t, user, urr.User)
	require.NoError(t, urr.Validate())
	dr := NewGetDynamicReserveConfigRequest(spoke, id, 3)
	require.Equal(t, uint32(3), dr.DynamicConfigKey)
	require.NoError(t, dr.Validate())
	ir := NewGetReserveIDRequest(spoke, hub, big.NewInt(5))
	require.Equal(t, hub, ir.Hub)
	require.Equal(t, big.NewInt(5), ir.AssetID)
	require.NoError(t, ir.Validate())
	br := NewGetLiquidationBonusRequest(spoke, id, user, hf)
	require.Equal(t, hf, br.HealthFactor)
	require.NoError(t, br.Validate())
	pr := NewIsPositionManagerRequest(spoke, user, hub)
	require.Equal(t, hub, pr.PositionManager)
	require.NoError(t, pr.Validate())
	ar := NewIsPositionManagerActiveRequest(spoke, hub)
	require.Equal(t, hub, ar.PositionManager)
	require.NoError(t, ar.Validate())
	require.NoError(t, NewSpokeReserveRequest(spoke, new(big.Int)).Validate())

	wide := new(big.Int).Lsh(big.NewInt(1), 256)
	negative := big.NewInt(-1)
	var nilReq *SpokeRequest
	var nilReserve *SpokeReserveRequest
	var nilUser *SpokeUserRequest
	var nilUserReserve *SpokeUserReserveRequest
	var nilDynamic *GetDynamicReserveConfigRequest
	var nilID *GetReserveIDRequest
	var nilBonus *GetLiquidationBonusRequest
	var nilPM *IsPositionManagerRequest
	var nilActive *IsPositionManagerActiveRequest
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"nil request", nilReq.Validate(), "invalid request: request is nil"},
		{"nil contract", NewSpokeRequest(nil).Validate(), "invalid request: contract is nil"},
		{"reserve nil request", nilReserve.Validate(), "invalid request: request is nil"},
		{"reserve nil contract", NewSpokeReserveRequest(nil, id).Validate(), "invalid request: contract is nil"},
		{"reserve nil id", NewSpokeReserveRequest(spoke, nil).Validate(), "invalid request: reserveId is nil"},
		{"reserve negative id", NewSpokeReserveRequest(spoke, negative).Validate(), "invalid request: reserveId is out of uint256 range"},
		{"reserve wide id", NewSpokeReserveRequest(spoke, wide).Validate(), "invalid request: reserveId is out of uint256 range"},
		{"user nil request", nilUser.Validate(), "invalid request: request is nil"},
		{"user nil contract", NewSpokeUserRequest(nil, user).Validate(), "invalid request: contract is nil"},
		{"user nil user", NewSpokeUserRequest(spoke, nil).Validate(), "invalid request: user is nil"},
		{"user reserve nil request", nilUserReserve.Validate(), "invalid request: request is nil"},
		{"user reserve nil contract", NewSpokeUserReserveRequest(nil, id, user).Validate(), "invalid request: contract is nil"},
		{"user reserve nil id", NewSpokeUserReserveRequest(spoke, nil, user).Validate(), "invalid request: reserveId is nil"},
		{"user reserve negative id", NewSpokeUserReserveRequest(spoke, negative, user).Validate(), "invalid request: reserveId is out of uint256 range"},
		{"user reserve wide id", NewSpokeUserReserveRequest(spoke, wide, user).Validate(), "invalid request: reserveId is out of uint256 range"},
		{"user reserve nil user", NewSpokeUserReserveRequest(spoke, id, nil).Validate(), "invalid request: user is nil"},
		{"dynamic nil request", nilDynamic.Validate(), "invalid request: request is nil"},
		{"dynamic nil contract", NewGetDynamicReserveConfigRequest(nil, id, 0).Validate(), "invalid request: contract is nil"},
		{"dynamic nil id", NewGetDynamicReserveConfigRequest(spoke, nil, 0).Validate(), "invalid request: reserveId is nil"},
		{"dynamic wide id", NewGetDynamicReserveConfigRequest(spoke, wide, 0).Validate(), "invalid request: reserveId is out of uint256 range"},
		{"reserveId nil request", nilID.Validate(), "invalid request: request is nil"},
		{"reserveId nil contract", NewGetReserveIDRequest(nil, hub, id).Validate(), "invalid request: contract is nil"},
		{"reserveId nil hub", NewGetReserveIDRequest(spoke, nil, id).Validate(), "invalid request: hub is nil"},
		{"reserveId nil asset", NewGetReserveIDRequest(spoke, hub, nil).Validate(), "invalid request: assetId is nil"},
		{"reserveId negative asset", NewGetReserveIDRequest(spoke, hub, negative).Validate(), "invalid request: assetId is out of uint256 range"},
		{"reserveId wide asset", NewGetReserveIDRequest(spoke, hub, wide).Validate(), "invalid request: assetId is out of uint256 range"},
		{"bonus nil request", nilBonus.Validate(), "invalid request: request is nil"},
		{"bonus nil contract", NewGetLiquidationBonusRequest(nil, id, user, hf).Validate(), "invalid request: contract is nil"},
		{"bonus nil id", NewGetLiquidationBonusRequest(spoke, nil, user, hf).Validate(), "invalid request: reserveId is nil"},
		{"bonus wide id", NewGetLiquidationBonusRequest(spoke, wide, user, hf).Validate(), "invalid request: reserveId is out of uint256 range"},
		{"bonus nil user", NewGetLiquidationBonusRequest(spoke, id, nil, hf).Validate(), "invalid request: user is nil"},
		{"bonus nil health factor", NewGetLiquidationBonusRequest(spoke, id, user, nil).Validate(), "invalid request: healthFactor is nil"},
		{"bonus negative health factor", NewGetLiquidationBonusRequest(spoke, id, user, negative).Validate(), "invalid request: healthFactor is out of uint256 range"},
		{"bonus wide health factor", NewGetLiquidationBonusRequest(spoke, id, user, wide).Validate(), "invalid request: healthFactor is out of uint256 range"},
		{"pm nil request", nilPM.Validate(), "invalid request: request is nil"},
		{"pm nil contract", NewIsPositionManagerRequest(nil, user, hub).Validate(), "invalid request: contract is nil"},
		{"pm nil user", NewIsPositionManagerRequest(spoke, nil, hub).Validate(), "invalid request: user is nil"},
		{"pm nil manager", NewIsPositionManagerRequest(spoke, user, nil).Validate(), "invalid request: positionManager is nil"},
		{"active nil request", nilActive.Validate(), "invalid request: request is nil"},
		{"active nil contract", NewIsPositionManagerActiveRequest(nil, hub).Validate(), "invalid request: contract is nil"},
		{"active nil manager", NewIsPositionManagerActiveRequest(spoke, nil).Validate(), "invalid request: positionManager is nil"},
	} {
		require.EqualError(t, tc.err, tc.want, tc.name)
	}
}

func TestReserveFlags(t *testing.T) {
	for _, tc := range []struct {
		flags                                   uint8
		paused, frozen, borrowable, receiveable bool
	}{
		{0x00, false, false, false, false},
		{0x01, true, false, false, false},
		{0x02, false, true, false, false},
		{0x04, false, false, true, false},
		{0x08, false, false, false, true},
		{0x0f, true, true, true, true},
		{0xf0, false, false, false, false},
	} {
		r := NewReserve(nil, nil, 0, 18, new(big.Int), tc.flags, 0)
		require.Equal(t, tc.paused, r.Paused(), tc.flags)
		require.Equal(t, tc.frozen, r.Frozen(), tc.flags)
		require.Equal(t, tc.borrowable, r.Borrowable(), tc.flags)
		require.Equal(t, tc.receiveable, r.ReceiveSharesEnabled(), tc.flags)
	}
}

func TestSpokeWriteRequests(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	gateway := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	zero := types.NewAddressFromBytes(nil)
	id := big.NewInt(7)
	one := big.NewInt(1)
	wide := new(big.Int).Lsh(big.NewInt(1), 256)
	negative := big.NewInt(-1)

	s := NewSupplyRequest(spoke, id, one, user)
	require.Equal(t, spoke, s.Contract)
	require.Equal(t, id, s.ReserveID)
	require.Equal(t, one, s.Amount)
	require.Equal(t, user, s.OnBehalfOf)
	require.NoError(t, s.Validate())
	require.NoError(t, NewWithdrawRequest(spoke, id, MaxAmount(), user).Validate())
	require.NoError(t, NewBorrowRequest(spoke, new(big.Int), one, user).Validate())
	require.NoError(t, NewRepayRequest(spoke, id, MaxAmount(), user).Validate())
	c := NewSetUsingAsCollateralRequest(spoke, id, true, user)
	require.True(t, c.UsingAsCollateral)
	require.NoError(t, c.Validate())
	m := NewSetUserPositionManagerRequest(spoke, gateway, true)
	require.Equal(t, gateway, m.PositionManager)
	require.True(t, m.Approve)
	require.NoError(t, m.Validate())
	require.Equal(t, "115792089237316195423570985008687907853269984665640564039457584007913129639935", MaxAmount().String())

	for _, tc := range []struct {
		name     string
		validate func(contract *types.Address, reserveID, amount *big.Int, onBehalfOf *types.Address) error
	}{
		{"supply", func(c *types.Address, r, a *big.Int, o *types.Address) error {
			return NewSupplyRequest(c, r, a, o).Validate()
		}},
		{"withdraw", func(c *types.Address, r, a *big.Int, o *types.Address) error {
			return NewWithdrawRequest(c, r, a, o).Validate()
		}},
		{"borrow", func(c *types.Address, r, a *big.Int, o *types.Address) error {
			return NewBorrowRequest(c, r, a, o).Validate()
		}},
		{"repay", func(c *types.Address, r, a *big.Int, o *types.Address) error {
			return NewRepayRequest(c, r, a, o).Validate()
		}},
	} {
		for _, row := range []struct {
			err  error
			want string
		}{
			{tc.validate(nil, id, one, user), "invalid request: contract is nil"},
			{tc.validate(zero, id, one, user), "invalid request: contract is the zero address"},
			{tc.validate(spoke, nil, one, user), "invalid request: reserveId is nil"},
			{tc.validate(spoke, negative, one, user), "invalid request: reserveId is out of uint256 range"},
			{tc.validate(spoke, wide, one, user), "invalid request: reserveId is out of uint256 range"},
			{tc.validate(spoke, id, nil, user), "invalid request: amount is nil"},
			{tc.validate(spoke, id, negative, user), "invalid request: amount is out of uint256 range"},
			{tc.validate(spoke, id, wide, user), "invalid request: amount is out of uint256 range"},
			{tc.validate(spoke, id, new(big.Int), user), "invalid request: invalid amount: amount is zero"},
			{tc.validate(spoke, id, one, nil), "invalid request: onBehalfOf is nil"},
			{tc.validate(spoke, id, one, zero), "invalid request: onBehalfOf is the zero address"},
		} {
			require.EqualError(t, row.err, row.want, tc.name)
		}
	}
	require.ErrorIs(t, NewSupplyRequest(spoke, id, new(big.Int), user).Validate(), ErrInvalidAmount)

	var nilSupply *SupplyRequest
	var nilWithdraw *WithdrawRequest
	var nilBorrow *BorrowRequest
	var nilRepay *RepayRequest
	var nilCollateral *SetUsingAsCollateralRequest
	var nilManager *SetUserPositionManagerRequest
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"nil supply", nilSupply.Validate(), "invalid request: request is nil"},
		{"nil withdraw", nilWithdraw.Validate(), "invalid request: request is nil"},
		{"nil borrow", nilBorrow.Validate(), "invalid request: request is nil"},
		{"nil repay", nilRepay.Validate(), "invalid request: request is nil"},
		{"nil collateral", nilCollateral.Validate(), "invalid request: request is nil"},
		{"collateral nil contract", NewSetUsingAsCollateralRequest(nil, id, true, user).Validate(), "invalid request: contract is nil"},
		{"collateral zero contract", NewSetUsingAsCollateralRequest(zero, id, true, user).Validate(), "invalid request: contract is the zero address"},
		{"collateral nil id", NewSetUsingAsCollateralRequest(spoke, nil, true, user).Validate(), "invalid request: reserveId is nil"},
		{"collateral wide id", NewSetUsingAsCollateralRequest(spoke, wide, true, user).Validate(), "invalid request: reserveId is out of uint256 range"},
		{"collateral nil onBehalfOf", NewSetUsingAsCollateralRequest(spoke, id, false, nil).Validate(), "invalid request: onBehalfOf is nil"},
		{"collateral zero onBehalfOf", NewSetUsingAsCollateralRequest(spoke, id, false, zero).Validate(), "invalid request: onBehalfOf is the zero address"},
		{"nil manager", nilManager.Validate(), "invalid request: request is nil"},
		{"manager nil contract", NewSetUserPositionManagerRequest(nil, gateway, true).Validate(), "invalid request: contract is nil"},
		{"manager zero contract", NewSetUserPositionManagerRequest(zero, gateway, true).Validate(), "invalid request: contract is the zero address"},
		{"manager nil manager", NewSetUserPositionManagerRequest(spoke, nil, true).Validate(), "invalid request: positionManager is nil"},
		{"manager zero manager", NewSetUserPositionManagerRequest(spoke, zero, false).Validate(), "invalid request: positionManager is the zero address"},
	} {
		require.EqualError(t, tc.err, tc.want, tc.name)
	}
}
