package main

import (
	"strings"
	"unicode/utf8"
)

// toValidUTF8 replaces each maximal invalid byte sequence in s with U+FFFD,
// the "substitution of maximal subparts" practice of the Unicode Standard
// (section 3.9) and the WHATWG Encoding Standard. Command-line arguments
// are raw bytes on Unix; this is how the Blood CLI reads them, so an
// argument such as "a\xe2\x80b" gets one replacement character, not two.
func toValidUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r != utf8.RuneError || size > 1 {
			b.WriteString(s[i : i+size])
			i += size
			continue
		}
		b.WriteRune(utf8.RuneError)
		i += maximalSubpart(s[i:])
	}
	return b.String()
}

// maximalSubpart returns the length of the invalid sequence at the start of
// s: the lead byte and the continuation bytes that could still have begun a
// valid character (Unicode Table 3-7), at least 1.
func maximalSubpart(s string) int {
	n, lo, hi := 0, byte(0x80), byte(0xBF)
	switch c := s[0]; {
	case 0xC2 <= c && c <= 0xDF:
		n = 2
	case c == 0xE0:
		n, lo = 3, 0xA0
	case c == 0xED:
		n, hi = 3, 0x9F
	case 0xE1 <= c && c <= 0xEF:
		n = 3
	case c == 0xF0:
		n, lo = 4, 0x90
	case c == 0xF4:
		n, hi = 4, 0x8F
	case 0xF1 <= c && c <= 0xF3:
		n = 4
	default:
		return 1
	}
	i := 1
	for ; i < n && i < len(s); i++ {
		if s[i] < lo || s[i] > hi {
			break
		}
		lo, hi = 0x80, 0xBF
	}
	return i
}
