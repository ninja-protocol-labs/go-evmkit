package erc7579

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4337"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestAccountReadsSendCalls(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	module := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	hash := [32]byte{0x33}

	supportsMode, err := EncodeSupportsExecutionMode(ModeTryBatch())
	require.NoError(t, err)
	supportsModule, err := EncodeSupportsModule(big.NewInt(ModuleTypeHook))
	require.NoError(t, err)
	isInstalled, err := EncodeIsModuleInstalled(big.NewInt(ModuleTypeFallback), module, []byte{0x12, 0x34, 0x56, 0x78})
	require.NoError(t, err)
	isValid, err := erc1271.EncodeIsValidSignature(hash, []byte{0xab})
	require.NoError(t, err)
	supportsInterface, err := erc165.EncodeSupportsInterface(IERC7579ExecutionID)
	require.NoError(t, err)

	cases := []struct {
		name     string
		calldata []byte
		result   string
		call     func(a *ERC7579) (any, error)
		want     any
	}{
		{"accountId", EncodeAccountID(), "0x000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000036162630000000000000000000000000000000000000000000000000000000000", func(a *ERC7579) (any, error) {
			return a.AccountID(t.Context(), bind.NewCallOptions().WithBlock("0x10"), NewContractRequest(account))
		}, "abc"},
		{"supportsExecutionMode", supportsMode, "0x0000000000000000000000000000000000000000000000000000000000000001", func(a *ERC7579) (any, error) {
			return a.SupportsExecutionMode(t.Context(), bind.NewCallOptions().WithBlock("0x10"), NewSupportsExecutionModeRequest(account, ModeTryBatch()))
		}, true},
		{"supportsModule", supportsModule, "0x0000000000000000000000000000000000000000000000000000000000000000", func(a *ERC7579) (any, error) {
			return a.SupportsModule(t.Context(), bind.NewCallOptions().WithBlock("0x10"), NewModuleTypeRequest(account, big.NewInt(ModuleTypeHook)))
		}, false},
		{"isModuleInstalled", isInstalled, "0x0000000000000000000000000000000000000000000000000000000000000001", func(a *ERC7579) (any, error) {
			return a.IsModuleInstalled(t.Context(), bind.NewCallOptions().WithBlock("0x10"), NewModuleRequest(account, big.NewInt(ModuleTypeFallback), module, []byte{0x12, 0x34, 0x56, 0x78}))
		}, true},
		{"isValidSignature", isValid, "0x1626ba7e00000000000000000000000000000000000000000000000000000000", func(a *ERC7579) (any, error) {
			return a.IsValidSignature(t.Context(), bind.NewCallOptions().WithBlock("0x10"), erc1271.NewIsValidSignatureRequest(account, hash, []byte{0xab}))
		}, true},
		{"supportsInterface", supportsInterface, "0x0000000000000000000000000000000000000000000000000000000000000001", func(a *ERC7579) (any, error) {
			return a.SupportsInterface(t.Context(), bind.NewCallOptions().WithBlock("0x10"), erc165.NewSupportsInterfaceRequest(account, IERC7579ExecutionID))
		}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params := e.Params.([]any)
				call := params[0].(*rpc.CallArgs)
				require.Equal(t, account.String(), call.To)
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

func TestAccountSimulationsSendCallsFromTheCaller(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	module := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	execute, err := EncodeExecute(ModeSingle(), []byte{0x01})
	require.NoError(t, err)
	fromExecutor, err := EncodeExecuteFromExecutor(ModeBatch(), []byte{0x02})
	require.NoError(t, err)
	install, err := EncodeInstallModule(big.NewInt(ModuleTypeExecutor), module, []byte{0x03})
	require.NoError(t, err)
	uninstall, err := EncodeUninstallModule(big.NewInt(ModuleTypeExecutor), module, nil)
	require.NoError(t, err)

	cases := []struct {
		name     string
		calldata []byte
		result   string
		call     func(a *ERC7579, opts *bind.CallOptions) (any, error)
		want     any
	}{
		{"callExecute", execute, "0x", func(a *ERC7579, opts *bind.CallOptions) (any, error) {
			return nil, a.CallExecute(t.Context(), opts, NewExecuteRequest(account, ModeSingle(), []byte{0x01}))
		}, nil},
		{"callExecuteFromExecutor", fromExecutor, "0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000001ff00000000000000000000000000000000000000000000000000000000000000", func(a *ERC7579, opts *bind.CallOptions) (any, error) {
			return a.CallExecuteFromExecutor(t.Context(), opts, NewExecuteRequest(account, ModeBatch(), []byte{0x02}))
		}, [][]byte{{0xff}}},
		{"callInstallModule", install, "0x", func(a *ERC7579, opts *bind.CallOptions) (any, error) {
			return nil, a.CallInstallModule(t.Context(), opts, NewModuleRequest(account, big.NewInt(ModuleTypeExecutor), module, []byte{0x03}))
		}, nil},
		{"callUninstallModule", uninstall, "0x", func(a *ERC7579, opts *bind.CallOptions) (any, error) {
			return nil, a.CallUninstallModule(t.Context(), opts, NewModuleRequest(account, big.NewInt(ModuleTypeExecutor), module, nil))
		}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				call := e.Params.([]any)[0].(*rpc.CallArgs)
				require.Equal(t, account.String(), call.To)
				require.Equal(t, account.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				*e.Result.(*string) = tc.result
				return nil
			}).Once()

			got, err := tc.call(New(c), bind.NewCallOptions().WithFrom(account))
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestModuleCallsSendCallsFromTheAccount(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	module := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	hash := [32]byte{0x33}
	op := &erc4337.UserOperation{
		Sender:               account,
		Nonce:                big.NewInt(1),
		CallGasLimit:         big.NewInt(1),
		VerificationGasLimit: big.NewInt(1),
		PreVerificationGas:   big.NewInt(1),
		MaxFeePerGas:         big.NewInt(1),
		MaxPriorityFeePerGas: big.NewInt(1),
	}

	isModuleType, err := EncodeIsModuleType(big.NewInt(ModuleTypeValidator))
	require.NoError(t, err)
	isValid, err := EncodeIsValidSignatureWithSender(account, hash, []byte{0xab})
	require.NoError(t, err)
	onInstall, err := EncodeOnInstall([]byte{0x01})
	require.NoError(t, err)
	onUninstall, err := EncodeOnUninstall(nil)
	require.NoError(t, err)
	validate, err := EncodeValidateUserOp(op, hash)
	require.NoError(t, err)
	preCheck, err := EncodePreCheck(account, big.NewInt(3), []byte{0x04})
	require.NoError(t, err)
	postCheck, err := EncodePostCheck([]byte{0x05})
	require.NoError(t, err)

	cases := []struct {
		name     string
		calldata []byte
		result   string
		call     func(m *ERC7579, opts *bind.CallOptions) (any, error)
		want     any
	}{
		{"isModuleType", isModuleType, "0x0000000000000000000000000000000000000000000000000000000000000001", func(m *ERC7579, opts *bind.CallOptions) (any, error) {
			return m.IsModuleType(t.Context(), opts, NewModuleTypeRequest(module, big.NewInt(ModuleTypeValidator)))
		}, true},
		{"isValidSignatureWithSender valid", isValid, "0x1626ba7e00000000000000000000000000000000000000000000000000000000", func(m *ERC7579, opts *bind.CallOptions) (any, error) {
			return m.IsValidSignatureWithSender(t.Context(), opts, NewIsValidSignatureWithSenderRequest(module, account, hash, []byte{0xab}))
		}, true},
		{"isValidSignatureWithSender invalid", isValid, "0xffffffff00000000000000000000000000000000000000000000000000000000", func(m *ERC7579, opts *bind.CallOptions) (any, error) {
			return m.IsValidSignatureWithSender(t.Context(), opts, NewIsValidSignatureWithSenderRequest(module, account, hash, []byte{0xab}))
		}, false},
		{"callOnInstall", onInstall, "0x", func(m *ERC7579, opts *bind.CallOptions) (any, error) {
			return nil, m.CallOnInstall(t.Context(), opts, NewModuleDataRequest(module, []byte{0x01}))
		}, nil},
		{"callOnUninstall", onUninstall, "0x", func(m *ERC7579, opts *bind.CallOptions) (any, error) {
			return nil, m.CallOnUninstall(t.Context(), opts, NewModuleDataRequest(module, nil))
		}, nil},
		{"callValidateUserOp", validate, "0x0000000000000000000000000000000000000000000000000000000000000001", func(m *ERC7579, opts *bind.CallOptions) (any, error) {
			return m.CallValidateUserOp(t.Context(), opts, NewValidateUserOpRequest(module, op, hash))
		}, big.NewInt(ValidationFailed)},
		{"callPreCheck", preCheck, "0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000003c0ffee0000000000000000000000000000000000000000000000000000000000", func(m *ERC7579, opts *bind.CallOptions) (any, error) {
			return m.CallPreCheck(t.Context(), opts, NewPreCheckRequest(module, account, big.NewInt(3), []byte{0x04}))
		}, []byte{0xc0, 0xff, 0xee}},
		{"callPostCheck", postCheck, "0x", func(m *ERC7579, opts *bind.CallOptions) (any, error) {
			return nil, m.CallPostCheck(t.Context(), opts, NewModuleDataRequest(module, []byte{0x05}))
		}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				call := e.Params.([]any)[0].(*rpc.CallArgs)
				require.Equal(t, module.String(), call.To)
				require.Equal(t, account.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				*e.Result.(*string) = tc.result
				return nil
			}).Once()

			got, err := tc.call(New(c), bind.NewCallOptions().WithFrom(account))
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestCallsMapAccountReverts(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	module := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	cases := []struct {
		name string
		data string
		want error
	}{
		{"unauthorized", "0x7cf8632b0000000000000000000000003333333333333333333333333333333333333333", ErrUnauthorized},
		{"uninstalled", "0x1343d68d00000000000000000000000000000000000000000000000000000000000000020000000000000000000000002222222222222222222222222222222222222222", ErrUninstalledModule},
		{"unsupported call type", "0xb1be6a96fe00000000000000000000000000000000000000000000000000000000000000", ErrUnsupportedCallType},
		{"decoding", "0xeb0bcc5d", ErrDecoding},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(tc.data)
			require.NoError(t, err)
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: raw}).Times(4)

			a := NewERC7579AccountReader(c)
			err = a.CallExecute(t.Context(), nil, NewExecuteRequest(account, ModeSingle(), []byte{0x01}))
			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, "erc7579: callExecute: ")
			_, err = a.CallExecuteFromExecutor(t.Context(), nil, NewExecuteRequest(account, ModeSingle(), []byte{0x01}))
			require.ErrorIs(t, err, tc.want)
			err = a.CallInstallModule(t.Context(), nil, NewModuleRequest(account, big.NewInt(ModuleTypeExecutor), module, nil))
			require.ErrorIs(t, err, tc.want)
			err = a.CallUninstallModule(t.Context(), nil, NewModuleRequest(account, big.NewInt(ModuleTypeExecutor), module, nil))
			require.ErrorIs(t, err, tc.want)
			rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
			require.True(t, ok)
			require.Equal(t, 3, rpcErr.Code)
		})
	}
}

func TestCallExecuteKeepsInnerRevert(t *testing.T) {
	raw, err := json.Marshal("0x8c0b8d660000000000000000000000000000000000000000000000000000000000000007")
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: raw}).Once()

	err = NewERC7579AccountReader(c).CallExecute(t.Context(), nil, NewExecuteRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), ModeSingle(), []byte{0x01}))
	require.NotErrorIs(t, err, ErrUnknown)
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	require.True(t, ok)
	require.Equal(t, raw, []byte(rpcErr.Data))
}

func TestReadsRejectMalformedResults(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	module := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	cases := []struct {
		name string
		call func(c rpc.Client) error
		msg  string
	}{
		{"accountId", func(c rpc.Client) error {
			_, err := NewERC7579AccountReader(c).AccountID(t.Context(), nil, NewContractRequest(account))
			return err
		}, "erc7579: accountId: erc7579: decodeAccountID: "},
		{"supportsExecutionMode", func(c rpc.Client) error {
			_, err := NewERC7579AccountReader(c).SupportsExecutionMode(t.Context(), nil, NewSupportsExecutionModeRequest(account, ModeSingle()))
			return err
		}, "erc7579: supportsExecutionMode: erc7579: decodeBool: "},
		{"supportsModule", func(c rpc.Client) error {
			_, err := NewERC7579AccountReader(c).SupportsModule(t.Context(), nil, NewModuleTypeRequest(account, big.NewInt(1)))
			return err
		}, "erc7579: supportsModule: erc7579: decodeBool: "},
		{"isModuleInstalled", func(c rpc.Client) error {
			_, err := NewERC7579AccountReader(c).IsModuleInstalled(t.Context(), nil, NewModuleRequest(account, big.NewInt(1), module, nil))
			return err
		}, "erc7579: isModuleInstalled: erc7579: decodeBool: "},
		{"callExecuteFromExecutor", func(c rpc.Client) error {
			_, err := NewERC7579AccountReader(c).CallExecuteFromExecutor(t.Context(), nil, NewExecuteRequest(account, ModeSingle(), []byte{0x01}))
			return err
		}, "erc7579: callExecuteFromExecutor: erc7579: decodeExecuteFromExecutor: "},
		{"isModuleType", func(c rpc.Client) error {
			_, err := NewERC7579ModuleReader(c).IsModuleType(t.Context(), nil, NewModuleTypeRequest(module, big.NewInt(1)))
			return err
		}, "erc7579: isModuleType: erc7579: decodeBool: "},
		{"isValidSignatureWithSender", func(c rpc.Client) error {
			_, err := NewERC7579ModuleReader(c).IsValidSignatureWithSender(t.Context(), nil, NewIsValidSignatureWithSenderRequest(module, account, [32]byte{}, nil))
			return err
		}, "erc7579: isValidSignatureWithSender: erc7579: decodeIsValidSignatureWithSender: "},
		{"callValidateUserOp", func(c rpc.Client) error {
			_, err := NewERC7579ModuleReader(c).CallValidateUserOp(t.Context(), nil, NewValidateUserOpRequest(module, &erc4337.UserOperation{Sender: account, Nonce: big.NewInt(0), CallGasLimit: big.NewInt(0), VerificationGasLimit: big.NewInt(0), PreVerificationGas: big.NewInt(0), MaxFeePerGas: big.NewInt(0), MaxPriorityFeePerGas: big.NewInt(0)}, [32]byte{}))
			return err
		}, "erc7579: callValidateUserOp: erc7579: decodeValidateUserOp: "},
		{"callPreCheck", func(c rpc.Client) error {
			_, err := NewERC7579ModuleReader(c).CallPreCheck(t.Context(), nil, NewPreCheckRequest(module, account, nil, nil))
			return err
		}, "erc7579: callPreCheck: erc7579: decodePreCheck: "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = "0x01"
				return nil
			}).Once()

			require.ErrorContains(t, tc.call(c), tc.msg)
		})
	}
}

func TestRequestsAreValidatedBeforeAnyCall(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	a := New(mocks.NewClient(t))
	m := NewERC7579ModuleReader(mocks.NewClient(t))
	cases := []struct {
		name string
		call func() error
		msg  string
	}{
		{"accountId", func() error {
			_, err := a.AccountID(t.Context(), nil, nil)
			return err
		}, "erc7579: accountId: invalid request: request is nil"},
		{"supportsExecutionMode", func() error {
			_, err := a.SupportsExecutionMode(t.Context(), nil, NewSupportsExecutionModeRequest(nil, ModeSingle()))
			return err
		}, "erc7579: supportsExecutionMode: invalid request: contract is nil"},
		{"supportsModule", func() error {
			_, err := a.SupportsModule(t.Context(), nil, NewModuleTypeRequest(account, nil))
			return err
		}, "erc7579: supportsModule: invalid request: moduleTypeId must be a uint256"},
		{"isModuleInstalled", func() error {
			_, err := a.IsModuleInstalled(t.Context(), nil, NewModuleRequest(account, big.NewInt(1), nil, nil))
			return err
		}, "erc7579: isModuleInstalled: invalid request: module is nil"},
		{"callExecute", func() error {
			return a.CallExecute(t.Context(), nil, NewExecuteRequest(account, ModeSingle(), nil))
		}, "erc7579: callExecute: invalid request: executionCalldata is empty"},
		{"callExecuteFromExecutor", func() error {
			_, err := a.CallExecuteFromExecutor(t.Context(), nil, nil)
			return err
		}, "erc7579: callExecuteFromExecutor: invalid request: request is nil"},
		{"callInstallModule", func() error {
			return a.CallInstallModule(t.Context(), nil, NewModuleRequest(account, big.NewInt(-1), account, nil))
		}, "erc7579: callInstallModule: invalid request: moduleTypeId must be a uint256"},
		{"callUninstallModule", func() error {
			return a.CallUninstallModule(t.Context(), nil, NewModuleRequest(nil, big.NewInt(1), account, nil))
		}, "erc7579: callUninstallModule: invalid request: contract is nil"},
		{"execute", func() error {
			_, err := a.Execute(t.Context(), nil, nil)
			return err
		}, "erc7579: execute: invalid request: request is nil"},
		{"executeFromExecutor", func() error {
			_, err := a.ExecuteFromExecutor(t.Context(), nil, NewExecuteRequest(account, ModeSingle(), nil))
			return err
		}, "erc7579: executeFromExecutor: invalid request: executionCalldata is empty"},
		{"installModule", func() error {
			_, err := a.InstallModule(t.Context(), nil, NewModuleRequest(account, big.NewInt(1), nil, nil))
			return err
		}, "erc7579: installModule: invalid request: module is nil"},
		{"uninstallModule", func() error {
			_, err := a.UninstallModule(t.Context(), nil, nil)
			return err
		}, "erc7579: uninstallModule: invalid request: request is nil"},
		{"isModuleType", func() error {
			_, err := m.IsModuleType(t.Context(), nil, NewModuleTypeRequest(nil, big.NewInt(1)))
			return err
		}, "erc7579: isModuleType: invalid request: contract is nil"},
		{"isValidSignatureWithSender", func() error {
			_, err := m.IsValidSignatureWithSender(t.Context(), nil, NewIsValidSignatureWithSenderRequest(account, nil, [32]byte{}, nil))
			return err
		}, "erc7579: isValidSignatureWithSender: invalid request: sender is nil"},
		{"callOnInstall", func() error {
			return m.CallOnInstall(t.Context(), nil, nil)
		}, "erc7579: callOnInstall: invalid request: request is nil"},
		{"callOnUninstall", func() error {
			return m.CallOnUninstall(t.Context(), nil, NewModuleDataRequest(nil, nil))
		}, "erc7579: callOnUninstall: invalid request: contract is nil"},
		{"callValidateUserOp", func() error {
			_, err := m.CallValidateUserOp(t.Context(), nil, NewValidateUserOpRequest(account, nil, [32]byte{}))
			return err
		}, "erc7579: callValidateUserOp: invalid request: userOp is nil"},
		{"callPreCheck", func() error {
			_, err := m.CallPreCheck(t.Context(), nil, NewPreCheckRequest(account, account, big.NewInt(-1), nil))
			return err
		}, "erc7579: callPreCheck: invalid request: value must be a uint256"},
		{"callPostCheck", func() error {
			return m.CallPostCheck(t.Context(), nil, nil)
		}, "erc7579: callPostCheck: invalid request: request is nil"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.msg)
		})
	}
}

func TestCallValidateUserOpRejectsAnUnpackableOperation(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	_, err := NewERC7579ModuleReader(mocks.NewClient(t)).CallValidateUserOp(t.Context(), nil, NewValidateUserOpRequest(account, &erc4337.UserOperation{Sender: account}, [32]byte{}))
	require.ErrorContains(t, err, "erc7579: callValidateUserOp: erc7579: encodeValidateUserOp: ")
}

func TestWritesBuildTransactions(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x7579))
	require.NoError(t, err)
	account := core.PubkeyToAddress(key.PublicKey())
	module := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	execute, err := EncodeExecute(ModeSingle(), []byte{0x01})
	require.NoError(t, err)
	fromExecutor, err := EncodeExecuteFromExecutor(ModeBatch(), []byte{0x02})
	require.NoError(t, err)
	install, err := EncodeInstallModule(big.NewInt(ModuleTypeHook), module, nil)
	require.NoError(t, err)
	uninstall, err := EncodeUninstallModule(big.NewInt(ModuleTypeHook), module, []byte{0x03})
	require.NoError(t, err)

	cases := []struct {
		name     string
		calldata []byte
		send     func(a *ERC7579, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"execute", execute, func(a *ERC7579, opts *bind.TransactOptions) (core.Transaction, error) {
			return a.Execute(t.Context(), opts, NewExecuteRequest(account, ModeSingle(), []byte{0x01}))
		}},
		{"executeFromExecutor", fromExecutor, func(a *ERC7579, opts *bind.TransactOptions) (core.Transaction, error) {
			return a.ExecuteFromExecutor(t.Context(), opts, NewExecuteRequest(account, ModeBatch(), []byte{0x02}))
		}},
		{"installModule", install, func(a *ERC7579, opts *bind.TransactOptions) (core.Transaction, error) {
			return a.InstallModule(t.Context(), opts, NewModuleRequest(account, big.NewInt(ModuleTypeHook), module, nil))
		}},
		{"uninstallModule", uninstall, func(a *ERC7579, opts *bind.TransactOptions) (core.Transaction, error) {
			return a.UninstallModule(t.Context(), opts, NewModuleRequest(account, big.NewInt(ModuleTypeHook), module, []byte{0x03}))
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(11155111)).
				WithNonce(3).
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

			signed, err := tc.send(New(c), bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))
			require.Equal(t, uint64(3), signed.AddressNonce())

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(account))
			require.Equal(t, tc.calldata, dyn.Data)
		})
	}
}

func TestWritesMapEstimateReverts(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x7579))
	require.NoError(t, err)
	account := core.PubkeyToAddress(key.PublicKey())

	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, 1, elems.Len())
		require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
		return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x7cf8632b0000000000000000000000003333333333333333333333333333333333333333"`)})
	}).Once()

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(11155111)).
		WithNonce(3).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))
	signed, err := NewERC7579AccountWriter(c).Execute(t.Context(), bind.NewTransactOptions(key, tmpl), NewExecuteRequest(account, ModeSingle(), []byte{0x01}))
	require.ErrorIs(t, err, ErrUnauthorized)
	require.ErrorContains(t, err, "erc7579: execute: ")
	require.Nil(t, signed)
}

func TestExecuteRejectsMissingOptions(t *testing.T) {
	signed, err := NewERC7579AccountWriter(mocks.NewClient(t)).Execute(t.Context(), nil, NewExecuteRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), ModeSingle(), []byte{0x01}))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.Nil(t, signed)
}
