package stakemanager

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestRequestsValidate(t *testing.T) {
	sm := types.MustNewAddressFromHex("0x5e3Ef299fDDf15eAa0432E6e66473ace8c13D908")
	vs := types.MustNewAddressFromHex("0x13239ae75da684c73C23712B7Da385D130D3EAa1")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.ZeroAddress()
	one := big.NewInt(1)
	wide := new(big.Int).Lsh(big.NewInt(1), 256)
	negative := big.NewInt(-1)
	r, ok := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	require.True(t, ok)
	sig, err := types.NewSignatureFromRSV(r, r, 0)
	require.NoError(t, err)

	for _, tc := range []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"manager ok", NewStakeManagerRequest(sm), ""},
		{"manager nil", (*StakeManagerRequest)(nil), "request is nil"},
		{"manager contract nil", NewStakeManagerRequest(nil), "contract is nil"},
		{"manager contract zero", NewStakeManagerRequest(zero), "contract is the zero address"},
		{"validator id ok", NewValidatorIDRequest(sm, big.NewInt(0)), ""},
		{"validator id nil", NewValidatorIDRequest(sm, nil), "validatorID is nil"},
		{"validator id wide", NewValidatorIDRequest(sm, wide), "validatorID is out of uint256 range"},
		{"owner zero", NewValidatorOwnerRequest(sm, zero), "owner is the zero address"},
		{"signer nil", NewSignerRequest(sm, nil), "signer is nil"},
		{"share ok", NewValidatorShareRequest(vs), ""},
		{"share contract nil", NewValidatorShareRequest(nil), "contract is nil"},
		{"delegator ok", NewDelegatorRequest(vs, user), ""},
		{"delegator zero", NewDelegatorRequest(vs, zero), "delegator is the zero address"},
		{"unbond ok", NewUnbondRequest(vs, user, one), ""},
		{"unbond nonce negative", NewUnbondRequest(vs, user, negative), "nonce is out of uint256 range"},
		{"unbond delegator nil", NewUnbondRequest(vs, nil, one), "delegator is nil"},
		{"buy ok", NewBuyVoucherRequest(vs, one, big.NewInt(0)), ""},
		{"buy amount nil", NewBuyVoucherRequest(vs, nil, one), "amount is nil"},
		{"buy min shares wide", NewBuyVoucherRequest(vs, one, wide), "minSharesToMint is out of uint256 range"},
		{"permit ok", NewBuyVoucherWithPermitRequest(vs, one, big.NewInt(0), one, sig), ""},
		{"permit signature nil", NewBuyVoucherWithPermitRequest(vs, one, big.NewInt(0), one, nil), "signature is nil or empty"},
		{"permit deadline nil", NewBuyVoucherWithPermitRequest(vs, one, big.NewInt(0), nil, sig), "deadline is nil"},
		{"sell ok", NewSellVoucherRequest(vs, one, one), ""},
		{"sell claim negative", NewSellVoucherRequest(vs, negative, one), "claimAmount is out of uint256 range"},
		{"sell max nil", NewSellVoucherRequest(vs, one, nil), "maximumSharesToBurn is nil"},
		{"claim ok", NewUnstakeClaimRequest(vs, one), ""},
		{"claim nonce nil", NewUnstakeClaimRequest(vs, nil), "unbondNonce is nil"},
		{"restake and stake ok", NewRestakeAndStakeRequest(vs, big.NewInt(0)), ""},
		{"restake and stake wide", NewRestakeAndStakeRequest(vs, wide), "amount is out of uint256 range"},
		{"restake and unstake nil", NewRestakeAndUnstakeRequest(vs, nil), "amount is nil"},
		{"transfer ok", NewTransferSharesRequest(vs, user, one), ""},
		{"transfer to zero", NewTransferSharesRequest(vs, zero, one), "to is the zero address"},
		{"transfer value nil", NewTransferSharesRequest(vs, user, nil), "value is nil"},
	} {
		err := tc.req.Validate()
		if tc.want == "" {
			require.NoError(t, err, tc.name)
			continue
		}
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.name)
		require.ErrorContains(t, err, tc.want, tc.name)
	}
}
