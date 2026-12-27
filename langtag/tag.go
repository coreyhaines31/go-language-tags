package langtag

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/coreyhaines31/go-language-tags/internal/ascii"
	"github.com/coreyhaines31/go-language-tags/langtag/iana"
)

// MaxTagLen is the longest tag Parse accepts, in bytes. RFC 5646 sets no
// limit but asks implementations to handle at least 35 characters; 255 leaves
// room for long extension and private-use sequences.
const MaxTagLen = 255

// Kind says which production of the RFC 5646 grammar a tag matched.
type Kind int

const (
	// LangTag is a normal tag: language, then optional extlangs, script,
	// region, variants, extensions and private use.
	LangTag Kind = iota
	// PrivateUse is a tag made only of private-use subtags, such as x-private.
	PrivateUse
	// Grandfathered is one of the 26 grandfathered tags in the IANA
	// registry, such as i-klingon.
	Grandfathered
)

// String returns "langtag", "privateuse" or "grandfathered".
func (k Kind) String() string {
	switch k {
	case LangTag:
		return "langtag"
	case PrivateUse:
		return "privateuse"
	case Grandfathered:
		return "grandfathered"
	}
	return fmt.Sprintf("Kind(%d)", int(k))
}

// Extension is an extension sequence: a singleton such as "u" and the
// subtags after it.
type Extension struct {
	Singleton string
	Subtags   []string
}

// Tag is a parsed language tag. Every subtag is stored in the case RFC 5646
// recommends: lowercase language, extlangs and variants, title-case script,
// uppercase region, and lowercase extensions and private use. Empty strings
// and empty lists mean the tag has no such subtag.
type Tag struct {
	Kind       Kind
	Language   string
	Extlangs   []string
	Script     string
	Region     string
	Variants   []string
	Extensions []Extension
	// PrivateUse holds the subtags after "x", without the "x".
	PrivateUse []string
	// Grandfathered is, for a grandfathered tag, the tag as the IANA
	// registry writes it.
	Grandfathered string
}

// Problem says why a tag is not well-formed.
type Problem int

// The problems Parse reports.
const (
	Empty Problem = iota
	TooLong
	BadCharacter
	EmptySubtag
	SubtagTooLong
	BadLanguage
	UnexpectedSubtag
	DuplicateVariant
	DuplicateSingleton
	EmptyExtension
	EmptyPrivateUse
)

var problemCodes = [...]string{
	Empty:              "empty",
	TooLong:            "too_long",
	BadCharacter:       "bad_character",
	EmptySubtag:        "empty_subtag",
	SubtagTooLong:      "subtag_too_long",
	BadLanguage:        "bad_language",
	UnexpectedSubtag:   "unexpected_subtag",
	DuplicateVariant:   "duplicate_variant",
	DuplicateSingleton: "duplicate_singleton",
	EmptyExtension:     "empty_extension",
	EmptyPrivateUse:    "empty_private_use",
}

// Code returns a stable snake_case code for the problem, for JSON output and
// logs, such as "bad_character".
func (p Problem) Code() string {
	if p >= 0 && int(p) < len(problemCodes) {
		return problemCodes[p]
	}
	return fmt.Sprintf("Problem(%d)", int(p))
}

// String returns the same as Code.
func (p Problem) String() string { return p.Code() }

// BadTag is the error Parse returns for a malformed tag.
type BadTag struct {
	Problem Problem
	// Subtag is the subtag or character at fault, or "" when the whole tag
	// is at fault.
	Subtag string
	// Index is the byte offset in the input where Subtag starts.
	Index int
}

// Error returns a one-line English explanation of the failure.
func (e *BadTag) Error() string {
	s := e.Subtag
	switch e.Problem {
	case Empty:
		return "the tag is empty"
	case TooLong:
		return fmt.Sprintf("the tag is longer than %d characters", MaxTagLen)
	case BadCharacter:
		if s == "_" {
			return fmt.Sprintf("'_' at offset %d is not allowed; separate subtags with '-'", e.Index)
		}
		return fmt.Sprintf("character '%s' at offset %d is not allowed; use ASCII letters, digits and '-'", s, e.Index)
	case EmptySubtag:
		return fmt.Sprintf("empty subtag at offset %d (two '-' in a row, or a '-' at either end)", e.Index)
	case SubtagTooLong:
		return fmt.Sprintf("subtag '%s' is longer than 8 characters", s)
	case BadLanguage:
		return fmt.Sprintf("'%s' is not a language subtag (2 to 8 letters) or 'x'", s)
	case UnexpectedSubtag:
		return fmt.Sprintf("subtag '%s' at offset %d is out of place", s, e.Index)
	case DuplicateVariant:
		return fmt.Sprintf("variant '%s' appears twice", s)
	case DuplicateSingleton:
		return fmt.Sprintf("extension '%s' appears twice", s)
	case EmptyExtension:
		return fmt.Sprintf("extension '%s' has no subtags", s)
	case EmptyPrivateUse:
		return "'x' has no private-use subtags after it"
	}
	return e.Problem.Code()
}

// Parse parses a BCP 47 language tag (RFC 5646) into its subtags.
//
// Matching is case-insensitive and the result is stored in canonical case,
// but no registry mapping is applied: Parse("iw") keeps "iw". Use
// Canonicalize for that. Separators must be '-'; "en_US" is refused.
// Duplicate variants or extension singletons are refused, as RFC 5646
// section 2.2.9 requires of valid tags.
//
// The error is always a *BadTag.
func Parse(input string) (Tag, error) {
	if input == "" {
		return Tag{}, &BadTag{Problem: Empty}
	}
	if len(input) > MaxTagLen {
		return Tag{}, &BadTag{Problem: TooLong}
	}
	for i := 0; i < len(input); i++ {
		if b := input[i]; !isAlnum(b) && b != '-' {
			end := i + 1
			for end < len(input) && !utf8.RuneStart(input[end]) {
				end++
			}
			return Tag{}, &BadTag{Problem: BadCharacter, Subtag: input[i:end], Index: i}
		}
	}
	lower := ascii.Lower(input)
	parts := strings.Split(lower, "-")
	offsets := make([]int, len(parts))
	at := 0
	for i, p := range parts {
		offsets[i] = at
		if p == "" {
			return Tag{}, &BadTag{Problem: EmptySubtag, Index: at}
		}
		if len(p) > 8 {
			return Tag{}, &BadTag{Problem: SubtagTooLong, Subtag: p, Index: at}
		}
		at += len(p) + 1
	}
	if gf := grandfatheredForm(lower); gf != "" {
		// Regular grandfathered tags such as zh-hakka also fit the langtag
		// grammar; keep their subtags too. Irregular ones such as i-klingon do not.
		t, err := parseParts(parts, offsets)
		if err != nil {
			t = Tag{}
		}
		t.Kind = Grandfathered
		t.Grandfathered = gf
		return t, nil
	}
	return parseParts(parts, offsets)
}

// parseParts parses the lowercase, non-empty subtags of a tag that is not
// grandfathered.
func parseParts(parts []string, offsets []int) (Tag, error) {
	n := len(parts)
	first := parts[0]
	if first == "x" {
		pu, err := privateUseAfter(parts, offsets, 0)
		if err != nil {
			return Tag{}, err
		}
		return Tag{Kind: PrivateUse, PrivateUse: pu}, nil
	}
	if len(first) < 2 || !isAlpha(first) {
		return Tag{}, &BadTag{Problem: BadLanguage, Subtag: first, Index: 0}
	}
	t := Tag{Language: first}
	i := 1
	if len(first) <= 3 {
		for i < n && len(t.Extlangs) < 3 && len(parts[i]) == 3 && isAlpha(parts[i]) {
			t.Extlangs = append(t.Extlangs, parts[i])
			i++
		}
	}
	if i < n && len(parts[i]) == 4 && isAlpha(parts[i]) {
		t.Script = ascii.Title(parts[i])
		i++
	}
	if i < n && ((len(parts[i]) == 2 && isAlpha(parts[i])) || (len(parts[i]) == 3 && isDigits(parts[i]))) {
		t.Region = ascii.Upper(parts[i])
		i++
	}
	for i < n && isVariant(parts[i]) {
		if slices.Contains(t.Variants, parts[i]) {
			return Tag{}, &BadTag{Problem: DuplicateVariant, Subtag: parts[i], Index: offsets[i]}
		}
		t.Variants = append(t.Variants, parts[i])
		i++
	}
	for i < n && len(parts[i]) == 1 && parts[i] != "x" {
		singleton := parts[i]
		for _, e := range t.Extensions {
			if e.Singleton == singleton {
				return Tag{}, &BadTag{Problem: DuplicateSingleton, Subtag: singleton, Index: offsets[i]}
			}
		}
		start := i
		i++
		var subtags []string
		for i < n && len(parts[i]) >= 2 {
			subtags = append(subtags, parts[i])
			i++
		}
		if len(subtags) == 0 {
			return Tag{}, &BadTag{Problem: EmptyExtension, Subtag: singleton, Index: offsets[start]}
		}
		t.Extensions = append(t.Extensions, Extension{Singleton: singleton, Subtags: subtags})
	}
	if i < n && parts[i] == "x" {
		pu, err := privateUseAfter(parts, offsets, i)
		if err != nil {
			return Tag{}, err
		}
		t.PrivateUse = pu
		i = n
	}
	if i < n {
		return Tag{}, &BadTag{Problem: UnexpectedSubtag, Subtag: parts[i], Index: offsets[i]}
	}
	return t, nil
}

// privateUseAfter returns the private-use subtags after the "x" at parts[x];
// there must be at least one.
func privateUseAfter(parts []string, offsets []int, x int) ([]string, error) {
	if x+1 >= len(parts) {
		return nil, &BadTag{Problem: EmptyPrivateUse, Subtag: "x", Index: offsets[x]}
	}
	return slices.Clone(parts[x+1:]), nil
}

// grandfatheredForm returns the registered form of lower when it is a
// grandfathered tag, else "".
func grandfatheredForm(lower string) string {
	if r, ok := iana.FindLegacy(lower); ok && r.Kind == "grandfathered" {
		return r.Subtag
	}
	return ""
}

// String formats the tag with canonical case, without applying any registry
// mapping.
func (t Tag) String() string {
	if t.Kind == Grandfathered {
		return t.Grandfathered
	}
	var parts []string
	if t.Language != "" {
		parts = append(parts, t.Language)
	}
	parts = append(parts, t.Extlangs...)
	if t.Script != "" {
		parts = append(parts, t.Script)
	}
	if t.Region != "" {
		parts = append(parts, t.Region)
	}
	parts = append(parts, t.Variants...)
	for _, e := range t.Extensions {
		parts = append(parts, e.Singleton)
		parts = append(parts, e.Subtags...)
	}
	if len(t.PrivateUse) > 0 {
		parts = append(parts, "x")
		parts = append(parts, t.PrivateUse...)
	}
	return strings.Join(parts, "-")
}

// Equal reports whether two tags have the same kind and subtags.
func (t Tag) Equal(u Tag) bool {
	return t.Kind == u.Kind &&
		t.Language == u.Language &&
		slices.Equal(t.Extlangs, u.Extlangs) &&
		t.Script == u.Script &&
		t.Region == u.Region &&
		slices.Equal(t.Variants, u.Variants) &&
		slices.EqualFunc(t.Extensions, u.Extensions, func(a, b Extension) bool {
			return a.Singleton == b.Singleton && slices.Equal(a.Subtags, b.Subtags)
		}) &&
		slices.Equal(t.PrivateUse, u.PrivateUse) &&
		t.Grandfathered == u.Grandfathered
}

// IsWellFormed reports whether input is a well-formed BCP 47 tag.
func IsWellFormed(input string) bool {
	_, err := Parse(input)
	return err == nil
}

// TitleCase uppercases the first ASCII letter of s and lowercases the rest:
// "latn" -> "Latn".
func TitleCase(s string) string { return ascii.Title(s) }

func isAlnum(b byte) bool {
	return 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z' || '0' <= b && b <= '9'
}

func isAlpha(s string) bool {
	for i := 0; i < len(s); i++ {
		if b := s[i]; !('a' <= b && b <= 'z' || 'A' <= b && b <= 'Z') {
			return false
		}
	}
	return true
}

func isDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// isVariant reports whether s is 5*8alphanum / (DIGIT 3alphanum); the caller
// checked the characters.
func isVariant(s string) bool {
	return len(s) >= 5 || (len(s) == 4 && s[0] >= '0' && s[0] <= '9')
}
