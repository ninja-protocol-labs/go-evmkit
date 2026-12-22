package erc3770

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestDefaultRegistry(t *testing.T) {
	r := defaultRegistry
	require.Equal(t, 2941, r.Len())

	for name, id := range map[string]uint64{
		"eth":     1,
		"oeth":    10,
		"bnb":     56,
		"gno":     100,
		"base":    8453,
		"arb1":    42161,
		"basesep": 84532,
		"sep":     11155111,
		"TST":     18,
	} {
		got, err := ChainID(name)
		require.NoError(t, err, name)
		require.Equal(t, id, got, name)
		back, err := ShortName(id)
		require.NoError(t, err, name)
		require.Equal(t, name, back)
	}

	for _, name := range []string{"ETH", "Eth", "tst", "", " eth", "eth ", "ethereum"} {
		_, err := r.ChainID(name)
		require.ErrorIs(t, err, ErrUnknownShortName, name)
	}
	for _, id := range []uint64{0, 9223372036854775808, math.MaxUint64} {
		_, err := r.ShortName(id)
		require.ErrorIs(t, err, ErrUnknownChainID, id)
	}
	_, err := r.ChainID("ETH")
	require.EqualError(t, err, `unknown chain short name: "ETH"`)
	_, err = r.ShortName(0)
	require.EqualError(t, err, "unknown chain id: 0")
}

func TestParse(t *testing.T) {
	want := types.MustNewAddressFromHex("0xab5801a7d398351b8be11c439e05c5b3259aec9b")
	tests := []struct {
		in      string
		name    string
		chainID uint64
		out     string
	}{
		{"eth:0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B", "eth", 1, "eth:0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B"},
		{"base:0xab5801a7d398351b8be11c439e05c5b3259aec9b", "base", 8453, "base:0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B"},
		{"arb1:0xAB5801A7D398351B8BE11C439E05C5B3259AEC9B", "arb1", 42161, "arb1:0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B"},
		{"sep:0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B", "sep", 11155111, "sep:0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B"},
		{"TST:0xab5801a7d398351b8be11c439e05c5b3259aec9b", "TST", 18, "TST:0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B"},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			got, err := Parse(tc.in)
			require.NoError(t, err)
			require.Equal(t, tc.name, got.ShortName)
			require.Equal(t, tc.chainID, got.ChainID)
			require.True(t, want.Equal(got.Address))
			require.Equal(t, tc.out, got.String())
		})
	}

	zero, err := Parse("oeth:0x0000000000000000000000000000000000000000")
	require.NoError(t, err)
	require.True(t, zero.Address.IsZero())
	require.Equal(t, uint64(10), zero.ChainID)
}

func TestParseRejects(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []error
		msg  string
	}{
		{"no separator", "0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B", []error{ErrInvalidChainAddress}, `invalid chain-specific address: "0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B" has no ':' separator`},
		{"empty", "", []error{ErrInvalidChainAddress}, `invalid chain-specific address: "" has no ':' separator`},
		{"empty short name", ":0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B", []error{ErrInvalidChainAddress, ErrUnknownShortName}, `invalid chain-specific address: unknown chain short name: ""`},
		{"unknown short name", "ethereum:0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B", []error{ErrInvalidChainAddress, ErrUnknownShortName}, `invalid chain-specific address: unknown chain short name: "ethereum"`},
		{"wrong case short name", "ETH:0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B", []error{ErrInvalidChainAddress, ErrUnknownShortName}, `invalid chain-specific address: unknown chain short name: "ETH"`},
		{"space before name", " eth:0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B", []error{ErrInvalidChainAddress, ErrUnknownShortName}, `invalid chain-specific address: unknown chain short name: " eth"`},
		{"chain id instead of name", "1:0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B", []error{ErrInvalidChainAddress, ErrUnknownShortName}, `invalid chain-specific address: unknown chain short name: "1"`},
		{"caip-10", "eip155:1:0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B", []error{ErrInvalidChainAddress, ErrUnknownShortName}, `invalid chain-specific address: unknown chain short name: "eip155"`},
		{"wrong checksum", "eth:0xAB5801a7D398351b8bE11C439e05C5B3259aeC9B", []error{ErrInvalidChainAddress}, `invalid chain-specific address: address "0xAB5801a7D398351b8bE11C439e05C5B3259aeC9B" has a wrong EIP-55 checksum`},
		{"no 0x", "eth:Ab5801a7D398351b8bE11C439e05C5B3259aeC9B", []error{ErrInvalidChainAddress}, `invalid chain-specific address: address "Ab5801a7D398351b8bE11C439e05C5B3259aeC9B" is not 0x followed by 40 hex digits`},
		{"0X prefix", "eth:0XAb5801a7D398351b8bE11C439e05C5B3259aeC9B", []error{ErrInvalidChainAddress}, `invalid chain-specific address: address "0XAb5801a7D398351b8bE11C439e05C5B3259aeC9B" is not 0x followed by 40 hex digits`},
		{"39 digits", "eth:0xAb5801a7D398351b8bE11C439e05C5B3259aeC9", []error{ErrInvalidChainAddress}, `invalid chain-specific address: address "0xAb5801a7D398351b8bE11C439e05C5B3259aeC9" is not 0x followed by 40 hex digits`},
		{"41 digits", "eth:0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B0", []error{ErrInvalidChainAddress}, `invalid chain-specific address: address "0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B0" is not 0x followed by 40 hex digits`},
		{"trailing space", "eth:0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B ", []error{ErrInvalidChainAddress}, `invalid chain-specific address: address "0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B " is not 0x followed by 40 hex digits`},
		{"second separator", "eth::0xAb5801a7D398351b8bE11C439e05C5B3259aeC9", []error{ErrInvalidChainAddress}, `invalid chain-specific address: address ":0xAb5801a7D398351b8bE11C439e05C5B3259aeC9" is not 0x followed by 40 hex digits`},
		{"empty address", "eth:", []error{ErrInvalidChainAddress}, `invalid chain-specific address: address "" is not 0x followed by 40 hex digits`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Parse(tc.in)
			require.Nil(t, got)
			for _, want := range tc.want {
				require.ErrorIs(t, err, want)
			}
			require.EqualError(t, err, tc.msg)
		})
	}

	got, err := Parse("eth:0xZb5801a7D398351b8bE11C439e05C5B3259aeC9B")
	require.Nil(t, got)
	require.ErrorIs(t, err, ErrInvalidChainAddress)
	require.EqualError(t, err, `invalid chain-specific address: address "0xZb5801a7D398351b8bE11C439e05C5B3259aeC9B" is not 0x followed by 40 hex digits`)
}

func TestFormat(t *testing.T) {
	address := types.MustNewAddressFromHex("0x5aaeb6053f3e94c9b9a09f33669435e7ef1beaed")

	got, err := Format(8453, address)
	require.NoError(t, err)
	require.Equal(t, "base:0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed", got)
	got, err = Format(18, address)
	require.NoError(t, err)
	require.Equal(t, "TST:0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed", got)

	_, err = Format(0, address)
	require.ErrorIs(t, err, ErrUnknownChainID)
	require.EqualError(t, err, "unknown chain id: 0")
	_, err = Format(1, nil)
	require.ErrorIs(t, err, ErrInvalidChainAddress)
	require.EqualError(t, err, "invalid chain-specific address: address is nil")

	parsed, err := Parse("arb1:0x5AAEB6053F3E94C9B9A09F33669435E7EF1BEAED")
	require.NoError(t, err)
	require.Equal(t, NewChainAddress("arb1", 42161, address), parsed)
	require.Equal(t, "arb1:0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed", parsed.String())
}

func TestNewRegistry(t *testing.T) {
	address := types.MustNewAddressFromHex("0x5aaeb6053f3e94c9b9a09f33669435e7ef1beaed")

	r, err := NewRegistry(map[string]uint64{"local": 31337, "My_Chain-2": 2})
	require.NoError(t, err)
	require.Equal(t, 2, r.Len())
	got, err := r.Parse("local:0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed")
	require.NoError(t, err)
	require.Equal(t, NewChainAddress("local", 31337, address), got)
	text, err := r.Format(2, address)
	require.NoError(t, err)
	require.Equal(t, "My_Chain-2:0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed", text)
	_, err = r.Parse("eth:0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed")
	require.ErrorIs(t, err, ErrUnknownShortName)

	empty, err := NewRegistry(nil)
	require.NoError(t, err)
	require.Zero(t, empty.Len())
	_, err = empty.Format(1, address)
	require.ErrorIs(t, err, ErrUnknownChainID)

	tests := []struct {
		name   string
		chains map[string]uint64
		msg    string
	}{
		{"empty name", map[string]uint64{"": 1}, `invalid chain registry: short name "" must be letters, digits, '-' or '_'`},
		{"colon", map[string]uint64{"a:b": 1}, `invalid chain registry: short name "a:b" must be letters, digits, '-' or '_'`},
		{"space", map[string]uint64{"my chain": 1}, `invalid chain registry: short name "my chain" must be letters, digits, '-' or '_'`},
		{"dot", map[string]uint64{"a.b": 1}, `invalid chain registry: short name "a.b" must be letters, digits, '-' or '_'`},
		{"non-ascii", map[string]uint64{"éth": 1}, `invalid chain registry: short name "éth" must be letters, digits, '-' or '_'`},
		{"chain id 0", map[string]uint64{"zero": 0}, "invalid chain registry: zero has chain id 0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NewRegistry(tc.chains)
			require.Nil(t, got)
			require.ErrorIs(t, err, ErrInvalidRegistry)
			require.EqualError(t, err, tc.msg)
		})
	}

	_, err = NewRegistry(map[string]uint64{"one": 7, "two": 7})
	require.ErrorIs(t, err, ErrInvalidRegistry)
	require.ErrorContains(t, err, "invalid chain registry: chain id 7 is both ")
}
