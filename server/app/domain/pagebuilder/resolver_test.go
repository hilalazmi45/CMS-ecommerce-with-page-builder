package pagebuilder

import (
	"testing"

	"visual-commerce/app/support"
)

func TestPickPrefersTheMostSpecificTemplate(t *testing.T) {
	site := Template{Content: support.JSON(`"site"`)}
	wildcard := Template{Content: support.JSON(`"any product"`), Conditions: support.JSON(`[{"mode":"include","rule":"singular:product"}]`)}
	exact := Template{Content: support.JSON(`"product 3"`), Conditions: support.JSON(`[{"mode":"include","rule":"singular:product:3"}]`)}
	excluded := Template{Content: support.JSON(`"excluded"`), Conditions: support.JSON(`[{"mode":"include","rule":"singular:product:3"},{"mode":"exclude","rule":"singular:product:3"}]`)}

	tests := []struct {
		name      string
		templates []Template
		page      Context
		want      string
	}{
		{"exact id wins", []Template{site, wildcard, exact}, Singular("product", 3), `"product 3"`},
		{"wildcard for another product", []Template{site, wildcard, exact}, Singular("product", 4), `"any product"`},
		{"site-wide fallback", []Template{site, wildcard, exact}, FrontPage(), `"site"`},
		{"first of equal score wins", []Template{wildcard, {Content: support.JSON(`"older"`), Conditions: wildcard.Conditions}}, Singular("product", 9), `"any product"`},
		{"exclude disqualifies", []Template{excluded, site}, Singular("product", 3), `"site"`},
		{"nothing matches", []Template{wildcard}, Archive("product_category", 1), ``},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := pick(test.templates, test.page)
			if err != nil || string(got) != test.want {
				t.Fatalf("pick() = %q, %v; want %q", got, err, test.want)
			}
		})
	}
}
