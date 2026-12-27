// Package iana looks up entries of the IANA Language Subtag Registry, as
// bundled in langtag/data.
package iana

import (
	"strings"

	"github.com/coreyhaines31/go-language-tags/internal/ascii"
	"github.com/coreyhaines31/go-language-tags/langtag/data"
)

// Record is one entry of the registry.
type Record struct {
	// Kind is "language", "extlang", "script", "region", "variant",
	// "grandfathered" or "redundant".
	Kind string
	// Subtag is the subtag in canonical case, or the whole tag for
	// grandfathered and redundant entries.
	Subtag string
	// Description is the registry's first Description.
	Description string
	// Preferred is the Preferred-Value, or "" when there is none.
	Preferred  string
	Deprecated bool
	// SuppressScript (languages only) is the script that should usually be
	// left out, such as Latn for en.
	SuppressScript string
	// Macrolanguage (languages only) is the macrolanguage this language
	// belongs to, such as zh for cmn.
	Macrolanguage string
	// Prefixes (extlangs and variants) are the prefixes the subtag is
	// registered for.
	Prefixes []string
	// PrivateUse is true for subtags in the private-use ranges qaa..qtz,
	// Qaaa..Qabx, AA, QM..QZ, XA..XZ and ZZ.
	PrivateUse bool
}

// FileDate returns the registry's File-Date for the bundled data.
func FileDate() string { return data.IANAFileDate() }

// FindLanguage looks up a primary language subtag such as "en" or "iw" (any case).
func FindLanguage(code string) (Record, bool) {
	c := ascii.Lower(code)
	if len(c) == 3 && c[0] == 'q' && c[1] >= 'a' && c[1] <= 't' && isLowerAlpha(c) {
		return Record{Kind: "language", Subtag: c, Description: "Private use", PrivateUse: true}, true
	}
	row, ok := data.Find(data.IANALanguages, c)
	if !ok {
		return Record{}, false
	}
	return Record{
		Kind:           "language",
		Subtag:         c,
		Description:    f(row, 1),
		Preferred:      f(row, 2),
		SuppressScript: f(row, 3),
		Macrolanguage:  f(row, 4),
		Deprecated:     f(row, 5) == "d",
	}, true
}

// FindExtlang looks up an extended language subtag such as "yue" (any case).
func FindExtlang(code string) (Record, bool) {
	c := ascii.Lower(code)
	row, ok := data.Find(data.IANAExtlangs, c)
	if !ok {
		return Record{}, false
	}
	return Record{
		Kind:        "extlang",
		Subtag:      c,
		Description: f(row, 1),
		Preferred:   f(row, 2),
		Prefixes:    []string{f(row, 3)},
		Deprecated:  f(row, 4) == "d",
	}, true
}

// FindScript looks up a script subtag such as "Latn" (any case).
func FindScript(code string) (Record, bool) {
	c := ascii.Title(code)
	if len(c) == 4 && c[0] == 'Q' && c[1] == 'a' && isLowerAlpha(c[1:]) && (c[2] == 'a' || (c[2] == 'b' && c[3] <= 'x')) {
		return Record{Kind: "script", Subtag: c, Description: "Private use", PrivateUse: true}, true
	}
	row, ok := data.Find(data.IANAScripts, c)
	if !ok {
		return Record{}, false
	}
	return Record{Kind: "script", Subtag: c, Description: f(row, 1), Preferred: f(row, 2), Deprecated: f(row, 3) == "d"}, true
}

// FindRegion looks up a region subtag such as "US" or "419" (any case).
func FindRegion(code string) (Record, bool) {
	c := ascii.Upper(code)
	if len(c) == 2 && ((c[0] == 'Q' && c[1] >= 'M' && c[1] <= 'Z') || (c[0] == 'X' && c[1] >= 'A' && c[1] <= 'Z')) {
		return Record{Kind: "region", Subtag: c, Description: "Private use", PrivateUse: true}, true
	}
	row, ok := data.Find(data.IANARegions, c)
	if !ok {
		return Record{}, false
	}
	return Record{
		Kind:        "region",
		Subtag:      c,
		Description: f(row, 1),
		Preferred:   f(row, 2),
		Deprecated:  f(row, 3) == "d",
		PrivateUse:  c == "AA" || c == "ZZ",
	}, true
}

// FindVariant looks up a variant subtag such as "1901" or "fonipa" (any case).
func FindVariant(code string) (Record, bool) {
	c := ascii.Lower(code)
	row, ok := data.Find(data.IANAVariants, c)
	if !ok {
		return Record{}, false
	}
	prefixes := []string{}
	if p := f(row, 3); p != "" {
		prefixes = strings.Split(p, " ")
	}
	return Record{Kind: "variant", Subtag: c, Description: f(row, 1), Preferred: f(row, 2), Prefixes: prefixes, Deprecated: f(row, 4) == "d"}, true
}

// FindLegacy looks up a whole grandfathered or redundant tag such as
// "i-klingon" or "zh-Hant" (any case).
func FindLegacy(tag string) (Record, bool) {
	row, ok := data.Find(data.IANALegacy, ascii.Lower(tag))
	if !ok {
		return Record{}, false
	}
	kind := "redundant"
	if f(row, 2) == "g" {
		kind = "grandfathered"
	}
	return Record{Kind: kind, Subtag: f(row, 1), Description: f(row, 3), Preferred: f(row, 4), Deprecated: f(row, 5) == "d"}, true
}

func f(row string, i int) string { return data.Field(row, i) }

func isLowerAlpha(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 'a' || s[i] > 'z' {
			return false
		}
	}
	return true
}
