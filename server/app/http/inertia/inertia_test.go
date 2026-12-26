package inertia

import (
	"errors"
	"reflect"
	"testing"
)

func TestPrefetchFilesFollowsDynamicImportsOnce(t *testing.T) {
	manifest := map[string]chunk{
		entry:    {File: "app.js", Imports: []string{"vendor"}, DynamicImports: []string{"page-a", "page-b"}},
		"vendor": {File: "vendor.js"},
		"page-a": {File: "a.js", CSS: []string{"a.css"}, Imports: []string{"vendor", "shared"}},
		"page-b": {File: "b.js", Imports: []string{"shared"}},
		"shared": {File: "shared.js", DynamicImports: []string{"page-a"}},
	}

	want := []string{"a.js", "vendor.js", "shared.js", "a.css", "b.js"}
	if got := prefetchFiles(manifest, entry); !reflect.DeepEqual(got, want) {
		t.Fatalf("prefetchFiles() = %v; want %v", got, want)
	}
}

func TestResolveSkipsUnwantedLazyProps(t *testing.T) {
	props := Props{
		"cart":   Lazy(func() (any, error) { return 1, nil }),
		"schema": Lazy(func() (any, error) { t.Fatal("schema was computed"); return nil, nil }),
	}

	got, err := resolve(props, func(name string) bool { return name == "cart" })
	if err != nil || !reflect.DeepEqual(got, map[string]any{"cart": 1}) {
		t.Fatalf("resolve() = %v, %v", got, err)
	}
}

func TestResolveReturnsPropErrors(t *testing.T) {
	broken := errors.New("database is down")
	_, err := resolve(Props{"cart": Lazy(func() (any, error) { return nil, broken })}, func(string) bool { return true })
	if !errors.Is(err, broken) {
		t.Fatalf("resolve() error = %v", err)
	}
}
