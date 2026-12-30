package requests

import (
	"reflect"
	"slices"
	"testing"
)

func TestExpandNamesEveryItem(t *testing.T) {
	values := map[string]any{
		"ids":  []any{1, 2},
		"none": []any{},
		"text": "x",
		"rows": []any{map[string]any{"options": []any{1, 2}}, map[string]any{}, "wrong"},
		"map":  map[string]any{"a": "1", "b": "2"},
	}
	for pattern, want := range map[string][]string{
		"ids":              {"ids"},
		"ids.*":            {"ids.0", "ids.1"},
		"none.*":           nil,
		"text.*":           nil,
		"missing.*.a":      nil,
		"rows.*.name":      {"rows.0.name", "rows.1.name", "rows.2.name"},
		"rows.*.options.*": {"rows.0.options.0", "rows.0.options.1"},
		"map.*":            {"map.a", "map.b"},
	} {
		got := expand(values, pattern)
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("expand(%q) = %v; want %v", pattern, got, want)
		}
	}
}

// Fields with another spelling would fill the form without a check.
func TestPruneKeepsOnlyCheckedFields(t *testing.T) {
	known := knownFields(map[string]string{"name": "", "rows": "", "rows.*.sku": "", "rows.*.options.*.id": "", "content": "", "content.version": ""})
	values := map[string]any{
		"name": "a", "Name": "b", "extra": 1,
		"rows": []any{
			map[string]any{"sku": "x", "SKU": "y", "options": []any{map[string]any{"id": 1, "ID": 2}}},
			"wrong",
		},
		"content": map[string]any{"version": 1, "anything": true},
	}
	known.prune(values)
	want := map[string]any{
		"name":    "a",
		"rows":    []any{map[string]any{"sku": "x", "options": []any{map[string]any{"id": 1}}}, "wrong"},
		"content": map[string]any{"version": 1, "anything": true},
	}
	if !reflect.DeepEqual(values, want) {
		t.Errorf("prune() leaves %v; want %v", values, want)
	}
}

func TestFileName(t *testing.T) {
	long := ""
	for range 300 {
		long += "é"
	}
	for name, want := range map[string]string{
		"photo.png": "photo.png", "../../etc/passwd": "passwd", `C:\photos\a.png`: "a.png", "a\xff.png": "a.png", long + ".png": long[:251*2] + ".png",
	} {
		if got := fileName(name); got != want {
			t.Errorf("fileName(%.40q) = %q; want %q", name, got, want)
		}
	}
}
