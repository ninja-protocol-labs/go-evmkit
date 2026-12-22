package ops

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
)

const (
	// EtherDecimals is the number of decimals between wei and ether.
	EtherDecimals uint8 = 18
	// GweiDecimals is the number of decimals between wei and gwei.
	GweiDecimals uint8 = 9
	// maxUnitsIntDigits is the digit count of the largest uint256, 2^256-1.
	maxUnitsIntDigits = 78
	// maxUnitsInputLen bounds ParseUnits input: maxUnitsIntDigits, the point and 255 fraction digits.
	maxUnitsInputLen = maxUnitsIntDigits + 1 + 255
)

var (
	// ErrNilAmount marks a nil raw integer passed to a format or conversion function.
	ErrNilAmount = errors.New("nil amount")

	// ErrUnitsSyntax marks a string that is not a plain unsigned decimal such as "0", "12" or "1.5".
	ErrUnitsSyntax = errors.New("invalid decimal syntax")

	// ErrUnitsPrecision marks a string with more fraction digits than the decimals allow, even when the extra digits are zero.
	ErrUnitsPrecision = errors.New("too many fraction digits")

	// ErrUnitsRange marks a string that is too long or whose raw value does not fit in a uint256.
	ErrUnitsRange = errors.New("out of uint256 range")

	// ErrInexactRescale marks a RescaleExact that would drop non-zero digits.
	ErrInexactRescale = errors.New("rescale drops non-zero digits")

	// ErrUnknownRounding marks a Rounding value outside RoundDown, RoundUp and RoundHalfUp.
	ErrUnknownRounding = errors.New("unknown rounding")
)

// FormatUnits returns raw / 10^d as an exact decimal string with trailing fraction zeros removed, keeping the sign.
func FormatUnits(raw *big.Int, d uint8) (string, error) {
	if raw == nil {
		return "", fmt.Errorf("ops: formatUnits: %w", ErrNilAmount)
	}
	sign, whole, frac := splitUnits(raw, d)
	frac = strings.TrimRight(frac, "0")
	if frac == "" {
		return sign + whole, nil
	}
	return sign + whole + "." + frac, nil
}

// FormatUnitsFixed returns raw / 10^d as an exact decimal string with exactly d fraction digits, keeping the sign.
func FormatUnitsFixed(raw *big.Int, d uint8) (string, error) {
	if raw == nil {
		return "", fmt.Errorf("ops: formatUnitsFixed: %w", ErrNilAmount)
	}
	sign, whole, frac := splitUnits(raw, d)
	if frac == "" {
		return sign + whole, nil
	}
	return sign + whole + "." + frac, nil
}

// ToRat returns a new raw / 10^d that shares no memory with raw.
func ToRat(raw *big.Int, d uint8) (*big.Rat, error) {
	if raw == nil {
		return nil, fmt.Errorf("ops: toRat: %w", ErrNilAmount)
	}
	return new(big.Rat).SetFrac(new(big.Int).Set(raw), Pow10(uint(d))), nil
}

// ParseUnits returns s * 10^d as a uint256, rejecting signs, exponents, separators, redundant leading zeros and fraction digits beyond d.
func ParseUnits(s string, d uint8) (*big.Int, error) {
	if len(s) > maxUnitsInputLen {
		return nil, fmt.Errorf("ops: parseUnits: %w: input is %d bytes", ErrUnitsRange, len(s))
	}
	whole, frac, dot := strings.Cut(s, ".")
	if !IsDigits(whole) || (dot && !IsDigits(frac)) || (len(whole) > 1 && whole[0] == '0') {
		return nil, fmt.Errorf("ops: parseUnits: %w", ErrUnitsSyntax)
	}
	if len(frac) > int(d) {
		return nil, fmt.Errorf("ops: parseUnits: %w: %d fraction digits for %d decimals", ErrUnitsPrecision, len(frac), d)
	}
	if len(whole) > maxUnitsIntDigits {
		return nil, fmt.Errorf("ops: parseUnits: %w", ErrUnitsRange)
	}
	x, _ := new(big.Int).SetString(whole+frac+strings.Repeat("0", int(d)-len(frac)), 10)
	if !IsUint(x, 256) {
		return nil, fmt.Errorf("ops: parseUnits: %w", ErrUnitsRange)
	}
	return x, nil
}

// splitUnits returns the sign, the integer digits and the d fraction digits of raw / 10^d.
func splitUnits(raw *big.Int, d uint8) (string, string, string) {
	sign := ""
	if raw.Sign() < 0 {
		sign = "-"
	}
	digits := new(big.Int).Abs(raw).String()
	if len(digits) <= int(d) {
		digits = strings.Repeat("0", int(d)-len(digits)+1) + digits
	}
	cut := len(digits) - int(d)
	return sign, digits[:cut], digits[cut:]
}

// ParseEther returns s ether in wei, with ParseUnits' rules.
func ParseEther(s string) (*big.Int, error) {
	return ParseUnits(s, EtherDecimals)
}

// FormatEther returns wei as an exact ether decimal string, with FormatUnits' rules.
func FormatEther(wei *big.Int) (string, error) {
	return FormatUnits(wei, EtherDecimals)
}

// ParseGwei returns s gwei in wei, with ParseUnits' rules.
func ParseGwei(s string) (*big.Int, error) {
	return ParseUnits(s, GweiDecimals)
}

// FormatGwei returns wei as an exact gwei decimal string, with FormatUnits' rules.
func FormatGwei(wei *big.Int) (string, error) {
	return FormatUnits(wei, GweiDecimals)
}

// RescaleExact returns a new raw moved from `from` to `to` decimals, or ErrInexactRescale when reducing would drop non-zero digits.
func RescaleExact(raw *big.Int, from, to uint8) (*big.Int, error) {
	if raw == nil {
		return nil, fmt.Errorf("ops: rescaleExact: %w", ErrNilAmount)
	}

	if to >= from {
		return new(big.Int).Mul(raw, Pow10(uint(to-from))), nil
	}

	q, m := new(big.Int).QuoRem(raw, Pow10(uint(from-to)), new(big.Int))
	if m.Sign() != 0 {
		return nil, fmt.Errorf("ops: rescaleExact: %w: %s from %d to %d decimals", ErrInexactRescale, raw, from, to)
	}

	return q, nil
}

// Rescale returns a new raw moved from `from` to `to` decimals, rounding the magnitude by r: RoundDown toward zero, RoundUp away from zero, RoundHalfUp to nearest with ties away from zero.
func Rescale(raw *big.Int, from, to uint8, r Rounding) (*big.Int, error) {
	if raw == nil {
		return nil, fmt.Errorf("ops: rescale: %w", ErrNilAmount)
	}
	if r > RoundHalfUp {
		return nil, fmt.Errorf("ops: rescale: %w: %d", ErrUnknownRounding, r)
	}
	if to >= from {
		return new(big.Int).Mul(raw, Pow10(uint(to-from))), nil
	}
	d := Pow10(uint(from - to))
	q, m := new(big.Int).QuoRem(new(big.Int).Abs(raw), d, new(big.Int))

	switch {
	case m.Sign() == 0:
	case r == RoundUp:
		q.Add(q, big.NewInt(1))
	case r == RoundHalfUp && m.Lsh(m, 1).Cmp(d) >= 0:
		q.Add(q, big.NewInt(1))
	}

	if raw.Sign() < 0 {
		q.Neg(q)
	}

	return q, nil
}
