package langtag

import "github.com/coreyhaines31/go-language-tags/langtag/data"

// Maximize adds likely subtags with the CLDR "Add Likely Subtags" algorithm
// (UTS #35) and the bundled CLDR likelySubtags table: zh-TW -> zh-Hant-TW,
// und-RU -> ru-Cyrl-RU, sr -> sr-Cyrl-RS. The tag is canonicalized first,
// Zzzz and ZZ count as missing, and variants, extensions and private use are
// kept. ok is false for private-use-only and unmapped grandfathered tags, and
// for languages CLDR has no data for.
func Maximize(t Tag) (Tag, bool) {
	c := Canonicalize(t).Tag
	if c.Kind != LangTag || len(c.Extlangs) > 0 {
		return Tag{}, false
	}
	if c.Script == "Zzzz" {
		c.Script = ""
	}
	if c.Region == "ZZ" {
		c.Region = ""
	}
	if c.Language != "und" && c.Script != "" && c.Region != "" {
		return c, true
	}
	var keys []string
	if c.Script != "" && c.Region != "" {
		keys = append(keys, c.Language+"-"+c.Script+"-"+c.Region)
	}
	if c.Script != "" {
		keys = append(keys, c.Language+"-"+c.Script)
	}
	if c.Region != "" {
		keys = append(keys, c.Language+"-"+c.Region)
	}
	keys = append(keys, c.Language)
	for _, k := range keys {
		row, ok := data.Find(data.CLDRLikelySubtags, k)
		if !ok {
			continue
		}
		m, err := Parse(data.Field(row, 1))
		if err != nil {
			return Tag{}, false
		}
		if c.Language == "und" {
			c.Language = m.Language
		}
		if c.Script == "" {
			c.Script = m.Script
		}
		if c.Region == "" {
			c.Region = m.Region
		}
		return c, true
	}
	return Tag{}, false
}

// Minimize removes the subtags Maximize would add back ("Remove Likely
// Subtags", favoring region, in UTS #35): zh-Hant-TW -> zh-TW, en-Latn-US ->
// en, sr-Cyrl-RS -> sr. Variants, extensions and private use are kept. ok is
// false when Maximize finds nothing.
func Minimize(t Tag) (Tag, bool) {
	max, ok := Maximize(t)
	if !ok {
		return Tag{}, false
	}
	core := Tag{Language: max.Language, Script: max.Script, Region: max.Region}
	trials := []Tag{
		{Language: max.Language},
		{Language: max.Language, Region: max.Region},
		{Language: max.Language, Script: max.Script},
	}
	for _, trial := range trials {
		if m, ok := Maximize(trial); ok && m.Equal(core) {
			out := max
			out.Script = trial.Script
			out.Region = trial.Region
			return out, true
		}
	}
	return max, true
}
