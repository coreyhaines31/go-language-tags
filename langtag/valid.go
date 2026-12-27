package langtag

import (
	"fmt"
	"slices"
	"strings"

	"github.com/coreyhaines31/go-language-tags/internal/ascii"
	"github.com/coreyhaines31/go-language-tags/langtag/iana"
)

// IssueKind says what Check found wrong with one subtag.
type IssueKind int

const (
	UnknownLanguage IssueKind = iota
	UnknownExtlang
	// ExtlangPrefix: the extlang is registered for another language, such as en-yue.
	ExtlangPrefix
	UnknownScript
	UnknownRegion
	UnknownVariant
	// UnknownExtension: the extension singleton is not registered (only t
	// and u are).
	UnknownExtension
	// Deprecated is advice only: the subtag or tag is deprecated in the registry.
	Deprecated
	// VariantPrefix is advice only: the variant is registered for other
	// prefixes, such as en-1901.
	VariantPrefix
)

var issueCodes = [...]string{
	UnknownLanguage:  "unknown_language",
	UnknownExtlang:   "unknown_extlang",
	ExtlangPrefix:    "extlang_prefix",
	UnknownScript:    "unknown_script",
	UnknownRegion:    "unknown_region",
	UnknownVariant:   "unknown_variant",
	UnknownExtension: "unknown_extension",
	Deprecated:       "deprecated",
	VariantPrefix:    "variant_prefix",
}

// Code returns a stable snake_case code for the issue, such as "unknown_language".
func (k IssueKind) Code() string {
	if k >= 0 && int(k) < len(issueCodes) {
		return issueCodes[k]
	}
	return fmt.Sprintf("IssueKind(%d)", int(k))
}

// String returns the same as Code.
func (k IssueKind) String() string { return k.Code() }

// IsError reports whether the issue makes the tag invalid under RFC 5646
// section 2.2.9; it is false for advice (deprecated subtags and variant
// prefixes).
func (k IssueKind) IsError() bool { return k != Deprecated && k != VariantPrefix }

// Issue is one subtag Check flagged.
type Issue struct {
	Kind   IssueKind
	Subtag string
}

// Check checks a parsed tag against the bundled IANA registry: every subtag
// must be registered (or in a private-use range), an extlang must follow its
// registered prefix, and extension singletons must be t or u. It also reports
// deprecated subtags and variants used without a registered prefix, which do
// not make a tag invalid.
func Check(t Tag) []Issue {
	var out []Issue
	switch t.Kind {
	case PrivateUse:
		return out
	case Grandfathered:
		if r, ok := iana.FindLegacy(t.Grandfathered); ok && r.Deprecated {
			out = append(out, Issue{Deprecated, t.Grandfathered})
		}
		return out
	}
	if r, ok := iana.FindLanguage(t.Language); !ok {
		out = append(out, Issue{UnknownLanguage, t.Language})
	} else if r.Deprecated {
		out = append(out, Issue{Deprecated, t.Language})
	}
	for i, e := range t.Extlangs {
		r, ok := iana.FindExtlang(e)
		switch {
		case !ok:
			out = append(out, Issue{UnknownExtlang, e})
		case i > 0 || !slices.Contains(r.Prefixes, t.Language):
			// RFC 5646 allows one extlang, directly after its prefix.
			out = append(out, Issue{ExtlangPrefix, e})
		}
	}
	if t.Script != "" {
		if r, ok := iana.FindScript(t.Script); !ok {
			out = append(out, Issue{UnknownScript, t.Script})
		} else if r.Deprecated {
			out = append(out, Issue{Deprecated, t.Script})
		}
	}
	if t.Region != "" {
		if r, ok := iana.FindRegion(t.Region); !ok {
			out = append(out, Issue{UnknownRegion, t.Region})
		} else if r.Deprecated {
			out = append(out, Issue{Deprecated, t.Region})
		}
	}
	before := []string{t.Language}
	before = append(before, t.Extlangs...)
	if t.Script != "" {
		before = append(before, ascii.Lower(t.Script))
	}
	if t.Region != "" {
		before = append(before, ascii.Lower(t.Region))
	}
	for _, v := range t.Variants {
		if r, ok := iana.FindVariant(v); !ok {
			out = append(out, Issue{UnknownVariant, v})
		} else {
			if r.Deprecated {
				out = append(out, Issue{Deprecated, v})
			}
			if len(r.Prefixes) > 0 && !anyPrefixMatches(r.Prefixes, before) {
				out = append(out, Issue{VariantPrefix, v})
			}
		}
		before = append(before, v)
	}
	for _, e := range t.Extensions {
		if e.Singleton != "t" && e.Singleton != "u" {
			out = append(out, Issue{UnknownExtension, e.Singleton})
		}
	}
	return out
}

// IsValid reports whether the tag is valid: well-formed (any parsed tag is)
// and Check finds no error.
func IsValid(t Tag) bool {
	for _, i := range Check(t) {
		if i.Kind.IsError() {
			return false
		}
	}
	return true
}

// anyPrefixMatches reports whether every subtag of one of prefixes (such as
// "sl-rozaj") appears among the lowercase subtags before the variant.
func anyPrefixMatches(prefixes, before []string) bool {
	for _, p := range prefixes {
		all := true
		for _, s := range strings.Split(ascii.Lower(p), "-") {
			if !slices.Contains(before, s) {
				all = false
			}
		}
		if all {
			return true
		}
	}
	return false
}
