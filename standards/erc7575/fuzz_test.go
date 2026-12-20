package erc7575

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzDecodersDoNotPanic$' -fuzztime=10s ./standards/erc7575
func FuzzDecodersDoNotPanic(f *testing.F) {
	f.Add([]byte{}, []byte{})
	f.Add(make([]byte, 32), make([]byte, 32))
	f.Add(append(make([]byte, 12), make([]byte, 20)...), []byte{0x01})

	topic0, ok := vaultUpdateEvent.Topic0()
	if !ok {
		f.Fatal("VaultUpdate has no topic0")
	}

	f.Fuzz(func(t *testing.T, data, topic []byte) {
		share, err := DecodeShare(data)
		if err != nil {
			require.Nil(t, share)
		}
		vault, err := DecodeVault(data)
		if err != nil {
			require.Nil(t, vault)
		}

		updates, err := ExtractVaultUpdates([]core.Log{{
			Address: types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"),
			Topics:  []types.Hash{*types.NewHashFromBytes(topic0[:]), *types.NewHashFromBytes(topic)},
			Data:    data,
		}})
		if err != nil {
			require.Nil(t, updates)
		} else {
			require.LessOrEqual(t, len(updates), 1)
		}
	})
}
