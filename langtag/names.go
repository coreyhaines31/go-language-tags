package langtag

import (
	"strings"

	"github.com/coreyhaines31/go-language-tags/internal/ascii"
	"github.com/coreyhaines31/go-language-tags/langtag/data"
	"github.com/coreyhaines31/go-language-tags/langtag/iana"
)

// LanguageName returns the English name of a language subtag such as "en"
// or "yue" (any case). It uses the CLDR name when CLDR has one, else the IANA
// registry's first Description. ok is false when neither knows the subtag.
func LanguageName(code string) (name string, ok bool) {
	return name1(data.CLDRLanguageNames, ascii.Lower(code), iana.FindLanguage)
}

// ScriptName returns the English name of a script subtag such as "Hant" (any case).
func ScriptName(code string) (name string, ok bool) {
	return name1(data.CLDRScriptNames, ascii.Title(code), iana.FindScript)
}

// RegionName returns the English name of a region subtag such as "TW" or
// "419" (any case).
func RegionName(code string) (name string, ok bool) {
	return name1(data.CLDRRegionNames, ascii.Upper(code), iana.FindRegion)
}

// VariantName returns the English name of a variant subtag such as "1901" (any case).
func VariantName(code string) (name string, ok bool) {
	return name1(data.CLDRVariantNames, ascii.Lower(code), iana.FindVariant)
}

// name1 looks c up in a CLDR names table, then falls back to the IANA description.
func name1(cldr, c string, find func(string) (iana.Record, bool)) (string, bool) {
	if row, ok := data.Find(cldr, c); ok {
		return data.Field(row, 1), true
	}
	if r, ok := find(c); ok {
		return r.Description, true
	}
	return "", false
}

// orCode returns the name, or code when the name is unknown.
func orCode(name string, ok bool, code string) string {
	if ok {
		return name
	}
	return code
}

// DisplayName returns an English description of the whole tag in the CLDR
// style "Language (Script, Region, Variant)", such as "Serbian (Latin,
// Serbia)". Unknown subtags appear as their code. Grandfathered tags use their
// IANA description; private-use-only tags are "Private use".
func DisplayName(t Tag) string {
	switch t.Kind {
	case PrivateUse:
		return "Private use"
	case Grandfathered:
		if r, ok := iana.FindLegacy(t.Grandfathered); ok {
			return r.Description
		}
		return t.Grandfathered
	}
	name, ok := LanguageName(t.Language)
	out := orCode(name, ok, t.Language)
	var details []string
	if t.Script != "" {
		name, ok := ScriptName(t.Script)
		details = append(details, orCode(name, ok, t.Script))
	}
	if t.Region != "" {
		name, ok := RegionName(t.Region)
		details = append(details, orCode(name, ok, t.Region))
	}
	for _, v := range t.Variants {
		name, ok := VariantName(v)
		details = append(details, orCode(name, ok, v))
	}
	if len(details) > 0 {
		out += " (" + strings.Join(details, ", ") + ")"
	}
	return out
}
