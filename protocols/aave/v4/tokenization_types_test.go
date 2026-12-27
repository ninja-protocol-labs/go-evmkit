package v4

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestTokenizationSpokeDomainSeparator(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x01D7f7B7CE2123192fECC20bd1caF3e4d9e4C10D")
	domain := NewTokenizationSpokeDomain(big.NewInt(43114), spoke)
	require.Equal(t, "Tokenization Spoke", domain.Name)
	require.Equal(t, "1", domain.Version)
	require.Nil(t, domain.Salt)

	sep, err := eip712.DomainSeparator(domain)
	require.NoError(t, err)
	require.Equal(t, "0xa132a106cd86de51afcfcc5a28926431717abf1ad6c3f1a7d24d52d6b29e3e1d", sep.String())
}

func TestTokenizationSpokeIntentTypehashes(t *testing.T) {
	require.Equal(t, "TokenizedDeposit(address depositor,uint256 assets,address receiver,uint256 nonce,uint256 deadline)", tokenizedDepositIntentTypes.EncodeType("TokenizedDeposit"))
	require.Equal(t, "0xdecc632fabbd6d9f578203db4396740eb2d81cf0fd7681b726d116e49cbc240c", tokenizedDepositIntentTypes.TypeHash("TokenizedDeposit").String())
	require.Equal(t, "TokenizedMint(address depositor,uint256 shares,address receiver,uint256 nonce,uint256 deadline)", tokenizedMintIntentTypes.EncodeType("TokenizedMint"))
	require.Equal(t, "0x12737e595645af6fb99e7985f3dff6fb716ac1ec517c0d2b21313985dc207343", tokenizedMintIntentTypes.TypeHash("TokenizedMint").String())
	require.Equal(t, "TokenizedWithdraw(address owner,uint256 assets,address receiver,uint256 nonce,uint256 deadline)", tokenizedWithdrawIntentTypes.EncodeType("TokenizedWithdraw"))
	require.Equal(t, "0xe81b79af873473ec5cb79baa56499159fca87ff2e3333f24183127408a14acb5", tokenizedWithdrawIntentTypes.TypeHash("TokenizedWithdraw").String())
	require.Equal(t, "TokenizedRedeem(address owner,uint256 shares,address receiver,uint256 nonce,uint256 deadline)", tokenizedRedeemIntentTypes.EncodeType("TokenizedRedeem"))
	require.Equal(t, "0x03929148275eed00e4c3ef9c0ee72e49ec6cb96c7a34941708e052f9a511334e", tokenizedRedeemIntentTypes.TypeHash("TokenizedRedeem").String())
}

func TestTokenizationSpokeIntentDigestsAndSignatures(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	require.Equal(t, "0x7b7Fe23436dbA7D4bBBA104EEf02FF1B0fF0F7cF", core.PubkeyToAddress(key.PublicKey()).String())
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	receiver := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	domain := NewTokenizationSpokeDomain(big.NewInt(43114), types.MustNewAddressFromHex("0x01D7f7B7CE2123192fECC20bd1caF3e4d9e4C10D"))
	amount := big.NewInt(1_000_000)
	nonce, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	deadline := big.NewInt(1_800_000_000)

	deposit := NewTokenizedDepositIntent(user, amount, receiver, nonce, deadline)
	digest, err := deposit.Hash(domain)
	require.NoError(t, err)
	require.Equal(t, "0xf717d60a1562b21f6c2f86a996f782e69b46deadf18454a0108c738469b25c61", digest.String())
	sig, err := deposit.Sign(domain, key)
	require.NoError(t, err)
	require.Equal(t, "0xf3c2989517d655967b71747d5187d6d65e2c4bea389b585a25400b882bd97e68272131ee6231ac2b407eac0296092879912fd70ea3c59572d81fc4def2f0fb4e1c", encoding.Hex.EncodePrefixed(sig.LegacyBytes()))

	mint := NewTokenizedMintIntent(user, amount, receiver, nonce, deadline)
	digest, err = mint.Hash(domain)
	require.NoError(t, err)
	require.Equal(t, "0x1f0698bf4ba1a39fbca6e7fa6990dac3ccaaf2508f22c6e0c4a7b29b551aeae8", digest.String())
	sig, err = mint.Sign(domain, key)
	require.NoError(t, err)
	require.Equal(t, "0x4ad3f9f68311c15f13e8eab75d360eefd9aca1ebd3809b03bb41542e258619a55a4c814b8c8b93472352fe5a546883703a2faecec4c011800559c1f88fc1fe7e1b", encoding.Hex.EncodePrefixed(sig.LegacyBytes()))

	withdraw := NewTokenizedWithdrawIntent(user, amount, receiver, nonce, deadline)
	digest, err = withdraw.Hash(domain)
	require.NoError(t, err)
	require.Equal(t, "0x4d0c456c92ee9838e9d350aa272c92c2efd144bebe003f685249e026c6c7c422", digest.String())
	sig, err = withdraw.Sign(domain, key)
	require.NoError(t, err)
	require.Equal(t, "0x29961bef9461453481289f9f576ba4de226e46988e37511d812e00f48b715a9965d8474b7be8ce1197bf4d54136c0f59338d0483bbd7664574c073410e7bd95d1b", encoding.Hex.EncodePrefixed(sig.LegacyBytes()))

	redeem := NewTokenizedRedeemIntent(user, amount, receiver, nonce, deadline)
	digest, err = redeem.Hash(domain)
	require.NoError(t, err)
	require.Equal(t, "0x6cce2f3012991d9ad2ae772e0d18fa44f4f700f01b381ed70766d7269a92429b", digest.String())
	sig, err = redeem.Sign(domain, key)
	require.NoError(t, err)
	require.Equal(t, "0x295aeabb66ec46edc51ba9d8d1392751775f3d31823bab50a0562595e909cca16967df34673479cc9f8beb8e5c803bb85427327c8c117c0dd476128167fa7c651b", encoding.Hex.EncodePrefixed(sig.LegacyBytes()))

	permit := erc2612.NewPermit(user, receiver, amount, big.NewInt(3), deadline)
	digest, err = permit.Hash(domain)
	require.NoError(t, err)
	require.Equal(t, "0xb1c512cd7e580056375dc1155e05e90b1af16ebe39f17772281f3cbd93b96552", digest.String())
	sig, err = permit.Sign(domain, key)
	require.NoError(t, err)
	require.Equal(t, "0x22193d8ab92f044bec99ffd0253b0c9819f68f0ef7a133820aacb3698c3d522a39ade2c55405fe18ed0701d562b9622213d8f694d685011478d1b36149dd385d1b", encoding.Hex.EncodePrefixed(sig.LegacyBytes()))
}

func TestTokenizationSpokeIntentHashAndSignErrors(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	domain := NewTokenizationSpokeDomain(big.NewInt(43114), user)
	one := big.NewInt(1)

	_, err = NewTokenizedDepositIntent(user, one, user, one, one).Hash(nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "aavev4: tokenizedDepositIntent: hash: invalid request: domain is nil")
	_, err = NewTokenizedMintIntent(user, big.NewInt(0), user, one, one).Hash(domain)
	require.ErrorIs(t, err, ErrInvalidAmount)
	require.ErrorContains(t, err, "aavev4: tokenizedMintIntent: hash: ")
	var nilIntent *TokenizedRedeemIntent
	_, err = nilIntent.Sign(domain, key)
	require.EqualError(t, err, "aavev4: tokenizedRedeemIntent: hash: invalid request: params are nil")
	_, err = NewTokenizedWithdrawIntent(user, one, user, one, one).Sign(domain, nil)
	require.ErrorIs(t, err, core.ErrSignerUnset)
	require.ErrorContains(t, err, "aavev4: tokenizedWithdrawIntent: sign: ")
	_, err = NewTokenizedDepositIntent(user, one, user, one, nil).Sign(domain, key)
	require.EqualError(t, err, "aavev4: tokenizedDepositIntent: hash: invalid request: deadline is nil")
}

func TestTokenizationSpokeIntentsValidate(t *testing.T) {
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.NewAddressFromBytes(nil)
	one := big.NewInt(1)
	huge := new(big.Int).Lsh(one, 256)

	require.NoError(t, NewTokenizedDepositIntent(user, one, user, one, one).Validate())
	require.NoError(t, NewTokenizedMintIntent(user, MaxAmount(), user, big.NewInt(0), big.NewInt(0)).Validate())
	require.NoError(t, NewTokenizedWithdrawIntent(user, one, user, one, one).Validate())
	require.NoError(t, NewTokenizedRedeemIntent(user, one, user, one, one).Validate())

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"nil deposit", (*TokenizedDepositIntent)(nil).Validate(), "invalid request: params are nil"},
		{"nil mint", (*TokenizedMintIntent)(nil).Validate(), "invalid request: params are nil"},
		{"nil withdraw", (*TokenizedWithdrawIntent)(nil).Validate(), "invalid request: params are nil"},
		{"nil redeem", (*TokenizedRedeemIntent)(nil).Validate(), "invalid request: params are nil"},
		{"nil depositor", NewTokenizedDepositIntent(nil, one, user, one, one).Validate(), "invalid request: depositor is nil"},
		{"zero depositor", NewTokenizedMintIntent(zero, one, user, one, one).Validate(), "invalid request: depositor is the zero address"},
		{"nil owner", NewTokenizedWithdrawIntent(nil, one, user, one, one).Validate(), "invalid request: owner is nil"},
		{"zero owner", NewTokenizedRedeemIntent(zero, one, user, one, one).Validate(), "invalid request: owner is the zero address"},
		{"nil assets", NewTokenizedDepositIntent(user, nil, user, one, one).Validate(), "invalid request: assets is nil"},
		{"negative assets", NewTokenizedWithdrawIntent(user, big.NewInt(-1), user, one, one).Validate(), "invalid request: assets is out of uint256 range"},
		{"zero assets", NewTokenizedWithdrawIntent(user, big.NewInt(0), user, one, one).Validate(), "invalid request: invalid amount: assets is zero"},
		{"nil shares", NewTokenizedMintIntent(user, nil, user, one, one).Validate(), "invalid request: shares is nil"},
		{"huge shares", NewTokenizedRedeemIntent(user, huge, user, one, one).Validate(), "invalid request: shares is out of uint256 range"},
		{"zero shares", NewTokenizedRedeemIntent(user, big.NewInt(0), user, one, one).Validate(), "invalid request: invalid amount: shares is zero"},
		{"nil receiver", NewTokenizedDepositIntent(user, one, nil, one, one).Validate(), "invalid request: receiver is nil"},
		{"zero receiver", NewTokenizedMintIntent(user, one, zero, one, one).Validate(), "invalid request: receiver is the zero address"},
		{"nil nonce", NewTokenizedWithdrawIntent(user, one, user, nil, one).Validate(), "invalid request: nonce is nil"},
		{"huge nonce", NewTokenizedRedeemIntent(user, one, user, huge, one).Validate(), "invalid request: nonce is out of uint256 range"},
		{"nil deadline", NewTokenizedDepositIntent(user, one, user, one, nil).Validate(), "invalid request: deadline is nil"},
		{"negative deadline", NewTokenizedMintIntent(user, one, user, one, big.NewInt(-1)).Validate(), "invalid request: deadline is out of uint256 range"},
	} {
		require.ErrorIs(t, tc.err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, tc.err, tc.want, tc.name)
	}
	require.ErrorIs(t, NewTokenizedRedeemIntent(user, big.NewInt(0), user, one, one).Validate(), ErrInvalidAmount)
}

func TestTokenizationSpokeRequestsValidate(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x01D7f7B7CE2123192fECC20bd1caF3e4d9e4C10D")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.NewAddressFromBytes(nil)
	one := big.NewInt(1)
	sig := []byte{1}
	permit, err := types.NewSignatureFromHex("0x" + "11111111111111111111111111111111111111111111111111111111111111112222222222222222222222222222222222222222222222222222222222222222" + "01")
	require.NoError(t, err)
	deposit := NewTokenizedDepositIntent(user, one, user, one, one)

	r := NewTokenizedDepositWithSigRequest(spoke, deposit, sig)
	require.Same(t, spoke, r.Contract)
	require.Same(t, deposit, r.Params)
	require.Equal(t, sig, r.Signature)
	require.NoError(t, r.Validate())
	require.NoError(t, NewTokenizedMintWithSigRequest(spoke, NewTokenizedMintIntent(user, one, user, one, one), sig).Validate())
	require.NoError(t, NewTokenizedWithdrawWithSigRequest(spoke, NewTokenizedWithdrawIntent(user, one, user, one, one), sig).Validate())
	require.NoError(t, NewTokenizedRedeemWithSigRequest(spoke, NewTokenizedRedeemIntent(user, one, user, one, one), sig).Validate())
	require.NoError(t, NewDepositWithPermitRequest(spoke, one, user, one, permit).Validate())
	require.NoError(t, NewRenounceAllowanceRequest(spoke, user).Validate())
	require.NoError(t, NewTokenizationSpokeRequest(spoke).Validate())

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"nil sig request", (*TokenizedDepositWithSigRequest)(nil).Validate(), "invalid request: request is nil"},
		{"nil contract", NewTokenizedMintWithSigRequest(nil, NewTokenizedMintIntent(user, one, user, one, one), sig).Validate(), "invalid request: contract is nil"},
		{"zero contract", NewTokenizedWithdrawWithSigRequest(zero, NewTokenizedWithdrawIntent(user, one, user, one, one), sig).Validate(), "invalid request: contract is the zero address"},
		{"nil params", NewTokenizedRedeemWithSigRequest(spoke, nil, sig).Validate(), "invalid request: params are nil"},
		{"bad params", NewTokenizedDepositWithSigRequest(spoke, NewTokenizedDepositIntent(nil, one, user, one, one), sig).Validate(), "invalid request: depositor is nil"},
		{"empty signature", NewTokenizedRedeemWithSigRequest(spoke, NewTokenizedRedeemIntent(user, one, user, one, one), nil).Validate(), "invalid request: signature is empty"},
		{"nil permit request", (*DepositWithPermitRequest)(nil).Validate(), "invalid request: request is nil"},
		{"permit nil contract", NewDepositWithPermitRequest(nil, one, user, one, permit).Validate(), "invalid request: contract is nil"},
		{"permit zero contract", NewDepositWithPermitRequest(zero, one, user, one, permit).Validate(), "invalid request: contract is the zero address"},
		{"permit nil assets", NewDepositWithPermitRequest(spoke, nil, user, one, permit).Validate(), "invalid request: assets is nil"},
		{"permit negative assets", NewDepositWithPermitRequest(spoke, big.NewInt(-1), user, one, permit).Validate(), "invalid request: assets is out of uint256 range"},
		{"permit zero assets", NewDepositWithPermitRequest(spoke, big.NewInt(0), user, one, permit).Validate(), "invalid request: invalid amount: assets is zero"},
		{"permit nil receiver", NewDepositWithPermitRequest(spoke, one, nil, one, permit).Validate(), "invalid request: receiver is nil"},
		{"permit zero receiver", NewDepositWithPermitRequest(spoke, one, zero, one, permit).Validate(), "invalid request: receiver is the zero address"},
		{"permit nil deadline", NewDepositWithPermitRequest(spoke, one, user, nil, permit).Validate(), "invalid request: deadline is nil"},
		{"permit huge deadline", NewDepositWithPermitRequest(spoke, one, user, new(big.Int).Lsh(one, 256), permit).Validate(), "invalid request: deadline is out of uint256 range"},
		{"permit nil signature", NewDepositWithPermitRequest(spoke, one, user, one, nil).Validate(), "invalid request: signature is nil or empty"},
		{"nil renounce", (*RenounceAllowanceRequest)(nil).Validate(), "invalid request: request is nil"},
		{"renounce nil contract", NewRenounceAllowanceRequest(nil, user).Validate(), "invalid request: contract is nil"},
		{"renounce zero contract", NewRenounceAllowanceRequest(zero, user).Validate(), "invalid request: contract is the zero address"},
		{"renounce nil owner", NewRenounceAllowanceRequest(spoke, nil).Validate(), "invalid request: owner is nil"},
		{"nil spoke request", (*TokenizationSpokeRequest)(nil).Validate(), "invalid request: request is nil"},
		{"spoke request nil contract", NewTokenizationSpokeRequest(nil).Validate(), "invalid request: contract is nil"},
	} {
		require.ErrorIs(t, tc.err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, tc.err, tc.want, tc.name)
	}
}

func TestTokenizationSpokeIntentsValidateEveryField(t *testing.T) {
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.NewAddressFromBytes(nil)
	one := big.NewInt(1)
	huge := new(big.Int).Lsh(one, 256)

	errs := []error{
		NewTokenizedDepositIntent(zero, one, user, one, one).Validate(),
		NewTokenizedDepositIntent(user, huge, user, one, one).Validate(),
		NewTokenizedDepositIntent(user, big.NewInt(0), user, one, one).Validate(),
		NewTokenizedDepositIntent(user, one, zero, one, one).Validate(),
		NewTokenizedDepositIntent(user, one, user, nil, one).Validate(),
		NewTokenizedDepositIntent(user, one, user, huge, one).Validate(),
		NewTokenizedDepositIntent(user, one, user, one, huge).Validate(),
		NewTokenizedMintIntent(nil, one, user, one, one).Validate(),
		NewTokenizedMintIntent(user, big.NewInt(-1), user, one, one).Validate(),
		NewTokenizedMintIntent(user, big.NewInt(0), user, one, one).Validate(),
		NewTokenizedMintIntent(user, one, nil, one, one).Validate(),
		NewTokenizedMintIntent(user, one, user, nil, one).Validate(),
		NewTokenizedMintIntent(user, one, user, huge, one).Validate(),
		NewTokenizedMintIntent(user, one, user, one, nil).Validate(),
		NewTokenizedWithdrawIntent(zero, one, user, one, one).Validate(),
		NewTokenizedWithdrawIntent(user, nil, user, one, one).Validate(),
		NewTokenizedWithdrawIntent(user, one, nil, one, one).Validate(),
		NewTokenizedWithdrawIntent(user, one, zero, one, one).Validate(),
		NewTokenizedWithdrawIntent(user, one, user, huge, one).Validate(),
		NewTokenizedWithdrawIntent(user, one, user, one, nil).Validate(),
		NewTokenizedWithdrawIntent(user, one, user, one, huge).Validate(),
		NewTokenizedRedeemIntent(nil, one, user, one, one).Validate(),
		NewTokenizedRedeemIntent(user, nil, user, one, one).Validate(),
		NewTokenizedRedeemIntent(user, one, nil, one, one).Validate(),
		NewTokenizedRedeemIntent(user, one, zero, one, one).Validate(),
		NewTokenizedRedeemIntent(user, one, user, nil, one).Validate(),
		NewTokenizedRedeemIntent(user, one, user, one, nil).Validate(),
		NewTokenizedRedeemIntent(user, one, user, one, big.NewInt(-1)).Validate(),
	}
	msgs := []string{
		"invalid request: depositor is the zero address",
		"invalid request: assets is out of uint256 range",
		"invalid request: invalid amount: assets is zero",
		"invalid request: receiver is the zero address",
		"invalid request: nonce is nil",
		"invalid request: nonce is out of uint256 range",
		"invalid request: deadline is out of uint256 range",
		"invalid request: depositor is nil",
		"invalid request: shares is out of uint256 range",
		"invalid request: invalid amount: shares is zero",
		"invalid request: receiver is nil",
		"invalid request: nonce is nil",
		"invalid request: nonce is out of uint256 range",
		"invalid request: deadline is nil",
		"invalid request: owner is the zero address",
		"invalid request: assets is nil",
		"invalid request: receiver is nil",
		"invalid request: receiver is the zero address",
		"invalid request: nonce is out of uint256 range",
		"invalid request: deadline is nil",
		"invalid request: deadline is out of uint256 range",
		"invalid request: owner is nil",
		"invalid request: shares is nil",
		"invalid request: receiver is nil",
		"invalid request: receiver is the zero address",
		"invalid request: nonce is nil",
		"invalid request: deadline is nil",
		"invalid request: deadline is out of uint256 range",
	}
	require.Len(t, errs, len(msgs))
	for i := range errs {
		require.ErrorIs(t, errs[i], bind.ErrInvalidRequest, i)
		require.EqualError(t, errs[i], msgs[i], i)
	}
}

func TestTokenizationSpokeIntentHashAndSignRejectEveryType(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	domain := NewTokenizationSpokeDomain(big.NewInt(43114), user)
	one := big.NewInt(1)
	deposit := NewTokenizedDepositIntent(user, one, user, one, one)
	mint := NewTokenizedMintIntent(user, one, user, one, one)
	withdraw := NewTokenizedWithdrawIntent(user, one, user, one, one)
	redeem := NewTokenizedRedeemIntent(user, one, user, one, one)

	_, err = mint.Hash(nil)
	require.EqualError(t, err, "aavev4: tokenizedMintIntent: hash: invalid request: domain is nil")
	_, err = withdraw.Hash(nil)
	require.EqualError(t, err, "aavev4: tokenizedWithdrawIntent: hash: invalid request: domain is nil")
	_, err = redeem.Hash(nil)
	require.EqualError(t, err, "aavev4: tokenizedRedeemIntent: hash: invalid request: domain is nil")

	_, err = deposit.Sign(domain, nil)
	require.ErrorIs(t, err, core.ErrSignerUnset)
	require.ErrorContains(t, err, "aavev4: tokenizedDepositIntent: sign: ")
	_, err = mint.Sign(domain, nil)
	require.ErrorIs(t, err, core.ErrSignerUnset)
	require.ErrorContains(t, err, "aavev4: tokenizedMintIntent: sign: ")
	_, err = redeem.Sign(domain, nil)
	require.ErrorIs(t, err, core.ErrSignerUnset)
	require.ErrorContains(t, err, "aavev4: tokenizedRedeemIntent: sign: ")

	_, err = mint.Sign(nil, key)
	require.EqualError(t, err, "aavev4: tokenizedMintIntent: hash: invalid request: domain is nil")
	_, err = withdraw.Sign(nil, key)
	require.EqualError(t, err, "aavev4: tokenizedWithdrawIntent: hash: invalid request: domain is nil")

	dh, err := deposit.Hash(domain)
	require.NoError(t, err)
	mh, err := mint.Hash(domain)
	require.NoError(t, err)
	wh, err := withdraw.Hash(domain)
	require.NoError(t, err)
	rh, err := redeem.Hash(domain)
	require.NoError(t, err)
	require.NotEqual(t, dh.String(), mh.String())
	require.NotEqual(t, wh.String(), rh.String())
	require.NotEqual(t, dh.String(), wh.String())
}
