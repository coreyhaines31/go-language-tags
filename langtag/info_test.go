package langtag

import (
	"slices"
	"testing"
)

func TestDescribesATag(t *testing.T) {
	i, err := DescribeString("sr-Latn-RS")
	if err != nil {
		t.Fatal(err)
	}
	if i.DisplayName != "Serbian (Latin, Serbia)" || i.LanguageName != "Serbian" || i.ScriptName != "Latin" || i.RegionName != "Serbia" {
		t.Errorf("names = %+v", i)
	}
	if i.Canonical.Tag.String() != "sr-Latn-RS" {
		t.Errorf("canonical = %q", i.Canonical.Tag.String())
	}
	if i.Maximized == nil || i.Maximized.String() != "sr-Latn-RS" || i.Minimized == nil || i.Minimized.String() != "sr-Latn" {
		t.Errorf("maximized = %v, minimized = %v", i.Maximized, i.Minimized)
	}
	if !i.Valid || len(i.Issues) != 0 {
		t.Errorf("valid = %v, issues = %v", i.Valid, i.Issues)
	}
}

func TestDescribesTheCanonicalFormOfADeprecatedTag(t *testing.T) {
	i, err := DescribeString("iw-IL")
	if err != nil {
		t.Fatal(err)
	}
	if i.Tag.Language != "iw" || i.Canonical.Tag.String() != "he-IL" || i.LanguageName != "Hebrew" || i.SuppressScript != "Hebr" {
		t.Errorf("got %+v", i)
	}
	if !slices.Equal(i.Issues, []Issue{{Deprecated, "iw"}}) || !i.Valid {
		t.Errorf("issues = %v, valid = %v", i.Issues, i.Valid)
	}
}

func TestDescribesTagsWithoutALanguage(t *testing.T) {
	p, _ := DescribeString("x-private")
	if p.DisplayName != "Private use" || p.LanguageName != "" || p.Maximized != nil || p.Minimized != nil || !p.Valid {
		t.Errorf("x-private = %+v", p)
	}
	g, _ := DescribeString("i-default")
	if g.DisplayName != "Default Language" || g.LanguageName != "" || g.Maximized != nil || !g.Valid {
		t.Errorf("i-default = %+v", g)
	}
	v, _ := DescribeString("de-CH-1901-abcde")
	if !slices.Equal(v.VariantNames, []string{"Traditional German orthography", "abcde"}) || v.Valid {
		t.Errorf("variant names = %v, valid = %v", v.VariantNames, v.Valid)
	}
}

func TestInfoRefusesMalformedTags(t *testing.T) {
	if _, err := DescribeString("en--US"); err == nil {
		t.Error("no error for en--US")
	}
}

func TestVersions(t *testing.T) {
	if Version != "0.1.0" || IANAFileDate() != "2026-12-19" || CLDRVersion() != "49.1.0" {
		t.Error("wrong versions")
	}
}
