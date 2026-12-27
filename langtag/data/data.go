// Package data holds the IANA Language Subtag Registry and Unicode CLDR
// tables that langtag looks subtags up in, and the binary search over them.
//
// Each table is a file in this directory, embedded into the binary: one row per
// line, fields separated by tabs, rows sorted by their first field in byte
// order. tools/gen_data.py writes them. The sources and licenses of the data
// are recorded in NOTICE and DATA-LICENSE next to the files.
package data

import (
	_ "embed"
	"strings"
)

// IANA Language Subtag Registry tables.
var (
	// IANALanguages: subtag, description, preferred value, suppress-script,
	// macrolanguage, flags (d = deprecated).
	//go:embed iana-languages.tsv
	IANALanguages string

	// IANAExtlangs: subtag, description, preferred value, prefix, flags.
	//go:embed iana-extlangs.tsv
	IANAExtlangs string

	// IANAScripts: subtag, description, preferred value, flags.
	//go:embed iana-scripts.tsv
	IANAScripts string

	// IANARegions: subtag, description, preferred value, flags.
	//go:embed iana-regions.tsv
	IANARegions string

	// IANAVariants: subtag, description, preferred value, space-separated
	// prefixes, flags.
	//go:embed iana-variants.tsv
	IANAVariants string

	// IANALegacy: grandfathered and redundant tags: lowercase tag, registered
	// tag, kind (g or r), description, preferred value, flags.
	//go:embed iana-legacy.tsv
	IANALegacy string
)

// Unicode CLDR tables.
var (
	// CLDRLanguageNames: English language names: code, name.
	//go:embed cldr-language-names.tsv
	CLDRLanguageNames string

	// CLDRScriptNames: English script names: code, name.
	//go:embed cldr-script-names.tsv
	CLDRScriptNames string

	// CLDRRegionNames: English region names: code, name.
	//go:embed cldr-region-names.tsv
	CLDRRegionNames string

	// CLDRVariantNames: English variant names: lowercase code, name.
	//go:embed cldr-variant-names.tsv
	CLDRVariantNames string

	// CLDRLikelySubtags: source tag, maximized tag (BCP 47 syntax, canonical case).
	//go:embed cldr-likely-subtags.tsv
	CLDRLikelySubtags string
)

// Versions: "cldr" and "iana" rows with the CLDR release and registry File-Date.
//
//go:embed versions.tsv
var Versions string

// IANAFileDate returns the File-Date of the bundled IANA registry.
func IANAFileDate() string { return version("iana") }

// CLDRVersion returns the Unicode CLDR release the names and likely subtags come from.
func CLDRVersion() string { return version("cldr") }

func version(key string) string {
	row, _ := Find(Versions, key)
	return Field(row, 1)
}

// Find returns the row whose first field is key in a table of tab-separated
// rows sorted by first field in byte order. It binary-searches the table in
// place: O(log n) row comparisons and no allocation.
func Find(table, key string) (string, bool) {
	lo, hi := 0, len(table)
	for lo < hi {
		mid := lo + (hi-lo)/2
		s := strings.LastIndexByte(table[:mid], '\n') + 1
		e := len(table)
		if i := strings.IndexByte(table[mid:], '\n'); i >= 0 {
			e = mid + i
		}
		if s == e {
			// An empty line, such as the end of the file after its last newline.
			if s == 0 {
				lo = e + 1
			} else {
				hi = s
			}
			continue
		}
		row := table[s:e]
		k := row
		if i := strings.IndexByte(row, '\t'); i >= 0 {
			k = row[:i]
		}
		switch {
		case k == key:
			return row, true
		case k < key:
			lo = e + 1
		default:
			hi = s
		}
	}
	return "", false
}

// Field returns the ith tab-separated field of row, or "" when the row has
// fewer fields.
func Field(row string, i int) string {
	for n := 0; ; n++ {
		j := strings.IndexByte(row, '\t')
		if n == i {
			if j < 0 {
				return row
			}
			return row[:j]
		}
		if j < 0 {
			return ""
		}
		row = row[j+1:]
	}
}
