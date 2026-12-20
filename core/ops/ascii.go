package ops

// IsDigit reports whether c is an ASCII digit, 0x30 ('0') through 0x39 ('9').
func IsDigit(c byte) bool {
	return c >= 0x30 && c <= 0x39
}

// IsLower reports whether c is an ASCII lowercase letter, 0x61 ('a') through 0x7a ('z').
func IsLower(c byte) bool {
	return c >= 0x61 && c <= 0x7a
}

// IsAlpha reports whether c is an ASCII letter, 0x41 ('A') through 0x5a ('Z')
// or 0x61 ('a') through 0x7a ('z').
func IsAlpha(c byte) bool {
	return IsLower(c) || (c >= 0x41 && c <= 0x5a)
}
