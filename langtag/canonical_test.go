package langtag

import (
	"slices"
	"testing"
)

func canon(s string) string {
	c, err := CanonicalString(s)
	if err != nil {
		return "<malformed>"
	}
	return c
}

func checkCanon(t *testing.T, cases map[string]string) {
	t.Helper()
	for in, want := range cases {
		if got := canon(in); got != want {
			t.Errorf("CanonicalString(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCanonicalCase(t *testing.T) {
	checkCanon(t, map[string]string{
		"EN-latn-us":     "en-Latn-US",
		"zh-hant-tw":     "zh-Hant-TW",
		"SR-LATN-RS":     "sr-Latn-RS",
		"es-419":         "es-419",
		"DE-ch-1901":     "de-CH-1901",
		"en-us-X-TWAIN":  "en-US-x-twain",
		"X-Private":      "x-private",
		"az-Latn-x-LATN": "az-Latn-x-latn",
	})
}

func TestReplacesDeprecatedLanguageSubtags(t *testing.T) {
	checkCanon(t, map[string]string{
		"iw":    "he",
		"iw-IL": "he-IL",
		"in":    "id",
		"ji":    "yi",
		"jw":    "jv",
		"mo":    "ro",
		// no and sh have no Preferred-Value and stay.
		"no": "no",
		"sh": "sh",
	})
}

func TestReplacesGrandfatheredTags(t *testing.T) {
	checkCanon(t, map[string]string{
		"zh-hakka":   "hak",
		"zh-guoyu":   "cmn",
		"zh-min-nan": "nan",
		"i-klingon":  "tlh",
		"art-lojban": "jbo",
		"no-bok":     "nb",
		"en-GB-oed":  "en-GB-oxendict",
		"sgn-BE-FR":  "sfb",
	})
}

func TestKeepsGrandfatheredTagsWithoutAPreferredValue(t *testing.T) {
	checkCanon(t, map[string]string{
		"i-default":   "i-default",
		"zh-min":      "zh-min",
		"I-ENOCHIAN":  "i-enochian",
		"cel-gaulish": "cel-gaulish",
		"i-mingo":     "i-mingo",
	})
}

func TestReplacesRedundantTagsAndKeepsWhatFollows(t *testing.T) {
	checkCanon(t, map[string]string{
		"sgn-BR":              "bzs",
		"zh-cmn-Hans":         "cmn-Hans",
		"sgn-US-u-co-phonebk": "ase-u-co-phonebk",
		"sgn-US-x-mine":       "ase-x-mine",
		// Redundant tags without a Preferred-Value are already canonical.
		"zh-Hant": "zh-Hant",
	})
}

func TestReplacesExtlangsWithTheirPreferredLanguage(t *testing.T) {
	checkCanon(t, map[string]string{
		"zh-yue":    "yue",
		"zh-yue-HK": "yue-HK",
		"ar-aao":    "aao",
		// An extlang under the wrong prefix is left alone.
		"en-yue": "en-yue",
	})
}

func TestReplacesDeprecatedRegionsAndVariants(t *testing.T) {
	checkCanon(t, map[string]string{
		"my-BU":          "my-MM",
		"de-DD":          "de-DE",
		"pt-TP":          "pt-TL",
		"fr-FX":          "fr-FR",
		"sw-ZR":          "sw-CD",
		"ar-YD":          "ar-YE",
		"ja-Latn-heploc": "ja-Latn-alalc97",
		// The replacement is not added twice.
		"ja-Latn-alalc97-heploc": "ja-Latn-alalc97",
	})
}

func TestOrdersExtensionsBySingleton(t *testing.T) {
	checkCanon(t, map[string]string{
		"en-u-ca-gregory-a-foo":   "en-a-foo-u-ca-gregory",
		"en-z-zz-t-tt-b-bb-x-q-a": "en-b-bb-t-tt-z-zz-x-q-a",
		// Subtags inside an extension keep their order.
		"de-u-nu-latn-co-phonebk": "de-u-nu-latn-co-phonebk",
	})
}

func TestReportsEachChange(t *testing.T) {
	c := Canonicalize(mustParse(t, "iw-u-nu-hebr-a-b1"))
	want := []Change{
		{Kind: "language", From: "iw", To: "he"},
		{Kind: "extension_order", From: "u-a", To: "a-u"},
	}
	if c.Tag.String() != "he-a-b1-u-nu-hebr" || !slices.Equal(c.Changes, want) {
		t.Errorf("got %q %+v", c.Tag.String(), c.Changes)
	}
	g := Canonicalize(mustParse(t, "zh-hakka"))
	if !slices.Equal(g.Changes, []Change{{Kind: "grandfathered", From: "zh-hakka", To: "hak"}}) {
		t.Errorf("zh-hakka changes = %+v", g.Changes)
	}
	// zh-yue alone is a redundant tag; with a region it is not, so the
	// extlang rule replaces it.
	r := Canonicalize(mustParse(t, "zh-yue"))
	if !slices.Equal(r.Changes, []Change{{Kind: "redundant", From: "zh-yue", To: "yue"}}) {
		t.Errorf("zh-yue changes = %+v", r.Changes)
	}
	e := Canonicalize(mustParse(t, "zh-yue-HK"))
	if !slices.Equal(e.Changes, []Change{{Kind: "extlang", From: "zh-yue", To: "yue"}}) {
		t.Errorf("zh-yue-HK changes = %+v", e.Changes)
	}
	v := Canonicalize(mustParse(t, "ja-Latn-alalc97-heploc"))
	if !slices.Equal(v.Changes, []Change{{Kind: "variant", From: "heploc", To: "alalc97"}}) {
		t.Errorf("ja-Latn-alalc97-heploc changes = %+v", v.Changes)
	}
	if none := Canonicalize(mustParse(t, "en-US")); len(none.Changes) != 0 {
		t.Errorf("en-US changes = %+v", none.Changes)
	}
}

func TestCanonicalizeLeavesItsInputAlone(t *testing.T) {
	in := mustParse(t, "zh-yue-u-nu-hans-a-foo")
	before := in.String()
	_ = Canonicalize(in)
	if in.String() != before {
		t.Errorf("input changed to %q", in.String())
	}
}

func TestCanonicalRefusesMalformedTags(t *testing.T) {
	checkCanon(t, map[string]string{
		"en--US": "<malformed>",
		"en_US":  "<malformed>",
	})
}
