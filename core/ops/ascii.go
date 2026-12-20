package ops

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
