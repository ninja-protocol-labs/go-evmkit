package erc4361

import (
	"net/netip"
	"strings"
)

// RFC 3986 and RFC 5234 character classes used by the ERC-4361 ABNF.

func isAlpha(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func isHexDigit(c byte) bool {
	return isDigit(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func isUnreserved(c byte) bool {
	return isAlpha(c) || isDigit(c) || c == '-' || c == '.' || c == '_' || c == '~'
}

func isSubDelim(c byte) bool {
	return strings.IndexByte("!$&'()*+,;=", c) >= 0
}

func isGenDelim(c byte) bool {
	return strings.IndexByte(":/?#[]@", c) >= 0
}

// scanPctEncoded walks s, calling allowed for every byte outside a well-formed %HH escape, and fails on a bare or short %.
func scanPctEncoded(s string, allowed func(byte) bool) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == '%' {
			if i+2 >= len(s) || !isHexDigit(s[i+1]) || !isHexDigit(s[i+2]) {
				return false
			}
			i += 2
			continue
		}
		if !allowed(s[i]) {
			return false
		}
	}
	return true
}

// validScheme is RFC 3986 scheme: ALPHA *( ALPHA / DIGIT / "+" / "-" / "." ).
func validScheme(s string) bool {
	if s == "" || !isAlpha(s[0]) {
		return false
	}
	for i := 1; i < len(s); i++ {
		if !isAlpha(s[i]) && !isDigit(s[i]) && s[i] != '+' && s[i] != '-' && s[i] != '.' {
			return false
		}
	}
	return true
}

// validStatement is ERC-4361 statement: *( reserved / unreserved / " " ), which excludes LF.
func validStatement(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isGenDelim(s[i]) && !isSubDelim(s[i]) && !isUnreserved(s[i]) && s[i] != ' ' {
			return false
		}
	}
	return true
}

// validUserinfo is RFC 3986 userinfo: *( unreserved / pct-encoded / sub-delims / ":" ).
func validUserinfo(s string) bool {
	return scanPctEncoded(s, func(c byte) bool { return isUnreserved(c) || isSubDelim(c) || c == ':' })
}

// validRegName is RFC 3986 reg-name: *( unreserved / pct-encoded / sub-delims ).
func validRegName(s string) bool {
	return scanPctEncoded(s, func(c byte) bool { return isUnreserved(c) || isSubDelim(c) })
}

func isPchar(c byte) bool {
	return isUnreserved(c) || isSubDelim(c) || c == ':' || c == '@'
}

// validPchars is RFC 3986 *pchar (segment, request-id).
func validPchars(s string) bool {
	return scanPctEncoded(s, isPchar)
}

// validQueryOrFragment is RFC 3986 query and fragment: *( pchar / "/" / "?" ).
func validQueryOrFragment(s string) bool {
	return scanPctEncoded(s, func(c byte) bool { return isPchar(c) || c == '/' || c == '?' })
}

// validIPvFuture is RFC 3986 IPvFuture: "v" 1*HEXDIG "." 1*( unreserved / sub-delims / ":" ).
func validIPvFuture(s string) bool {
	if len(s) < 4 || (s[0] != 'v' && s[0] != 'V') {
		return false
	}
	dot := strings.IndexByte(s, '.')
	if dot < 2 {
		return false
	}
	for i := 1; i < dot; i++ {
		if !isHexDigit(s[i]) {
			return false
		}
	}
	rest := s[dot+1:]
	if rest == "" {
		return false
	}
	for i := 0; i < len(rest); i++ {
		if !isUnreserved(rest[i]) && !isSubDelim(rest[i]) && rest[i] != ':' {
			return false
		}
	}
	return true
}

// validIPv4InIPv6 accepts four dot-separated 1-3 digit octets up to 255, letting leading zeros pass as the SIWE vectors require.
func validIPv4InIPv6(s string) bool {
	if strings.Count(s, ".") != 3 {
		return false
	}
	for o := range strings.SplitSeq(s, ".") {
		if o == "" || len(o) > 3 {
			return false
		}
		n := 0
		for i := 0; i < len(o); i++ {
			if !isDigit(o[i]) {
				return false
			}
			n = n*10 + int(o[i]-'0')
		}
		if n > 255 {
			return false
		}
	}
	return true
}

// validAuthority is RFC 3986 authority, where IPv6 uses netip but its IPv4 tail is checked here because the vectors allow leading zeros.
func validAuthority(s string) bool {
	hostport := s
	if userinfo, after, found := strings.CutLast(s, "@"); found {
		if !validUserinfo(userinfo) {
			return false
		}
		hostport = after
	}

	host, port := hostport, ""
	if strings.HasPrefix(hostport, "[") {
		if end := strings.IndexByte(hostport, ']'); end >= 0 {
			host = hostport[:end+1]
			if rest := hostport[end+1:]; strings.HasPrefix(rest, ":") {
				port = rest[1:]
			} else if rest != "" {
				host = hostport
			}
		}
	} else if before, after, found := strings.CutLast(hostport, ":"); found {
		host, port = before, after
	}
	for i := 0; i < len(port); i++ {
		if !isDigit(port[i]) {
			return false
		}
	}

	if !strings.HasPrefix(host, "[") {
		return validRegName(host)
	}
	if !strings.HasSuffix(host, "]") {
		return false
	}
	inner := host[1 : len(host)-1]
	if validIPvFuture(inner) {
		return true
	}
	if strings.Contains(inner, "%") {
		return false
	}
	if i := strings.LastIndexByte(inner, ':'); i >= 0 && strings.Contains(inner[i+1:], ".") {
		if !validIPv4InIPv6(inner[i+1:]) {
			return false
		}
		inner = inner[:i+1] + "0.0.0.0"
	}
	addr, err := netip.ParseAddr(inner)
	return err == nil && addr.Is6()
}

// validURI is RFC 3986 URI: scheme ":" hier-part [ "?" query ] [ "#" fragment ].
func validURI(s string) bool {
	colon := strings.IndexByte(s, ':')
	if colon < 0 || !validScheme(s[:colon]) {
		return false
	}
	rest := s[colon+1:]

	fragment, hasFragment := "", false
	if i := strings.IndexByte(rest, '#'); i >= 0 {
		rest, fragment, hasFragment = rest[:i], rest[i+1:], true
	}
	query, hasQuery := "", false
	if i := strings.IndexByte(rest, '?'); i >= 0 {
		rest, query, hasQuery = rest[:i], rest[i+1:], true
	}
	if hasFragment && !validQueryOrFragment(fragment) {
		return false
	}
	if hasQuery && !validQueryOrFragment(query) {
		return false
	}

	path := rest
	if strings.HasPrefix(rest, "//") {
		authority := rest[2:]
		path = ""
		if i := strings.IndexByte(authority, '/'); i >= 0 {
			authority, path = authority[:i], authority[i:]
		}
		if !validAuthority(authority) {
			return false
		}
	}
	for segment := range strings.SplitSeq(path, "/") {
		if !validPchars(segment) {
			return false
		}
	}
	return true
}

// validNonce is ERC-4361 nonce: 8*( ALPHA / DIGIT ).
func validNonce(s string) bool {
	if len(s) < 8 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isAlpha(s[i]) && !isDigit(s[i]) {
			return false
		}
	}
	return true
}
