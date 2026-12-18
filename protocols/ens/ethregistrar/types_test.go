package ethregistrar

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestRequestConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xf633e7FC17e2bbE0D0965D18ec1821dcB754a3d3")
	owner := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	subregistry := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	resolver := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	token := types.MustNewAddressFromHex("0x240b0316Df57887DBBE58b586508b19e633a14aa")
	registration := NewRegistration("evmkit", owner, [32]byte{1}, subregistry, resolver, 31536000, [32]byte{2})
	renewData := NewRenewData("evmkit", 31536000, [32]byte{3})

	require.Equal(t, &ContractRequest{Contract: contract}, NewContractRequest(contract))
	require.Equal(t, &LabelRequest{Contract: contract, Label: "evmkit"}, NewLabelRequest(contract, "evmkit"))
	require.Equal(t, &PriceRequest{Contract: contract, Label: "evmkit", Duration: 31536000, PaymentToken: token}, NewPriceRequest(contract, "evmkit", 31536000, token))
	require.Equal(t, &CommitmentRequest{Contract: contract, Commitment: [32]byte{9}}, NewCommitmentRequest(contract, [32]byte{9}))
	require.Equal(t, &Registration{Label: "evmkit", Owner: owner, Secret: [32]byte{1}, Subregistry: subregistry, Resolver: resolver, Duration: 31536000, Referrer: [32]byte{2}}, registration)
	require.Equal(t, &MakeCommitmentRequest{Contract: contract, Registration: registration}, NewMakeCommitmentRequest(contract, registration))
	require.Equal(t, &RegisterRequest{Contract: contract, Registration: registration, PaymentToken: token}, NewRegisterRequest(contract, registration, token))
	require.Equal(t, &RenewData{Label: "evmkit", Duration: 31536000, Referrer: [32]byte{3}}, renewData)
	require.Equal(t, &RenewRequest{Contract: contract, RenewData: renewData, PaymentToken: token}, NewRenewRequest(contract, renewData, token))
	require.Equal(t, &RenewBatchRequest{Contract: contract, RenewData: []RenewData{*renewData}, PaymentToken: token}, NewRenewBatchRequest(contract, []RenewData{*renewData}, token))
}

func TestResultAndEventConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xf633e7FC17e2bbE0D0965D18ec1821dcB754a3d3")
	owner := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	token := types.MustNewAddressFromHex("0x240b0316Df57887DBBE58b586508b19e633a14aa")
	hash := types.MustNewHashFromHex("0x7a8816ba8c7a54591f763ca94895dc39e0f2536dd05e4c2b47359fca9e165206")

	require.Equal(t, &RegisterPrice{Base: big.NewInt(1), Premium: big.NewInt(2)}, NewRegisterPrice(big.NewInt(1), big.NewInt(2)))
	require.Equal(t, &CommitmentMadeEvent{Contract: contract, Commitment: hash}, NewCommitmentMadeEvent(contract, hash))
	require.Equal(t, &NameRegisteredEvent{Contract: contract, TokenID: big.NewInt(7), Label: "evmkit", Owner: owner, Subregistry: owner, Resolver: owner, Duration: 9, PaymentToken: token, Referrer: hash, Base: big.NewInt(1), Premium: big.NewInt(2)}, NewNameRegisteredEvent(contract, big.NewInt(7), "evmkit", owner, owner, owner, 9, token, hash, big.NewInt(1), big.NewInt(2)))
	require.Equal(t, &NameRenewedEvent{Contract: contract, TokenID: big.NewInt(7), Label: "evmkit", Duration: 9, NewExpiry: 10, PaymentToken: token, Referrer: hash, Amount: big.NewInt(3)}, NewNameRenewedEvent(contract, big.NewInt(7), "evmkit", 9, 10, token, hash, big.NewInt(3)))
	require.Equal(t, &RentPriceOracleUpdatedEvent{Contract: contract, Oracle: owner}, NewRentPriceOracleUpdatedEvent(contract, owner))
}

func TestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xf633e7FC17e2bbE0D0965D18ec1821dcB754a3d3")
	owner := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	token := types.MustNewAddressFromHex("0x240b0316Df57887DBBE58b586508b19e633a14aa")
	registration := NewRegistration("evmkit", owner, [32]byte{}, owner, owner, 1, [32]byte{})
	renewData := NewRenewData("evmkit", 1, [32]byte{})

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

		{"price ok", NewPriceRequest(contract, "evmkit", 0, token), ""},
		{"price nil request", (*PriceRequest)(nil), "invalid request: request is nil"},
		{"price nil contract", NewPriceRequest(nil, "evmkit", 1, token), "invalid request: contract is nil"},
		{"price empty label", NewPriceRequest(contract, "", 1, token), "invalid request: label is empty"},
		{"price nil payment token", NewPriceRequest(contract, "evmkit", 1, nil), "invalid request: payment token is nil"},

		{"commitment ok", NewCommitmentRequest(contract, [32]byte{}), ""},
		{"commitment nil request", (*CommitmentRequest)(nil), "invalid request: request is nil"},
		{"commitment nil contract", NewCommitmentRequest(nil, [32]byte{1}), "invalid request: contract is nil"},

		{"registration ok", registration, ""},
		{"registration zero duration ok", NewRegistration("evmkit", owner, [32]byte{}, owner, owner, 0, [32]byte{}), ""},
		{"registration nil", (*Registration)(nil), "invalid request: registration is nil"},
		{"registration empty label", NewRegistration("", owner, [32]byte{}, owner, owner, 1, [32]byte{}), "invalid request: label is empty"},
		{"registration nil owner", NewRegistration("evmkit", nil, [32]byte{}, owner, owner, 1, [32]byte{}), "invalid request: owner is nil or zero"},
		{"registration zero owner", NewRegistration("evmkit", types.ZeroAddress(), [32]byte{}, owner, owner, 1, [32]byte{}), "invalid request: owner is nil or zero"},
		{"registration zero subregistry and resolver ok", NewRegistration("evmkit", owner, [32]byte{}, types.ZeroAddress(), types.ZeroAddress(), 1, [32]byte{}), ""},
		{"registration nil subregistry", NewRegistration("evmkit", owner, [32]byte{}, nil, owner, 1, [32]byte{}), "invalid request: subregistry is nil"},
		{"registration nil resolver", NewRegistration("evmkit", owner, [32]byte{}, owner, nil, 1, [32]byte{}), "invalid request: resolver is nil"},

		{"makeCommitment ok", NewMakeCommitmentRequest(contract, registration), ""},
		{"makeCommitment nil request", (*MakeCommitmentRequest)(nil), "invalid request: request is nil"},
		{"makeCommitment nil contract", NewMakeCommitmentRequest(nil, registration), "invalid request: contract is nil"},
		{"makeCommitment nil registration", NewMakeCommitmentRequest(contract, nil), "invalid request: registration is nil"},
		{"makeCommitment invalid registration", NewMakeCommitmentRequest(contract, NewRegistration("evmkit", owner, [32]byte{}, owner, nil, 1, [32]byte{})), "invalid request: resolver is nil"},

		{"register ok", NewRegisterRequest(contract, registration, token), ""},
		{"register nil request", (*RegisterRequest)(nil), "invalid request: request is nil"},
		{"register nil contract", NewRegisterRequest(nil, registration, token), "invalid request: contract is nil"},
		{"register nil registration", NewRegisterRequest(contract, nil, token), "invalid request: registration is nil"},
		{"register invalid registration", NewRegisterRequest(contract, NewRegistration("evmkit", nil, [32]byte{}, owner, owner, 1, [32]byte{}), token), "invalid request: owner is nil or zero"},
		{"register zero owner", NewRegisterRequest(contract, NewRegistration("evmkit", types.ZeroAddress(), [32]byte{}, owner, owner, 1, [32]byte{}), token), "invalid request: owner is nil or zero"},
		{"register nil payment token", NewRegisterRequest(contract, registration, nil), "invalid request: payment token is nil"},

		{"renew ok", NewRenewRequest(contract, renewData, token), ""},
		{"renew nil request", (*RenewRequest)(nil), "invalid request: request is nil"},
		{"renew nil contract", NewRenewRequest(nil, renewData, token), "invalid request: contract is nil"},
		{"renew nil renew data", NewRenewRequest(contract, nil, token), "invalid request: renew data is nil"},
		{"renew empty label", NewRenewRequest(contract, NewRenewData("", 1, [32]byte{}), token), "invalid request: label is empty"},
		{"renew nil payment token", NewRenewRequest(contract, renewData, nil), "invalid request: payment token is nil"},

		{"renewBatch ok", NewRenewBatchRequest(contract, []RenewData{*renewData, *renewData}, token), ""},
		{"renewBatch nil request", (*RenewBatchRequest)(nil), "invalid request: request is nil"},
		{"renewBatch nil contract", NewRenewBatchRequest(nil, []RenewData{*renewData}, token), "invalid request: contract is nil"},
		{"renewBatch nil list", NewRenewBatchRequest(contract, nil, token), "invalid request: renew data is empty"},
		{"renewBatch empty list", NewRenewBatchRequest(contract, []RenewData{}, token), "invalid request: renew data is empty"},
		{"renewBatch zero entry", NewRenewBatchRequest(contract, []RenewData{*renewData, {}}, token), "invalid request: renew data[1] label is empty"},
		{"renewBatch empty label", NewRenewBatchRequest(contract, []RenewData{*renewData, *NewRenewData("", 1, [32]byte{})}, token), "invalid request: renew data[1] label is empty"},
		{"renewBatch zero before empty label", NewRenewBatchRequest(contract, []RenewData{{}, *NewRenewData("", 1, [32]byte{})}, token), "invalid request: renew data[0] label is empty"},
		{"renewBatch nil payment token", NewRenewBatchRequest(contract, []RenewData{*renewData}, nil), "invalid request: payment token is nil"},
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
	commitment := [32]byte{0xab}

	tooNew := NewCommitmentTooNewError(commitment, 160, 100)
	require.Equal(t, &CommitmentTooNewError{Commitment: commitment, ValidFrom: 160, BlockTimestamp: 100}, tooNew)
	require.EqualError(t, tooNew, "commitment too new: 0xab00000000000000000000000000000000000000000000000000000000000000 valid from 160, block time 100")
	require.ErrorIs(t, tooNew, ErrCommitmentTooNew)
	require.NotErrorIs(t, tooNew, ErrCommitmentTooOld)

	tooOld := NewCommitmentTooOldError(commitment, 86400, 90000)
	require.Equal(t, &CommitmentTooOldError{Commitment: commitment, ValidTo: 86400, BlockTimestamp: 90000}, tooOld)
	require.EqualError(t, tooOld, "commitment too old: 0xab00000000000000000000000000000000000000000000000000000000000000 valid to 86400, block time 90000")
	require.ErrorIs(t, tooOld, ErrCommitmentTooOld)
	require.NotErrorIs(t, tooOld, ErrCommitmentTooNew)

	short := NewDurationTooShortError(10, 2419200)
	require.Equal(t, &DurationTooShortError{Duration: 10, MinDuration: 2419200}, short)
	require.EqualError(t, short, "duration too short: 10 < 2419200")
	require.ErrorIs(t, short, ErrDurationTooShort)

	wrapped := errors.Join(errors.New("outer"), tooNew)
	got, ok := errors.AsType[*CommitmentTooNewError](wrapped)
	require.True(t, ok)
	require.Equal(t, uint64(160), got.ValidFrom)
}
