package erc6538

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
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestReadsSendCalls(t *testing.T) {
	registry := types.MustNewAddressFromHex("0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538")
	registrant := types.MustNewAddressFromHex("0xBC9512A5181070fDBE794Eb261622463c1414C1F")
	metaOf, err := EncodeStealthMetaAddressOf(registrant, big.NewInt(1))
	require.NoError(t, err)
	nonceOf, err := EncodeNonceOf(registrant)
	require.NoError(t, err)

	cases := []struct {
		name     string
		calldata []byte
		result   string
		call     func(r *ERC6538) (any, error)
		want     any
	}{
		{"stealthMetaAddressOf", metaOf, "0x000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000020abc000000000000000000000000000000000000000000000000000000000000", func(r *ERC6538) (any, error) {
			return r.StealthMetaAddressOf(t.Context(), bind.NewCallOptions().WithBlock("0x10"), NewStealthMetaAddressOfRequest(registry, registrant, big.NewInt(1)))
		}, []byte{0x0a, 0xbc}},
		{"nonceOf", nonceOf, "0x0000000000000000000000000000000000000000000000000000000000000003", func(r *ERC6538) (any, error) {
			n, err := r.NonceOf(t.Context(), bind.NewCallOptions().WithBlock("0x10"), NewNonceOfRequest(registry, registrant))
			return n.String(), err
		}, "3"},
		{"DOMAIN_SEPARATOR", EncodeDomainSeparator(), "0x95d530ac2fd1da91a8a07bcf7ff9030d4346342e30b5090de4453e4c771991c1", func(r *ERC6538) (any, error) {
			h, err := r.DomainSeparator(t.Context(), bind.NewCallOptions().WithBlock("0x10"), NewContractRequest(registry))
			return h.String(), err
		}, "0x95d530ac2fd1da91a8a07bcf7ff9030d4346342e30b5090de4453e4c771991c1"},
		{"ERC6538REGISTRY_ENTRY_TYPE_HASH", EncodeEntryTypeHash(), "0xad167d3025c204a322703b7e9c41f6179d0d174570f484391f50080b960d41d6", func(r *ERC6538) (any, error) {
			h, err := r.EntryTypeHash(t.Context(), bind.NewCallOptions().WithBlock("0x10"), NewContractRequest(registry))
			return h.String(), err
		}, RegistryEntryTypehash.String()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params := e.Params.([]any)
				call := params[0].(*rpc.CallArgs)
				require.Equal(t, registry.String(), call.To)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x10", params[1])
				*e.Result.(*string) = tc.result
				return nil
			}).Once()

			got, err := tc.call(New(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestSimulationsSendCallsAndMapReverts(t *testing.T) {
	registry := types.MustNewAddressFromHex("0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538")
	registrant := types.MustNewAddressFromHex("0xBC9512A5181070fDBE794Eb261622463c1414C1F")
	sender := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	registerKeys, err := EncodeRegisterKeys(big.NewInt(1), []byte{0x0a})
	require.NoError(t, err)
	onBehalf, err := EncodeRegisterKeysOnBehalf(registrant, big.NewInt(1), []byte{0x01}, []byte{0x0a})
	require.NoError(t, err)

	cases := []struct {
		name     string
		calldata []byte
		call     func(r *ERC6538, opts *bind.CallOptions) error
	}{
		{"callRegisterKeys", registerKeys, func(r *ERC6538, opts *bind.CallOptions) error {
			return r.CallRegisterKeys(t.Context(), opts, NewRegisterKeysRequest(registry, big.NewInt(1), []byte{0x0a}))
		}},
		{"callRegisterKeysOnBehalf", onBehalf, func(r *ERC6538, opts *bind.CallOptions) error {
			return r.CallRegisterKeysOnBehalf(t.Context(), opts, NewRegisterKeysOnBehalfRequest(registry, registrant, big.NewInt(1), []byte{0x01}, []byte{0x0a}))
		}},
		{"callIncrementNonce", EncodeIncrementNonce(), func(r *ERC6538, opts *bind.CallOptions) error {
			return r.CallIncrementNonce(t.Context(), opts, NewContractRequest(registry))
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				call := e.Params.([]any)[0].(*rpc.CallArgs)
				require.Equal(t, sender.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				*e.Result.(*string) = "0x"
				return nil
			}).Once()
			require.NoError(t, tc.call(New(c), bind.NewCallOptions().WithFrom(sender)))

			c = mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: %s: %w", rpc.MethodETHCall, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xc5c2e661"`)})).Once()
			err := tc.call(New(c), nil)
			require.ErrorIs(t, err, ErrInvalidSignature)
			require.ErrorContains(t, err, "erc6538: "+tc.name+": ")

			c = mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: %s: %w", rpc.MethodETHCall, &rpc.ResponseError{Code: 3, Message: "execution reverted"})).Once()
			err = tc.call(New(c), nil)
			require.Error(t, err)
			require.NotErrorIs(t, err, ErrInvalidSignature)
			require.NotErrorIs(t, err, ErrUnknown)
		})
	}
}

func TestReadsRejectMalformedResults(t *testing.T) {
	registry := types.MustNewAddressFromHex("0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538")
	registrant := types.MustNewAddressFromHex("0xBC9512A5181070fDBE794Eb261622463c1414C1F")

	cases := []struct {
		name string
		call func(r *ERC6538) error
	}{
		{"stealthMetaAddressOf", func(r *ERC6538) error {
			_, err := r.StealthMetaAddressOf(t.Context(), nil, NewStealthMetaAddressOfRequest(registry, registrant, big.NewInt(1)))
			return err
		}},
		{"nonceOf", func(r *ERC6538) error {
			_, err := r.NonceOf(t.Context(), nil, NewNonceOfRequest(registry, registrant))
			return err
		}},
		{"domainSeparator", func(r *ERC6538) error {
			_, err := r.DomainSeparator(t.Context(), nil, NewContractRequest(registry))
			return err
		}},
		{"entryTypeHash", func(r *ERC6538) error {
			_, err := r.EntryTypeHash(t.Context(), nil, NewContractRequest(registry))
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = "0x01"
				return nil
			}).Once()
			require.ErrorContains(t, tc.call(New(c)), "erc6538: "+tc.name+": ")
		})
	}
}

func TestRequestValidationStopsBeforeRPC(t *testing.T) {
	r := New(mocks.NewClient(t))
	_, err := r.StealthMetaAddressOf(t.Context(), nil, NewStealthMetaAddressOfRequest(nil, nil, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.NonceOf(t.Context(), nil, NewNonceOfRequest(nil, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.DomainSeparator(t.Context(), nil, NewContractRequest(nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.EntryTypeHash(t.Context(), nil, NewContractRequest(nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorIs(t, r.CallRegisterKeys(t.Context(), nil, NewRegisterKeysRequest(nil, nil, nil)), bind.ErrInvalidRequest)
	require.ErrorIs(t, r.CallRegisterKeysOnBehalf(t.Context(), nil, NewRegisterKeysOnBehalfRequest(nil, nil, nil, nil, nil)), bind.ErrInvalidRequest)
	require.ErrorIs(t, r.CallIncrementNonce(t.Context(), nil, NewContractRequest(nil)), bind.ErrInvalidRequest)
	_, _, err = r.RegisterKeys(t.Context(), nil, NewRegisterKeysRequest(nil, nil, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, _, err = r.RegisterKeysOnBehalf(t.Context(), nil, NewRegisterKeysOnBehalfRequest(nil, nil, nil, nil, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, _, err = r.IncrementNonce(t.Context(), nil, NewContractRequest(nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}

func TestWritesBuildTransactions(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x6538))
	require.NoError(t, err)
	registry := types.MustNewAddressFromHex("0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538")
	registrant := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	registerKeys, err := EncodeRegisterKeys(big.NewInt(1), []byte{0x0a})
	require.NoError(t, err)
	onBehalf, err := EncodeRegisterKeysOnBehalf(registrant, big.NewInt(1), []byte{0x01}, []byte{0x0a})
	require.NoError(t, err)

	cases := []struct {
		name     string
		calldata []byte
		send     func(r *ERC6538, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error)
	}{
		{"registerKeys", registerKeys, func(r *ERC6538, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
			return r.RegisterKeys(t.Context(), opts, NewRegisterKeysRequest(registry, big.NewInt(1), []byte{0x0a}))
		}},
		{"registerKeysOnBehalf", onBehalf, func(r *ERC6538, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
			return r.RegisterKeysOnBehalf(t.Context(), opts, NewRegisterKeysOnBehalfRequest(registry, registrant, big.NewInt(1), []byte{0x01}, []byte{0x0a}))
		}},
		{"incrementNonce", EncodeIncrementNonce(), func(r *ERC6538, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
			return r.IncrementNonce(t.Context(), opts, NewContractRequest(registry))
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(11155111)).
				WithNonce(4).
				WithGasLimit(120_000).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			var raw []byte
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
				var err error
				raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
				require.NoError(t, err)
				*e.Result.(*string) = core.Keccak256(raw).String()
				return nil
			}).Once()

			signed, hash, err := tc.send(New(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))
			require.Equal(t, uint64(4), signed.AddressNonce())

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(registry))
			require.Equal(t, tc.calldata, dyn.Data)
		})
	}
}

func TestWritesMapEstimateReverts(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x6538))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
		return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xc5c2e661"`)})
	}).Once()

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(4).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))
	signed, hash, err := New(c).RegisterKeysOnBehalf(t.Context(), bind.NewTransactOptions(key, tmpl), NewRegisterKeysOnBehalfRequest(types.MustNewAddressFromHex("0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538"), types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"), big.NewInt(1), []byte{0x01}, nil))
	require.ErrorIs(t, err, ErrInvalidSignature)
	require.ErrorContains(t, err, "erc6538: registerKeysOnBehalf: ")
	require.Nil(t, signed)
	require.Nil(t, hash)
}

func TestWritesRejectMissingOptions(t *testing.T) {
	signed, hash, err := New(mocks.NewClient(t)).IncrementNonce(t.Context(), nil, NewContractRequest(types.MustNewAddressFromHex("0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538")))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.Nil(t, signed)
	require.Nil(t, hash)
}
