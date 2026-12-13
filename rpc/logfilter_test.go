package rpc

import (
	"encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestLogFilterEncodesRangeAddressesAndTopics(t *testing.T) {
	token := types.MustNewAddressFromHex("0x7b006e83ce1675d5859dc11130a406a6aafdeb72")
	other := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	transfer := types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")
	approval := types.MustNewHashFromHex("0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925")
	to := types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52")

	data, err := json.Marshal(NewLogFilter().
		WithFromBlock("0x10").
		WithToBlock(BlockTagLatest).
		WithAddresses(token, other).
		WithTopic(0, transfer, approval).
		WithTopic(2, to))
	require.NoError(t, err)
	require.JSONEq(t, `{"fromBlock":"0x10","toBlock":"latest","address":["0x7b006e83ce1675d5859dc11130A406A6AAFDeb72","0x4200000000000000000000000000000000000006"],"topics":[["0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef","0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925"],null,["0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"]]}`, string(data))
}

func TestLogFilterEncodesBlockHashAndDefaults(t *testing.T) {
	hash := types.MustNewHashFromHex("0x33ce172ab4befc78b1b996a16f31e9d37f8fb8d4734c0727c73c7eb3493cfceb")
	data, err := json.Marshal(NewLogFilter().WithBlockHash(hash))
	require.NoError(t, err)
	require.JSONEq(t, `{"blockHash":"0x33ce172ab4befc78b1b996a16f31e9d37f8fb8d4734c0727c73c7eb3493cfceb"}`, string(data))

	data, err = json.Marshal(NewLogFilter())
	require.NoError(t, err)
	require.JSONEq(t, `{}`, string(data))

	data, err = json.Marshal(NewLogFilter().WithTopic(1).WithTopic(3))
	require.NoError(t, err)
	require.JSONEq(t, `{}`, string(data))

	transfer := types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")
	data, err = json.Marshal(NewLogFilter().WithTopic(0, transfer).WithTopic(0))
	require.NoError(t, err)
	require.JSONEq(t, `{}`, string(data))
}

func TestLogFilterRejectsInvalid(t *testing.T) {
	hash := types.MustNewHashFromHex("0x33ce172ab4befc78b1b996a16f31e9d37f8fb8d4734c0727c73c7eb3493cfceb")
	for _, tc := range []struct {
		name    string
		filter  *LogFilter
		wantErr string
	}{
		{"nil filter", nil, "invalid log filter: filter is nil"},
		{"nil address", NewLogFilter().WithAddresses(nil), "invalid log filter: address or hash is nil"},
		{"nil block hash", NewLogFilter().WithBlockHash(nil), "invalid log filter: address or hash is nil"},
		{"nil topic", NewLogFilter().WithTopic(0, nil), "invalid log filter: address or hash is nil"},
		{"negative position", NewLogFilter().WithTopic(-1, hash), "invalid log filter: topic position outside 0-3"},
		{"fifth position", NewLogFilter().WithTopic(4, hash), "invalid log filter: topic position outside 0-3"},
		{"bad fromBlock", NewLogFilter().WithFromBlock("block 7"), `invalid log filter: fromBlock "block 7" is neither a block tag nor a hex number`},
		{"decimal toBlock", NewLogFilter().WithToBlock("16"), `invalid log filter: toBlock "16" is neither a block tag nor a hex number`},
		{"invalid UTF-8 toBlock", NewLogFilter().WithToBlock("\xea"), `invalid log filter: toBlock "\xea" is neither a block tag nor a hex number`},
		{"hash and from", NewLogFilter().WithBlockHash(hash).WithFromBlock("0x1"), "invalid log filter: blockHash cannot be combined with fromBlock or toBlock"},
		{"hash and to", NewLogFilter().WithToBlock(BlockTagLatest).WithBlockHash(hash), "invalid log filter: blockHash cannot be combined with fromBlock or toBlock"},
	} {
		err := tc.filter.Validate()
		require.ErrorIs(t, err, ErrInvalidLogFilter, tc.name)
		require.EqualError(t, err, tc.wantErr, tc.name)

		_, err = json.Marshal(ETHGetLogs("logs", tc.filter, nil).Params)
		if tc.filter != nil {
			require.ErrorIs(t, err, ErrInvalidLogFilter, tc.name)
		}
	}
}

func TestLogFilterCopiesInputs(t *testing.T) {
	hash := types.MustNewHashFromHex("0x33ce172ab4befc78b1b996a16f31e9d37f8fb8d4734c0727c73c7eb3493cfceb")
	token := types.MustNewAddressFromHex("0x7b006e83ce1675d5859dc11130a406a6aafdeb72")
	topic := types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")
	f := NewLogFilter().WithBlockHash(hash).WithAddresses(token).WithTopic(0, topic)
	hash.SetBytes([]byte{1})
	token.SetBytes([]byte{1})
	topic.SetBytes([]byte{1})

	data, err := json.Marshal(f)
	require.NoError(t, err)
	require.JSONEq(t, `{"blockHash":"0x33ce172ab4befc78b1b996a16f31e9d37f8fb8d4734c0727c73c7eb3493cfceb","address":["0x7b006e83ce1675d5859dc11130A406A6AAFDeb72"],"topics":[["0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"]]}`, string(data))
}
