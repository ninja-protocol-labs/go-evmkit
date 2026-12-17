package erc4337

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc7821"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestAccountSelectors(t *testing.T) {
	cases := []struct {
		name string
		got  [4]byte
		want string
	}{
		{"execute", accountExecuteFn.Selector(), "0xb61d27f6"},
		{"executeBatch", accountExecuteBatchFn.Selector(), "0x34fcd5be"},
		{"ExecuteError", errExecuteError.Selector(), "0x5a154675"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got[:]))
		})
	}
}

func TestEncodeAccountExecute(t *testing.T) {
	data, err := EncodeAccountExecute(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), big.NewInt(1), []byte{0xab, 0xcd})
	require.NoError(t, err)
	require.Equal(t, "0xb61d27f60000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000002abcd000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	defaults, err := EncodeAccountExecute(types.ZeroAddress(), nil, nil)
	require.NoError(t, err)
	explicit, err := EncodeAccountExecute(types.ZeroAddress(), new(big.Int), []byte{})
	require.NoError(t, err)
	require.Equal(t, explicit, defaults)

	account := types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")
	self, err := EncodeAccountExecute(account, big.NewInt(1), nil)
	require.NoError(t, err)
	require.NotEqual(t, explicit, self)

	maxValue := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	_, err = EncodeAccountExecute(account, maxValue, nil)
	require.NoError(t, err)

	for _, tc := range []struct {
		name   string
		target *types.Address
		value  *big.Int
		want   string
	}{
		{"nil target with value", nil, big.NewInt(1), "erc4337: encodeAccountExecute: invalid request: target is nil"},
		{"nil target without value", nil, nil, "erc4337: encodeAccountExecute: invalid request: target is nil"},
		{"negative value", account, big.NewInt(-1), "erc4337: encodeAccountExecute: invalid request: value is out of uint256 range"},
		{"value over uint256", account, new(big.Int).Lsh(big.NewInt(1), 256), "erc4337: encodeAccountExecute: invalid request: value is out of uint256 range"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := EncodeAccountExecute(tc.target, tc.value, nil)
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
			require.Nil(t, data)
		})
	}
}

func TestEncodeAccountExecuteBatch(t *testing.T) {
	data, err := EncodeAccountExecuteBatch([]erc7821.Call{
		*erc7821.NewCall(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), big.NewInt(1), []byte{0xab, 0xcd}),
		*erc7821.NewCall(types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"), nil, nil),
	})
	require.NoError(t, err)
	require.Equal(t, "0x34fcd5be00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000e00000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000002abcd0000000000000000000000000000000000000000000000000000000000000000000000000000000000002222222222222222222222222222222222222222000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(data))

	empty, err := EncodeAccountExecuteBatch(nil)
	require.NoError(t, err)
	require.Equal(t, "0x34fcd5be00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(empty))

	account := types.MustNewAddressFromHex("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")
	for _, tc := range []struct {
		name  string
		calls []erc7821.Call
		want  string
	}{
		{"nil to with value", []erc7821.Call{*erc7821.NewCall(nil, big.NewInt(1), nil)}, "erc4337: encodeAccountExecuteBatch: calls[0]: invalid request: to is nil"},
		{"nil to in second call", []erc7821.Call{*erc7821.NewCall(account, big.NewInt(1), nil), *erc7821.NewCall(nil, nil, []byte{0x01})}, "erc4337: encodeAccountExecuteBatch: calls[1]: invalid request: to is nil"},
		{"negative value", []erc7821.Call{*erc7821.NewCall(account, big.NewInt(-1), nil)}, "erc4337: encodeAccountExecuteBatch: calls[0]: invalid request: value is out of uint256 range"},
		{"value over uint256", []erc7821.Call{*erc7821.NewCall(account, nil, nil), *erc7821.NewCall(account, new(big.Int).Lsh(big.NewInt(1), 256), nil)}, "erc4337: encodeAccountExecuteBatch: calls[1]: invalid request: value is out of uint256 range"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := EncodeAccountExecuteBatch(tc.calls)
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
			require.Nil(t, data)
		})
	}

	zero, err := EncodeAccountExecuteBatch([]erc7821.Call{*erc7821.NewCall(types.ZeroAddress(), big.NewInt(1), nil)})
	require.NoError(t, err)
	self, err := EncodeAccountExecuteBatch([]erc7821.Call{*erc7821.NewCall(account, big.NewInt(1), nil)})
	require.NoError(t, err)
	require.NotEqual(t, zero, self)
}

func TestDecodeExecuteError(t *testing.T) {
	data, err := encoding.Hex.Decode("0x5a15467500000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000000408c379a000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	index, reason, ok := DecodeExecuteError(data)
	require.True(t, ok)
	require.Zero(t, index.Cmp(big.NewInt(1)))
	require.Equal(t, []byte{0x08, 0xc3, 0x79, 0xa0}, reason)

	for _, bad := range [][]byte{nil, data[:4], data[:40], {0xde, 0xad, 0xbe, 0xef}} {
		index, reason, ok := DecodeExecuteError(bad)
		require.False(t, ok)
		require.Nil(t, index)
		require.Nil(t, reason)
	}
}
