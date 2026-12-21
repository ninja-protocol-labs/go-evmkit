package permissionedregistry

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestRequestConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	owner := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	registry := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	resolver := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	id := big.NewInt(7)
	roles := big.NewInt(0x1000000)

	require.Equal(t, &ContractRequest{Contract: contract}, NewContractRequest(contract))
	require.Equal(t, &LabelRequest{Contract: contract, Label: "evmkit"}, NewLabelRequest(contract, "evmkit"))
	require.Equal(t, &IDRequest{Contract: contract, ID: id}, NewIDRequest(contract, id))
	require.Equal(t, &NamerRequest{Contract: contract, Namer: owner}, NewNamerRequest(contract, owner))
	require.Equal(t, &RegisterRequest{Contract: contract, Label: "evmkit", Owner: owner, Registry: registry, Resolver: resolver, RoleBitmap: roles, Expiry: 1798973208}, NewRegisterRequest(contract, "evmkit", owner, registry, resolver, roles, 1798973208))
	require.Equal(t, &RenewRequest{Contract: contract, ID: id, NewExpiry: 1799059608}, NewRenewRequest(contract, id, 1799059608))
	require.Equal(t, &SetSubregistryRequest{Contract: contract, ID: id, Registry: registry}, NewSetSubregistryRequest(contract, id, registry))
	require.Equal(t, &SetResolverRequest{Contract: contract, ID: id, Resolver: resolver}, NewSetResolverRequest(contract, id, resolver))
	require.Equal(t, &SetParentRequest{Contract: contract, Parent: registry, Label: "eth"}, NewSetParentRequest(contract, registry, "eth"))
	require.Equal(t, &SetURIRequest{Contract: contract, URI: "https://ens.domains/{id}", Renderer: resolver}, NewSetURIRequest(contract, "https://ens.domains/{id}", resolver))
	require.Equal(t, &UnsafeTransferRequest{Contract: contract, To: owner, TokenID: id, Data: []byte{0x01}}, NewUnsafeTransferRequest(contract, owner, id, []byte{0x01}))
	require.Equal(t, &UnsafeBatchTransferRequest{Contract: contract, To: owner, TokenIDs: []*big.Int{id}, Data: nil}, NewUnsafeBatchTransferRequest(contract, owner, []*big.Int{id}, nil))
}

func TestResultAndEventConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	hash := types.MustNewHashFromHex("0xd3b1ae09d1d5c2d47ac5c0ba1ec5d1fc84e8a37c4e7ae3df1b4e70ab0d26dc27")

	require.Equal(t, &Parent{Registry: account, Label: "eth"}, NewParent(account, "eth"))
	require.Equal(t, &URIConfig{URI: "u", Renderer: account}, NewURIConfig("u", account))
	require.Equal(t, &State{Status: StatusReserved, Expiry: 9, LatestOwner: account, TokenID: big.NewInt(1), Resource: big.NewInt(2)}, NewState(StatusReserved, 9, account, big.NewInt(1), big.NewInt(2)))
	require.Equal(t, &RegistryCreatedEvent{Contract: contract}, NewRegistryCreatedEvent(contract))
	require.Equal(t, &LabelRegisteredEvent{Contract: contract, TokenID: big.NewInt(1), LabelHash: hash, Label: "evmkit", Owner: account, Expiry: 9, Sender: account}, NewLabelRegisteredEvent(contract, big.NewInt(1), hash, "evmkit", account, 9, account))
	require.Equal(t, &LabelReservedEvent{Contract: contract, TokenID: big.NewInt(1), LabelHash: hash, Label: "evmkit", Expiry: 9, Sender: account}, NewLabelReservedEvent(contract, big.NewInt(1), hash, "evmkit", 9, account))
	require.Equal(t, &LabelUnregisteredEvent{Contract: contract, TokenID: big.NewInt(1), Sender: account}, NewLabelUnregisteredEvent(contract, big.NewInt(1), account))
	require.Equal(t, &ExpiryUpdatedEvent{Contract: contract, TokenID: big.NewInt(1), NewExpiry: 9, Sender: account}, NewExpiryUpdatedEvent(contract, big.NewInt(1), 9, account))
	require.Equal(t, &SubregistryUpdatedEvent{Contract: contract, TokenID: big.NewInt(1), Subregistry: account, Sender: account}, NewSubregistryUpdatedEvent(contract, big.NewInt(1), account, account))
	require.Equal(t, &ResolverUpdatedEvent{Contract: contract, TokenID: big.NewInt(1), Resolver: account, Sender: account}, NewResolverUpdatedEvent(contract, big.NewInt(1), account, account))
	require.Equal(t, &URIUpdatedEvent{Contract: contract, URI: "u", Renderer: account, Sender: account}, NewURIUpdatedEvent(contract, "u", account, account))
	require.Equal(t, &TokenRegeneratedEvent{Contract: contract, OldTokenID: big.NewInt(1), NewTokenID: big.NewInt(2)}, NewTokenRegeneratedEvent(contract, big.NewInt(1), big.NewInt(2)))
	require.Equal(t, &ParentUpdatedEvent{Contract: contract, Parent: account, Label: "eth", Sender: account}, NewParentUpdatedEvent(contract, account, "eth", account))
	require.Equal(t, &TokenResourceEvent{Contract: contract, TokenID: big.NewInt(1), Resource: big.NewInt(2)}, NewTokenResourceEvent(contract, big.NewInt(1), big.NewInt(2)))
}

func TestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	id := big.NewInt(7)
	roles := big.NewInt(0)

	tests := []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"contract ok", NewContractRequest(contract), ""},
		{"contract nil request", (*ContractRequest)(nil), "invalid request: request is nil"},
		{"contract nil contract", NewContractRequest(nil), "invalid request: contract is nil"},

		{"label ok", NewLabelRequest(contract, "evmkit"), ""},
		{"label nil request", (*LabelRequest)(nil), "invalid request: request is nil"},
		{"label nil contract", NewLabelRequest(nil, "evmkit"), "invalid request: contract is nil"},
		{"label empty label", NewLabelRequest(contract, ""), "invalid request: label is empty"},

		{"id ok", NewIDRequest(contract, big.NewInt(0)), ""},
		{"id nil request", (*IDRequest)(nil), "invalid request: request is nil"},
		{"id nil contract", NewIDRequest(nil, id), "invalid request: contract is nil"},
		{"id nil id", NewIDRequest(contract, nil), "invalid request: id is nil"},

		{"namer ok", NewNamerRequest(contract, account), ""},
		{"namer nil request", (*NamerRequest)(nil), "invalid request: request is nil"},
		{"namer nil contract", NewNamerRequest(nil, account), "invalid request: contract is nil"},
		{"namer nil namer", NewNamerRequest(contract, nil), "invalid request: namer is nil"},

		{"register ok", NewRegisterRequest(contract, "evmkit", account, account, account, roles, 0), ""},
		{"register reserve ok", NewRegisterRequest(contract, "evmkit", types.ZeroAddress(), types.ZeroAddress(), types.ZeroAddress(), roles, 1), ""},
		{"register nil request", (*RegisterRequest)(nil), "invalid request: request is nil"},
		{"register nil contract", NewRegisterRequest(nil, "evmkit", account, account, account, roles, 1), "invalid request: contract is nil"},
		{"register empty label", NewRegisterRequest(contract, "", account, account, account, roles, 1), "invalid request: label is empty"},
		{"register nil owner", NewRegisterRequest(contract, "evmkit", nil, account, account, roles, 1), "invalid request: owner is nil"},
		{"register nil registry", NewRegisterRequest(contract, "evmkit", account, nil, account, roles, 1), "invalid request: registry is nil"},
		{"register nil resolver", NewRegisterRequest(contract, "evmkit", account, account, nil, roles, 1), "invalid request: resolver is nil"},
		{"register nil role bitmap", NewRegisterRequest(contract, "evmkit", account, account, account, nil, 1), "invalid request: role bitmap is nil"},

		{"renew ok", NewRenewRequest(contract, id, 0), ""},
		{"renew nil request", (*RenewRequest)(nil), "invalid request: request is nil"},
		{"renew nil contract", NewRenewRequest(nil, id, 1), "invalid request: contract is nil"},
		{"renew nil id", NewRenewRequest(contract, nil, 1), "invalid request: id is nil"},

		{"set subregistry ok", NewSetSubregistryRequest(contract, id, types.ZeroAddress()), ""},
		{"set subregistry nil request", (*SetSubregistryRequest)(nil), "invalid request: request is nil"},
		{"set subregistry nil contract", NewSetSubregistryRequest(nil, id, account), "invalid request: contract is nil"},
		{"set subregistry nil id", NewSetSubregistryRequest(contract, nil, account), "invalid request: id is nil"},
		{"set subregistry nil registry", NewSetSubregistryRequest(contract, id, nil), "invalid request: registry is nil"},

		{"set resolver ok", NewSetResolverRequest(contract, id, types.ZeroAddress()), ""},
		{"set resolver nil request", (*SetResolverRequest)(nil), "invalid request: request is nil"},
		{"set resolver nil contract", NewSetResolverRequest(nil, id, account), "invalid request: contract is nil"},
		{"set resolver nil id", NewSetResolverRequest(contract, nil, account), "invalid request: id is nil"},
		{"set resolver nil resolver", NewSetResolverRequest(contract, id, nil), "invalid request: resolver is nil"},

		{"set parent ok", NewSetParentRequest(contract, account, ""), ""},
		{"set parent nil request", (*SetParentRequest)(nil), "invalid request: request is nil"},
		{"set parent nil contract", NewSetParentRequest(nil, account, "eth"), "invalid request: contract is nil"},
		{"set parent nil parent", NewSetParentRequest(contract, nil, "eth"), "invalid request: parent is nil"},

		{"set uri ok", NewSetURIRequest(contract, "", account), ""},
		{"set uri nil request", (*SetURIRequest)(nil), "invalid request: request is nil"},
		{"set uri nil contract", NewSetURIRequest(nil, "u", account), "invalid request: contract is nil"},
		{"set uri nil renderer", NewSetURIRequest(contract, "u", nil), "invalid request: renderer is nil"},

		{"unsafe transfer ok", NewUnsafeTransferRequest(contract, account, id, nil), ""},
		{"unsafe transfer nil request", (*UnsafeTransferRequest)(nil), "invalid request: request is nil"},
		{"unsafe transfer nil contract", NewUnsafeTransferRequest(nil, account, id, nil), "invalid request: contract is nil"},
		{"unsafe transfer nil to", NewUnsafeTransferRequest(contract, nil, id, nil), "invalid request: to is nil"},
		{"unsafe transfer nil token id", NewUnsafeTransferRequest(contract, account, nil, nil), "invalid request: token id is nil"},

		{"unsafe batch transfer ok", NewUnsafeBatchTransferRequest(contract, account, []*big.Int{id, big.NewInt(8)}, nil), ""},
		{"unsafe batch transfer nil request", (*UnsafeBatchTransferRequest)(nil), "invalid request: request is nil"},
		{"unsafe batch transfer nil contract", NewUnsafeBatchTransferRequest(nil, account, []*big.Int{id}, nil), "invalid request: contract is nil"},
		{"unsafe batch transfer nil to", NewUnsafeBatchTransferRequest(contract, nil, []*big.Int{id}, nil), "invalid request: to is nil"},
		{"unsafe batch transfer nil token ids", NewUnsafeBatchTransferRequest(contract, account, nil, nil), "invalid request: token ids is empty"},
		{"unsafe batch transfer nil token id", NewUnsafeBatchTransferRequest(contract, account, []*big.Int{id, nil}, nil), "invalid request: token ids[1] is nil"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestTypedErrors(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	expired := NewLabelExpiredError(big.NewInt(7))
	require.Equal(t, &LabelExpiredError{TokenID: big.NewInt(7)}, expired)
	require.EqualError(t, expired, "label expired: token 7")
	require.ErrorIs(t, expired, ErrLabelExpired)

	reduce := NewCannotReduceExpiryError(20, 10)
	require.Equal(t, &CannotReduceExpiryError{OldExpiry: 20, NewExpiry: 10}, reduce)
	require.EqualError(t, reduce, "cannot reduce expiry: 10 < 20")
	require.ErrorIs(t, reduce, ErrCannotReduceExpiry)

	past := NewCannotSetPastExpiryError(5)
	require.Equal(t, &CannotSetPastExpiryError{Expiry: 5}, past)
	require.EqualError(t, past, "cannot set past expiry: 5")
	require.ErrorIs(t, past, ErrCannotSetPastExpiry)

	disallowed := NewTransferError(ErrTransferDisallowed, big.NewInt(7), account)
	require.Equal(t, &TransferError{Err: ErrTransferDisallowed, TokenID: big.NewInt(7), From: account}, disallowed)
	require.EqualError(t, disallowed, "transfer disallowed: token 7 from 0x1111111111111111111111111111111111111111")
	require.ErrorIs(t, disallowed, ErrTransferDisallowed)
	require.NotErrorIs(t, disallowed, ErrTransferUnsafeWithMultipleAssignees)

	wrapped := errors.Join(errors.New("outer"), disallowed)
	got, ok := errors.AsType[*TransferError](wrapped)
	require.True(t, ok)
	require.True(t, got.From.Equal(account))
}

func TestRequestsRejectOutOfRangeValues(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	owner := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	one := big.NewInt(1)
	top := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	over := new(big.Int).Lsh(big.NewInt(1), 256)

	for _, v := range []*big.Int{big.NewInt(-1), over} {
		for _, tc := range []struct {
			r   interface{ Validate() error }
			msg string
		}{
			{NewIDRequest(contract, v), "id"},
			{NewRegisterRequest(contract, "evmkit", owner, owner, owner, v, 1), "role bitmap"},
			{NewRenewRequest(contract, v, 1), "id"},
			{NewSetSubregistryRequest(contract, v, owner), "id"},
			{NewSetResolverRequest(contract, v, owner), "id"},
			{NewUnsafeTransferRequest(contract, owner, v, nil), "token id"},
			{NewUnsafeBatchTransferRequest(contract, owner, []*big.Int{one, v}, nil), "token ids[1]"},
		} {
			err := tc.r.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest, "%T %s", tc.r, v)
			require.EqualError(t, err, "invalid request: "+tc.msg+" is out of uint256 range", "%T %s", tc.r, v)
		}
	}
	for _, r := range []interface{ Validate() error }{
		NewIDRequest(contract, top),
		NewRegisterRequest(contract, "evmkit", owner, owner, owner, top, 1),
		NewRenewRequest(contract, top, 1),
		NewSetSubregistryRequest(contract, top, owner),
		NewSetResolverRequest(contract, top, owner),
		NewUnsafeTransferRequest(contract, owner, top, nil),
		NewUnsafeBatchTransferRequest(contract, owner, []*big.Int{one, top}, nil),
	} {
		require.NoError(t, r.Validate(), "%T", r)
	}
}
