package iana

import (
	"slices"
	"testing"
)

// got returns the record, or a placeholder whose fields fail every check below.
func got(r Record, ok bool) Record {
	if !ok {
		return Record{Kind: "missing", Subtag: "missing", Description: "missing"}
	}
	return r
}

func TestFindsLanguagesWithTheirPreferredValues(t *testing.T) {
	iw := got(FindLanguage("IW"))
	if iw.Description != "Hebrew" || iw.Preferred != "he" || !iw.Deprecated || iw.Subtag != "iw" {
		t.Errorf("iw = %+v", iw)
	}
	en := got(FindLanguage("en"))
	if en.Description != "English" || en.SuppressScript != "Latn" || en.Deprecated {
		t.Errorf("en = %+v", en)
	}
	cmn := got(FindLanguage("cmn"))
	if cmn.Macrolanguage != "zh" {
		t.Errorf("cmn = %+v", cmn)
	}
	if _, ok := FindLanguage("zzz"); ok {
		t.Error("found zzz")
	}
}

func TestFindsTheFirstAndLastRowsOfATable(t *testing.T) {
	for _, ok := range []bool{
		second(FindLanguage("aa")),
		second(FindLanguage("zzj")),
		second(FindRegion("ZW")),
		second(FindRegion("001")),
	} {
		if !ok {
			t.Error("missing first or last row")
		}
	}
}

func TestFindsExtlangsScriptsRegionsAndVariants(t *testing.T) {
	yue := got(FindExtlang("yue"))
	if yue.Preferred != "yue" || !slices.Equal(yue.Prefixes, []string{"zh"}) {
		t.Errorf("yue = %+v", yue)
	}
	hant := got(FindScript("hant"))
	if hant.Subtag != "Hant" || hant.Description != "Han (Traditional variant)" {
		t.Errorf("Hant = %+v", hant)
	}
	if bu := got(FindRegion("bu")); bu.Preferred != "MM" || !bu.Deprecated {
		t.Errorf("BU = %+v", bu)
	}
	if v := got(FindVariant("1901")); !slices.Equal(v.Prefixes, []string{"de"}) {
		t.Errorf("1901 = %+v", v)
	}
	if v := got(FindVariant("ROZAJ")); !slices.Equal(v.Prefixes, []string{"sl"}) || v.Subtag != "rozaj" {
		t.Errorf("rozaj = %+v", v)
	}
	if v := got(FindVariant("heploc")); v.Preferred != "alalc97" || !slices.Equal(v.Prefixes, []string{"ja-Latn-hepburn"}) {
		t.Errorf("heploc = %+v", v)
	}
	if v := got(FindVariant("fonipa")); len(v.Prefixes) != 0 || v.Prefixes == nil {
		t.Errorf("fonipa prefixes = %#v, want an empty list", v.Prefixes)
	}
	if _, ok := FindScript("Abcd"); ok {
		t.Error("found Abcd")
	}
}

func TestRecognizesPrivateUseRanges(t *testing.T) {
	cases := []struct {
		name    string
		r       Record
		ok      bool
		private bool
	}{
		{"qaa", first(FindLanguage("qaa")), second(FindLanguage("qaa")), true},
		{"QTZ", first(FindLanguage("QTZ")), second(FindLanguage("QTZ")), true},
		// qua (Quapaw) sorts after the qaa..qtz range and is a registered language.
		{"qua", first(FindLanguage("qua")), second(FindLanguage("qua")), false},
		{"Qaaa", first(FindScript("Qaaa")), second(FindScript("Qaaa")), true},
		{"qabx", first(FindScript("qabx")), second(FindScript("qabx")), true},
		{"QM", first(FindRegion("QM")), second(FindRegion("QM")), true},
		{"xz", first(FindRegion("xz")), second(FindRegion("xz")), true},
		{"ZZ", first(FindRegion("ZZ")), second(FindRegion("ZZ")), true},
		{"AA", first(FindRegion("AA")), second(FindRegion("AA")), true},
		{"US", first(FindRegion("US")), second(FindRegion("US")), false},
	}
	for _, c := range cases {
		if !c.ok || c.r.PrivateUse != c.private {
			t.Errorf("%s: ok=%v private=%v, want ok and private=%v", c.name, c.ok, c.r.PrivateUse, c.private)
		}
	}
	if r := first(FindLanguage("qaa")); r.Description != "Private use" || r.Kind != "language" {
		t.Errorf("qaa = %+v", r)
	}
	for _, miss := range []bool{second(FindScript("Qaby")), second(FindRegion("QL")), second(FindLanguage("qu1"))} {
		if miss {
			t.Error("found a subtag outside the private-use ranges")
		}
	}
}

func TestFindsGrandfatheredAndRedundantTags(t *testing.T) {
	k := got(FindLegacy("I-Klingon"))
	if k.Kind != "grandfathered" || k.Subtag != "i-klingon" || k.Preferred != "tlh" || !k.Deprecated {
		t.Errorf("i-klingon = %+v", k)
	}
	if h := got(FindLegacy("zh-hakka")); h.Preferred != "hak" {
		t.Errorf("zh-hakka = %+v", h)
	}
	r := got(FindLegacy("sgn-br"))
	if r.Kind != "redundant" || r.Preferred != "bzs" || r.Subtag != "sgn-BR" {
		t.Errorf("sgn-BR = %+v", r)
	}
	if _, ok := FindLegacy("en-US"); ok {
		t.Error("found en-US")
	}
}

func TestMatchesOnlyASCIICase(t *testing.T) {
	// U+212A KELVIN SIGN lowercases to "k" under Unicode rules; "ka" is Georgian.
	if _, ok := FindLanguage("\u212Aa"); ok {
		t.Error("Unicode case folding matched a subtag")
	}
}

func TestFileDate(t *testing.T) {
	if FileDate() != "2026-12-19" {
		t.Errorf("FileDate() = %q", FileDate())
	}
}

func first(r Record, _ bool) Record { return r }
func second(_ Record, ok bool) bool { return ok }
