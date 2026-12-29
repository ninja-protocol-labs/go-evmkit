package morpho

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestVaultV2RequestsValidate(t *testing.T) {
	vault := types.MustNewAddressFromHex("0xBEEF01735c132Ada46AA9aA4c54623cAA92A64CB")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	id := types.MustNewHashFromHex("0x00000000000000000000000000000000000000000000000000000000000000ff")
	one := big.NewInt(1)
	tooBig := new(big.Int).Lsh(one, 256)
	zero := types.NewAddressFromBytes(nil)

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"ok", NewVaultV2Request(vault).Validate(), ""},
		{"nil request", (*VaultV2Request)(nil).Validate(), "invalid request: request is nil"},
		{"nil contract", NewVaultV2Request(nil).Validate(), "invalid request: contract is nil"},
		{"account ok", NewVaultV2AccountRequest(vault, user).Validate(), ""},
		{"zero account", NewVaultV2AccountRequest(vault, zero).Validate(), ""},
		{"nil account", NewVaultV2AccountRequest(vault, nil).Validate(), "invalid request: account is nil"},
		{"id ok", NewVaultV2IDRequest(vault, id).Validate(), ""},
		{"nil id", NewVaultV2IDRequest(vault, nil).Validate(), "invalid request: id is nil"},
		{"index ok", NewVaultV2IndexRequest(vault, one).Validate(), ""},
		{"nil index", NewVaultV2IndexRequest(vault, nil).Validate(), "invalid request: index <nil> is nil or not a uint256"},
		{"wide index", NewVaultV2IndexRequest(vault, tooBig).Validate(), "invalid request: index 115792089237316195423570985008687907853269984665640564039457584007913129639936 is nil or not a uint256"},
		{"adapter ok", NewVaultV2AdapterRequest(vault, user).Validate(), ""},
		{"nil adapter", NewVaultV2AdapterRequest(vault, nil).Validate(), "invalid request: adapter is nil"},
		{"selector ok", NewVaultV2SelectorRequest(vault, abi.Selector{0x01}).Validate(), ""},
		{"selector nil contract", NewVaultV2SelectorRequest(nil, abi.Selector{}).Validate(), "invalid request: contract is nil"},
		{"data ok", NewVaultV2DataRequest(vault, nil).Validate(), ""},
		{"isVaultV2 ok", NewIsVaultV2Request(vault, user).Validate(), ""},
		{"isVaultV2 nil account", NewIsVaultV2Request(vault, nil).Validate(), "invalid request: account is nil"},
		{"forceDeallocate ok", NewForceDeallocateRequest(vault, user, nil, one, user).Validate(), ""},
		{"forceDeallocate nil", (*ForceDeallocateRequest)(nil).Validate(), "invalid request: request is nil"},
		{"forceDeallocate nil contract", NewForceDeallocateRequest(nil, user, nil, one, user).Validate(), "invalid request: contract is nil"},
		{"forceDeallocate nil adapter", NewForceDeallocateRequest(vault, nil, nil, one, user).Validate(), "invalid request: adapter is nil"},
		{"forceDeallocate nil assets", NewForceDeallocateRequest(vault, user, nil, nil, user).Validate(), "invalid request: assets <nil> is nil or not a uint256"},
		{"forceDeallocate negative assets", NewForceDeallocateRequest(vault, user, nil, big.NewInt(-1), user).Validate(), "invalid request: assets -1 is nil or not a uint256"},
		{"forceDeallocate nil onBehalf", NewForceDeallocateRequest(vault, user, nil, one, nil).Validate(), "invalid request: onBehalf is nil or the zero address"},
		{"forceDeallocate zero onBehalf", NewForceDeallocateRequest(vault, user, nil, one, zero).Validate(), "invalid request: onBehalf is nil or the zero address"},
		{"multicall ok", NewVaultV2MulticallRequest(vault, [][]byte{{0x01, 0x02, 0x03, 0x04}}).Validate(), ""},
		{"multicall nil", (*VaultV2MulticallRequest)(nil).Validate(), "invalid request: request is nil"},
		{"multicall nil contract", NewVaultV2MulticallRequest(nil, [][]byte{{0x01, 0x02, 0x03, 0x04}}).Validate(), "invalid request: contract is nil"},
		{"multicall empty", NewVaultV2MulticallRequest(vault, nil).Validate(), "invalid request: calls is empty"},
		{"multicall short call", NewVaultV2MulticallRequest(vault, [][]byte{{0x01, 0x02, 0x03, 0x04}, {0x01}}).Validate(), "invalid request: calls[1] is 1 bytes, shorter than a selector"},
	} {
		if tc.want == "" {
			require.NoError(t, tc.err, tc.name)
			continue
		}
		require.ErrorIs(t, tc.err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, tc.err, tc.want, tc.name)
	}
}
