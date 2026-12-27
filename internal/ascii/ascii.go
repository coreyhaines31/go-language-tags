// Package ascii maps the case of ASCII letters and leaves every other byte
// alone. Language tags are ASCII; the Unicode case mapping of the strings
// package would turn some non-ASCII input, such as the Kelvin sign, into
// ASCII letters.
package ascii

// Lower maps A-Z to a-z.
func Lower(s string) string {
	return mapBytes(s, func(int, byte) bool { return false })
}

// Upper maps a-z to A-Z.
func Upper(s string) string {
	return mapBytes(s, func(int, byte) bool { return true })
}

// Title uppercases the first byte and lowercases the rest: "latn" -> "Latn".
func Title(s string) string {
	return mapBytes(s, func(i int, _ byte) bool { return i == 0 })
}

// mapBytes uppercases the letters for which upper returns true and
// lowercases the other letters.
func mapBytes(s string, upper func(int, byte) bool) string {
	var b []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		d := c
		if upper(i, c) {
			if 'a' <= c && c <= 'z' {
				d = c - 'a' + 'A'
			}
		} else if 'A' <= c && c <= 'Z' {
			d = c - 'A' + 'a'
		}
		if d != c {
			if b == nil {
				b = []byte(s)
			}
			b[i] = d
		}
	}
	if b == nil {
		return s
	}
	return string(b)
}
