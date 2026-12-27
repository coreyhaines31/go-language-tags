package langtag

import (
	"slices"
	"testing"
)

func codes(t *testing.T, s string) []string {
	t.Helper()
	out := []string{}
	for _, i := range Check(mustParse(t, s)) {
		out = append(out, i.Kind.Code()+":"+i.Subtag)
	}
	return out
}

func valid(s string) bool {
	tag, err := Parse(s)
	return err == nil && IsValid(tag)
}

func TestAcceptsRegisteredTags(t *testing.T) {
	for _, s := range []string{
		"en-US", "zh-Hant-TW", "sr-Latn-RS", "es-419", "de-CH-1901", "en-US-x-twain",
		"x-private", "sl-rozaj-biske", "en-u-ca-gregory-t-ja", "qaa-Qaaa-QM", "i-default",
	} {
		if !valid(s) {
			t.Errorf("%s is not valid", s)
		}
	}
	if got := codes(t, "en-US"); len(got) != 0 {
		t.Errorf("en-US issues = %v", got)
	}
}

func TestFlagsUnregisteredSubtags(t *testing.T) {
	cases := map[string][]string{
		"zzz-Abcd-AB-abcde": {"unknown_language:zzz", "unknown_script:Abcd", "unknown_region:AB", "unknown_variant:abcde"},
		"zh-xyz":            {"unknown_extlang:xyz"},
		"en-a-foo":          {"unknown_extension:a"},
	}
	for in, want := range cases {
		if got := codes(t, in); !slices.Equal(got, want) {
			t.Errorf("Check(%q) = %v, want %v", in, got, want)
		}
		if valid(in) {
			t.Errorf("%s is valid", in)
		}
	}
	if valid("zzz") {
		t.Error("zzz is valid")
	}
}

func TestFlagsExtlangsUnderTheWrongPrefix(t *testing.T) {
	if got := codes(t, "en-yue"); !slices.Equal(got, []string{"extlang_prefix:yue"}) {
		t.Errorf("en-yue = %v", got)
	}
	if got := codes(t, "zh-yue-gan"); !slices.Equal(got, []string{"extlang_prefix:gan"}) {
		t.Errorf("zh-yue-gan = %v", got)
	}
	if !valid("zh-yue") {
		t.Error("zh-yue is not valid")
	}
}

func TestAdvisesOnDeprecatedSubtagsAndVariantPrefixesWithoutInvalidating(t *testing.T) {
	cases := map[string][]string{
		"iw":        {"deprecated:iw"},
		"de-DD":     {"deprecated:DD"},
		"en-1901":   {"variant_prefix:1901"},
		"sl-biske":  {"variant_prefix:biske"},
		"i-klingon": {"deprecated:i-klingon"},
	}
	for in, want := range cases {
		if got := codes(t, in); !slices.Equal(got, want) {
			t.Errorf("Check(%q) = %v, want %v", in, got, want)
		}
		if !valid(in) {
			t.Errorf("%s is not valid", in)
		}
	}
}

func TestIssueKinds(t *testing.T) {
	if UnknownLanguage.Code() != "unknown_language" || VariantPrefix.Code() != "variant_prefix" {
		t.Error("wrong codes")
	}
	for k := UnknownLanguage; k <= VariantPrefix; k++ {
		if want := k != Deprecated && k != VariantPrefix; k.IsError() != want {
			t.Errorf("%v.IsError() = %v", k, k.IsError())
		}
	}
}
