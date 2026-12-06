package erc4361

import (
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip191"
)

func TestNewMessageAndOptionsRenderTheSpecExample(t *testing.T) {
	address := types.MustNewAddressFromHex("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2")
	issuedAt := time.Date(2021, 9, 30, 16, 25, 24, 0, time.UTC)

	m := NewMessage("example.com", address, "https://example.com/login", 1, "32891756", issuedAt).
		WithStatement("I accept the ExampleOrg Terms of Service: https://example.com/tos").
		WithResources("ipfs://bafybeiemxf5abjwjbikoz4mc3a3dla6ual3jsgpdr4cjr3oz3evfyavhwq/", "https://example.com/my-web2-claim.json")
	require.NoError(t, m.Validate())
	require.Equal(t, "example.com wants you to sign in with your Ethereum account:\n"+
		"0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2\n"+
		"\n"+
		"I accept the ExampleOrg Terms of Service: https://example.com/tos\n"+
		"\n"+
		"URI: https://example.com/login\n"+
		"Version: 1\n"+
		"Chain ID: 1\n"+
		"Nonce: 32891756\n"+
		"Issued At: 2021-09-30T16:25:24.000Z\n"+
		"Resources:\n"+
		"- ipfs://bafybeiemxf5abjwjbikoz4mc3a3dla6ual3jsgpdr4cjr3oz3evfyavhwq/\n"+
		"- https://example.com/my-web2-claim.json", m.String())

	full := NewMessage("example.com:3388", address, "https://example.com/login", 8453, "32891756", issuedAt).
		WithScheme("https").
		WithExpirationTime(issuedAt.Add(time.Hour)).
		WithNotBefore(issuedAt.In(time.FixedZone("KST", 9*3600))).
		WithRequestID("req-1").
		WithResources()
	require.NoError(t, full.Validate())
	require.Equal(t, "https://example.com:3388 wants you to sign in with your Ethereum account:\n"+
		"0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2\n"+
		"\n"+
		"\n"+
		"URI: https://example.com/login\n"+
		"Version: 1\n"+
		"Chain ID: 8453\n"+
		"Nonce: 32891756\n"+
		"Issued At: 2021-09-30T16:25:24.000Z\n"+
		"Expiration Time: 2021-09-30T17:25:24.000Z\n"+
		"Not Before: 2021-09-30T16:25:24.000Z\n"+
		"Request ID: req-1\n"+
		"Resources:", full.String())
	parsed, err := Parse(full.String())
	require.NoError(t, err)
	require.Equal(t, full, parsed)
}

func TestWithResourcesCopiesItsArguments(t *testing.T) {
	resources := []string{"https://a.example", "https://b.example"}
	m := NewMessage("example.com", types.MustNewAddressFromHex("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2"), "https://example.com", 1, "32891756", time.Unix(0, 0)).WithResources(resources...)
	resources[0] = "mutated:"
	require.Equal(t, "https://a.example", m.Resources[0])
}

func TestNewNonce(t *testing.T) {
	seen := map[string]bool{}
	for range 64 {
		nonce, err := NewNonce()
		require.NoError(t, err)
		require.Len(t, nonce, 17)
		require.True(t, validNonce(nonce))
		require.False(t, seen[nonce])
		seen[nonce] = true
	}
}

func TestFormatTime(t *testing.T) {
	require.Equal(t, "2021-09-30T16:25:24.000Z", FormatTime(time.Date(2021, 9, 30, 16, 25, 24, 0, time.UTC)))
	require.Equal(t, "2021-09-30T07:25:24.123Z", FormatTime(time.Date(2021, 9, 30, 16, 25, 24, 123456789, time.FixedZone("KST", 9*3600))))
}

func TestValidateRejectsEachBadField(t *testing.T) {
	address := types.MustNewAddressFromHex("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2")
	newline := "two\nlines"
	badRequestID := "has space"

	for _, tc := range []struct {
		name   string
		mutate func(m *Message)
		want   string
	}{
		{"scheme", func(m *Message) { m.Scheme = "3https" }, `scheme "3https"`},
		{"empty domain", func(m *Message) { m.Domain = "" }, `domain ""`},
		{"domain", func(m *Message) { m.Domain = "#bad" }, `domain "#bad"`},
		{"nil address", func(m *Message) { m.Address = nil }, "address is nil"},
		{"statement", func(m *Message) { m.Statement = &newline }, "statement"},
		{"uri", func(m *Message) { m.URI = "no-scheme" }, `uri "no-scheme"`},
		{"version", func(m *Message) { m.Version = "2" }, `version "2"`},
		{"chain id", func(m *Message) { m.ChainID = 0 }, "chain id is 0"},
		{"nonce", func(m *Message) { m.Nonce = "short" }, `nonce "short"`},
		{"issued at", func(m *Message) { m.IssuedAt = "2021-02-29T00:00:00Z" }, "issued-at"},
		{"expiration", func(m *Message) { m.ExpirationTime = "tomorrow" }, "expiration-time"},
		{"not before", func(m *Message) { m.NotBefore = "2021-01-01 00:00:00Z" }, "not-before"},
		{"request id", func(m *Message) { m.RequestID = &badRequestID }, "request-id"},
		{"resource", func(m *Message) { m.Resources = []string{"https://ok.example", "sample.org"} }, "resources[1]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := NewMessage("example.com", address, "https://example.com", 1, "32891756", time.Unix(0, 0))
			tc.mutate(m)
			err := m.Validate()
			require.ErrorIs(t, err, ErrInvalidMessage)
			require.ErrorContains(t, err, tc.want)
		})
	}
	require.ErrorIs(t, (*Message)(nil).Validate(), ErrInvalidMessage)
}

func TestDateTimeAcceptsRFC3339Forms(t *testing.T) {
	for _, s := range []string{"2021-09-30T16:25:24Z", "2021-09-30t16:25:24z", "2021-09-30T16:25:24.123456789+09:00", "2024-02-29T00:00:00-00:00"} {
		_, err := parseDateTime("issued-at", s)
		require.NoError(t, err, s)
	}
	for _, s := range []string{"2021-09-30", "2021-09-30T16:25Z", "2021-09-30T16:25:24", "2021-09-30T16:25:24+0900", "2023-02-29T00:00:00Z", "2021-09-30T24:00:00Z"} {
		_, err := parseDateTime("issued-at", s)
		require.ErrorIs(t, err, ErrInvalidMessage, s)
	}
}

func TestHashIsEIP191OverTheText(t *testing.T) {
	m := NewMessage("example.com", types.MustNewAddressFromHex("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2"), "https://example.com", 1, "32891756", time.Unix(0, 0))
	digest, err := m.Hash()
	require.NoError(t, err)
	require.Equal(t, eip191.Hash([]byte(m.String())), digest)

	m.Nonce = "bad"
	_, err = m.Hash()
	require.ErrorIs(t, err, ErrInvalidMessage)
}

func TestSignThenVerifyEOA(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	address := core.PubkeyToAddress(key.PublicKey())
	issuedAt := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	m := NewMessage("app.example", address, "https://app.example/login", 1, "abcdEFGH1234", issuedAt).WithExpirationTime(issuedAt.Add(10 * time.Minute))

	sig, err := m.Sign(key)
	require.NoError(t, err)
	verified, err := VerifyEOA(m.String(), sig.LegacyBytes(), NewCheckOptions().WithDomain("app.example").WithNonce("abcdEFGH1234").WithChainID(1).WithTime(issuedAt.Add(time.Minute)))
	require.NoError(t, err)
	require.Equal(t, m, verified)

	_, err = VerifyEOA(m.String(), sig.Bytes(), NewCheckOptions().WithTime(issuedAt))
	require.NoError(t, err, "raw recovery id 0/1 is accepted too")

	other, err := types.NewPrivateKeyFromBig(big.NewInt(0xb0b))
	require.NoError(t, err)
	otherSig, err := m.Sign(other)
	require.NoError(t, err)
	_, err = VerifyEOA(m.String(), otherSig.LegacyBytes(), NewCheckOptions().WithTime(issuedAt))
	require.ErrorIs(t, err, ErrInvalidSignature)

	tampered := m.String() + "\nResources:"
	_, err = VerifyEOA(tampered, sig.LegacyBytes(), NewCheckOptions().WithTime(issuedAt))
	require.ErrorIs(t, err, ErrInvalidSignature, "any text change breaks the signature")

	_, err = VerifyEOA(m.String(), sig.LegacyBytes()[:64], NewCheckOptions().WithTime(issuedAt))
	require.ErrorIs(t, err, ErrInvalidSignature)
}

func TestCheck(t *testing.T) {
	address := types.MustNewAddressFromHex("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2")
	issuedAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	m := NewMessage("app.example", address, "https://app.example/login", 10, "abcdEFGH1234", issuedAt).
		WithScheme("https").
		WithNotBefore(issuedAt.Add(time.Minute)).
		WithExpirationTime(issuedAt.Add(time.Hour))
	inside := issuedAt.Add(30 * time.Minute)

	require.NoError(t, m.Check(NewCheckOptions().WithScheme("https").WithDomain("app.example").WithURI("https://app.example/login").WithNonce("abcdEFGH1234").WithChainID(10).WithTime(inside)))
	require.NoError(t, m.Check(NewCheckOptions().WithTime(issuedAt.Add(time.Minute))), "not-before is inclusive")
	require.ErrorIs(t, m.Check(NewCheckOptions().WithTime(issuedAt.Add(time.Hour))), ErrExpired, "expiration is exclusive")
	require.ErrorIs(t, m.Check(NewCheckOptions().WithTime(issuedAt)), ErrNotYetValid)
	require.ErrorIs(t, m.Check(NewCheckOptions().WithScheme("wss").WithTime(inside)), ErrSchemeMismatch)
	require.ErrorIs(t, m.Check(NewCheckOptions().WithDomain("evil.example").WithTime(inside)), ErrDomainMismatch)
	require.ErrorIs(t, m.Check(NewCheckOptions().WithURI("https://app.example/other").WithTime(inside)), ErrURIMismatch)
	require.ErrorIs(t, m.Check(NewCheckOptions().WithNonce("zzzzzzzz").WithTime(inside)), ErrNonceMismatch)
	require.ErrorIs(t, m.Check(NewCheckOptions().WithChainID(1).WithTime(inside)), ErrChainIDMismatch)
	require.ErrorIs(t, m.Check(nil), ErrExpired, "nil options check the window at now")

	open := NewMessage("app.example", address, "https://app.example/login", 10, "abcdEFGH1234", issuedAt)
	require.NoError(t, open.Check(nil), "no expiration means no window")
}

func TestCheckTreatsAnOmittedSchemeAsHTTPS(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	address := core.PubkeyToAddress(key.PublicKey())
	issuedAt := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	omitted := NewMessage("app.example", address, "https://app.example/login", 1, "abcdEFGH1234", issuedAt)
	explicit := NewMessage("app.example", address, "https://app.example/login", 1, "abcdEFGH1234", issuedAt).WithScheme("https")
	plain := NewMessage("app.example", address, "https://app.example/login", 1, "abcdEFGH1234", issuedAt).WithScheme("http")
	require.True(t, strings.HasPrefix(omitted.String(), "app.example wants you to sign in"))
	require.True(t, strings.HasPrefix(explicit.String(), "https://app.example wants you to sign in"))
	require.True(t, strings.HasPrefix(plain.String(), "http://app.example wants you to sign in"))
	https := NewCheckOptions().WithScheme("https").WithTime(issuedAt)

	parsed, err := Parse(omitted.String())
	require.NoError(t, err)
	require.NoError(t, parsed.Check(https))
	require.Empty(t, parsed.Scheme)
	require.Equal(t, omitted.String(), parsed.String())
	err = parsed.Check(NewCheckOptions().WithScheme("http").WithTime(issuedAt))
	require.ErrorIs(t, err, ErrSchemeMismatch)
	require.EqualError(t, err, `scheme does not match: message "https", expected "http"`)
	require.NoError(t, explicit.Check(https))
	err = plain.Check(https)
	require.ErrorIs(t, err, ErrSchemeMismatch)
	require.EqualError(t, err, `scheme does not match: message "http", expected "https"`)
	require.NoError(t, omitted.Check(NewCheckOptions().WithTime(issuedAt)))
	require.NoError(t, plain.Check(NewCheckOptions().WithTime(issuedAt)))

	for _, m := range []*Message{omitted, explicit} {
		sig, err := m.Sign(key)
		require.NoError(t, err)
		verified, err := VerifyEOA(m.String(), sig.LegacyBytes(), https)
		require.NoError(t, err)
		require.Equal(t, m.Scheme, verified.Scheme)
	}
	sig, err := plain.Sign(key)
	require.NoError(t, err)
	_, err = VerifyEOA(plain.String(), sig.LegacyBytes(), https)
	require.ErrorIs(t, err, ErrSchemeMismatch)
}

func TestParseRejectsStructuralDeviations(t *testing.T) {
	valid := "example.com wants you to sign in with your Ethereum account:\n" +
		"0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2\n" +
		"\n" +
		"\n" +
		"URI: https://example.com\n" +
		"Version: 1\n" +
		"Chain ID: 1\n" +
		"Nonce: 32891756\n" +
		"Issued At: 2021-09-30T16:25:24Z"
	_, err := Parse(valid)
	require.NoError(t, err)

	for _, tc := range []struct {
		name    string
		message string
	}{
		{"empty", ""},
		{"trailing newline", valid + "\n"},
		{"carriage returns", valid[:len(valid)-1] + "\r"},
		{"one blank line only", "example.com wants you to sign in with your Ethereum account:\n0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2\n\nURI: https://example.com\nVersion: 1\nChain ID: 1\nNonce: 32891756\nIssued At: 2021-09-30T16:25:24Z"},
		{"no blank after statement", "example.com wants you to sign in with your Ethereum account:\n0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2\n\nhello\nURI: https://example.com\nVersion: 1\nChain ID: 1\nNonce: 32891756\nIssued At: 2021-09-30T16:25:24Z"},
		{"unknown trailing field", valid + "\nSomething: else"},
		{"resource without dash", valid + "\nResources:\nhttps://example.com"},
		{"chain id overflow", "example.com wants you to sign in with your Ethereum account:\n0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2\n\n\nURI: https://example.com\nVersion: 1\nChain ID: 18446744073709551616\nNonce: 32891756\nIssued At: 2021-09-30T16:25:24Z"},
		{"signed chain id", "example.com wants you to sign in with your Ethereum account:\n0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2\n\n\nURI: https://example.com\nVersion: 1\nChain ID: +1\nNonce: 32891756\nIssued At: 2021-09-30T16:25:24Z"},
		{"lowercase preamble", "example.com Wants you to sign in with your Ethereum account:\n0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2\n\n\nURI: https://example.com\nVersion: 1\nChain ID: 1\nNonce: 32891756\nIssued At: 2021-09-30T16:25:24Z"},
		{"bad scheme", "1http://example.com wants you to sign in with your Ethereum account:\n0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2\n\n\nURI: https://example.com\nVersion: 1\nChain ID: 1\nNonce: 32891756\nIssued At: 2021-09-30T16:25:24Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, err := Parse(tc.message)
			require.ErrorIs(t, err, ErrInvalidMessage)
			require.Nil(t, m)
		})
	}
}

func TestVerifyEOAHashesTheRawTextNotTheRendering(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	address := core.PubkeyToAddress(key.PublicKey())
	m := NewMessage("app.example", address, "https://app.example", 1, "abcdEFGH1234", time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC))
	raw := strings.Replace(m.String(), address.String(), strings.ToLower(address.String()), 1)
	require.NotEqual(t, m.String(), raw)

	rawSig, err := key.Sign(eip191.Hash([]byte(raw)))
	require.NoError(t, err)
	verified, err := VerifyEOA(raw, rawSig.LegacyBytes(), nil)
	require.NoError(t, err)
	require.Equal(t, m.String(), verified.String())

	renderedSig, err := m.Sign(key)
	require.NoError(t, err)
	_, err = VerifyEOA(raw, renderedSig.LegacyBytes(), nil)
	require.ErrorIs(t, err, ErrInvalidSignature, "a signature over the checksummed rendering does not cover the lowercase text")
}

func TestVerifyEOARejectsHighS(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	m := NewMessage("app.example", core.PubkeyToAddress(key.PublicKey()), "https://app.example", 1, "abcdEFGH1234", time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC))
	sig, err := m.Sign(key)
	require.NoError(t, err)
	require.True(t, sig.IsLowS())
	n, ok := new(big.Int).SetString("fffffffffffffffffffffffffffffffebaaedce6af48a03bbfd25e8cd0364141", 16)
	require.True(t, ok)
	highS := sig.LegacyBytes()
	new(big.Int).Sub(n, sig.S()).FillBytes(highS[32:64])
	highS[64] = 55 - highS[64]
	parsed, err := types.NewSignatureFromBytes(highS)
	require.NoError(t, err)
	require.False(t, parsed.IsLowS())

	verified, err := VerifyEOA(m.String(), highS, nil)
	require.ErrorIs(t, err, ErrInvalidSignature)
	require.Nil(t, verified)
}
