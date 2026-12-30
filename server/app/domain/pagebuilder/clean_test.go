package pagebuilder

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"visual-commerce/app/support"
)

// Pages that people have built must come back as they were stored, byte for byte.
func TestOldContentDoesNotChange(t *testing.T) {
	var stored []string
	fixture, err := os.ReadFile("../../../../resources/js/pageBuilder/migrations/__fixtures__/current-heading-schema.json")
	if err != nil {
		t.Fatal(err)
	}
	stored = append(stored, string(fixture))

	demo, err := os.ReadFile("../../../database/seeders/storefront_demo.json")
	if err != nil {
		t.Fatal(err)
	}
	var shop map[string][]map[string]json.RawMessage
	if err := json.Unmarshal(demo, &shop); err != nil {
		t.Fatal(err)
	}
	for _, list := range [][]map[string]json.RawMessage{shop["templates"], shop["pages"]} {
		for _, row := range list {
			for _, value := range row {
				if strings.Contains(string(value), "schemaVersion") {
					stored = append(stored, string(value))
				}
			}
		}
	}
	if len(stored) < 4 {
		t.Fatalf("only %d pages were found", len(stored))
	}

	stored = append(stored,
		`{"schemaVersion":1, "components":[{"id":"a_1-B","type":"unknown","settings":{"text":"<script>x</script>","n":1.50},"styles":[],"later":{"x":null}}]}`,
		`{"components":[{"id":7,"type":"text","settings":{"text":"a & b","html":"<b>"},"styles":{"desktop":[],"tablet":{"padding":""}}}]}`,
		`{"components":[{"id":"x","type":"columns","settings":{"template":"1fr 2fr","gap":"24px","customTemplate":null},"styles":{"mobile":{"opacity":0.5}}}]}`,
		`[]`, `null`, `{"components":null}`, `{"components":[null,"x",[]]}`,
	)
	for _, content := range stored {
		got, err := Clean(support.JSON(content))
		if err != nil || string(got) != content {
			t.Errorf("Clean(%.120s) = %.300s, %v", content, got, err)
		}
	}
}

func TestCleanRemovesAttacks(t *testing.T) {
	const attack = `<script>alert(1)</script>`
	component := func(kind, settings, styles string) string {
		return `{"id":"x","type":"` + kind + `","settings":` + settings + `,"styles":` + styles + `}`
	}
	for name, test := range map[string]struct{ component, want string }{
		"id":               {`{"id":"x}</style>` + attack + `","type":"a"}`, `{"id":"cx-style-script-alert-1-script-","type":"a"}`},
		"id as a list":     {`{"id":["` + attack + `"],"type":"a"}`, `{"id":"component","type":"a"}`},
		"text":             {component("text", `{"text":"a`+attack+`"}`, `[]`), component("text", `{"text":"a"}`, `[]`)},
		"text as a list":   {component("text", `{"text":["`+attack+`"]}`, `[]`), component("text", `{}`, `[]`)},
		"custom css":       {component("a", `{"_customCss":"p{color:red}</style>`+attack+`"}`, `[]`), component("a", `{"_customCss":"p{color:red}"}`, `[]`)},
		"css as an object": {component("a", `{"_customCss":{"x":"`+attack+`"}}`, `[]`), component("a", `{}`, `[]`)},
		"columns":          {component("columns", `{"gap":"1px}</style>`+attack+`","template":"1fr"}`, `[]`), component("columns", `{"template":"1fr"}`, `[]`)},
		"style value":      {component("a", `{}`, `{"desktop":{"color":"red}</style>`+attack+`","margin":"0"}}`), component("a", `{}`, `{"desktop":{"margin":"0"}}`)},
		"style name":       {component("a", `{}`, `{"desktop":{"color:red}`+attack+`":"0"}}`), component("a", `{}`, `{"desktop":{}}`)},
		"style as a list":  {component("a", `{}`, `{"desktop":{"color":["`+attack+`"]},"mobile":["`+attack+`"]}`), component("a", `{}`, `{"desktop":{}}`)},
		"style as text":    {component("a", `{}`, `{"tablet":"`+attack+`"}`), component("a", `{}`, `{}`)},
	} {
		// The same component in a list, in an object as PHP can store it, and deep in a page.
		for _, around := range []string{`[%s]`, `{"0":%s}`, `[{"id":"p","type":"section","children":[{"id":"q","children":{"5":%s}}]}]`} {
			content := `{"components":` + fmt.Sprintf(around, test.component) + `,"schemaVersion":1}`
			got, err := Clean(support.JSON(content))
			if err != nil {
				t.Fatal(err)
			}
			want := `{"components":` + fmt.Sprintf(around, test.want) + `,"schemaVersion":1}`
			if !sameContent(t, got, want) {
				t.Errorf("%s: Clean() = %s; want %s", name, got, want)
			}
		}
	}

	if _, err := Clean(support.JSON(`{"components":`)); err == nil {
		t.Error("broken JSON was accepted")
	}
}

func sameContent(t *testing.T, got support.JSON, want string) bool {
	t.Helper()
	var a, b any
	if json.Unmarshal(got, &a) != nil || json.Unmarshal([]byte(want), &b) != nil {
		t.Fatalf("not JSON: %s or %s", got, want)
	}
	first, _ := json.Marshal(a)
	second, _ := json.Marshal(b)

	return string(first) == string(second)
}

func TestCheckSchema(t *testing.T) {
	const leaf = `{"id":"a","type":"text","version":1,"settings":{},"styles":[]}`
	nested := func(depth int) string {
		content := leaf
		for range depth - 1 {
			content = `{"id":"a","type":"section","version":1,"settings":{},"styles":{},"children":[` + content + `]}`
		}
		return content
	}
	many := func(count int) string { return strings.TrimSuffix(strings.Repeat(leaf+",", count), ",") }

	for name, test := range map[string]struct{ content, want string }{
		"no components":        {`{"schemaVersion":1,"components":[]}`, ""},
		"without children":     {`{"schemaVersion":1,"components":[` + leaf + `]}`, ""},
		"an object as list":    {`{"schemaVersion":1,"components":{"0":` + leaf + `}}`, ""},
		"greatest depth":       {`{"schemaVersion":1,"components":[` + nested(20) + `]}`, ""},
		"too deep":             {`{"schemaVersion":1,"components":[` + nested(21) + `]}`, "Nesting depth exceeds the maximum of 20 at components[0]" + strings.Repeat(".children[0]", 19) + ".children."},
		"greatest number":      {`{"schemaVersion":1,"components":[` + many(500) + `]}`, ""},
		"too many":             {`{"schemaVersion":1,"components":[` + many(501) + `]}`, "Component count (501) exceeds the maximum of 500."},
		"version as text":      {`{"schemaVersion":"1","components":[]}`, "schemaVersion must be an integer."},
		"version with a part":  {`{"schemaVersion":1.5,"components":[]}`, "schemaVersion must be an integer."},
		"components as text":   {`{"schemaVersion":1,"components":"x"}`, "components must be an array."},
		"component as text":    {`{"schemaVersion":1,"components":["x"]}`, "components[0] must be an object."},
		"without an id":        {`{"schemaVersion":1,"components":[{"type":"a","version":1,"settings":{},"styles":{}}]}`, "components[0].id must be a non-empty string."},
		"without a type":       {`{"schemaVersion":1,"components":[{"id":"a","version":1,"settings":{},"styles":{}}]}`, "components[0].type must be a non-empty string."},
		"component version":    {`{"schemaVersion":1,"components":[{"id":"a","type":"a","version":"1","settings":{},"styles":{}}]}`, "components[0].version must be an integer."},
		"settings as text":     {`{"schemaVersion":1,"components":[{"id":"a","type":"a","version":1,"settings":"x","styles":{}}]}`, "components[0].settings must be an object."},
		"without styles":       {`{"schemaVersion":1,"components":[{"id":"a","type":"a","version":1,"settings":{}}]}`, "components[0].styles must be an object."},
		"children as a number": {`{"schemaVersion":1,"components":[{"id":"a","type":"a","version":1,"settings":{},"styles":{},"children":1}]}`, "components[0].children must be an array."},
	} {
		var content map[string]any
		if err := json.Unmarshal([]byte(test.content), &content); err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(CheckSchema(content), " "); got != test.want {
			t.Errorf("%s: CheckSchema() = %q; want %q", name, got, test.want)
		}
	}
}
