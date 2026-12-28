package erc6538

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestRegistryEntryGoldens(t *testing.T) {
	registry := types.MustNewAddressFromHex("0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538")
	domain := NewDomain(big.NewInt(11155111), registry)
	separator, err := eip712.DomainSeparator(domain)
	require.NoError(t, err)
	require.Equal(t, "0x95d530ac2fd1da91a8a07bcf7ff9030d4346342e30b5090de4453e4c771991c1", separator.String())
	require.Equal(t, RegistryEntryTypehash().String(), registryEntryTypes.TypeHash(registryEntryType).String())

	meta, err := encoding.Hex.Decode("0x033404e82cd2a92321d51e13064ec13a0fb0192a9fdaaca1cfb47b37bd27ec13970390ad5eca026c05ab5cf4d620a2ac65241b11df004ddca360e954db1b26e3846e")
	require.NoError(t, err)
	entry := NewRegistryEntry(big.NewInt(1), meta, big.NewInt(7))
	digest, err := entry.Hash(domain)
	require.NoError(t, err)
	require.Equal(t, "0x1266ab37846decc7ac5cf4ba00027447154a21c9313675f48dedc3a47a3859e8", digest.String())

	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x6538))
	require.NoError(t, err)
	require.True(t, core.PubkeyToAddress(key.PublicKey()).Equal(types.MustNewAddressFromHex("0xBC9512A5181070fDBE794Eb261622463c1414C1F")))
	nilSig, err := entry.Sign(domain, nil)
	require.ErrorIs(t, err, core.ErrSignerUnset)
	require.Nil(t, nilSig)
	sig, err := entry.Sign(domain, key)
	require.NoError(t, err)
	require.Equal(t, "0x03f6b6047794d4cd45f0a9525509d5f195949d298cbb0b9ab2410ce2a99ebba76c502aad238b8f6eba088f4d8982f5557ced553fc18fadb2aa426f58a2ea555d1b", encoding.Hex.EncodePrefixed(sig.LegacyBytes()))

	empty, err := NewRegistryEntry(big.NewInt(1), nil, big.NewInt(7)).Hash(domain)
	require.NoError(t, err)
	same, err := NewRegistryEntry(big.NewInt(1), []byte{}, big.NewInt(7)).Hash(domain)
	require.NoError(t, err)
	require.True(t, empty.Equal(same))
	require.False(t, empty.Equal(digest))
}

func TestRegistryEntryRejects(t *testing.T) {
	domain := NewDomain(big.NewInt(11155111), types.MustNewAddressFromHex("0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538"))
	tests := []struct {
		name  string
		entry *RegistryEntry
	}{
		{"nil", nil},
		{"nil scheme", NewRegistryEntry(nil, nil, big.NewInt(0))},
		{"negative scheme", NewRegistryEntry(big.NewInt(-1), nil, big.NewInt(0))},
		{"scheme above uint256", NewRegistryEntry(new(big.Int).Lsh(big.NewInt(1), 256), nil, big.NewInt(0))},
		{"nil nonce", NewRegistryEntry(big.NewInt(1), nil, nil)},
		{"negative nonce", NewRegistryEntry(big.NewInt(1), nil, big.NewInt(-1))},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.entry.Validate(), bind.ErrInvalidRequest)
			_, err := tc.entry.Hash(domain)
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
		})
	}
}

func TestRequestsValidate(t *testing.T) {
	registry := types.MustNewAddressFromHex("0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538")
	registrant := types.MustNewAddressFromHex("0xBC9512A5181070fDBE794Eb261622463c1414C1F")
	huge := new(big.Int).Lsh(big.NewInt(1), 256)

	tests := []struct {
		name string
		req  interface{ Validate() error }
	}{
		{"contract nil request", (*ContractRequest)(nil)},
		{"contract nil contract", NewContractRequest(nil)},
		{"nonceOf nil request", (*NonceOfRequest)(nil)},
		{"nonceOf nil contract", NewNonceOfRequest(nil, registrant)},
		{"nonceOf nil registrant", NewNonceOfRequest(registry, nil)},
		{"metaOf nil request", (*StealthMetaAddressOfRequest)(nil)},
		{"metaOf nil contract", NewStealthMetaAddressOfRequest(nil, registrant, big.NewInt(1))},
		{"metaOf nil registrant", NewStealthMetaAddressOfRequest(registry, nil, big.NewInt(1))},
		{"metaOf huge scheme", NewStealthMetaAddressOfRequest(registry, registrant, huge)},
		{"registerKeys nil request", (*RegisterKeysRequest)(nil)},
		{"registerKeys nil contract", NewRegisterKeysRequest(nil, big.NewInt(1), nil)},
		{"registerKeys nil scheme", NewRegisterKeysRequest(registry, nil, nil)},
		{"onBehalf nil request", (*RegisterKeysOnBehalfRequest)(nil)},
		{"onBehalf nil contract", NewRegisterKeysOnBehalfRequest(nil, registrant, big.NewInt(1), []byte{1}, nil)},
		{"onBehalf nil registrant", NewRegisterKeysOnBehalfRequest(registry, nil, big.NewInt(1), []byte{1}, nil)},
		{"onBehalf negative scheme", NewRegisterKeysOnBehalfRequest(registry, registrant, big.NewInt(-1), []byte{1}, nil)},
		{"onBehalf empty signature", NewRegisterKeysOnBehalfRequest(registry, registrant, big.NewInt(1), nil, nil)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.req.Validate(), bind.ErrInvalidRequest)
		})
	}

	require.NoError(t, NewContractRequest(registry).Validate())
	require.NoError(t, NewNonceOfRequest(registry, registrant).Validate())
	require.NoError(t, NewStealthMetaAddressOfRequest(registry, registrant, big.NewInt(0)).Validate())
	require.NoError(t, NewRegisterKeysRequest(registry, big.NewInt(1), nil).Validate())
	require.NoError(t, NewRegisterKeysOnBehalfRequest(registry, registrant, big.NewInt(1), []byte{1}, nil).Validate())
}
