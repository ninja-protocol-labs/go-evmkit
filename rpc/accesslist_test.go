package rpc

import (
	"encoding/json/v2"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestAccessListResultDecodesNodeAnswer(t *testing.T) {
	raw := `{"accessList":[{"address":"0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48","storageKeys":["0x0000000000000000000000000000000000000000000000000000000000000001","0x10d6a54a4754c8869d6886b5f5d7fbfa5b4522237ea5c60d11bc4e7a1ff9390b"]},{"address":"0x43506849d7c04f9138d1a2050bbf3a0c054402dd","storageKeys":[]}],"gasUsed":"0x6a2c"}`
	var r AccessListResult
	require.NoError(t, json.Unmarshal([]byte(raw), &r))
	require.Equal(t, uint64(0x6a2c), r.GasUsed)
	require.Empty(t, r.Error)
	require.Len(t, r.AccessList, 2)
	require.True(t, r.AccessList[0].Address.Equal(types.MustNewAddressFromHex("0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48")))
	require.Len(t, r.AccessList[0].StorageKeys, 2)
	require.True(t, r.AccessList[0].StorageKeys[1].Equal(types.MustNewHashFromHex("0x10d6a54a4754c8869d6886b5f5d7fbfa5b4522237ea5c60d11bc4e7a1ff9390b")))
	require.Empty(t, r.AccessList[1].StorageKeys)
	require.JSONEq(t, raw, string(r.Raw))

	encoded, err := json.Marshal(r.AccessList)
	require.NoError(t, err)
	require.JSONEq(t, `[{"address":"0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48","storageKeys":["0x0000000000000000000000000000000000000000000000000000000000000001","0x10d6a54a4754c8869d6886b5f5d7fbfa5b4522237ea5c60d11bc4e7a1ff9390b"]},{"address":"0x43506849D7C04F9138D1A2050bbF3A0c054402dd","storageKeys":[]}]`, string(encoded))

	var reverted AccessListResult
	require.NoError(t, json.Unmarshal([]byte(`{"accessList":[],"gasUsed":"0x5d1c","error":"execution reverted"}`), &reverted))
	require.Equal(t, "execution reverted", reverted.Error)
	require.Nil(t, reverted.AccessList)
	require.Equal(t, uint64(0x5d1c), reverted.GasUsed)
}

func TestAccessListResultRejectsMalformed(t *testing.T) {
	base := `{"accessList":[{"address":"0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48","storageKeys":["0x0000000000000000000000000000000000000000000000000000000000000001"]}],"gasUsed":"0x6a2c"}`
	for _, tc := range []struct {
		name    string
		raw     string
		wantErr string
	}{
		{"missing accessList", `{"gasUsed":"0x1"}`, "rpc: accessList: missing accessList"},
		{"null accessList", `{"accessList":null,"gasUsed":"0x1"}`, "rpc: accessList: missing accessList"},
		{"missing gasUsed", strings.Replace(base, `,"gasUsed":"0x6a2c"`, ``, 1), "rpc: accessList: missing gasUsed"},
		{"bad gasUsed", strings.Replace(base, `"0x6a2c"`, `"0xzz"`, 1), "rpc: accessList: gasUsed: "},
		{"missing address", `{"accessList":[{"storageKeys":[]}],"gasUsed":"0x1"}`, "rpc: accessList: core: accessList[0]: missing address"},
		{"bad address", strings.Replace(base, `"0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48"`, `"0x12"`, 1), "rpc: accessList: core: accessList[0]: address: "},
		{"bad storage key", strings.Replace(base, `["0x0000000000000000000000000000000000000000000000000000000000000001"]`, `["0x01"]`, 1), "rpc: accessList: core: accessList[0].storageKeys[0]: "},
		{"list not an array", `{"accessList":{},"gasUsed":"0x1"}`, "rpc: accessList: core: accessList: "},
	} {
		var r AccessListResult
		require.ErrorContains(t, json.Unmarshal([]byte(tc.raw), &r), tc.wantErr, tc.name)
		require.Nil(t, r.Raw, tc.name)
	}
}
