package langtag

import "testing"

func maxOf(s string) string {
	t, err := Parse(s)
	if err != nil {
		return "<malformed>"
	}
	m, ok := Maximize(t)
	if !ok {
		return "<none>"
	}
	return m.String()
}

func minOf(s string) string {
	t, err := Parse(s)
	if err != nil {
		return "<malformed>"
	}
	m, ok := Minimize(t)
	if !ok {
		return "<none>"
	}
	return m.String()
}

func checkLikely(t *testing.T, name string, f func(string) string, cases map[string]string) {
	t.Helper()
	for in, want := range cases {
		if got := f(in); got != want {
			t.Errorf("%s(%q) = %q, want %q", name, in, got, want)
		}
	}
}

func TestAddsLikelySubtags(t *testing.T) {
	checkLikely(t, "Maximize", maxOf, map[string]string{
		"zh-TW":    "zh-Hant-TW",
		"zh":       "zh-Hans-CN",
		"zh-Hant":  "zh-Hant-TW",
		"en":       "en-Latn-US",
		"sr":       "sr-Cyrl-RS",
		"sr-ME":    "sr-Latn-ME",
		"und-RU":   "ru-Cyrl-RU",
		"und-Arab": "ar-Arab-EG",
		"und":      "en-Latn-US",
		"es-419":   "es-Latn-419",
	})
}

func TestKeepsPresentSubtagsVariantsAndExtensions(t *testing.T) {
	checkLikely(t, "Maximize", maxOf, map[string]string{
		"sr-Latn-RS":             "sr-Latn-RS",
		"de-CH-1901":             "de-Latn-CH-1901",
		"en-u-ca-buddhist-x-foo": "en-Latn-US-u-ca-buddhist-x-foo",
		"zh-Zzzz-SG":             "zh-Hans-SG",
	})
}

func TestCanonicalizesBeforeAddingLikelySubtags(t *testing.T) {
	checkLikely(t, "Maximize", maxOf, map[string]string{
		"iw":       "he-Hebr-IL",
		"zh-hakka": "hak-Hans-CN",
	})
}

func TestHasNoLikelySubtagsForSomeTags(t *testing.T) {
	checkLikely(t, "Maximize", maxOf, map[string]string{
		"x-private": "<none>",
		"i-default": "<none>",
		"zzz":       "<none>",
		// An extlang that canonicalization cannot remove.
		"en-yue": "<none>",
	})
	checkLikely(t, "Minimize", minOf, map[string]string{
		"x-private": "<none>",
		"zzz":       "<none>",
	})
}

func TestRemovesLikelySubtags(t *testing.T) {
	checkLikely(t, "Minimize", minOf, map[string]string{
		"zh-Hant-TW":      "zh-TW",
		"zh-Hans-CN":      "zh",
		"en-Latn-US":      "en",
		"sr-Cyrl-RS":      "sr",
		"sr-Latn-RS":      "sr-Latn",
		"de-Latn-CH-1901": "de-CH-1901",
		"und-TW":          "zh-TW",
	})
}
