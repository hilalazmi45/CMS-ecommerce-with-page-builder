package support

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// invisible is Laravel's Str::INVISIBLE_CHARACTERS and a null byte.
const invisible = "\x00" + "\u0009\u0020\u00a0\u00ad\u034f\u061c\u115f\u1160\u17b4\u17b5\u180e\u2000\u2001\u2002" +
	"\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u200b\u200c\u200d\u200e\u200f\u202f" +
	"\u205f\u2060\u2061\u2062\u2063\u2064\u2065\u206a\u206b\u206c\u206d\u206e\u206f\u3000" +
	"\u2800\u3164\ufeff\uffa0\U0001d159\U0001d173\U0001d174\U0001d175\U0001d176\U0001d177\U0001d178\U0001d179\U0001d17a\U000e0020"

// Trim removes what Laravel trims from every request value.
func Trim(text string) string {
	return strings.TrimFunc(text, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune(invisible, r)
	})
}

var (
	// latin holds the letters that have no accent to take off.
	latin = strings.NewReplacer("ß", "ss", "æ", "ae", "œ", "oe", "ø", "o", "đ", "d", "ð", "d", "ł", "l", "þ", "th", "ı", "i",
		"–", "-", "—", "-", "_", "-", "@", "-at-")
	notSlug    = regexp.MustCompile(`[^-a-z0-9\s]+`)
	slugSpaces = regexp.MustCompile(`[-\s]+`)
)

// Slug makes an address from a name, as Laravel's Str::slug. It is empty for a
// name without any Latin letter or digit.
func Slug(name string) string {
	plain := strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, norm.NFKD.String(strings.ToLower(name)))
	words := slugSpaces.ReplaceAllString(notSlug.ReplaceAllString(latin.Replace(plain), ""), "-")

	return strings.Trim(words, "-")
}
