package ethregistrar

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestReadsSendCallAndDecode(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xf633e7FC17e2bbE0D0965D18ec1821dcB754a3d3")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	owner := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	subregistry := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	resolver := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	token := types.MustNewAddressFromHex("0x240b0316Df57887DBBE58b586508b19e633a14aa")
	secret := [32]byte(types.MustNewHashFromHex("0x65462b0520ef7d3df61b9992ed3bea0c56ead753be7c8b3614e0ce01e4cac41b").Bytes())
	referrer := [32]byte(types.MustNewHashFromHex("0x9b6738edc3ab9b4f910c49b09c405b7ddfa1f5578bca3bd1864689c1c557e59e").Bytes())
	registration := NewRegistration("evmkit", owner, secret, subregistry, resolver, 31536000, referrer)
	opts := bind.NewCallOptions().WithFrom(from).WithBlock("0x1b4")

	isAvailableData, err := EncodeIsAvailable("evmkit")
	require.NoError(t, err)
	isRenewableData, err := EncodeIsRenewable("evmkit")
	require.NoError(t, err)
	graceData, err := EncodeGetRemainingGracePeriod("evmkit")
	require.NoError(t, err)
	registerPriceData, err := EncodeGetRegisterPrice("evmkit", 31536000, token)
	require.NoError(t, err)
	renewPriceData, err := EncodeGetRenewPrice("evmkit", 31536000, token)
	require.NoError(t, err)
	commitmentAtData, err := EncodeCommitmentAt(secret)
	require.NoError(t, err)
	makeCommitmentData, err := EncodeMakeCommitment(registration)
	require.NoError(t, err)
	registerData, err := EncodeRegister(registration, token)
	require.NoError(t, err)

	trueWord := "0x0000000000000000000000000000000000000000000000000000000000000001"
	graceWord := "0x000000000000000000000000000000000000000000000000000000000024ea00"
	addressWord := "0x0000000000000000000000008196665d4ca7488b6474a9ec8e7d2719fb42263a"

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   string
		call     func(e *ETHRegistrar) (any, error)
		want     string
	}{
		{
			"isAvailable",
			isAvailableData,
			trueWord,
			func(e *ETHRegistrar) (any, error) {
				return e.IsAvailable(t.Context(), opts, NewLabelRequest(contract, "evmkit"))
			},
			"true",
		},
		{
			"isRenewable",
			isRenewableData,
			"0x0000000000000000000000000000000000000000000000000000000000000000",
			func(e *ETHRegistrar) (any, error) {
				return e.IsRenewable(t.Context(), opts, NewLabelRequest(contract, "evmkit"))
			},
			"false",
		},
		{
			"getRemainingGracePeriod",
			graceData,
			graceWord,
			func(e *ETHRegistrar) (any, error) {
				return e.GetRemainingGracePeriod(t.Context(), opts, NewLabelRequest(contract, "evmkit"))
			},
			"2419200",
		},
		{
			"getRegisterPrice",
			registerPriceData,
			"0x00000000000000000000000000000000000000000000000000000000007a121500000000000000000000000000000000000000000000000000000000000004d2",
			func(e *ETHRegistrar) (any, error) {
				p, err := e.GetRegisterPrice(t.Context(), opts, NewPriceRequest(contract, "evmkit", 31536000, token))
				if err != nil {
					return nil, err
				}
				return fmt.Sprint(p.Base, " ", p.Premium), nil
			},
			"8000021 1234",
		},
		{
			"getRenewPrice",
			renewPriceData,
			"0x0000000000000000000000000000000000000000000000000000000000095d45",
			func(e *ETHRegistrar) (any, error) {
				return e.GetRenewPrice(t.Context(), opts, NewPriceRequest(contract, "evmkit", 31536000, token))
			},
			"613701",
		},
		{
			"commitmentAt",
			commitmentAtData,
			"0x000000000000000000000000000000000000000000000000000000006b153993",
			func(e *ETHRegistrar) (any, error) {
				return e.CommitmentAt(t.Context(), opts, NewCommitmentRequest(contract, secret))
			},
			"1796553107",
		},
		{
			"makeCommitment",
			makeCommitmentData,
			"0x7a8816ba8c7a54591f763ca94895dc39e0f2536dd05e4c2b47359fca9e165206",
			func(e *ETHRegistrar) (any, error) {
				return e.MakeCommitment(t.Context(), opts, NewMakeCommitmentRequest(contract, registration))
			},
			"0x7a8816ba8c7a54591f763ca94895dc39e0f2536dd05e4c2b47359fca9e165206",
		},
		{
			"callRegister",
			registerData,
			"0x3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000",
			func(e *ETHRegistrar) (any, error) {
				return e.CallRegister(t.Context(), opts, NewRegisterRequest(contract, registration, token))
			},
			"26561074693982588790181303877980380616157242561779433561062362624844986580992",
		},
		{
			"GRACE_PERIOD",
			EncodeGracePeriod(),
			graceWord,
			func(e *ETHRegistrar) (any, error) {
				return e.GracePeriod(t.Context(), opts, NewContractRequest(contract))
			},
			"2419200",
		},
		{
			"MIN_COMMITMENT_AGE",
			EncodeMinCommitmentAge(),
			"0x000000000000000000000000000000000000000000000000000000000000003c",
			func(e *ETHRegistrar) (any, error) {
				return e.MinCommitmentAge(t.Context(), opts, NewContractRequest(contract))
			},
			"60",
		},
		{
			"MAX_COMMITMENT_AGE",
			EncodeMaxCommitmentAge(),
			"0x0000000000000000000000000000000000000000000000000000000000015180",
			func(e *ETHRegistrar) (any, error) {
				return e.MaxCommitmentAge(t.Context(), opts, NewContractRequest(contract))
			},
			"86400",
		},
		{
			"MIN_REGISTER_DURATION",
			EncodeMinRegisterDuration(),
			graceWord,
			func(e *ETHRegistrar) (any, error) {
				return e.MinRegisterDuration(t.Context(), opts, NewContractRequest(contract))
			},
			"2419200",
		},
		{
			"MIN_RENEW_DURATION",
			EncodeMinRenewDuration(),
			trueWord,
			func(e *ETHRegistrar) (any, error) {
				return e.MinRenewDuration(t.Context(), opts, NewContractRequest(contract))
			},
			"1",
		},
		{
			"ETH_REGISTRY",
			EncodeETHRegistry(),
			addressWord,
			func(e *ETHRegistrar) (any, error) {
				return e.ETHRegistry(t.Context(), opts, NewContractRequest(contract))
			},
			"0x8196665D4ca7488B6474a9EC8E7d2719FB42263A",
		},
		{
			"BENEFICIARY",
			EncodeBeneficiary(),
			addressWord,
			func(e *ETHRegistrar) (any, error) {
				return e.Beneficiary(t.Context(), opts, NewContractRequest(contract))
			},
			"0x8196665D4ca7488B6474a9EC8E7d2719FB42263A",
		},
		{
			"rentPriceOracle",
			EncodeRentPriceOracle(),
			addressWord,
			func(e *ETHRegistrar) (any, error) {
				return e.RentPriceOracle(t.Context(), opts, NewContractRequest(contract))
			},
			"0x8196665D4ca7488B6474a9EC8E7d2719FB42263A",
		},
		{
			"owner",
			EncodeOwner(),
			addressWord,
			func(e *ETHRegistrar) (any, error) {
				return e.Owner(t.Context(), opts, NewContractRequest(contract))
			},
			"0x8196665D4ca7488B6474a9EC8E7d2719FB42263A",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				require.Len(t, params, 2)
				call, ok := params[0].(*rpc.CallArgs)
				require.True(t, ok)
				require.Equal(t, contract.String(), call.To)
				require.Equal(t, from.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x1b4", params[1])

				result, ok := e.Result.(*string)
				require.True(t, ok)
				*result = tc.result
				return nil
			}).Once()

			got, err := tc.call(New(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestSupportsInterfaceThroughEmbeddedERC165(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xf633e7FC17e2bbE0D0965D18ec1821dcB754a3d3")
	wantCall, err := erc165.EncodeSupportsInterface(IETHRegistrarID)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(wantCall), call.Data)
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Once()

	var client IETHRegistrar = New(c)
	ok, err := client.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(contract, IETHRegistrarID))
	require.NoError(t, err)
	require.True(t, ok)
}

func TestReadsMapRevertToSentinel(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xf633e7FC17e2bbE0D0965D18ec1821dcB754a3d3")
	owner := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	token := types.MustNewAddressFromHex("0x240b0316Df57887DBBE58b586508b19e633a14aa")
	registration := NewRegistration("evmkit", owner, [32]byte{1}, owner, owner, 31536000, [32]byte{})

	for _, tc := range []struct {
		name string
		data string
		call func(e *ETHRegistrar) (any, error)
		want error
	}{
		{
			"getRegisterPrice of a taken name",
			`"0x477707e800000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000007766974616c696b00000000000000000000000000000000000000000000000000"`,
			func(e *ETHRegistrar) (any, error) {
				return e.GetRegisterPrice(t.Context(), nil, NewPriceRequest(contract, "vitalik", 31536000, token))
			},
			ErrNameNotAvailable,
		},
		{
			"getRegisterPrice below the minimum duration",
			`"0xa096b844000000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000024ea00"`,
			func(e *ETHRegistrar) (any, error) {
				return e.GetRegisterPrice(t.Context(), nil, NewPriceRequest(contract, "evmkit", 10, token))
			},
			ErrDurationTooShort,
		},
		{
			"getRegisterPrice of an invalid label",
			`"0xdbfa2886000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000026162000000000000000000000000000000000000000000000000000000000000"`,
			func(e *ETHRegistrar) (any, error) {
				return e.GetRegisterPrice(t.Context(), nil, NewPriceRequest(contract, "ab", 31536000, token))
			},
			ErrNotValid,
		},
		{
			"getRenewPrice of an unregistered name",
			`"0x1caefaa00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000"`,
			func(e *ETHRegistrar) (any, error) {
				return e.GetRenewPrice(t.Context(), nil, NewPriceRequest(contract, "evmkit", 31536000, token))
			},
			ErrNameNotRenewable,
		},
		{
			"getRenewPrice in an unsupported token",
			`"0x02e2ae9e000000000000000000000000f633e7fc17e2bbe0d0965d18ec1821dcb754a3d3"`,
			func(e *ETHRegistrar) (any, error) {
				return e.GetRenewPrice(t.Context(), nil, NewPriceRequest(contract, "evmkit", 31536000, contract))
			},
			ErrPaymentTokenNotSupported,
		},
		{
			"callRegister before the commitment ages",
			`"0x6be614e365462b0520ef7d3df61b9992ed3bea0c56ead753be7c8b3614e0ce01e4cac41b000000000000000000000000000000000000000000000000000000006b1539cf000000000000000000000000000000000000000000000000000000006b153993"`,
			func(e *ETHRegistrar) (any, error) {
				return e.CallRegister(t.Context(), nil, NewRegisterRequest(contract, registration, token))
			},
			ErrCommitmentTooNew,
		},
		{
			"callRegister without allowance",
			`"0xfb8f41b2000000000000000000000000f633e7fc17e2bbe0d0965d18ec1821dcb754a3d3000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000007a1215"`,
			func(e *ETHRegistrar) (any, error) {
				return e.CallRegister(t.Context(), nil, NewRegisterRequest(contract, registration, token))
			},
			erc20.ErrInsufficientAllowance,
		},
		{
			"callRegister to the zero owner",
			`"0x49e27cff"`,
			func(e *ETHRegistrar) (any, error) {
				return e.CallRegister(t.Context(), nil, NewRegisterRequest(contract, registration, token))
			},
			ErrInvalidOwner,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(tc.data)}).Once()

			got, err := tc.call(New(c))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "ethregistrar: ")
			var rpcErr *rpc.ResponseError
			require.ErrorAs(t, err, &rpcErr)
			require.Nil(t, got)
		})
	}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x6be614e365462b0520ef7d3df61b9992ed3bea0c56ead753be7c8b3614e0ce01e4cac41b000000000000000000000000000000000000000000000000000000006b1539cf000000000000000000000000000000000000000000000000000000006b153993"`)}).Once()
	_, err := New(c).CallRegister(t.Context(), nil, NewRegisterRequest(contract, registration, token))
	tooNew, ok := errors.AsType[*CommitmentTooNewError](err)
	require.True(t, ok)
	require.Equal(t, uint64(1796553167), tooNew.ValidFrom)
	require.Equal(t, uint64(1796553107), tooNew.BlockTimestamp)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(errors.New("dial tcp: connection refused")).Once()
	available, err := New(c).IsAvailable(t.Context(), nil, NewLabelRequest(contract, "evmkit"))
	require.False(t, available)
	require.EqualError(t, err, "ethregistrar: isAvailable: dial tcp: connection refused")
	require.NotErrorIs(t, err, ErrUnknown)
}

func TestReadsRejectMalformedResult(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xf633e7FC17e2bbE0D0965D18ec1821dcB754a3d3")
	token := types.MustNewAddressFromHex("0x240b0316Df57887DBBE58b586508b19e633a14aa")

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex", "0x0100000000000000000000000000000000000000000000000000000000000000"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(4)
			e := New(c)

			seconds, err := e.GracePeriod(t.Context(), nil, NewContractRequest(contract))
			require.Error(t, err)
			require.Zero(t, seconds)

			price, err := e.GetRegisterPrice(t.Context(), nil, NewPriceRequest(contract, "evmkit", 1, token))
			require.Error(t, err)
			require.Nil(t, price)

			available, err := e.IsAvailable(t.Context(), nil, NewLabelRequest(contract, "evmkit"))
			require.Error(t, err)
			require.False(t, available)

			owner, err := e.Owner(t.Context(), nil, NewContractRequest(contract))
			require.Error(t, err)
			require.Nil(t, owner)
		})
	}
}

func TestMethodsRejectInvalidRequestsWithoutRPC(t *testing.T) {
	e := New(mocks.NewClient(t))
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	topts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))

	for _, tc := range []struct {
		name string
		call func() error
		want string
	}{
		{"isAvailable", func() error { _, err := e.IsAvailable(t.Context(), nil, &LabelRequest{}); return err }, "ethregistrar: isAvailable: invalid request: contract is nil"},
		{"isRenewable", func() error { _, err := e.IsRenewable(t.Context(), nil, &LabelRequest{}); return err }, "ethregistrar: isRenewable: invalid request: contract is nil"},
		{"getRemainingGracePeriod", func() error {
			_, err := e.GetRemainingGracePeriod(t.Context(), nil, &LabelRequest{})
			return err
		}, "ethregistrar: getRemainingGracePeriod: invalid request: contract is nil"},
		{"getRegisterPrice", func() error { _, err := e.GetRegisterPrice(t.Context(), nil, &PriceRequest{}); return err }, "ethregistrar: getRegisterPrice: invalid request: contract is nil"},
		{"getRenewPrice", func() error { _, err := e.GetRenewPrice(t.Context(), nil, &PriceRequest{}); return err }, "ethregistrar: getRenewPrice: invalid request: contract is nil"},
		{"commitmentAt", func() error { _, err := e.CommitmentAt(t.Context(), nil, &CommitmentRequest{}); return err }, "ethregistrar: commitmentAt: invalid request: contract is nil"},
		{"makeCommitment", func() error {
			_, err := e.MakeCommitment(t.Context(), nil, &MakeCommitmentRequest{})
			return err
		}, "ethregistrar: makeCommitment: invalid request: contract is nil"},
		{"gracePeriod", func() error { _, err := e.GracePeriod(t.Context(), nil, &ContractRequest{}); return err }, "ethregistrar: gracePeriod: invalid request: contract is nil"},
		{"minCommitmentAge", func() error { _, err := e.MinCommitmentAge(t.Context(), nil, &ContractRequest{}); return err }, "ethregistrar: minCommitmentAge: invalid request: contract is nil"},
		{"maxCommitmentAge", func() error { _, err := e.MaxCommitmentAge(t.Context(), nil, &ContractRequest{}); return err }, "ethregistrar: maxCommitmentAge: invalid request: contract is nil"},
		{"minRegisterDuration", func() error {
			_, err := e.MinRegisterDuration(t.Context(), nil, &ContractRequest{})
			return err
		}, "ethregistrar: minRegisterDuration: invalid request: contract is nil"},
		{"minRenewDuration", func() error { _, err := e.MinRenewDuration(t.Context(), nil, &ContractRequest{}); return err }, "ethregistrar: minRenewDuration: invalid request: contract is nil"},
		{"ethRegistry", func() error { _, err := e.ETHRegistry(t.Context(), nil, &ContractRequest{}); return err }, "ethregistrar: ethRegistry: invalid request: contract is nil"},
		{"beneficiary", func() error { _, err := e.Beneficiary(t.Context(), nil, &ContractRequest{}); return err }, "ethregistrar: beneficiary: invalid request: contract is nil"},
		{"rentPriceOracle", func() error { _, err := e.RentPriceOracle(t.Context(), nil, &ContractRequest{}); return err }, "ethregistrar: rentPriceOracle: invalid request: contract is nil"},
		{"owner", func() error { _, err := e.Owner(t.Context(), nil, &ContractRequest{}); return err }, "ethregistrar: owner: invalid request: contract is nil"},
		{"callRegister", func() error { _, err := e.CallRegister(t.Context(), nil, &RegisterRequest{}); return err }, "ethregistrar: callRegister: invalid request: contract is nil"},
		{"commit", func() error {
			signed, hash, err := e.Commit(t.Context(), topts, &CommitmentRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "ethregistrar: commit: invalid request: contract is nil"},
		{"register", func() error {
			signed, hash, err := e.Register(t.Context(), topts, &RegisterRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "ethregistrar: register: invalid request: contract is nil"},
		{"renew", func() error {
			signed, hash, err := e.Renew(t.Context(), topts, &RenewRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "ethregistrar: renew: invalid request: contract is nil"},
		{"renewBatch", func() error {
			signed, hash, err := e.RenewBatch(t.Context(), topts, &RenewBatchRequest{})
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "ethregistrar: renewBatch: invalid request: contract is nil"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	contract := types.MustNewAddressFromHex("0xf633e7FC17e2bbE0D0965D18ec1821dcB754a3d3")
	owner := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	token := types.MustNewAddressFromHex("0x240b0316Df57887DBBE58b586508b19e633a14aa")
	commitment := [32]byte(types.MustNewHashFromHex("0x7a8816ba8c7a54591f763ca94895dc39e0f2536dd05e4c2b47359fca9e165206").Bytes())
	registration := NewRegistration("evmkit", owner, [32]byte{1}, owner, owner, 31536000, [32]byte{2})
	renewData := []*RenewData{NewRenewData("evmkit", 31536000, [32]byte{}), NewRenewData("nick", 1, [32]byte{3})}

	commitData, err := EncodeCommit(commitment)
	require.NoError(t, err)
	registerData, err := EncodeRegister(registration, token)
	require.NoError(t, err)
	renewCalldata, err := EncodeRenew(renewData[0], token)
	require.NoError(t, err)
	renewBatchData, err := EncodeRenewBatch(renewData, token)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		send     func(e *ETHRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error)
	}{
		{
			"commit",
			commitData,
			func(e *ETHRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return e.Commit(t.Context(), opts, NewCommitmentRequest(contract, commitment))
			},
		},
		{
			"register",
			registerData,
			func(e *ETHRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return e.Register(t.Context(), opts, NewRegisterRequest(contract, registration, token))
			},
		},
		{
			"renew",
			renewCalldata,
			func(e *ETHRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return e.Renew(t.Context(), opts, NewRenewRequest(contract, renewData[0], token))
			},
		},
		{
			"renewBatch",
			renewBatchData,
			func(e *ETHRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return e.RenewBatch(t.Context(), opts, NewRenewBatchRequest(contract, renewData, token))
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(11155111)).
				WithNonce(7).
				WithGasLimit(300_000).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			var raw []byte
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				require.Len(t, params, 1)
				rawHex, ok := params[0].(string)
				require.True(t, ok)
				raw, err = encoding.Hex.Decode(rawHex)
				require.NoError(t, err)
				*e.Result.(*string) = core.Keccak256(raw).String()
				return nil
			}).Once()

			signed, hash, err := tc.send(New(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))
			require.Equal(t, uint64(7), signed.AddressNonce())

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(contract))
			require.Zero(t, dyn.Value.Sign())
			require.Zero(t, big.NewInt(11155111).Cmp(dyn.ChainID))
			require.Equal(t, tc.calldata, dyn.Data)
			from, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, from.Equal(sender))
		})
	}
}

func TestWritesMapEstimateRevertToSentinel(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	contract := types.MustNewAddressFromHex("0xf633e7FC17e2bbE0D0965D18ec1821dcB754a3d3")
	owner := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	token := types.MustNewAddressFromHex("0x240b0316Df57887DBBE58b586508b19e633a14aa")
	registration := NewRegistration("evmkit", owner, [32]byte{1}, owner, owner, 31536000, [32]byte{})

	for _, tc := range []struct {
		name string
		data string
		send func(e *ETHRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error)
		want error
	}{
		{
			"commit twice",
			"0x0a059d7165462b0520ef7d3df61b9992ed3bea0c56ead753be7c8b3614e0ce01e4cac41b",
			func(e *ETHRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return e.Commit(t.Context(), opts, NewCommitmentRequest(contract, [32]byte{1}))
			},
			ErrUnexpiredCommitmentExists,
		},
		{
			"register without commitment",
			"0x0cb9df3f65462b0520ef7d3df61b9992ed3bea0c56ead753be7c8b3614e0ce01e4cac41b0000000000000000000000000000000000000000000000000000000000015180000000000000000000000000000000000000000000000000000000006b153993",
			func(e *ETHRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return e.Register(t.Context(), opts, NewRegisterRequest(contract, registration, token))
			},
			ErrCommitmentTooOld,
		},
		{
			"register without allowance",
			"0xfb8f41b2000000000000000000000000f633e7fc17e2bbe0d0965d18ec1821dcb754a3d3000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000007a1215",
			func(e *ETHRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return e.Register(t.Context(), opts, NewRegisterRequest(contract, registration, token))
			},
			erc20.ErrInsufficientAllowance,
		},
		{
			"renew an unregistered name",
			"0x1caefaa00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000",
			func(e *ETHRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return e.Renew(t.Context(), opts, NewRenewRequest(contract, NewRenewData("evmkit", 1, [32]byte{}), token))
			},
			ErrNameNotRenewable,
		},
		{
			"renewBatch with zero duration",
			"0xa096b84400000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001",
			func(e *ETHRegistrar, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return e.RenewBatch(t.Context(), opts, NewRenewBatchRequest(contract, []*RenewData{NewRenewData("evmkit", 0, [32]byte{})}, token))
			},
			ErrDurationTooShort,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(11155111)).
				WithNonce(7).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			c := mocks.NewClient(t)
			c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
				require.Equal(t, 1, elems.Len())
				require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
				return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"` + tc.data + `"`)})
			}).Once()

			signed, hash, err := tc.send(New(c), bind.NewTransactOptions(key, tmpl))
			require.ErrorIs(t, err, tc.want)
			require.Nil(t, signed)
			require.Nil(t, hash)
		})
	}
}

func TestCallsPropagateContext(t *testing.T) {
	type marker struct{}
	ctx := context.WithValue(t.Context(), marker{}, "ethregistrar")
	contract := types.MustNewAddressFromHex("0xf633e7FC17e2bbE0D0965D18ec1821dcB754a3d3")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(got context.Context, e rpc.Element) error {
		require.Equal(t, "ethregistrar", got.Value(marker{}))
		if e.Method == rpc.MethodETHSendRawTransaction {
			raw, err := encoding.Hex.Decode(e.Params.([]any)[0].(string))
			require.NoError(t, err)
			*e.Result.(*string) = core.Keccak256(raw).String()
			return nil
		}
		*e.Result.(*string) = "0x000000000000000000000000000000000000000000000000000000000000003c"
		return nil
	}).Twice()

	age, err := New(c).MinCommitmentAge(ctx, nil, NewContractRequest(contract))
	require.NoError(t, err)
	require.Equal(t, uint64(60), age)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(1).
		WithGasLimit(60_000).
		WithGasFeeCap(big.NewInt(2)).
		WithGasTipCap(big.NewInt(1))
	_, _, err = New(c).Commit(ctx, bind.NewTransactOptions(key, tmpl), NewCommitmentRequest(contract, [32]byte{1}))
	require.NoError(t, err)
}

func TestWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	contract := types.MustNewAddressFromHex("0xf633e7FC17e2bbE0D0965D18ec1821dcB754a3d3")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(9).
		WithGasLimit(60_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	var raw []byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		if e.Method == rpc.MethodETHGetTransactionByHash {
			return nil
		}
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		return &rpc.ResponseError{Code: -32000, Message: "nonce too low"}
	}).Twice()

	signed, hash, err := New(c).Commit(t.Context(), bind.NewTransactOptions(key, tmpl), NewCommitmentRequest(contract, [32]byte{1}))
	require.ErrorContains(t, err, "ethregistrar: commit: ")
	require.ErrorContains(t, err, "nonce too low")
	require.NotErrorIs(t, err, ErrUnknown)
	require.Nil(t, hash)
	require.NotNil(t, signed)
	require.Equal(t, uint64(9), signed.AddressNonce())
	signedHash, err := signed.Hash()
	require.NoError(t, err)
	require.True(t, signedHash.Equal(core.Keccak256(raw)))
}
