package erc6538

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5564"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractSepoliaRegistryLogs(t *testing.T) {
	registry := types.MustNewAddressFromHex("0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538")
	registrant := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	setData, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000420257a81fde829a32865338c4c4cd20fae1a415c971c65debe02dbf830ef832cf19022f27ba9134aa029232a70cfccdf8e62adc2c845085ed2b59abdde9ff13e38531000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	nonceData, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)

	logs := []core.Log{
		{Address: registry, Topics: []types.Hash{
			*types.MustNewHashFromHex("0x4e739a47dfa4fd3cfa92f8fe760cebe125565927e5c422cb28e7aa388a067af9"),
			*types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"),
			*types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001"),
		}, Data: setData},
		{Address: registry, Topics: []types.Hash{
			*types.MustNewHashFromHex("0xa82a649bbd060c9099cd7b7326e2b0dc9e9af0836480e0f849dc9eaa79710b3b"),
			*types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"),
		}, Data: nonceData},
	}

	sets, err := ExtractStealthMetaAddressSets(logs)
	require.NoError(t, err)
	require.Len(t, sets, 1)
	require.True(t, sets[0].Contract.Equal(registry))
	require.True(t, sets[0].Registrant.Equal(registrant))
	require.Zero(t, sets[0].SchemeID.Cmp(big.NewInt(erc5564.SchemeIDSECP256k1)))
	meta, err := erc5564.NewMetaAddressFromBytes(sets[0].StealthMetaAddress)
	require.NoError(t, err)
	require.Equal(t, "0257a81fde829a32865338c4c4cd20fae1a415c971c65debe02dbf830ef832cf19", meta.Spending.String())
	require.Equal(t, "022f27ba9134aa029232a70cfccdf8e62adc2c845085ed2b59abdde9ff13e38531", meta.Viewing.String())

	nonces, err := ExtractNoncesIncremented(logs)
	require.NoError(t, err)
	require.Len(t, nonces, 1)
	require.True(t, nonces[0].Contract.Equal(registry))
	require.True(t, nonces[0].Registrant.Equal(registrant))
	require.Zero(t, nonces[0].NewNonce.Cmp(big.NewInt(1)))
}

func TestExtractSkipsOrRejectsMalformedLogs(t *testing.T) {
	registry := types.MustNewAddressFromHex("0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538")
	set := types.MustNewHashFromHex("0x4e739a47dfa4fd3cfa92f8fe760cebe125565927e5c422cb28e7aa388a067af9")
	incremented := types.MustNewHashFromHex("0xa82a649bbd060c9099cd7b7326e2b0dc9e9af0836480e0f849dc9eaa79710b3b")
	word := types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001")
	dirty := types.MustNewHashFromHex("0xff00000000000000000000000000000000000000000000000000000000000001")

	sets, err := ExtractStealthMetaAddressSets([]core.Log{{Address: registry}, {Address: registry, Topics: []types.Hash{{}}}, {Address: registry, Topics: []types.Hash{*set, *word}, Data: make([]byte, 64)}, {Address: registry, Topics: []types.Hash{*incremented, *word}, Data: make([]byte, 32)}})
	require.NoError(t, err)
	require.Empty(t, sets)
	nonces, err := ExtractNoncesIncremented([]core.Log{{Address: registry, Topics: []types.Hash{*incremented, *word, *word}, Data: make([]byte, 32)}, {Address: registry, Topics: []types.Hash{*set, *word, *word}, Data: make([]byte, 64)}})
	require.NoError(t, err)
	require.Empty(t, nonces)

	_, err = ExtractStealthMetaAddressSets([]core.Log{{Address: registry, Topics: []types.Hash{*set, *word, *word}, Data: make([]byte, 31)}})
	require.ErrorContains(t, err, "erc6538: extractStealthMetaAddressSets: logs[0]")
	_, err = ExtractStealthMetaAddressSets([]core.Log{{Address: registry, Topics: []types.Hash{*set, *dirty, *word}, Data: make([]byte, 64)}})
	require.ErrorContains(t, err, "erc6538: extractStealthMetaAddressSets: logs[0]")
	_, err = ExtractNoncesIncremented([]core.Log{{Address: registry, Topics: []types.Hash{*incremented, *word}, Data: make([]byte, 31)}})
	require.ErrorContains(t, err, "erc6538: extractNoncesIncremented: logs[0]")
}
