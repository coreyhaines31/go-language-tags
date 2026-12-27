package langtag

import "testing"

type nameCase struct {
	code, want string
	ok         bool
}

func checkNames(t *testing.T, fn string, f func(string) (string, bool), cases []nameCase) {
	t.Helper()
	for _, c := range cases {
		got, ok := f(c.code)
		if got != c.want || ok != c.ok {
			t.Errorf("%s(%q) = %q, %v; want %q, %v", fn, c.code, got, ok, c.want, c.ok)
		}
	}
}

func TestNamesLanguages(t *testing.T) {
	checkNames(t, "LanguageName", LanguageName, []nameCase{
		{"en", "English", true},
		{"FR", "French", true},
		{"de", "German", true},
		{"es", "Spanish", true},
		{"zh", "Chinese", true},
		{"ja", "Japanese", true},
		{"ar", "Arabic", true},
		{"hi", "Hindi", true},
		{"sr", "Serbian", true},
		{"he", "Hebrew", true},
		{"yue", "Cantonese", true},
		// CLDR has no English name for aaa; the IANA registry calls it Ghotuo.
		{"aaa", "Ghotuo", true},
		{"qaa", "Private use", true},
		{"zzz", "", false},
	})
}

func TestNamesScripts(t *testing.T) {
	checkNames(t, "ScriptName", ScriptName, []nameCase{
		{"Latn", "Latin", true},
		{"cyrl", "Cyrillic", true},
		{"Arab", "Arabic", true},
		{"Hans", "Simplified", true},
		{"Hant", "Traditional", true},
		{"Deva", "Devanagari", true},
		{"Zzzz", "Unknown Script", true},
		{"Abcd", "", false},
	})
}

func TestNamesRegionsAndVariants(t *testing.T) {
	checkNames(t, "RegionName", RegionName, []nameCase{
		{"us", "United States", true},
		{"TW", "Taiwan", true},
		{"RS", "Serbia", true},
		{"419", "Latin America", true},
		{"001", "world", true},
		{"QQ", "Private use", true},
		{"AB", "", false},
	})
	checkNames(t, "VariantName", VariantName, []nameCase{
		{"1901", "Traditional German orthography", true},
		// CLDR has no name for alalc97; the IANA registry has one.
		{"ALALC97", "ALA-LC Romanization, 1997 edition", true},
		{"abcde", "", false},
	})
}

func TestBuildsDisplayNames(t *testing.T) {
	for in, want := range map[string]string{
		"sr-Latn-RS":        "Serbian (Latin, Serbia)",
		"zh-Hant-TW":        "Chinese (Traditional, Taiwan)",
		"de-CH-1901":        "German (Switzerland, Traditional German orthography)",
		"en":                "English",
		"x-private":         "Private use",
		"i-klingon":         "Klingon",
		"zzz-ZZ":            "zzz (Unknown Region)",
		"zzz-Abcd-AB-abcde": "zzz (Abcd, AB, abcde)",
	} {
		if got := DisplayName(mustParse(t, in)); got != want {
			t.Errorf("DisplayName(%q) = %q, want %q", in, got, want)
		}
	}
}
