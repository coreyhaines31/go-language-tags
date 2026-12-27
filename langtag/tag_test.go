package langtag

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func mustParse(t *testing.T, s string) Tag {
	t.Helper()
	tag, err := Parse(s)
	if err != nil {
		t.Fatalf("Parse(%q): %v", s, err)
	}
	return tag
}

func badTag(t *testing.T, s string) *BadTag {
	t.Helper()
	_, err := Parse(s)
	var bt *BadTag
	if !errors.As(err, &bt) {
		t.Fatalf("Parse(%q) error = %v, want a *BadTag", s, err)
	}
	return bt
}

func TestParsesLanguageAndRegion(t *testing.T) {
	tag := mustParse(t, "en-US")
	if tag.Kind != LangTag || tag.Language != "en" || tag.Region != "US" || tag.Script != "" || tag.String() != "en-US" {
		t.Errorf("en-US = %+v", tag)
	}
}

func TestParsesLanguageAndScript(t *testing.T) {
	tag := mustParse(t, "zh-Hant")
	if tag.Language != "zh" || tag.Script != "Hant" || tag.Region != "" {
		t.Errorf("zh-Hant = %+v", tag)
	}
}

func TestParsesLanguageScriptAndRegion(t *testing.T) {
	for _, c := range []struct{ in, lang, script, region string }{
		{"zh-Hant-TW", "zh", "Hant", "TW"},
		{"sr-Latn-RS", "sr", "Latn", "RS"},
	} {
		tag := mustParse(t, c.in)
		if tag.Language != c.lang || tag.Script != c.script || tag.Region != c.region {
			t.Errorf("%s = %+v", c.in, tag)
		}
	}
}

func TestParsesANumericRegion(t *testing.T) {
	tag := mustParse(t, "es-419")
	if tag.Language != "es" || tag.Region != "419" {
		t.Errorf("es-419 = %+v", tag)
	}
}

func TestParsesAVariant(t *testing.T) {
	tag := mustParse(t, "de-CH-1901")
	if tag.Region != "CH" || !slices.Equal(tag.Variants, []string{"1901"}) || tag.String() != "de-CH-1901" {
		t.Errorf("de-CH-1901 = %+v", tag)
	}
}

func TestParsesPrivateUseAfterALanguage(t *testing.T) {
	tag := mustParse(t, "en-US-x-twain")
	if tag.Kind != LangTag || tag.Region != "US" || !slices.Equal(tag.PrivateUse, []string{"twain"}) || tag.String() != "en-US-x-twain" {
		t.Errorf("en-US-x-twain = %+v", tag)
	}
}

func TestParsesAPrivateUseOnlyTag(t *testing.T) {
	tag := mustParse(t, "x-private")
	if tag.Kind != PrivateUse || tag.Language != "" || !slices.Equal(tag.PrivateUse, []string{"private"}) || tag.String() != "x-private" {
		t.Errorf("x-private = %+v", tag)
	}
}

func TestParsesExtlangs(t *testing.T) {
	tag := mustParse(t, "zh-yue-HK")
	if tag.Language != "zh" || !slices.Equal(tag.Extlangs, []string{"yue"}) || tag.Region != "HK" {
		t.Errorf("zh-yue-HK = %+v", tag)
	}
	three := mustParse(t, "zh-yue-cmn-wuu")
	if !slices.Equal(three.Extlangs, []string{"yue", "cmn", "wuu"}) {
		t.Errorf("zh-yue-cmn-wuu = %+v", three)
	}
	// A 4-letter language takes no extlangs: "abc" would be out of place.
	if four := mustParse(t, "abcd-Latn"); len(four.Extlangs) != 0 || four.Script != "Latn" {
		t.Errorf("abcd-Latn = %+v", four)
	}
}

func TestParsesExtensionsInOrderOfAppearance(t *testing.T) {
	tag := mustParse(t, "de-u-co-phonebk-a-foo-x-a-b")
	want := []Extension{{"u", []string{"co", "phonebk"}}, {"a", []string{"foo"}}}
	if !tag.Equal(Tag{Language: "de", Extensions: want, PrivateUse: []string{"a", "b"}}) {
		t.Errorf("de-u-co-phonebk-a-foo-x-a-b = %+v", tag)
	}
}

func TestParsesEveryFieldAtOnce(t *testing.T) {
	tag := mustParse(t, "sl-Latn-IT-rozaj-biske-1994-t-en-u-ca-gregory-x-mine")
	if tag.Language != "sl" || tag.Script != "Latn" || tag.Region != "IT" ||
		!slices.Equal(tag.Variants, []string{"rozaj", "biske", "1994"}) ||
		len(tag.Extensions) != 2 || !slices.Equal(tag.PrivateUse, []string{"mine"}) {
		t.Errorf("got %+v", tag)
	}
}

func TestParsesALongLanguageSubtagAndADigitLedVariant(t *testing.T) {
	tag := mustParse(t, "abcdefgh-0abc")
	if tag.Language != "abcdefgh" || !slices.Equal(tag.Variants, []string{"0abc"}) {
		t.Errorf("abcdefgh-0abc = %+v", tag)
	}
}

func TestNormalizesCaseWhileParsing(t *testing.T) {
	for in, want := range map[string]string{
		"EN-latn-us":        "en-Latn-US",
		"SR-cYRL-rs-X-PRIV": "sr-Cyrl-RS-x-priv",
		"DE-U-CO-PHONEBK":   "de-u-co-phonebk",
	} {
		if got := mustParse(t, in).String(); got != want {
			t.Errorf("Parse(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParsesIrregularGrandfatheredTagsWhole(t *testing.T) {
	tag := mustParse(t, "I-KLINGON")
	if tag.Kind != Grandfathered || tag.Grandfathered != "i-klingon" || tag.String() != "i-klingon" || tag.Language != "" {
		t.Errorf("I-KLINGON = %+v", tag)
	}
	g := mustParse(t, "en-gb-oed")
	if g.Kind != Grandfathered || g.String() != "en-GB-oed" {
		t.Errorf("en-gb-oed = %+v", g)
	}
	if got := mustParse(t, "sgn-be-fr").String(); got != "sgn-BE-FR" {
		t.Errorf("sgn-be-fr = %q", got)
	}
}

func TestParsesRegularGrandfatheredTagsWithTheirSubtags(t *testing.T) {
	tag := mustParse(t, "zh-hakka")
	if tag.Kind != Grandfathered || tag.Language != "zh" || !slices.Equal(tag.Variants, []string{"hakka"}) {
		t.Errorf("zh-hakka = %+v", tag)
	}
}

func TestRefusesMalformedTags(t *testing.T) {
	cases := map[string]Problem{
		"":                          Empty,
		"en--US":                    EmptySubtag,
		"-en":                       EmptySubtag,
		"en-":                       EmptySubtag,
		"a":                         BadLanguage,
		"1234":                      BadLanguage,
		"a-DE":                      BadLanguage,
		"en_US":                     BadCharacter,
		"en US":                     BadCharacter,
		"en-ÜS":                     BadCharacter,
		"abcdefghi":                 SubtagTooLong,
		"en-US-abcdefghi":           SubtagTooLong,
		"en-a":                      EmptyExtension,
		"en-a-x-foo":                EmptyExtension,
		"en-a-b":                    EmptyExtension,
		"en-x":                      EmptyPrivateUse,
		"x":                         EmptyPrivateUse,
		"de-1901-1901":              DuplicateVariant,
		"en-u-ca-gregory-u-nu-latn": DuplicateSingleton,
		"en-US-Latn":                UnexpectedSubtag,
		"en-US-US":                  UnexpectedSubtag,
		"en-abcd-abcd":              UnexpectedSubtag,
		"zh-yue-cmn-wuu-gan":        UnexpectedSubtag,
		"abcd-efg":                  UnexpectedSubtag,
	}
	for in, want := range cases {
		if got := badTag(t, in).Problem; got != want {
			t.Errorf("Parse(%q) problem = %v, want %v", in, got, want)
		}
	}
}

func TestRefusesATagThatIsTooLong(t *testing.T) {
	s := "en-u" + strings.Repeat("-abc", 70)
	if got := badTag(t, s).Problem; got != TooLong {
		t.Errorf("problem = %v", got)
	}
	// Exactly MaxTagLen bytes is accepted.
	ok := "en-u" + strings.Repeat("-abcd", 49) + "-abcde"
	if len(ok) != MaxTagLen || !IsWellFormed(ok) {
		t.Errorf("a %d-byte tag was refused", len(ok))
	}
}

func TestReportsWhereTheProblemIs(t *testing.T) {
	cases := []struct {
		in, code, subtag, message string
		index                     int
	}{
		{"en-US-Latn", "unexpected_subtag", "latn", "subtag 'latn' at offset 6 is out of place", 6},
		{"en_US", "bad_character", "_", "'_' at offset 2 is not allowed; separate subtags with '-'", 2},
		{"en-ÜS", "bad_character", "Ü", "character 'Ü' at offset 3 is not allowed; use ASCII letters, digits and '-'", 3},
		{"", "empty", "", "the tag is empty", 0},
		{"en-x", "empty_private_use", "x", "'x' has no private-use subtags after it", 3},
		{"en--US", "empty_subtag", "", "empty subtag at offset 3 (two '-' in a row, or a '-' at either end)", 3},
		{"en-ABCDEFGHI", "subtag_too_long", "abcdefghi", "subtag 'abcdefghi' is longer than 8 characters", 3},
		{"1234", "bad_language", "1234", "'1234' is not a language subtag (2 to 8 letters) or 'x'", 0},
		{"de-1901-1901", "duplicate_variant", "1901", "variant '1901' appears twice", 8},
		{"en-u-ca-U-nu", "duplicate_singleton", "u", "extension 'u' appears twice", 8},
		{"en-a-b", "empty_extension", "a", "extension 'a' has no subtags", 3},
		{"en-u" + strings.Repeat("-abc", 70), "too_long", "", "the tag is longer than 255 characters", 0},
	}
	for _, c := range cases {
		e := badTag(t, c.in)
		if e.Problem.Code() != c.code || e.Subtag != c.subtag || e.Index != c.index || e.Error() != c.message {
			t.Errorf("Parse(%q) = {%s %q %d %q}", c.in, e.Problem.Code(), e.Subtag, e.Index, e.Error())
		}
	}
}

func TestIsWellFormed(t *testing.T) {
	if !IsWellFormed("zh-Hant-TW") || IsWellFormed("en--US") {
		t.Error("IsWellFormed gave the wrong answer")
	}
}

func TestKindStrings(t *testing.T) {
	if LangTag.String() != "langtag" || PrivateUse.String() != "privateuse" || Grandfathered.String() != "grandfathered" {
		t.Error("wrong Kind strings")
	}
}

func TestTitleCase(t *testing.T) {
	if TitleCase("lATN") != "Latn" || TitleCase("") != "" {
		t.Error("TitleCase")
	}
}
