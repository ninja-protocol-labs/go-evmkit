package v4

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSignatureGatewayDomainSeparator(t *testing.T) {
	gateway := types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F")
	domain := NewSignatureGatewayDomain(big.NewInt(43114), gateway)
	require.Equal(t, "SignatureGateway", domain.Name)
	require.Equal(t, "1", domain.Version)
	require.Nil(t, domain.Salt)

	sep, err := eip712.DomainSeparator(domain)
	require.NoError(t, err)
	require.Equal(t, "0x3c7baa1c06681d0d29e1d7e37e76ff96a7edf56825668b110f5ead519af9c44b", sep.String())
}

func TestSignatureGatewayIntentTypehashes(t *testing.T) {
	for _, tc := range []struct {
		name    string
		types   eip712.Types
		primary string
		encoded string
		want    string
	}{
		{"supply", supplyIntentTypes, "Supply", "Supply(address spoke,uint256 reserveId,uint256 amount,address onBehalfOf,uint256 nonce,uint256 deadline)", "0xe85497eb293c001e8483fe105efadd1d50aa0dadfc0570b27058031dfceab2e6"},
		{"withdraw", withdrawIntentTypes, "Withdraw", "Withdraw(address spoke,uint256 reserveId,uint256 amount,address onBehalfOf,uint256 nonce,uint256 deadline)", "0x0bc73eb58cf4068a29b9593ef18c0d26b3b4453bd2155424a90cb26a22f41d7f"},
		{"borrow", borrowIntentTypes, "Borrow", "Borrow(address spoke,uint256 reserveId,uint256 amount,address onBehalfOf,uint256 nonce,uint256 deadline)", "0xe248895a233688ba2a70b6f560472dbc27e35ece0d86914f7d43bf2f7df8025b"},
		{"repay", repayIntentTypes, "Repay", "Repay(address spoke,uint256 reserveId,uint256 amount,address onBehalfOf,uint256 nonce,uint256 deadline)", "0xd23fe99a7aac398d03952a098faa8889259d062784bd80ea0f159e4af604c045"},
		{"setUsingAsCollateral", setUsingAsCollateralIntentTypes, "SetUsingAsCollateral", "SetUsingAsCollateral(address spoke,uint256 reserveId,bool useAsCollateral,address onBehalfOf,uint256 nonce,uint256 deadline)", "0xd4350e1f25ecd62a35b50e8cd1e00bc34331ae8c728ee4dbb69ecf1023daecf7"},
		{"updateUserRiskPremium", updateUserRiskPremiumIntentTypes, "UpdateUserRiskPremium", "UpdateUserRiskPremium(address spoke,address onBehalfOf,uint256 nonce,uint256 deadline)", "0x915106098e3eee1fbe90aebcbfd68e931c539495af63e24066ebeebb638d3023"},
		{"updateUserDynamicConfig", updateUserDynamicConfigIntentTypes, "UpdateUserDynamicConfig", "UpdateUserDynamicConfig(address spoke,address onBehalfOf,uint256 nonce,uint256 deadline)", "0x4a168dd8b32d260d07d6f0be832e23035a65a47f788675b0b02270c68b987886"},
	} {
		require.Equal(t, tc.encoded, tc.types.EncodeType(tc.primary), tc.name)
		require.Equal(t, tc.want, tc.types.TypeHash(tc.primary).String(), tc.name)
	}
}

func TestSignatureGatewayIntentDigestsAndSignatures(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	require.Equal(t, "0x7b7Fe23436dbA7D4bBBA104EEf02FF1B0fF0F7cF", core.PubkeyToAddress(key.PublicKey()).String())
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	domain := NewSignatureGatewayDomain(big.NewInt(43114), types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F"))
	id := big.NewInt(7)
	amount := big.NewInt(1_000_000)
	nonce, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	deadline := big.NewInt(1_800_000_000)

	for _, tc := range []struct {
		name   string
		hash   func() (*types.Hash, error)
		sign   func() (*types.Signature, error)
		digest string
		sig    string
	}{
		{"supply", func() (*types.Hash, error) {
			return NewSupplyIntent(spoke, id, amount, user, nonce, deadline).Hash(domain)
		}, func() (*types.Signature, error) {
			return NewSupplyIntent(spoke, id, amount, user, nonce, deadline).Sign(domain, key)
		}, "0x76daebb21ff7577c8bb85f3aa81bc08d84dc35eebbb5d9d416f23f1d29ecdece", "0x558054976c2607627552c0b9cb34372034c5f8bf02cf9404ede14991802a0619473b7ef08f5f685313deffae7da97c214da474bb2836629f94476206cef30c6b1b"},
		{"withdraw", func() (*types.Hash, error) {
			return NewWithdrawIntent(spoke, id, amount, user, nonce, deadline).Hash(domain)
		}, func() (*types.Signature, error) {
			return NewWithdrawIntent(spoke, id, amount, user, nonce, deadline).Sign(domain, key)
		}, "0x02f54c49c548efe12dba296ad2dcbce97f7d6873298fc7e14e36cbf6d3f88e41", "0xf4fac386e0ca67cce5470877c05bed9644ec9fbb304b477269cc18b0baf964490a38e06ad8f1c934ce458f120c5f2bcc8d895a5967be3cfa9cbf41a459e375451c"},
		{"borrow", func() (*types.Hash, error) {
			return NewBorrowIntent(spoke, id, amount, user, nonce, deadline).Hash(domain)
		}, func() (*types.Signature, error) {
			return NewBorrowIntent(spoke, id, amount, user, nonce, deadline).Sign(domain, key)
		}, "0xd7f803ba939f6d2ced66320b7d763603db8a05a4309aba05b170d5378eff1dca", "0xa44e44bf804b6215f301544c735340252a0a246af110ee11bcb123debb66d6727843668fe3817715c5aefe0d8c2a94e6f5ff7edd3868501e3c1360c45bdcc0331c"},
		{"repay", func() (*types.Hash, error) {
			return NewRepayIntent(spoke, id, amount, user, nonce, deadline).Hash(domain)
		}, func() (*types.Signature, error) {
			return NewRepayIntent(spoke, id, amount, user, nonce, deadline).Sign(domain, key)
		}, "0x5cdff79a7a5e9623af8121e45c48a3477427eaa719b42d6df95bbc839b00ef05", "0x1aee1ce47dcd63f4778e8f6c95c889331451d030f23cfce769aa5ad1961cd1dd580d0035b2d66ad222c2d9041fe7f323cb244e0bb22e687d3da317635edd65c71c"},
		{"setUsingAsCollateral", func() (*types.Hash, error) {
			return NewSetUsingAsCollateralIntent(spoke, id, true, user, nonce, deadline).Hash(domain)
		}, func() (*types.Signature, error) {
			return NewSetUsingAsCollateralIntent(spoke, id, true, user, nonce, deadline).Sign(domain, key)
		}, "0x396ab5a4bce3e7dfa40aaf281083dba9625d3ae5b9630eddd5e2eb45ae40cf0f", "0xcdedc565c632ff5a36d41fb05ca2abd1c0ec8f02e535d4b08a1c8c71183132651f637989f77a9094446eb01668b940a839118a17ad4cde99ad1d70b75c18ab921c"},
		{"updateUserRiskPremium", func() (*types.Hash, error) {
			return NewUpdateUserRiskPremiumIntent(spoke, user, nonce, deadline).Hash(domain)
		}, func() (*types.Signature, error) {
			return NewUpdateUserRiskPremiumIntent(spoke, user, nonce, deadline).Sign(domain, key)
		}, "0x8ea4dd8274667c064b519dd6ed284b77c5cd518499a1c63b97ad566b71e44889", "0x8a52458b1bd0d2d307df26093e9453e93eeff2c9c21f7edaaeee13d3a0089bae03dededc281381d0679b8e6ad2d8c53209d58bc6342016779132d031f0eceec11b"},
		{"updateUserDynamicConfig", func() (*types.Hash, error) {
			return NewUpdateUserDynamicConfigIntent(spoke, user, nonce, deadline).Hash(domain)
		}, func() (*types.Signature, error) {
			return NewUpdateUserDynamicConfigIntent(spoke, user, nonce, deadline).Sign(domain, key)
		}, "0x3f2e3ed789d5aab174418a912165b0091a55856a1373c87a6251b2efc1c1af9a", "0xb98a349ef659d500a98aa948620f8883700e059ff2a21e945a300abec34280aa1e297e0ec9fbefd2caa088a784fe75a3e550642a0cb45793b1e18fa2241c72761c"},
	} {
		digest, err := tc.hash()
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.digest, digest.String(), tc.name)
		sig, err := tc.sign()
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.sig, encoding.Hex.EncodePrefixed(sig.LegacyBytes()), tc.name)
	}
}

func TestSignatureGatewayIntentHashAndSignErrors(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	domain := NewSignatureGatewayDomain(big.NewInt(43114), spoke)
	one := big.NewInt(1)

	_, err = NewSupplyIntent(spoke, one, one, user, one, one).Hash(nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "aavev4: supplyIntent: hash: invalid request: domain is nil")
	_, err = NewSupplyIntent(spoke, one, big.NewInt(0), user, one, one).Hash(domain)
	require.ErrorIs(t, err, ErrInvalidAmount)
	require.ErrorContains(t, err, "aavev4: supplyIntent: hash: ")
	var nilIntent *RepayIntent
	_, err = nilIntent.Sign(domain, key)
	require.EqualError(t, err, "aavev4: repayIntent: hash: invalid request: params are nil")
	_, err = NewBorrowIntent(spoke, one, one, user, one, one).Sign(domain, nil)
	require.ErrorIs(t, err, core.ErrSignerUnset)
	require.ErrorContains(t, err, "aavev4: borrowIntent: sign: ")
	_, err = NewUpdateUserDynamicConfigIntent(spoke, user, one, nil).Sign(domain, key)
	require.EqualError(t, err, "aavev4: updateUserDynamicConfigIntent: hash: invalid request: deadline is nil")
}

func TestSignatureGatewayIntentsValidate(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.NewAddressFromBytes(nil)
	one := big.NewInt(1)
	huge := new(big.Int).Lsh(one, 256)

	require.NoError(t, NewSupplyIntent(spoke, one, one, user, one, one).Validate())
	require.NoError(t, NewWithdrawIntent(spoke, one, MaxAmount(), user, one, one).Validate())
	require.NoError(t, NewSetUsingAsCollateralIntent(spoke, one, false, user, big.NewInt(0), big.NewInt(0)).Validate())
	require.NoError(t, NewUpdateUserRiskPremiumIntent(spoke, user, one, one).Validate())

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"nil", (*SupplyIntent)(nil).Validate(), "invalid request: params are nil"},
		{"nil spoke", NewSupplyIntent(nil, one, one, user, one, one).Validate(), "invalid request: spoke is nil"},
		{"zero spoke", NewWithdrawIntent(zero, one, one, user, one, one).Validate(), "invalid request: spoke is the zero address"},
		{"nil reserve", NewBorrowIntent(spoke, nil, one, user, one, one).Validate(), "invalid request: reserveId is nil"},
		{"huge reserve", NewRepayIntent(spoke, huge, one, user, one, one).Validate(), "invalid request: reserveId is out of uint256 range"},
		{"nil amount", NewSupplyIntent(spoke, one, nil, user, one, one).Validate(), "invalid request: amount is nil"},
		{"negative amount", NewWithdrawIntent(spoke, one, big.NewInt(-1), user, one, one).Validate(), "invalid request: amount is out of uint256 range"},
		{"zero amount", NewRepayIntent(spoke, one, big.NewInt(0), user, one, one).Validate(), "invalid request: invalid amount: amount is zero"},
		{"nil onBehalfOf", NewBorrowIntent(spoke, one, one, nil, one, one).Validate(), "invalid request: onBehalfOf is nil"},
		{"zero onBehalfOf", NewSetUsingAsCollateralIntent(spoke, one, true, zero, one, one).Validate(), "invalid request: onBehalfOf is the zero address"},
		{"nil nonce", NewUpdateUserRiskPremiumIntent(spoke, user, nil, one).Validate(), "invalid request: nonce is nil"},
		{"huge nonce", NewUpdateUserDynamicConfigIntent(spoke, user, huge, one).Validate(), "invalid request: nonce is out of uint256 range"},
		{"nil deadline", NewSetUsingAsCollateralIntent(spoke, one, true, user, one, nil).Validate(), "invalid request: deadline is nil"},
		{"negative deadline", NewSupplyIntent(spoke, one, one, user, one, big.NewInt(-1)).Validate(), "invalid request: deadline is out of uint256 range"},
	} {
		require.ErrorIs(t, tc.err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, tc.err, tc.want, tc.name)
	}
	require.ErrorIs(t, NewRepayIntent(spoke, one, big.NewInt(0), user, one, one).Validate(), ErrInvalidAmount)
}

func TestSignatureGatewayRequestsValidate(t *testing.T) {
	gateway := types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	one := big.NewInt(1)
	sig := []byte{1}
	supply := NewSupplyIntent(spoke, one, one, user, one, one)

	r := NewSupplyWithSigRequest(gateway, supply, sig)
	require.Same(t, gateway, r.Contract)
	require.Same(t, supply, r.Params)
	require.Equal(t, sig, r.Signature)
	require.NoError(t, r.Validate())
	require.NoError(t, NewWithdrawWithSigRequest(gateway, NewWithdrawIntent(spoke, one, one, user, one, one), sig).Validate())
	require.NoError(t, NewBorrowWithSigRequest(gateway, NewBorrowIntent(spoke, one, one, user, one, one), sig).Validate())
	require.NoError(t, NewRepayWithSigRequest(gateway, NewRepayIntent(spoke, one, one, user, one, one), sig).Validate())
	require.NoError(t, NewSetUsingAsCollateralWithSigRequest(gateway, NewSetUsingAsCollateralIntent(spoke, one, true, user, one, one), sig).Validate())
	require.NoError(t, NewUpdateUserRiskPremiumWithSigRequest(gateway, NewUpdateUserRiskPremiumIntent(spoke, user, one, one), sig).Validate())
	require.NoError(t, NewUpdateUserDynamicConfigWithSigRequest(gateway, NewUpdateUserDynamicConfigIntent(spoke, user, one, one), sig).Validate())

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"nil", (*SupplyWithSigRequest)(nil).Validate(), "invalid request: request is nil"},
		{"nil contract", NewWithdrawWithSigRequest(nil, NewWithdrawIntent(spoke, one, one, user, one, one), sig).Validate(), "invalid request: contract is nil"},
		{"zero contract", NewBorrowWithSigRequest(types.NewAddressFromBytes(nil), NewBorrowIntent(spoke, one, one, user, one, one), sig).Validate(), "invalid request: contract is the zero address"},
		{"nil params", NewRepayWithSigRequest(gateway, nil, sig).Validate(), "invalid request: params are nil"},
		{"bad params", NewSetUsingAsCollateralWithSigRequest(gateway, NewSetUsingAsCollateralIntent(nil, one, true, user, one, one), sig).Validate(), "invalid request: spoke is nil"},
		{"nil signature", NewUpdateUserRiskPremiumWithSigRequest(gateway, NewUpdateUserRiskPremiumIntent(spoke, user, one, one), nil).Validate(), "invalid request: signature is empty"},
		{"empty signature", NewUpdateUserDynamicConfigWithSigRequest(gateway, NewUpdateUserDynamicConfigIntent(spoke, user, one, one), []byte{}).Validate(), "invalid request: signature is empty"},
	} {
		require.ErrorIs(t, tc.err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, tc.err, tc.want, tc.name)
	}
}
