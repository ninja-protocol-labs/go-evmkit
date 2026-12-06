package erc4361

import (
	"bytes"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzParseRoundTrip$' -fuzztime=10s ./standards/erc4361
func FuzzParseRoundTrip(f *testing.F) {
	f.Add("example.com wants you to sign in with your Ethereum account:\n0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2\n\nI accept\n\nURI: https://example.com/login\nVersion: 1\nChain ID: 1\nNonce: 32891756\nIssued At: 2021-09-30T16:25:24Z\nResources:\n- ipfs://x")
	f.Add("https://[::1]:8080 wants you to sign in with your Ethereum account:\n0xc02aaa39b223fe8d0a0e5c4f27ead9083c756cc2\n\n\n\nURI: uri:\nVersion: 1\nChain ID: 8453\nNonce: 12345678\nIssued At: 2021-09-30T16:25:24.5+09:00\nExpiration Time: 2100-01-01T00:00:00Z\nNot Before: 2021-01-01T00:00:00Z\nRequest ID: \nResources:")
	f.Add("")
	f.Add("\n\n\n")

	f.Fuzz(func(t *testing.T, text string) {
		m, err := Parse(text)
		if err != nil {
			require.ErrorIs(t, err, ErrInvalidMessage)
			require.Nil(t, m)
			return
		}
		require.NoError(t, m.Validate())
		again, err := Parse(m.String())
		require.NoError(t, err)
		require.Equal(t, m, again)
		require.Equal(t, m.String(), again.String())
	})
}

// go test -run '^$' -fuzz '^FuzzBuiltMessagesParseBack$' -fuzztime=10s ./standards/erc4361
func FuzzBuiltMessagesParseBack(f *testing.F) {
	f.Add("example.com", "https://example.com", "I accept", "req-1", "ipfs://x", uint64(1), int64(1633019124), "https")
	f.Add("[2001:db8::7]:443", "uri:", "", "", "uri://@", uint64(8453), int64(0), "")
	f.Add("user:pass@host", "a+b.c-d:/p?q#f", ":/?#[]@!$&'()*+,;= ~", "%41", "x:", ^uint64(0), int64(-62135596800), "git+ssh")

	f.Fuzz(func(t *testing.T, domain, uri, statement, requestID, resource string, chainID uint64, unix int64, scheme string) {
		address := types.MustNewAddressFromHex("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2")
		m := NewMessage(domain, address, uri, chainID, "abcdEFGH1234", time.Unix(unix, 0)).
			WithScheme(scheme).
			WithStatement(statement).
			WithRequestID(requestID).
			WithResources(resource)
		if err := m.Validate(); err != nil {
			require.ErrorIs(t, err, ErrInvalidMessage)
			return
		}
		parsed, err := Parse(m.String())
		require.NoError(t, err)
		require.Equal(t, m, parsed)
	})
}

// go test -run '^$' -fuzz '^FuzzVerifyEOARejectsEveryTextChange$' -fuzztime=10s ./standards/erc4361
func FuzzVerifyEOARejectsEveryTextChange(f *testing.F) {
	f.Add(uint16(0), byte('X'))
	f.Add(uint16(70), byte('a'))
	f.Add(uint16(200), byte('\n'))
	f.Add(uint16(65535), byte(0))

	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(f, err)
	m := NewMessage("app.example", core.PubkeyToAddress(key.PublicKey()), "https://app.example/login", 1, "abcdEFGH1234", time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)).
		WithStatement("Sign in").
		WithResources("https://app.example/terms")
	sig, err := m.Sign(key)
	require.NoError(f, err)
	text := m.String()

	f.Fuzz(func(t *testing.T, at uint16, b byte) {
		i := int(at) % len(text)
		if text[i] == b {
			return
		}
		tampered := text[:i] + string([]byte{b}) + text[i+1:]
		verified, err := VerifyEOA(tampered, sig.LegacyBytes(), nil)
		require.Error(t, err)
		require.Nil(t, verified)
		if !errors.Is(err, ErrInvalidMessage) {
			require.ErrorIs(t, err, ErrInvalidSignature)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzVerifyEOAArbitrarySignature$' -fuzztime=10s ./standards/erc4361
func FuzzVerifyEOAArbitrarySignature(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 65))
	f.Add(append(make([]byte, 64), 27))
	f.Add(append(bytes.Repeat([]byte{0xff}, 64), 28))

	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(f, err)
	m := NewMessage("app.example", core.PubkeyToAddress(key.PublicKey()), "https://app.example", 1, "abcdEFGH1234", time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC))
	sig, err := m.Sign(key)
	require.NoError(f, err)
	f.Add(sig.LegacyBytes())
	text := m.String()

	f.Fuzz(func(t *testing.T, signature []byte) {
		verified, err := VerifyEOA(text, signature, nil)
		if err == nil {
			require.Equal(t, sig.LegacyBytes()[:64], signature[:64], "only the genuine low-s signature may verify")
			require.Equal(t, m, verified)
			return
		}
		require.ErrorIs(t, err, ErrInvalidSignature)
		require.Nil(t, verified)
	})
}
