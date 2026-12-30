package morpho

import (
	"math/big"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestBlueAuthorizationHashAndSign(t *testing.T) {
	blue := types.MustNewAddressFromHex("0xBBBBBbbBBb9cC5e90e3b3Af64bdAF62C37EEFFCb")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	authorizer := core.PubkeyToAddress(key.PublicKey())
	authorized := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	authorization := NewAuthorization(authorizer, authorized, true, big.NewInt(4), big.NewInt(1_900_000_000))

	domainFields, err := abi.Pack(abi.NewTypes(abi.Bytes32, abi.Uint256, abi.Address), core.Keccak256([]byte("EIP712Domain(uint256 chainId,address verifyingContract)")).Bytes(), big.NewInt(8453), blue)
	require.NoError(t, err)
	structFields, err := abi.Pack(abi.NewTypes(abi.Bytes32, abi.Address, abi.Address, abi.Bool, abi.Uint256, abi.Uint256), core.Keccak256([]byte("Authorization(address authorizer,address authorized,bool isAuthorized,uint256 nonce,uint256 deadline)")).Bytes(), authorizer, authorized, true, big.NewInt(4), big.NewInt(1_900_000_000))
	require.NoError(t, err)
	digest := core.Keccak256(slices.Concat([]byte{0x19, 0x01}, core.Keccak256(domainFields).Bytes(), core.Keccak256(structFields).Bytes()))

	got, err := authorization.Hash(big.NewInt(8453), blue)
	require.NoError(t, err)
	require.True(t, got.Equal(digest))
	other, err := authorization.Hash(big.NewInt(1), blue)
	require.NoError(t, err)
	require.False(t, other.Equal(digest))

	sig, err := authorization.Sign(big.NewInt(8453), blue, key)
	require.NoError(t, err)
	pub, err := sig.ECRecover(digest)
	require.NoError(t, err)
	require.True(t, core.PubkeyToAddress(pub).Equal(authorizer))
	require.Contains(t, []byte{27, 28}, sig.LegacyVByte())

	_, err = authorization.Sign(big.NewInt(8453), blue, nil)
	require.ErrorIs(t, err, core.ErrSignerUnset)
	_, err = authorization.Hash(nil, blue)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = NewAuthorization(nil, authorized, true, big.NewInt(0), big.NewInt(0)).Hash(big.NewInt(1), blue)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}

func TestBlueRequestsValidate(t *testing.T) {
	blue := types.MustNewAddressFromHex("0xBBBBBbbBBb9cC5e90e3b3Af64bdAF62C37EEFFCb")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.NewAddressFromBytes(nil)
	id := types.MustNewHashFromHex("0x8793cf302b8ffd655ab97bd1c695dbd967807e8367a65cb2f4edaf1380ba1bda")
	one := big.NewInt(1)
	none := big.NewInt(0)
	tooBig := new(big.Int).Lsh(one, 256)
	params := NewMarketParams(user, user, user, zero, big.NewInt(860_000_000_000_000_000))
	market := NewMarket(one, one, one, one, one, none)
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sig, err := NewAuthorization(user, user, true, none, none).Sign(big.NewInt(1), blue, key)
	require.NoError(t, err)

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"params ok with a zero irm", params.Validate(), ""},
		{"params nil", (*MarketParams)(nil).Validate(), "invalid request: market params is nil"},
		{"params nil address", NewMarketParams(user, nil, user, user, one).Validate(), "invalid request: market params has a nil address"},
		{"params nil lltv", NewMarketParams(user, user, user, user, nil).Validate(), "invalid request: lltv <nil> is nil or not a uint256"},
		{"market ok", market.Validate(), ""},
		{"market nil", (*Market)(nil).Validate(), "invalid request: market is nil"},
		{"market too wide", NewMarket(one, one, new(big.Int).Lsh(one, 128), one, one, one).Validate(), "invalid request: market field 340282366920938463463374607431768211456 is nil or not a uint128"},
		{"blue ok", NewBlueRequest(blue).Validate(), ""},
		{"blue nil", (*BlueRequest)(nil).Validate(), "invalid request: request is nil"},
		{"blue nil contract", NewBlueRequest(nil).Validate(), "invalid request: contract is nil"},
		{"id ok", NewBlueIDRequest(blue, id).Validate(), ""},
		{"id nil", NewBlueIDRequest(blue, nil).Validate(), "invalid request: id is nil"},
		{"position ok", NewBluePositionRequest(blue, id, user).Validate(), ""},
		{"position nil user", NewBluePositionRequest(blue, id, nil).Validate(), "invalid request: user is nil"},
		{"position nil id", NewBluePositionRequest(blue, nil, user).Validate(), "invalid request: id is nil"},
		{"account ok", NewBlueAccountRequest(blue, zero).Validate(), ""},
		{"account nil", NewBlueAccountRequest(blue, nil).Validate(), "invalid request: account is nil"},
		{"lltv ok", NewBlueLltvRequest(blue, one).Validate(), ""},
		{"lltv negative", NewBlueLltvRequest(blue, big.NewInt(-1)).Validate(), "invalid request: lltv -1 is nil or not a uint256"},
		{"isAuthorized ok", NewBlueIsAuthorizedRequest(blue, user, user).Validate(), ""},
		{"isAuthorized nil", NewBlueIsAuthorizedRequest(blue, user, nil).Validate(), "invalid request: authorizer or authorized is nil"},
		{"market request ok", NewBlueMarketRequest(blue, params).Validate(), ""},
		{"market request nil params", NewBlueMarketRequest(blue, nil).Validate(), "invalid request: market params is nil"},
		{"borrow rate ok", NewBlueBorrowRateRequest(user, params, market).Validate(), ""},
		{"borrow rate nil market", NewBlueBorrowRateRequest(user, params, nil).Validate(), "invalid request: market is nil"},
		{"supply by assets", NewBlueSupplyRequest(blue, params, one, none, user).Validate(), ""},
		{"supply by shares", NewBlueSupplyRequest(blue, params, none, one, user).Validate(), ""},
		{"supply both", NewBlueSupplyRequest(blue, params, one, one, user).Validate(), "invalid request: exactly one of assets 1 and shares 1 must be zero"},
		{"supply neither", NewBlueSupplyRequest(blue, params, none, none, user).Validate(), "invalid request: exactly one of assets 0 and shares 0 must be zero"},
		{"supply nil shares", NewBlueSupplyRequest(blue, params, one, nil, user).Validate(), "invalid request: assets 1 or shares <nil> is nil or not a uint256"},
		{"supply wide", NewBlueSupplyRequest(blue, params, tooBig, none, user).Validate(), "invalid request: assets 115792089237316195423570985008687907853269984665640564039457584007913129639936 or shares 0 is nil or not a uint256"},
		{"supply zero onBehalf", NewBlueSupplyRequest(blue, params, one, none, zero).Validate(), "invalid request: onBehalf is nil or the zero address"},
		{"supply nil", (*BlueSupplyRequest)(nil).Validate(), "invalid request: request is nil"},
		{"supply nil contract", NewBlueSupplyRequest(nil, params, one, none, user).Validate(), "invalid request: contract is nil"},
		{"supply zero contract", NewBlueSupplyRequest(zero, params, one, none, user).Validate(), "invalid request: contract is the zero address"},
		{"withdraw zero contract", NewBlueWithdrawRequest(zero, params, one, none, user, user).Validate(), "invalid request: contract is the zero address"},
		{"supplyCollateral zero contract", NewBlueSupplyCollateralRequest(zero, params, one, user).Validate(), "invalid request: contract is the zero address"},
		{"withdrawCollateral zero contract", NewBlueWithdrawCollateralRequest(zero, params, one, user, user).Validate(), "invalid request: contract is the zero address"},
		{"setAuthorization zero contract", NewBlueSetAuthorizationRequest(zero, user, false).Validate(), "invalid request: contract is the zero address"},
		{"withSig zero contract", NewBlueSetAuthorizationWithSigRequest(zero, NewAuthorization(user, user, true, none, none), sig).Validate(), "invalid request: contract is the zero address"},
		{"blue reads accept the zero contract", NewBlueRequest(zero).Validate(), ""},
		{"withdraw ok", NewBlueWithdrawRequest(blue, params, none, one, user, user).Validate(), ""},
		{"withdraw zero receiver", NewBlueWithdrawRequest(blue, params, one, none, user, zero).Validate(), "invalid request: receiver is nil or the zero address"},
		{"withdraw nil onBehalf", NewBlueWithdrawRequest(blue, params, one, none, nil, user).Validate(), "invalid request: onBehalf is nil or the zero address"},
		{"withdraw nil params", NewBlueWithdrawRequest(blue, nil, one, none, user, user).Validate(), "invalid request: market params is nil"},
		{"supplyCollateral ok", NewBlueSupplyCollateralRequest(blue, params, one, user).Validate(), ""},
		{"supplyCollateral zero", NewBlueSupplyCollateralRequest(blue, params, none, user).Validate(), "invalid request: assets 0 is nil, zero or not a uint256"},
		{"supplyCollateral zero onBehalf", NewBlueSupplyCollateralRequest(blue, params, one, zero).Validate(), "invalid request: onBehalf is nil or the zero address"},
		{"withdrawCollateral ok", NewBlueWithdrawCollateralRequest(blue, params, one, user, user).Validate(), ""},
		{"withdrawCollateral nil assets", NewBlueWithdrawCollateralRequest(blue, params, nil, user, user).Validate(), "invalid request: assets <nil> is nil, zero or not a uint256"},
		{"withdrawCollateral zero receiver", NewBlueWithdrawCollateralRequest(blue, params, one, user, zero).Validate(), "invalid request: receiver is nil or the zero address"},
		{"setAuthorization ok", NewBlueSetAuthorizationRequest(blue, user, false).Validate(), ""},
		{"setAuthorization nil", NewBlueSetAuthorizationRequest(blue, nil, true).Validate(), "invalid request: authorized is nil"},
		{"withSig ok", NewBlueSetAuthorizationWithSigRequest(blue, NewAuthorization(user, user, true, none, none), sig).Validate(), ""},
		{"withSig nil signature", NewBlueSetAuthorizationWithSigRequest(blue, NewAuthorization(user, user, true, none, none), nil).Validate(), "invalid request: signature is nil or empty"},
		{"withSig zero authorizer", NewBlueSetAuthorizationWithSigRequest(blue, NewAuthorization(zero, user, true, none, none), sig).Validate(), "invalid request: authorizer is nil or the zero address"},
		{"withSig nil nonce", NewBlueSetAuthorizationWithSigRequest(blue, NewAuthorization(user, user, true, nil, none), sig).Validate(), "invalid request: nonce <nil> is nil or not a uint256"},
		{"withSig nil authorization", NewBlueSetAuthorizationWithSigRequest(blue, nil, sig).Validate(), "invalid request: authorization is nil"},
	} {
		if tc.want == "" {
			require.NoError(t, tc.err, tc.name)
			continue
		}
		require.ErrorIs(t, tc.err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, tc.err, tc.want, tc.name)
	}

	_, err = NewMarketParams(nil, user, user, user, one).ID()
	require.EqualError(t, err, "morpho: marketParamsID: invalid request: market params has a nil address")
}
