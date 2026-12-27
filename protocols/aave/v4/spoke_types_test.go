package v4

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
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

func TestSpokeDomainAndSetUserPositionManagersIntent(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	domain := NewSpokeDomain(big.NewInt(43114), types.MustNewAddressFromHex("0x435272CefF93a1E657E8ABfdf0A13e95900A3a56"))
	sep, err := eip712.DomainSeparator(domain)
	require.NoError(t, err)
	require.Equal(t, "0x0827743ae0ea5f18b91b4e7825e1e7b0ea9c936a1dbb0759f610f64b2c8139de", sep.String())
	require.Equal(t, "SetUserPositionManagers(address onBehalfOf,PositionManagerUpdate[] updates,uint256 nonce,uint256 deadline)PositionManagerUpdate(address positionManager,bool approve)", setUserPositionManagersTypes.EncodeType("SetUserPositionManagers"))
	require.Equal(t, "0xba01f7bf3d3674c63670ec4a78b0d56aac1ad6e8c84468920b9e61bfe0b9851a", setUserPositionManagersTypes.TypeHash("SetUserPositionManagers").String())
	require.Equal(t, "0x187dbd227227274b90655fb4011fc21dd749e8966fc040bd91e0b92609202565", setUserPositionManagersTypes.TypeHash("PositionManagerUpdate").String())

	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	gateway := types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F")
	nonce, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	deadline := big.NewInt(1_800_000_000)
	update := NewPositionManagerUpdate(gateway, true)
	require.Same(t, gateway, update.PositionManager)
	require.True(t, update.Approve)

	intent := NewSetUserPositionManagersIntent(user, []*PositionManagerUpdate{update, NewPositionManagerUpdate(spoke, false)}, nonce, deadline)
	digest, err := intent.Hash(domain)
	require.NoError(t, err)
	require.Equal(t, "0x11b268182bab45f78472c1ee11a7c43b1d65f5e61299801657c748975da6dfd8", digest.String())
	sig, err := intent.Sign(domain, key)
	require.NoError(t, err)
	require.Equal(t, "0x2614866f158a4b9d7bf7d843856bc0c78122be222a840845e0ff33d3636dcb5a3b3abda7f0122ddc469e3adfd93c1ab93fbfe7c4eb12943f262c1bcb5112481f1c", encoding.Hex.EncodePrefixed(sig.LegacyBytes()))

	empty := NewSetUserPositionManagersIntent(user, nil, nonce, deadline)
	digest, err = empty.Hash(domain)
	require.NoError(t, err)
	require.Equal(t, "0xc7867c6438ee5ad5ce0df2053aaa81506dc976213c932482a6a6325a27fea8fe", digest.String())
	sig, err = empty.Sign(domain, key)
	require.NoError(t, err)
	require.Equal(t, "0xc645b4b5e6d8a161639b2cbf3cc26252a591e4c95239cf331a6ff793e9784fe379a78daf0ce4f9b28308724f779c001dcb0c336ae4bbdc152ede12e568f8f2191b", encoding.Hex.EncodePrefixed(sig.LegacyBytes()))

	_, err = intent.Hash(nil)
	require.EqualError(t, err, "aavev4: setUserPositionManagersIntent: hash: invalid request: domain is nil")
	_, err = intent.Sign(domain, nil)
	require.ErrorContains(t, err, "aavev4: setUserPositionManagersIntent: sign: ")
	_, err = NewSetUserPositionManagersIntent(user, []*PositionManagerUpdate{nil}, nonce, deadline).Sign(domain, key)
	require.EqualError(t, err, "aavev4: setUserPositionManagersIntent: hash: invalid request: update 0 is nil")
}

func TestPackAndUnpackKeyNonce(t *testing.T) {
	n, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	require.Equal(t, "92233720368547758083", n.String())
	key, seq, err := UnpackKeyNonce(n)
	require.NoError(t, err)
	require.Equal(t, "5", key.String())
	require.Equal(t, uint64(3), seq)

	maxKey := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 192), big.NewInt(1))
	n, err = PackKeyNonce(maxKey, ^uint64(0))
	require.NoError(t, err)
	require.Zero(t, n.Cmp(MaxAmount()))
	key, seq, err = UnpackKeyNonce(n)
	require.NoError(t, err)
	require.Zero(t, key.Cmp(maxKey))
	require.Equal(t, ^uint64(0), seq)

	_, err = PackKeyNonce(nil, 0)
	require.EqualError(t, err, "aavev4: packKeyNonce: invalid request: key is nil")
	_, err = PackKeyNonce(new(big.Int).Lsh(big.NewInt(1), 192), 0)
	require.EqualError(t, err, "aavev4: packKeyNonce: invalid request: key is out of uint192 range")
	_, _, err = UnpackKeyNonce(nil)
	require.EqualError(t, err, "aavev4: unpackKeyNonce: invalid request: keyNonce is nil")
	_, _, err = UnpackKeyNonce(big.NewInt(-1))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}

func TestSpokeIntentRequestsValidate(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.NewAddressFromBytes(nil)
	one := big.NewInt(1)
	key := new(big.Int).Lsh(one, 192)

	r := NewKeyedNonceRequest(spoke, user, one)
	require.Same(t, spoke, r.Contract)
	require.Same(t, user, r.Owner)
	require.Same(t, one, r.Key)
	require.NoError(t, r.Validate())
	require.NoError(t, NewUseNonceRequest(spoke, big.NewInt(0)).Validate())
	intent := NewSetUserPositionManagersIntent(user, []*PositionManagerUpdate{NewPositionManagerUpdate(spoke, true)}, one, one)
	require.NoError(t, NewSetUserPositionManagersWithSigRequest(spoke, intent, []byte{1}).Validate())

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"nil nonces", (*KeyedNonceRequest)(nil).Validate(), "invalid request: request is nil"},
		{"nonces nil contract", NewKeyedNonceRequest(nil, user, one).Validate(), "invalid request: contract is nil"},
		{"nonces nil owner", NewKeyedNonceRequest(spoke, nil, one).Validate(), "invalid request: owner is nil"},
		{"nonces nil key", NewKeyedNonceRequest(spoke, user, nil).Validate(), "invalid request: key is nil"},
		{"nonces wide key", NewKeyedNonceRequest(spoke, user, key).Validate(), "invalid request: key is out of uint192 range"},
		{"nil useNonce", (*UseNonceRequest)(nil).Validate(), "invalid request: request is nil"},
		{"useNonce zero contract", NewUseNonceRequest(zero, one).Validate(), "invalid request: contract is the zero address"},
		{"useNonce negative key", NewUseNonceRequest(spoke, big.NewInt(-1)).Validate(), "invalid request: key is out of uint192 range"},
		{"nil intent", (*SetUserPositionManagersIntent)(nil).Validate(), "invalid request: params are nil"},
		{"zero onBehalfOf", NewSetUserPositionManagersIntent(zero, nil, one, one).Validate(), "invalid request: onBehalfOf is the zero address"},
		{"nil manager", NewSetUserPositionManagersIntent(user, []*PositionManagerUpdate{NewPositionManagerUpdate(nil, true)}, one, one).Validate(), "invalid request: update 0 positionManager is nil"},
		{"huge nonce", NewSetUserPositionManagersIntent(user, nil, new(big.Int).Lsh(one, 256), one).Validate(), "invalid request: nonce is out of uint256 range"},
		{"nil deadline", NewSetUserPositionManagersIntent(user, nil, one, nil).Validate(), "invalid request: deadline is nil"},
		{"withSig nil contract", NewSetUserPositionManagersWithSigRequest(nil, intent, []byte{1}).Validate(), "invalid request: contract is nil"},
		{"withSig nil params", NewSetUserPositionManagersWithSigRequest(spoke, nil, []byte{1}).Validate(), "invalid request: params are nil"},
		{"withSig empty signature", NewSetUserPositionManagersWithSigRequest(spoke, intent, nil).Validate(), "invalid request: signature is empty"},
	} {
		require.ErrorIs(t, tc.err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, tc.err, tc.want, tc.name)
	}
}

func TestUserPositionValidate(t *testing.T) {
	var nilPosition *UserPosition
	require.ErrorIs(t, nilPosition.Validate(), bind.ErrInvalidRequest)

	p := NewUserPosition(big.NewInt(3), big.NewInt(1), big.NewInt(-7), big.NewInt(0), 9)
	require.NoError(t, p.Validate())

	q := *p
	q.DrawnShares = nil
	require.ErrorIs(t, q.Validate(), bind.ErrInvalidRequest)

	q = *p
	q.PremiumShares = big.NewInt(-1)
	require.ErrorIs(t, q.Validate(), bind.ErrInvalidRequest)

	for _, set := range []func(q *UserPosition, v *big.Int){
		func(q *UserPosition, v *big.Int) { q.DrawnShares = v },
		func(q *UserPosition, v *big.Int) { q.PremiumShares = v },
		func(q *UserPosition, v *big.Int) { q.SuppliedShares = v },
	} {
		q = *p
		set(&q, new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 120), big.NewInt(1)))
		require.NoError(t, q.Validate())
		set(&q, new(big.Int).Lsh(big.NewInt(1), 120))
		require.ErrorIs(t, q.Validate(), bind.ErrInvalidRequest)
	}

	q = *p
	q.PremiumOffsetRay = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 199), big.NewInt(1))
	require.NoError(t, q.Validate())
	q.PremiumOffsetRay = new(big.Int).Lsh(big.NewInt(1), 199)
	require.ErrorIs(t, q.Validate(), bind.ErrInvalidRequest)
	q.PremiumOffsetRay = new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), 199))
	require.NoError(t, q.Validate())
	q.PremiumOffsetRay = new(big.Int).Sub(q.PremiumOffsetRay, big.NewInt(1))
	require.ErrorIs(t, q.Validate(), bind.ErrInvalidRequest)
	q.PremiumOffsetRay = nil
	require.ErrorIs(t, q.Validate(), bind.ErrInvalidRequest)
}
