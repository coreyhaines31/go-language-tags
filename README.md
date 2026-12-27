# go-language-tags

A Go library and CLI that parses and canonicalizes BCP 47 language tags (RFC 5646), such as `en-US`, `zh-Hant-TW` or `sr-Latn-RS`. It reports the English names of the language, script and region, and adds or removes likely subtags.

This is the Go version of [blood-language-tags](https://github.com/coreyhaines31/blood-language-tags), with the same behavior and the same bundled data. There is also a Rust version, [rust-language-tags](https://github.com/coreyhaines31/rust-language-tags).

It is a library first: other Go code imports the `langtag` package. The `langtag` CLI is a thin wrapper around it. All data is embedded in the library, so it makes no network calls and reads no files at run time.

## What it does

- **Parse** a tag into language, extlangs, script, region, variants, extensions and private use, following the RFC 5646 grammar. Grandfathered tags such as `i-klingon` are recognized whole. Malformed tags are refused with a problem code, the subtag at fault and its offset: `en--US`, `a`, `en_US`, `en-US-Latn`, duplicate variants or extension singletons, and tags longer than 255 characters.
- **Canonicalize** a tag (RFC 5646 section 4.5) with the IANA Language Subtag Registry: canonical case, extensions sorted by singleton, and registry replacements. The library reports each replacement it makes.
- **Name** languages, scripts, regions and variants in English, using CLDR names and falling back to the IANA description.
- **Check validity**: every subtag is registered (or in a private-use range), an extlang follows its registered prefix, and extension singletons are registered (`t` and `u`). It also gives advice on deprecated subtags and on variants used without their registered prefix.
- **Add and remove likely subtags** with the CLDR likelySubtags data (UTS #35). For example, `zh-TW` becomes `zh-Hant-TW`, `und-RU` becomes `ru-Cyrl-RU`, and `zh-Hant-TW` minimizes to `zh-TW`.

### Registry mappings covered

`Canonicalize` applies every mapping in the bundled registry that has a Preferred-Value:

| Kind | Count | Examples |
|---|---|---|
| Grandfathered tags | the 21 of 26 that have a Preferred-Value; `i-default`, `i-enochian`, `i-mingo`, `zh-min` and `cel-gaulish` are kept | `zh-hakka` → `hak`, `i-klingon` → `tlh`, `art-lojban` → `jbo`, `en-GB-oed` → `en-GB-oxendict` |
| Redundant tags | the 25 of 67 that have a Preferred-Value, even when extensions or private use follow; the rest, such as `zh-Hant`, are already canonical | `sgn-BR` → `bzs`, `zh-cmn-Hans` → `cmn-Hans`, `sgn-US-u-co-phonebk` → `ase-u-co-phonebk` |
| Extlangs | all, when the language matches the extlang's Prefix | `zh-yue` → `yue`, `ar-aao` → `aao` |
| Language subtags | all 112 with a Preferred-Value | `iw` → `he`, `in` → `id`, `ji` → `yi`, `jw` → `jv`, `mo` → `ro` |
| Region subtags | all six | `BU` → `MM`, `DD` → `DE`, `FX` → `FR`, `TP` → `TL`, `YD` → `YE`, `ZR` → `CD` |
| Variant subtags | the one there is | `heploc` → `alalc97` |

The registry has no script replacements. Subtags with no Preferred-Value, such as `no`, `sh` and `tl`, are kept.

## Build

You need Go 1.24 or newer. There are no other dependencies: the module uses only the standard library.

```sh
go test ./...
go build -o ./bin/langtag ./cmd/langtag
sh tools/smoke.sh ./bin/langtag
```

Or install the CLI with `go install github.com/coreyhaines31/go-language-tags/cmd/langtag@latest`. Copy the binary anywhere: the data is compiled in.

## Use the library

```sh
go get github.com/coreyhaines31/go-language-tags
```

```go
package main

import (
	"errors"
	"fmt"

	"github.com/coreyhaines31/go-language-tags/langtag"
)

func main() {
	t, _ := langtag.Parse("zh-Hant-TW")
	fmt.Println(t.Language, t.Script, t.Region) // zh Hant TW

	c, _ := langtag.CanonicalString("EN-latn-us") // "en-Latn-US"
	c, _ = langtag.CanonicalString("iw")          // "he"
	c, _ = langtag.CanonicalString("zh-hakka")    // "hak"
	fmt.Println(c)

	info, _ := langtag.DescribeString("sr-Latn-RS")
	fmt.Println(info.DisplayName) // Serbian (Latin, Serbia)

	name, _ := langtag.LanguageName("de") // "German", true
	name, _ = langtag.ScriptName("Cyrl")  // "Cyrillic", true
	fmt.Println(name)

	zhTW, _ := langtag.Parse("zh-TW")
	max, _ := langtag.Maximize(zhTW)
	fmt.Println(max) // zh-Hant-TW

	_, err := langtag.Parse("en_US")
	var bad *langtag.BadTag
	if errors.As(err, &bad) {
		fmt.Println(bad.Problem.Code(), bad.Index) // bad_character 2
	}
}
```

The main functions:

| Function | Returns |
|---|---|
| `langtag.Parse(string) (Tag, error)` | subtags in canonical case, with no mappings applied; the error is a `*BadTag` |
| `langtag.IsWellFormed(string) bool` | whether `Parse` succeeds |
| `Tag.String() string` | the tag as a string |
| `langtag.Canonicalize(Tag) Canonical` | the canonical tag and a `[]Change` of replacements |
| `langtag.CanonicalString(string) (string, error)` | parse, then the canonical tag as a string |
| `langtag.LanguageName`, `ScriptName`, `RegionName`, `VariantName` | `(string, bool)` English name for a subtag (any case) |
| `langtag.DisplayName(Tag) string` | such as `German (Switzerland, Traditional German orthography)` |
| `langtag.Check(Tag) []Issue`, `langtag.IsValid(Tag) bool` | registry checks |
| `langtag.Maximize(Tag)`, `langtag.Minimize(Tag)` | `(Tag, bool)` with likely subtags added or removed |
| `langtag.Describe(Tag) Info`, `langtag.DescribeString(string) (Info, error)` | all of the above at once |
| `iana.FindLanguage`, `FindExtlang`, `FindScript`, `FindRegion`, `FindVariant`, `FindLegacy` | `(iana.Record, bool)` raw registry entries, from `github.com/coreyhaines31/go-language-tags/langtag/iana` |

The package documentation (`go doc github.com/coreyhaines31/go-language-tags/langtag`) covers the types and the remaining functions.

## Use the CLI

```
langtag parse TAG [--json]      split TAG into its subtags
langtag canonical TAG [--json]  canonical form, with IANA registry mappings applied
langtag info TAG [--json]       canonical form, English names, likely subtags, registry checks
langtag validate TAG [--json]   exit 0 when TAG is valid under the IANA registry, else 1
langtag maximize TAG [--json]   add likely subtags (CLDR)
langtag minimize TAG [--json]   remove likely subtags (CLDR)
langtag version [--json]        library and data versions
langtag --help
```

Exit status is **0** for success, **1** for a malformed or invalid tag (or when maximize or minimize has no result), and **2** for a usage error such as an unknown command or option, or a missing or extra tag. With `--json`, every result and error is one JSON object on stdout. Without it, errors go to stderr.

```console
$ langtag parse zh-Hant-TW
tag:             zh-Hant-TW
kind:            langtag
language:        zh
script:          Hant
region:          TW

$ langtag canonical EN-latn-us
en-Latn-US

$ langtag info sr-Latn-RS
tag:             sr-Latn-RS
canonical:       sr-Latn-RS
name:            Serbian (Latin, Serbia)
language:        sr (Serbian)
script:          Latn (Latin)
region:          RS (Serbia)
maximized:       sr-Latn-RS
minimized:       sr-Latn
valid:           yes

$ langtag parse zh-Hant-TW --json
{"ok":true,"input":"zh-Hant-TW","parsed":{"tag":"zh-Hant-TW","kind":"langtag","language":"zh","extlangs":[],"script":"Hant","region":"TW","variants":[],"extensions":[],"private_use":[]}}

$ langtag canonical zh-hakka --json
{"ok":true,"input":"zh-hakka","canonical":"hak","changes":[{"kind":"grandfathered","from":"zh-hakka","to":"hak"}]}

$ langtag parse en_US --json; echo "exit $?"
{"ok":false,"error":"bad_character","message":"'_' at offset 2 is not allowed; separate subtags with '-'","input":"en_US","subtag":"_","index":2}
exit 1
```

## Limits of v1

- Underscores are refused (`en_US`). Convert them to `-` before parsing if your input uses them.
- Tags longer than 255 characters are refused. RFC 5646 sets no limit.
- Extension contents are not validated. The `u` and `t` subtags (such as `u-ca-gregory`) are parsed and lowercased, but their keys and values are not checked against CLDR, and no Unicode locale canonicalization (UTS #35 Annex C) is done. For example, CLDR aliases such as `sh` → `sr-Latn` are not applied, because the IANA registry gives `sh` no Preferred-Value.
- Suppress-Script is reported but not applied: `en-Latn` stays `en-Latn`. The extlang form (RFC 5646 section 4.5, "extlang form") is not offered.
- Names are English only. Compound CLDR names such as "American English" for `en-US` are not used; `DisplayName` builds "English (United States)".
- `Maximize` returns nothing for private-use-only tags, for grandfathered tags with no Preferred-Value, and for languages CLDR has no likely subtags for.
- The CLI takes one tag per call.
- The data is a snapshot. Rerun the generator to update it (see below).

## Data

The data is embedded from the tab-separated files in `langtag/data/`: six IANA tables (`iana-*.tsv`), five CLDR tables (`cldr-*.tsv`) and their versions (`versions.tsv`). Each file is sorted by its first column, and the library binary-searches it in place. The files total about 330 KB and hold the same records as the Blood version's `iana.blood` and `cldr.blood`. Their sources and licenses are recorded in [`langtag/data/NOTICE`](langtag/data/NOTICE) and [`langtag/data/DATA-LICENSE`](langtag/data/DATA-LICENSE). The data keeps its own license and is not covered by this project's MIT license.

| Files | Source | Version | License |
|---|---|---|---|
| `iana-*.tsv` | [IANA Language Subtag Registry](https://www.iana.org/assignments/language-subtag-registry/language-subtag-registry) | File-Date 2026-12-19 | Public domain under CC0 1.0, per the [IANA and IETF joint statement](https://www.iana.org/help/licensing-terms) of 10 November 2021 |
| `cldr-*.tsv` | [Unicode CLDR](https://github.com/unicode-org/cldr-json/tree/49.1.0) English language, script, territory and variant names, and `likelySubtags.json` | CLDR 49.1.0 | [Unicode License v3](https://www.unicode.org/license.txt) (SPDX `Unicode-3.0`) |

No ISO standards text is included. Private-use ranges (`qaa..qtz`, `Qaaa..Qabx`, `QM..QZ`, `XA..XZ`) are encoded as rules in code.

To update the data:

```sh
sh tools/fetch_data.sh       # downloads into .cache/upstream (needs the network)
python3 tools/gen_data.py    # rewrites langtag/data/*.tsv
go test ./...
```

Change the CLDR release in both scripts together, and update the versions in `NOTICE`, this README and the tests.

The tests check that each embedded table matches its file, is sorted, and has the expected number of rows. To check the tables against a checkout of the Blood version, run `BLOOD_LANGUAGE_TAGS=/path/to/blood-language-tags go test ./langtag/data`.

## License

MIT. Copyright (c) 2026 Corey Haines. See [LICENSE](LICENSE). The bundled data keeps its own licenses, listed above.

## Other Go base libraries

- [go-currency](https://github.com/coreyhaines31/go-currency): looks up ISO 4217 currencies and their minor units, and rounds and formats an amount for a locale
- [go-countries](https://github.com/coreyhaines31/go-countries): normalizes country names and codes to ISO 3166 codes and lists states and provinces
- [go-units](https://github.com/coreyhaines31/go-units): converts and formats length, mass, volume, temperature, and data sizes
- [go-holidays](https://github.com/coreyhaines31/go-holidays): checks public holidays and business days for a country and adds a number of business days
- [go-recurrence](https://github.com/coreyhaines31/go-recurrence): parses an iCalendar RRULE and lists the dates it produces
- [go-file-types](https://github.com/coreyhaines31/go-file-types): identifies a file from its leading bytes and extension and returns the MIME type
- [go-slugs](https://github.com/coreyhaines31/go-slugs): turns a title into a URL slug, including accents and non-Latin scripts
- [go-cron](https://github.com/coreyhaines31/go-cron): parses a cron expression and returns the next run times
- [go-test-data](https://github.com/coreyhaines31/go-test-data): generates fake names, emails, addresses, and dates from a seed
