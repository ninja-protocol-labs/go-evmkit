package v3

import (
	"bytes"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

func TestDebtTokenRequests(t *testing.T) {
	debt := types.MustNewAddressFromHex("0x562abf6562d6A2b165aDa02b5946bc3E7b4dD653")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	gateway := types.MustNewAddressFromHex("0x0568130e794429D2eEBC4dafE18f25Ff1a1ed8b6")
	sig, err := types.NewSignatureFromBytes(append(append(bytes.Repeat([]byte{0x11}, 32), bytes.Repeat([]byte{0x22}, 32)...), 27))
	require.NoError(t, err)
	amount := big.NewInt(1_000)
	deadline := big.NewInt(1_800_000_000)

	r := NewDebtTokenRequest(debt)
	require.Equal(t, &DebtTokenRequest{Contract: debt}, r)
	require.NoError(t, r.Validate())
	u := NewDebtTokenUserRequest(debt, user)
	require.Equal(t, &DebtTokenUserRequest{Contract: debt, User: user}, u)
	require.NoError(t, u.Validate())
	b := NewBorrowAllowanceRequest(debt, user, gateway)
	require.Equal(t, &BorrowAllowanceRequest{Contract: debt, FromUser: user, ToUser: gateway}, b)
	require.NoError(t, b.Validate())

	a := NewApproveDelegationRequest(debt, gateway, amount)
	require.Equal(t, &ApproveDelegationRequest{Contract: debt, Delegatee: gateway, Amount: amount}, a)
	require.NoError(t, a.Validate())
	require.NoError(t, NewApproveDelegationRequest(debt, gateway, big.NewInt(0)).Validate())
	require.NoError(t, NewApproveDelegationRequest(debt, gateway, MaxAmount()).Validate())

	rn := NewRenounceDelegationRequest(debt, user)
	require.Equal(t, &RenounceDelegationRequest{Contract: debt, Delegator: user}, rn)
	require.NoError(t, rn.Validate())

	d := NewDelegationWithSigRequest(debt, user, gateway, amount, deadline, sig)
	require.Equal(t, &DelegationWithSigRequest{Contract: debt, Delegator: user, Delegatee: gateway, Amount: amount, Deadline: deadline, Signature: sig}, d)
	require.NoError(t, d.Validate())
	require.NoError(t, NewDelegationWithSigRequest(debt, user, gateway, big.NewInt(0), big.NewInt(0), sig).Validate())

	e := NewBorrowAllowanceDelegatedEvent(debt, user, gateway, debt, amount)
	require.Equal(t, &BorrowAllowanceDelegatedEvent{Contract: debt, FromUser: user, ToUser: gateway, Asset: debt, Amount: amount}, e)

	w := NewDelegationWithSig(gateway, amount, big.NewInt(3), deadline)
	require.Equal(t, &DelegationWithSig{Delegatee: gateway, Value: amount, Nonce: big.NewInt(3), Deadline: deadline}, w)
}

func TestDebtTokenRequestsRejectInvalidInput(t *testing.T) {
	debt := types.MustNewAddressFromHex("0x562abf6562d6A2b165aDa02b5946bc3E7b4dD653")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	sig, err := types.NewSignatureFromBytes(append(append(bytes.Repeat([]byte{0x11}, 32), bytes.Repeat([]byte{0x22}, 32)...), 27))
	require.NoError(t, err)
	one := big.NewInt(1)
	deadline := big.NewInt(1_800_000_000)
	wide := new(big.Int).Lsh(big.NewInt(1), 256)

	var nilReq *DebtTokenRequest
	var nilUser *DebtTokenUserRequest
	var nilAllowance *BorrowAllowanceRequest
	var nilApprove *ApproveDelegationRequest
	var nilRenounce *RenounceDelegationRequest
	var nilWithSig *DelegationWithSigRequest
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"nil request", nilReq.Validate(), "invalid request: request is nil"},
		{"nil contract", NewDebtTokenRequest(nil).Validate(), "invalid request: contract is nil"},
		{"nil user request", nilUser.Validate(), "invalid request: request is nil"},
		{"user nil contract", NewDebtTokenUserRequest(nil, user).Validate(), "invalid request: contract is nil"},
		{"nil user", NewDebtTokenUserRequest(debt, nil).Validate(), "invalid request: user is nil"},
		{"nil allowance request", nilAllowance.Validate(), "invalid request: request is nil"},
		{"allowance nil contract", NewBorrowAllowanceRequest(nil, user, user).Validate(), "invalid request: contract is nil"},
		{"allowance nil fromUser", NewBorrowAllowanceRequest(debt, nil, user).Validate(), "invalid request: fromUser is nil"},
		{"allowance nil toUser", NewBorrowAllowanceRequest(debt, user, nil).Validate(), "invalid request: toUser is nil"},

		{"approve nil request", nilApprove.Validate(), "invalid request: request is nil"},
		{"approve nil contract", NewApproveDelegationRequest(nil, user, one).Validate(), "invalid request: contract is nil"},
		{"approve zero contract", NewApproveDelegationRequest(zero, user, one).Validate(), "invalid request: contract is the zero address"},
		{"approve nil delegatee", NewApproveDelegationRequest(debt, nil, one).Validate(), "invalid request: delegatee is nil"},
		{"approve zero delegatee", NewApproveDelegationRequest(debt, zero, one).Validate(), "invalid request: delegatee is the zero address"},
		{"approve nil amount", NewApproveDelegationRequest(debt, user, nil).Validate(), "invalid request: amount is nil"},
		{"approve negative amount", NewApproveDelegationRequest(debt, user, big.NewInt(-1)).Validate(), "invalid request: amount is out of uint256 range"},
		{"approve wide amount", NewApproveDelegationRequest(debt, user, wide).Validate(), "invalid request: amount is out of uint256 range"},

		{"renounce nil request", nilRenounce.Validate(), "invalid request: request is nil"},
		{"renounce nil contract", NewRenounceDelegationRequest(nil, user).Validate(), "invalid request: contract is nil"},
		{"renounce zero contract", NewRenounceDelegationRequest(zero, user).Validate(), "invalid request: contract is the zero address"},
		{"renounce nil delegator", NewRenounceDelegationRequest(debt, nil).Validate(), "invalid request: delegator is nil"},
		{"renounce zero delegator", NewRenounceDelegationRequest(debt, zero).Validate(), "invalid request: delegator is the zero address"},

		{"withSig nil request", nilWithSig.Validate(), "invalid request: request is nil"},
		{"withSig nil contract", NewDelegationWithSigRequest(nil, user, user, one, deadline, sig).Validate(), "invalid request: contract is nil"},
		{"withSig zero contract", NewDelegationWithSigRequest(zero, user, user, one, deadline, sig).Validate(), "invalid request: contract is the zero address"},
		{"withSig nil delegator", NewDelegationWithSigRequest(debt, nil, user, one, deadline, sig).Validate(), "invalid request: delegator is nil"},
		{"withSig zero delegator", NewDelegationWithSigRequest(debt, zero, user, one, deadline, sig).Validate(), "invalid request: delegator is the zero address"},
		{"withSig nil delegatee", NewDelegationWithSigRequest(debt, user, nil, one, deadline, sig).Validate(), "invalid request: delegatee is nil"},
		{"withSig zero delegatee", NewDelegationWithSigRequest(debt, user, zero, one, deadline, sig).Validate(), "invalid request: delegatee is the zero address"},
		{"withSig nil amount", NewDelegationWithSigRequest(debt, user, user, nil, deadline, sig).Validate(), "invalid request: amount is nil"},
		{"withSig negative amount", NewDelegationWithSigRequest(debt, user, user, big.NewInt(-1), deadline, sig).Validate(), "invalid request: amount is out of uint256 range"},
		{"withSig wide amount", NewDelegationWithSigRequest(debt, user, user, wide, deadline, sig).Validate(), "invalid request: amount is out of uint256 range"},
		{"withSig nil deadline", NewDelegationWithSigRequest(debt, user, user, one, nil, sig).Validate(), "invalid request: deadline is nil"},
		{"withSig negative deadline", NewDelegationWithSigRequest(debt, user, user, one, big.NewInt(-1), sig).Validate(), "invalid request: deadline is out of uint256 range"},
		{"withSig wide deadline", NewDelegationWithSigRequest(debt, user, user, one, wide, sig).Validate(), "invalid request: deadline is out of uint256 range"},
		{"withSig nil signature", NewDelegationWithSigRequest(debt, user, user, one, deadline, nil).Validate(), "invalid request: signature is nil or empty"},
		{"withSig empty signature", NewDelegationWithSigRequest(debt, user, user, one, deadline, &types.Signature{}).Validate(), "invalid request: signature is nil or empty"},
	} {
		require.ErrorIs(t, tc.err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, tc.err, tc.want, tc.name)
	}
}

func TestDelegationWithSigHashMatchesContractDigest(t *testing.T) {
	debt := types.MustNewAddressFromHex("0x562abf6562d6A2b165aDa02b5946bc3E7b4dD653")
	gateway := types.MustNewAddressFromHex("0x0568130e794429D2eEBC4dafE18f25Ff1a1ed8b6")
	domain := eip712.NewDomain("Aave Base Sepolia Variable Debt WETH", DelegationDomainVersion, big.NewInt(84532), debt, nil)

	separator, err := eip712.DomainSeparator(domain)
	require.NoError(t, err)
	require.Equal(t, "0x4d887c5744a917e2ccb846988ee4c0f119f3b8bb3c3052d5ab356f67f92ac54d", separator.String())
	require.Equal(t, "0x323db0410fecc107e39e2af5908671f4c8d106123b35a51501bb805c5fa36aa0", delegationTypes.TypeHash(delegationPrimaryType).String())

	digest, err := NewDelegationWithSig(gateway, big.NewInt(1_000_000_000_000_000), big.NewInt(3), big.NewInt(1_800_000_000)).Hash(domain)
	require.NoError(t, err)
	require.Equal(t, "0xc75d7a0fd64b57218812921a39a02b59e63c326e73530648e0bf202cf64770db", digest.String())

	other, err := NewDelegationWithSig(gateway, big.NewInt(1_000_000_000_000_000), big.NewInt(4), big.NewInt(1_800_000_000)).Hash(domain)
	require.NoError(t, err)
	require.False(t, other.Equal(digest))
}

func TestDelegationWithSigSignRecoversSigner(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xde1))
	require.NoError(t, err)
	debt := types.MustNewAddressFromHex("0x562abf6562d6A2b165aDa02b5946bc3E7b4dD653")
	gateway := types.MustNewAddressFromHex("0x0568130e794429D2eEBC4dafE18f25Ff1a1ed8b6")
	domain := eip712.NewDomain("Aave Base Sepolia Variable Debt WETH", DelegationDomainVersion, big.NewInt(84532), debt, nil)
	d := NewDelegationWithSig(gateway, big.NewInt(7), big.NewInt(0), big.NewInt(1_800_000_000))

	sig, err := d.Sign(domain, key)
	require.NoError(t, err)
	digest, err := d.Hash(domain)
	require.NoError(t, err)
	pub, err := sig.ECRecover(digest)
	require.NoError(t, err)
	require.True(t, core.PubkeyToAddress(pub).Equal(core.PubkeyToAddress(key.PublicKey())))
	require.Contains(t, []string{"27", "28"}, sig.LegacyV().String())

	var nilDelegation *DelegationWithSig
	h, err := nilDelegation.Hash(domain)
	require.Nil(t, h)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "aavev3: delegationWithSig hash: invalid request: delegation is nil")
	s, err := nilDelegation.Sign(domain, key)
	require.Nil(t, s)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)

	s, err = d.Sign(domain, nil)
	require.Nil(t, s)
	require.ErrorIs(t, err, core.ErrSignerUnset)
	require.ErrorContains(t, err, "aavev3: delegationWithSig sign: ")

	h, err = NewDelegationWithSig(nil, big.NewInt(7), big.NewInt(0), big.NewInt(1)).Hash(domain)
	require.Nil(t, h)
	require.ErrorContains(t, err, "aavev3: delegationWithSig hash: ")
	h, err = NewDelegationWithSig(gateway, big.NewInt(-1), big.NewInt(0), big.NewInt(1)).Hash(domain)
	require.Nil(t, h)
	require.ErrorContains(t, err, "aavev3: delegationWithSig hash: ")
	h, err = d.Hash(nil)
	require.Nil(t, h)
	require.ErrorContains(t, err, "aavev3: delegationWithSig hash: ")
}
