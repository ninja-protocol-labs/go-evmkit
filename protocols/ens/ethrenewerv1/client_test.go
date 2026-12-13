package ethrenewerv1

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/ethregistrar"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5313"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestReadsSendCallAndDecode(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xf2ece44980778966b8a0fccb3a9e339440f6e045")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	token := types.MustNewAddressFromHex("0x240b0316Df57887DBBE58b586508b19e633a14aa")
	opts := bind.NewCallOptions().WithFrom(from).WithBlock("0x1b4")

	for _, tc := range []struct {
		name     string
		calldata string
		result   string
		call     func(r *ETHRenewerV1) (any, error)
		want     string
	}{
		{
			"isRenewable",
			"0x130d6f00000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000047465737400000000000000000000000000000000000000000000000000000000",
			"0x0000000000000000000000000000000000000000000000000000000000000001",
			func(r *ETHRenewerV1) (any, error) {
				return r.IsRenewable(t.Context(), opts, ethregistrar.NewLabelRequest(contract, "test"))
			},
			"true",
		},
		{
			"getRemainingGracePeriod",
			"0x802295ef000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000047465737400000000000000000000000000000000000000000000000000000000",
			"0x0000000000000000000000000000000000000000000000000000000000000e10",
			func(r *ETHRenewerV1) (any, error) {
				return r.GetRemainingGracePeriod(t.Context(), opts, ethregistrar.NewLabelRequest(contract, "test"))
			},
			"3600",
		},
		{
			"getRenewPrice",
			"0xddf0effc00000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000015180000000000000000000000000240b0316df57887dbbe58b586508b19e633a14aa00000000000000000000000000000000000000000000000000000000000000047465737400000000000000000000000000000000000000000000000000000000",
			"0x000000000000000000000000000000000000000000000000000000000006b055",
			func(r *ETHRenewerV1) (any, error) {
				return r.GetRenewPrice(t.Context(), opts, ethregistrar.NewPriceRequest(contract, "test", 86400, token))
			},
			"438357",
		},
		{
			"gracePeriod",
			"0xc1a287e2",
			"0x000000000000000000000000000000000000000000000000000000000076a701",
			func(r *ETHRenewerV1) (any, error) {
				return r.GracePeriod(t.Context(), opts, ethregistrar.NewContractRequest(contract))
			},
			"7776001",
		},
		{
			"minRenewDuration",
			"0x307a64a5",
			"0x0000000000000000000000000000000000000000000000000000000000000001",
			func(r *ETHRenewerV1) (any, error) {
				return r.MinRenewDuration(t.Context(), opts, ethregistrar.NewContractRequest(contract))
			},
			"1",
		},
		{
			"ethRegistry",
			"0x47500708",
			"0x000000000000000000000000d4ebcbbdf463c9c45784603db0ddd499bc44a8b4",
			func(r *ETHRenewerV1) (any, error) {
				return r.ETHRegistry(t.Context(), opts, ethregistrar.NewContractRequest(contract))
			},
			"0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4",
		},
		{
			"beneficiary",
			"0x2f99c6cc",
			"0x00000000000000000000000084d3a426d4e12e955d1df95db0b24fe26afe39d3",
			func(r *ETHRenewerV1) (any, error) {
				return r.Beneficiary(t.Context(), opts, ethregistrar.NewContractRequest(contract))
			},
			"0x84D3a426D4E12E955d1DF95db0B24fe26afE39D3",
		},
		{
			"rentPriceOracle",
			"0x7b39ba16",
			"0x0000000000000000000000008196665d4ca7488b6474a9ec8e7d2719fb42263a",
			func(r *ETHRenewerV1) (any, error) {
				return r.RentPriceOracle(t.Context(), opts, ethregistrar.NewContractRequest(contract))
			},
			"0x8196665D4ca7488B6474a9EC8E7d2719FB42263A",
		},
		{
			"nameWrapper",
			"0x192cf07d",
			"0x0000000000000000000000000635513f179d50a207757e05759cbd106d7dfce8",
			func(r *ETHRenewerV1) (any, error) {
				return r.NameWrapper(t.Context(), opts, ethregistrar.NewContractRequest(contract))
			},
			"0x0635513f179D50A207757E05759CbD106d7dFcE8",
		},
		{
			"baseRegistrar",
			"0xcd93adf5",
			"0x00000000000000000000000057f1887a8bf19b14fc0df6fd9b2acc9af147ea85",
			func(r *ETHRenewerV1) (any, error) {
				return r.BaseRegistrar(t.Context(), opts, ethregistrar.NewContractRequest(contract))
			},
			"0x57f1887a8BF19b14fC0dF6Fd9B2acc9Af147eA85",
		},
		{
			"wrappedController",
			"0xdba10021",
			"0x000000000000000000000000fed6a969aaa60e4961fcd3ebf1a2e8913ac65b72",
			func(r *ETHRenewerV1) (any, error) {
				return r.WrappedController(t.Context(), opts, ethregistrar.NewContractRequest(contract))
			},
			"0xFED6a969AaA60E4961FCD3EBF1A2e8913ac65B72",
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
				require.Equal(t, tc.calldata, call.Data)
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

func TestSimulationsSendCallAndReturnNil(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xf2ece44980778966b8a0fccb3a9e339440f6e045")
	from := types.MustNewAddressFromHex("0x6667c8dc9fbfec411e7c1ee2b24de960149f930f")
	token := types.MustNewAddressFromHex("0x240b0316Df57887DBBE58b586508b19e633a14aa")
	opts := bind.NewCallOptions().WithFrom(from)

	for _, tc := range []struct {
		name     string
		calldata string
		call     func(r *ETHRenewerV1) error
	}{
		{
			"callRenew",
			"0x2d06649b0000000000000000000000000000000000000000000000000000000000000040000000000000000000000000240b0316df57887dbbe58b586508b19e633a14aa00000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000047465737400000000000000000000000000000000000000000000000000000000",
			func(r *ETHRenewerV1) error {
				return r.CallRenew(t.Context(), opts, ethregistrar.NewRenewRequest(contract, ethregistrar.NewRenewData("test", 1, [32]byte{}), token))
			},
		},
		{
			"callRenewBatch",
			"0x959d530d0000000000000000000000000000000000000000000000000000000000000040000000000000000000000000240b0316df57887dbbe58b586508b19e633a14aa0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000e0000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000474657374000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000060000000000000000000000000000000000000000000000000000000000001518000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000005616c696365000000000000000000000000000000000000000000000000000000",
			func(r *ETHRenewerV1) error {
				return r.CallRenewBatch(t.Context(), opts, ethregistrar.NewRenewBatchRequest(contract, []*ethregistrar.RenewData{ethregistrar.NewRenewData("test", 1, [32]byte{}), ethregistrar.NewRenewData("alice", 86400, [32]byte{31: 1})}, token))
			},
		},
		{
			"callSyncWrapper",
			"0xa25967020000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000000474657374000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000005616c696365000000000000000000000000000000000000000000000000000000",
			func(r *ETHRenewerV1) error {
				return r.CallSyncWrapper(t.Context(), opts, NewSyncWrapperRequest(contract, []string{"test", "alice"}))
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				call := e.Params.([]any)[0].(*rpc.CallArgs)
				require.Equal(t, contract.String(), call.To)
				require.Equal(t, from.String(), call.From)
				require.Equal(t, tc.calldata, call.Data)
				*e.Result.(*string) = "0x"
				return nil
			}).Once()

			require.NoError(t, tc.call(New(c)))
		})
	}
}

func TestEmbeddedERC173SharesTheRPCClient(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xf2ece44980778966b8a0fccb3a9e339440f6e045")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Equal(t, "0x8da5cb5b", call.Data)
		*e.Result.(*string) = "0x00000000000000000000000084d3a426d4e12e955d1df95db0b24fe26afe39d3"
		return nil
	}).Once()

	var client IETHRenewerV1 = New(c)
	owner, err := client.Owner(t.Context(), nil, erc5313.NewOwnerRequest(contract))
	require.NoError(t, err)
	require.Equal(t, "0x84D3a426D4E12E955d1DF95db0B24fe26afE39D3", owner.String())
}

func TestReadsMapRevertToTypedErrors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xf2ece44980778966b8a0fccb3a9e339440f6e045")
	token := types.MustNewAddressFromHex("0x240b0316Df57887DBBE58b586508b19e633a14aa")

	for _, tc := range []struct {
		name string
		data string
		call func(r *ETHRenewerV1) error
		want error
	}{
		{
			"price of a name that was never reserved",
			`"0x1caefaa00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000"`,
			func(r *ETHRenewerV1) error {
				_, err := r.GetRenewPrice(t.Context(), nil, ethregistrar.NewPriceRequest(contract, "evmkit", 1, token))
				return err
			},
			ethregistrar.ErrNameNotRenewable,
		},
		{
			"renew without allowance",
			`"0xfb8f41b2000000000000000000000000f2ece44980778966b8a0fccb3a9e339440f6e04500000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000006"`,
			func(r *ETHRenewerV1) error {
				return r.CallRenew(t.Context(), nil, ethregistrar.NewRenewRequest(contract, ethregistrar.NewRenewData("test", 1, [32]byte{}), token))
			},
			erc20.ErrInsufficientAllowance,
		},
		{
			"sync of an unregistered label",
			`"0xdeadbeef"`,
			func(r *ETHRenewerV1) error {
				return r.CallSyncWrapper(t.Context(), nil, NewSyncWrapperRequest(contract, []string{"evmkit"}))
			},
			ethregistrar.ErrUnknown,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(tc.data)})).Once()

			err := tc.call(New(c))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "ethrenewerv1: ")
		})
	}
}

func TestReadsRejectMalformedResult(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xf2ece44980778966b8a0fccb3a9e339440f6e045")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0xff00"
		return nil
	}).Times(3)

	_, err := New(c).NameWrapper(t.Context(), nil, ethregistrar.NewContractRequest(contract))
	require.Error(t, err)
	_, err = New(c).GracePeriod(t.Context(), nil, ethregistrar.NewContractRequest(contract))
	require.Error(t, err)
	_, err = New(c).IsRenewable(t.Context(), nil, ethregistrar.NewLabelRequest(contract, "test"))
	require.Error(t, err)
}

func TestMethodsRejectInvalidRequestsWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	r := New(mocks.NewClient(t))
	topts := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))

	for _, tc := range []struct {
		name string
		call func() error
		want string
	}{
		{"isRenewable", func() error {
			_, err := r.IsRenewable(t.Context(), nil, nil)
			return err
		}, "ethrenewerv1: isRenewable: invalid request: request is nil"},
		{"getRemainingGracePeriod", func() error {
			_, err := r.GetRemainingGracePeriod(t.Context(), nil, &ethregistrar.LabelRequest{})
			return err
		}, "ethrenewerv1: getRemainingGracePeriod: invalid request: contract is nil"},
		{"getRenewPrice", func() error {
			_, err := r.GetRenewPrice(t.Context(), nil, &ethregistrar.PriceRequest{})
			return err
		}, "ethrenewerv1: getRenewPrice: invalid request: contract is nil"},
		{"gracePeriod", func() error {
			_, err := r.GracePeriod(t.Context(), nil, &ethregistrar.ContractRequest{})
			return err
		}, "ethrenewerv1: gracePeriod: invalid request: contract is nil"},
		{"minRenewDuration", func() error {
			_, err := r.MinRenewDuration(t.Context(), nil, nil)
			return err
		}, "ethrenewerv1: minRenewDuration: invalid request: request is nil"},
		{"ethRegistry", func() error {
			_, err := r.ETHRegistry(t.Context(), nil, nil)
			return err
		}, "ethrenewerv1: ethRegistry: invalid request: request is nil"},
		{"beneficiary", func() error {
			_, err := r.Beneficiary(t.Context(), nil, nil)
			return err
		}, "ethrenewerv1: beneficiary: invalid request: request is nil"},
		{"rentPriceOracle", func() error {
			_, err := r.RentPriceOracle(t.Context(), nil, nil)
			return err
		}, "ethrenewerv1: rentPriceOracle: invalid request: request is nil"},
		{"nameWrapper", func() error {
			_, err := r.NameWrapper(t.Context(), nil, nil)
			return err
		}, "ethrenewerv1: nameWrapper: invalid request: request is nil"},
		{"baseRegistrar", func() error {
			_, err := r.BaseRegistrar(t.Context(), nil, nil)
			return err
		}, "ethrenewerv1: baseRegistrar: invalid request: request is nil"},
		{"wrappedController", func() error {
			_, err := r.WrappedController(t.Context(), nil, nil)
			return err
		}, "ethrenewerv1: wrappedController: invalid request: request is nil"},
		{"callRenew", func() error {
			return r.CallRenew(t.Context(), nil, &ethregistrar.RenewRequest{})
		}, "ethrenewerv1: callRenew: invalid request: contract is nil"},
		{"callRenewBatch", func() error {
			return r.CallRenewBatch(t.Context(), nil, &ethregistrar.RenewBatchRequest{})
		}, "ethrenewerv1: callRenewBatch: invalid request: contract is nil"},
		{"callSyncWrapper", func() error {
			return r.CallSyncWrapper(t.Context(), nil, &SyncWrapperRequest{})
		}, "ethrenewerv1: callSyncWrapper: invalid request: contract is nil"},
		{"renew", func() error {
			signed, hash, err := r.Renew(t.Context(), topts, nil)
			require.Nil(t, signed)
			require.Nil(t, hash)
			return err
		}, "ethrenewerv1: renew: invalid request: request is nil"},
		{"renewBatch", func() error {
			_, _, err := r.RenewBatch(t.Context(), topts, &ethregistrar.RenewBatchRequest{})
			return err
		}, "ethrenewerv1: renewBatch: invalid request: contract is nil"},
		{"syncWrapper", func() error {
			_, _, err := r.SyncWrapper(t.Context(), topts, nil)
			return err
		}, "ethrenewerv1: syncWrapper: invalid request: request is nil"},
		{"setRentPriceOracle", func() error {
			_, _, err := r.SetRentPriceOracle(t.Context(), topts, &SetRentPriceOracleRequest{})
			return err
		}, "ethrenewerv1: setRentPriceOracle: invalid request: contract is nil"},
		{"setRegistrarResolver", func() error {
			_, _, err := r.SetRegistrarResolver(t.Context(), topts, &SetRegistrarResolverRequest{})
			return err
		}, "ethrenewerv1: setRegistrarResolver: invalid request: contract is nil"},
		{"transferRegistrarOwnership", func() error {
			_, _, err := r.TransferRegistrarOwnership(t.Context(), topts, &TransferRegistrarOwnershipRequest{})
			return err
		}, "ethrenewerv1: transferRegistrarOwnership: invalid request: contract is nil"},
		{"renounceOwnership", func() error {
			_, _, err := r.RenounceOwnership(t.Context(), topts, nil)
			return err
		}, "ethrenewerv1: renounceOwnership: invalid request: request is nil"},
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
	contract := types.MustNewAddressFromHex("0xf2ece44980778966b8a0fccb3a9e339440f6e045")
	token := types.MustNewAddressFromHex("0x240b0316Df57887DBBE58b586508b19e633a14aa")
	addr := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	for _, tc := range []struct {
		name     string
		calldata string
		send     func(r *ETHRenewerV1, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error)
	}{
		{
			"renew",
			"0x2d06649b0000000000000000000000000000000000000000000000000000000000000040000000000000000000000000240b0316df57887dbbe58b586508b19e633a14aa00000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000047465737400000000000000000000000000000000000000000000000000000000",
			func(r *ETHRenewerV1, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return r.Renew(t.Context(), opts, ethregistrar.NewRenewRequest(contract, ethregistrar.NewRenewData("test", 1, [32]byte{}), token))
			},
		},
		{
			"renewBatch",
			"0x959d530d0000000000000000000000000000000000000000000000000000000000000040000000000000000000000000240b0316df57887dbbe58b586508b19e633a14aa0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000e0000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000474657374000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000060000000000000000000000000000000000000000000000000000000000001518000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000005616c696365000000000000000000000000000000000000000000000000000000",
			func(r *ETHRenewerV1, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return r.RenewBatch(t.Context(), opts, ethregistrar.NewRenewBatchRequest(contract, []*ethregistrar.RenewData{ethregistrar.NewRenewData("test", 1, [32]byte{}), ethregistrar.NewRenewData("alice", 86400, [32]byte{31: 1})}, token))
			},
		},
		{
			"syncWrapper",
			"0xa259670200000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000000",
			func(r *ETHRenewerV1, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return r.SyncWrapper(t.Context(), opts, NewSyncWrapperRequest(contract, nil))
			},
		},
		{
			"setRentPriceOracle",
			"0xa2a11fbe0000000000000000000000002222222222222222222222222222222222222222",
			func(r *ETHRenewerV1, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return r.SetRentPriceOracle(t.Context(), opts, NewSetRentPriceOracleRequest(contract, addr))
			},
		},
		{
			"setRegistrarResolver",
			"0x198e42360000000000000000000000002222222222222222222222222222222222222222",
			func(r *ETHRenewerV1, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return r.SetRegistrarResolver(t.Context(), opts, NewSetRegistrarResolverRequest(contract, addr))
			},
		},
		{
			"transferRegistrarOwnership",
			"0x154fbf150000000000000000000000002222222222222222222222222222222222222222",
			func(r *ETHRenewerV1, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return r.TransferRegistrarOwnership(t.Context(), opts, NewTransferRegistrarOwnershipRequest(contract, addr))
			},
		},
		{
			"renounceOwnership",
			"0x715018a6",
			func(r *ETHRenewerV1, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return r.RenounceOwnership(t.Context(), opts, ethregistrar.NewContractRequest(contract))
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
				raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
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
			require.Equal(t, tc.calldata, encoding.Hex.EncodePrefixed(dyn.Data))
			from, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, from.Equal(sender))
		})
	}
}

func TestWritesMapEstimateRevertToTypedErrors(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	contract := types.MustNewAddressFromHex("0xf2ece44980778966b8a0fccb3a9e339440f6e045")
	addr := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	for _, tc := range []struct {
		name string
		data string
		send func(r *ETHRenewerV1, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error)
		want error
	}{
		{
			"setRentPriceOracle by a stranger",
			"0x118cdaa70000000000000000000000002222222222222222222222222222222222222222",
			func(r *ETHRenewerV1, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return r.SetRentPriceOracle(t.Context(), opts, NewSetRentPriceOracleRequest(contract, addr))
			},
			erc173.ErrUnauthorizedAccount,
		},
		{
			"transferOwnership to zero",
			"0x1e4fbdf70000000000000000000000000000000000000000000000000000000000000000",
			func(r *ETHRenewerV1, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return r.TransferOwnership(t.Context(), opts, erc173.NewTransferOwnershipRequest(contract, types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")))
			},
			erc173.ErrInvalidOwner,
		},
		{
			"transferRegistrarOwnership to zero",
			"0x08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000264f776e61626c653a206e6577206f776e657220697320746865207a65726f20616464726573730000000000000000000000000000000000000000000000000000",
			func(r *ETHRenewerV1, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
				return r.TransferRegistrarOwnership(t.Context(), opts, NewTransferRegistrarOwnershipRequest(contract, types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")))
			},
			erc173.ErrInvalidOwner,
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
