package normalize

import "errors"

var (
	// ErrInvalidUTF8 means the name is not valid UTF-8.
	ErrInvalidUTF8 = errors.New("name is not valid UTF-8")
	// ErrEmptyLabel means a label has no characters after ignored ones are dropped.
	ErrEmptyLabel = errors.New("empty label")
	// ErrDisallowedCharacter means a character is neither valid, mapped nor ignored, or its NFC form is invalid.
	ErrDisallowedCharacter = errors.New("disallowed character")
	// ErrUnderscorePlacement means an underscore appears after a non-underscore character.
	ErrUnderscorePlacement = errors.New("underscore allowed only at start")
	// ErrLabelExtension means an ASCII label has hyphens as its 3rd and 4th characters.
	ErrLabelExtension = errors.New("invalid label extension")
	// ErrCombiningMarkPlacement means a combining mark leads the label or follows an emoji.
	ErrCombiningMarkPlacement = errors.New("illegal combining mark placement")
	// ErrFencedPlacement means a fenced character is leading, trailing, or next to another fenced character.
	ErrFencedPlacement = errors.New("illegal fenced character placement")
	// ErrIllegalMixture means no single group contains every text character.
	ErrIllegalMixture = errors.New("illegal mixture")
	// ErrDuplicateNSM means a run of non-spacing marks repeats a mark.
	ErrDuplicateNSM = errors.New("duplicate non-spacing marks")
	// ErrExcessiveNSM means a run of non-spacing marks is longer than the maximum.
	ErrExcessiveNSM = errors.New("excessive non-spacing marks")
	// ErrWholeConfusable means the label looks like a valid label of another group.
	ErrWholeConfusable = errors.New("whole-script confusable")
)
