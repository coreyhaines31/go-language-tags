package langtag_test

import (
	"errors"
	"fmt"

	"github.com/coreyhaines31/go-language-tags/langtag"
)

func Example() {
	t, _ := langtag.Parse("zh-Hant-TW")
	fmt.Println(t.Language, t.Script, t.Region)

	c, _ := langtag.CanonicalString("EN-latn-us")
	fmt.Println(c)
	c, _ = langtag.CanonicalString("iw")
	fmt.Println(c)
	c, _ = langtag.CanonicalString("zh-hakka")
	fmt.Println(c)

	info, _ := langtag.DescribeString("sr-Latn-RS")
	fmt.Println(info.DisplayName)

	name, _ := langtag.LanguageName("de")
	fmt.Println(name)
	name, _ = langtag.ScriptName("Cyrl")
	fmt.Println(name)

	zhTW, _ := langtag.Parse("zh-TW")
	max, _ := langtag.Maximize(zhTW)
	fmt.Println(max)

	_, err := langtag.Parse("en_US")
	var bad *langtag.BadTag
	if errors.As(err, &bad) {
		fmt.Println(bad.Problem.Code(), bad.Index)
	}
	// Output:
	// zh Hant TW
	// en-Latn-US
	// he
	// hak
	// Serbian (Latin, Serbia)
	// German
	// Cyrillic
	// zh-Hant-TW
	// bad_character 2
}

func ExampleCanonicalize() {
	t, _ := langtag.Parse("iw-u-nu-hebr-a-b1")
	c := langtag.Canonicalize(t)
	fmt.Println(c.Tag)
	for _, ch := range c.Changes {
		fmt.Println(ch.Kind, ch.From, "->", ch.To)
	}
	// Output:
	// he-a-b1-u-nu-hebr
	// language iw -> he
	// extension_order u-a -> a-u
}

func ExampleCheck() {
	t, _ := langtag.Parse("zzz-Abcd")
	for _, i := range langtag.Check(t) {
		fmt.Println(i.Kind.Code(), i.Subtag, i.Kind.IsError())
	}
	fmt.Println(langtag.IsValid(t))
	// Output:
	// unknown_language zzz true
	// unknown_script Abcd true
	// false
}
