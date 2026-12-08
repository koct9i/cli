// Package humanize parses and formats byte sizes and provides encoding/json/v2
// marshalers and unmarshalers for sizes and durations.
// Sizes support SI and binary prefixes; durations use Go's duration syntax.
package humanize

import (
	"fmt"
	"math"
	"math/bits"
	"strconv"
	"strings"
	"unicode"

	"encoding/json/v2"
)

type Size uint64

func (s Size) String() string {
	return FormatSize(uint64(s))
}

type SSize int64

func (s SSize) String() string {
	return FormatSSize(int64(s))
}

type sizeInteger interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// SizeMarshalFunc constructs an opt-in marshaler for integer byte sizes.
// Pass it to json.WithMarshalers. Output uses exact integer coefficients with
// SI or binary prefixes when shorter, such as "1kB" and "1KiB".
func SizeMarshalFunc[T sizeInteger]() *json.Marshalers {
	return json.MarshalFunc(func(value T) ([]byte, error) {
		magnitude := uint64(value)
		if value < 0 {
			magnitude = -magnitude
		}
		if magnitude == 0 || (magnitude&1023 != 0 && magnitude%1000 != 0) {
			return json.Marshal(value)
		}
		formatted := FormatSize(magnitude)
		if value < 0 {
			formatted = "-" + formatted
		}
		return json.Marshal(formatted)
	})
}

// SizeUnmarshalFunc constructs an opt-in unmarshaler for integer byte counts.
// Pass it to json.WithUnmarshalers. It accepts JSON integers and size strings
// with SI or binary suffixes, optional signs, and checked integer ranges.
// Fractional bytes are truncated. Lowercase "m" (milli) is unsupported.
func SizeUnmarshalFunc[T sizeInteger]() *json.Unmarshalers {
	return json.UnmarshalFunc(func(data []byte, dst *T) error {
		var value T
		if len(data) == 0 || data[0] != '"' {
			if err := json.Unmarshal(data, &value); err != nil {
				return err
			}
			*dst = value
			return nil
		}
		var text string
		if err := json.Unmarshal(data, &text); err != nil {
			return err
		}
		input := strings.TrimSpace(text)
		input, negative := strings.CutPrefix(input, "-")
		if negative && ^T(0) >= 0 {
			return fmt.Errorf("negative size %q for %T", text, value)
		}
		if !negative {
			input = strings.TrimPrefix(input, "+")
		}
		magnitude, err := ParseSize(input, 64)
		if err != nil {
			return fmt.Errorf("invalid size %q: %w", text, err)
		}
		value = T(magnitude)
		if negative {
			value = -value
			if value > 0 || -uint64(value) != magnitude {
				return fmt.Errorf("size %q overflows %T", text, value)
			}
		} else if value < 0 || uint64(value) != magnitude {
			return fmt.Errorf("size %q overflows %T", text, value)
		}
		*dst = value
		return nil
	})
}

// ParseSize parses an unsigned byte size, truncating fractional bytes.
// bitSize selects a width from 1 through 64; 0 uses the native uint width.
func ParseSize(s string, bitSize int) (uint64, error) {
	if bitSize == 0 {
		bitSize = strconv.IntSize
	}
	if bitSize < 0 || bitSize > 64 {
		return 0, fmt.Errorf("invalid bit size %d", bitSize)
	}
	if strings.HasPrefix(s, "-") {
		return 0, strconv.ErrSyntax
	}
	number := strings.TrimRightFunc(s, func(r rune) bool {
		return unicode.IsLetter(r) || unicode.IsSpace(r)
	})
	suffix := strings.TrimSpace(s[len(number):])
	if suffix == "m" {
		return 0, fmt.Errorf("unsupported milli suffix %q", suffix)
	}
	suffix = strings.TrimSuffix(strings.ToUpper(suffix), "B")
	number = strings.ReplaceAll(number, "_", "")
	if suffix == "" && !strings.Contains(number, ".") {
		return strconv.ParseUint(number, 10, bitSize)
	}
	value, err := strconv.ParseFloat(number, 64)
	if err != nil {
		return 0, err
	}
	if suffix != "" {
		suffix, binary := strings.CutSuffix(suffix, "I")
		exponent := strings.Index("KMGTPE", suffix) + 1
		if exponent == 0 || len(suffix) != 1 {
			return 0, strconv.ErrSyntax
		}
		base := 1000.0
		if binary {
			base = 1024
		}
		value *= math.Pow(base, float64(exponent))
	}
	if value >= math.Ldexp(1, bitSize) {
		return uint64(1) << bitSize, strconv.ErrRange
	}
	return uint64(value), nil
}

// ParseSSize parses a signed byte size, truncating fractional bytes toward zero.
// It accepts an optional sign. bitSize selects a width from 1 through 64;
// 0 uses the native int width.
func ParseSSize(s string, bitSize int) (int64, error) {
	if bitSize == 0 {
		bitSize = strconv.IntSize
	}
	if bitSize < 0 || bitSize > 64 {
		return 0, fmt.Errorf("invalid bit size %d", bitSize)
	}
	input, negative := strings.CutPrefix(s, "-")
	if !negative {
		input = strings.TrimPrefix(input, "+")
	}
	limit := uint64(1) << (bitSize - 1)
	n, err := ParseSize(input, bitSize)
	if err != nil {
		return int64(min(n, limit-1)), err // #nosec G115
	}
	if !negative && n >= limit {
		return int64(limit - 1), strconv.ErrRange // #nosec G115
	}
	if negative && n > limit {
		return -int64(limit), strconv.ErrRange // #nosec G115
	}
	value := int64(n) // #nosec G115
	if negative {
		value = -value
	}
	return value, nil
}

func FormatSize(n uint64) string {
	var decimal, binary [32]byte
	best := strconv.AppendUint(decimal[:0], n, 10)
	zeros := 0
	for i := len(best) - 1; i > 0 && best[i] == '0'; i-- {
		zeros++
	}
	if exp := zeros / 3; exp > 0 {
		best = append(best[:len(best)-3*exp], "kMGTPE"[exp-1], 'B')
	}
	if n != 0 && n&1023 == 0 {
		b := binary[:0]
		exp := bits.TrailingZeros64(n) / 10
		b = strconv.AppendUint(b, n>>(10*exp), 10)
		b = append(b, "KMGTPE"[exp-1], 'i', 'B')
		if len(b) <= len(best) {
			best = b
		}
	}
	return string(best)
}

// FormatSSize formats a signed byte size using the same notation as FormatSize.
func FormatSSize(n int64) string {
	if n < 0 {
		return "-" + FormatSize(-uint64(n)) // #nosec G115
	}
	return FormatSize(uint64(n))
}
