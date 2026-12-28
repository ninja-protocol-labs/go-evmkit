package erc7579

import (
	"errors"
	"math/big"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4337"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestInterfaceIDsAreSelectorXORs(t *testing.T) {
	cases := []struct {
		name string
		id   erc165.InterfaceID
		sels []abi.Selector
	}{
		{"IERC7579Execution", IERC7579ExecutionID, []abi.Selector{executeFn.Selector(), executeFromExecutorFn.Selector()}},
		{"IERC7579AccountConfig", IERC7579AccountConfigID, []abi.Selector{accountIDFn.Selector(), supportsExecutionModeFn.Selector(), supportsModuleFn.Selector()}},
		{"IERC7579ModuleConfig", IERC7579ModuleConfigID, []abi.Selector{installModuleFn.Selector(), uninstallModuleFn.Selector(), isModuleInstalledFn.Selector()}},
		{"IERC7579Module", IERC7579ModuleID, []abi.Selector{onInstallFn.Selector(), onUninstallFn.Selector(), isModuleTypeFn.Selector()}},
		{"IERC7579Validator", IERC7579ValidatorID, []abi.Selector{validateUserOpFn.Selector(), isValidSignatureWithSenderFn.Selector()}},
		{"IERC7579Hook", IERC7579HookID, []abi.Selector{preCheckFn.Selector(), postCheckFn.Selector()}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.id, erc165.NewInterfaceID(tc.sels...))
		})
	}
}

func TestSelectorsAndTopics(t *testing.T) {
	cases := []struct {
		name string
		got  abi.Selector
		want string
	}{
		{"execute", executeFn.Selector(), "0xe9ae5c53"},
		{"executeFromExecutor", executeFromExecutorFn.Selector(), "0xd691c964"},
		{"accountId", accountIDFn.Selector(), "0x9cfd7cff"},
		{"supportsExecutionMode", supportsExecutionModeFn.Selector(), "0xd03c7914"},
		{"supportsModule", supportsModuleFn.Selector(), "0xf2dc691d"},
		{"installModule", installModuleFn.Selector(), "0x9517e29f"},
		{"uninstallModule", uninstallModuleFn.Selector(), "0xa71763a8"},
		{"isModuleInstalled", isModuleInstalledFn.Selector(), "0x112d3a7d"},
		{"onInstall", onInstallFn.Selector(), "0x6d61fe70"},
		{"onUninstall", onUninstallFn.Selector(), "0x8a91b0e3"},
		{"isModuleType", isModuleTypeFn.Selector(), "0xecd05961"},
		{"validateUserOp", validateUserOpFn.Selector(), "0x97003203"},
		{"isValidSignatureWithSender", isValidSignatureWithSenderFn.Selector(), "0xf551e2ee"},
		{"preCheck", preCheckFn.Selector(), "0xd68f6025"},
		{"postCheck", postCheckFn.Selector(), "0x173bf7da"},
		{"AccountUnauthorized", errAccountUnauthorized.Selector(), "0x7cf8632b"},
		{"ERC7579UnsupportedCallType", errUnsupportedCallType.Selector(), "0xb1be6a96"},
		{"ERC7579UnsupportedExecType", errUnsupportedExecType.Selector(), "0x23a24085"},
		{"ERC7579MismatchedModuleTypeId", errMismatchedModuleTypeID.Selector(), "0x8f89476f"},
		{"ERC7579UninstalledModule", errUninstalledModule.Selector(), "0x1343d68d"},
		{"ERC7579AlreadyInstalledModule", errAlreadyInstalledModule.Selector(), "0x95d48a5b"},
		{"ERC7579UnsupportedModuleType", errUnsupportedModuleType.Selector(), "0x60fa2b23"},
		{"ERC7579DecodingError", errDecodingError.Selector(), "0xeb0bcc5d"},
		{"ERC7579MissingFallbackHandler", errMissingFallbackHandler.Selector(), "0xaf5a7203"},
		{"ERC7579CannotDecodeFallbackData", errCannotDecodeFallbackData.Selector(), "0xfa298711"},
		{"ERC7579HookModuleAlreadyPresent", errHookModuleAlreadyPresent.Selector(), "0x1800bd1a"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got[:]))
		})
	}

	topics := []struct {
		name  string
		event *abi.Event
		want  string
	}{
		{"ModuleInstalled", moduleInstalledEvent, "0xd21d0b289f126c4b473ea641963e766833c2f13866e4ff480abd787c100ef123"},
		{"ModuleUninstalled", moduleUninstalledEvent, "0x341347516a9de374859dfda710fa4828b2d48cb57d4fbe4c1149612b8e02276e"},
		{"ERC7579TryExecuteFail", tryExecuteFailEvent, "0x2eea2f51f83910481f4b5ba28b7003a6e045d4b59f67dfff8d4c901194050089"},
	}
	for _, tc := range topics {
		t.Run(tc.name, func(t *testing.T) {
			topic, ok := tc.event.Topic0()
			require.True(t, ok)
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(topic[:]))
		})
	}
}

func TestModeLayout(t *testing.T) {
	payload := [22]byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff, 0x00, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88, 0x99, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
	m := NewMode(CallTypeBatch, ExecTypeTry, [4]byte{0x12, 0x34, 0x56, 0x78}, payload)
	require.Equal(t, "0x01010000000012345678aabbccddeeff00112233445566778899aabbccddeeff", encoding.Hex.EncodePrefixed(m[:]))
	require.Equal(t, CallTypeBatch, m.CallType())
	require.Equal(t, ExecTypeTry, m.ExecType())
	require.Equal(t, [4]byte{0x12, 0x34, 0x56, 0x78}, m.Selector())
	require.Equal(t, payload, m.Payload())

	require.Equal(t, Mode{}, ModeSingle())
	require.Equal(t, Mode{0x01}, ModeBatch())
	require.Equal(t, Mode{0xff}, ModeDelegatecall())
	require.Equal(t, Mode{0x00, 0x01}, ModeTrySingle())
	require.Equal(t, Mode{0x01, 0x01}, ModeTryBatch())
	require.Equal(t, Mode{0xff, 0x01}, ModeTryDelegatecall())
	require.Equal(t, CallTypeStatic, NewMode(CallTypeStatic, ExecTypeDefault, [4]byte{}, [22]byte{}).CallType())
}

func TestSingleExecutionRoundTrip(t *testing.T) {
	target := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	data, err := EncodeSingleExecution(target, big.NewInt(1_000_000_000_000_000_000), []byte{0xde, 0xad, 0xbe, 0xef})
	require.NoError(t, err)
	require.Equal(t, "0x11111111111111111111111111111111111111110000000000000000000000000000000000000000000000000de0b6b3a7640000deadbeef", encoding.Hex.EncodePrefixed(data))

	e, err := DecodeSingleExecution(data)
	require.NoError(t, err)
	require.True(t, e.Target.Equal(target))
	require.Zero(t, e.Value.Cmp(big.NewInt(1_000_000_000_000_000_000)))
	require.Equal(t, []byte{0xde, 0xad, 0xbe, 0xef}, e.CallData)

	data, err = EncodeSingleExecution(nil, nil, nil)
	require.NoError(t, err)
	require.Equal(t, make([]byte, 52), data)
	e, err = DecodeSingleExecution(data)
	require.NoError(t, err)
	require.True(t, e.Target.Equal(types.ZeroAddress()))
	require.Zero(t, e.Value.Sign())
	require.Empty(t, e.CallData)

	_, err = EncodeSingleExecution(target, big.NewInt(-1), nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = EncodeSingleExecution(target, new(big.Int).Lsh(big.NewInt(1), 256), nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = DecodeSingleExecution(make([]byte, 51))
	require.ErrorContains(t, err, "erc7579: decodeSingleExecution: 51 bytes")
}

func TestDelegatecallExecutionRoundTrip(t *testing.T) {
	target := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	data := EncodeDelegatecallExecution(target, []byte{0xde, 0xad, 0xbe, 0xef})
	require.Equal(t, "0x1111111111111111111111111111111111111111deadbeef", encoding.Hex.EncodePrefixed(data))

	got, callData, err := DecodeDelegatecallExecution(data)
	require.NoError(t, err)
	require.True(t, got.Equal(target))
	require.Equal(t, []byte{0xde, 0xad, 0xbe, 0xef}, callData)

	require.Equal(t, make([]byte, 20), EncodeDelegatecallExecution(nil, nil))
	_, _, err = DecodeDelegatecallExecution(make([]byte, 19))
	require.ErrorContains(t, err, "erc7579: decodeDelegatecallExecution: 19 bytes")
}

func TestBatchExecutionRoundTrip(t *testing.T) {
	target := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	data, err := EncodeBatchExecution([]Execution{
		*NewExecution(target, big.NewInt(1), []byte{0xde, 0xad, 0xbe, 0xef}),
		*NewExecution(nil, nil, nil),
	})
	require.NoError(t, err)
	require.Equal(t, "0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000e00000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000004deadbeef000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	executions, err := DecodeBatchExecution(data)
	require.NoError(t, err)
	require.Len(t, executions, 2)
	require.True(t, executions[0].Target.Equal(target))
	require.Zero(t, executions[0].Value.Cmp(big.NewInt(1)))
	require.Equal(t, []byte{0xde, 0xad, 0xbe, 0xef}, executions[0].CallData)
	require.True(t, executions[1].Target.Equal(types.ZeroAddress()))
	require.Zero(t, executions[1].Value.Sign())
	require.Empty(t, executions[1].CallData)

	data, err = EncodeBatchExecution(nil)
	require.NoError(t, err)
	executions, err = DecodeBatchExecution(data)
	require.NoError(t, err)
	require.Empty(t, executions)

	_, err = EncodeBatchExecution([]Execution{{Value: big.NewInt(-1)}})
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "executions[0]")
	_, err = DecodeBatchExecution([]byte{0x01})
	require.ErrorContains(t, err, "erc7579: decodeBatchExecution")
}

func TestAccountCalldataGoldens(t *testing.T) {
	raw, err := encoding.Hex.Decode("0x01010000000012345678aabbccddeeff00112233445566778899aabbccddeeff")
	require.NoError(t, err)
	m := Mode(raw)
	module := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	signer, err := encoding.Hex.Decode("0x2222222222222222222222222222222222222222")
	require.NoError(t, err)

	data, err := EncodeExecute(m, []byte{0xde, 0xad, 0xbe, 0xef})
	require.NoError(t, err)
	require.Equal(t, "0xe9ae5c5301010000000012345678aabbccddeeff00112233445566778899aabbccddeeff00000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000004deadbeef00000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))
	gotMode, gotData, err := DecodeExecute(data)
	require.NoError(t, err)
	require.Equal(t, m, gotMode)
	require.Equal(t, []byte{0xde, 0xad, 0xbe, 0xef}, gotData)

	data, err = EncodeExecuteFromExecutor(m, []byte{0xde, 0xad, 0xbe, 0xef})
	require.NoError(t, err)
	require.Equal(t, "0xd691c96401010000000012345678aabbccddeeff00112233445566778899aabbccddeeff00000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000004deadbeef00000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))
	gotMode, gotData, err = DecodeExecute(data)
	require.NoError(t, err)
	require.Equal(t, m, gotMode)
	require.Equal(t, []byte{0xde, 0xad, 0xbe, 0xef}, gotData)

	_, _, err = DecodeExecute([]byte{0xe9, 0xae})
	require.ErrorContains(t, err, "erc7579: decodeExecute")
	wrong, err := encoding.Hex.Decode("0xf2dc691d0000000000000000000000000000000000000000000000000000000000000002")
	require.NoError(t, err)
	_, _, err = DecodeExecute(wrong)
	require.ErrorContains(t, err, "erc7579: decodeExecute")

	data, err = EncodeSupportsExecutionMode(m)
	require.NoError(t, err)
	require.Equal(t, "0xd03c791401010000000012345678aabbccddeeff00112233445566778899aabbccddeeff", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeSupportsModule(big.NewInt(ModuleTypeExecutor))
	require.NoError(t, err)
	require.Equal(t, "0xf2dc691d0000000000000000000000000000000000000000000000000000000000000002", encoding.Hex.EncodePrefixed(data))

	require.Equal(t, "0x9cfd7cff", encoding.Hex.EncodePrefixed(EncodeAccountID()))

	data, err = EncodeInstallModule(big.NewInt(ModuleTypeValidator), module, signer)
	require.NoError(t, err)
	require.Equal(t, "0x9517e29f00000000000000000000000000000000000000000000000000000000000000010000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000142222222222222222222222222222222222222222000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeUninstallModule(big.NewInt(ModuleTypeHook), module, nil)
	require.NoError(t, err)
	require.Equal(t, "0xa71763a80000000000000000000000000000000000000000000000000000000000000004000000000000000000000000111111111111111111111111111111111111111100000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeIsModuleInstalled(big.NewInt(ModuleTypeFallback), module, []byte{0x12, 0x34, 0x56, 0x78})
	require.NoError(t, err)
	require.Equal(t, "0x112d3a7d00000000000000000000000000000000000000000000000000000000000000030000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000041234567800000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	_, err = EncodeSupportsModule(big.NewInt(-1))
	require.Error(t, err)
	_, err = EncodeInstallModule(nil, module, nil)
	require.Error(t, err)
}

func TestModuleCalldataGoldens(t *testing.T) {
	sender := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	raw, err := encoding.Hex.Decode("0x3333333333333333333333333333333333333333333333333333333333333333")
	require.NoError(t, err)
	hash := [32]byte(raw)

	signer, err := encoding.Hex.Decode("0x2222222222222222222222222222222222222222")
	require.NoError(t, err)
	data, err := EncodeOnInstall(signer)
	require.NoError(t, err)
	require.Equal(t, "0x6d61fe70000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000142222222222222222222222222222222222222222000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeOnUninstall(nil)
	require.NoError(t, err)
	require.Equal(t, "0x8a91b0e300000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	data, err = EncodeIsModuleType(big.NewInt(ModuleTypeHook))
	require.NoError(t, err)
	require.Equal(t, "0xecd059610000000000000000000000000000000000000000000000000000000000000004", encoding.Hex.EncodePrefixed(data))

	op := &erc4337.UserOperation{
		Sender:               sender,
		Nonce:                big.NewInt(7),
		CallData:             []byte{0xde, 0xad, 0xbe, 0xef},
		CallGasLimit:         big.NewInt(200_000),
		VerificationGasLimit: big.NewInt(100_000),
		PreVerificationGas:   big.NewInt(50_000),
		MaxFeePerGas:         big.NewInt(2_000_000_000),
		MaxPriorityFeePerGas: big.NewInt(1_000_000_000),
		Signature:            []byte{0xab, 0xcd},
	}
	data, err = EncodeValidateUserOp(op, hash)
	require.NoError(t, err)
	require.Equal(t, "0x97003203000000000000000000000000000000000000000000000000000000000000004033333333333333333333333333333333333333333333333333333333333333330000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000000000000700000000000000000000000000000000000000000000000000000000000001200000000000000000000000000000000000000000000000000000000000000140000000000000000000000000000186a000000000000000000000000000030d40000000000000000000000000000000000000000000000000000000000000c3500000000000000000000000003b9aca0000000000000000000000000077359400000000000000000000000000000000000000000000000000000000000000018000000000000000000000000000000000000000000000000000000000000001a000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004deadbeef0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000002abcd000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))
	_, err = EncodeValidateUserOp(&erc4337.UserOperation{Sender: sender}, hash)
	require.ErrorContains(t, err, "erc7579: encodeValidateUserOp")

	data, err = EncodeIsValidSignatureWithSender(sender, hash, []byte{0xab, 0xcd})
	require.NoError(t, err)
	require.Equal(t, "0xf551e2ee0000000000000000000000001111111111111111111111111111111111111111333333333333333333333333333333333333333333333333333333333333333300000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000002abcd000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	data, err = EncodePreCheck(sender, big.NewInt(5), []byte{0xde, 0xad, 0xbe, 0xef})
	require.NoError(t, err)
	require.Equal(t, "0xd68f60250000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000000000000500000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000004deadbeef00000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	data, err = EncodePostCheck([]byte{0x01})
	require.NoError(t, err)
	require.Equal(t, "0x173bf7da000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000010100000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))
}

func TestDecodeReturns(t *testing.T) {
	raw, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000080000000000000000000000000000000000000000000000000000000000000000101000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	returnData, err := DecodeExecuteFromExecutor(raw)
	require.NoError(t, err)
	require.Equal(t, [][]byte{{0x01}, {}}, returnData)

	raw, err = encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000033406f70656e7a657070656c696e2f636f6e7472616374732e4163636f756e7445524337353739486f6f6b65642e76312e302e3000000000000000000000000000")
	require.NoError(t, err)
	id, err := DecodeAccountID(raw)
	require.NoError(t, err)
	require.Equal(t, "@openzeppelin/contracts.AccountERC7579Hooked.v1.0.0", id)

	raw, err = encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	ok, err := DecodeBool(raw)
	require.NoError(t, err)
	require.True(t, ok)

	raw, err = encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	validationData, err := DecodeValidateUserOp(raw)
	require.NoError(t, err)
	require.Zero(t, validationData.Cmp(big.NewInt(ValidationFailed)))

	raw, err = encoding.Hex.Decode("0x1626ba7e00000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	magic, err := DecodeIsValidSignatureWithSender(raw)
	require.NoError(t, err)
	require.Equal(t, [4]byte{0x16, 0x26, 0xba, 0x7e}, magic)

	raw, err = encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000003c0ffee0000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	hookData, err := DecodePreCheck(raw)
	require.NoError(t, err)
	require.Equal(t, []byte{0xc0, 0xff, 0xee}, hookData)

	_, err = DecodeExecuteFromExecutor([]byte{0x01})
	require.ErrorContains(t, err, "erc7579: decodeExecuteFromExecutor")
	_, err = DecodeAccountID(nil)
	require.ErrorContains(t, err, "erc7579: decodeAccountID")
	_, err = DecodeBool(nil)
	require.ErrorContains(t, err, "erc7579: decodeBool")
	_, err = DecodeValidateUserOp(nil)
	require.ErrorContains(t, err, "erc7579: decodeValidateUserOp")
	_, err = DecodeIsValidSignatureWithSender(nil)
	require.ErrorContains(t, err, "erc7579: decodeIsValidSignatureWithSender")
	_, err = DecodePreCheck(nil)
	require.ErrorContains(t, err, "erc7579: decodePreCheck")
}

func TestDecodeError(t *testing.T) {
	module := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	cases := []struct {
		name string
		data string
		want error
		msg  string
	}{
		{"AccountUnauthorized", "0x7cf8632b0000000000000000000000001111111111111111111111111111111111111111", ErrUnauthorized, "account unauthorized: sender 0x1111111111111111111111111111111111111111"},
		{"AccountUnauthorized short", "0x7cf8632b", ErrUnauthorized, "account unauthorized"},
		{"UnsupportedCallType", "0xb1be6a96fe00000000000000000000000000000000000000000000000000000000000000", ErrUnsupportedCallType, "unsupported call type: 0xfe"},
		{"UnsupportedCallType short", "0xb1be6a96", ErrUnsupportedCallType, "unsupported call type"},
		{"UnsupportedExecType", "0x23a240850200000000000000000000000000000000000000000000000000000000000000", ErrUnsupportedExecType, "unsupported exec type: 0x02"},
		{"UnsupportedExecType short", "0x23a24085", ErrUnsupportedExecType, "unsupported exec type"},
		{"MismatchedModuleTypeId", "0x8f89476f00000000000000000000000000000000000000000000000000000000000000020000000000000000000000001111111111111111111111111111111111111111", ErrMismatchedModuleTypeID, "mismatched module type id: module type 2, module 0x1111111111111111111111111111111111111111"},
		{"MismatchedModuleTypeId short", "0x8f89476f", ErrMismatchedModuleTypeID, "mismatched module type id"},
		{"UninstalledModule", "0x1343d68d00000000000000000000000000000000000000000000000000000000000000020000000000000000000000001111111111111111111111111111111111111111", ErrUninstalledModule, "module not installed: module type 2, module 0x1111111111111111111111111111111111111111"},
		{"UninstalledModule short", "0x1343d68d", ErrUninstalledModule, "module not installed"},
		{"AlreadyInstalledModule", "0x95d48a5b00000000000000000000000000000000000000000000000000000000000000010000000000000000000000001111111111111111111111111111111111111111", ErrAlreadyInstalledModule, "module already installed: module type 1, module 0x1111111111111111111111111111111111111111"},
		{"AlreadyInstalledModule short", "0x95d48a5b", ErrAlreadyInstalledModule, "module already installed"},
		{"UnsupportedModuleType", "0x60fa2b230000000000000000000000000000000000000000000000000000000000000005", ErrUnsupportedModuleType, "unsupported module type: 5"},
		{"UnsupportedModuleType short", "0x60fa2b23", ErrUnsupportedModuleType, "unsupported module type"},
		{"DecodingError", "0xeb0bcc5d", ErrDecoding, "execution calldata decoding error"},
		{"MissingFallbackHandler", "0xaf5a7203abcdef0100000000000000000000000000000000000000000000000000000000", ErrMissingFallbackHandler, "missing fallback handler: selector 0xabcdef01"},
		{"MissingFallbackHandler short", "0xaf5a7203", ErrMissingFallbackHandler, "missing fallback handler"},
		{"CannotDecodeFallbackData", "0xfa298711", ErrCannotDecodeFallbackData, "cannot decode fallback data"},
		{"HookModuleAlreadyPresent", "0x1800bd1a0000000000000000000000001111111111111111111111111111111111111111", ErrHookModuleAlreadyPresent, "hook module already present: 0x1111111111111111111111111111111111111111"},
		{"HookModuleAlreadyPresent short", "0x1800bd1a", ErrHookModuleAlreadyPresent, "hook module already present"},
		{"unknown selector", "0xdeadbeef", ErrUnknown, "unknown revert: 0xdeadbeef"},
		{"too short", "0x01", ErrUnknown, "unknown revert: 0x01"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data, err := encoding.Hex.Decode(tc.data)
			require.NoError(t, err)
			got := DecodeError(data)
			require.ErrorIs(t, got, tc.want)
			require.Equal(t, tc.msg, got.Error())
		})
	}

	var moduleErr *ModuleError
	raw, err := encoding.Hex.Decode("0x1343d68d00000000000000000000000000000000000000000000000000000000000000020000000000000000000000001111111111111111111111111111111111111111")
	require.NoError(t, err)
	require.True(t, errors.As(DecodeError(raw), &moduleErr))
	require.Zero(t, moduleErr.ModuleTypeID.Cmp(big.NewInt(ModuleTypeExecutor)))
	require.True(t, moduleErr.Module.Equal(module))
}

func TestMapRevertError(t *testing.T) {
	plain := errors.New("boom")
	require.Equal(t, plain, MapRevertError(plain))
	require.Nil(t, MapRevertError((*rpc.ResponseError)(nil)))

	known := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"0x1343d68d00000000000000000000000000000000000000000000000000000000000000020000000000000000000000001111111111111111111111111111111111111111"`)}
	mapped := MapRevertError(known)
	require.ErrorIs(t, mapped, ErrUninstalledModule)
	require.ErrorIs(t, mapped, known)

	bubbled := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"0x8c0b8d660000000000000000000000000000000000000000000000000000000000000007"`)}
	require.Equal(t, error(bubbled), MapRevertError(bubbled))

	for _, data := range []string{``, `123`, `"zz"`, `"0x01"`} {
		e := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(data)}
		require.Equal(t, error(e), MapRevertError(e))
	}
}
