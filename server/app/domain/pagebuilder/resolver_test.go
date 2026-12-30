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

	empty := Template{Content: support.JSON(`"empty list"`), Conditions: support.JSON(`[]`)}
	front := Template{Content: support.JSON(`"front"`), Conditions: support.JSON(`[{"mode":"include","rule":"front_page"}]`)}
	missing := Template{Content: support.JSON(`"404"`), Conditions: support.JSON(`[{"mode":"include","rule":"e404"}]`)}
	category := Template{Content: support.JSON(`"category 5"`), Conditions: support.JSON(`[{"mode":"include","rule":"archive:product_category:5"}]`)}
	otherExcluded := Template{Content: support.JSON(`"not product 4"`), Conditions: support.JSON(`[{"mode":"include","rule":"singular:product"},{"mode":"exclude","rule":"singular:product:4"}]`)}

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
		{"empty list is site-wide", []Template{empty}, Archive("product_brand", 1), `"empty list"`},
		{"front page wins", []Template{site, front}, FrontPage(), `"front"`},
		{"exclude of another product", []Template{site, otherExcluded}, Singular("product", 3), `"not product 4"`},
		{"category", []Template{site, category}, Archive("product_category", 5), `"category 5"`},
		{"another category", []Template{site, category}, Archive("product_category", 6), `"site"`},
		{"not found page", []Template{site, missing}, NotFound(), `"404"`},
		{"page that exists", []Template{missing}, FrontPage(), ``},
		{"no templates", nil, FrontPage(), ``},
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
