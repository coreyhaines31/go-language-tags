package langtag

import (
	"slices"
	"strings"

	"github.com/coreyhaines31/go-language-tags/langtag/iana"
)

// Change is one replacement Canonicalize made.
type Change struct {
	// Kind says what was replaced: "grandfathered", "redundant", "extlang",
	// "language", "script", "region", "variant" or "extension_order".
	Kind string
	From string
	To   string
}

// Canonical is a tag in canonical form and the replacements that produced it.
type Canonical struct {
	Tag     Tag
	Changes []Change
}

// Canonicalize puts a tag in the canonical form of RFC 5646 section 4.5,
// using the bundled IANA registry:
//
//  1. extension sequences are ordered by singleton (their contents are kept);
//  2. a grandfathered tag, or a redundant tag making up everything before the
//     extensions, is replaced by its Preferred-Value (zh-hakka -> hak,
//     sgn-BR -> bzs);
//  3. an extlang is replaced by its Preferred-Value when the language matches
//     its Prefix (zh-yue -> yue);
//  4. deprecated language, script, region and variant subtags with a
//     Preferred-Value are replaced (iw -> he, in -> id, BU -> MM);
//  5. case follows RFC 5646 section 2.1.1 (already true of any parsed tag).
//
// Grandfathered tags without a Preferred-Value, such as i-default, and
// private-use tags are returned unchanged. Suppress-Script is not applied:
// en-Latn stays en-Latn. The input tag is not modified.
func Canonicalize(t Tag) Canonical {
	var changes []Change
	tag := t.clone()
	if tag.Kind == Grandfathered {
		r, ok := iana.FindLegacy(tag.Grandfathered)
		if !ok || r.Preferred == "" {
			return Canonical{Tag: tag, Changes: changes}
		}
		next, err := Parse(r.Preferred)
		if err != nil {
			return Canonical{Tag: tag, Changes: changes}
		}
		changes = append(changes, Change{Kind: "grandfathered", From: tag.String(), To: next.String()})
		tag = next
	}
	if tag.Kind == PrivateUse {
		return Canonical{Tag: tag, Changes: changes}
	}
	core := coreString(tag)
	if r, ok := iana.FindLegacy(core); ok && r.Kind == "redundant" && r.Preferred != "" {
		if p, err := Parse(r.Preferred); err == nil {
			changes = append(changes, Change{Kind: "redundant", From: core, To: p.String()})
			tag.Language = p.Language
			tag.Extlangs = p.Extlangs
			tag.Script = p.Script
			tag.Region = p.Region
			tag.Variants = p.Variants
		}
	}
	if len(tag.Extlangs) > 0 {
		e := tag.Extlangs[0]
		if r, ok := iana.FindExtlang(e); ok && r.Preferred != "" && slices.Contains(r.Prefixes, tag.Language) {
			changes = append(changes, Change{Kind: "extlang", From: tag.Language + "-" + e, To: r.Preferred})
			tag.Language = r.Preferred
			tag.Extlangs = tag.Extlangs[1:]
		}
	}
	if r, ok := iana.FindLanguage(tag.Language); ok && r.Preferred != "" {
		changes = append(changes, Change{Kind: "language", From: tag.Language, To: r.Preferred})
		tag.Language = r.Preferred
	}
	if tag.Script != "" {
		if r, ok := iana.FindScript(tag.Script); ok && r.Preferred != "" {
			changes = append(changes, Change{Kind: "script", From: tag.Script, To: r.Preferred})
			tag.Script = r.Preferred
		}
	}
	if tag.Region != "" {
		if r, ok := iana.FindRegion(tag.Region); ok && r.Preferred != "" {
			changes = append(changes, Change{Kind: "region", From: tag.Region, To: r.Preferred})
			tag.Region = r.Preferred
		}
	}
	var variants []string
	for _, v := range tag.Variants {
		if r, ok := iana.FindVariant(v); ok && r.Preferred != "" {
			changes = append(changes, Change{Kind: "variant", From: v, To: r.Preferred})
			if !slices.Contains(variants, r.Preferred) {
				variants = append(variants, r.Preferred)
			}
		} else {
			variants = append(variants, v)
		}
	}
	tag.Variants = variants
	before := singletons(tag)
	slices.SortStableFunc(tag.Extensions, func(a, b Extension) int { return strings.Compare(a.Singleton, b.Singleton) })
	if after := singletons(tag); before != after {
		changes = append(changes, Change{Kind: "extension_order", From: before, To: after})
	}
	return Canonical{Tag: tag, Changes: changes}
}

// CanonicalString parses input and returns its canonical form as a string.
// The error is always a *BadTag.
func CanonicalString(input string) (string, error) {
	t, err := Parse(input)
	if err != nil {
		return "", err
	}
	return Canonicalize(t).Tag.String(), nil
}

// coreString returns the language, extlangs, script, region and variants of
// a tag, without extensions or private use, as a string.
func coreString(t Tag) string {
	return Tag{Language: t.Language, Extlangs: t.Extlangs, Script: t.Script, Region: t.Region, Variants: t.Variants}.String()
}

// singletons returns the tag's extension singletons in order, such as "u-a".
func singletons(t Tag) string {
	out := make([]string, len(t.Extensions))
	for i, e := range t.Extensions {
		out[i] = e.Singleton
	}
	return strings.Join(out, "-")
}

// clone returns a copy of t that shares no slices with it.
func (t Tag) clone() Tag {
	c := t
	c.Extlangs = slices.Clone(t.Extlangs)
	c.Variants = slices.Clone(t.Variants)
	c.PrivateUse = slices.Clone(t.PrivateUse)
	c.Extensions = make([]Extension, len(t.Extensions))
	for i, e := range t.Extensions {
		c.Extensions[i] = Extension{Singleton: e.Singleton, Subtags: slices.Clone(e.Subtags)}
	}
	if t.Extensions == nil {
		c.Extensions = nil
	}
	return c
}
