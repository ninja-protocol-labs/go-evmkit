package erc6551

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorsTopicsAndInterfaceIDs(t *testing.T) {
	cases := []struct {
		name string
		got  [4]byte
		want string
	}{
		{"createAccount", createAccountFn.Selector(), "0x8a54c52f"},
		{"account", accountFn.Selector(), "0x246a0021"},
		{"token", tokenFn.Selector(), "0xfc0c546a"},
		{"state", stateFn.Selector(), "0xc19d93fb"},
		{"isValidSigner", isValidSignerFn.Selector(), "0x523e3260"},
		{"execute", executeFn.Selector(), "0x51945447"},
		{"AccountCreationFailed", errAccountCreationFailed.Selector(), "0x20188a59"},
		{"IERC6551Account", AccountInterfaceID, "0x6faff5f1"},
		{"IERC6551Executable", ExecutableInterfaceID, "0x51945447"},
		{"isValidSigner magic", ValidSignerMagic(), "0x523e3260"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got[:]))
		})
	}

	token, state, signer := tokenFn.Selector(), stateFn.Selector(), isValidSignerFn.Selector()
	xor := erc165.NewInterfaceID(token, state, signer)
	require.Equal(t, AccountInterfaceID, xor)
	require.Equal(t, ExecutableInterfaceID, erc165.NewInterfaceID(executeFn.Selector()))
	require.Equal(t, ValidSignerMagic(), [4]byte(isValidSignerFn.Selector()))

	topic, ok := accountCreatedEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0x79f19b3655ee38b1ce526556b7731a20c8f218fbda4a3990b6cc4172fdf88722", encoding.Hex.EncodePrefixed(topic[:]))
	require.Equal(t, 4, accountCreatedEvent.TopicCount())
}

func TestCalldataGoldens(t *testing.T) {
	b := NewBinding(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe"), [32]byte{}, big.NewInt(1), types.MustNewAddressFromHex("0xcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf"), big.NewInt(123))
	args := "000000000000000000000000bebebebebebebebebebebebebebebebebebebebe00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001000000000000000000000000cfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf000000000000000000000000000000000000000000000000000000000000007b"

	create, err := EncodeCreateAccount(b)
	require.NoError(t, err)
	require.Equal(t, "0x8a54c52f"+args, encoding.Hex.EncodePrefixed(create))
	account, err := EncodeAccount(b)
	require.NoError(t, err)
	require.Equal(t, "0x246a0021"+args, encoding.Hex.EncodePrefixed(account))

	execute, err := EncodeExecute(types.MustNewAddressFromHex("0xcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf"), big.NewInt(1_000_000_000_000_000_000), []byte{0xab, 0xcd, 0xef}, OperationCall)
	require.NoError(t, err)
	require.Equal(t, "0x51945447000000000000000000000000cfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf0000000000000000000000000000000000000000000000000de0b6b3a7640000000000000000000000000000000000000000000000000000000000000000008000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000003abcdef0000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(execute))

	signer, err := EncodeIsValidSigner(types.MustNewAddressFromHex("0xBC9512A5181070fDBE794Eb261622463c1414C1F"), nil)
	require.NoError(t, err)
	require.Equal(t, "0x523e3260000000000000000000000000bc9512a5181070fdbe794eb261622463c1414c1f00000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(signer))

	require.Equal(t, "0xfc0c546a", encoding.Hex.EncodePrefixed(EncodeToken()))
	require.Equal(t, "0xc19d93fb", encoding.Hex.EncodePrefixed(EncodeState()))

	_, err = EncodeCreateAccount(NewBinding(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe"), [32]byte{}, nil, types.MustNewAddressFromHex("0xcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf"), big.NewInt(1)))
	require.Error(t, err)
	_, err = EncodeAccount(NewBinding(new(types.Address), [32]byte{}, big.NewInt(1), types.MustNewAddressFromHex("0xcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf"), big.NewInt(1)))
	require.Error(t, err)
	_, err = EncodeExecute(types.MustNewAddressFromHex("0xcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf"), big.NewInt(-1), nil, OperationCall)
	require.Error(t, err)
}

func TestDecodeReturns(t *testing.T) {
	raw1, err := encoding.Hex.Decode("0x0000000000000000000000003b81c21f0be3b5380b62d6ddb02246dff803df5a")
	require.NoError(t, err)
	a, err := DecodeAddress(raw1)
	require.NoError(t, err)
	require.Equal(t, "0x3B81C21f0be3B5380b62d6DDB02246dfF803dF5A", a.String())

	raw2, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000aa36a7000000000000000000000000cfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf000000000000000000000000000000000000000000000000000000000000007b")
	require.NoError(t, err)
	token, err := DecodeToken(raw2)
	require.NoError(t, err)
	require.Zero(t, token.ChainID.Cmp(big.NewInt(11155111)))
	require.True(t, token.TokenContract.Equal(types.MustNewAddressFromHex("0xcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf")))
	require.Zero(t, token.TokenID.Cmp(big.NewInt(123)))

	raw3, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000002")
	require.NoError(t, err)
	state, err := DecodeState(raw3)
	require.NoError(t, err)
	require.Zero(t, state.Cmp(big.NewInt(2)))

	raw4, err := encoding.Hex.Decode("0x523e326000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	magic, err := DecodeIsValidSigner(raw4)
	require.NoError(t, err)
	require.Equal(t, ValidSignerMagic(), magic)

	raw5, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000020abc000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	result, err := DecodeExecute(raw5)
	require.NoError(t, err)
	require.Equal(t, []byte{0x0a, 0xbc}, result)

	for _, data := range [][]byte{nil, {0x01}, make([]byte, 31)} {
		_, err = DecodeAddress(data)
		require.Error(t, err)
		_, err = DecodeToken(data)
		require.Error(t, err)
		_, err = DecodeState(data)
		require.Error(t, err)
		_, err = DecodeIsValidSigner(data)
		require.Error(t, err)
		_, err = DecodeExecute(data)
		require.Error(t, err)
	}
}

func TestDecodeErrorAndMapRevertError(t *testing.T) {
	require.ErrorIs(t, DecodeError([]byte{0x20, 0x18, 0x8a, 0x59}), ErrAccountCreationFailed)
	require.ErrorIs(t, DecodeError([]byte{0xde, 0xad, 0xbe, 0xef}), ErrUnknown)
	require.ErrorIs(t, DecodeError(nil), ErrUnknown)

	mapped := MapRevertError(fmt.Errorf("rpc: %s: %w", rpc.MethodETHCall, &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x20188a59"`)}))
	require.ErrorIs(t, mapped, ErrAccountCreationFailed)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, mapped, &rpcErr)

	cases := []struct {
		name string
		err  error
	}{
		{"plain", errors.New("boom")},
		{"empty revert", &rpc.ResponseError{Code: 3, Message: "execution reverted"}},
		{"bubbled Error(string)", &rpc.ResponseError{Code: 3, Message: "execution reverted: Invalid signer", Data: jsontext.Value(`"0x08c379a00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000e496e76616c6964207369676e6572000000000000000000000000000000000000"`)}},
		{"short data", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x2018"`)}},
		{"not a string", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`{"a":1}`)}},
		{"bad hex", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xzz"`)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.err, MapRevertError(tc.err))
		})
	}
	require.NoError(t, MapRevertError(nil))
}

func TestConstantsReturnCopies(t *testing.T) {
	registryAddressCopy := RegistryAddress()
	*registryAddressCopy = types.Address{}
	require.NotEqual(t, registryAddressCopy.String(), RegistryAddress().String())
	validSignerMagicCopy := ValidSignerMagic()
	validSignerMagicCopy[0] ^= 0xff
	require.NotEqual(t, validSignerMagicCopy, ValidSignerMagic())
}
