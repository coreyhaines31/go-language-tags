package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/coreyhaines31/go-language-tags/langtag"
)

// JSON shapes. Absent subtags are null; lists are always present.

type jsonExtension struct {
	Singleton string   `json:"singleton"`
	Subtags   []string `json:"subtags"`
}

type jsonTag struct {
	Tag string `json:"tag"`
	// Kind is "langtag", "privateuse" or "grandfathered".
	Kind       string          `json:"kind"`
	Language   *string         `json:"language"`
	Extlangs   []string        `json:"extlangs"`
	Script     *string         `json:"script"`
	Region     *string         `json:"region"`
	Variants   []string        `json:"variants"`
	Extensions []jsonExtension `json:"extensions"`
	PrivateUse []string        `json:"private_use"`
}

type jsonChange struct {
	Kind string `json:"kind"`
	From string `json:"from"`
	To   string `json:"to"`
}

type jsonIssue struct {
	Code   string `json:"code"`
	Subtag string `json:"subtag"`
	// Error is false for advice that does not make the tag invalid.
	Error bool `json:"error"`
}

type jsonError struct {
	OK      bool    `json:"ok"`
	Error   string  `json:"error"`
	Message string  `json:"message"`
	Input   *string `json:"input"`
	Subtag  *string `json:"subtag"`
	Index   *int    `json:"index"`
}

type jsonParse struct {
	OK     bool    `json:"ok"`
	Input  string  `json:"input"`
	Parsed jsonTag `json:"parsed"`
}

type jsonCanonical struct {
	OK        bool         `json:"ok"`
	Input     string       `json:"input"`
	Canonical string       `json:"canonical"`
	Changes   []jsonChange `json:"changes"`
}

type jsonValidate struct {
	OK     bool        `json:"ok"`
	Input  string      `json:"input"`
	Valid  bool        `json:"valid"`
	Issues []jsonIssue `json:"issues"`
}

type jsonLikely struct {
	OK     bool    `json:"ok"`
	Input  string  `json:"input"`
	Result *string `json:"result"`
}

type jsonInfo struct {
	OK             bool         `json:"ok"`
	Input          string       `json:"input"`
	Parsed         jsonTag      `json:"parsed"`
	Canonical      string       `json:"canonical"`
	Changes        []jsonChange `json:"changes"`
	DisplayName    string       `json:"display_name"`
	LanguageName   *string      `json:"language_name"`
	ScriptName     *string      `json:"script_name"`
	RegionName     *string      `json:"region_name"`
	VariantNames   []string     `json:"variant_names"`
	SuppressScript *string      `json:"suppress_script"`
	Maximized      *string      `json:"maximized"`
	Minimized      *string      `json:"minimized"`
	Valid          bool         `json:"valid"`
	Issues         []jsonIssue  `json:"issues"`
}

type jsonVersion struct {
	OK           bool   `json:"ok"`
	Version      string `json:"version"`
	IANAFileDate string `json:"iana_file_date"`
	CLDRVersion  string `json:"cldr_version"`
}

// outJSON writes v as one line of JSON. HTML characters and U+2028/U+2029
// are written as they are, so the output matches the Blood CLI byte for byte.
func (c *cli) outJSON(v any) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		// Every value here is plain strings, bools and ints; this cannot happen.
		panic(err)
	}
	c.out(unescapeLineSeparators(buf.String()))
}

// unescapeLineSeparators replaces the \u2028 and \u2029 escapes encoding/json
// always writes with the raw characters.
func unescapeLineSeparators(s string) string {
	if !strings.Contains(s, `\u202`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' {
			b.WriteByte(s[i])
			continue
		}
		if rest := s[i:]; strings.HasPrefix(rest, `\u2028`) || strings.HasPrefix(rest, `\u2029`) {
			if rest[5] == '8' {
				b.WriteString("\u2028")
			} else {
				b.WriteString("\u2029")
			}
			i += 5
			continue
		}
		// Copy any other escape whole, so an escaped backslash is not
		// mistaken for the start of an escape.
		b.WriteString(s[i : i+2])
		i++
	}
	return b.String()
}

// opt returns nil for "", else a pointer to s.
func opt(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// list returns s, or an empty list for nil, so JSON shows [] instead of null.
func list(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func toJSONTag(t langtag.Tag) jsonTag {
	exts := []jsonExtension{}
	for _, e := range t.Extensions {
		exts = append(exts, jsonExtension{Singleton: e.Singleton, Subtags: list(e.Subtags)})
	}
	return jsonTag{
		Tag:        t.String(),
		Kind:       t.Kind.String(),
		Language:   opt(t.Language),
		Extlangs:   list(t.Extlangs),
		Script:     opt(t.Script),
		Region:     opt(t.Region),
		Variants:   list(t.Variants),
		Extensions: exts,
		PrivateUse: list(t.PrivateUse),
	}
}

func toJSONChanges(cs []langtag.Change) []jsonChange {
	out := []jsonChange{}
	for _, ch := range cs {
		out = append(out, jsonChange{Kind: ch.Kind, From: ch.From, To: ch.To})
	}
	return out
}

func toJSONIssues(is []langtag.Issue) []jsonIssue {
	out := []jsonIssue{}
	for _, i := range is {
		out = append(out, jsonIssue{Code: i.Kind.Code(), Subtag: i.Subtag, Error: i.Kind.IsError()})
	}
	return out
}

func tagString(t *langtag.Tag) *string {
	if t == nil {
		return nil
	}
	s := t.String()
	return &s
}

func level(k langtag.IssueKind) string {
	if k.IsError() {
		return "error"
	}
	return "advice"
}

// rows builds "label: value" lines with the values lined up.
type rows struct{ strings.Builder }

func (r *rows) add(label, value string) {
	r.WriteString(label + ":")
	for i := len(label); i < 16; i++ {
		r.WriteByte(' ')
	}
	r.WriteString(value + "\n")
}

func (c *cli) usageError(r request, message string) int {
	if r.json {
		c.outJSON(jsonError{Error: "usage", Message: message})
	} else {
		c.eprintln("langtag: " + message + "\nRun 'langtag --help' for usage.")
	}
	return exitUsage
}

func (c *cli) badTag(r request, e *langtag.BadTag) int {
	if r.json {
		input, index := r.tag, e.Index
		c.outJSON(jsonError{
			Error:   e.Problem.Code(),
			Message: e.Error(),
			Input:   &input,
			Subtag:  opt(e.Subtag),
			Index:   &index,
		})
	} else {
		c.eprintln(fmt.Sprintf("langtag: '%s' is not a well-formed language tag: %s", r.tag, e.Error()))
	}
	return exitBadTag
}

func (c *cli) version(r request) int {
	if r.json {
		c.outJSON(jsonVersion{OK: true, Version: langtag.Version, IANAFileDate: langtag.IANAFileDate(), CLDRVersion: langtag.CLDRVersion()})
	} else {
		c.out(fmt.Sprintf("langtag %s\nIANA Language Subtag Registry, File-Date %s\nUnicode CLDR %s\n",
			langtag.Version, langtag.IANAFileDate(), langtag.CLDRVersion()))
	}
	return exitOK
}

func (c *cli) parse(r request, t langtag.Tag) int {
	if r.json {
		c.outJSON(jsonParse{OK: true, Input: r.tag, Parsed: toJSONTag(t)})
		return exitOK
	}
	var s rows
	s.add("tag", t.String())
	s.add("kind", t.Kind.String())
	if t.Language != "" {
		s.add("language", t.Language)
	}
	if len(t.Extlangs) > 0 {
		s.add("extlangs", strings.Join(t.Extlangs, " "))
	}
	if t.Script != "" {
		s.add("script", t.Script)
	}
	if t.Region != "" {
		s.add("region", t.Region)
	}
	if len(t.Variants) > 0 {
		s.add("variants", strings.Join(t.Variants, " "))
	}
	for _, e := range t.Extensions {
		s.add("extension", e.Singleton+"-"+strings.Join(e.Subtags, "-"))
	}
	if len(t.PrivateUse) > 0 {
		s.add("private use", "x-"+strings.Join(t.PrivateUse, "-"))
	}
	c.out(s.String())
	return exitOK
}

func (c *cli) canonical(r request, t langtag.Tag) int {
	can := langtag.Canonicalize(t)
	if r.json {
		c.outJSON(jsonCanonical{OK: true, Input: r.tag, Canonical: can.Tag.String(), Changes: toJSONChanges(can.Changes)})
	} else {
		c.out(can.Tag.String() + "\n")
	}
	return exitOK
}

func (c *cli) validate(r request, t langtag.Tag) int {
	issues := langtag.Check(t)
	valid := langtag.IsValid(t)
	if r.json {
		c.outJSON(jsonValidate{OK: true, Input: r.tag, Valid: valid, Issues: toJSONIssues(issues)})
	} else {
		s := "invalid: " + t.String() + "\n"
		if valid {
			s = "valid: " + t.String() + "\n"
		}
		for _, i := range issues {
			s += fmt.Sprintf("  %s %s: %s\n", level(i.Kind), i.Kind.Code(), i.Subtag)
		}
		c.out(s)
	}
	if valid {
		return exitOK
	}
	return exitBadTag
}

func (c *cli) likely(r request, t langtag.Tag) int {
	f := langtag.Minimize
	if r.command == "maximize" {
		f = langtag.Maximize
	}
	var result *string
	if m, ok := f(t); ok {
		result = tagString(&m)
	}
	switch {
	case r.json:
		c.outJSON(jsonLikely{OK: result != nil, Input: r.tag, Result: result})
	case result != nil:
		c.out(*result + "\n")
	default:
		c.eprintln(fmt.Sprintf("langtag: no likely subtags known for '%s'", r.tag))
	}
	if result != nil {
		return exitOK
	}
	return exitBadTag
}

func (c *cli) info(r request, t langtag.Tag) int {
	i := langtag.Describe(t)
	can := i.Canonical.Tag
	if r.json {
		c.outJSON(jsonInfo{
			OK:             true,
			Input:          r.tag,
			Parsed:         toJSONTag(i.Tag),
			Canonical:      can.String(),
			Changes:        toJSONChanges(i.Canonical.Changes),
			DisplayName:    i.DisplayName,
			LanguageName:   opt(i.LanguageName),
			ScriptName:     opt(i.ScriptName),
			RegionName:     opt(i.RegionName),
			VariantNames:   list(i.VariantNames),
			SuppressScript: opt(i.SuppressScript),
			Maximized:      tagString(i.Maximized),
			Minimized:      tagString(i.Minimized),
			Valid:          i.Valid,
			Issues:         toJSONIssues(i.Issues),
		})
		return exitOK
	}
	var s rows
	s.add("tag", i.Tag.String())
	s.add("canonical", can.String())
	for _, ch := range i.Canonical.Changes {
		s.add("replaced", ch.Kind+" "+ch.From+" -> "+ch.To)
	}
	s.add("name", i.DisplayName)
	if i.LanguageName != "" {
		s.add("language", can.Language+" ("+i.LanguageName+")")
	}
	if i.ScriptName != "" {
		s.add("script", can.Script+" ("+i.ScriptName+")")
	}
	if i.RegionName != "" {
		s.add("region", can.Region+" ("+i.RegionName+")")
	}
	for j, name := range i.VariantNames {
		s.add("variant", can.Variants[j]+" ("+name+")")
	}
	if i.SuppressScript != "" {
		s.add("suppress script", i.SuppressScript)
	}
	if m := tagString(i.Maximized); m != nil {
		s.add("maximized", *m)
	}
	if m := tagString(i.Minimized); m != nil {
		s.add("minimized", *m)
	}
	if i.Valid {
		s.add("valid", "yes")
	} else {
		s.add("valid", "no")
	}
	for _, x := range i.Issues {
		s.add(level(x.Kind), x.Kind.Code()+" "+x.Subtag)
	}
	c.out(s.String())
	return exitOK
}
