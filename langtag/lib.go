// Package langtag parses and canonicalizes BCP 47 language tags (RFC 5646),
// such as en-US, zh-Hant-TW or sr-Latn-RS. It reports the English names of
// the language, script and region, checks tags against the IANA Language
// Subtag Registry, and adds or removes likely subtags with Unicode CLDR data.
//
// All data is embedded in the package, so it makes no network calls and
// reads no files at run time.
package langtag

import "github.com/coreyhaines31/go-language-tags/langtag/data"

// Version is the library version.
const Version = "0.1.0"

// IANAFileDate returns the File-Date of the bundled IANA Language Subtag Registry.
func IANAFileDate() string { return data.IANAFileDate() }

// CLDRVersion returns the Unicode CLDR release the bundled names and likely
// subtags come from.
func CLDRVersion() string { return data.CLDRVersion() }
