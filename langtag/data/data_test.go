package data

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// tables maps each data file to its embedded copy.
var tables = map[string]*string{
	"iana-languages.tsv":      &IANALanguages,
	"iana-extlangs.tsv":       &IANAExtlangs,
	"iana-scripts.tsv":        &IANAScripts,
	"iana-regions.tsv":        &IANARegions,
	"iana-variants.tsv":       &IANAVariants,
	"iana-legacy.tsv":         &IANALegacy,
	"cldr-language-names.tsv": &CLDRLanguageNames,
	"cldr-script-names.tsv":   &CLDRScriptNames,
	"cldr-region-names.tsv":   &CLDRRegionNames,
	"cldr-variant-names.tsv":  &CLDRVariantNames,
	"cldr-likely-subtags.tsv": &CLDRLikelySubtags,
	"versions.tsv":            &Versions,
}

func TestEmbeddedCopiesMatchTheFiles(t *testing.T) {
	for name, embedded := range tables {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if string(b) != *embedded {
			t.Errorf("%s: embedded copy differs from the file", name)
		}
	}
}

func TestTablesAreSortedAndUnique(t *testing.T) {
	for name, table := range tables {
		if !strings.HasSuffix(*table, "\n") || strings.Contains(*table, "\n\n") || strings.Contains(*table, "\r") {
			t.Errorf("%s: want LF-terminated rows and no blank lines", name)
		}
		rows := strings.Split(strings.TrimSuffix(*table, "\n"), "\n")
		keys := make([]string, len(rows))
		for i, r := range rows {
			keys[i] = Field(r, 0)
		}
		if !sort.StringsAreSorted(keys) {
			t.Errorf("%s: rows are not sorted by first field", name)
		}
		for i := 1; i < len(keys); i++ {
			if keys[i] == keys[i-1] {
				t.Errorf("%s: duplicate key %q", name, keys[i])
			}
		}
		// Every row must be found by its own key.
		for _, k := range keys {
			if row, ok := Find(*table, k); !ok || Field(row, 0) != k {
				t.Errorf("%s: Find(%q) = %q, %v", name, k, row, ok)
			}
		}
	}
}

func TestRowCounts(t *testing.T) {
	want := map[string]int{
		"iana-languages.tsv":      8277,
		"iana-extlangs.tsv":       259,
		"iana-scripts.tsv":        224,
		"iana-regions.tsv":        303,
		"iana-variants.tsv":       142,
		"iana-legacy.tsv":         93,
		"cldr-language-names.tsv": 645,
		"cldr-script-names.tsv":   215,
		"cldr-region-names.tsv":   295,
		"cldr-variant-names.tsv":  55,
		"cldr-likely-subtags.tsv": 7868,
	}
	for name, n := range want {
		if got := strings.Count(*tables[name], "\n"); got != n {
			t.Errorf("%s: %d rows, want %d", name, got, n)
		}
	}
}

func TestVersions(t *testing.T) {
	if got := IANAFileDate(); got != "2026-12-19" {
		t.Errorf("IANAFileDate() = %q", got)
	}
	if got := CLDRVersion(); got != "49.1.0" {
		t.Errorf("CLDRVersion() = %q", got)
	}
}

func TestFindMisses(t *testing.T) {
	for _, k := range []string{"", "a", "zzzz", "en\t", "EN", "\xff"} {
		if row, ok := Find(IANALanguages, k); ok {
			t.Errorf("Find(%q) = %q, want no row", k, row)
		}
	}
	if _, ok := Find("", "en"); ok {
		t.Error("Find on an empty table found a row")
	}
}

func TestField(t *testing.T) {
	row := "aam\tAramanik\taas\t\t\td"
	cases := []struct {
		i    int
		want string
	}{{0, "aam"}, {1, "Aramanik"}, {2, "aas"}, {3, ""}, {4, ""}, {5, "d"}, {6, ""}, {9, ""}}
	for _, c := range cases {
		if got := Field(row, c.i); got != c.want {
			t.Errorf("Field(%d) = %q, want %q", c.i, got, c.want)
		}
	}
	if got := Field("only", 0); got != "only" {
		t.Errorf("Field(only, 0) = %q", got)
	}
}

// TestSameRecordsAsBlood compares every table with the raw strings in the
// Blood data files this data was converted from. Set BLOOD_LANGUAGE_TAGS to a
// checkout of github.com/coreyhaines31/blood-language-tags to run it.
func TestSameRecordsAsBlood(t *testing.T) {
	root := os.Getenv("BLOOD_LANGUAGE_TAGS")
	if root == "" {
		t.Skip("set BLOOD_LANGUAGE_TAGS to a blood-language-tags checkout to compare")
	}
	consts := map[string]string{}
	raw := regexp.MustCompile(`(?s)pub const (\w+): str = r#"\n(.*?)\n"#`)
	plain := regexp.MustCompile(`pub const (\w+): str = "([^"]*)"`)
	for _, f := range []string{"iana.blood", "cldr.blood"} {
		b, err := os.ReadFile(filepath.Join(root, "langtag", "data", f))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range raw.FindAllStringSubmatch(string(b), -1) {
			consts[m[1]] = m[2] + "\n"
		}
		for _, m := range plain.FindAllStringSubmatch(string(b), -1) {
			consts[m[1]] = m[2]
		}
	}
	want := map[string]string{
		"IANA_LANGUAGES":      IANALanguages,
		"IANA_EXTLANGS":       IANAExtlangs,
		"IANA_SCRIPTS":        IANAScripts,
		"IANA_REGIONS":        IANARegions,
		"IANA_VARIANTS":       IANAVariants,
		"IANA_LEGACY":         IANALegacy,
		"CLDR_LANGUAGE_NAMES": CLDRLanguageNames,
		"CLDR_SCRIPT_NAMES":   CLDRScriptNames,
		"CLDR_REGION_NAMES":   CLDRRegionNames,
		"CLDR_VARIANT_NAMES":  CLDRVariantNames,
		"CLDR_LIKELY_SUBTAGS": CLDRLikelySubtags,
		"IANA_FILE_DATE":      IANAFileDate(),
		"CLDR_VERSION":        CLDRVersion(),
	}
	for name, ours := range want {
		theirs, ok := consts[name]
		if !ok {
			t.Errorf("%s not found in the Blood data", name)
			continue
		}
		if theirs != ours {
			t.Errorf("%s differs from the Blood data", name)
		}
	}
	if len(consts) != len(want) {
		t.Errorf("the Blood data has %d constants, want %d", len(consts), len(want))
	}
}
