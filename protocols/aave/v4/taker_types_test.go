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

func TestTakerPermitDomainTypehashesAndDigests(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	domain := NewTakerPositionManagerDomain(big.NewInt(43114), types.MustNewAddressFromHex("0x5A5A711560eb9293Ef6F4bc33CD8589b4A603D10"))
	sep, err := eip712.DomainSeparator(domain)
	require.NoError(t, err)
	require.Equal(t, "0xc84038ea7dea25901e6c874bef6cc539fc24e55b36b86bb531896539eb90b413", sep.String())
	require.Equal(t, "0x9e6642fd4c06a4c1a5e201f1e41c6b7892fcf06859c796b054c510b80e2a0a3f", withdrawPermitTypes.TypeHash("WithdrawPermit").String())
	require.Equal(t, "0x14236ea048da65ffb52a9b32a2c840f24ab374cc31f65faeb7877d22ceca144e", borrowPermitTypes.TypeHash("BorrowPermit").String())

	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	owner := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	spender := types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F")
	nonce, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	withdraw := NewWithdrawPermit(spoke, big.NewInt(7), owner, spender, big.NewInt(1_000_000), nonce, big.NewInt(1_800_000_000))
	digest, err := withdraw.Hash(domain)
	require.NoError(t, err)
	require.Equal(t, "0xce5df1b655c9c7dd741c0ea3f0ae9f2f813ab4789d57ba592c5953aa4af3bf47", digest.String())
	sig, err := withdraw.Sign(domain, key)
	require.NoError(t, err)
	require.Equal(t, "0x37d86dfd85116434a5d037448c81eed3047549b635084886be654c302d6f8d2a54075e130fbdbd6074e6f3ba6e33c22ed221f8fe0af3d6844ff2521a64d0429f1b", encoding.Hex.EncodePrefixed(sig.LegacyBytes()))

	borrow := NewBorrowPermit(spoke, big.NewInt(7), owner, spender, big.NewInt(1_000_000), nonce, big.NewInt(1_800_000_000))
	digest, err = borrow.Hash(domain)
	require.NoError(t, err)
	require.Equal(t, "0xc1a380496708338e46dfade98977df4bacd1c7f6b96d055ffc476645fcbcffb1", digest.String())
	sig, err = borrow.Sign(domain, key)
	require.NoError(t, err)
	require.Equal(t, "0xfeac74afa13200afc734fd83edb323aead6d4f37751697d7ed263b2492383acf66555ac48b21c50059dffa05d9979b69875320f591464df935bf9344bba67d171b", encoding.Hex.EncodePrefixed(sig.LegacyBytes()))

	_, err = borrow.Hash(nil)
	require.EqualError(t, err, "aavev4: borrowPermit: hash: invalid request: domain is nil")
	_, err = withdraw.Sign(domain, nil)
	require.ErrorContains(t, err, "aavev4: withdrawPermit: sign: ")
}

func TestTakerPermitsAndRequestsValidate(t *testing.T) {
	taker := types.MustNewAddressFromHex("0x6c044c0D3801499bCAbfAd458B70880bc518e9F7")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.NewAddressFromBytes(nil)
	one := big.NewInt(1)
	sig := []byte{1}

	require.NoError(t, NewWithdrawPermit(spoke, one, user, user, big.NewInt(0), one, one).Validate())
	require.NoError(t, NewApproveWithdrawWithSigRequest(taker, NewWithdrawPermit(spoke, one, user, user, MaxAmount(), one, one), sig).Validate())
	require.NoError(t, NewApproveBorrowWithSigRequest(taker, NewBorrowPermit(spoke, one, user, user, one, one, one), sig).Validate())

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"nil permit", (*BorrowPermit)(nil).Validate(), "invalid request: params are nil"},
		{"nil owner", NewWithdrawPermit(spoke, one, nil, user, one, one, one).Validate(), "invalid request: owner is nil"},
		{"zero spender", NewBorrowPermit(spoke, one, user, zero, one, one, one).Validate(), "invalid request: spender is the zero address"},
		{"negative amount", NewWithdrawPermit(spoke, one, user, user, big.NewInt(-1), one, one).Validate(), "invalid request: amount is out of uint256 range"},
		{"nil request", (*ApproveWithdrawWithSigRequest)(nil).Validate(), "invalid request: request is nil"},
		{"zero contract", NewApproveBorrowWithSigRequest(zero, NewBorrowPermit(spoke, one, user, user, one, one, one), sig).Validate(), "invalid request: contract is the zero address"},
		{"nil params", NewApproveWithdrawWithSigRequest(taker, nil, sig).Validate(), "invalid request: params are nil"},
		{"empty signature", NewApproveBorrowWithSigRequest(taker, NewBorrowPermit(spoke, one, user, user, one, one, one), nil).Validate(), "invalid request: signature is empty"},
	} {
		require.ErrorIs(t, tc.err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, tc.err, tc.want, tc.name)
	}
}
