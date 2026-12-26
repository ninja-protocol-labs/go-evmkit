package ops

// Rounding picks how MulDivUint256 and MulDivFull round the quotient.
type Rounding uint8

const (
	// RoundDown truncates toward zero.
	RoundDown Rounding = iota
	// RoundUp adds one when the division leaves a remainder.
	RoundUp
	// RoundHalfUp adds d/2 before dividing, as Solidity's half-up WadRayMath does.
	RoundHalfUp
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

// Unsigned is every unsigned integer type BigFromUint accepts.
type Unsigned interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// Signed is every signed integer type BigFromInt accepts.
type Signed interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

// FixedInt is the fixed-width integer types Tail, PutTail, Append and IsPow2 handle.
type FixedInt interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64
}
