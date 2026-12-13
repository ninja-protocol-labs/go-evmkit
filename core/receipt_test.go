package core

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseReceiptStatus(t *testing.T) {
	cases := []struct {
		status  any
		want    bool
		wantErr string
	}{
		{"0x1", true, ""},
		{"0x0", false, ""},
		{"0x01", true, ""},
		{"0x00", false, ""},
		{"0x2", false, "core: receipt: status 0x2 is neither 0x0 nor 0x1"},
		{"0xff", false, "core: receipt: status 0xff is neither 0x0 nor 0x1"},
		{"0x100", false, "core: receipt: status 0x100 is neither 0x0 nor 0x1"},
		{"0xffffffffffffffff", false, "core: receipt: status 0xffffffffffffffff is neither 0x0 nor 0x1"},
		{"0x10000000000000001", false, "core: receipt: status: "},
		{"", false, "core: receipt: status: "},
		{"1", true, ""},
		{"0xg", false, "core: receipt: status: "},
		{1, false, "core: receipt: missing status"},
		{nil, false, "core: receipt: missing status"},
	}
	for _, c := range cases {
		raw := map[string]any{
			"transactionHash": Keccak256([]byte("tx")).String(),
			"blockHash":       Keccak256([]byte("block")).String(),
			"blockNumber":     "0x10",
			"gasUsed":         "0x5208",
			"logs":            []any{},
		}
		if c.status != nil {
			raw["status"] = c.status
		}

		receipt, err := ParseReceipt(raw)
		if c.wantErr == "" {
			require.NoError(t, err, c.status)
			require.Equal(t, c.want, receipt.Status, c.status)
			continue
		}
		require.Nil(t, receipt, c.status)
		require.ErrorContains(t, err, c.wantErr, c.status)
	}
}

func TestParseReceiptEffectiveGasPrice(t *testing.T) {
	cases := []struct {
		price   any
		want    string
		wantErr string
	}{
		{"0x5b8d80", "6000000", ""},
		{"0x0", "0", ""},
		{"0xffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff", "115792089237316195423570985008687907853269984665640564039457584007913129639935", ""},
		{nil, "", ""},
		{"0xg", "", "core: receipt: effectiveGasPrice: "},
		{"", "", "core: receipt: effectiveGasPrice: "},
		{1, "", "core: receipt: effectiveGasPrice: unexpected type int"},
	}
	for _, c := range cases {
		raw := map[string]any{
			"transactionHash": Keccak256([]byte("tx")).String(),
			"blockHash":       Keccak256([]byte("block")).String(),
			"blockNumber":     "0x10",
			"status":          "0x1",
			"gasUsed":         "0x5208",
			"logs":            []any{},
		}
		if c.price != nil {
			raw["effectiveGasPrice"] = c.price
		}

		receipt, err := ParseReceipt(raw)
		if c.wantErr != "" {
			require.Nil(t, receipt, c.price)
			require.ErrorContains(t, err, c.wantErr, c.price)
			continue
		}
		require.NoError(t, err, c.price)
		if c.want == "" {
			require.Nil(t, receipt.EffectiveGasPrice, c.price)
			continue
		}
		require.Equal(t, c.want, receipt.EffectiveGasPrice.String(), c.price)
	}
}
