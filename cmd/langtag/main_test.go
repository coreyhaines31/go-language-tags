package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

// cliRun runs the CLI and returns the exit status, stdout and stderr.
func cliRun(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func expect(t *testing.T, args []string, wantCode int, wantOut, wantErr string) {
	t.Helper()
	code, out, errOut := cliRun(args...)
	if code != wantCode || out != wantOut || errOut != wantErr {
		t.Errorf("langtag %q\n got %d %q %q\nwant %d %q %q", args, code, out, errOut, wantCode, wantOut, wantErr)
	}
}

func TestParsePrintsTheSubtags(t *testing.T) {
	expect(t, []string{"parse", "zh-Hant-TW"}, exitOK,
		"tag:             zh-Hant-TW\nkind:            langtag\nlanguage:        zh\nscript:          Hant\nregion:          TW\n", "")
	expect(t, []string{"parse", "sl-Latn-IT-rozaj-biske-1994-t-en-u-ca-gregory-x-mine"}, exitOK,
		"tag:             sl-Latn-IT-rozaj-biske-1994-t-en-u-ca-gregory-x-mine\n"+
			"kind:            langtag\n"+
			"language:        sl\n"+
			"script:          Latn\n"+
			"region:          IT\n"+
			"variants:        rozaj biske 1994\n"+
			"extension:       t-en\n"+
			"extension:       u-ca-gregory\n"+
			"private use:     x-mine\n", "")
	expect(t, []string{"parse", "zh-yue-cmn"}, exitOK,
		"tag:             zh-yue-cmn\nkind:            langtag\nlanguage:        zh\nextlangs:        yue cmn\n", "")
	expect(t, []string{"parse", "i-klingon"}, exitOK, "tag:             i-klingon\nkind:            grandfathered\n", "")
}

func TestParseJSONPrintsOneObject(t *testing.T) {
	expect(t, []string{"parse", "--json", "en-US-x-twain"}, exitOK,
		`{"ok":true,"input":"en-US-x-twain","parsed":{"tag":"en-US-x-twain","kind":"langtag","language":"en","extlangs":[],"script":null,"region":"US","variants":[],"extensions":[],"private_use":["twain"]}}`+"\n", "")
	expect(t, []string{"parse", "zh-Hant-TW", "--json"}, exitOK,
		`{"ok":true,"input":"zh-Hant-TW","parsed":{"tag":"zh-Hant-TW","kind":"langtag","language":"zh","extlangs":[],"script":"Hant","region":"TW","variants":[],"extensions":[],"private_use":[]}}`+"\n", "")
	expect(t, []string{"parse", "X-Priv", "--json"}, exitOK,
		`{"ok":true,"input":"X-Priv","parsed":{"tag":"x-priv","kind":"privateuse","language":null,"extlangs":[],"script":null,"region":null,"variants":[],"extensions":[],"private_use":["priv"]}}`+"\n", "")
	expect(t, []string{"parse", "de-u-co-phonebk", "--json"}, exitOK,
		`{"ok":true,"input":"de-u-co-phonebk","parsed":{"tag":"de-u-co-phonebk","kind":"langtag","language":"de","extlangs":[],"script":null,"region":null,"variants":[],"extensions":[{"singleton":"u","subtags":["co","phonebk"]}],"private_use":[]}}`+"\n", "")
}

func TestCanonicalPrintsTheCanonicalTag(t *testing.T) {
	expect(t, []string{"canonical", "EN-latn-us"}, exitOK, "en-Latn-US\n", "")
	expect(t, []string{"canonical", "iw"}, exitOK, "he\n", "")
	expect(t, []string{"canonical", "zh-hakka", "--json"}, exitOK,
		`{"ok":true,"input":"zh-hakka","canonical":"hak","changes":[{"kind":"grandfathered","from":"zh-hakka","to":"hak"}]}`+"\n", "")
	expect(t, []string{"canonical", "EN-latn-us", "--json"}, exitOK,
		`{"ok":true,"input":"EN-latn-us","canonical":"en-Latn-US","changes":[]}`+"\n", "")
}

func TestInfoPrintsNamesAndLikelySubtags(t *testing.T) {
	expect(t, []string{"info", "sr-Latn-RS"}, exitOK,
		"tag:             sr-Latn-RS\n"+
			"canonical:       sr-Latn-RS\n"+
			"name:            Serbian (Latin, Serbia)\n"+
			"language:        sr (Serbian)\n"+
			"script:          Latn (Latin)\n"+
			"region:          RS (Serbia)\n"+
			"maximized:       sr-Latn-RS\n"+
			"minimized:       sr-Latn\n"+
			"valid:           yes\n", "")
	expect(t, []string{"info", "iw-IL"}, exitOK,
		"tag:             iw-IL\n"+
			"canonical:       he-IL\n"+
			"replaced:        language iw -> he\n"+
			"name:            Hebrew (Israel)\n"+
			"language:        he (Hebrew)\n"+
			"region:          IL (Israel)\n"+
			"suppress script: Hebr\n"+
			"maximized:       he-Hebr-IL\n"+
			"minimized:       he\n"+
			"valid:           yes\n"+
			"advice:          deprecated iw\n", "")
	expect(t, []string{"info", "de-CH-1901-abcde"}, exitOK,
		"tag:             de-CH-1901-abcde\n"+
			"canonical:       de-CH-1901-abcde\n"+
			"name:            German (Switzerland, Traditional German orthography, abcde)\n"+
			"language:        de (German)\n"+
			"region:          CH (Switzerland)\n"+
			"variant:         1901 (Traditional German orthography)\n"+
			"variant:         abcde (abcde)\n"+
			"suppress script: Latn\n"+
			"maximized:       de-Latn-CH-1901-abcde\n"+
			"minimized:       de-CH-1901-abcde\n"+
			"valid:           no\n"+
			"error:           unknown_variant abcde\n", "")
	expect(t, []string{"info", "x-private"}, exitOK,
		"tag:             x-private\ncanonical:       x-private\nname:            Private use\nvalid:           yes\n", "")
}

func TestInfoJSON(t *testing.T) {
	expect(t, []string{"info", "aae", "--json"}, exitOK,
		`{"ok":true,"input":"aae","parsed":{"tag":"aae","kind":"langtag","language":"aae","extlangs":[],"script":null,"region":null,"variants":[],"extensions":[],"private_use":[]},"canonical":"aae","changes":[],"display_name":"Arbëreshë Albanian","language_name":"Arbëreshë Albanian","script_name":null,"region_name":null,"variant_names":[],"suppress_script":null,"maximized":"aae-Latn-IT","minimized":"aae","valid":true,"issues":[]}`+"\n", "")
	expect(t, []string{"info", "i-klingon", "--json"}, exitOK,
		`{"ok":true,"input":"i-klingon","parsed":{"tag":"i-klingon","kind":"grandfathered","language":null,"extlangs":[],"script":null,"region":null,"variants":[],"extensions":[],"private_use":[]},"canonical":"tlh","changes":[{"kind":"grandfathered","from":"i-klingon","to":"tlh"}],"display_name":"Klingon","language_name":"Klingon","script_name":null,"region_name":null,"variant_names":[],"suppress_script":null,"maximized":null,"minimized":null,"valid":true,"issues":[{"code":"deprecated","subtag":"i-klingon","error":false}]}`+"\n", "")
	_, out, _ := cliRun("info", "sr-Latn-RS", "--json")
	for _, want := range []string{`{"ok":true,`, `"display_name":"Serbian (Latin, Serbia)"`, `"maximized":"sr-Latn-RS"`, `"valid":true`} {
		if !strings.Contains(out, want) {
			t.Errorf("info sr-Latn-RS --json: missing %s in %s", want, out)
		}
	}
}

func TestMaximizeAndMinimize(t *testing.T) {
	expect(t, []string{"maximize", "zh-TW"}, exitOK, "zh-Hant-TW\n", "")
	expect(t, []string{"minimize", "zh-Hant-TW"}, exitOK, "zh-TW\n", "")
	expect(t, []string{"maximize", "zh-TW", "--json"}, exitOK, `{"ok":true,"input":"zh-TW","result":"zh-Hant-TW"}`+"\n", "")
	expect(t, []string{"maximize", "x-private"}, exitBadTag, "", "langtag: no likely subtags known for 'x-private'\n")
	expect(t, []string{"maximize", "x-private", "--json"}, exitBadTag, `{"ok":false,"input":"x-private","result":null}`+"\n", "")
	expect(t, []string{"minimize", "zzz"}, exitBadTag, "", "langtag: no likely subtags known for 'zzz'\n")
}

func TestValidateExits1ForInvalidTags(t *testing.T) {
	expect(t, []string{"validate", "de-CH-1901"}, exitOK, "valid: de-CH-1901\n", "")
	expect(t, []string{"validate", "zzz-Abcd"}, exitBadTag, "invalid: zzz-Abcd\n  error unknown_language: zzz\n  error unknown_script: Abcd\n", "")
	expect(t, []string{"validate", "iw"}, exitOK, "valid: iw\n  advice deprecated: iw\n", "")
	expect(t, []string{"validate", "zzz-Abcd", "--json"}, exitBadTag,
		`{"ok":true,"input":"zzz-Abcd","valid":false,"issues":[{"code":"unknown_language","subtag":"zzz","error":true},{"code":"unknown_script","subtag":"Abcd","error":true}]}`+"\n", "")
	expect(t, []string{"validate", "x-private", "--json"}, exitOK, `{"ok":true,"input":"x-private","valid":true,"issues":[]}`+"\n", "")
}

func TestMalformedTagsExit1(t *testing.T) {
	expect(t, []string{"parse", "en--US"}, exitBadTag, "",
		"langtag: 'en--US' is not a well-formed language tag: empty subtag at offset 3 (two '-' in a row, or a '-' at either end)\n")
	expect(t, []string{"canonical", "en_US"}, exitBadTag, "",
		"langtag: 'en_US' is not a well-formed language tag: '_' at offset 2 is not allowed; separate subtags with '-'\n")
	expect(t, []string{"info", "a"}, exitBadTag, "",
		"langtag: 'a' is not a well-formed language tag: 'a' is not a language subtag (2 to 8 letters) or 'x'\n")
	expect(t, []string{"parse", "en_US", "--json"}, exitBadTag,
		`{"ok":false,"error":"bad_character","message":"'_' at offset 2 is not allowed; separate subtags with '-'","input":"en_US","subtag":"_","index":2}`+"\n", "")
	expect(t, []string{"parse", "", "--json"}, exitBadTag,
		`{"ok":false,"error":"empty","message":"the tag is empty","input":"","subtag":null,"index":0}`+"\n", "")
	// A lone "-x" after the command is the tag, not an option.
	expect(t, []string{"parse", "-v"}, exitBadTag, "",
		"langtag: '-v' is not a well-formed language tag: empty subtag at offset 0 (two '-' in a row, or a '-' at either end)\n")
}

func TestJSONEscaping(t *testing.T) {
	// Like the Blood CLI: no HTML escapes, short escapes for \b \f \n \r \t,
	// \u00XX for other control characters, and U+2028 written raw.
	cases := map[string]string{
		"a<b":       `"input":"a<b","subtag":"<"`,
		"a\bb":      `"input":"a\bb","subtag":"\b"`,
		"a\x01b":    `"input":"a\u0001b","subtag":"\u0001"`,
		"a\u2028b":  `"input":"a` + "\u2028" + `b","subtag":"` + "\u2028" + `"`,
		"a\\u2028b": `"input":"a\\u2028b","subtag":"\\"`,
		"a\"b":      `"input":"a\"b","subtag":"\""`,
		"a\x7fb":    `"input":"a` + "\x7f" + `b","subtag":"` + "\x7f" + `"`,
		"en-ÜS":     `"input":"en-ÜS","subtag":"Ü","index":3`,
	}
	for in, want := range cases {
		_, out, _ := cliRun("parse", in, "--json")
		if !strings.Contains(out, want) {
			t.Errorf("parse %q --json = %s, want it to contain %s", in, out, want)
		}
	}
}

func TestUsageErrorsExit2(t *testing.T) {
	usageErr := func(msg string) string { return "langtag: " + msg + "\nRun 'langtag --help' for usage.\n" }
	expect(t, nil, exitUsage, "", usage+"\n")
	expect(t, []string{"--json"}, exitUsage, "", usage+"\n")
	expect(t, []string{"frob", "en"}, exitUsage, "", usageErr("unknown command 'frob'"))
	expect(t, []string{"-x", "en"}, exitUsage, "", usageErr("unknown command '-x'"))
	expect(t, []string{"parse"}, exitUsage, "", usageErr("'parse' needs a TAG"))
	expect(t, []string{""}, exitUsage, "", usageErr("'' needs a TAG"))
	expect(t, []string{"parse", "en", "fr"}, exitUsage, "", usageErr("too many arguments"))
	expect(t, []string{"version", "x"}, exitUsage, "", usageErr("too many arguments"))
	expect(t, []string{"parse", "en", "--bogus"}, exitUsage, "", usageErr("unknown option '--bogus'"))
	expect(t, []string{"frob", "--json"}, exitUsage,
		`{"ok":false,"error":"usage","message":"'frob' needs a TAG","input":null,"subtag":null,"index":null}`+"\n", "")
	expect(t, []string{"frob", "--json", "--zzz"}, exitUsage,
		`{"ok":false,"error":"usage","message":"unknown option '--zzz'","input":null,"subtag":null,"index":null}`+"\n", "")
	expect(t, []string{"version", "x", "--json"}, exitUsage,
		`{"ok":false,"error":"usage","message":"too many arguments","input":null,"subtag":null,"index":null}`+"\n", "")
}

func TestHelpAndVersionExit0(t *testing.T) {
	expect(t, []string{"--help"}, exitOK, usage, "")
	if !strings.HasPrefix(usage, "langtag - parse and canonicalize BCP 47 language tags\n") {
		t.Error("usage does not start with the title line")
	}
	for _, args := range [][]string{{"-h"}, {"parse", "-h"}, {"help"}, {"help", "--json"}, {"-h", "version"}, {"--bogus", "--help"}} {
		expect(t, args, exitOK, usage, "")
	}
	expect(t, []string{"version"}, exitOK, "langtag 0.1.0\nIANA Language Subtag Registry, File-Date 2026-12-19\nUnicode CLDR 49.1.0\n", "")
	expect(t, []string{"version", "--json"}, exitOK, `{"ok":true,"version":"0.1.0","iana_file_date":"2026-12-19","cldr_version":"49.1.0"}`+"\n", "")
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }

func TestAFailedWriteExits1(t *testing.T) {
	var stderr bytes.Buffer
	if code := run([]string{"version"}, failingWriter{}, &stderr); code != exitBadTag {
		t.Errorf("exit %d, want %d", code, exitBadTag)
	}
}

func TestToValidUTF8(t *testing.T) {
	const r = "�"
	cases := map[string]string{
		"en-US":                "en-US",
		"a\xff\xfeb":           "a" + r + r + "b",
		"a\xe2\x80b":           "a" + r + "b",
		"a\xed\xa0\x80b":       "a" + r + r + r + "b",
		"a\xc0\x80b":           "a" + r + r + "b",
		"a\xf4\x90\x80\x80b":   "a" + r + r + r + r + "b",
		"a\xf0\x9f\x98":        "a" + r,
		"\xf0\x9f\x98\x80\xff": "\U0001F600" + r,
	}
	for in, want := range cases {
		if got := toValidUTF8(in); got != want {
			t.Errorf("toValidUTF8(%q) = %q, want %q", in, got, want)
		}
	}
}
