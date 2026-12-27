package langtag

import "github.com/coreyhaines31/go-language-tags/langtag/iana"

// Info is everything the library knows about a tag, as Describe reports it.
// Names and likely subtags are for the canonical form; issues and validity
// are for the tag as given, so deprecated input such as iw is reported.
type Info struct {
	// Tag is the tag as parsed (canonical case, no mappings).
	Tag       Tag
	Canonical Canonical
	// DisplayName is such as "Serbian (Latin, Serbia)".
	DisplayName string
	// LanguageName, ScriptName and RegionName are the English names of the
	// canonical subtags, or "" when the tag has no such subtag or its name
	// is unknown.
	LanguageName string
	ScriptName   string
	RegionName   string
	// VariantNames has one name per variant, in order; the code when the
	// name is unknown.
	VariantNames []string
	// SuppressScript is the language's Suppress-Script from the IANA
	// registry, or "".
	SuppressScript string
	// Maximized and Minimized are nil when there are no likely subtags.
	Maximized *Tag
	Minimized *Tag
	Issues    []Issue
	Valid     bool
}

// Describe describes a parsed tag: canonical form, English names, likely
// subtags and registry issues.
func Describe(t Tag) Info {
	canonical := Canonicalize(t)
	c := canonical.Tag
	info := Info{
		Tag:          t.clone(),
		Canonical:    canonical,
		DisplayName:  DisplayName(c),
		VariantNames: []string{},
		Issues:       Check(t),
		Valid:        IsValid(t),
	}
	if c.Kind == LangTag {
		info.LanguageName, _ = LanguageName(c.Language)
		if r, ok := iana.FindLanguage(c.Language); ok {
			info.SuppressScript = r.SuppressScript
		}
	}
	if c.Script != "" {
		info.ScriptName, _ = ScriptName(c.Script)
	}
	if c.Region != "" {
		info.RegionName, _ = RegionName(c.Region)
	}
	for _, v := range c.Variants {
		name, ok := VariantName(v)
		info.VariantNames = append(info.VariantNames, orCode(name, ok, v))
	}
	if m, ok := Maximize(c); ok {
		info.Maximized = &m
	}
	if m, ok := Minimize(c); ok {
		info.Minimized = &m
	}
	return info
}

// DescribeString parses input and describes it. The error is always a *BadTag.
func DescribeString(input string) (Info, error) {
	t, err := Parse(input)
	if err != nil {
		return Info{}, err
	}
	return Describe(t), nil
}
