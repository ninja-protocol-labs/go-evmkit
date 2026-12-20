package erc4361

import (
	"crypto/rand"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip191"
)

// Version is the only SIWE message version ERC-4361 defines.
const Version = "1"

const (
	preambleSuffix    = " wants you to sign in with your Ethereum account:"
	uriTag            = "URI: "
	versionTag        = "Version: "
	chainIDTag        = "Chain ID: "
	nonceTag          = "Nonce: "
	issuedAtTag       = "Issued At: "
	expirationTimeTag = "Expiration Time: "
	notBeforeTag      = "Not Before: "
	requestIDTag      = "Request ID: "
	resourcesTag      = "Resources:"
	resourcePrefix    = "- "
	nonceAlphabet     = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

var dateTimePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[Tt]\d{2}:\d{2}:\d{2}(\.\d+)?([Zz]|[+-]\d{2}:\d{2})$`)

// Message is a SIWE message whose optional fields are absent when "" or nil, and Statement, RequestID and Resources tell absent (nil) from empty.
type Message struct {
	Scheme         string
	Domain         string
	Address        *types.Address
	Statement      *string
	URI            string
	Version        string
	ChainID        uint64
	Nonce          string
	IssuedAt       string
	ExpirationTime string
	NotBefore      string
	RequestID      *string
	Resources      []string
}

// NewMessage returns a version 1 message with the required fields, writing issuedAt in UTC RFC 3339 with milliseconds.
func NewMessage(domain string, address *types.Address, uri string, chainID uint64, nonce string, issuedAt time.Time) *Message {
	return &Message{
		Domain:   domain,
		Address:  address,
		URI:      uri,
		Version:  Version,
		ChainID:  chainID,
		Nonce:    nonce,
		IssuedAt: FormatTime(issuedAt),
	}
}

// WithScheme sets the optional URI scheme of the requesting origin.
func (m *Message) WithScheme(scheme string) *Message {
	m.Scheme = scheme
	return m
}

// WithStatement sets the human-readable statement the user signs.
func (m *Message) WithStatement(statement string) *Message {
	m.Statement = &statement
	return m
}

// WithExpirationTime sets when the message stops being valid.
func (m *Message) WithExpirationTime(t time.Time) *Message {
	m.ExpirationTime = FormatTime(t)
	return m
}

// WithNotBefore sets when the message becomes valid.
func (m *Message) WithNotBefore(t time.Time) *Message {
	m.NotBefore = FormatTime(t)
	return m
}

// WithRequestID sets the relying party request ID.
func (m *Message) WithRequestID(requestID string) *Message {
	m.RequestID = &requestID
	return m
}

// WithResources sets the resources the user grants access to, copying the slice.
func (m *Message) WithResources(resources ...string) *Message {
	m.Resources = append([]string{}, resources...)
	return m
}

// FormatTime writes t as UTC RFC 3339 with milliseconds, the form SIWE libraries emit.
func FormatTime(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.000Z07:00")
}

// NewNonce returns a 17-character alphanumeric nonce from crypto/rand.
func NewNonce() (string, error) {
	b := make([]byte, 17)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("erc4361: newNonce: %w", err)
	}
	for i := range b {
		b[i] = nonceAlphabet[int(b[i])%len(nonceAlphabet)]
	}
	return string(b), nil
}

// parseDateTime checks RFC 3339 syntax, then calendar validity (e.g. no February 31).
func parseDateTime(field, s string) (time.Time, error) {
	if !dateTimePattern.MatchString(s) {
		return time.Time{}, fmt.Errorf("%w: %s %q is not an RFC 3339 date-time", ErrInvalidMessage, field, s)
	}
	t, err := time.Parse(time.RFC3339Nano, strings.ToUpper(s))
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: %s %q is not a valid date-time: %w", ErrInvalidMessage, field, s, err)
	}
	return t, nil
}

// Validate checks every field against the ERC-4361 ABNF.
func (m *Message) Validate() error {
	if m == nil {
		return fmt.Errorf("%w: message is nil", ErrInvalidMessage)
	}
	if m.Scheme != "" && !validScheme(m.Scheme) {
		return fmt.Errorf("%w: scheme %q is not an RFC 3986 scheme", ErrInvalidMessage, m.Scheme)
	}
	if m.Domain == "" || !validAuthority(m.Domain) {
		return fmt.Errorf("%w: domain %q is not an RFC 3986 authority", ErrInvalidMessage, m.Domain)
	}
	if m.Address == nil {
		return fmt.Errorf("%w: address is nil", ErrInvalidMessage)
	}
	if m.Statement != nil && !validStatement(*m.Statement) {
		return fmt.Errorf("%w: statement %q has characters outside reserved, unreserved and space", ErrInvalidMessage, *m.Statement)
	}
	if !validURI(m.URI) {
		return fmt.Errorf("%w: uri %q is not an RFC 3986 URI", ErrInvalidMessage, m.URI)
	}
	if m.Version != Version {
		return fmt.Errorf("%w: version %q is not %q", ErrInvalidMessage, m.Version, Version)
	}
	if m.ChainID == 0 {
		return fmt.Errorf("%w: chain id is 0, which EIP-155 does not assign", ErrInvalidMessage)
	}
	if !validNonce(m.Nonce) {
		return fmt.Errorf("%w: nonce %q is not at least 8 alphanumeric characters", ErrInvalidMessage, m.Nonce)
	}
	if _, err := parseDateTime("issued-at", m.IssuedAt); err != nil {
		return err
	}
	if m.ExpirationTime != "" {
		if _, err := parseDateTime("expiration-time", m.ExpirationTime); err != nil {
			return err
		}
	}
	if m.NotBefore != "" {
		if _, err := parseDateTime("not-before", m.NotBefore); err != nil {
			return err
		}
	}
	if m.RequestID != nil && !validPchars(*m.RequestID) {
		return fmt.Errorf("%w: request-id %q is not *pchar", ErrInvalidMessage, *m.RequestID)
	}
	for i, resource := range m.Resources {
		if !validURI(resource) {
			return fmt.Errorf("%w: resources[%d] %q is not an RFC 3986 URI", ErrInvalidMessage, i, resource)
		}
	}
	return nil
}

// String renders the message text that is signed, with the address written EIP-55 checksummed.
func (m *Message) String() string {
	origin := m.Domain
	if m.Scheme != "" {
		origin = m.Scheme + "://" + m.Domain
	}
	lines := []string{origin + preambleSuffix, m.Address.String(), ""}
	if m.Statement != nil {
		lines = append(lines, *m.Statement)
	}
	lines = append(lines,
		"",
		uriTag+m.URI,
		versionTag+m.Version,
		chainIDTag+strconv.FormatUint(m.ChainID, 10),
		nonceTag+m.Nonce,
		issuedAtTag+m.IssuedAt,
	)
	if m.ExpirationTime != "" {
		lines = append(lines, expirationTimeTag+m.ExpirationTime)
	}
	if m.NotBefore != "" {
		lines = append(lines, notBeforeTag+m.NotBefore)
	}
	if m.RequestID != nil {
		lines = append(lines, requestIDTag+*m.RequestID)
	}
	if m.Resources != nil {
		lines = append(lines, resourcesTag)
		for _, resource := range m.Resources {
			lines = append(lines, resourcePrefix+resource)
		}
	}
	return strings.Join(lines, "\n")
}

// Hash returns the EIP-191 personal-sign digest of String().
func (m *Message) Hash() (*types.Hash, error) {
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("erc4361: hash: %w", err)
	}
	return eip191.Hash([]byte(m.String())), nil
}

// Sign returns signer's EIP-191 signature over String() with the legacy v (27/28) wallets send.
func (m *Message) Sign(signer core.Signer) (*types.Signature, error) {
	digest, err := m.Hash()
	if err != nil {
		return nil, fmt.Errorf("erc4361: sign: %w", err)
	}
	if signer == nil {
		return nil, fmt.Errorf("erc4361: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("erc4361: sign: %w", err)
	}
	return sig, nil
}

// parseAddress accepts all-lowercase or all-uppercase hex, and mixed case only when it is the EIP-55 checksum.
func parseAddress(s string) (*types.Address, error) {
	if len(s) != 42 || !strings.HasPrefix(s, "0x") {
		return nil, fmt.Errorf("%w: address %q is not 0x followed by 40 hex digits", ErrInvalidMessage, s)
	}
	address, err := types.NewAddressFromHex(s)
	if err != nil {
		return nil, fmt.Errorf("%w: address %q: %w", ErrInvalidMessage, s, err)
	}
	if ops.HasMixedCase(s[2:]) && address.String() != s {
		return nil, fmt.Errorf("%w: address %q has a wrong EIP-55 checksum", ErrInvalidMessage, s)
	}
	return address, nil
}

// Parse reads text strictly by the ERC-4361 ABNF and validates every field, so verify signatures over text itself, not String().
func Parse(text string) (*Message, error) {
	lines := strings.Split(text, "\n")
	next := 0
	line := func() (string, bool) {
		if next >= len(lines) {
			return "", false
		}
		next++
		return lines[next-1], true
	}
	tagged := func(tag string) (string, error) {
		l, ok := line()
		if !ok || !strings.HasPrefix(l, tag) {
			return "", fmt.Errorf("%w: line %d is not %q", ErrInvalidMessage, next, strings.TrimSpace(tag))
		}
		return strings.TrimPrefix(l, tag), nil
	}

	m := &Message{}
	preamble, _ := line()
	origin, ok := strings.CutSuffix(preamble, preambleSuffix)
	if !ok {
		return nil, fmt.Errorf("%w: first line does not end with %q", ErrInvalidMessage, strings.TrimSpace(preambleSuffix))
	}
	if scheme, domain, found := strings.Cut(origin, "://"); found {
		m.Scheme, m.Domain = scheme, domain
		if !validScheme(scheme) {
			return nil, fmt.Errorf("%w: scheme %q is not an RFC 3986 scheme", ErrInvalidMessage, scheme)
		}
	} else {
		m.Domain = origin
	}

	addressLine, _ := line()
	address, err := parseAddress(addressLine)
	if err != nil {
		return nil, err
	}
	m.Address = address

	if blank, ok := line(); !ok || blank != "" {
		return nil, fmt.Errorf("%w: no blank line after the address", ErrInvalidMessage)
	}
	if next+1 < len(lines) && lines[next] == "" && strings.HasPrefix(lines[next+1], uriTag) {
		next++
	} else {
		statement, _ := line()
		m.Statement = &statement
		if blank, ok := line(); !ok || blank != "" {
			return nil, fmt.Errorf("%w: statement is not followed by a blank line", ErrInvalidMessage)
		}
	}

	if m.URI, err = tagged(uriTag); err != nil {
		return nil, err
	}
	if m.Version, err = tagged(versionTag); err != nil {
		return nil, err
	}
	chainID, err := tagged(chainIDTag)
	if err != nil {
		return nil, err
	}
	if !ops.IsDigits(chainID) {
		return nil, fmt.Errorf("%w: chain id %q is not 1*DIGIT", ErrInvalidMessage, chainID)
	}
	if m.ChainID, err = strconv.ParseUint(chainID, 10, 64); err != nil {
		return nil, fmt.Errorf("%w: chain id %q: %w", ErrInvalidMessage, chainID, err)
	}
	if m.Nonce, err = tagged(nonceTag); err != nil {
		return nil, err
	}
	if m.IssuedAt, err = tagged(issuedAtTag); err != nil {
		return nil, err
	}

	if next < len(lines) && strings.HasPrefix(lines[next], expirationTimeTag) {
		m.ExpirationTime = strings.TrimPrefix(lines[next], expirationTimeTag)
		next++
	}
	if next < len(lines) && strings.HasPrefix(lines[next], notBeforeTag) {
		m.NotBefore = strings.TrimPrefix(lines[next], notBeforeTag)
		next++
	}
	if next < len(lines) && strings.HasPrefix(lines[next], requestIDTag) {
		requestID := strings.TrimPrefix(lines[next], requestIDTag)
		m.RequestID = &requestID
		next++
	}
	if next < len(lines) && lines[next] == resourcesTag {
		next++
		m.Resources = []string{}
		for next < len(lines) && strings.HasPrefix(lines[next], resourcePrefix) {
			m.Resources = append(m.Resources, strings.TrimPrefix(lines[next], resourcePrefix))
			next++
		}
	}
	if next != len(lines) {
		return nil, fmt.Errorf("%w: unexpected line %d %q", ErrInvalidMessage, next+1, lines[next])
	}

	if err := m.Validate(); err != nil {
		return nil, err
	}
	return m, nil
}

// CheckOptions are the relying party's expectations, where zero fields are not checked except Time, which defaults to now.
type CheckOptions struct {
	Scheme  string
	Domain  string
	URI     string
	Nonce   string
	ChainID uint64
	Time    time.Time
}

func NewCheckOptions() *CheckOptions {
	return &CheckOptions{}
}

// WithScheme requires the message scheme to be scheme, counting a message without one as https, as ERC-4361 defines.
func (o *CheckOptions) WithScheme(scheme string) *CheckOptions {
	o.Scheme = scheme
	return o
}

// WithDomain requires the message domain to equal domain.
func (o *CheckOptions) WithDomain(domain string) *CheckOptions {
	o.Domain = domain
	return o
}

// WithURI requires the message URI to equal uri.
func (o *CheckOptions) WithURI(uri string) *CheckOptions {
	o.URI = uri
	return o
}

// WithNonce requires the message nonce to equal nonce.
func (o *CheckOptions) WithNonce(nonce string) *CheckOptions {
	o.Nonce = nonce
	return o
}

// WithChainID requires the message chain ID to equal chainID.
func (o *CheckOptions) WithChainID(chainID uint64) *CheckOptions {
	o.ChainID = chainID
	return o
}

// WithTime checks the validity window at t instead of now.
func (o *CheckOptions) WithTime(t time.Time) *CheckOptions {
	o.Time = t
	return o
}

// Check validates m, then compares it with opts and the validity window at opts.Time (expiration is exclusive, not-before inclusive).
func (m *Message) Check(opts *CheckOptions) error {
	if err := m.Validate(); err != nil {
		return err
	}
	if opts == nil {
		opts = NewCheckOptions()
	}
	if opts.Scheme != "" {
		scheme := m.Scheme
		if scheme == "" {
			scheme = "https"
		}
		if scheme != opts.Scheme {
			return fmt.Errorf("%w: message %q, expected %q", ErrSchemeMismatch, scheme, opts.Scheme)
		}
	}
	if opts.Domain != "" && m.Domain != opts.Domain {
		return fmt.Errorf("%w: message %q, expected %q", ErrDomainMismatch, m.Domain, opts.Domain)
	}
	if opts.URI != "" && m.URI != opts.URI {
		return fmt.Errorf("%w: message %q, expected %q", ErrURIMismatch, m.URI, opts.URI)
	}
	if opts.Nonce != "" && m.Nonce != opts.Nonce {
		return fmt.Errorf("%w: message %q, expected %q", ErrNonceMismatch, m.Nonce, opts.Nonce)
	}
	if opts.ChainID != 0 && m.ChainID != opts.ChainID {
		return fmt.Errorf("%w: message %d, expected %d", ErrChainIDMismatch, m.ChainID, opts.ChainID)
	}

	now := opts.Time
	if now.IsZero() {
		now = time.Now()
	}
	if m.ExpirationTime != "" {
		expiration, err := parseDateTime("expiration-time", m.ExpirationTime)
		if err != nil {
			return err
		}
		if !now.Before(expiration) {
			return fmt.Errorf("%w: expired at %s, checked at %s", ErrExpired, m.ExpirationTime, FormatTime(now))
		}
	}
	if m.NotBefore != "" {
		notBefore, err := parseDateTime("not-before", m.NotBefore)
		if err != nil {
			return err
		}
		if now.Before(notBefore) {
			return fmt.Errorf("%w: valid from %s, checked at %s", ErrNotYetValid, m.NotBefore, FormatTime(now))
		}
	}
	return nil
}
