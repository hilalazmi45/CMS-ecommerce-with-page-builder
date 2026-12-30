package support

import "testing"

// The expected addresses come from Laravel's Str::slug.
func TestSlugMatchesPHP(t *testing.T) {
	for name, want := range map[string]string{
		"Kopi & Teh": "kopi-teh", "Kopi_Teh": "kopi-teh", "Ünïcödé Straße": "unicode-strasse", "a@b.c": "a-at-bc", "  -- x -- ": "x",
		"日本": "", "İstanbul": "istanbul", "Æsir": "aesir", "50% Off!": "50-off", "Crème brûlée – new": "creme-brulee-new",
		"foo—bar": "foo-bar", "Ø x": "o-x", "": "",
	} {
		if got := Slug(name); got != want {
			t.Errorf("Slug(%q) = %q; want %q", name, got, want)
		}
	}
}
