package merkl

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestClaimLeafHashAndVerifyMatchBase(t *testing.T) {
	amount, ok := new(big.Int).SetString("8890748423144751199811", 10)
	require.True(t, ok)
	root := types.MustNewHashFromHex("0x4b71180d2c197c764795db3810e7f7a326774be7bec575197f883e34a19cb917")
	leaf := NewClaimLeaf(
		types.MustNewAddressFromHex("0x804528Cbf2D6d27f3B0b35BDDd7CBaFBE06e83BA"),
		types.MustNewAddressFromHex("0x2c71f70e2Ec720AE061Ae7E0316fC9654d94f417"),
		amount,
		[]types.Hash{
			*types.MustNewHashFromHex("0x17bed8ed070f1361cfdb01481c8da6280e81816c128ebfed062f68d66e55e07a"),
			*types.MustNewHashFromHex("0x9500ea6dae0b59d39b0697301cc4c629650900e0238415e9feebeb43de3a7773"),
			*types.MustNewHashFromHex("0x6e71158c830bd6ecc405d24e78b043fc0c77da68627473779c1226b6647fc773"),
			*types.MustNewHashFromHex("0xac0e6681c89fcf098486558bb9877e0644960879590e33f25d590675c0381c29"),
			*types.MustNewHashFromHex("0xf1aadbde94c6a5c6b74d67d606aae93747331a81b3adae53000517ea9a160c98"),
			*types.MustNewHashFromHex("0x2d084c9d6a863bdbc7fa9d16f48b8a92d31c7f060bfd803e7a9e89ac3fd09309"),
			*types.MustNewHashFromHex("0x82688266a5ca3b2a02c349c558f960f1ae203cd70b2ceaa899e45f37faa28503"),
			*types.MustNewHashFromHex("0xec05dbbc94254336b2e01dfb49c2528c0f5f8623790472fea465966f9a339e6c"),
			*types.MustNewHashFromHex("0x808b178d11ad3948d10f31202a66eb4eafb36bfd63dfb939e66426505b034a77"),
			*types.MustNewHashFromHex("0x1b96026b5dcaab9151a46cf06201e881aa5e112088586a6ef4bb0eeaf0e0e4f2"),
			*types.MustNewHashFromHex("0x2c60f2d30a982afc0fbf0836c2528a9e0f5e2aea521b9a43001590d7c2c068b5"),
			*types.MustNewHashFromHex("0x72c172351ea87cf6201c46baef852aecd5d965b7995568a95d46505ebcd8039f"),
			*types.MustNewHashFromHex("0x22bc2e5950aabc8c916ae051847e8bc80e03c7001923212b95b5a37bb3618fd2"),
			*types.MustNewHashFromHex("0xa82babe78d4bdad52f6b6a840eb62f2b01aa12a0abca22e1be9363d13093e696"),
			*types.MustNewHashFromHex("0xc55fb166e4d895030875965b707870bf9a9c0cbfd6bcf3a27987972a7a6dd2ce"),
			*types.MustNewHashFromHex("0x211918eeb09b85663d758ff1ee831ba341749b8a2f4091ba8565e0ce8ed94682"),
			*types.MustNewHashFromHex("0x6881c465479a2c8dd9285fba1e51d72aba3de3d146bf2410893cf1fa49823836"),
			*types.MustNewHashFromHex("0xd6659e09815349a363dba1c4e712dc01277ca347935e6939cf275a62e6ca6c3b"),
			*types.MustNewHashFromHex("0x58e74c9bbca6557e50135dbfb7bedc11841aac4879df2b3567146c74ba6d7a8d"),
			*types.MustNewHashFromHex("0x71da09d86f8f2c97045f05cf6346b5f99cf3ed4fc8aa1b99f485fd15c65c1f60"),
		},
	)

	hash, err := leaf.Hash()
	require.NoError(t, err)
	require.Equal(t, "0x17bed7f43a8c170f03ac88de4f8b50f3dab74e57a4ea6ea91d94f48a32248c6b", hash.String())

	valid, err := leaf.Verify(root)
	require.NoError(t, err)
	require.True(t, valid)

	stale, err := leaf.Verify(types.MustNewHashFromHex("0xba031e38e4b6e480a002d86b2d06ab26d01fe3c98254613fbfc576ba65ff8ff7"))
	require.NoError(t, err)
	require.False(t, stale)

	tampered := NewClaimLeaf(leaf.User, leaf.Token, new(big.Int).Add(amount, big.NewInt(1)), leaf.Proof)
	valid, err = tampered.Verify(root)
	require.NoError(t, err)
	require.False(t, valid)

	_, err = leaf.Verify(types.NewHashFromBytes(nil))
	require.ErrorIs(t, err, ErrInvalidUninitializedRoot)
	_, err = leaf.Verify(nil)
	require.ErrorIs(t, err, ErrInvalidUninitializedRoot)

	single := NewClaimLeaf(leaf.User, leaf.Token, amount, nil)
	singleHash, err := single.Hash()
	require.NoError(t, err)
	valid, err = single.Verify(singleHash)
	require.NoError(t, err)
	require.True(t, valid)
}

func TestDistributorRequestsValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x3Ef3D8bA38EBe18DB133cEc108f4D14CE00Dd9Ae")
	user := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	token := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	zero := types.ZeroAddress()
	one := big.NewInt(1)
	leaf := NewClaimLeaf(user, token, one, nil)
	uint208Max := new(big.Int).Sub(new(big.Int).Lsh(one, 208), one)

	for _, tc := range []struct {
		name string
		err  error
		msg  string
	}{
		{"nil distributor", (*DistributorRequest)(nil).Validate(), "invalid request: request is nil"},
		{"distributor contract", NewDistributorRequest(nil).Validate(), "invalid request: contract is nil"},
		{"user token user", NewUserTokenRequest(contract, nil, token).Validate(), "invalid request: user is nil"},
		{"user token token", NewUserTokenRequest(contract, user, nil).Validate(), "invalid request: token is nil"},
		{"operator user", NewOperatorRequest(contract, zero, user).Validate(), "invalid request: user is nil or the zero address"},
		{"operator operator", NewOperatorRequest(contract, user, nil).Validate(), "invalid request: operator is nil"},
		{"main operator operator", NewMainOperatorRequest(contract, nil, token).Validate(), "invalid request: operator is nil"},
		{"main operator token", NewMainOperatorRequest(contract, user, nil).Validate(), "invalid request: token is nil"},
		{"claim empty", NewClaimRequest(contract, nil).Validate(), "invalid request: leaves is empty"},
		{"claim contract", NewClaimRequest(nil, []ClaimLeaf{*leaf}).Validate(), "invalid request: contract is nil"},
		{"claim user", NewClaimRequest(contract, []ClaimLeaf{*leaf, *NewClaimLeaf(zero, token, one, nil)}).Validate(), "leaves[1]: invalid request: user is nil or the zero address"},
		{"claim token", NewClaimRequest(contract, []ClaimLeaf{*NewClaimLeaf(user, nil, one, nil)}).Validate(), "leaves[0]: invalid request: token is nil or the zero address"},
		{"claim amount nil", NewClaimRequest(contract, []ClaimLeaf{*NewClaimLeaf(user, token, nil, nil)}).Validate(), "leaves[0]: invalid request: amount <nil> is nil or not a uint208"},
		{"claim amount wide", NewClaimRequest(contract, []ClaimLeaf{*NewClaimLeaf(user, token, new(big.Int).Lsh(one, 208), nil)}).Validate(), "leaves[0]: invalid request: amount 411376139330301510538742295639337626245683966408394965837152256 is nil or not a uint208"},
		{"claim amount negative", NewClaimRequest(contract, []ClaimLeaf{*NewClaimLeaf(user, token, big.NewInt(-1), nil)}).Validate(), "leaves[0]: invalid request: amount -1 is nil or not a uint208"},
		{"with recipient empty", NewClaimWithRecipientRequest(contract, nil).Validate(), "invalid request: leaves is empty"},
		{"with recipient recipient", NewClaimWithRecipientRequest(contract, []RecipientClaimLeaf{*NewRecipientClaimLeaf(leaf, nil, nil)}).Validate(), "leaves[0]: invalid request: recipient is nil"},
		{"with recipient leaf", NewClaimWithRecipientRequest(contract, []RecipientClaimLeaf{*NewRecipientClaimLeaf(NewClaimLeaf(user, token, nil, nil), zero, nil)}).Validate(), "leaves[0]: invalid request: amount <nil> is nil or not a uint208"},
		{"set recipient recipient", NewSetClaimRecipientRequest(contract, nil, token).Validate(), "invalid request: recipient is nil"},
		{"set recipient token", NewSetClaimRecipientRequest(contract, user, nil).Validate(), "invalid request: token is nil"},
		{"nil leaf", (*ClaimLeaf)(nil).Validate(), "invalid request: leaf is nil"},
		{"nil recipient leaf", (*RecipientClaimLeaf)(nil).Validate(), "invalid request: leaf is nil"},
	} {
		require.ErrorIs(t, tc.err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, tc.err, tc.msg, tc.name)
	}

	for name, err := range map[string]error{
		"distributor":         NewDistributorRequest(contract).Validate(),
		"user token":          NewUserTokenRequest(contract, user, zero).Validate(),
		"operator any sender": NewOperatorRequest(contract, user, zero).Validate(),
		"main operator all":   NewMainOperatorRequest(contract, user, zero).Validate(),
		"claim max":           NewClaimRequest(contract, []ClaimLeaf{*NewClaimLeaf(user, token, uint208Max, nil)}).Validate(),
		"with recipient zero": NewClaimWithRecipientRequest(contract, []RecipientClaimLeaf{*NewRecipientClaimLeaf(leaf, zero, nil)}).Validate(),
		"set recipient clear": NewSetClaimRecipientRequest(contract, zero, zero).Validate(),
	} {
		require.NoError(t, err, name)
	}
}
