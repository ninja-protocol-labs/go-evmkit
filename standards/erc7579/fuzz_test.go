package erc7579

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzModeRoundTrip$' -fuzztime=10s ./standards/erc7579
func FuzzModeRoundTrip(f *testing.F) {
	f.Add(byte(0x01), byte(0x01), []byte{0x12, 0x34, 0x56, 0x78}, []byte{0xaa})
	f.Add(byte(0xfe), byte(0x00), []byte{}, []byte{})
	f.Add(byte(0xff), byte(0xff), make([]byte, 8), make([]byte, 40))
	f.Fuzz(func(t *testing.T, callType, execType byte, selector, payload []byte) {
		var sel [4]byte
		copy(sel[:], selector)
		var pay [22]byte
		copy(pay[:], payload)

		m := NewMode(CallType(callType), ExecType(execType), sel, pay)
		require.Equal(t, CallType(callType), m.CallType())
		require.Equal(t, ExecType(execType), m.ExecType())
		require.Equal(t, sel, m.Selector())
		require.Equal(t, pay, m.Payload())
		require.Equal(t, [4]byte{}, [4]byte(m[2:6]))

		calldata, err := EncodeExecute(m, append([]byte{0x00}, payload...))
		require.NoError(t, err)
		gotMode, gotData, err := DecodeExecute(calldata)
		require.NoError(t, err)
		require.Equal(t, m, gotMode)
		require.Equal(t, append([]byte{0x00}, payload...), gotData)
	})
}

// go test -run '^$' -fuzz '^FuzzExecutionRoundTrips$' -fuzztime=10s ./standards/erc7579
func FuzzExecutionRoundTrips(f *testing.F) {
	f.Add([]byte{0x01}, uint64(1), []byte{0xde, 0xad, 0xbe, 0xef}, uint8(2))
	f.Add([]byte{}, uint64(0), []byte{}, uint8(0))
	f.Add(make([]byte, 64), ^uint64(0), make([]byte, 100), uint8(7))
	f.Fuzz(func(t *testing.T, seed []byte, value uint64, callData []byte, count uint8) {
		target := types.NewAddressFromBytes(core.Keccak256(seed).Bytes()[12:])
		v := new(big.Int).Lsh(new(big.Int).SetUint64(value), uint(count%192))

		single, err := EncodeSingleExecution(target, v, callData)
		require.NoError(t, err)
		require.Len(t, single, 52+len(callData))
		e, err := DecodeSingleExecution(single)
		require.NoError(t, err)
		require.True(t, e.Target.Equal(target))
		require.Zero(t, e.Value.Cmp(v))
		require.Equal(t, len(callData), len(e.CallData))

		delegate := EncodeDelegatecallExecution(target, callData)
		gotTarget, gotData, err := DecodeDelegatecallExecution(delegate)
		require.NoError(t, err)
		require.True(t, gotTarget.Equal(target))
		require.Equal(t, len(callData), len(gotData))

		executions := make([]Execution, count%5)
		for i := range executions {
			executions[i] = Execution{Target: target, Value: new(big.Int).SetUint64(value + uint64(i)), CallData: callData}
		}
		batch, err := EncodeBatchExecution(executions)
		require.NoError(t, err)
		decoded, err := DecodeBatchExecution(batch)
		require.NoError(t, err)
		require.Len(t, decoded, len(executions))
		for i := range decoded {
			require.True(t, decoded[i].Target.Equal(target))
			require.Zero(t, decoded[i].Value.Cmp(executions[i].Value))
			require.Equal(t, len(callData), len(decoded[i].CallData))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodersNeverPanic$' -fuzztime=10s ./standards/erc7579
func FuzzDecodersNeverPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 96))
	f.Add([]byte{0xe9, 0xae, 0x5c, 0x53, 0x01})
	f.Fuzz(func(t *testing.T, data []byte) {
		if e, err := DecodeSingleExecution(data); err == nil {
			require.Len(t, e.CallData, len(data)-52)
		}
		if _, callData, err := DecodeDelegatecallExecution(data); err == nil {
			require.Len(t, callData, len(data)-20)
		}
		_, _ = DecodeBatchExecution(data)
		_, _, _ = DecodeExecute(data)
		_, _ = DecodeExecuteFromExecutor(data)
		_, _ = DecodeAccountID(data)
		_, _ = DecodeBool(data)
		_, _ = DecodeValidateUserOp(data)
		_, _ = DecodeIsValidSignatureWithSender(data)
		_, _ = DecodePreCheck(data)
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./standards/erc7579
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0x7c, 0xf8, 0x63, 0x2b})
	f.Add([]byte{0xb1, 0xbe, 0x6a, 0x96, 0xfe})
	f.Add([]byte{0x13, 0x43, 0xd6, 0x8d})
	f.Add([]byte{0xaf, 0x5a, 0x72, 0x03, 0x01, 0x02, 0x03, 0x04})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		known := 0
		for _, sentinel := range []error{ErrUnauthorized, ErrUnsupportedCallType, ErrUnsupportedExecType, ErrMismatchedModuleTypeID, ErrUninstalledModule, ErrAlreadyInstalledModule, ErrUnsupportedModuleType, ErrDecoding, ErrMissingFallbackHandler, ErrCannotDecodeFallbackData, ErrHookModuleAlreadyPresent, ErrUnknown} {
			if errors.Is(err, sentinel) {
				known++
			}
		}
		require.Equal(t, 1, known)
	})
}

// go test -run '^$' -fuzz '^FuzzExtractNeverPanics$' -fuzztime=10s ./standards/erc7579
func FuzzExtractNeverPanics(f *testing.F) {
	f.Add(uint8(0), uint8(0), make([]byte, 64))
	f.Add(uint8(1), uint8(1), make([]byte, 128))
	f.Add(uint8(2), uint8(2), []byte{0x01})
	f.Fuzz(func(t *testing.T, which, extraTopics uint8, data []byte) {
		topic0 := []string{
			"0xd21d0b289f126c4b473ea641963e766833c2f13866e4ff480abd787c100ef123",
			"0x341347516a9de374859dfda710fa4828b2d48cb57d4fbe4c1149612b8e02276e",
			"0x2eea2f51f83910481f4b5ba28b7003a6e045d4b59f67dfff8d4c901194050089",
		}[which%3]
		topics := []types.Hash{*types.MustNewHashFromHex(topic0)}
		for i := range int(extraTopics % 2) {
			topics = append(topics, *core.Keccak256([]byte{byte(i)}))
		}
		logs := []core.Log{{Address: types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), Topics: topics, Data: data}}

		installed, err := ExtractModulesInstalled(logs)
		if err == nil && len(installed) == 1 {
			require.Equal(t, "0xd21d0b289f126c4b473ea641963e766833c2f13866e4ff480abd787c100ef123", topic0)
		}
		uninstalled, err := ExtractModulesUninstalled(logs)
		if err == nil && len(uninstalled) == 1 {
			require.Equal(t, "0x341347516a9de374859dfda710fa4828b2d48cb57d4fbe4c1149612b8e02276e", topic0)
		}
		fails, err := ExtractTryExecuteFails(logs)
		if err == nil && len(fails) == 1 {
			require.Equal(t, "0x2eea2f51f83910481f4b5ba28b7003a6e045d4b59f67dfff8d4c901194050089", topic0)
		}
	})
}
