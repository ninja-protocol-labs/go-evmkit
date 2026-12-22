package ops

import (
	"strconv"
	"strings"
	"unsafe"
)

// IsDigit reports whether c is an ASCII digit, 0x30 ('0') through 0x39 ('9').
func IsDigit(c byte) bool {
	return c >= 0x30 && c <= 0x39
}

// IsLower reports whether c is an ASCII lowercase letter, 0x61 ('a') through 0x7a ('z').
func IsLower(c byte) bool {
	return c >= 0x61 && c <= 0x7a
}

// IsHexDigit reports whether c is an ASCII hex digit, a digit
// or 0x41 ('A') through 0x46 ('F') or 0x61 ('a') through 0x66 ('f').
func IsHexDigit(c byte) bool {
	return IsDigit(c) || (c|0x20 >= 0x61 && c|0x20 <= 0x66)
}

// IsUpper reports whether c is an ASCII uppercase letter, 0x41 ('A') through 0x5a ('Z').
func IsUpper(c byte) bool {
	return c >= 0x41 && c <= 0x5a
}

// IsAlpha reports whether c is an ASCII letter, IsLower(c) || IsUpper(c).
func IsAlpha(c byte) bool {
	return IsLower(c) || IsUpper(c)
}

// IsAlnum reports whether c is an ASCII letter or digit, IsAlpha(c) || IsDigit(c).
func IsAlnum(c byte) bool {
	return IsAlpha(c) || IsDigit(c)
}

// IsDigits reports whether s is non-empty and every byte is an ASCII digit.
func IsDigits(s string) bool {
	for i := range len(s) {
		if !IsDigit(s[i]) {
			return false
		}
	}
	return len(s) > 0
}

// IsHexUint reports whether s is a lowercase-0x-prefixed hex number that fits in T, ignoring leading zeros, as JSON-RPC quantities are written.
func IsHexUint[T Unsigned](s string) bool {
	if !IsHexString(s) {
		return false
	}
	_, err := strconv.ParseUint(s[2:], 16, 8*int(unsafe.Sizeof(T(0))))
	return err == nil
}

// IsHexInt reports whether s is a lowercase-0x-prefixed hex number, optionally after one '-', that fits in T.
func IsHexInt[T Signed](s string) bool {
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	if !IsHexString(s) {
		return false
	}
	magnitude, err := strconv.ParseUint(s[2:], 16, 64)
	if err != nil {
		return false
	}
	limit := uint64(1) << (8*unsafe.Sizeof(T(0)) - 1)
	if neg {
		return magnitude <= limit
	}
	return magnitude < limit
}

// IsHexBytes reports whether s is 0x followed by exactly 2n hex digits, the text form of n bytes.
func IsHexBytes(s string, n int) bool {
	return n > 0 && len(s) == 2+2*n && IsHexString(s)
}

// IsHexString reports whether s is a lowercase 0x prefix followed by at least one hex digit.
func IsHexString(s string) bool {
	if len(s) < 3 || s[0] != '0' || s[1] != 'x' {
		return false
	}
	for i := 2; i < len(s); i++ {
		if !IsHexDigit(s[i]) {
			return false
		}
	}
	return true
}

// HasMixedCase reports whether s has both an ASCII lowercase and an ASCII uppercase letter.
func HasMixedCase(s string) bool {
	lower, upper := false, false
	for i := range len(s) {
		lower = lower || IsLower(s[i])
		upper = upper || IsUpper(s[i])
		if lower && upper {
			return true
		}
	}
	return false
}
