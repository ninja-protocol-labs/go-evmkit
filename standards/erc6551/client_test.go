package erc6551

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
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
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestReadsSendCalls(t *testing.T) {
	account := types.MustNewAddressFromHex("0x3B81C21f0be3B5380b62d6DDB02246dfF803dF5A")
	signer := types.MustNewAddressFromHex("0xBC9512A5181070fDBE794Eb261622463c1414C1F")
	b := NewBinding(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe"), [32]byte{}, big.NewInt(1), types.MustNewAddressFromHex("0xcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf"), big.NewInt(123))
	accountCall, err := EncodeAccount(b)
	require.NoError(t, err)
	signerCall, err := EncodeIsValidSigner(signer, []byte{0x01})
	require.NoError(t, err)

	cases := []struct {
		name     string
		to       *types.Address
		calldata []byte
		result   string
		call     func(r *ERC6551) (any, error)
		want     any
	}{
		{"account", RegistryAddress, accountCall, "0x0000000000000000000000003b81c21f0be3b5380b62d6ddb02246dff803df5a", func(r *ERC6551) (any, error) {
			a, err := r.Account(t.Context(), bind.NewCallOptions().WithBlock("0x10"), NewAccountRequest(RegistryAddress, b))
			return a.String(), err
		}, account.String()},
		{"token", account, EncodeToken(), "0x0000000000000000000000000000000000000000000000000000000000000001000000000000000000000000cfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf000000000000000000000000000000000000000000000000000000000000007b", func(r *ERC6551) (any, error) {
			tk, err := r.Token(t.Context(), bind.NewCallOptions().WithBlock("0x10"), NewContractRequest(account))
			return fmt.Sprintf("%s/%s/%s", tk.ChainID, tk.TokenContract, tk.TokenID), err
		}, fmt.Sprintf("1/%s/123", b.TokenContract)},
		{"state", account, EncodeState(), "0x0000000000000000000000000000000000000000000000000000000000000005", func(r *ERC6551) (any, error) {
			n, err := r.State(t.Context(), bind.NewCallOptions().WithBlock("0x10"), NewContractRequest(account))
			return n.String(), err
		}, "5"},
		{"isValidSigner magic", account, signerCall, "0x523e326000000000000000000000000000000000000000000000000000000000", func(r *ERC6551) (any, error) {
			return r.IsValidSigner(t.Context(), bind.NewCallOptions().WithBlock("0x10"), NewIsValidSignerRequest(account, signer, []byte{0x01}))
		}, true},
		{"isValidSigner zero", account, signerCall, "0x0000000000000000000000000000000000000000000000000000000000000000", func(r *ERC6551) (any, error) {
			return r.IsValidSigner(t.Context(), bind.NewCallOptions().WithBlock("0x10"), NewIsValidSignerRequest(account, signer, []byte{0x01}))
		}, false},
		{"supportsInterface", account, append([]byte{0x01, 0xff, 0xc9, 0xa7}, append(AccountInterfaceID[:], make([]byte, 28)...)...), "0x0000000000000000000000000000000000000000000000000000000000000001", func(r *ERC6551) (any, error) {
			return r.SupportsInterface(t.Context(), bind.NewCallOptions().WithBlock("0x10"), erc165.NewSupportsInterfaceRequest(account, AccountInterfaceID))
		}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params := e.Params.([]any)
				call := params[0].(*rpc.CallArgs)
				require.Equal(t, tc.to.String(), call.To)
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

func TestSimulationsReturnResultsAndMapReverts(t *testing.T) {
	account := types.MustNewAddressFromHex("0x3B81C21f0be3B5380b62d6DDB02246dfF803dF5A")
	sender := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	b := NewBinding(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe"), [32]byte{}, big.NewInt(1), types.MustNewAddressFromHex("0xcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf"), big.NewInt(123))
	create, err := EncodeCreateAccount(b)
	require.NoError(t, err)
	execute, err := EncodeExecute(sender, big.NewInt(7), []byte{0xab}, OperationCall)
	require.NoError(t, err)

	cases := []struct {
		name     string
		to       *types.Address
		calldata []byte
		result   string
		call     func(r *ERC6551, opts *bind.CallOptions) (any, error)
		want     any
	}{
		{"callCreateAccount", RegistryAddress, create, "0x0000000000000000000000003b81c21f0be3b5380b62d6ddb02246dff803df5a", func(r *ERC6551, opts *bind.CallOptions) (any, error) {
			a, err := r.CallCreateAccount(t.Context(), opts, NewAccountRequest(RegistryAddress, b))
			if a == nil {
				return nil, err
			}
			return a.String(), err
		}, account.String()},
		{"callExecute", account, execute, "0x000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000020abc000000000000000000000000000000000000000000000000000000000000", func(r *ERC6551, opts *bind.CallOptions) (any, error) {
			out, err := r.CallExecute(t.Context(), opts, NewExecuteRequest(account, sender, big.NewInt(7), []byte{0xab}, OperationCall))
			if out == nil {
				return nil, err
			}
			return out, err
		}, []byte{0x0a, 0xbc}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				call := e.Params.([]any)[0].(*rpc.CallArgs)
				require.Equal(t, sender.String(), call.From)
				require.Equal(t, tc.to.String(), call.To)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				*e.Result.(*string) = tc.result
				return nil
			}).Once()
			got, err := tc.call(New(c), bind.NewCallOptions().WithFrom(sender))
			require.NoError(t, err)
			require.Equal(t, tc.want, got)

			c = mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: %s: %w", rpc.MethodETHCall, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x20188a59"`)})).Once()
			_, err = tc.call(New(c), nil)
			require.ErrorIs(t, err, ErrAccountCreationFailed)
			require.ErrorContains(t, err, "erc6551: "+tc.name+": ")

			c = mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: %s: %w", rpc.MethodETHCall, &rpc.ResponseError{Code: 3, Message: "execution reverted: Invalid signer", Data: jsontext.Value(`"0x08c379a00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000e496e76616c6964207369676e6572000000000000000000000000000000000000"`)})).Once()
			_, err = tc.call(New(c), nil)
			require.ErrorContains(t, err, "Invalid signer")
			require.NotErrorIs(t, err, ErrAccountCreationFailed)
			require.NotErrorIs(t, err, ErrUnknown)
		})
	}
}

func TestReadsRejectMalformedResults(t *testing.T) {
	account := types.MustNewAddressFromHex("0x3B81C21f0be3B5380b62d6DDB02246dfF803dF5A")
	b := NewBinding(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe"), [32]byte{}, big.NewInt(1), types.MustNewAddressFromHex("0xcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf"), big.NewInt(123))

	cases := []struct {
		name string
		call func(r *ERC6551) error
	}{
		{"account", func(r *ERC6551) error {
			_, err := r.Account(t.Context(), nil, NewAccountRequest(RegistryAddress, b))
			return err
		}},
		{"callCreateAccount", func(r *ERC6551) error {
			_, err := r.CallCreateAccount(t.Context(), nil, NewAccountRequest(RegistryAddress, b))
			return err
		}},
		{"token", func(r *ERC6551) error {
			_, err := r.Token(t.Context(), nil, NewContractRequest(account))
			return err
		}},
		{"state", func(r *ERC6551) error {
			_, err := r.State(t.Context(), nil, NewContractRequest(account))
			return err
		}},
		{"isValidSigner", func(r *ERC6551) error {
			_, err := r.IsValidSigner(t.Context(), nil, NewIsValidSignerRequest(account, account, nil))
			return err
		}},
		{"callExecute", func(r *ERC6551) error {
			_, err := r.CallExecute(t.Context(), nil, NewExecuteRequest(account, account, big.NewInt(0), nil, OperationCall))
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
			require.ErrorContains(t, tc.call(New(c)), "erc6551: "+tc.name+": ")
		})
	}
}

func TestRequestValidationStopsBeforeRPC(t *testing.T) {
	r := New(mocks.NewClient(t))
	account := types.MustNewAddressFromHex("0x3B81C21f0be3B5380b62d6DDB02246dfF803dF5A")
	b := NewBinding(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe"), [32]byte{}, big.NewInt(1), types.MustNewAddressFromHex("0xcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf"), big.NewInt(123))

	_, err := r.Account(t.Context(), nil, NewAccountRequest(nil, b))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.Account(t.Context(), nil, NewAccountRequest(RegistryAddress, NewBinding(new(types.Address), [32]byte{}, big.NewInt(1), account, big.NewInt(1))))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.CallCreateAccount(t.Context(), nil, NewAccountRequest(RegistryAddress, NewBinding(account, [32]byte{}, nil, account, big.NewInt(1))))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, _, err = r.CreateAccount(t.Context(), nil, NewAccountRequest(nil, b))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.Token(t.Context(), nil, NewContractRequest(nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.State(t.Context(), nil, NewContractRequest(nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.IsValidSigner(t.Context(), nil, NewIsValidSignerRequest(account, nil, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.CallExecute(t.Context(), nil, NewExecuteRequest(account, nil, big.NewInt(0), nil, OperationCall))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = r.CallExecute(t.Context(), nil, NewExecuteRequest(account, account, nil, nil, OperationCall))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, _, err = r.Execute(t.Context(), nil, NewExecuteRequest(nil, account, big.NewInt(0), nil, OperationCall))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}

func TestWritesBuildTransactions(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x6551))
	require.NoError(t, err)
	account := types.MustNewAddressFromHex("0x3B81C21f0be3B5380b62d6DDB02246dfF803dF5A")
	target := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	b := NewBinding(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe"), [32]byte{}, big.NewInt(1), types.MustNewAddressFromHex("0xcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf"), big.NewInt(123))
	create, err := EncodeCreateAccount(b)
	require.NoError(t, err)
	execute, err := EncodeExecute(target, big.NewInt(9), []byte{0xab}, OperationCall)
	require.NoError(t, err)

	cases := []struct {
		name     string
		to       *types.Address
		value    *big.Int
		calldata []byte
		send     func(r *ERC6551, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error)
	}{
		{"createAccount", RegistryAddress, big.NewInt(0), create, func(r *ERC6551, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
			return r.CreateAccount(t.Context(), opts, NewAccountRequest(RegistryAddress, b))
		}},
		{"execute", account, big.NewInt(5), execute, func(r *ERC6551, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
			return r.Execute(t.Context(), opts.WithValue(big.NewInt(5)), NewExecuteRequest(account, target, big.NewInt(9), []byte{0xab}, OperationCall))
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(11155111)).
				WithNonce(4).
				WithGasLimit(200_000).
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
			require.True(t, dyn.To.Equal(tc.to))
			require.Zero(t, dyn.Value.Cmp(tc.value))
			require.Equal(t, tc.calldata, dyn.Data)
		})
	}
}

func TestWritesReturnSignedTxOnSendError(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x6551))
	require.NoError(t, err)
	account := types.MustNewAddressFromHex("0x3B81C21f0be3B5380b62d6DDB02246dfF803dF5A")
	b := NewBinding(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe"), [32]byte{}, big.NewInt(1), types.MustNewAddressFromHex("0xcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf"), big.NewInt(123))

	cases := []struct {
		name  string
		found bool
		send  func(r *ERC6551, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error)
	}{
		{"createAccount, lost", false, func(r *ERC6551, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
			return r.CreateAccount(t.Context(), opts, NewAccountRequest(RegistryAddress, b))
		}},
		{"createAccount, found by hash", true, func(r *ERC6551, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
			return r.CreateAccount(t.Context(), opts, NewAccountRequest(RegistryAddress, b))
		}},
		{"execute, lost", false, func(r *ERC6551, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
			return r.Execute(t.Context(), opts, NewExecuteRequest(account, account, big.NewInt(0), nil, OperationCall))
		}},
		{"execute, found by hash", true, func(r *ERC6551, opts *bind.TransactOptions) (core.Transaction, *types.Hash, error) {
			return r.Execute(t.Context(), opts, NewExecuteRequest(account, account, big.NewInt(0), nil, OperationCall))
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(11155111)).
				WithNonce(9).
				WithGasLimit(200_000).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))

			var raw []byte
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				if e.Method == rpc.MethodETHGetTransactionByHash {
					if !tc.found {
						return json.Unmarshal([]byte(`null`), e.Result)
					}
					decoded, err := core.DecodeTransaction(raw)
					require.NoError(t, err)
					dyn := decoded.(*core.DynamicFeeTx)
					return json.Unmarshal(fmt.Appendf(nil, `{"type":"0x2","chainId":"0x%x","nonce":"0x%x","gas":"0x%x","maxFeePerGas":"0x%x","maxPriorityFeePerGas":"0x%x","to":"%s","value":"0x%x","input":"%s","accessList":[],"r":"0x%x","s":"0x%x","yParity":"0x%x"}`, dyn.ChainID, dyn.Nonce, dyn.GasLimit, dyn.GasFeeCap, dyn.GasTipCap, dyn.To, dyn.Value, encoding.Hex.EncodePrefixed(dyn.Data), dyn.Signature.R(), dyn.Signature.S(), dyn.Signature.V()), e.Result)
				}
				require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
				var err error
				raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
				require.NoError(t, err)
				return &rpc.ResponseError{Code: -32000, Message: "connection reset"}
			}).Twice()

			signed, hash, err := tc.send(New(c), bind.NewTransactOptions(key, tmpl))
			require.NotNil(t, signed)
			require.Equal(t, uint64(9), signed.AddressNonce())
			signedHash, herr := signed.Hash()
			require.NoError(t, herr)
			require.True(t, signedHash.Equal(core.Keccak256(raw)))
			if tc.found {
				require.NoError(t, err)
				require.True(t, hash.Equal(signedHash))
				return
			}
			var rpcErr *rpc.ResponseError
			require.ErrorAs(t, err, &rpcErr)
			require.Equal(t, "connection reset", rpcErr.Message)
			require.ErrorContains(t, err, "erc6551: ")
			require.Nil(t, hash)
		})
	}
}

func TestWritesMapEstimateReverts(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x6551))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
		return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x20188a59"`)})
	}).Once()

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(4).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))
	signed, hash, err := New(c).CreateAccount(t.Context(), bind.NewTransactOptions(key, tmpl), NewAccountRequest(RegistryAddress, NewBinding(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe"), [32]byte{}, big.NewInt(1), types.MustNewAddressFromHex("0xcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf"), big.NewInt(123))))
	require.ErrorIs(t, err, ErrAccountCreationFailed)
	require.ErrorContains(t, err, "erc6551: createAccount: ")
	require.Nil(t, signed)
	require.Nil(t, hash)
}

func TestWritesRejectMissingOptions(t *testing.T) {
	account := types.MustNewAddressFromHex("0x3B81C21f0be3B5380b62d6DDB02246dfF803dF5A")
	signed, hash, err := New(mocks.NewClient(t)).Execute(t.Context(), nil, NewExecuteRequest(account, account, big.NewInt(0), nil, OperationCall))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.Nil(t, signed)
	require.Nil(t, hash)
}
